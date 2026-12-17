---
name: sibling-lock install flow
overview: For `slt install -f pkg.slt`: lock schema version >= 2 → sibling-lock resolve/install without modifying the lock. Otherwise (no lock or version < 2) → basic install ignoring lock for resolve, overwrite lock after successful install.
todos:
  - id: doc-spec
    content: Document active sibling-lock install flow and mark skip-re-resolution path unused
    status: completed
  - id: helpers
    content: Add Conan ref check + buildLockManifest helpers with unit tests
    status: completed
  - id: archive-manifest-only
    content: Add lock-manifest-only / no-remote archive lookup for this flow
    status: completed
  - id: new-sibling-method
    content: Add new sibling-lock install method; wire installRecipe; leave legacy unused
    status: completed
  - id: lock-remotes
    content: Use lock Conan remotes for sibling-lock GetDependencies and InstallPackages (not recipe); Archive uses package URLs in lock-manifest
    status: completed
  - id: resolve-install-wiring
    content: Wire lock-manifest + Conan --deps through resolve and install
    status: completed
  - id: install-tests
    content: Update/add sibling-lock install tests; keep basic flow unchanged
    status: completed
  - id: lock-file-write
    content: "Lock write — remove existing .lock first; omit all settings sections from .lock"
    status: completed
  - id: skip-lock-file-write
    content: "Sibling-lock install: skipLockFileWrite — never modify pkg.lock (resolve/install only)"
    status: completed
  - id: schema-gated-routing
    content: "installRecipe: sibling lock version >= 2 → V2; version < 2 → basic install"
  - id: install-lock-touch-policy
    content: "Install: version >= 2 sibling-lock never touch; else basic install + overwrite lock after success"
    status: completed
isProject: false
---

# Sibling-Lock Install Flow

Parent doc: [lock-dev.md](lock-dev.md), use case #3 / recipe install with sibling lock.

## Goal

For `slt install -f pkg.slt` when a sibling `pkg.lock` is present, install the lock-constrained package set:

