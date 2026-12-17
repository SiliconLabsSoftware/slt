/*******************************************************************************
 * @file
 * @brief Shared recipe validation, manifest search, and remote selection.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: LicenseRef-MSLA
 *
 * The licensor of this software is Silicon Laboratories Inc. Your use of this
 * software is governed by the terms of the Silicon Labs Master Software License
 * Agreement (MSLA) available at
 * www.silabs.com/about-us/legal/master-software-license-agreement
 * By installing, copying or otherwise using this software, you agree to the
 * terms of the MSLA.
 *
 ******************************************************************************/

//Package commands implementation
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/Masterminds/semver/v3"
	"github.com/rogpeppe/go-internal/lockedfile"

	"slt/slt_core/auth"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/assets"
	"slt/slt_libs/logger"
	"slt/slt_libs/settings"
	"slt/slt_libs/util"
)

// RecipeEarlyGateMode selects which early-gate rules validateRecipeEarlyGates applies.
type RecipeEarlyGateMode int

const (
	// RecipeGateContent: release-stream ↔ version consistency (any recipe parse).
	RecipeGateContent RecipeEarlyGateMode = iota
	// RecipeGateUpdate: content gates + version >= 1 (update / pkg add|remove|upgrade / dry-run).
	RecipeGateUpdate
	// RecipeGateDirectLockInstall: lock schema version must be < 2 (explicit slt install -f *.lock).
	RecipeGateDirectLockInstall
)

// validateRecipeEarlyGates enforces recipe/lock schema early gates for the given mode.
//
// Requirements by mode:
//
//	RecipeGateContent (any recipe parse — install, update, lint, …):
//	  - if release-stream key is present → version must be >= 1
//	  - if version >= 1 and release-stream is present but empty/whitespace → fail
//	  - version 0 / missing with no release-stream → OK (legacy)
//
//	RecipeGateUpdate (slt update / pkg add|remove|upgrade / dry-run):
//	  - all RecipeGateContent rules
//	  - version must be >= 1 (even when release-stream is omitted)
//	  - --force does not bypass these gates
//
//	RecipeGateDirectLockInstall (explicit slt install -f *.lock only):
//	  - lock schema version must be < 2
//	  - sibling-lock install is a separate flow (not this mode)
//
// See release-stream-dev.md early gates and lock-install-flow.md for direct-lock rules.
func validateRecipeEarlyGates(recipe *metadata.Recipe, mode RecipeEarlyGateMode) error {
	if recipe == nil {
		return fmt.Errorf("recipe is required")
	}
	switch mode {
	case RecipeGateContent:
		return validateRecipeContentGates(recipe)
	case RecipeGateUpdate:
		if err := validateRecipeContentGates(recipe); err != nil {
			return err
		}
		if recipe.Version < 1 {
			return fmt.Errorf("requires recipe version >= 1 (got %d)", recipe.Version)
		}
		return nil
	case RecipeGateDirectLockInstall:
		if recipe.Version >= lockSchemaVersionV2 {
			return fmt.Errorf("direct install of lock file is not allowed for schema version >= %d (got %d)",
				lockSchemaVersionV2, recipe.Version)
		}
		return nil
	default:
		return fmt.Errorf("unknown recipe early gate mode: %d", mode)
	}
}

// validateRecipeContentGates checks release-stream vs recipe version consistency.
func validateRecipeContentGates(recipe *metadata.Recipe) error {
	if recipe.ReleaseStreamPresent && recipe.Version < 1 {
		return fmt.Errorf("to support release-stream the recipe version shall be >= 1")
	}
	if recipe.Version >= 1 && recipe.ReleaseStreamPresent && strings.TrimSpace(recipe.ReleaseStream) == "" {
		return fmt.Errorf("release-stream is empty")
	}
	return nil
}

var (
	validateErrorString  = "dependency %q: property %q must be a string, got %T"
	validateErrorBoolean = "dependency %q: property %q must be a boolean, got %T"
)

const (
	// formatKeyStr writes a TOML key = "quoted-string" line (versions, settings).
	formatKeyStr = "  %s = %q\n"
	// formatKeyRaw writes a TOML key = unquoted-value line (inline tables).
	// Must not use %q — quoting would turn { ... } into a string.
	formatKeyRaw = "  %s = %s\n"
	// formatKeyArrayOpen starts a multi-line TOML array value.
	formatKeyArrayOpen = "  %s = [\n"
)

// SearchManifestPackages search for package
// note: ~ search is NOT supported by this function
// returns:
//   - installable pkgs only
//   - if version is specified: all pkgs greater or equal this version
//   - if no version is specified: pick latest
//   - if version is "*" - returns all pkgs
func (context *Core) SearchManifestPackages(id string, version string) ([]metadata.Package, error) {
	if strings.HasPrefix(version, "~") {
		return nil, fmt.Errorf("%s: search by ~ is not supported by this function", version)
	}
	manifest, err := context.readManifest([]string{id}, "")
	if err != nil {
		return nil, err
	}
	return filterPackages(manifest, id, version)
}

// the output slice contains:
// installable pkgs only
// pkgs which version is greater or equal input version - if specfied
// if no version is specfied - pick latest
func filterPackages(pkgs []metadata.Package, id string, version string) ([]metadata.Package, error) {
	var ret = []metadata.Package{}
	var latestPkg metadata.Package

	var checkVerion *semver.Version
	var latestVersion *semver.Version
	var err error

	if version != "*" && version != "" {
		checkVerion, err = metadata.PkgSemVer(version, "")
		if err != nil {
			return nil, fmt.Errorf("Error converting %s to semver: %w", version, err)
		}
	}
	for _, pkg := range pkgs {
		if pkg.IsInstallable() && pkg.Id == id {
			if version == "*" {
				ret = append(ret, pkg)
			} else if checkVerion != nil && pkg.Version != "" {
				v, err := metadata.PkgSemVer(pkg.Version, pkg.InstallerType)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", pkg.Version, err)
				}
				if checkVerion.Compare(v) <= 0 {
					ret = append(ret, pkg)
				}
			} else {
				//package without version means latest
				if pkg.Version == "" {
					ret = append(ret, pkg)
				} else {
					v, err := semver.NewVersion(pkg.Version)
					if err != nil {
						return nil, err
					}
					if latestVersion == nil || latestVersion.Compare(v) < 0 {
						latestPkg = pkg
						latestVersion = v
					}
				}
			}
		}
	}
	if latestVersion != nil {
		ret = append(ret, latestPkg)
	}
	return ret, nil
}

