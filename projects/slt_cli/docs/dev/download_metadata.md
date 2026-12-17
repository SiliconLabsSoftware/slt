# `slt download` metadata design

`slt download` fetches one or more metadata paths from Conan packages without installing them. Core resolves nothing from the local package database and never installs: it uses the remote manifest only to confirm each package is a Conan package, then hands the user's refs to the Conan engine. The Conan engine resolves `@silabs`, omits a recipe revision unless the caller supplied one, picks a remote, skips `conan slt download-metadata` when the metadata is already in the Conan cache, and returns the metadata directory for each ref.

Code:

- CLI: [`slt_cli/cmd/download.go`](../../cmd/download.go)
- MCP: [`slt_cli/mcp/handlers.go`](../../mcp/handlers.go) `handleDownload`
- Core: [`slt_core/commands/download.go`](../../../slt_core/commands/download.go)
- Conan engine: [`slt_engines/conan_engine/cmd/download.go`](../../../slt_engines/conan_engine/cmd/download.go)
- Custom Conan command: [`slt-conan-config/extensions/commands/cmd_slt.py`](../../../slt-conan-config/extensions/commands/cmd_slt.py) `slt download-metadata`
- Engine command template: `download` in [`slt_engines/conan_engine/conan_engine.json`](../../../slt_engines/conan_engine/conan_engine.json)

## Flow

```mermaid
flowchart TD
  userRef[User refs id/version ...] --> manifest[Core: readManifest once]
  manifest --> installer[Core: SearchManifestEngine with SearchClosest per ref]
  installer -->|not conan or not found| fail[Error]
  installer -->|conan| stream[Core: apply --release-stream channel to stream-aware refs]
  stream --> engine[Conan engine DownloadMetadata with all refs]
  engine --> list["conan list pkg/version@silabs -r=*"]
  list --> pick[Highest version on first remote, or on any remote with --check-updates]
  pick --> cacheCheck["conan cache path ref --folder metadata; is metadataPath present?"]
  cacheCheck -->|hit| hitDir[Reuse cached directory]
  cacheCheck -->|miss| pkglist[Add ref to the package file under that remote]
  pkglist --> download["conan slt download-metadata --package-file pkglist.json --metadata-path path"]
  download --> cachePath["conan cache path ref --folder metadata"]
  hitDir --> result[Engine map: caller ref to directory]
  cachePath --> result
  result --> core[Core map: id/version to metadataResultPath]
```

## CLI

```text
slt download [id id ...] --path <package_path> [--file <recipe>] [--release-stream <stream>] [--engine conan] [--json] [--use-unc]
```

