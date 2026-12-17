# Manifest packages with the same `id` and `version`: affected use cases

## Background

**This is new manifest content, added only recently.** Earlier manifests never had two packages with the same `id` and `version`.

The Conan manifest can now contain two or more packages with the same `id` and `version`. Every field is the same except the content of `sltPropertyMap`, and the difference is the `releaseStream` value:

- one row may have no `releaseStream`;
- one or more other rows may each have a different `releaseStream`.

Example from the current production manifest (`~/.silabs/slt/assets/752dbcff59d963a1/manifest/conan-manifest.json`):

```json
{ "id": "boards_efr32xg2b", "installerType": "conan", "version": "1.1.0", "packageType": "sdk", "compatibleVersion": "ANY",
  "sltPropertyMap": { "compatibleVersion": "ANY", "packageType": "sdk", "subPackage": "False" } },
{ "id": "boards_efr32xg2b", "installerType": "conan", "version": "1.1.0", "packageType": "sdk", "compatibleVersion": "ANY",
  "sltPropertyMap": { "compatibleVersion": "ANY", "packageType": "sdk", "releaseStream": "2026-12", "subPackage": "False" } }
```

These rows are different Conan packages. The first is `boards_efr32xg2b/1.1.0@silabs` and the second is `boards_efr32xg2b/1.1.0@silabs/2026-12`. The manifest row has no field for the Conan channel. The only trace of the channel is `sltPropertyMap.releaseStream`, which `conan_engine list --release-stream` fills in from the channel.

Until now SLT has assumed, in many places, that `id` + `version` identifies exactly one manifest package. Code matches manifest rows by `id/version`, takes the first match, or copies `sltPropertyMap` from whichever row it finds. With the new content that assumption no longer holds. The table below lists every command and use case we found that is affected.

### Size of the change in the current manifest

- 58 `id/version` pairs are duplicated and differ only in `sltPropertyMap.releaseStream`.
- Most pairs have 2 rows. Some have 3, for example `sidewalk/2.8.1-alpha.1` with no stream, `sisdk_2025.12`, and `sisdk_2025.12.2_sidewalk_2.8.1`.
- Some pairs have two different non-empty streams and no row without a stream, for example `rail_internal/3.1.0-alpha.1` and `sidewalk_sample_app/1.0.1-alpha.1`.
- Affected `2026-12` packages: `base_sdk`, `boards`, `boards_efr32xg2b`, `boards_internal`, `bootloader`, `bootloader_internal`, `cmsis`, `cmsis_dsp`, `cmsis_internal`, `coremark`, `cpc_extra`, `cpc_extra_tests`, `freertos`, `freertos_internal`, `mbedtls`, `micriumos`, `micriumos_internal`, `platform_core`, `platform_core_internal`, `platform_riscv_internal`, `printf`, `rtos_benchmark_internal`, `rv2_framework_internal`, `security_libcryptosoc`, `security_sxsymcrypt`, `security_tfm`, `segger`, `unity_internal`, `unity_test_framework`, `usb`, `usb_internal`.
- Other affected streams: `connect_stack` (`connect_stack_4.2`, `26q2`, …), the `rail_*` / `protocol_user_sequencer_internal` task and bugfix streams, and `sidewalk` / `sidewalk_sample_app` (`sisdk_2025.12…`).

To list the duplicates in a synced manifest:

```bash
python -c "import json,collections;p=json.load(open(r'%USERPROFILE%\.silabs\slt\assets\752dbcff59d963a1\manifest\conan-manifest.json'));d=collections.defaultdict(list);[d[(x['id'],x['version'])].append((x.get('sltPropertyMap') or {}).get('releaseStream')) for x in p];[print(k,v) for k,v in d.items() if len(v)>1]"
```

The GUI (through the local web server) and `slt mcp` call the same Core commands as the CLI. Every CLI case below therefore also applies to them, unless a row says otherwise.

## Common setup for the repro steps

- The production Conan manifest above is synced (`slt list` refreshes it).
- `pkg.slt`:

```toml
version = 1
release-stream = "2026-12"

[dependency]
platform_internal  = {version = "6.2.0", installer = "conan", channel = "feature_release-stream-channels", prerelease = true}
boards_efr32xg2b   = {version = "1.1.0", installer = "conan", channel = "feature_release-stream-channels", prerelease = true}
platform_efr32xg2b = {version = "1.2.0", installer = "conan", channel = "feature_release-stream-channels", prerelease = true}

[engine]
conan-repos = ["https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production"]
```

- Conan refs that SLT sends to the engine are logged in `~/.silabs/logs/slt/sltconan.log`, on the `Begin Dependencies command … Refs:` line.

## Affected use cases