// SearchPackagesOnRemotes func
func (context *Core) SearchPackagesOnRemotes(id string, version string, engine string) ([]metadata.Package, error) {
	if strings.HasPrefix(version, "~") {
		return nil, fmt.Errorf("%s: search by ~ is not supported by this function", version)
	}
	if engine == "" {
		return context.SearchManifestPackages(id, version)
	}
	manifest, err := context.readManifest([]string{id}, "")
	if err != nil {
		return nil, err
	}
	enginesInfo, err := context.engineManager.GetEngines(engine, manifest)
	if err != nil {
		return nil, err
	}
	remoteFiles := context.remoteFilesForEngine(engine)
	if err := context.ensureRemoteAuth(enginesInfo[0].API, engine, context.restrictedRemoteFilesForEngine(engine)); err != nil {
		logger.LogError("SearchPackagesOnRemotes: ensureRemoteAuth for engine %q: %v", engine, err)
	}
	if len(remoteFiles) > 0 {
		pkgs, err := enginesInfo[0].API.List([]string{id}, remoteFiles)
		if err != nil {
			return nil, err
		}
		return filterPackages(pkgs, id, version)
	}
	pkgs, err := enginesInfo[0].API.List([]string{id})
	if err != nil {
		return nil, err
	}
	return filterPackages(pkgs, id, version)
}

func (context *Core) readRecipeToMap(fileName string, manifest []metadata.Package, checkOptional bool) (pkgsByEngineMap, *metadata.Recipe, error) {
	recipe, err := context.ReadRecipeFile(fileName)
	if err != nil {
		return nil, nil, err
	}

	var pkgsByEngine = make(pkgsByEngineMap)
	for index, recipePkg := range recipe.Packages {
		if recipePkg.InstallerType != "" {
			addIdToMap(pkgsByEngine, &recipePkg)
		} else {
			// Use SearchClosest so the manifest only determines which engine owns this
			// id; it is not the source of truth for which versions are installable.
			// Conan forwards the original request to conan_engine, which resolves the
			// real version itself. Archive still fails downstream when the manifest
			// truly lacks the requested version.
			engine, err := metadata.SearchManifestEngine(manifest, recipePkg.Id, recipePkg.ManifestSearchVersion(), recipePkg.ManifestSearchAllowPrerelease(), metadata.SearchClosest())
			if err != nil {
				if checkOptional && recipePkg.Optional {
					warning := fmt.Sprintf("Warning: file: %s, optional package %s not found in manifest", fileName, recipePkg.IdVersion())
					if context.progressInfo != nil {
						context.progressInfo.ReportProgess(warning)
					} else {
						fmt.Println(warning)
					}
					continue
				}
				return nil, nil, fmt.Errorf("File: %s, unknown installer for: %s; %w", fileName, recipePkg.IdVersion(), err)
			}
			recipe.Packages[index].InstallerType = engine // for verification in unit tests
			recipePkg.InstallerType = engine
			addIdToMap(pkgsByEngine, &recipePkg)
		}
		if recipePkg.PackageType == "" {
			manifestPkg, _ := metadata.SearchManifestPackage(manifest, recipePkg.Id, recipePkg.ManifestSearchVersion(), recipePkg.ManifestSearchAllowPrerelease())
			recipePkg.PackageType = manifestPkg.PackageType
			recipePkg.CompatibleVersion = manifestPkg.CompatibleVersion
		}
	}
	return pkgsByEngine, recipe, nil
}

func addIdToMap(pkgsByEngine pkgsByEngineMap, recipePkg *metadata.RecipePackage) {
	var val []metadata.RecipePackage
	var ok bool
	if val, ok = pkgsByEngine[recipePkg.InstallerType]; ok {
		val = append(val, *recipePkg)
	} else {
		val = make([]metadata.RecipePackage, 0)
		val = append(val, *recipePkg)
	}
	pkgsByEngine[recipePkg.InstallerType] = val
}

// ManifestZipFilename is the constant manifest archive name appended to base URLs in settings.toml and auth.json.
const ManifestZipFilename = "manifest.zip"

// manifestURLFromBase returns the full manifest URL. If base already ends with .zip it is returned unchanged;
// otherwise base is treated as a directory URL and ManifestZipFilename is appended.
func manifestURLFromBase(base string) string {
	base = strings.TrimRight(base, "/")
	if base == "" {
		return ManifestZipFilename
	}
	if strings.HasSuffix(base, ".zip") {
		return base
	}
	return base + "/" + ManifestZipFilename
}

// getManifestSources returns manifest sources in precedence order, top = highest priority.
//
// Construction:
//  1. EnsureDefaults seeds settings.toml with AR + GA the first time. If the
//     user explicitly declares an empty remotes section, that choice is preserved.
//  2. settings.toml [[remotes.sources]] entries are taken in their declared order
//     (top of file = highest priority). User-added remotes live alongside AR and GA.
//  3. A configured legacy slt.ini assetsManifest (from the default ini or an
//     explicit --settings file) replaces only the GA entry. AR and user-added
//     settings.toml remotes remain in place. If no GA entry exists, the
//     assetsManifest is appended as a GA source.
//  4. HR (Hidden Restricted) remotes from auth.json (originally fetched from the
//     Salesforce userContentAccess API) are injected at runtime. Anchor lookup is
//     case-insensitive:
//     - directly above the AR entry, when present;
//     - else directly above the GA entry, when present;
//     - else appended at the bottom (lowest priority).
//     HR sources are sorted later, post-sync, by their on-disk `.timestamp` value
//     so the newest HR wins. HR entries are never written to settings.toml.
//  5. As a defensive fallback only (settings.toml missing AND bootstrap failed),
//     an assetsManifest URL is used as a single source.
//
// Dedup downstream is first-wins by id+version (see readManifestFromDirs).
func getManifestSources(utilAPI util.UtilAPI) ([]metadata.ManifestSource, error) {
	globalSltDir := utilAPI.GlobalSltDir()
	if err := ensureDefaultRemotesFn(globalSltDir); err != nil {
		logger.LogError("EnsureDefaults failed (continuing): %v", err)
	}

	out := []metadata.ManifestSource{}

	remotes, err := settings.LoadRemotes(globalSltDir)
	settingsMissing := errors.Is(err, settings.ErrMissing)
	if err != nil && !settingsMissing {
		return nil, err
	}
	for _, r := range remotes {
		out = append(out, metadata.ManifestSource{
			Name: r.Name,
			URL:  manifestURLFromBase(r.URL),
		})
	}
	hasConfiguredAssetsManifest := false
	if getter, ok := utilAPI.(configuredValGetter); ok {
		if url, ok, err := getter.GetConfiguredVal(assets.AssetTypeManifest); err != nil {
			return nil, err
		} else if ok && url != "" {
			out = replaceGAManifestSource(out, manifestURLFromBase(url))
			hasConfiguredAssetsManifest = true
		}
	}

	if settingsMissing && !hasConfiguredAssetsManifest {
		if url, err := utilAPI.GetConfigVal(assets.AssetTypeManifest); err == nil && url != "" {
			out = append(out, metadata.ManifestSource{URL: manifestURLFromBase(url)})
		}
	}

	hrSources := buildHRSources()
	out = insertHRSources(out, hrSources)

	return out, nil
}

func replaceGAManifestSource(sources []metadata.ManifestSource, url string) []metadata.ManifestSource {
	ga := metadata.ManifestSource{
		Name: settings.DefaultRemoteNameGA,
		URL:  url,
	}
	for i := range sources {
		if strings.EqualFold(sources[i].Name, settings.DefaultRemoteNameGA) {
			sources[i] = ga
			return sources
		}
	}
	return append(sources, ga)
}