- `--path` / `-p` (required): the metadata path inside the package, for example `demos/brd2601b/ml_blink.s37` or `studio/*`.
- `--file` / `-f`: a recipe (`pkg.slt`) whose dependencies are the packages to download. See [Recipe file](#recipe-file).
- `--release-stream`: forwarded to Core as `metadata.ArgReleaseStream`. See [`--release-stream`](#--release-stream).
- `--engine` / `-e`: forwarded as `metadata.ArgEngine`. Only `conan` is accepted; it skips the manifest installer check. See [Installer check](#installer-check).
- `--settings` / `-s` (hidden): path to a local settings file. When set, the file is loaded with `utilAPI.LoadSettings`; otherwise `utilAPI.GetSettings()` is used. The result is forwarded as `metadata.ArgSettings`.
- `--json` and `--use-unc` are root persistent flags forwarded as `metadata.ArgJsonOutput` and `metadata.UseUnc`.

Refs are validated with `utilAPI.ValidateRefs` before Core is called. Refs together with `--file` fail with `package references cannot be combined with --file`. With neither refs nor `--file` the command behaves like `slt install`: it uses `{cwd}/pkg.slt`. In human-readable mode it prints `No package references nor file supplied. Using local directory pkg.slt`. With `--json` that notice is omitted so stdout stays a single JSON document.

The CLI forwards the recipe path as `metadata.ArgRecipeFile`. `metadata.ArgFileName` stays the `--path` metadata path.

The CLI sets no check-updates argument. Core honours `metadata.ArgCheckUpdates` when a caller passes it in `Args` (see [Check updates](#check-updates)), but `slt download` has no `--check-updates` flag.

## MCP

`handleDownload` collects `input.Refs` plus `input.Package` and requires `input.FileName`. It calls `coreAPI.DownloadMetadata` with only `ArgJsonOutput: true`, `ArgRefs`, and `ArgFileName`. The `Engine` and `CheckUpdates` fields on `SLTInput` are not forwarded for download (their schema comments still list download; install uses them), and MCP has no release-stream input.

## Core

`Core.DownloadMetadata(args)` extracts `ArgRefs`, `ArgRecipeFile`, `UseUnc`, `ArgJsonOutput`, `ArgFileName`, `ArgReleaseStream`, `ArgEngine`, and `ArgCheckUpdates`, rejects an `ArgEngine` other than `conan` (`engine %s is not supported for download, only conan is supported`), converts the metadata path with `ConvertToFromUnc`, builds one `downloadTarget{ref, installer}` per package, and calls `downloadMetadataTargets`. `doDownloadMetadata(refs, ...)` wraps plain refs into targets with no installer.

### Recipe file

With `ArgRecipeFile` set, Core reads the recipe with `ReadRecipeFile` (a missing file is `File not found: <path>`; refs together with a recipe file are `package references cannot be combined with a recipe file`). Each `dependency` becomes a target:

- The ref is `engine_data.CreateEngineReference(conan, pkg)`: the package `ref` when set, otherwise `MakeRef()` (id, version, user, channel and the `|prerelease`, `|force`, `|escape`, `|tool-requires` qualifiers). Targets keep recipe order.
- The recipe `release-stream` is used when no `--release-stream` was given; a non-empty `--release-stream` wins. The stream is then applied as in [`--release-stream`](#--release-stream).
- The package `installer` is honoured: `conan` skips the manifest lookup, any other value fails with `unsupported installer type: <type>, download is supported for Conan packages only`, and an empty one uses the manifest as for plain refs. `--engine conan` overrides every package installer.
- `[settings]`, `[<engine>.settings]`, and `conan-repos` are not applied: metadata download resolves no dependencies and the Conan `download` command has no settings argument.

`downloadMetadataTargets(targets, metadataPath, isJson, useUnc, engineOverride, checkUpdates, releaseStream)`:

1. Loads the manifest once with `readManifest(nil, "")` before the per-ref loop. A failure is `failed to read manifest: ...`.
2. For each target, parses the ref with `metadata.MakeReсipeFromRef`. Then either skips the manifest check (`engineOverride == conan` or a target installer of `conan`), rejects another target installer, or calls `findInstallerForRef`.
3. Applies `--release-stream` to the ref when applicable and records the resulting engine ref.
4. Prints `Using release-stream: <stream>` through `progressInfo` in human-readable mode when a stream was given.
5. Checks cancellation, then `engineManager.GetEngines(conan, manifest)`.
6. Builds `EngineOptions`: `showprogress: true` unless `--json`; `checkupdates: true` when `ArgCheckUpdates` was set. `relstream` is never set.
7. Takes the core lock (`lockCoreFn`, with `lockCleanUp` deferred) and calls `engineInfo[0].API.DownloadMetadata(engineRefs, metadataPath, engineOptions, remoteFiles)` once with every ref. `remoteFiles` comes from `remoteFilesForEngine(conan)`. If the engine fails, Core adds `failed to download metadata: ` and keeps the original line breaks in both output modes.
8. Maps the engine result (keyed by the engine ref) back to `id/version` keys. A missing key is `download result missing path for <ref>`. Each directory is converted with `ConvertToFromUnc` and then passed through `metadataResultPath`.
9. Returns the map as JSON with `--json`; otherwise prints each key in cyan and the path indented below it, and returns `""`.

There is no local-package lookup and no install fallback. `locateFn`, `installFn`, and `installMetadataPkgs` no longer exist.

### Installer check

`findInstallerForRef(manifest, recipe)` calls

```go
metadata.SearchManifestEngine(manifest, recipe.Id, recipe.ManifestSearchVersion(), recipe.ManifestSearchAllowPrerelease(), metadata.SearchClosest())
```

so download uses the same version matching as install (exact, `~`, `~1.2`, `|prerelease`; see [search-dev.md](search-dev.md)) plus `SearchClosest()`: a version the manifest does not list resolves to the greatest listed version that does not exceed it. Download then requires that entry's `InstallerType` to be `conan`; anything else is `unsupported installer type: <type>, download is supported for Conan packages only`. A missing id or an empty installer type surfaces the `SearchManifestEngine` error unchanged.

The check is per ref, so an id published on Conan at one version and on another installer at a newer version downloads when the ref selects the Conan version and fails when it selects the other one. `--engine conan` bypasses the check entirely (the manifest is still read because `GetEngines` needs it).

### Check updates

`ArgCheckUpdates` becomes the `checkupdates` engine option, which `conan_engine.json` turns into `--check-updates` on the engine binary. It changes only remote selection in the Conan engine (see [Remote selection](#remote-selection)).

### `--release-stream`

Core applies the stream with the same helpers `apack_engine.GetDependencies` uses for a recipe `release-stream` on install (`engine_data.BuildStreamAwareIndex`, `ResolveRecipePackageReleaseStream`, `CreateEngineReference`):

- The stream is trimmed; empty or whitespace is ignored.
- Only packages that are stream-aware in the manifest (non-empty `sltPropertyMap.releaseStream` for the id) get the stream as their Conan channel, e.g. `aiml/3.0.1` becomes `aiml/3.0.1@silabs/2026-12`. An explicit user is kept: `aware/1.0.0@acme` becomes `aware/1.0.0@acme/2026-12`.
- Packages that are not stream-aware are passed through unchanged.
- A ref with `|escape` is left unchanged.
- Unlike install, a channel the user typed is kept: `aiml/3.0.1@silabs/2027-06` is not rewritten.
- Conan never receives `--release-stream`; the `relstream` engine option is not set. The rewritten ref is what the engine receives and what keys its result map, while the Core output stays keyed by `id/version`.

### Result path

`metadataResultPath(metadataDir, metadataPath)` returns the path reported to the caller:

- A concrete path such as `demos/a.s37` gives `<dir>/demos/a.s37`.
- A path containing `*` returns the directory before the first segment containing `*`: `studio/*` gives `<dir>/studio`, `studio/board/*` gives `<dir>/studio/board`, `*` gives `<dir>`. The result never contains `*`.

## Conan engine

The engine binary's `download` command takes `--ref` (a `;`-separated list), `--metadata`, optional `--remote-files`, `--show-progress`, `--check-updates`, and `--release-stream`. `executeDownloadCmd` initializes the Conan home, restores remotes from backup if needed, temporarily merges `remotes.json` (from `--remote-files` when given), runs `doExecuteDownloadList`, and always restores the original `remotes.json`. The result is printed as JSON keyed by each caller-supplied ref piece.

`doExecuteDownloadList(refs, metadataFilename)`:

### List query

`metadataListQuery(ref)` parses the ref with `ParseConanRefs`, applies the engine's own `--release-stream` to refs without a channel (unused from `slt download`, which never passes it), and builds the `conan list` pattern with `getPkgId`:

- A missing user becomes `silabs`.
- A missing recipe revision is omitted. `conan slt download-metadata` resolves the latest revision.
- Version ranges use the same conversion as install: `pkg/1.0.0` is `pkg/1.0.0@silabs`, `aiml/~1.3` is `aiml/[~1.3]@silabs`, `pkg/~` is `pkg/[>0]@silabs`, `pkg/~1.3|prerelease` is `pkg/[~1.3,include_prerelease]@silabs`.
- An explicit user, channel, or `#revision` is kept: `pkg/1.0.0@user#abc123` is unchanged.

### Remote selection

`findRemoteEntryForRef(query, checkUpdates)` runs `conan list <query> -r=* --format json -vquiet` and decodes it with `conanListResult`, which preserves the remote order Conan printed. Remotes that report an `error` are skipped. Within a remote every recipe reference key is considered and the highest version wins (`compareConanVersions`: numeric segments compare as integers, a release is newer than the same version with a prerelease suffix).

- `checkUpdates == false`: stop at the first remote that hosts the package and use its highest version.
- `checkUpdates == true`: search every remote; a later remote replaces the current pick only when its version is strictly higher, so equal versions keep the first remote.

It returns the remote name, the package reference key (for example `aiml/3.0.1@silabs`), and that entry's body (the `revisions` object, when Conan returned one). No match on any remote is `no package found for <query> on any remote`.

### Cache check

`cachedMetadataDir(pkgRef, metadataFilename)` runs `conan cache path <pkgRef> --folder metadata` with the reference `conan list` returned and checks `metadataPresent` in that directory. Any `conan cache path` error is a miss, not a command error. A hit records the cached directory and skips the download for that ref.

`metadataPresent(metadataDir, metadataPath)` presence rules:

- A concrete path such as `demos/brd2601b/ml_blink.s37` is a hit only when that regular file exists.
- A path containing `*` is a Conan pattern, not a filepath glob (in Conan, `*` matches files and folders recursively). `metadataWildcardBase` takes the path before the first segment containing `*` (`studio/*` gives `studio`, `studio/board/*` gives `studio/board`, `*` gives the metadata directory). It is a hit when at least one regular file exists anywhere under that directory. A missing directory, an empty directory, or only empty subdirectories is a miss. `filepath.Glob` and `filepath.Match` are not used. A newer remote file under that directory is not detected while anything is already there.

The conan engine module only imports `slt_libs/logger`, so the `*` base rule is implemented twice: `metadataWildcardBase` in the engine and `metadataResultPath` in Core. Their tests use the same examples so they cannot drift.

### Download

Only misses go into the package file, grouped by remote: `{ "<remote>": ["<pkgRef>", ...] }`. The file is written under `<CONAN_HOME>/temp` (`writeDownloadPkgList`; `os.TempDir` is avoided because it has failed with permission errors on macOS) and removed afterwards. If every ref hits the cache, `conan slt download-metadata` is not run at all.

The engine runs one command for every remote in that file. Remote names are sorted only for the progress line.

```text
conan slt download-metadata --metadata-path <metadataFilename> --package-file <pkglist.json> -vquiet
```

The metadata path is passed unchanged, including `*`. `--force` is not passed: the engine already omitted cache hits, and `download-metadata` skips a ref whose metadata prefix is already cached. The command's stdout path list is not used. A miss still resolves its directory with `conan cache path` after the download.

### Result

For each ref: a hit reuses the directory from the cache check; a miss runs `searchConanCache(pkgRef)` (`conan cache path <pkgRef> --folder metadata`) after the download. A `Recipe ... not found` error becomes `the search path <ref> was not found for <ref>`. The result is a JSON map from the caller-supplied ref to the metadata directory, which `apackEngine.DownloadMetadata` decodes and returns to Core.

Progress lines (`searching remote for <ref>...`, `downloading metadata from <remote>...` with every remote name from the package file, `checking Conan Cache for <ref>...`, and the final done marker) are printed only with `--show-progress`.

## Tests

- Core [`slt_core/commands/download_test.go`](../../../slt_core/commands/download_test.go): argument extraction and wrong-type cases, `--engine conan` override, `ArgCheckUpdates` forwarding, per-ref installer resolution (`TestDownloadInstallerForRef`, including closest-version and prerelease cases), release-stream rewriting, multi-ref batches, `GetEngines` and engine download errors, `metadataResultPath`, and the recipe file (`TestDownloadMetadata_RecipeFile*`: recipe refs and order, recipe vs CLI release-stream, per-package installer, missing file, refs plus recipe, wrong type).
- CLI [`slt_cli/cmd/download_test.go`](../../cmd/download_test.go): flag forwarding for `--path`, `--engine`, `--release-stream`, settings, and multiple refs, plus `--file`, the `{cwd}/pkg.slt` default, and `--file` with refs.
- MCP [`slt_cli/mcp/handlers_test.go`](../../mcp/handlers_test.go) `TestHandleDownload`: only refs, file name, and JSON output are passed to Core.
- Conan engine [`slt_engines/conan_engine/cmd/download_test.go`](../../../slt_engines/conan_engine/cmd/download_test.go): `metadataListQuery`, remote order and highest-version selection with and without `--check-updates`, cache hit skipping `conan slt download-metadata`, cache errors still downloading, only misses in the package file, `*` passed through to Conan, `metadataWildcardBase`, and `metadataPresent`.

Fixtures use `slttestlib.TempDir(t)`; fake `conan cache path` results point at directories created under it.