- **Lock schema `version >= 2`:** install the lock-constrained package set (this flow). Recipe packages remain resolution roots; lock archive pkgs → lock-manifest; lock Conan refs → `--deps`; Archive lookup is lock-manifest only. **Never modify** `pkg.lock`.
- **No sibling lock, or lock schema `version < 2` (missing / `0` / `1`):** basic recipe install (ignore lock for resolve). After **successful** install, may overwrite `pkg.lock`.
- Recipe packages (`pkg.slt`) remain the resolution roots (as in basic install).
- Lock archive packages become a **lock-manifest** used everywhere in this flow instead of the generic manifest.
- Lock Conan package `ref`s are passed to Conan via `--deps` (Conan uses them to prepare its lock file; Conan engine changes are out of scope here).
- Archive candidates come only from the lock-manifest — **no remotes**. A version miss fails unless the [single-version Archive root rule](#single-version-archive-roots) applies.

If no sibling lock exists, **or** sibling lock schema version is **`< 2`** (missing, `0`, or `1` — version `1` is not a valid lock schema but if present treat like `0`), use the **basic recipe install** path: do **not** use the lock for resolve/install. After a **successful** install, overwrite `pkg.lock` with the normal post-install lock write (same as install with no usable sibling lock).

When sibling lock schema version is **`>= 2`**, use this document’s sibling-lock install flow (read lock for resolve/install) but **do not modify** `pkg.lock` on success or failure.

---

# Active design — sibling lock install

Discrete actions (lock-install flow — `slt install` with a sibling lock `version >= 2`):

```text
# When this flow runs
#   slt install [-f recipe]  (or <cwd>/pkg.slt)
#   a sibling .lock exists next to the recipe
#   lock schema version is >= 2
#   Archive + Conan only
#
# If there is no sibling lock, or lock version is < 2 (missing / 0 / 1):
#   this flow does not run — normal recipe install
#   success overwrites pkg.lock; failure leaves the existing lock alone
#
# This flow (version >= 2):
#
#   1. Read the recipe and the sibling lock.
#      Recipe packages are the roots (what the project asked for).
#      Every Conan package in the lock is sent to conan_engine as a dependency
#      (the full lock Conan set — not only packages that also appear in the recipe).
#      Archive packages in the lock become the lock-manifest (step 3).
#
#   2. Check the lock.
#      Every Conan package must have a ref (any non-empty text; no format check).
#      If the lock has any Conan package, it must also list Conan remotes.
#      Fail the install if either check fails.
#
#   3. Build a lock-manifest from archive packages in the lock.
#      Look up each lock archive id/version in the generic manifest.
#      Missing package → fail the whole install.
#      After this, archive resolve/install uses only that lock-manifest (no remotes).
#
#   4. Tell the user the lock is in use via progressInfo
#      ("Using lock file: <path>" — CLI human prints; UI/daemon receive ProgressConsumer).
#
#   5. Resolve dependencies.
#      Archive: match the requirement in the lock-manifest; on a direct-root version
#      miss, try the single-version Archive root rule below. Otherwise fail.
#      Conan: recipe packages as usual, plus every lock Conan ref as extra deps.
#      Conan remotes come from the lock, not the recipe.
#
#   6. Install the resolved set (same lock-manifest and lock remotes).
#
#   7. Do not change pkg.lock — not on success, not on failure.
#      Still generate .slconf as usual.
```

## Entry conditions

Quick routing index; exact sequence is in **Discrete actions** above.

`slt install -f pkg.slt` (or default cwd `pkg.slt`):

| Condition | Behavior |
|-----------|----------|
| Sibling `pkg.lock` **not** found | Basic recipe install (unchanged). May create/write `pkg.lock` after **successful** install. |
| Sibling `pkg.lock` found, schema `version < 2` (missing, `0`, or `1`) | **Do not use lock for install** (basic recipe resolve/install). After **successful** install, **overwrite** `pkg.lock` with the normal post-install lock write. On install **failure**, leave existing `pkg.lock` unchanged. Version `1` is not a valid lock schema; if present, treat the same as `0`. |
| Sibling `pkg.lock` found, schema `version >= 2` | Sibling-lock install method (this doc). **Never touch** the lock file (no delete, rewrite, or update) on success **or** failure. Read-only use for resolve/install is allowed. |

Scope for now: **Archive + Conan only** (for the `version >= 2` sibling-lock path).

`SLT_SKIP_LOCK_CHECK` is **not** used on the `version >= 2` sibling-lock path. **Engine remotes** for that path come from the **lock file** (see Discrete actions).

### Lock file write policy (`slt install -f pkg.slt`)

Simple rule:

- **`version >= 2`:** sibling-lock flow from this document; **never touch** `pkg.lock`.
- **Else** (no lock, or lock `version < 2` including missing / `0` / `1`): basic install **without** using the lock for resolve/install; after **successful** install, **overwrite** `pkg.lock` (existing remove-before-write + schema write rules apply on that write path).

(`slt update` keeps its own early lock-delete behavior; not changed here.)

**Release-stream note:** Sibling lock-install **does** apply recipe `release-stream` for **channel** on stream-aware recipe roots (same per-pkg overwrite as no-lock install); lock pins still supply versions/revisions via `--deps` / lock-manifest. See [release-stream-dev.md](../../release-stream-dev.md). `slt update` backs up the sibling lock to `.bak` before install, so update’s install step runs as no-lock (regenerates lock), separate from this read-only lock-install path.

##### `slt lock-install` requirements

Exact routing, V2 sequence, remotes/deps/manifest, and lock-touch rules are in **Discrete actions** above. Extra notes:


1. **When this path applies** — `slt install -f <recipe>` (or default `<cwd>/pkg.slt`) **and** a sibling `<recipe>.lock` exists with schema **`version >= 2`**. Scope for that path: **Archive + Conan only**.

2. **When it does not apply (basic install)**  
   - No sibling lock → basic recipe install; may create/write `pkg.lock` after **successful** install.  
   - Sibling lock with schema **`version < 2`** (missing version, `0`, or `1`) → **ignore** the lock for resolve/install (basic install). After **success**, **overwrite** `pkg.lock`. On **failure**, leave the existing lock unchanged. Treat invalid `version = 1` like `0`.

3. **Lock file touch policy (`version >= 2`)** — **Never** delete, rewrite, or update `pkg.lock` on success or failure. Read-only use for resolve/install is allowed.

4. **Ownership / wiring** — Selected inside Core `installRecipe` when sibling lock `version >= 2`. Do **not** call the legacy skip-re-resolution path (`installRecipeWithSiblingLock`, etc.); leave that code unused. Do **not** run `recipeLockValidation` for this flow.

5. **Recipe packages are roots** — Resolution roots come from the `.slt` recipe. Lock packages constrain / feed engines; they do not replace roots:  
   - archive lock pkgs → **lock-manifest**  
   - Conan lock pkgs → Conan `--deps`

6. **Lock Conan `ref` verification** — Every lock package with `installer = "conan"` must have a non-empty `ref` (present with text). No strict Conan-ref parsing here; a corrupted ref fails later in Conan.

7. **Build lock-manifest** — From **archive** packages in the lock: look up each `id`/`version` in the **generic** manifest and copy into a lock-manifest (`[]metadata.Package`). If any archive lock pkg/version is missing from the generic manifest → **fail the entire install**. After build, resolve/install in this flow use **only** the lock-manifest (not the generic manifest).

8. **No recipe↔lock validation** — Extra lock packages not reached from recipe roots are ignored (not installed solely because they appear in the lock).

9. **Install the lock-constrained set** — Goal is packages constrained by lock-manifest + lock Conan refs — not unconstrained resolution against the full generic manifest/remotes.

10. **Conan remotes from the lock** — For sibling-lock install, Conan `--remotes` come from the **lock** (`[engine].conan-repos` / lock `userRecipe`), **not** the `.slt` recipe. Same remotes for `GetDependencies` and `InstallPackages`.

11. **Archive: no remotes** — Archive lookup is **lock-manifest only** (package URLs live on manifest entries). The single-version root exception changes which locked row may satisfy the request; it never supplies a candidate from remotes or local installs.

12. **`SLT_SKIP_LOCK_CHECK`** — **Not** used on the `version >= 2` sibling-lock path.

13. **vs `slt update` / release-stream** — Update backs up/moves the sibling lock aside before install (paths do not share a live sibling lock). Sibling lock-install **does** set `relstream` when the recipe has a non-empty `release-stream` (channel on stream-aware roots); versions still come from lock pins. See [release-stream-dev.md](../../release-stream-dev.md).

14. **Out of scope** — Conan engine implementation of `--deps` / Conan lock preparation; installers beyond Archive + Conan; deleting legacy unused sibling-lock / `recipeLockValidation` code.

## Resolve

### Single-version Archive roots

Agreed behavior for v2+ sibling-lock installs (pending implementation):

1. Try normal version matching first. Only if it fails for an Archive package **named directly in the recipe**, check that its requested version or range has a match in the generic manifest. This check is for availability, not version selection.
2. Look up the ID in the lock-manifest without the recipe version constraint. Require **exactly one** distinct pin and a single-version archive for the target platform (`forceClean`). Do not infer this policy from the name `zap` or `type = "apack"`. The lock pin's generic manifest row must already have been found when building the lock-manifest.
3. Use that pin regardless of version ordering. With recipe `zap/1.2.3` and lock `zap/3.4.5`, a clean machine installs `3.4.5`. If the recipe later requests `4.0.0` and that version exists in the generic manifest, the same lock still selects `3.4.5`. A machine with an even newer ZAP keeps its installed version under the normal no-downgrade rule; replay never rewrites the lock.
4. Resolve the **locked version's** dependencies. If the recipe names `tool-A` and it is `tool-A` that requires `zap/1.2.3`, that transitive requirement does **not** get the by-ID fallback. A missing child, unavailable locked version, absent pin, or ambiguous fallback remains a failure.

### Reporting an out-of-sync sibling lock on resolution failure

In step 6 of the [SLT lock-install flow](../../reqs.md#slt-lock-install-flow), Core recommends updating the lock for two `GetDependencies` failures:

1. **Archive:** The diagnostic identifies a missing direct recipe requirement, neither normal matching nor the single-version root rule resolves it, and the generic manifest contains a matching Archive package. A successful by-ID match does not produce an out-of-sync diagnostic.
2. **Conan:** Conan explicitly reports `Requirement '…' not in lockfile '…'`. The requirement can be direct or transitive. Core does not recheck the recipe, lock pins, or catalog for this diagnostic: `slt lock update` resolves the full graph again.

Use the actual filenames and do not enumerate package differences:

```text
Error:
aiml.lock is out of sync with aiml.slt.
Run 'slt lock update' to update the lock file.
```

Otherwise return the original error unchanged, including generic Conan resolution, authentication, and network errors.

This is Core-only error handling, not a recipe/lock preflight. Step 2, both engines, the successful install path, and the read-only lock policy stay unchanged.

### Archive (SltEngine)

- Call `(context *SltEngine) GetDependencies(params *enginesapi.EngineParams)` with **lock-manifest** in `params.Manifest`.
- Recipe archive packages are the roots (`RecipePkgs` as today).
- **No remotes** for package lookup in this flow. If neither normal matching nor the single-version root rule finds a usable lock pin, fail the install.
- Important implementation note: today’s `resolveArchivePackage` may fall through to remotes when not offline, and `isOffline=true` searches **local** archive packages rather than `params.Manifest`. For this flow, lookup must be **lock-manifest only / no remote** (a dedicated manifest-only path), not a blind `offline: true`.

### Conan

- Recipe Conan packages: passed via `--id` / `--ref` (existing logic).
- **All** Conan `ref`s from the lock file: passed via `--deps` (semicolon-separated), for example:

  ```text
  cmsis_dsp/1.16.2@silabs#5d5a4fc17f804c27f212a7050eb50f5ffa53d5d8;compute/6.0.0-rc.5@silabs#12634312555de617c720738640ca4ffe522dcd6c;freertos/1.1.0@silabs#be38adcbcedd1ae236a70a9d2c66d908
  ```

- Conan engine uses these to prepare its Conan lock file. **Conan engine changes are out of scope** for this task (owned by another change).

### Cross-boundary (how it works today; what changes)

Current behavior in core:

1. Archive `GetDependencies` attaches non-archive deps on `CrossBoundary` (does not call Conan itself).
2. `walkDependency` resolves installer/version from the user recipe when possible, otherwise from **`params.manifest`**, and queues a recipe package on that engine.
3. `buildDependencyGraph` keeps syncing engines until done; Conan then runs its own `GetDependencies`.
4. Results are flattened into `enginesDepsMap` (including cross-boundary).

For this flow: reuse that plumbing, but **`params.manifest` / engine `Manifest` must be the lock-manifest** everywhere. Conan side still receives recipe roots plus all lock Conan refs via `--deps`.

## Install

After dependency resolution completes, install the final resolved package list via:

- Conan engine install
- Archive engine `(context *SltEngine) InstallPackages`

Both engines receive **lock-manifest** in `EngineParams.Manifest`. Generic manifest is not passed into resolve/install in this flow.

## Out of scope

- Conan engine implementation of `--deps` / Conan lock-file preparation (parallel work).
- Other installers beyond Archive + Conan.
- Removing legacy sibling-lock / `recipeLockValidation` code (keep; unused).

## Development plan (step-by-step)

> **Implementation log:** After completing each step below, update the [Implementation log](#implementation-log) at the end of this document (status, date, notes, files touched). Do not skip log updates.

Primary files:

| Area | Path |
|------|------|
| Install entry / sibling lock | `slt_core/commands/install.go` |
| Dependency graph / cross-boundary | `slt_core/commands/dependency.go` |
| Archive resolve | `slt_engines/slt_engine/slt_engine_dependencies.go` |
| Engine params / options | `slt_engines/engines_api/api.go`, `slt_engines/engines_manager/apack_engine.go` |
| Tests | `slt_core/commands/install_test.go`, archive deps tests as needed |

Out of scope for this plan: Conan engine `--deps` / Conan lock-file implementation (parallel work). SLT only needs to pass the option through.

### Step 0 — Spec freeze (done)

- Requirements and active design are in this document.
- Legacy skip-re-resolution path documented as unused.

### Step 1 — Helpers (core)

Add focused helpers in `slt_core/commands` (prefer `install.go` or a small sibling helper file if it stays readable):

1. **`verifyLock(lockRecipe *metadata.Recipe) error`**
   - For each lock package with Conan installer: require `strings.TrimSpace(ref) != ""`.
   - No format parsing.
   - Error should identify package id/version.
   - If any Conan package is present and `[engine].conan-repos` is missing/empty → error: remotes are not specified for Conan pkgs.

2. **`buildLockManifest(lockRecipe *metadata.Recipe, genericManifest []metadata.Package) ([]metadata.Package, error)`**
   - Iterate lock packages with Archive installer.
   - For each, `metadata.SearchManifestPackage(genericManifest, id, version)`.
   - On miss → return error (fail entire install).
   - Append found `metadata.Package` to result (lock-manifest).
   - Deduplicate if the same id/version appears more than once.

3. **`collectLockRefsByEngine(lockRecipe *metadata.Recipe) map[string][]string`**
   - Group non-empty lock `ref`s by installer/engine (lowercased key), lock order within each engine.
   - Skip Archive (uses lock-manifest). Stored as `EngineOptions.Options["deps"]` (same shape as remotes).
   - Apack joins the current engine’s slice with `;` for `--deps`.

Unit-test these helpers in isolation before wiring install.

### Step 2 — Archive lookup: lock-manifest only, no remotes

Problem: `resolveArchivePackage` either searches locals (`isOffline=true`) or may hit remotes (`isOffline=false`). Neither is “search lock-manifest only”.

Plan:

1. Add an explicit mode for this flow (prefer a clear EngineOptions flag or EngineParams field, e.g. manifest-only / no-remote), **not** reuse of `offline` alone.
2. In `SltEngine` resolve paths used by `GetDependencies`:
   - Search **only** `params.Manifest` (the lock-manifest).
   - On miss → error (fail install).
   - Do **not** call `retrieveRemoteInfo` / `searchRemote`.
3. Keep default (non-sibling-lock) archive behavior unchanged.
4. Add/adjust unit tests in `slt_engines/slt_engine` proving:
   - package found in manifest succeeds without remote calls
   - package missing fails
   - remotes are not contacted when the mode is on

### Step 3 — New sibling-lock install method + entry wiring

In `slt_core/commands/install.go`:

1. Add `installRecipeWithSiblingLockV2(...)` that implements the active flow.
2. In `installRecipe`, when `.slt` has a sibling lock file:
   - Read lock schema version.
   - `version < 2` (missing / `0` / `1`) → basic recipe install (do not use lock for resolve/install); after success, overwrite lock via normal write path.
   - `version >= 2` → call `installRecipeWithSiblingLockV2` (do **not** consult `SLT_SKIP_LOCK_CHECK`).
   - For `version >= 2`: do **not** apply post-install lock rewrite / remove-before-write against that sibling lock (`applyLockSchemaWriteRule` must not modify the existing `version >= 2` lock).
3. Mark `installRecipeWithSiblingLock` unused with a short comment (keep body).
4. Do not call `recipeLockValidation` from the new method.

Suggested new-method sequence:

```text
read generic manifest (already available from installRecipe)
prepareInstallRecipe(pkg.slt, genericManifest)     → recipeInputs
prepareInstallRecipe(pkg.lock, genericManifest)    → lockInputs  (or ReadRecipeFile for lock)
verifyLock(lockInputs.userRecipe)
lockManifest = buildLockManifest(lock, genericManifest)
depsByEngine = collectLockRefsByEngine(lock)
setRemotesInEngineOptions from **lock** (lock `[engine]` repos) — NOT from recipe
put depsByEngine into engineOptions["deps"] (map by engine)
executePreparedRecipeInstall / doInstall with:
  - userRecipe / pkgsByEngine from recipe (roots)
  - manifest = lockManifest
  - enginesDepsMap = nil  (run normal splitIntoDependentRefs / graph resolve)
  - engineOptions including deps + lock remotes + manifestonly
  - applyLockSchemaWriteRule: **false** when sibling lock `version >= 2` (never touch that lock); for basic install (no lock / `version < 2`) keep existing post-success overwrite behavior
```

Ensure `executePreparedRecipeInstall` / `installParams` / `doInstall` pass `params.manifest` (lock-manifest) into both `GetDependencies` and `InstallPackages`. Today `getDepsByEngine` already uses `params.manifest`; confirm install path does too and does not re-read generic manifest.

### Step 3b — Lock-file Conan remotes for resolve + install (done)

**Which steps this touches**

| Area | Impact |
|------|--------|
| Step 3 (V2) | **Code fix:** `setRemotesInEngineOptions(..., lockInputs.userRecipe)` (~line 411) |
| Step 5 | E2E: Conan resolve + install both see lock remotes |
| Step 6 / 7 | Tests + manual checks when recipe vs lock `conan-repos` differ |
| Archive / Step 2 | **Unaffected** — Archive uses package URLs in lock-manifest; no engine remotes needed |
| Step 4 / 8 | Unaffected |

**Work**

1. In `installRecipeWithSiblingLockV2`, change ~line 411 from  
   `setRemotesInEngineOptions(engineOptions, recipeInputs.userRecipe)`  
   to  
   `setRemotesInEngineOptions(engineOptions, lockInputs.userRecipe)`.
2. Confirm same `engineOptions` reaches Conan `GetDependencies` **and** Conan `InstallPackages` (already true via `doInstall`) — both need lock `conan-repos`.
3. **Archive:** no separate remotes wiring; lock-manifest package URLs are the source of truth.
4. Tests: when recipe and lock have different `conan-repos`, Conan’s `Options["remotes"]["conan"]` matches the **lock**.
5. Update V2 comments/godoc that still say remotes come from the recipe.

### Step 4 — Conan `--deps` plumbing (SLT + Conan stub)

1. `conan_engine.json` `dependencies` already includes `[ --deps ${deps} ]`.
2. `Options["deps"]` is `map[string][]string` by engine; apack joins the current engine with `;` (`applyEngineDepsOption`).
3. **Conan engine stub (temporary):** `dependencies` accepts `--deps`, logs the value, and continues resolving via `--id` / `--ref` unchanged (must not fail as unknown flag). No unit tests for this stub.
4. SLT/core layer already covers engine-scoped deps options via existing V2 tests.

### Step 5 — Resolve + install end-to-end wiring (done)

Verified against V2 (no new production code — already wired by Steps 3 / 3b / 4):

1. `enginesDepsMap: nil` → `doInstall` → `splitIntoDependentRefs` → `buildDependencyGraph` / `getDepsByEngine`.
2. Precomputed `enginesDepsMapFromLockRecipe` handoff not used on V2.
3. `params.manifest` is lock-manifest → Archive resolve + cross-boundary lookups constrained; `manifestonly` on `engineOptions`.
4. Same `params.manifest` passed to `InstallPackages` / `installByRefs` (`EngineParams.Manifest`).
5. Shared `engineOptions`: lock Conan remotes + `deps`; `fileNameRecipe` = `.slt` path for schema write.

### Step 6 — Tests (core + engine) (done)

Coverage map:

| Requirement | Where |
|-------------|--------|
| Helper Conan ref / lock-manifest / collect refs | `lock_recipe_test.go` |
| Archive `manifestonly` | `TestGetDependenciesManifestOnly` |
| Apack `deps` join | `TestApplyEngineDepsOption` |
| V2 entry + lock remotes + deps map | `TestInstallRecipeWithSiblingLockV2` |
| `SLT_SKIP_LOCK_CHECK` does not divert | `TestInstallUseCase14_4SkipLockCheck` |
| No sibling / missing ref / missing lock archive | `TestInstallRecipeSiblingLockV2Step6` |
| Resolve+install get lock-manifest | `TestInstallRecipeSiblingLockV2ResolveInstallPassesLockManifest` |

Legacy `enginesDepsMapFromLockRecipe` tests kept. Conan `--deps` consumer still stubbed (no engine interpret tests).

### Step 7 — Manual / sanity checklist (deferred)

No coding — owner-driven manual checks after remaining code (Step 8+) lands.

Before calling the overall task done:

- [ ] `slt install -f pkg.slt` without sibling lock behaves as before (lock written after success).
- [ ] Sibling lock `version < 2` (missing/`0`/`1`): install ignores lock for resolve; after **success**, `pkg.lock` is overwritten; after **failure**, lock unchanged.
- [ ] Sibling lock `version >= 2`: resolve/install uses lock; `pkg.lock` bytes unchanged after success **and** after failure.
- [ ] With sibling lock + archive-only recipe: resolve/install stays within lock-manifest.
- [ ] With sibling lock + Conan refs: SLT passes `--deps` (verify via logs/mocks); Conan-side success may depend on parallel Conan work.
- [ ] Sibling lock with different `conan-repos` than recipe: Conan resolve + install use **lock** remotes.
- [ ] Archive sibling-lock install uses package URLs from lock-manifest (no dependence on `archive-repos` in engine options).
- [ ] Missing Conan ref in lock → clear SLT error before engines run.
- [ ] Lock archive pkg absent from generic manifest → clear SLT error.
- [ ] Legacy functions still compile but are not referenced from `installRecipe`.
- [ ] When SLT **does** write/overwrite a `.lock` (`version < 2` or no sibling), new lock has no settings sections; remove-before-write applies on that write path — **not** when leaving a `version >= 2` sibling lock untouched.

### Step 8 — Lock file creation updates

Applies to generated/written **`.lock`** files (install lock rewrite, `slt lock create`, etc. via `SaveRecipeFile` / `writeLockRecipe`).

#### 8.1 — Remove existing `.lock` before write (done)

In `SaveRecipeFile` (`slt_core/commands/common.go`):

1. As the **first** action, run remove-before-write **only when** `fileName` ends with `.lock` (e.g. `strings.EqualFold(filepath.Ext(fileName), ".lock")`) **and** that file already exists — then explicitly remove it (`OSRemove` / equivalent).
2. Then create/write the new file as today.
3. For any non-`.lock` `fileName` (e.g. `.slt`), do **not** remove anything up front; keep current create/write semantics.

Rationale: ensure a clean replace of an existing lock target before rewriting contents.

Tests: `TestSaveRecipeFileRemoveBeforeWriteLock`, `TestSaveRecipeFileRemoveBeforeWriteLockRealFS`.

#### 8.2 — No settings sections in `.lock` (done)

Lock files must contain only:

- optional `version = …`
- `[dependency]`
- `[engine]` (conan-repos / archive-repos as today)

They must **not** contain:

- `[settings]`
- `[conan.settings]`
- `[archive.settings]`
- any other `[*.settings]` / engine-settings tables

Implementation notes:

1. **`SaveRecipeFile`:** when `fileName` is a `.lock`, skip writing `recipe.Settings` and `recipe.EngineSettings` blocks (even if the in-memory recipe still has them). Non-`.lock` saves (e.g. `.slt`) must still write settings as today.
2. **`buildLockRecipe`:** does not copy / default settings into generated lock recipes (`Settings`, `EngineSettings`, including former `dependency-check = true` injection). `add-archive-remotes` still read from the **user** recipe when deciding ArchiveRepos.
3. Keep `[engine]` remotes behavior as today (still allowed / required when present).

Tests: `TestSaveRecipeFileOmitsSettingsForLock`; updated `TestBuildLockRecipeArchiveRemotesSetting`, lock-create, `TestReadWriteRecipeFile`.

#### 8.3 — Tests (covered under 8.1 / 8.2)

### Step 9 — Follow-ups (not this task)

- Conan engine **consumes** `--deps` and builds Conan lock file (accept/log stub landed in Step 4).
- Optional later cleanup: delete unused `installRecipeWithSiblingLock` / `recipeLockValidation` install wiring if product confirms they are permanently obsolete.
- Extend beyond Archive + Conan if needed.

## Tests to add/update (summary)

In `slt_core/commands/install_test.go` (and related):

- Sibling lock with empty/missing Conan `ref` → fail.
- Lock archive pkg missing from generic manifest → fail lock-manifest build.
- Archive resolve uses lock-manifest and does not hit remotes; missing id/version fails.
- Conan dependencies call receives all lock Conan refs in `--deps` / engine options.
- Resolve + install engine params use lock-manifest, not generic manifest.
- No call to `recipeLockValidation` / `installRecipeWithSiblingLock` on the new path.
- No sibling lock → basic flow unchanged.
- Legacy helpers may remain; new path must not depend on precomputed `enginesDepsMapFromLockRecipe` handoff.
- Lock write: existing `.lock` removed before save; generated `.lock` has no `[settings]` / `[*.settings]`; non-lock recipe saves still include settings.

---

# Legacy — Skip Re-Resolution For Lock Install (unused)

> **Status: implemented earlier; keep in code but do not use for sibling-lock install.**  
> Replaced by the active design above.

## Goal (legacy)

Once `pkg.slt` was validated against sibling `pkg.lock`, install from the lock file’s already-resolved package set and skip `splitIntoDependentRefs()` by precomputing `enginesDepsMap`.

## Legacy flow

In `slt_core/commands/install.go`:

- `installRecipeWithSiblingLock()` validates `recipeInputs.userRecipe` against `lockInputs.userRecipe` via `recipeLockValidation`.
- Builds `enginesDepsMap` via `enginesDepsMapFromLockRecipe(lockInputs.userRecipe)`.
- Calls `executePreparedRecipeInstall(...)` with that precomputed map so `doInstall()` skips graph resolution when `params.enginesDepsMap != nil`.

## Legacy agreed design (historical)

Precompute `enginesDepsMap` from the validated lock recipe and pass it through `installParams.enginesDepsMap`:

- normal `slt install` without sibling lock stays unchanged
- other flows still use `buildDependencyGraph()` / `splitIntoDependentRefs()`
- no local-package enrichment on the precomputed map

## Legacy guardrails (historical)

- Do not reuse validation resolver output for installation.
- Do not let `pkg.slt` re-influence version selection after validation.
- Sibling path uses **Conan** remotes from the lock for resolve + install (Discrete actions / Step 3b); Archive uses package URLs in the lock-manifest.
- No `Path` / `LocalPackage` recovery for lock-derived dependencies in that change.

## Legacy tests (historical)

Those tests asserted skip of second resolution and exact lock-map handoff. They should be updated or superseded by the active-flow tests above; leave unused helpers in place unless a later cleanup removes them.

---

# Implementation log

> **Must update this section after each development-plan step is completed.**  
> Record status, date, brief notes (what landed / what was deferred), and key files touched. Keep entries append-only; do not delete prior step history.

| Step | Title | Status | Date | Notes | Files |
|------|-------|--------|------|-------|-------|
| 0 | Spec freeze | done | 2026-07-31 | Requirements, active design, and step-by-step plan captured in this doc | `slt_cli/docs/dev/features/lock/lock-install-flow.md` |
| 1 | Helpers (core) | done | 2026-08-02 | `verifyLock` (refs + Conan remotes), `buildLockManifest`, `collectLockRefsByEngine` + unit tests | `slt_core/commands/lock_recipe.go`, `lock_recipe_test.go` |
| 2 | Archive lookup: lock-manifest only, no remotes | done | 2026-08-02 | `EngineOptionsManifestOnly` + SltEngine resolve path; tests in `TestGetDependenciesManifestOnly` | `engines_api/api.go`, `slt_engine_dependencies.go`, `slt_engine_dependencies_test.go` |
| 3 | New sibling-lock install method + entry wiring | done | 2026-08-02 | `installRecipeWithSiblingLockV2` wired; legacy unused; `SLT_SKIP_LOCK_CHECK` no longer bypasses sibling path | `install.go`, `install_test.go` |
| 3b | Lock Conan remotes for resolve + install | done | 2026-08-02 | V2 uses `lockInputs.userRecipe` for remotes; `TestInstallRecipeWithSiblingLockV2` asserts lock `conan-repos` | `install.go`, `install_test.go` |
| 4 | Conan `--deps` plumbing (SLT + Conan stub) | done | 2026-08-03 | SLT map/`applyEngineDepsOption` already done; Conan `dependencies --deps` accepted + logged (temp stub), resolve still `--id` | `dependencies.go`, `install_params.go` |
| 5 | Resolve + install end-to-end wiring | done | 2026-08-03 | Verified V2: nil enginesDepsMap → graph resolve; lock-manifest on GetDependencies + InstallPackages; lock remotes/deps shared | (audit only) |
| 6 | Tests (core + engine) | done | 2026-08-03 | Added Step6 table + resolve/install lock-manifest e2e; helpers/V2/skip/manifestonly already covered | `install_test.go` (+ existing helper/engine tests) |
| 7 | Manual / sanity checklist | deferred | 2026-08-03 | Skipped for now — run after Step 8 / code completion | n/a |
| 8 | Lock file creation updates | done | 2026-08-03 | 8.1 remove-before-write; 8.2 omit settings from `.lock` (`SaveRecipeFile` + `buildLockRecipe`) | `common.go`, `lock_recipe.go`, tests |
| 9 | Follow-ups (not this task) | n/a | | Tracked for later; Conan engine + optional cleanup | |
| 10 | skipLockFileWrite | done | 2026-08-17 | Sibling-lock V2 sets `skipLockFileWrite` + `applyLockSchemaWriteRule: false`; `generateLockAndConf` skips `.lock` write and reports unchanged | `install.go`, `install_test.go` |
| 11 | Schema-gated routing | done | 2026-08-17 | Sibling lock `version >= 2` → V2; `< 2` → basic install (ignore lock for resolve, may overwrite after success) | `install.go`, `install_test.go` |
## Log detail

### Step 0 — Spec freeze

- Documented active sibling-lock install flow.
- Marked skip-re-resolution path as legacy/unused.
- Added development plan and this implementation log.

### Step 1 — Helpers (core)

- **1.1 `verifyLock`:** done — lives in `lock_recipe.go` / `lock_recipe_test.go`. Non-empty Conan `ref` check (TrimSpace); if Conan pkgs present, require non-empty `ConanRepos`; nil recipe / missing / whitespace-only ref errors; archive pkgs ignored; case-insensitive installer match. Tests: `TestVerifyLock`.
- **1.2 `buildLockManifest`:** done — archive lock pkgs looked up in generic manifest by id/version; miss fails; duplicates skipped; Conan ignored. Tests: `TestBuildLockManifest`.
- **1.3 `collectLockRefsByEngine`:** done (refactored from Conan-only list) — `map[string][]string` by engine; archive skipped; apack applies `;` join per engine. Tests: `TestCollectLockRefsByEngine`.

### Step 2 — Archive lookup: lock-manifest only, no remotes

- Added `enginesapi.EngineOptionsManifestOnly` (`"manifestonly"`).
- `SltEngine.GetDependencies` / resolve helpers: when set, search **only** `params.Manifest`; no remotes; offline local-cache path suppressed even if `offline` is also set.
- Tests: `TestGetDependenciesManifestOnly` (found OK, missing root/transitive fail, no remote calls, precedence over offline).

### Step 3 — New sibling-lock install method + entry wiring

- Added `installRecipeWithSiblingLockV2`; `installRecipe` calls it when a sibling `.lock` exists with schema **`version >= 2`**. Schema `< 2` (missing/`0`/`1`) uses basic install (ignore lock for resolve).
- Legacy `installRecipeWithSiblingLock` kept but unused (commented).
- `SLT_SKIP_LOCK_CHECK` no longer changes sibling-lock install routing.
- V2: recipe roots, lock-manifest, per-engine `deps` map, `manifestonly`, no `recipeLockValidation`, `enginesDepsMap == nil`.
- Follow-up refactor: `Options["deps"]` is `map[string][]string` by engine; `applyEngineDepsOption` joins with `;` in apack `GetDependencies`.
- Conan remotes: see Step 3b.

### Step 3b — Lock Conan remotes for resolve + install

- `setRemotesInEngineOptions(engineOptions, lockInputs.userRecipe)` in V2 (covers Conan resolve + install via shared `engineOptions`).
- Archive unchanged: package URLs in lock-manifest.
- `TestInstallRecipeWithSiblingLockV2` asserts `Options["remotes"]["conan"]` matches lock `conan-repos`, not recipe.

### Step 4 — Conan `--deps` plumbing (SLT + Conan stub)

- SLT: V2 + `collectLockRefsByEngine` + `applyEngineDepsOption` (`;` join, engine-scoped map); `conan_engine.json` has `[ --deps ${deps} ]`.
- Conan engine: temporary stub — `dependencies` accepts `--deps`, logs received value; resolution still uses `--id` / `--ref` only. No unit tests for this stub.

### Step 5 — Resolve + install end-to-end wiring

- Confirmed no extra code needed beyond Steps 3 / 3b / 4.
- V2 sets `enginesDepsMap: nil`, `installSource.manifest = lockManifest`, lock remotes + `deps` + `manifestonly` on shared `engineOptions`, `fileNameRecipe` = recipe `.slt`.
- Resolve: `doInstall` → `splitIntoDependentRefs` → `buildDependencyGraph` → `getDepsByEngine` (`EngineParams.Manifest` = lock-manifest).
- Install: `InstallPackages` / `installByRefs` use the same `params.manifest` + `params.engineOptions`.
- Broader coverage deferred to Step 6.

### Step 6 — Tests (core + engine)

- Added `TestInstallRecipeSiblingLockV2Step6` (no sibling lock; missing/empty Conan ref; lock archive missing from generic manifest).
- Added `TestInstallRecipeSiblingLockV2ResolveInstallPassesLockManifest` (real `doInstall`; Archive GetDependencies + InstallPackages see lock-manifest + `manifestonly`).
- Existing coverage retained: helpers, `TestInstallRecipeWithSiblingLockV2`, skip-lock routing, `TestGetDependenciesManifestOnly`, `TestApplyEngineDepsOption`.

### Step 7 — Manual / sanity checklist

- **Deferred** (2026-08-03): no coding; run owner manual checks after Step 8 / remaining code lands. Checklist left in the development-plan section.

### Step 8 — Lock file creation updates

- **8.1 done:** `SaveRecipeFile` removes an existing `.lock` before create/write (`OSIsNotExist` + `OSRemove`); non-`.lock` unchanged. Tests: `TestSaveRecipeFileRemoveBeforeWriteLock`, `TestSaveRecipeFileRemoveBeforeWriteLockRealFS`.
- **8.2 done:** `.lock` writes omit `[settings]` / `[*.settings]`; `buildLockRecipe` no longer copies or defaults settings (including `dependency-check`). Non-`.lock` saves still write settings. Tests: `TestSaveRecipeFileOmitsSettingsForLock` + updated lock-create / buildLockRecipe / ReadWriteRecipeFile.

### Step 10 — skipLockFileWrite (sibling-lock never touch)

- `installRecipeWithSiblingLockV2` sets `skipLockFileWrite: true` and `applyLockSchemaWriteRule: false`.
- `generateLockAndConf` skips `writeLockRecipe` when `skipLockFileWrite`; human message `"lock file unchanged"`.
- Tests: `skipLockFileWrite leaves existing lock bytes unchanged`; V2 doInstall assertions for skip/write-rule flags.

### Step 11 — Schema-gated routing

- `installRecipe`: sibling lock present → parse schema version; `>= 2` → V2 path; `< 2` (missing/`0`/`1`) → basic install.
- Tests: `sibling lock install routes by schema version`; UseCase 14.4 / V2 fixtures use schema `2+`.

### Step 9 — Follow-ups (not this task)

- _Not started / out of scope for current task_

### Step 10 — Install lock-touch policy

- `installRecipe`: sibling lock `Version >= 2` → `installRecipeWithSiblingLockV2`; else basic install (ignore lock for resolve).
- V2 sets `skipLockFileWrite: true` and `applyLockSchemaWriteRule: false`; `generateLockAndConf` skips `writeLockRecipe` and reports `"lock file unchanged"`.
- Tests: schema routing, `skipLockFileWrite` bytes-unchanged, UseCase3 rejects explicit `>= 2` lock install, enginesDepsMap V2 cases.