// buildHRSources turns the auth.json (Salesforce-sourced) manifest remotes
// into ManifestSource entries with the presign Resolver attached.
// Empty-URL entries are skipped, and when no auth resolver is available the
// entire HR list is dropped (logged once).
func buildHRSources() []metadata.ManifestSource {
	restricted, err := getRestrictedManifestRemotesFn()
	if err != nil || len(restricted) == 0 {
		return nil
	}
	resolver := makeRestrictedURLResolver()
	if resolver == nil {
		logger.LogError("no auth available for %d restricted manifest URL(s), skipping all HR sources", len(restricted))
		return nil
	}
	out := make([]metadata.ManifestSource, 0, len(restricted))
	for _, remote := range restricted {
		if remote.URL == "" {
			continue
		}
		out = append(out, metadata.ManifestSource{
			Name:     remote.Name,
			URL:      manifestURLFromBase(remote.URL),
			Resolver: metadata.URLResolver(resolver),
		})
	}
	return out
}

// insertHRSources splices hr into sources at a single contiguous position,
// preferring (in order):
//  1. directly above the AR entry, when present;
//  2. directly above the GA entry, when present;
//  3. appended at the end (lowest priority) when neither anchor exists.
//
// Name matching against AR/GA is case-insensitive. The chosen insertion path
// is logged at info level so missing anchors are noticeable in diagnostics.
func insertHRSources(sources, hr []metadata.ManifestSource) []metadata.ManifestSource {
	if len(hr) == 0 {
		return sources
	}
	if idx := indexOfNameFold(sources, settings.DefaultRemoteNameAR); idx >= 0 {
		return spliceSourcesAt(sources, idx, hr)
	}
	if idx := indexOfNameFold(sources, settings.DefaultRemoteNameGA); idx >= 0 {
		logger.Log("insertHRSources: no %q anchor; inserting %d HR source(s) above %q",
			settings.DefaultRemoteNameAR, len(hr), settings.DefaultRemoteNameGA)
		return spliceSourcesAt(sources, idx, hr)
	}
	logger.Log("insertHRSources: neither %q nor %q anchor found; appending %d HR source(s)",
		settings.DefaultRemoteNameAR, settings.DefaultRemoteNameGA, len(hr))
	return append(append([]metadata.ManifestSource{}, sources...), hr...)
}

// indexOfNameFold returns the index of the first source whose Name equals
// name under Unicode case folding, or -1 if none match.
func indexOfNameFold(sources []metadata.ManifestSource, name string) int {
	for i, s := range sources {
		if strings.EqualFold(s.Name, name) {
			return i
		}
	}
	return -1
}

// spliceSourcesAt returns a new slice with ins inserted at idx in sources.
func spliceSourcesAt(sources []metadata.ManifestSource, idx int, ins []metadata.ManifestSource) []metadata.ManifestSource {
	out := make([]metadata.ManifestSource, 0, len(sources)+len(ins))
	out = append(out, sources[:idx]...)
	out = append(out, ins...)
	out = append(out, sources[idx:]...)
	return out
}

// getAuthFn, getArchiveURLFn, getRestrictedManifestRemotesFn, and
// ensureDefaultRemotesFn are package-level variables so tests can swap them.
var getAuthFn = auth.GetAuth
var getArchiveURLFn func(string) (*metadata.SFResponse[metadata.ArchiveURLData], error) = auth.GetArchiveURLForUser
var getRestrictedManifestRemotesFn = auth.GetRestrictedManifestRemotes
var ensureDefaultRemotesFn = settings.EnsureDefaults

type configuredValGetter interface {
	GetConfiguredVal(param string) (string, bool, error)
}

// makeRestrictedURLResolver builds a RestrictedURLResolver that calls the Salesforce API
// to exchange a restricted archive link for a short-lived download URL.
// Returns nil if the user is not authenticated (callers should treat nil as "no resolver available").
func makeRestrictedURLResolver() enginesapi.RestrictedURLResolver {
	a, err := getAuthFn()
	if err != nil || !auth.IsLoggedIn(a) {
		return nil
	}
	return func(archiveLink string) (string, error) {
		result, err := getArchiveURLFn(archiveLink)
		if err != nil {
			return "", fmt.Errorf("restricted URL resolution failed: %w", err)
		}
		if result == nil {
			return "", fmt.Errorf("restricted URL resolution returned empty response for %s", archiveLink)
		}
		if result.Data.URL == "" {
			return "", fmt.Errorf("restricted URL resolution did not return a valid download URL for %s", archiveLink)
		}
		return result.Data.URL, nil
	}
}

// syncedSource is the result of syncing a single configured ManifestSource.
// Dir is the on-disk directory containing the extracted manifest JSONs.
// Timestamp is the unix epoch parsed from the sibling .timestamp file (zero
// when not available); used to sort HR sources newest-first before merge.
// IsHR marks Salesforce-sourced HR entries (Resolver was set) so the caller
// can sort just that contiguous region.
type syncedSource struct {
	Source    metadata.ManifestSource
	Dir       string
	Timestamp int64
	IsHR      bool
}

// syncManifestDirs syncs every configured manifest source and returns one
// syncedSource per successfully synced dir, in the same priority order as
// getManifestSources (top = highest priority). Individual sync failures
// (e.g. a restricted URL returning 401) are logged and skipped; an error is
// only returned when every configured source failed.
//
// When no sources are configured, it falls back to the single .ini
// assetsManifest URL via SyncAssetByType for backward compatibility.
func (context *Core) syncManifestDirs() ([]syncedSource, error) {
	sources, err := getManifestSources(context.util)
	if err != nil || len(sources) == 0 {
		dir, syncErr := context.assets.SyncAssetByType(assets.AssetTypeManifest)
		if syncErr != nil {
			return nil, syncErr
		}
		return []syncedSource{{Dir: dir}}, nil
	}

	var synced []syncedSource
	for _, src := range sources {
		srcSync := src
		isHR := src.Resolver != nil
		if isHR {
			resolver := src.Resolver
			resolvedURL, resolveErr := resolver(src.URL)
			if resolveErr != nil {
				logger.LogError("skipping restricted manifest URL %s (remote name=%q): %v", src.URL, src.Name, resolveErr)
				continue
			}
			timestampURL := src.URL + ".timestamp"
			resolvedTimestamp, tsErr := resolver(timestampURL)
			if tsErr != nil {
				logger.LogError("skipping restricted manifest timestamp %s (remote name=%q): %v", timestampURL, src.Name, tsErr)
				continue
			}
			srcSync.DownloadURL = resolvedURL
			srcSync.TimestampDownloadURL = resolvedTimestamp
		}
		dir, syncErr := context.assets.SyncAssetByURL(srcSync.URL, srcSync.DownloadURL, srcSync.TimestampDownloadURL)
		if syncErr != nil {
			logger.LogError("skipping manifest source %s: %v", src.URL, syncErr)
			continue
		}
		entry := syncedSource{Source: src, Dir: dir, IsHR: isHR}
		if isHR {
			entry.Timestamp = readSyncedTimestamp(dir)
		}
		synced = append(synced, entry)
	}
	if len(synced) == 0 {
		return nil, fmt.Errorf("could not sync any manifest source: all %d source(s) failed", len(sources))
	}
	return synced, nil
}