| # | Use case | Repro steps | Source | Status |
|---|----------|-------------|--------|------|
| 1 | **Release-stream aware manifest search failed.** This is the case where the duplicates were first found. On a recipe install with `release-stream`, SLT must put every stream-aware package on the stream channel. A package is stream-aware when any manifest row for its id has `releaseStream`. While loading, SLT merges manifest rows by `id/version` and keeps the first row it sees (`readManifestFromSyncedSources`). For `boards_efr32xg2b/1.1.0` that is the row without `releaseStream`. The row with the stream is dropped, so the package is not treated as stream-aware and its recipe channel is kept. | 1. Run `slt install -f pkg.slt` with no sibling `pkg.lock`.<br>2. **Actual:** `could not compute dependencies: conan engine dependencies … Packages Not Found: boards_efr32xg2b/[>=1.1.0 <1.1.1,include_prerelease]@silabs/feature_release-stream-channels`.<br>3. `sltconan.log` refs: `platform_internal/6.2.0@silabs/2026-12`, `platform_efr32xg2b/1.2.0@silabs/2026-12`, and `boards_efr32xg2b/1.1.0@silabs/feature_release-stream-channels`.<br>4. **Expected:** `boards_efr32xg2b/1.1.0@silabs/2026-12\|prerelease`. | Core | fix #2 |
| 2 | **Recipe install silently picks a package outside the stream.** Same cause as #1, but the recipe does not set a channel. No error is raised. The package without a channel is resolved and installed into a project that is meant to be on `2026-12`, which gives a mixed graph. | 1. Copy `pkg.slt` and remove `channel = …` from `boards_efr32xg2b`.<br>2. Run `slt install -f pkg.slt`.<br>3. **Actual:** the `boards_efr32xg2b/1.1.0` ref in `sltconan.log` has no `@silabs/2026-12`, and `slt locate boards_efr32xg2b --all --json` shows a ref without a channel.<br>4. **Expected:** `boards_efr32xg2b/1.1.0@silabs/2026-12` is installed. | Core | fix #2 |
| 3 | **`slt update -f <recipe>` does not update the stream.** It uses the same install path as #1 and #2 with `release-stream` applied. | 1. Run `slt update -f pkg.slt`.<br>2. **Actual:** the same failure as #1 (or the silent install outside the stream from #2 when the recipe has no channel). `pkg.lock` is restored from `.bak`.<br>3. **Expected:** every stream-aware package is updated on `@silabs/2026-12`. | Core | fix #2 |
| 4 | **`slt pkg upgrade` changes the recipe, then the install fails.** Upgrade decides which packages are stream-aware from the raw manifest files, so it sees all rows. The install step that follows uses the merged manifest from #1. The two steps disagree: upgrade rewrites the dependency to `~`, then the install keeps the wrong channel. The edited recipe stays on disk. | 1. Copy `pkg.slt` and set `release-stream = "2025-12"`.<br>2. Run `slt pkg upgrade -f pkg.slt --release-stream 2026-12`.<br>3. **Actual:** `pkg.slt` now has `boards_efr32xg2b = {version = "~", …}` and `release-stream = "2026-12"`, then the install fails as in #1 or #2.<br>4. **Expected:** the rewrite and the install agree, and the install uses `@silabs/2026-12`. | Core | fix #2 |
| 5 | **`slt pkg add` / `slt pkg remove` cannot complete the install.** Both commands edit the recipe, run lint, then install through the same path as `slt update`. | 1. Start from `pkg.slt` without `boards_efr32xg2b`.<br>2. Run `slt pkg add boards_efr32xg2b/1.1.0 -f pkg.slt`.<br>3. **Actual:** the install step puts `boards_efr32xg2b` on the wrong channel, as in #1 or #2.<br>4. Run `slt pkg remove platform_internal -f pkg.slt` while `boards_efr32xg2b` is still in the recipe. The failure is the same. | Core | fix #2 |
| 6 | **Install with a sibling lock (lock schema v2+) does not match the lock.** The lock pins `boards_efr32xg2b/1.1.0@silabs/2026-12#<rev>`. The recipe root is not moved to the stream channel, as in #1, so the root does not match the pinned lock reference. | 1. Put a v2 `pkg.lock` next to `pkg.slt` that pins `boards_efr32xg2b/1.1.0@silabs/2026-12#<rev>`.<br>2. Run `slt install -f pkg.slt`. The output shows `Using release-stream: 2026-12` and `Using lock file: …`.<br>3. **Actual:** the root ref keeps the recipe channel (or has none), and Conan reports "not found" or a conflict with the lock pin.<br>4. **Expected:** the root ref is `boards_efr32xg2b/1.1.0@silabs/2026-12`. | Core | fix #2 |
| 7 | **`slt list --release-stream <s> --deps` expands the wrong package.** The list of stream packages comes from the raw manifest files, so it includes `boards_efr32xg2b 1.1.0`. The dependency expansion then goes to Conan without the stream channel, as in #1. | 1. Run `slt list --release-stream 2026-12`. `boards_efr32xg2b 1.1.0` is listed.<br>2. Run `slt list --release-stream 2026-12 boards_efr32xg2b --deps`.<br>3. **Actual:** the ref in `sltconan.log` has no `@silabs/2026-12`. The dependencies shown belong to the package outside the stream, or the command fails.<br>4. **Expected:** the dependencies of `boards_efr32xg2b/1.1.0@silabs/2026-12`. | Core | fix #2 |
| 8 | **`slt download --release-stream <s>` downloads the wrong package.** The stream channel is applied only to stream-aware packages, which runs into the same problem as #1. | 1. Run `slt download boards_efr32xg2b/1.1.0 -p <pathInPkg> --release-stream 2026-12`.<br>2. **Actual:** the ref sent to Conan is `boards_efr32xg2b/1.1.0` with no channel. SLT downloads metadata of the package outside the stream, or fails.<br>3. Compare with `slt download platform_efr32xg2b/1.2.0-alpha.73 -p <pathInPkg> --release-stream 2026-12`, which gets `@silabs/2026-12`.<br>4. **Expected:** `boards_efr32xg2b/1.1.0@silabs/2026-12`. | Core | fix #2 |
| 9 | **Installing by `id/version` (CLI, GUI, MCP) cannot choose a variant.** The user names a package only by `id/version`, and the manifest does not say which Conan reference each row is. SLT sends `id/version` without a channel, so the stream variant can only be installed by typing the full `@silabs/<channel>` ref. The GUI and MCP always send `id/version` (the web server builds `pkg.Id + "/" + pkg.Version`), so they can never install a stream variant this way. | 1. Run `slt install boards_efr32xg2b/1.1.0`.<br>2. **Actual:** the ref in `sltconan.log` is `boards_efr32xg2b/1.1.0` with no channel, and the package outside the stream is installed.<br>3. In the GUI, install `boards_efr32xg2b` 1.1.0. The result is the same.<br>4. **Expected:** the user can see and choose the variant, or the behavior is defined. | Core, UI | skip for now; to be discussed separately with UI team |
| 10 | **`slt list <id>` shows one variant chosen arbitrarily, with that variant's `sltPropertyMap`.** `slt list <id>`, `slt list <id> --versions`, `slt list <id>/<version>`, `--json`, and the GUI package pages all show one row per `id/version`. The `sltPropertyMap` comes from whichever row was kept. The output disagrees with `slt list --release-stream`, which reads all rows. | 1. Run `slt list --release-stream 2026-12 --json`. It contains `boards_efr32xg2b` `1.1.0`.<br>2. Run `slt list boards_efr32xg2b --json`.<br>3. **Actual:** a single `1.1.0` entry whose `sltPropertyMap` has no `releaseStream`.<br>4. Open `boards_efr32xg2b` in the GUI package manager. No stream information is shown.<br>5. **Expected:** both variants are visible, or the entry clearly shows which variant it is. | Core, UI |  skip for now; to be discussed separately with UI team |
| 11 | **`slt list <id>` shows installs of every variant under one entry.** Install paths are attached to the manifest entry by `id` + `version` only. When `boards_efr32xg2b/1.1.0@silabs` and `boards_efr32xg2b/1.1.0@silabs/2026-12` are both installed, both paths show up under the single `1.1.0` entry. When only one is installed, the entry looks installed whichever variant it describes. | 1. Run `slt install boards_efr32xg2b/1.1.0` and `slt install boards_efr32xg2b/1.1.0@silabs/2026-12`.<br>2. Run `slt list boards_efr32xg2b/1.1.0`.<br>3. **Actual:** one entry with two `Installation:` paths, and nothing to tell which path belongs to which variant.<br>4. **Expected:** each install is linked to its own variant. | Core | skip for now, minor issue with the output format; not critical |
| 12 | **Installed package metadata in `local.json` gets the wrong `sltPropertyMap`.** After a Conan install, SLT copies label, description and `sltPropertyMap` into `local.json` from the first manifest row with the same `id/version`. It does not use the row of the variant that was actually installed. A stream install can lose `releaseStream`. If the row order flips, an install outside the stream can get one. If there are several streams, the install can get the wrong one. `slt locate --json` and every reader of `local.json` see this wrong data. | 1. Run `slt install boards_efr32xg2b/1.1.0@silabs/2026-12`.<br>2. Run `slt locate boards_efr32xg2b --json`.<br>3. **Actual:** the `ref` is `boards_efr32xg2b/1.1.0@silabs/2026-12`, but `sltPropertyMap` has no `releaseStream`.<br>4. **Expected:** `sltPropertyMap.releaseStream` is `2026-12`. | Core | fix #1 + #2 |
| 13 | **`sdks.json` (Simplicity SDK / SiSDK grouping) groups packages incorrectly.** `SyncSDKs` groups installed packages into SiSDKs by `sltPropertyMap.releaseStream` from `local.json`, and falls back to the LTS tags when it is missing. Because of #12, packages on a stream end up in the wrong SiSDK, or with no SiSDK. `sdks.json` is also read by external tools such as Studio. | 1. Install a stream SDK set, for example `slt install -f pkg.slt` once #1 and #2 no longer block it, or install refs with an explicit `@silabs/2026-12`.<br>2. Open `sdks.json`, which sits next to `tools.json`.<br>3. **Actual:** `boards_efr32xg2b` is not in the `2026-12` SiSDK; it is in an LTS group or missing.<br>4. **Expected:** they are listed as extensions of the `2026-12` SiSDK. | Core | fix #1 + #2 |
| 14 | **The GUI "installed" view puts stream packages in the wrong place.** The GUI hides packages whose `sltPropertyMap` has `releaseStream` or LTS tags from the plain package list, and shows them on the SiSDK page instead. Because of #12 and #13, a stream package shows up as a standalone package and is missing from its SiSDK, or the other way round. | 1. Install `boards_efr32xg2b/1.1.0@silabs/2026-12`.<br>2. Open the GUI package manager and the SiSDK page.<br>3. **Actual:** `boards_efr32xg2b` 1.1.0 is listed as a regular package and not under the `2026-12` SiSDK.<br>4. **Expected:** it is shown under the `2026-12` SiSDK. | UI | fix #1 + #2 |
| 15 | **The GUI treats two installed variants as one package.** The GUI keys packages as `id-version` (`compositeId`). Two installed variants of the same `id/version` share that key, so update flags, selection and progress results overwrite each other. The web server also merges install results by `id/version`. | 1. Install `boards_efr32xg2b/1.1.0` and `boards_efr32xg2b/1.1.0@silabs/2026-12`.<br>2. Open the GUI package manager and check updates.<br>3. **Actual:** only one of the two installs is tracked. The "update available" mark and the selection apply to both, or to the wrong one.<br>4. **Expected:** each install is tracked separately. | UI | |
| 16 | **Package-mode update may change Conan channels.** `slt update` chooses the newest compatible version across manifest rows without filtering by the installed package's user or channel. It can therefore select a channel-less candidate for a stream-installed package. This behavior is broader than duplicate `id/version` rows and can occur when the newer version has only one manifest row. | 1. Install `cpc_extra/1.1.0-alpha.1@silabs/2026-12`.<br>2. Run `slt update cpc_extra`, or use Update in the GUI.<br>3. The current code may target `cpc_extra/1.1.0-alpha.2` without a channel, if that is the highest compatible manifest candidate.<br>4. Whether package-mode update should preserve the installed channel has not been established. | Core, UI | deferred; separate behavior, no user complaints reported so far; current behavior may be acceptable |
| 17 | **Uninstalling a parent package's subpackages may pick the wrong variant.** Subpackages are found in `local.json` by `id/version` only. When two variants of a subpackage are installed, uninstalling a parent can remove the other variant's subpackage or keep the right one. | 1. The current manifest has no parent whose dependency is one of these duplicated `id/version` rows, so there is no real parent id to put here.<br>2. Run `slt uninstall <parent>` for one of two installed parents that share a duplicated subpackage `id/version`.<br>3. **Actual:** the subpackage removed (or kept) is chosen by `id/version` only.<br>4. **Expected:** the subpackage of the uninstalled parent's variant is the one handled. | Core | |
| 18 | **`slt editable remove` removes every `local.json` row with the same `id/version`.** Rows to delete are keyed by `id/version`, so removing one editable package also removes the `local.json` row of an installed variant with the same `id/version`. | 1. Install `boards_efr32xg2b/1.1.0@silabs/2026-12`.<br>2. Register an editable `boards_efr32xg2b/1.1.0`, then run `slt editable remove` for it.<br>3. **Actual:** the `local.json` row of the installed `@silabs/2026-12` variant is gone as well, while its files stay on disk.<br>4. **Expected:** only the editable row is removed. | Core | fix #4 |
| 19 | **One `id/version` in several streams: only one stream survives.** Anything that works from a single manifest row per `id/version` (#1–#18) can represent at most one stream. Packages in two or more streams lose all but one. | 1. Check the manifest: `sidewalk_sample_app/1.0.1-alpha.1` has `sisdk_2025.12` and `sisdk_2025.12.2_sidewalk_2.8.1`, and `rail_internal/3.1.0-alpha.1` has two `rail` task and bugfix streams.<br>2. Run `slt list --release-stream sisdk_2025.12.2_sidewalk_2.8.1`. The package is listed.<br>3. Run `slt list sidewalk_sample_app --json`. Only one `1.0.1-alpha.1` entry is shown, with one stream at most.<br>4. Install with a recipe on the second stream, which triggers #1, #2 and #12 for that stream. | Core | |
| 20 | **The result depends on row order, and nothing is logged.** Which variant is kept depends on the order of rows in the manifest file and on manifest source priority. A manifest refresh that reorders rows, or a higher-priority source that has only one variant, can switch cases #1–#19 between broken and working with no change on the user's side. The duplicate warning in the manifest search (`duplicate manifest entries …`) never fires, because the duplicates are already gone by the time the search runs. | 1. Copy the manifest and swap the two `boards_efr32xg2b/1.1.0` rows.<br>2. Use the edited manifest, for example as a local manifest source or by replacing the synced file while offline.<br>3. Run `slt install -f pkg.slt`. `boards_efr32xg2b` now gets `@silabs/2026-12`.<br>4. Restore the original order. #1 comes back.<br>5. Search the SLT logs for `duplicate manifest entries`. Nothing is found in either run. | Core | |
| 21 | **`slt manifest` (manifest generation) reports the variants as a conflict between engines.** The admin command that builds the manifest keeps both rows, because they are not equal. Its check, however, reports any `id/version` collision as `two instances with the same version: engine1: conan; engine2: conan`. With `--verify`, manifest generation fails on legitimate stream variants. Without `--verify`, the message is only printed and the manifest is published with the duplicates. | 1. Run `slt manifest --engines conan --verify` against remotes that hold `boards_efr32xg2b/1.1.0@silabs` and `boards_efr32xg2b/1.1.0@silabs/2026-12`.<br>2. **Actual:** `pkg boards_efr32xg2b: two instances with the same version: engine1: conan; engine2: conan; version: 1.1.0`, and generation fails.<br>3. Run it again without `--verify`. The message shows up under "Manifest is generated with the following findings:" and the manifest is still written.<br>4. **Expected:** stream variants are accepted as valid, or flagged with a message that describes them correctly. | Core | |
| 22 | **Mixed old/new manifest sources can list the same channel-less Conan package twice if missing refs are filled only for stream rows.** An older row without `ref` or `releaseStream` gets merge key `id/version`, while a regenerated row for the same package gets `id/version@silabs`. Both rows survive. Installation resolves the same Conan package for either row. If their metadata differs, enrichment can prefer the lower-priority source's explicit ref over the higher-priority source's older row. | 1. Configure a higher-priority manifest source containing Conan `boards_efr32xg2b/1.1.0` without `ref` or `releaseStream`.<br>2. Configure a lower-priority source containing the same package with `ref = boards_efr32xg2b/1.1.0@silabs` and no release stream.<br>3. Without the channel-less fallback, both rows survive in the merged manifest and may appear in `slt list boards_efr32xg2b --json`.<br>4. Install the channel-less package: resolution targets the same Conan package, but `searchByRef` prefers the explicit-ref row for enrichment.<br>5. **Expected with the extended utility:** both rows have ref `boards_efr32xg2b/1.1.0@silabs`, collapse to one merge key, and the higher-priority source wins. | Core | addressed by proposed fixes #1 + #2: `FillMissingConanReference` also fills channel-less refs; minor deduplication / metadata source-priority issue, not an installation blocker |

## Proposed fixes

Order in this PR: **fix #1 (manifest `ref`) first**, then **fix #2 (merge by install identity)**. Enrichment (`searchByRef`) needs Conan rows to carry `ref`. For older manifests, `Package.FillMissingConanReference` fills missing Conan refs, with or without a release stream, before merging, so both merge and enrichment use the same identity. Cases #12–#14 need both fixes in the same PR: `searchByRef` alone cannot pick the stream row if the merge still dropped it.

### 1. Manifest reference

**Fixed use cases:** #12, #13 (and #14 once `local.json` has the correct `releaseStream`); fully closed together with fix #2

Goal: make each Conan manifest row carry its full Conan reference (`ref`), so install enrichment can match the installed package to the correct row instead of the first `id/version` match. Manifests without `ref` (archive, git, older Conan manifests) must keep working. Once rows have `ref`, fix #2 can merge on install identity instead of approximating identity with `releaseStream`.

Dev plan:

1. Move `Reference string` (`json:"ref,omitempty"`) from `LocalPackage` to `Package` in `slt_core/metadata/` (`local.go` → `manifest.go`). Existing `local.json` and field access via embedding stay the same.
2. Add `searchByRef` in `slt_core/metadata/search__manifest_package.go` per the spec below. Do not call `SearchManifestPackage` from this flow.
3. Update `conan_engine/cmd/list.go` so list output sets `ref` on each Conan package (from the full Conan package id / channel already parsed there). The ref must include `@user` and `/channel` when the package has them, so stream variants are distinguishable.
4. Update `apackEngine.List` / manifest generation path so a `ref` returned by the engine is kept on `metadata.Package` (today `List` only unmarshals stdout; once `Package` has the field and Conan emits it, populate/preserve it).
5. Update `apackEngine.InstallPackages` (`slt_engines/engines_manager/apack_engine.go`): replace `SearchManifestPackage(id, version)` with `searchByRef` using the installed package's `Reference`, then copy label / description / `sltPropertyMap` / etc. from that row. That wires #12; with fix #2 keeping both variants in the merged manifest, `SyncSDKs` (#13) then reads the correct `releaseStream` from `local.json`.
6. Add `func (p *Package) FillMissingConanReference()` in **`slt_core/metadata/manifest.go`**, per the compatibility spec below, and call it when loading manifest rows before merge or lookup.

#### Older manifest compatibility: `FillMissingConanReference`

For any Conan package (`InstallerType == ConanEngine`) whose `Reference` is empty, populate it as follows:

- With a non-empty `SltPropertyMap["releaseStream"]`: `id/version@silabs/<releaseStream>`.
- Without a release stream: `id/version@silabs`. A nil property map is valid and follows this rule.

Preserve any existing non-empty ref and leave non-Conan packages unchanged. This compatibility rule assumes older Conan rows without refs belong to user `silabs`, for both stream and channel-less packages.

Call this utility on each row immediately after unmarshalling in `readManifestFromSyncedSources`, before building merge keys. Apply it at any independent raw-manifest loading paths before variant matching as well, preferably through shared loading code. This is an in-memory compatibility step; do not rewrite synced manifest files.

The populated ref must remain on the returned `Package`, not just in a temporary merge key. That lets merge, `searchByRef`, and update candidate filtering all recognize older Conan rows consistently. It also addresses case #22: older and regenerated rows for the same channel-less package get the same merge key, so source priority is preserved.

Example: an older `boards_efr32xg2b/1.1.0` row with no `ref` and `releaseStream = "2026-12"` receives `Reference = "boards_efr32xg2b/1.1.0@silabs/2026-12"`. A stream install then selects this row for enrichment, preserving `releaseStream` in `local.json` even before the production manifest is regenerated.

#### `searchByRef` spec

Do not use string equality or `strings.Contains`. Substring matching is wrong: `strings.Contains("simplicity-sdk/2026.12.0-rc1@silabs", "simplicity-sdk/2026.12.0")` is true, but those are different versions. Parse both sides with `ParseInstallIdentity` / `NormalizeInstallRef` (`slt_core/metadata/install_identity.go`) and compare fields.

Algorithm:

1. Parse the query ref into `InstallIdentityParts` (strips `#revision` and `|flags`). Revision is never compared.
2. Keep only manifest rows whose `Id` and `Version` match the query exactly.
3. For each surviving row, parse its `ref` the same way. Older Conan rows, with or without a release stream, already have their missing refs populated by `FillMissingConanReference` during loading. If a non-Conan row has no `ref`, treat user and channel as empty (`{Id, Version}` only).
4. A row is a candidate when, for `User` and for `Channel` independently, one of these is true: the two sides are equal (both empty counts as equal), the query side is empty, or the row side is empty. A different non-empty value on both sides is not a candidate (`2026-12` does not match `sisdk_2025.12`).
5. Score each candidate. For `User` and for `Channel` independently, add:
   - **2** if both sides are equal (including both empty);
   - **1** if the query side is empty and the row side is not;
   - **0** if the row side is empty and the query side is not.
6. Return the highest score. If several rows tie, return the first in manifest order (after fix #2 that order is `id`, `version`, user, channel, with an empty channel first).

An empty field is a wildcard only as a lower score, not as "return whichever row is first". A query that names a channel therefore prefers the row with that channel over a row whose channel is empty.

Examples:

- query `simplicity-sdk/2026.12.0@silabs#f3dcb0d3…`, row `simplicity-sdk/2026.12.0@silabs` → match (revision ignored; user equal = 2, channel both empty = 2).
- query `simplicity-sdk/2026.12.0`, row `simplicity-sdk/2026.12.0@silabs` → match (query user empty = 1, channel both empty = 2).
- query `boards_efr32xg2b/1.1.0@silabs/2026-12`, rows `…@silabs` (score 2+0) and `…@silabs/2026-12` (score 2+2) → return the `2026-12` row. This is the `InstallPackages` case for #12–#14.
- query `boards_efr32xg2b/1.1.0@silabs/2026-12`, older stream row originally had no `ref` but has `releaseStream = "2026-12"` → loading fills its ref; score 2+2 selects it over the channel-less row.
- query `boards_efr32xg2b/1.1.0@silabs/2026-12`, only Conan row originally had neither `ref` nor `releaseStream` → loading fills `ref` as `boards_efr32xg2b/1.1.0@silabs`; score 2+0 returns that fallback row. It cannot outrank a row that carries `2026-12`.
- query `boards_efr32xg2b/1.1.0` (no `@user`) against both `…@silabs` (score 1+2) and `…@silabs/2026-12` (score 1+1) → return `…@silabs`. A bare query stays ambiguous on purpose; that is case #9, deferred, and it is not the `InstallPackages` call.

For this fix's call site (`InstallPackages`), the query is the full ref Conan just installed, so step 6 selects the stream row once fix #2 has kept it in the merged manifest.

#### Follow-ups (for coding)

Checklist items to handle while implementing, not open design questions:

1. When moving `Reference` onto `Package`: (a) update `Package.ConvertToLocalPackage` so it keeps `Reference` (today it builds the embedded `Package` field-by-field and would drop it); (b) confirm `LocalPackage.ConvertToPackage` carrying the installed ref (with revision) into a plain `Package` is OK for archive dependency code; (c) add `Reference` to `Package.IsEqual` so `deduplicatePackages` / `verifyManifest` treat identity by ref.
2. `apackEngine.List` may need no special code — it already unmarshals engine stdout into `[]metadata.Package`. Once `Package` has `ref` and Conan list emits it, the value lands automatically. Real work is in `conan_engine/cmd/list.go`.
3. #13 depends on #12 staying correct — `SyncSDKs` groups by `local.json` `sltPropertyMap.releaseStream`. Verify nothing later overwrites that map (`mergeInstalledLocalPackages`, editable paths).

### 2. `readManifestFromSyncedSources` fix

**Fixed use cases:** #1, #2, #3, #4, #5, #6, #7, #8 (and completes #12–#14 with fix #1)

**Prerequisite:** fix #1 for enrichment (`searchByRef`) and for Conan list to emit `ref` on newly generated manifests. The merge itself must still work when some or all synced sources have not been regenerated yet. SLT does not control source order, and a higher-priority source may still ship rows without `ref`.

`Core.readManifestFromSyncedSources` (`slt_core/commands/common.go`): keep first-wins by source priority, but key each row by install identity instead of bare `id/version`. First call `pkgRaw.FillMissingConanReference()` on each unmarshalled row. Build the merge key from the resulting package as follows:

1. If the row has a non-empty `ref`, use `NormalizeInstallRef(ref)` → `id/version@user` or `id/version@user/channel`. Strip `#revision` and `|flags` so two recipe revisions of the same package stay one manifest row. Prefer `metadata.InstallIdentity(installerType, id, version, ref)` when that returns the same string.
2. Else use `id/version` (same as today). Archive and git rows without refs stay on this key. Conan rows without refs have already been populated by the utility and enter step 1.

Older Conan rows enter step 1 because the utility populated their refs as `id/version@silabs[/<releaseStream>]`. A regenerated row and an older row for the same package therefore collapse to the same key, including channel-less packages. Keep this compatibility rule in the utility rather than duplicating it in merge-key construction.

Do **not** pre-pass `BuildStreamAwareIndex` inside the merge. Stream awareness stays where it is today — after merge, on the returned slice — for install / list / download. Once both variants survive, any row with non-empty `sltPropertyMap.releaseStream` marks the id stream-aware, which is enough for #1–#8.

After the merge, sort the returned slice by `id`, then `version`, then user, then channel (parsed from the merge key / `ref`; empty sorts first), so the order does not depend on Go map iteration. Callers that still match by `id/version` only then pick the same row every run.

Example (sources may appear in either order; neither row has `ref` yet):

- Manifest 1: `boards_efr32xg2b/1.1.0`, no `ref`, no `releaseStream` → utility fills `ref` as `boards_efr32xg2b/1.1.0@silabs` → same merge key.
- Manifest 2: `boards_efr32xg2b/1.1.0`, no `ref`, `releaseStream = 2026-12` → utility fills `ref` as `boards_efr32xg2b/1.1.0@silabs/2026-12` → same merge key.
- Both rows survive. `boards_efr32xg2b` is stream-aware. Recipe install with `release-stream = "2026-12"` sends `boards_efr32xg2b/1.1.0@silabs/2026-12` to Conan.

Without the utility, both keys would be `boards_efr32xg2b/1.1.0`, Manifest 1 would win, the stream row would be dropped, and cases #1 / #2 would remain broken until every synced manifest carried `ref`. Populating only the merge key would preserve both rows but leave enrichment unable to distinguish their streams.

How this fix covers each case. Every path below reads the merged manifest from `readManifest` and gets its stream-aware decision from `BuildStreamAwareIndex`:

- #1, #2 (`slt install -f`): `installRecipe` → `readManifest` → `doInstall` → `buildDependencyGraph` → `getDepsByEngine` → `apackEngine.GetDependencies` → `BuildStreamAwareIndex(params.Manifest)`.
- #3 (`slt update -f`), #4 (`slt pkg upgrade`, install step), #5 (`slt pkg add` / `slt pkg remove`): `backupSiblingLockAndInstall` → `installRecipe`, then the same path as #1.
- #6 (install with a sibling lock): `installRecipe` → `installRecipeWithSiblingLockV2(manifest, …)` → `streamAwareManifest: manifest` → `GetDependencies` → `BuildStreamAwareIndex(params.StreamAwareManifest)`.
- #7 (`slt list --release-stream --deps`): `expandReleaseStreamWithDeps` → `readManifest` → `buildDependencyGraph`, then the same path as #1.
- #8 (`slt download --release-stream`): `doDownloadMetadata` → `readManifest` → `BuildStreamAwareIndex(manifest)`.

Limitation: when dependency resolution is turned off (recipe setting `dependency-check = false`, or `checkCrossBoundary = false`), `GetDependencies` is not called and the stream channel is never applied. This is not caused by the duplicates, and this fix does not change it.

#### Gap

| # | Gap | Notes |
|---|-----|-------|
| 1 | Presentation and verify after both variants survive | (a) `slt list <id> --json` will show two `1.1.0` rows — decide whether to dedupe at presentation or show both with `ref`. (b) `verifyManifest` (#21) still reports "two instances with the same version" for rows we now keep on purpose — `slt manifest --verify` will fail until that check is updated. |

### 3. Package-mode `slt update` channel selection — deferred

This behavior was initially listed as fix #3 for case #16. It is deferred from the duplicate-manifest work because it is not caused by duplicate `id/version` rows: package-mode update considers candidates across channels and can change channels even when the target version has only one manifest row. No user complaints have been reported so far, and the current behavior may be acceptable.

No update behavior change is planned in this work. If this is revisited later, first establish the intended channel policy. The current code's candidate selection in `prepareUpdateablePkgs` does not compare the installed reference with candidate references; the broader follow-up would also need to consider multiple installed variants in `pickLatestVersion`, uninstall refs in `separateEditablePackagesForUpdate`, and result matching in `doUpdate`.

### 4. `slt editable remove` fix

**Fixed use cases:** #18

**Prerequisites:** none. This fix works on `local.json` only, so it does not depend on fix #1 or fix #2.

The root cause is in `Core.doRemoveSaveLocal` (`slt_core/commands/editable_remove.go`). Finding the packages to remove works correctly: `identifyPackagesToEditableRemove` keeps only rows with `Editable == true`, and the installed `@silabs/2026-12` variant is reported as non-editable. The save step is what breaks. It builds the exclusion map from `removePkg.IdVersion()` and drops every `local.json` row whose `IdVersion()` is in that map, so the installed variant with the same `id/version` is deleted too. The same step on the `tools.json` side (`SyncTools`) is already correct, because it matches on `id` + `version` + `path`.

Changes in `slt_core/commands/editable_remove.go`:

1. **`doRemoveSaveLocal`** (required): stop keying by `IdVersion()`. Drop a `local.json` row only when it is the same row that was removed. Use `LocalPackage.PartialEqual` (`id` + `version` + `path`, already in `slt_core/metadata/local.go`), which is the same rule `SyncTools` uses. The editable row points at the user's source directory and the installed variant points into the Conan cache, so the paths always differ. Optionally also require `Editable == true` on the row being dropped, as a safety net.
2. **`executeEditableRemoveCommandsByEngine`**: the refs sent to the Conan engine are built with `pkg.IdVersion()`. If two editables of the same `id/version` on different channels are registered, the engine cannot tell them apart. Send `pkg.InstallIdentity()` instead, which gives `id/version@user[/channel]` for Conan.
3. **`identifyPackagesToEditableRemove`**, missing-package report: compares `p.IdVersion() == searchRef`. A user who passes a full ref (`boards_efr32xg2b/1.1.0@silabs/2026-12`) is wrongly reported as "not found", even though the package was located. Compare parsed identities (`ParseInstallIdentity`) instead of the `IdVersion()` string. This is a minor message issue.

Only item 1 is needed to close #18. Items 2 and 3 are the same `id/version` assumption in the same file and are cheap to fix in the same change.

### 5. Sanity test (`slt_cli/docs/sanity/test_slt.sh`)

**Scope:** same PR as fixes #1, #2, and #4. Package-mode update channel selection (deferred section 3) is outside this PR. End-to-end coverage against a real synced Conan manifest that contains the duplicate `id/version` rows.

**Status:** steps 9 (focused regression tests) and 10 (sanity suite extension) are deferred for manual follow-up. No test or sanity-suite changes are included in the current implementation.

Suite 6 already exercises `release-stream.slt` install / update / `pkg add` / `pkg remove`. Extend that suite (or add a sibling suite under the same major step) so it fails if the merge / enrichment / stream-channel bugs return. Prefer a recipe that includes at least one duplicated package from the common setup above (for example `boards_efr32xg2b/1.1.0` with `release-stream = "2026-12"`), not only packages that already have a unique stream-aware row.

Minimum checks to add:

1. **Recipe install on the stream (#1 / #2):** `slt install -f <recipe>` with no sibling lock succeeds, and the installed / locked ref for the duplicated package is `@silabs/2026-12` (not the recipe channel and not the channel-less variant). Assert via `slt locate <id> --json` (or `sltconan.log` `Refs:`) that the Conan channel is `2026-12`.
2. **Post-install metadata (#12):** after that install, `slt locate <id> --json` shows `sltPropertyMap.releaseStream` of `2026-12` for the stream install (fix #1 enrichment + fix #2 merge).
3. **Sibling lock / update path (#3 / #6):** re-install with the generated lock, and/or `slt update -f <recipe>`, still keeps the stream channel on the duplicated package.

Optional in the same change if cheap: `slt list --release-stream 2026-12 <id> --deps` sends `@silabs/2026-12` (#7). Package-mode `slt update` channel behavior (#16) remains deferred.

Do not assert on deferred presentation / verify cases (#10, #21).

## Checked and not affected

These look up the manifest by `id/version` too, but read only fields that are identical across the duplicates (`installerType`, `packageType`, `compatibleVersion`, `restrictedType`):

- `slt pkg lint`: installer lookup only.
- Install gate for advertised-restricted packages.
- Engine/installer selection for install, list, download (`SearchManifestEngine`).
- Package type assignment after install.
- `slt launch`, `slt running`, `slt auth`, `slt settings`: no manifest variant lookup.
- Archive-engine flows (`slt_engine`, `SearchPackagesOnRemotes`): the duplicates are Conan only.

## Implementation log

### 2026-10-19 — Step 1: Establish the baseline

**Status:** baseline review completed with the test execution limitation below. No implementation files changed; fixes #1–#4 and sanity coverage have not started. At baseline, the only tracked modification was this document from the planning discussion.

Reviewed package models, conversions, identity helpers, manifest loading and merging, Conan list output, post-install metadata enrichment, update selection/result matching, editable removal, and related tests. Confirmed these implementation locations:

- Fix #1: `slt_core/metadata/manifest.go`, `local.go`, reference lookup, `slt_engines/conan_engine/cmd/list.go`, and `slt_engines/engines_manager/apack_engine.go`.
- Fix #2: `slt_core/commands/common.go` (`readManifestFromSyncedSources`). The independent raw-manifest loader in `manifest_release_stream.go` also needs `FillMissingConanReference`.
- Fix #3: `slt_core/commands/update.go` — installed-version grouping, candidate filtering, uninstall references, and result matching.
- Fix #4: `slt_core/commands/editable_remove.go` — saved-row filtering, engine references, and missing-package reporting.
- Sanity coverage: extend suite 6 in `slt_cli/docs/sanity/test_slt.sh`.

Existing tests cover conversions, identity parsing, first-wins merging, enrichment, updates, editable removal, and SDK stream grouping. Extend these with variant regressions. `TestReadManifestFromDirs_Merge_FirstWins` currently expects Conan and archive rows sharing `id/version` to collapse; review that expectation against the new identity rules.

Baseline validation used Go 1.25.7 on Windows/amd64:

| Working directory | Command | Result |
|---|---|---|
| `slt_core` | `go test ./metadata -count=1 -timeout 90s` | Passed |
| `slt_engines/engines_manager` | `go test . -run '^(TestApackEngineList\|TestInstallPackages\|TestGetDependencies\|TestApackEngine_EditableRemove)' -count=1 -timeout 90s` | Passed |
| `slt_engines/conan_engine` | `go test ./cmd -run '^TestList_' -count=1 -timeout 90s` | Passed |
| `slt_core` | `go test ./commands -c -o ../target/baseline/commands.test.exe` | Compiled successfully; not executed |
| Repository root | `git diff --check` | Passed |

Initial test runs hit sandbox access errors for the configured Go temporary directory outside the workspace. Metadata and engine test runs passed after rerunning with the required elevated permissions; those access errors were not test failures.

**Core command test limitation:** `slt_core/commands/common_test.go` has a `TestMain` that deletes files under the real user's Desktop and repository mock-data directories, regardless of the selected test filter. Core command tests were compiled only; their runtime baseline remains unverified. Isolate that cleanup before executing these tests. No test-harness changes were made during this step.

Presentation (#10) and manifest verification (#21) remain deferred outside this PR. No production-manifest installation or end-to-end sanity run was performed for the baseline.

### 2026-10-19 — Step 2: Fix #1 — move `Reference` onto manifest packages

**Status:** completed this step only. The compatibility utility, reference lookup, Conan list output, merge changes, update changes, and editable-remove behavior remain for subsequent steps.

- Moved `Reference` (`json:"ref,omitempty"`) from `LocalPackage` to the embedded `Package` in `slt_core/metadata/manifest.go`. Existing `local.Reference` access and the flat `local.json` field remain supported.
- Preserved `Reference` in `Package.ConvertToLocalPackage`; `LocalPackage.ConvertToPackage` now carries it automatically through the embedded package, including revisions. Added `Reference` to `Package.IsEqual` as an exact field comparison.
- Moved affected constructor and test-fixture fields into their embedded `Package` literals across CLI, core, engine manager, and shared-library code. Updated the conversion expectation that previously dropped the local reference.
- Added `manifest_reference_test.go` for manifest/local JSON compatibility and omission of empty refs, conversion/copy preservation, archive install identity ignoring the ref, and equality distinguishing references.
- Reviewed the archive dependency path: `localArchivePackages` filters archive packages before conversion; dependency resolution constructs archive dependency references from ID/version. Existing archive dependency regression tests passed with the model change.

Validation (commands below run from the repository root):

| Command | Result |
|---|---|
| `go test ./slt_core/metadata -count=1 -timeout 90s` | Passed |
| `go test ./slt_engines/engines_manager -count=1 -timeout 90s` | Passed |
| `go test ./slt_libs/util -run '^TestUpdateDependenciesWithLocalPkgs' -count=1 -timeout 90s` | Passed |
| `go test ./slt_engines/slt_engine -run '^(TestGetDependencies\|TestBuildDependencies\|TestAppendDependency)' -count=1 -timeout 90s -v` | All selected tests reported PASS |
| `go test ./slt_core/commands -c -o target/baseline/step2-commands.test.exe` | Compiled successfully; not executed |
| `go test ./slt_cli/cmd -c -o target/baseline/step2-cli-cmd.test.exe` | Compiled successfully; not executed |
| `go build ./slt_cli/... ./slt_core/... ./slt_libs/... ./slt_engines/engines_manager/... ./slt_engines/slt_engine/... ./slt_web_server/...` | Passed |
| `git diff --check` | Passed |

Core command tests retain the baseline cleanup limitation. CLI command tests were also compiled only because their existing `TestMain` deletes files/directories under the package working directory. No test-harness changes were made. No end-to-end sanity run was performed; presentation and manifest verification remain deferred.

### 2026-10-20 — Step 3: Fix #1 — support older Conan manifests

**Status:** completed.

- Added `Package.FillMissingConanReference` to synthesize missing Conan refs in memory. It uses `sltPropertyMap.user` when present, defaults to `silabs` otherwise, and appends `sltPropertyMap.releaseStream` as the channel when present. Existing refs and non-Conan packages are unchanged.
- Applied the helper after unmarshalling in the synced manifest merge path and the independent release-stream manifest scan.
- Added metadata unit coverage for nil/missing/empty user values, a supplied user and release stream, existing refs, and non-Conan packages.

Validation: `go test ./slt_core/metadata -run '^TestFillMissingConanReference$' -count=1` passed. Core command tests were not run because their existing `TestMain` removes files from repository mock-data directories and the user's Desktop, as documented above.

### 2026-10-20 — Steps 9–11: Defer regression tests; validate and review

**Status:** steps 9 and 10 are deferred for manual follow-up. Step 11 review is complete.

- Focused automated regression tests and the sanity suite extension are intentionally left for manual implementation; no test files or sanity scripts were changed.
- Reviewed the working tree after the user's revert. No implementation or Go files remain modified, and the reverted sanity recipe fixture was removed.
- No Go formatting was needed because no Go files changed. No tests were run, as requested.
- `git diff --check` passed after the documentation status update. The final diff is limited to recording the manual follow-up status and this validation review.