func (context *Core) getOrderedSyncedSources() ([]syncedSource, error) {
	synced, err := context.syncManifestDirs()
	if err != nil {
		return nil, err
	}
	sortHRRegion(synced)
	context.syncedManifestSources = synced
	return synced, nil
}

// readSyncedTimestamp reads the unix epoch from the .timestamp sibling of the
// asset zip backing dir. The asset cache layout (see slt_libs/assets) places
// the zip alongside the extracted dir, so for a synced dir of "<x>/manifest"
// the timestamp lives at "<x>/manifest.zip.timestamp". Returns 0 if the file
// is missing or unparseable; callers treat 0 as "unknown".
func readSyncedTimestamp(dir string) int64 {
	tsPath := dir + ".zip.timestamp"
	data, err := os.ReadFile(tsPath)
	if err != nil {
		logger.Log("readSyncedTimestamp: %s unreadable (%v); treating as 0", tsPath, err)
		return 0
	}
	ts, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		logger.Log("readSyncedTimestamp: %s parse error (%v); treating as 0", tsPath, err)
		return 0
	}
	return ts
}

// sortHRRegion stably sorts the contiguous block of HR (IsHR) entries by
// Timestamp descending (newest first). Non-HR entries keep their original
// order. HR entries are always contiguous because insertHRSources places
// them as a single block at the chosen anchor position.
func sortHRRegion(synced []syncedSource) {
	start := -1
	for i, s := range synced {
		if s.IsHR {
			if start == -1 {
				start = i
			}
			continue
		}
		if start != -1 {
			sort.SliceStable(synced[start:i], func(a, b int) bool {
				return synced[start+a].Timestamp > synced[start+b].Timestamp
			})
			start = -1
		}
	}
	if start != -1 {
		sort.SliceStable(synced[start:], func(a, b int) bool {
			return synced[start+a].Timestamp > synced[start+b].Timestamp
		})
	}
}

func gatherRemoteFilesForEngine(sources []syncedSource, enginePrefix string) []string {
	if enginePrefix == "" || len(sources) == 0 {
		return nil
	}
	remoteFileName := enginePrefix + "-remotes.json"
	out := make([]string, 0, len(sources))
	seen := map[string]struct{}{}
	for _, src := range sources {
		if src.Dir == "" {
			continue
		}
		remoteFilePath := filepath.Join(filepath.Dir(src.Dir), "remotes", remoteFileName)
		if _, err := os.Stat(remoteFilePath); err != nil {
			continue
		}
		if _, ok := seen[remoteFilePath]; ok {
			continue
		}
		seen[remoteFilePath] = struct{}{}
		out = append(out, remoteFilePath)
	}
	return out
}

func filterRestrictedSyncedSources(sources []syncedSource) []syncedSource {
	out := make([]syncedSource, 0, len(sources))
	for _, src := range sources {
		if src.IsHR {
			out = append(out, src)
		}
	}
	return out
}

func (context *Core) remoteFilesForEngine(enginePrefix string) []string {
	return gatherRemoteFilesForEngine(context.syncedManifestSources, enginePrefix)
}

func (context *Core) restrictedRemoteFilesForEngine(enginePrefix string) []string {
	return gatherRemoteFilesForEngine(filterRestrictedSyncedSources(context.syncedManifestSources), enginePrefix)
}

func (context *Core) remoteFilesByEngine(engines map[string][]metadata.RecipePackage) map[string][]string {
	out := make(map[string][]string, len(engines))
	for engine := range engines {
		if files := context.remoteFilesForEngine(engine); len(files) > 0 {
			out[engine] = files
		}
	}
	return out
}

func (context *Core) restrictedRemoteFilesByEngine(engines map[string][]metadata.RecipePackage) map[string][]string {
	out := make(map[string][]string, len(engines))
	for engine := range engines {
		if files := context.restrictedRemoteFilesForEngine(engine); len(files) > 0 {
			out[engine] = files
		}
	}
	return out
}

func (context *Core) readManifest(refs []string, filterVersion string) ([]metadata.Package, error) {
	addAll := slices.Contains(refs, "*")
	var ids []string
	if !addAll && refs != nil {
		ids = make([]string, len(refs))
		for idx := range refs {
			ids[idx] = strings.Split(refs[idx], "/")[0]
		}
	}
	synced, err := context.getOrderedSyncedSources()
	if err != nil {
		return nil, err
	}

	return context.readManifestFromSyncedSources(synced, addAll, ids, filterVersion)
}

// readManifestFromDir reads and filters packages from a single manifest dir (existing single-dir behavior).
func (context *Core) readManifestFromDir(dir string, refs []string, filterVersion string, addAll bool, ids []string) ([]metadata.Package, error) {
	return context.readManifestFromDirs([]string{dir}, addAll, ids, filterVersion)
}

// readManifestFromDirs reads all JSON manifest files from each dir and merges
// packages with first-wins semantics keyed by install identity. Caller must
// pass dirs in priority order (top of list = highest priority); the first time
// an install identity is seen wins, later duplicates are dropped.
func (context *Core) readManifestFromDirs(dirs []string, addAll bool, ids []string, filterVersion string) ([]metadata.Package, error) {
	sources := make([]syncedSource, len(dirs))
	for i, dir := range dirs {
		sources[i] = syncedSource{Dir: dir}
	}
	return context.readManifestFromSyncedSources(sources, addAll, ids, filterVersion)
}

// readManifestFromSyncedSources reads manifest files in source-priority order,
// preserving the first row for each install identity. Conan identity includes
// user and channel, so channel variants of one id/version remain distinct;
// non-Conan rows continue to use id/version identity.
func (context *Core) readManifestFromSyncedSources(sources []syncedSource, addAll bool, ids []string, filterVersion string) ([]metadata.Package, error) {
	merged := make(map[string]metadata.Package)
	for _, src := range sources {
		dir := src.Dir
		d, err := context.system.OSOpen(dir)
		if err != nil {
			return nil, err
		}
		manifests, _ := d.Readdirnames(-1)
		d.Close()
		for _, manifest := range manifests {
			fileName := filepath.Join(dir, manifest)
			data, err := context.system.OSReadFile(fileName)
			if err != nil {
				return nil, err
			}
			var pkgsRaw []metadata.Package
			if err := json.Unmarshal(data, &pkgsRaw); err != nil {
				return nil, fmt.Errorf("JSON file %s parsing error: %w", fileName, err)
			}
			for _, pkgRaw := range pkgsRaw {
				// Older Conan manifests may not carry refs. Fill them before
				// constructing identity so old and regenerated rows deduplicate
				// under the same key.
				pkgRaw.FillMissingConanReference()
				if !pkgRaw.IsInstallable() {
					continue
				}
				// InstallIdentity removes recipe revisions and SLT flags from
				// Conan refs, while retaining user/channel. For other engines it
				// falls back to the historical id/version key.
				key := metadata.InstallIdentity(pkgRaw.InstallerType, pkgRaw.Id, pkgRaw.Version, pkgRaw.Reference)
				if _, exists := merged[key]; exists {
					// Sources and files are visited in priority order: keep the
					// first copy so higher-priority metadata remains authoritative.
					continue
				}
				if src.Source.URL != "" {
					pkgRaw.SourceUrl = src.Source.URL
				}
				merged[key] = pkgRaw
			}
		}
	}
	packages := make([]metadata.Package, 0, len(merged))
	for _, pkg := range merged {
		packages = append(packages, pkg)
	}
	// Map iteration is unordered. Deterministic output matters because some consumers
	// still select a row by id/version; sorting also puts empty user/channel
	// fields first for those callers while keeping all variants available.
	packageSortParts := func(pkg metadata.Package) metadata.InstallIdentityParts {
		parts := metadata.InstallIdentityParts{Id: pkg.Id, Version: pkg.Version}
		identity := metadata.InstallIdentity(pkg.InstallerType, pkg.Id, pkg.Version, pkg.Reference)
		if parsed, err := metadata.ParseInstallIdentity(identity); err == nil {
			parts = parsed
		}
		return parts
	}
	//The sort is there because packages is built from a Go map,
	// whose iteration order is unpredictable. Sorting makes the manifest order consistent across runs.
	sort.Slice(packages, func(i, j int) bool {
		left, right := packages[i], packages[j]
		if left.Id != right.Id {
			return left.Id < right.Id
		}
		if left.Version != right.Version {
			return left.Version < right.Version
		}
		leftParts, rightParts := packageSortParts(left), packageSortParts(right)
		if leftParts.User != rightParts.User {
			return leftParts.User < rightParts.User
		}
		if leftParts.Channel != rightParts.Channel {
			return leftParts.Channel < rightParts.Channel
		}
		// Keep malformed or otherwise unusual refs deterministic as well.
		return metadata.InstallIdentity(left.InstallerType, left.Id, left.Version, left.Reference) <
			metadata.InstallIdentity(right.InstallerType, right.Id, right.Version, right.Reference)
	})
	var filteredPackages []metadata.Package
	// Apply caller filters after sorting so every returned subset retains the
	// same deterministic ordering.
	for _, p := range packages {
		if addAll || ids == nil {
			filteredPackages = append(filteredPackages, p)
		} else if getIndex(ids, p.Id) != -1 && (filterVersion == "" || filterVersion == p.Version) {
			filteredPackages = append(filteredPackages, p)
		}
	}
	return filteredPackages, nil
}

func getIndex(ids []string, id string) int {
	if ids == nil {
		return -2
	}
	return slices.IndexFunc(ids, func(p string) bool {
		return p == id
	})
}

func createLock(lockPath string) (func(), error) {
	mutex := lockedfile.MutexAt(lockPath)
	return mutex.Lock()
}

func cleanupLock(unlock func(), lockFilename string) {
	if unlock != nil {
		unlock()
	}
	os.Remove(lockFilename)
}

func makeRecipePkg(pkg string, propsMap map[string]interface{}) (*metadata.RecipePackage, error) {
	recipePkg := metadata.RecipePackage{Id: pkg}
	for key, value := range propsMap {
		switch key {
		case "version":
			v, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf(validateErrorString, pkg, key, value)
			}
			recipePkg.Version = v
		case "prerelease":
			v, ok := value.(bool)
			if !ok {
				return nil, fmt.Errorf(validateErrorBoolean, pkg, key, value)
			}
			recipePkg.PreRelease = v
		case "force":
			v, ok := value.(bool)
			if !ok {
				return nil, fmt.Errorf(validateErrorBoolean, pkg, key, value)
			}
			recipePkg.Force = v
		case "installer":
			v, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf(validateErrorString, pkg, key, value)
			}
			recipePkg.InstallerType = v
		case "type":
			v, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf(validateErrorString, pkg, key, value)
			}
			recipePkg.PackageType = v
		case "user":
			v, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf(validateErrorString, pkg, key, value)
			}
			recipePkg.User = v
		case "channel":
			v, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf(validateErrorString, pkg, key, value)
			}
			recipePkg.Channel = v
		case "ref":
			v, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf(validateErrorString, pkg, key, value)
			}
			recipePkg.Reference = v
		case "optional":
			v, ok := value.(bool)
			if !ok {
				return nil, fmt.Errorf(validateErrorBoolean, pkg, key, value)
			}
			recipePkg.Optional = v
		case "escape":
			v, ok := value.(bool)
			if !ok {
				return nil, fmt.Errorf(validateErrorBoolean, pkg, key, value)
			}
			recipePkg.Escape = v
		default:
			return nil, fmt.Errorf("dependency %q: unknown property: %q", pkg, key)
		}
	}
	return &recipePkg, nil
}

// ReadRecipeContent func
func (context *Core) ReadRecipeContent(data []byte) (*metadata.Recipe, error) {
	// We use github.com/BurntSushi/toml here (rather than pelletier/go-toml,
	// which is used by the writer) specifically because BurntSushi's
	// MetaData.Keys() returns keys in document order regardless of value
	// shape (scalar, inline table, or inline-table-array). pelletier v1's
	// equivalent (Tree.Keys + GetPosition) does not reliably populate
	// positions for inline-table-array values like
	//   name = [{ ... }, { ... }]
	// which made dependency ordering non-deterministic.
	var raw map[string]interface{}
	meta, err := toml.Decode(string(data), &raw)
	if err != nil {
		return nil, fmt.Errorf("failed to decode recipe from bytes: %w", err)
	}

	recipe := &metadata.Recipe{
		EngineSettings: map[string]string{},
	}

	toStringSliceLocal := func(v interface{}) []string {
		arr, ok := v.([]interface{})
		if !ok {
			return nil
		}
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}

	toStringMapLocal := func(v interface{}) map[string]string {
		m, ok := v.(map[string]interface{})
		if !ok {
			return nil
		}
		out := make(map[string]string, len(m))
		for k, val := range m {
			switch tv := val.(type) {
			case string:
				out[k] = tv
			case bool:
				out[k] = fmt.Sprintf("%t", tv)
			case int64:
				out[k] = fmt.Sprintf("%d", tv)
			case float64:
				out[k] = fmt.Sprintf("%v", tv)
			}
		}
		return out
	}

	if v, ok := raw["version"].(int64); ok {
		recipe.Version = int(v)
	} else if v, ok := raw["version"].(string); ok {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return nil, fmt.Errorf("recipe version %q is invalid: %w", v, err)
		}
		recipe.Version = n
	}

	if _, ok := raw["release-stream"]; ok {
		recipe.ReleaseStreamPresent = true
		if v, ok := raw["release-stream"].(string); ok {
			recipe.ReleaseStream = v
		}
	}

	if engineRaw, ok := raw["engine"].(map[string]interface{}); ok {
		recipe.ConanRepos = toStringSliceLocal(engineRaw["conan-repos"])
		recipe.ArchiveRepos = toStringSliceLocal(engineRaw["archive-repos"])
	}

	// Iterate dependencies in the order they appear in the source file.
	// BurntSushi's meta.Keys() returns all keys in document order; we filter
	// to keys whose first part is "dependency" and pick out the second part
	// (the package id), de-duplicating because the meta keys may include
	// inline-table fields like ["dependency", "commander", "version"].
	if depRaw, ok := raw["dependency"].(map[string]interface{}); ok {
		var depIds []string
		seen := map[string]bool{}
		for _, k := range meta.Keys() {
			if len(k) < 2 || k[0] != "dependency" {
				continue
			}
			id := k[1]
			if seen[id] {
				continue
			}
			if _, present := depRaw[id]; !present {
				continue
			}
			seen[id] = true
			depIds = append(depIds, id)
		}
		// Defensive fallback: if any ids in depRaw weren't surfaced via
		// meta.Keys() for some reason, append them at the end so the
		// package isn't silently dropped.
		for id := range depRaw {
			if !seen[id] {
				depIds = append(depIds, id)
			}
		}
		for _, id := range depIds {
			depVal, ok := depRaw[id]
			if !ok {
				continue
			}
			switch v := depVal.(type) {
			case string:
				// Scalar shorthand: name = "<version>" (e.g. sdm = "~", foo = "1.2.3")
				recipe.Packages = append(recipe.Packages, metadata.RecipePackage{Id: id, Version: v})
			case map[string]interface{}:
				// Single inline table: name = { ... }
				pkg, err := makeRecipePkg(id, v)
				if err != nil {
					return nil, err
				}
				recipe.Packages = append(recipe.Packages, *pkg)
			case []interface{}:
				// Array of inline tables: name = [ { ... }, { ... } ]
				for _, item := range v {
					if m, ok := item.(map[string]interface{}); ok {
						pkg, err := makeRecipePkg(id, m)
						if err != nil {
							return nil, err
						}
						recipe.Packages = append(recipe.Packages, *pkg)
					}
				}
			case []map[string]interface{}:
				// Some TOML decoders surface arrays of tables in this concrete form.
				for _, m := range v {
					pkg, err := makeRecipePkg(id, m)
					if err != nil {
						return nil, err
					}
					recipe.Packages = append(recipe.Packages, *pkg)
				}
			default:
				return nil, fmt.Errorf("recipe, dependency %s: unknown type: %T", id, depVal)
			}
		}
	}

	if settingsRaw, ok := raw["settings"].(map[string]interface{}); ok {
		recipe.Settings = toStringMapLocal(settingsRaw)
	}

	// Walk all top-level keys looking for "[<engine>.settings]" tables. In
	// TOML, "[conan.settings]" decodes into a nested map under the top-level
	// key "conan" with a "settings" sub-table.
	reservedTopLevel := map[string]struct{}{
		"version":        {},
		"release-stream": {},
		"engine":         {},
		"dependency":     {},
		"settings":       {},
	}
	for key, val := range raw {
		if _, reserved := reservedTopLevel[key]; reserved {
			continue
		}
		sub, ok := val.(map[string]interface{})
		if !ok {
			continue
		}
		settingsVal, ok := sub["settings"]
		if !ok {
			continue
		}
		settingsMap, ok := settingsVal.(map[string]interface{})
		if !ok {
			continue
		}
		for k, v := range toStringMapLocal(settingsMap) {
			recipe.EngineSettings[key+"."+k] = v
		}
	}

	//validate recipe
	if len(recipe.Packages) == 0 {
		return nil, fmt.Errorf("Recipe: no dependencies are defined")
	}
	if err := validateRecipeEarlyGates(recipe, RecipeGateContent); err != nil {
		return nil, err
	}
	var valiateErrors strings.Builder
	for i := range recipe.Packages {
		if recipe.Packages[i].Version == "" && recipe.Packages[i].Reference == "" {
			recipe.Packages[i].Version = "~"
		}
		if recipe.Packages[i].Reference != "" && recipe.Packages[i].InstallerType == "" {
			//if reference is set = by default use Conan engine
			// TODO: this is temporary solution till we implement the generic reference regex parsing
			recipe.Packages[i].InstallerType = metadata.ConanEngine
		}
		if err := context.validateRecipePackage(&recipe.Packages[i]); err != nil {
			valiateErrors.WriteString(err.Error() + "\n")
		}
	}
	if valiateErrors.Len() > 0 {
		return nil, fmt.Errorf("recipe is not valid:\n%s", valiateErrors.String())
	}

	return recipe, nil
}

// ReadRecipeFile func
func (context *Core) ReadRecipeFile(fileName string) (*metadata.Recipe, error) {
	if context.system.OSIsNotExist(fileName) {
		return nil, fmt.Errorf("File not found: %s", fileName)
	}
	data, err := context.system.OSReadFile(fileName)
	if err != nil {
		return nil, err
	}
	return context.ReadRecipeContent(data)
}

// SaveRecipeFile writes a recipe file. A .lock filename is rejected; lock files are written by SaveLockFile.
func (context *Core) SaveRecipeFile(fileName string, recipe *metadata.Recipe) error {
	if strings.EqualFold(filepath.Ext(fileName), ".lock") {
		return fmt.Errorf("SaveRecipeFile does not accept a .lock file: %s", fileName)
	}
	return context.writeRecipeContent(fileName, recipe)
}

// writeRecipeContent creates fileName and writes recipe as TOML exactly as given.
// It does not check the filename, sort packages, or drop fields.
func (context *Core) writeRecipeContent(fileName string, recipe *metadata.Recipe) error {
	readFile, err := context.system.OSCreate(fileName)
	if err != nil {
		return fmt.Errorf("Error while creating lock file %s: %w", fileName, err)
	}
	defer readFile.Close()

	var sb strings.Builder

	// keyNeedsQuoting reports whether a TOML bare-key needs to be quoted.
	// Bare keys may contain only [A-Za-z0-9_-]; anything else (e.g. a dot
	// in "compiler.version") must be quoted.
	keyNeedsQuoting := func(s string) bool {
		if s == "" {
			return true
		}
		for _, c := range s {
			if !(c >= 'A' && c <= 'Z') && !(c >= 'a' && c <= 'z') &&
				!(c >= '0' && c <= '9') && c != '_' && c != '-' {
				return true
			}
		}
		return false
	}
	formatKey := func(k string) string {
		if keyNeedsQuoting(k) {
			return fmt.Sprintf("%q", k)
		}
		return k
	}

	// Schema version is an integer (spec: version=0). Always emit it so locks/recipes
	// round-trip with an explicit schema version, including 0.
	fmt.Fprintf(&sb, "version = %d\n", recipe.Version)
	if recipe.ReleaseStream != "" {
		fmt.Fprintf(&sb, "release-stream = %q\n", recipe.ReleaseStream)
	}
	sb.WriteString("\n")

	if len(recipe.Packages) > 0 {
		sb.WriteString("[dependency]\n")

		// formatPkg renders a single RecipePackage as an inline TOML table.
		formatPkg := func(pkg metadata.RecipePackage) string {
			fields := make([]string, 0, 10)
			if pkg.Version != "" {
				fields = append(fields, fmt.Sprintf("version = %q", pkg.Version))
			}
			if pkg.User != "" {
				fields = append(fields, fmt.Sprintf("user = %q", pkg.User))
			}
			if pkg.InstallerType != "" {
				fields = append(fields, fmt.Sprintf("installer = %q", pkg.InstallerType))
			}
			if pkg.PreRelease {
				fields = append(fields, "prerelease = true")
			}
			if pkg.Channel != "" {
				fields = append(fields, fmt.Sprintf("channel = %q", pkg.Channel))
			}
			if pkg.Force {
				fields = append(fields, "force = true")
			}
			if pkg.PackageType != "" {
				fields = append(fields, fmt.Sprintf("type = %q", pkg.PackageType))
			}
			if pkg.Reference != "" {
				fields = append(fields, fmt.Sprintf("ref = %q", pkg.Reference))
			}
			if pkg.CompatibleVersion != "" {
				fields = append(fields, fmt.Sprintf("compatibleVersion = %q", pkg.CompatibleVersion))
			}
			if pkg.Optional {
				fields = append(fields, "optional = true")
			}
			if pkg.Escape {
				fields = append(fields, "escape = true")
			}
			return "{" + strings.Join(fields, ", ") + "}"
		}

		// Group packages by Id while preserving the order of first appearance,
		// so each id appears exactly once on its own line. Multi-version ids
		// (e.g. slc-cli) become a single key whose value is an array of
		// inline tables: "id = [{...}, {...}]". Single-version ids use a scalar
		// version string or one inline table (not a 1-element array).
		var orderedIds []string
		grouped := map[string][]metadata.RecipePackage{}
		for _, pkg := range recipe.Packages {
			if _, exists := grouped[pkg.Id]; !exists {
				orderedIds = append(orderedIds, pkg.Id)
			}
			grouped[pkg.Id] = append(grouped[pkg.Id], pkg)
		}

		// recipePkgNeedsInlineTable is true when a single dependency must be
		// written as { ... } rather than the version-only scalar "id = \"ver\"".
		recipePkgNeedsInlineTable := func(pkg metadata.RecipePackage) bool {
			return pkg.User != "" || pkg.InstallerType != "" || pkg.PreRelease ||
				pkg.Channel != "" || pkg.Force || pkg.PackageType != "" ||
				pkg.Reference != "" || pkg.CompatibleVersion != "" || pkg.Optional ||
				pkg.Escape || pkg.Version == ""
		}

		for _, id := range orderedIds {
			pkgs := grouped[id]
			if len(pkgs) == 1 {
				// Single-package id: scalar version or one inline table (not a 1-element array).
				//   id = "~"
				//   id = { version = "~", installer = "conan" }
				pkg := pkgs[0]
				if !recipePkgNeedsInlineTable(pkg) {
					fmt.Fprintf(&sb, formatKeyStr, formatKey(id), pkg.Version)
				} else {
					fmt.Fprintf(&sb, formatKeyRaw, formatKey(id), formatPkg(pkg))
				}
			} else {
				// Multi-package id spans multiple lines, each pkg on its own line:
				//   id = [
				//     { ... },
				//     { ... },
				//   ]
				fmt.Fprintf(&sb, formatKeyArrayOpen, formatKey(id))
				for _, pkg := range pkgs {
					fmt.Fprintf(&sb, "    %s,\n", formatPkg(pkg))
				}
				sb.WriteString("  ]\n")
			}
		}
		sb.WriteString("\n")
	}

	if len(recipe.ConanRepos) > 0 || len(recipe.ArchiveRepos) > 0 {
		sb.WriteString("[engine]\n")
		writeRepos := func(name string, repos []string) {
			if len(repos) == 0 {
				return
			}
			fmt.Fprintf(&sb, formatKeyArrayOpen, name)
			for _, repo := range repos {
				fmt.Fprintf(&sb, "    %q,\n", repo)
			}
			sb.WriteString("  ]\n")
		}
		writeRepos("conan-repos", recipe.ConanRepos)
		writeRepos("archive-repos", recipe.ArchiveRepos)
		sb.WriteString("\n")
	}

	if len(recipe.EngineSettings) > 0 {
		grouped := map[string]map[string]string{}
		for fullKey, value := range recipe.EngineSettings {
			dot := strings.Index(fullKey, ".")
			if dot <= 0 {
				continue
			}
			eng := fullKey[:dot]
			k := fullKey[dot+1:]
			if grouped[eng] == nil {
				grouped[eng] = map[string]string{}
			}
			grouped[eng][k] = value
		}
		engineNames := make([]string, 0, len(grouped))
		for eng := range grouped {
			engineNames = append(engineNames, eng)
		}
		sort.Strings(engineNames)

		for _, engine := range engineNames {
			fmt.Fprintf(&sb, "[%s.settings]\n", engine)
			keys := make([]string, 0, len(grouped[engine]))
			for k := range grouped[engine] {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(&sb, formatKeyStr, formatKey(k), grouped[engine][k])
			}
			sb.WriteString("\n")
		}
	}

	if len(recipe.Settings) > 0 {
		sb.WriteString("[settings]\n")
		keys := make([]string, 0, len(recipe.Settings))
		for k := range recipe.Settings {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&sb, formatKeyStr, formatKey(k), recipe.Settings[k])
		}
		sb.WriteString("\n")
	}

	if _, err := context.system.FileWrite(readFile, []byte(sb.String())); err != nil {
		return fmt.Errorf("SaveToFileToml: failed to write recipe file %q: %w", fileName, err)
	}
	return nil
}

// SetProgressInfo func
func (context *Core) SetProgressInfo(pi *metadata.ProgressInfo) error {
	context.progressInfo = pi
	return context.engineManager.SetProgressInfo(context.progressInfo)
}

func (context *Core) readPkgTypesFromAssets() ([]metadata.PkgTypes, error) {
	pkgTypesFilename, err := context.assets.SyncAssetByType("assetsPkgTypes")
	if err != nil {
		return nil, fmt.Errorf("failed to get pkg types asset: %w", err)
	}
	var pkgTypes []metadata.PkgTypes
	data, err := context.system.OSReadFile(pkgTypesFilename)
	if err != nil {
		return nil, fmt.Errorf("failed to read pkg types asset file %s: %w", pkgTypesFilename, err)
	}
	if err := json.Unmarshal(data, &pkgTypes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal pkg types asset file %s: %w", pkgTypesFilename, err)
	}
	return pkgTypes, nil
}

func (context *Core) lockCleanUp() error {
	sb := strings.Builder{}
	if context.fileLock != nil {
		if err := context.fileLock.Unlock(); err != nil {
			errStr := fmt.Sprintf("Error fileUnlock %s: %v", context.lockFileName, err)
			context.progressInfo.ReportProgess(errStr)
			sb.WriteString(errStr + "\n")
		}
		// NOTE: do NOT delete the lock file after unlocking. flock(2) on POSIX
		// binds the lock to the inode behind an open file description; unlinking
		// the path between releases lets the next opener create a brand-new
		// inode and acquire its own "exclusive" lock concurrently with anyone
		// still holding the previous inode -- silently breaking mutual
		// exclusion. Leaving an empty core.lock file in GlobalSltDir() is harmless.
	}
	if sb.Len() > 0 {
		return errors.New(sb.String())
	}
	return nil
}

/*
postProcessManifestResources is currently unused by production SLT code.

It is retained with its tests for a potential future manifest post-processing
flow. Any future caller must provide the active installation's Conan home; it
must not derive a target from the user-home directory.

@param manifestDirPath - path to directory with manifest resources, i.e. <active-slt-dir>/assets/<hash>/manifests
@param conanHomeDir - active installation's Conan home directory
@return any error during action; nil if no error
* /
func postProcessManifestResources(manifestDirPath string, conanHomeDir string) error {

	copyErr := copyConanRemotesJson(manifestDirPath, conanHomeDir)
	if copyErr != nil {
		return copyErr
	}

	return nil
}

const MANIFEST_REMOTES_DIRNAME string = "remotes"
const MANIFEST_REMOTES_CONAN_FILENAME string = "conan-remotes.json"
const CONAN_REMOTES_FILENAME string = "slt-remotes.json"

var (
	copyConanRemotesOsMkdirAll = os.MkdirAll
	copyConanRemotesOsOpen     = os.Open
	copyConanRemotesOsCreate   = os.Create
	copyConanRemotesIoCopy     = io.Copy
)

/*
copyConanRemotesJson is currently unused by production SLT code.

It is the implementation for the retained post-processing helper above.
Any future caller must pass the active installation's Conan home.

NB: this should be called after manifest files have been updated. this
ensures that remotes.json used to generate conan-manfiest.json is provided
to user environment for executing conan commands

@param manifestDirPath - path to directory with manifest files, i.e. <active-slt-dir>/assets/<hash>/manifests
@param conanHomeDir - active installation's Conan home directory
@return any error while copying file; nil if no error
* /
func copyConanRemotesJson(manifestDirPath string, conanHomeDir string) error {
	// confirm 'remotes' dir exists
	remotesDir := filepath.Join(filepath.Dir(manifestDirPath), MANIFEST_REMOTES_DIRNAME)
	remotesDirInfo, remotesDirErr := os.Stat(remotesDir)
	if remotesDirErr != nil {
		errMsg := "Warning! skip create copy of slt-remotes.json. failed to get remotes directory at '%s'. Error: %v"
		logger.LogError(errMsg, remotesDir, remotesDirErr)
		return nil
	}

	if remotesDirInfo.IsDir() {
		// create source path to 'remotes/conan-remotes.json'
		sourceJsonPath := filepath.Join(remotesDir, MANIFEST_REMOTES_CONAN_FILENAME)

		if conanHomeDir == "" {
			logger.LogError("Warning! skip create copy of slt-remotes.json. active Conan home directory is empty")
			return nil
		}

		// The remotes file belongs to the active installation's Conan home.
		targetJsonPath := filepath.Join(conanHomeDir, CONAN_REMOTES_FILENAME)
		targetJsonParentPath := filepath.Dir(targetJsonPath)
		targetJsonParentPathErr := copyConanRemotesOsMkdirAll(targetJsonParentPath, 0777)
		if targetJsonParentPathErr != nil {
			errMsg := "Warning! skip create copy of slt-remotes.json. failed to make parent directories for slt-remotes.json at '%s'. Error: %v"
			logger.LogError(errMsg, targetJsonPath, targetJsonParentPathErr)
			return nil
		}

		// open source file for reading content
		sourceJsonFile, sourceJsonPathErr := copyConanRemotesOsOpen(sourceJsonPath)
		if sourceJsonPathErr != nil {
			errMsg := "Warning! skip create copy of slt-remotes.json. failed to open source conan-remotes.json at '%s'. Error: %v"
			logger.LogError(errMsg, sourceJsonPath, sourceJsonPathErr)
			return nil
		}
		defer sourceJsonFile.Close()

		// create target file for writing content
		targetJsonFile, targetJsonFileErr := copyConanRemotesOsCreate(targetJsonPath)
		if targetJsonFileErr != nil {
			errMsg := "Warning! skip create copy of slt-remotes.json. failed to create target slt-remotes.json at '%s'. Error: %v"
			logger.LogError(errMsg, targetJsonPath, targetJsonFileErr)
			return nil
		}
		defer targetJsonFile.Close()

		// copy content from source file to target file
		_, copyErr := copyConanRemotesIoCopy(targetJsonFile, sourceJsonFile)
		if copyErr != nil {
			errMsg := "failed to copy remotes.json. Error: %v"
			return fmt.Errorf(errMsg, copyErr)
		}
		// report status
		logger.Log("Copied conan remotes.json. Source: %v / Target: %v", sourceJsonPath, targetJsonPath)

	} else {
		return fmt.Errorf("remotes directory not found at '%v'", manifestDirPath)
	}

	return nil
}
*/

// global test var - set user home dir for tests
var testUserHomeDirPath string = ""

/*
Get user home directory
@return pair - on success, string set to user home dir
path and nil for error; on failure, empty string for
user home dir and and error indicating failure
*/
func getUserHomeDirPath() (string, error) {
	userHomeDir := ""
	var userHomeDirErr error

	// use temp dir for unit tests
	if len(testUserHomeDirPath) > 0 {
		return testUserHomeDirPath, nil
	}

	userHomeDir, userHomeDirErr = os.UserHomeDir()
	if userHomeDirErr != nil {
		return "", userHomeDirErr
	}
	return userHomeDir, nil
}

// SetSltVersion func
// stores the current version of SLT executable
func (context *Core) SetSltVersion(version string) {
	context.sltVersion = version
	if context.engineManager != nil {
		context.engineManager.SetSltVersion(version)
	}
}

var useForTest = false

func isTestEnvironment(exe string) bool {
	if useForTest {
		return true
	}
	if os.Getenv("UNIT_TESTING_ACTIVE") == "1" {
		return true
	}
	baseName := filepath.Base(exe)
	if strings.Contains(baseName, "test") || strings.Contains(baseName, "_debug_") {
		return true
	}
	return false
}

func setSettingsInEngineParams(engine string, engineParams *enginesapi.EngineParams, userRecipe *metadata.Recipe) {
	if userRecipe == nil {
		return
	}
	if len(userRecipe.Settings) == 0 && len(userRecipe.EngineSettings) == 0 {
		return
	}
	settings := []string{}
	for name, value := range userRecipe.Settings {
		if slices.Contains(metadata.SltCoreSettings, name) {
			continue
		}
		settings = append(settings, fmt.Sprintf("%s=%s", name, value))
	}
	engineSettings := userRecipe.GetEngineSettings(engine)
	for name, value := range engineSettings {
		settings = append(settings, fmt.Sprintf("%s=%s", name, value))
	}
	if len(settings) > 0 {
		engineParams.Settings = settings
	}
}
