# SLT Lockfile Development Plan

General rule: update the implementation details section after each step completion.

## 1. Spec

### Goal and scope

This document is the working development plan for the overall SLT lockfile feature set.

It should be used across multiple lockfile-related use cases, not only for the first implementation slice.

Completed implementation slices:

- Use case #2 — complete
- Use case #3 — complete
- Use case #4 — complete (unit tests; manual validation pending)
- Use case #6 — complete
- Use case #9 — complete
- Use case #11 — complete, manually; added `--lockfile` support to `slt lock update`
- Use case #7 - it was decided to skip it for now
- Use case #8 - it was decided to skip it for now
- Use case #10 — complete
- Use case #14 — in progress / partially superseded:
  - 14.1 — complete
  - 14.2 — complete
  - 14.3 — **rework in progress** via [lock-install-flow.md](lock-install-flow.md) (`installRecipeWithSiblingLockV2`; Steps 1–6 + 3b + 8 done; Step 7 deferred). Legacy Phase A/B skip-re-resolution path remains in code unused.
  - 14.4 — **superseded for sibling-lock routing**: `SLT_SKIP_LOCK_CHECK` no longer bypasses 14.3; sibling `.lock` always uses V2. Preserve-schema skip path is unused.
- MCUDT-39882 — complete: `lock create` / `lock update` backfill missing `type` (`PackageType`) from `packages_types.json` asset (same source as install `setPackagesTypes`)
- Release-stream-aware `slt lock create` — **implemented with focused automated coverage**: recipe stream is passed into dependency resolution so generated Conan refs carry the selected stream channel. CI/CD full-suite and owner-driven manual validation remain.
- Release-stream-aware `slt lock update` — **planned**: add the same recipe-stream handoff to update resolution and make dry-run report full-reference changes, including release-stream channel changes.

Future use cases should be added to this same document under the shared spec, shared implementation steps, and per-use-case implementation log.

### Source requirements from design docs

The general requirements:
- Lockfile - is .lock file
- Recipe - .slt file
- Recipe drives lock file, I.e. lock file shall be derived from recipe. It can not be that some pkg from recipe is missed in lock file

Source: Confluence design table (screenshots in `C:\Egor\temp\SLT\lock\reqs\use-cases-*.png`).

- Use case #1:
  - Use case: "I have a project but don't have a lockfile and everyone in my team wants to have the same reproducible state. I want to install the latest versions of packages that my project is compatible with and produce a lockfile."
  - Expected result: "Generate a lock file with full package references and the dependencies. No user input is required to generate a lockfile."
  - Command: `slt install -f pkg.slt` or `slt install`
  - Implementation notes (design): no changes
- Use case #2:
  - Use case: "I have a project and I want a lockfile without installing my dependencies"
  - Expected result: "Generates a lockfile with full package references and the resolved dependency graph. By default, SLT looks for pkg.slt in the current directory and writes the lockfile alongside it. Optionally, the user may specify the input pkg.slt file and output lockfile location."
  - Command: `slt lock create` (similar to `conan lock create .`) or `slt lock create -f /path/to/pkg.slt --output /path/to/pkg.lock`
  - Implementation notes (design): Conan via `conan slt dependencies`; archive same logic as current deps resolution. Ticket: MCUDT-39618; MCUDT-39620
- Use case #3:
  - Use case: "I have a lockfile and pkg.slt file with my project and I want my users to install the exact set of dependencies specified in the lockfile"
  - Expected result: "Installs the exact set of dependencies specified in the lockfile. Commandline output should warn users that the lockfile is being used."
  - Command: `slt install` (by default should pick up the lockfile instead of pkg.slt)
  - Implementation notes (design): 
    -- Install flow change: when the input is a recipe path (default cwd `pkg.slt` or explicit `-f <recipe.slt>`), first search for the sibling `.lock` file and use it if present; if the sibling lockfile is absent, keep the current recipe-install flow unchanged.
    -- Active sibling-lock install behavior is documented in [lock-install-flow.md](lock-install-flow.md) (V2: no install-time recipe↔lock validation; lock-manifest + Conan `--deps`).
    -- Historical note: earlier design required pre-install `recipeLockValidation`; that is **not** used on the V2 install path (validation helpers remain for `slt lock test` / tooling).
    -- No behavior change for explicit `slt install -f <path/to/pkg.lock>` beyond #14.1.
    -- When install uses a lockfile, CLI output should print a simple informational line in English, e.g. `Using lock file: <path>`.
- Use case #4
  - Use case: "I have a lockfile and pkg.slt file with my project and I want to install the latest set of dependencies compatible with my pkg.slt file"
  - Expected result: "Installs the latest set of dependencies that are compatible with my pkg.slt file and updates my lockfile."
  - Command: `slt update` (will search for pkg.slt in the current directory) or `slt update -f pkg.slt`
  - SLT discrete actions (conceptual):
    -- delete sibling lock if present: `rm` `[pkg.lock` / `my_pkg.lock]`
    -- run recipe install: `slt install [-f my_pkg.slt]`
  - Resolved behavior for this slice: see **Current implementation slice: use case #4** below.
    -- always delete-sibling-lock (no error if missing) then install; no "nothing to update" gate
    -- losing the old lock when install fails afterward is acceptable
    -- orchestration lives in Core; `--dry-run` is use case #5 (out of scope here)
- Use case #5:
  - Use case: "I have a lockfile and pkg.slt file with my project and I want to see what would be the latest set of dependency it would update to, that are compatible with my pkg.slt file"
  - Expected result: "A diff is printed to the console describing which dependencies would be updated"
  - Command: `slt update --dry-run` or `slt update -f pkg.slt --dry-run`
  - Resolved behavior for this slice: see **Current implementation slice: use case #5** below.
    -- preview of what `slt update` / use case #4 would install — **not** a literal delete-lock + install simulation
    -- diff baseline is **installed packages** (via per-engine `GetInstalledPackages`); the sibling `.lock` is **not** used
    -- console / JSON diff format reused from use case #10
    -- Conan installed-package source: `conan_engine` `list` with `--local-cache` + `--latest-pkgs` (latest version per id in the Conan local cache; not remotes)
- Use case #6:
  - Use case: "I have a lockfile and pkg.slt file with my project, and I want to just update my lockfile without installing the dependencies and within the limits of my pkg.slt."
  - Expected result: "A lockfile is generated with the latest dependencies available as defined in pkg.slt"
  - Command: `slt lock update -f <path/to/pkg.slt>` (design also shows bare `slt lock update` searching cwd)
  - Implementation notes (design): same as #2. Note: if pkg.lock is completely different from pkg.slt — lock will be completely overwritten. Ticket: MCUDT-39618
- Use case #7:
  - Use case: "I have a lockfile and pkg.slt file and I want to update a specific package within the limits of my pkg.slt."
  - Expected result: "A lockfile is generated with updates to only the specified package's version updated to the latest version as specified in pkg.slt. Packages that the package being updated depend on are only updated if required version ranges necessitate it. In the case that dependencies must be updated, they are updated to the latest version as specified in pkg.slt."
  - Command: `slt lock update <package>`
  - Implementation notes (design): call engine deps for `<package>/<version from .slt>`, resolve cross-boundary, get the final list of deps to be updated. New logic: update .lock for these pkgs only and within the limits from pkg.slt. Ticket: MCUDT-39623
- Use case #8:
  - Use case: "I have a lockfile and pkg.slt file and I want to update a specific package to a specific version within the limits of my pkg.slt."
  - Expected result: "A lockfile is generated with updates to only the specified package's version updated as specified in the command line argument. Packages that the package being updated depend on are only updated if required version ranges necessitate it. In the case that dependencies must be updated, they are updated to the latest version as specified in pkg.slt. Example: updating package A from 1.0.0 to 2.0.0 may require package B to be >=3.0.0. If the lockfile currently contains B 2.5.0, B is updated to the latest version allowed by pkg.slt that satisfies >=3.0.0. If the lockfile already contains a compatible version of B, it is left unchanged."
  - Command: `slt lock update <package>/<version>`
  - Implementation notes (design): same as #7 with the diff that input will be `<package>/<version from user>`. Ticket: MCUDT-39623
- Use case #9:
  - Use case: "I have pkg.slt file and all the dependencies already installed on my cache. I want to generate a lockfile."
  - Expected result: "A lockfile is generated with the latest dependencies available as defined in pkg.slt. When searching for the latest version ranges, only the user's local package cache is considered."
  - Command: `slt lock create --offline` (will search for pkg.slt in the current directory) or `slt lock create -f /path/to/pkg.slt --output /path/to/pkg.lock --offline`
  - Implementation notes (design): change to `conan slt dependencies` required: shall search over local cache only then the same logic as for #2. Ticket: MCUDT-39618
- Use case #10:
  - Use case: "I have a pkg.slt and lockfile and want to see what would happen if I updated it."
  - Expected result: "A diff is printed to the console describing how the lockfile would be modified"
  - Command: `slt lock update --dry-run` (will search for pkg.slt and .lock in the current directory) or `slt lock update -f /path/to/pkg.slt --lockfile /path/to/lockfile --dry-run`
  - Implementation notes (resolved): same dependency resolution as #6, but output goes to CLI instead of writing the lock file. `--dry-run` must not modify any lock file. The target lock file must already exist; unlike use case #6, missing lockfile is an error. Diff is computed against whatever lock file is currently on disk, even if it is inconsistent with `pkg.slt`. Ticket: MCUDT-39624
  - for this use-case we need some fancy CLI output, something like:
    ``` 
      Package Changes:

      pkgA 1.0.0 → 2.0.0
      pkgB 2.0.1 → 2.0.2
      pkgC       → 3.0.0
      pkgD 1.0.5 →
      Unchanged Packages:

      pkgE 2.0.0
    ```
  - JSON output:
    should mirror the two console sections with structured arrays, for example:
    ```json
    {
      "packageChanges": [
        { "id": "pkgA", "from": "1.0.0", "to": "2.0.0" },
        { "id": "pkgB", "from": "2.0.1", "to": "2.0.2" },
        { "id": "pkgC", "from": "", "to": "3.0.0" },
        { "id": "pkgD", "from": "1.0.5", "to": "" }
      ],
      "unchangedPackages": [
        { "id": "pkgE", "version": "2.0.0" }
      ]
    }
    ```
- Use case #11:
  - Use case: "I removed a dependency from pkg.slt and want it removed from the lockfile."
  - Expected result: "Removes the dependency and any no-longer-needed transitive dependencies from the lockfile."
  - Command: `slt lock update` (will search for pkg.slt and .lock in the current directory) or `slt lock update -f /path/to/pkg.slt --lockfile /path/to/lockfile`
  - Implementation notes (design): same as #6, with an additional parameter for a different path to the lock file. Ticket: MCUDT-39618
- Use case #12:
  - Use case: "I have a project with a pkg.slt and lockfile and I want to remove a dependency to my project."
  - Expected result: "Removes the dependency to pkg.slt, performs dependency resolution, permanently removes the dependency if resolution succeeds and updates the lockfile."
  - Command: `slt pkg remove <package>/<version>` (assumes default user is silabs) or `slt pkg remove <package>/<version>@nonSilabsUser --engine conan`
  - Implementation notes (design): run `conan slt dependency` for `<package>/<version>`; resolve cross-boundary; remove the resulting pkgs from the lock file; remove `<package>/<version>` from the recipe. Ticket: TBD
- Use case #13:
  - Use case: "I have a project with a pkg.slt and lockfile and I want to add a new dependency to my project."
  - Expected result: "Adds the dependency to pkg.slt, lints, installs (re-resolves without the prior sibling lock), and updates the lockfile on success. On lint failure (without `--force`), recipe changes are rolled back. On install failure, the sibling lock is restored from `.bak`; the recipe keeps the added dependency if lint already passed."
  - Command: `slt pkg add <package>[/version_range] [-f pkg.slt] [--force] [--json] [--escape] [--engine archive|conan]`
  - **Conflict / override:** Older notes here (resolve-first, edit lock directly, `@user`) are **superseded** by the release-stream plan. **Release-stream wins** — see [release-stream-dev.md](../../release-stream-dev.md) § `slt pkg add`. Ticket: TBD
- Use case #14:
  Implement the following changes to the `slt install` flow.
  Implementation order: **14.1 → 14.2 → 14.3 → 14.4** (one sub-requirement at a time).
  Related focused plan for lock-driven install handoff inside 14.3: [lock-install-flow.md](lock-install-flow.md).

  Shared lockfile `version` write rule (used by 14.2 / 14.3 after a successful recipe-driven install):
  - if the lockfile version is **< 2** → set it to **2**
  - if the lockfile version is **> 2** → leave it unchanged
  - if the lockfile version is **exactly 2** → leave it as **2**
  - this rule applies to the lockfile schema `version` field, independent of package versions inside `[dependency]`
  - **14.1** (direct `.lock` install gate) applies only when lock version is **>= 2**; it does not use the write rule above

  --14.1: user is not allowed to install a `.lock` file directly when its schema version is new enough.
    Command under discussion: `slt install -f pkg.lock` (explicit lock path; extension is `.lock`).
    Fail when **both** are true:
    --- input extension is `.lock`
    --- lockfile schema `version` is **>= 2**
    Allowed path when extension is `.lock` and version is **< 2**:
    --- keep the **current** direct-lock install flow
    --- no recipe↔lock validation
    --- SLT installs the `.lock` file as if it were a recipe
    --- after install, overwrite the same `.lock` file and **keep the original lock schema version** (do not bump to 2 on this path)
    Error / invalid input:
    --- if the explicit `.lock` file cannot be read or parsed, or its schema version is unusable/invalid → **fail**
    Scope note (important):
    --- 14.1 applies **only** to explicit `slt install -f <path>.lock`
    --- if the user runs `slt install -f pkg.slt` (or default cwd recipe) and a sibling `.lock` exists — even when that sibling lock version is **< 2** — do **not** use the 14.1 direct-lock path; apply **14.3** (V2 sibling-lock install). `SLT_SKIP_LOCK_CHECK` does **not** divert this path.

  --14.2: when installing a recipe that does **not** have a corresponding sibling `.lock`:
    --- create `<recipe file name>.lock` (same naming rule as today: `pkg.slt` → `pkg.lock`)
    --- apply the shared lockfile version write rule (new lock → effectively version **2**)
    --- do **not** create `.lock` or `.conf` if installation fails
        (already enforced in `doInstall` before `generateLockAndConf`: requires `installErrors.Len() == 0`)
    --- after success, rewrite lock package content from the installed package set
        (current `generateLockAndConf` / `buildInstalledLockPackages` behavior) and apply the version write rule
    --- single-version Archive example: recipe requests `zap/1.2.3`, machine retains `zap/3.4.5` → lock `zap/3.4.5` and its dependencies. By contrast, `slt lock update` may pin `1.2.3` again without changing the installed ZAP.

  --14.3: when installing a recipe that **has** a corresponding sibling lock file:
    --- active implementation: `installRecipeWithSiblingLockV2` (detailed plan: [lock-install-flow.md](lock-install-flow.md))
    --- **no** recipe↔lock validation on this path (`recipeLockValidation` unused for install)
    --- recipe packages are install **roots**; lock constrains resolution/install:
        ---- Archive: **lock-manifest** (generic-manifest subset by lock id/version) + `manifestonly`; package download URLs come from lock-manifest entries (no Archive engine remotes)
        ---- Conan: lock refs via engine option `deps` (`--deps`); Conan remotes from the **lock** `[engine].conan-repos` for resolve **and** install
    --- normal dependency graph resolution still runs (`enginesDepsMap == nil`); do **not** use the legacy precomputed lock-map handoff
    --- v2+ sibling locks are read-only on success and failure. For a direct single-version Archive requirement such as `zap/1.2.3`, a unique `zap/3.4.5` pin may satisfy the root even though its version differs. See [Single-version Archive roots](lock-install-flow.md#single-version-archive-roots) for catalog checks, failure cases, and transitive dependencies.
    --- a sibling lock with schema version **< 2** uses basic recipe install and is replaced only after success, as in 14.2
    --- legacy `installRecipeWithSiblingLock` / Phase A skip-re-resolution remains in code but is **unused**

  --14.4: historically `SLT_SKIP_LOCK_CHECK=1` skipped validation and fell through to recipe-driven resolve while preserving sibling lock schema version.
    --- **superseded for routing:** sibling lock always takes 14.3 V2; env no longer bypasses lock-driven install
    --- `preserveLockSchemaVersion` / skip helpers may still exist in code for cleanup later; not used by current sibling-lock install
    --- env value was exactly `1` when this path was active

Use cases #12 and #13 are package-editing flows; they are not the initial focus of this document.

### Shared feature requirements

- `pkg.slt` defines dependency requirements.
- `pkg.lock` records the exact resolved dependency graph.
- Lockfiles are intended for reproducible builds.
- Most new logic belongs in Core, with CLI surface added on top.
- Conan dependency resolution should reuse the existing `conan slt dependencies` flow.
- Archive dependency resolution should reuse the existing archive dependency logic, but archive version-range support may be a prerequisite for full parity.
- Recipe-to-lock verification belongs to `slt install`, not to the initial `lock create` implementation.
- MVP priority from the design:
  - Conan-first
  - archive second

### Current implementation slice: use case #2

- Primary use case:
  Generate a lockfile for an existing project without installing dependencies.
- Default behavior:
  When no input path is provided, SLT searches for `pkg.slt` in the current directory.
- Output behavior:
  By default, SLT writes the lockfile next to the input recipe.
- Optional paths:
  The user may specify both the input recipe path and the output lockfile path.
- Expected content:
  The generated lockfile must contain:
  - full package references
  - the resolved dependency graph
- Example commands from design:
  - `slt lock create`
  - `slt lock create -f /path/to/pkg.slt --output /path/to/pkg.lock`
- JSON output:
  when `--json` is used, the command should follow the existing install-style lock output convention and return the lockfile location in JSON form.
- Related ticket:
  `MCUDT-39618`

### Implemented enhancement: release-stream-aware `slt lock create`

`slt lock create` predates the release-stream feature. Its existing resolve-and-write flow parses top-level `release-stream`, but does not yet pass that value into engine dependency resolution. The lock command must be brought into the established release-stream handoff without changing the lock schema or command surface.

Required behavior:

1. Read `release-stream` from the input `.slt` recipe using the existing recipe parser and validation gates.
2. When the recipe stream is non-empty, set `EngineOps.relstream` before resolving the dependency graph.
3. Reuse the existing per-package engine behavior:
   - a stream-aware Conan package receives the recipe stream as its resolved channel;
   - an escaped package does not receive the stream;
   - a non-stream-aware package is unchanged;
   - Archive and other non-Conan packages are unchanged.
4. Write the exact resolved Conan refs returned by dependency resolution into the schema-v2 lock. A stream-aware pin therefore contains `@silabs/<stream>` (or the resolved Conan user with that stream channel).
5. Do **not** persist top-level `release-stream` in the `.lock`. It remains a recipe-only property; stream identity in a lock is represented by the resolved Conan refs.
6. Preserve current `slt lock create` flags, human/JSON output, offline behavior, remotes, and no-install side-effect rules.
7. Recipes that omit `release-stream` keep the existing lock-create behavior.

This enhancement is intentionally scoped to `slt lock create`. The separate `slt lock update` enhancement is specified below.

### Shared architectural requirements

- Introduce a dedicated `slt lock` command family in CLI.
- Keep lockfile logic distinct from install side effects.
- Reuse existing recipe parsing and dependency resolution primitives wherever possible.
- Keep lockfile format compatible with the existing recipe/lock TOML writer.
- Preserve relevant recipe metadata where applicable:
  - recipe version
  - remotes
  - settings
  - engine settings
- Use the existing core global lock (`core.lock`) so new lockfile commands do not race with install/update/uninstall.

### Derived functional requirements for use case #2

- Add a new CLI command group `slt lock` with subcommand `create`.
- `slt lock create` must accept:
  - `-f, --file` for input recipe path
  - `--output` for output lockfile path
  - `--offline` for local-cache-only resolution (added with use case #9)
- `slt lock create` must support `--json` immediately.
- If `--file` is omitted, the command must use `<cwd>/pkg.slt`.
- If `--output` is omitted, the command must derive the lockfile path from the recipe path:
  - `pkg.slt` -> `pkg.lock`
  - same directory as the recipe
- The command must parse the recipe using the existing recipe reader and validation rules.
- The command must resolve dependencies using the existing cross-boundary dependency logic already used by install.
- When the recipe contains a non-empty `release-stream`, the command must pass it to dependency resolution as `EngineOps.relstream`; it must not copy the top-level property into the generated lock.
- The command must write a lockfile in the existing SLT recipe/lock format produced by `SaveRecipeFile`.
- For JSON output, the response should be consistent with the existing install lock output style:
  `{ "lock": "<path>" }`
- The command must not install packages.
- The command must not modify `local.json`, `tools.json`, `sdks.json`, shortcuts, or installed package state.
- The command must not run postinstall hooks.
- The command must not generate `.slconf` files as a side effect.

### Error-handling requirements

- Error if the default or user-specified `pkg.slt` file does not exist.
- Error if the recipe is invalid.
- Error if dependency resolution fails in any engine.
- Error if the output path cannot be created or written.
- Error if required engine information cannot be determined from the manifest.

### Non-goals for use case #2

- No dependency installation.
- No recipe-to-lock verification logic. That belongs to `slt install`, per the design.
- No lock update behavior. That is a separate use case.
- No package-specific lock update behavior.

### Current implementation slice: use case #6

- Primary use case:
  Update an existing lockfile to the latest dependency versions allowed by `pkg.slt`, without installing packages.
  If the sibling lockfile does not exist yet, the command creates it (same resolve-and-write path as an update).
- Current CLI flags:
  - `-f, --file` — optional path to the input recipe
  - `--lockfile` — optional path to the target lock file (added later as part of use case #11)
  - `--json` — optional JSON output
  - **No `--output` flag.** Unlike `slt lock create`, `slt lock update` never uses `--output`.
- Lockfile path rule:
  - when `--lockfile` is omitted, use the derived sibling lock path
  - input recipe `<dir>/<name>.slt` → lockfile `<dir>/<name>.lock`
  - examples: `pkg.slt` → `pkg.lock`, `recipe.slt` → `recipe.lock`
  - when `--lockfile` is provided, use that explicit target path
- Command behavior:

  **`slt lock update -f <my-path>/recipe.slt`**
  1. Fail if `<my-path>/recipe.slt` does not exist.
  2. Derive lock path `<my-path>/recipe.lock`, unless `--lockfile` explicitly overrides it.
  3. If the target lockfile exists → update (re-resolve from recipe, write lock).
  4. If the target lockfile does not exist → create (same re-resolve-and-write path).

  **`slt lock update`** (no arguments)
  1. Resolve recipe path as `<cwd>/pkg.slt` using `os.Getwd()` (current working directory, same as `lock create`).
  2. Fail if `<cwd>/pkg.slt` does not exist.
  3. Derive lock path `<cwd>/pkg.lock`.
  4. If `<cwd>/pkg.lock` exists → update.
  5. If `<cwd>/pkg.lock` does not exist → create.

- Expected resolution behavior:
  Same as `slt lock create`: re-resolve the **full** dependency graph from the recipe only (the existing lockfile is not read for resolution). Resolution uses the existing cross-boundary dependency logic (`splitIntoDependentRefs`).
- Expected lockfile behavior:
  The lockfile is **completely overwritten** with a fresh result derived from the recipe. Technically this is the same resolve-and-write path as `slt lock create`; the written lockfile must contain:
  - full package references
  - the newly resolved dependency graph
  - recipe metadata preserved from the input recipe where applicable (version, remotes, settings, engine settings)
- Overwrite rule (general requirement + use case #6):
  Recipe drives lock: every package required by the recipe must appear in the lock; nothing removed from the recipe may remain in the lock.
  `slt lock update` always performs a **full lockfile rewrite** — same as `slt lock create`. The existing lock is not merged or patched.
  Packages removed from the recipe are naturally omitted from the new lockfile (this also covers use case #11 pruning as part of a full update).
- Example commands:
  - `slt lock update`
  - `slt lock update -f /path/to/pkg.slt`
  - `slt lock update -f /path/to/pkg.slt --lockfile /path/to/pkg.lock`
  - `slt lock update -f /path/to/recipe.slt --json`
- JSON output:
  when `--json` is used, return the lockfile location in the same install/create shape:
  `{ "lock": "<path>" }`
- Related ticket:
  `MCUDT-39618`

### Implemented enhancement: release-stream-aware `slt lock update`

`slt lock update` predates the release-stream feature. Like the original lock-create flow, its input preparation parses top-level `release-stream` but does not pass that value into engine dependency resolution. The command must use the established release-stream handoff for both write mode and `--dry-run`.

Required behavior:

1. Read `release-stream` from the input `.slt` recipe using the existing recipe parser and validation gates.
2. When the recipe stream is non-empty, set `EngineOps.relstream` before resolving the dependency graph.
3. Reuse the existing per-package engine behavior without adding another stream-resolution algorithm:
   - a stream-aware Conan package receives the recipe stream as its resolved channel;
   - an escaped package does not receive the stream;
   - a non-stream-aware package is unchanged;
   - Archive and other non-Conan packages are unchanged.
4. Normal update mode writes the exact resolved Conan refs into the schema-v2 lock. A stream-aware pin therefore contains `@silabs/<stream>` (or the resolved Conan user with that stream channel).
5. Do **not** persist top-level `release-stream` in the `.lock`. It remains a recipe-only property; stream identity in a lock is represented by resolved Conan refs.
6. Preserve current `slt lock update` flags, lock-path rules, human/JSON success output, remotes, full-rewrite behavior, and no-install side-effect rules.
7. Recipes that omit `release-stream` keep the existing lock-update behavior.
8. Apply the same release-stream-aware resolution in `--dry-run`; dry-run computes the exact lock that normal update would write but does not write it.
9. Dry-run package comparison must include both package version and the complete resolved reference. A same-version reference change—including user, channel/release stream, revision, or flags—is a package change rather than an unchanged package.
10. For version changes, preserve the current version-oriented `from` / `to` display. When versions are equal but references differ, put the complete old and new references in `from` / `to` so the channel or other reference difference is visible. Preserve the existing JSON schema.

### Derived functional requirements for use case #6

- Add a new CLI subcommand `slt lock update`.
- `slt lock update` must accept:
  - `-f, --file` for input recipe path (optional)
  - `--lockfile` for target lockfile path (optional; added later as part of use case #11)
  - `--json` for JSON output (optional)
- `slt lock update` must **not** accept `--output`.
- If `--file` is omitted, the command must use `<cwd>/pkg.slt` where `<cwd>` comes from `os.Getwd()`.
- When `--lockfile` is omitted, the lockfile path must be derived from the recipe path using the same rule as `lock create`:
  - `<dir>/pkg.slt` → `<dir>/pkg.lock`
  - `<dir>/recipe.slt` → `<dir>/recipe.lock`
  - same directory as the recipe; base name with `.slt` replaced by `.lock`
- When `--lockfile` is provided, use that explicit normalized absolute path instead.
- If the target lockfile already exists, treat the operation as an update.
- If the target lockfile does not exist, treat the operation as a create (regenerate); this is **not** an error for use case #6 / current write-mode behavior.
- Update and create share the **identical** Core resolve-and-write implementation (`resolveLockCreate`, `writeResolvedLock`); only CLI path rules and user-facing messaging differ.
- The command must parse the recipe using the existing recipe reader and validation rules.
- The command must resolve dependencies through the same cross-boundary dependency logic as `slt lock create` (no separate update/latest resolution mode).
- The command must write the lockfile through the shared lock helper layer (`buildLockRecipe`, `writeLockRecipe`, etc.).
- The command must not install packages.
- The command must not modify `local.json`, `tools.json`, `sdks.json`, shortcuts, or installed package state.
- The command must not run postinstall hooks.
- The command must not generate `.slconf` files as a side effect.
- No engine override flags; keep the command strictly recipe/manifest-driven (same as `lock create`).

### Error-handling requirements for use case #6

- Error if the recipe file does not exist:
  - user-specified path from `-f / --file`, or
  - default `<cwd>/pkg.slt` when `-f` is omitted.
- Error if the recipe is invalid.
- Error if dependency resolution fails in any engine.
- Error if the target lockfile path cannot be created or written.
- Error if required engine information cannot be determined from the manifest.
- **Not** an error if the target lockfile does not exist yet; proceed with create/regenerate semantics.

### `lock create` vs `lock update` (use cases #2 and #6)

| | `slt lock create` | `slt lock update` |
|---|---|---|
| Recipe default | `<cwd>/pkg.slt` | `<cwd>/pkg.slt` |
| Recipe flag | `-f / --file` | `-f / --file` |
| Lock path | `--output` optional; else derived sibling `.lock` | Derived sibling `.lock` by default; optional `--lockfile`; no `--output` |
| Resolution / write | Full resolve from recipe; overwrite lock | **Same** — full resolve from recipe; overwrite lock |
| User message | Always "Lock file created" | "Lock file updated" if lock existed, else "Lock file created" |
| Missing lockfile | N/A (always writes) | Create/regenerate (not an error) |
| Missing recipe | Error | Error |
| Installs packages | No | No |
| Offline (`--offline`) | Yes (use case #9) | No |

### Non-goals for use case #6

- No dependency installation.
- No package-scoped lock update (`slt lock update <package>` — use case #7).
- No package/version-targeted lock update (`slt lock update <package>/<version>` — use case #8).
- No dry-run diff output (`--dry-run` — use case #10).
- No offline-only resolution (`--offline` — use case #9; implemented on `slt lock create` only).
- No recipe-to-lock verification logic. That belongs to `slt install`.

### Current implementation slice: use case #9

- Primary use case:
  Generate a lockfile from `pkg.slt` when dependencies are already present in the local package cache, without installing packages.
- Default behavior:
  Same as use case #2 — when no input path is provided, SLT searches for `pkg.slt` in the current directory and writes the lockfile alongside it unless `--output` is specified.
- Offline behavior:
  When `--offline` is set, dependency resolution is limited to the local cache. For Conan-backed recipes this is implemented by passing `--offline` to `conan slt dependencies`.
- Example commands:
  - `slt lock create --offline`
  - `slt lock create -f /path/to/pkg.slt --output /path/to/pkg.lock --offline`
- JSON output:
  Same as use case #2 — `{ "lock": "<path>" }` when `--json` is used.
- Scope for this slice:
  - `slt lock create` only
  - `slt lock update` does **not** expose `--offline` yet
  - Conan engine passthrough is implemented; archive offline parity is not part of this slice
- Related ticket:
  `MCUDT-39618`

### Derived functional requirements for use case #9

- Extend `slt lock create` with:
  - `--offline` (bool, default `false`)
- CLI must forward the flag through `metadata.ArgOffline`.
- Core `prepareLockCreateInputs(...)` must:
  - read `metadata.ArgOffline` with default `false`
  - validate the argument type
  - when `true`:
    - set `engineOpts.Options["offline"] = true`
    - force `engineOpts.Options["checkupdates"] = false`
    - force `engineOpts.Options["update"] = false` (even if `metadata.ArgCheckUpdates` was supplied)
- Dependency resolution must reuse the same resolve-only path as use case #2 (`resolveLockCreate(...)`); only engine options differ.
- Conan engine command template must accept the offline option and forward `--offline` to `conan slt dependencies` when set.
- Archive offline behavior was **not** part of the initial use case #9 slice. It was implemented later for archive resolution using local-cache-only package lookup.
- The command must not install packages and must preserve the same no-side-effects rules as use case #2.

### Error-handling requirements for use case #9

- Same recipe, manifest, resolution, and output-path errors as use case #2.
- Error if `metadata.ArgOffline` is present but not a `bool`.

### Non-goals for use case #9

- No `--offline` on `slt lock update` (explicit product decision).
- No `--offline` support on `slt lock update` in this slice (Conan-first delivery order; archive offline on `slt lock create` was implemented later).
- No changes to install/update offline behavior beyond what the shared engine option already supports.
- `installParams.isOffline` in `install.go` is an unused stub and is **not** part of this slice.

### Current implementation slice: use case #10

- Primary use case:
  Preview how `slt lock update` would modify an existing lockfile, without writing any changes.
- Current code state before this slice:
  `slt lock update` already supports `-f / --file`, `--lockfile`, and `--json`, but it always writes the resolved lockfile. There is currently no compare-only / dry-run path.
- CLI flags for this slice:
  - `-f, --file` — optional path to the input recipe
  - `--lockfile` — optional path to the target lock file; if omitted, derive sibling `.lock` from the recipe path
  - `--dry-run` — required switch for preview-only behavior in this slice
  - `--json` — optional JSON output
- Lockfile existence rule:
  - use case #10 requires an existing target lock file
  - if `--lockfile` is omitted, the derived sibling lockfile must exist
  - if `--lockfile` is provided, that explicit target file must exist
  - unlike use case #6 write mode, missing target lockfile is an error in dry-run mode
- Resolution behavior:
  - same as use case #6: re-resolve the full dependency graph from `pkg.slt` only
  - the on-disk lockfile is **not** used as an input to dependency resolution
  - the on-disk lockfile **is** used as the diff baseline
- Diff baseline rule:
  - compare the newly resolved lock result against whatever lockfile is currently on disk
  - do not perform recipe-to-lock verification as part of this use case
  - even if the existing lockfile is inconsistent with `pkg.slt`, still diff it as-is against the newly resolved result
- Output behavior:
  - `--dry-run` must not write the lock file
  - `--dry-run` must not modify `local.json`, `tools.json`, `sdks.json`, shortcuts, or installed package state
  - `--dry-run` must not run postinstall hooks
  - `--dry-run` must not generate `.slconf`
  - console output must contain two sections:
    - `Package Changes`
    - `Unchanged Packages`
  - `Unchanged Packages` must be printed, matching the example in the source requirements
  - Core formats the logical dry-run diff content; CLI-only presentation adds colorized headers and tabulated body output for non-JSON mode
- Console diff semantics:
  - package added to the new resolved lock only:
    - `pkgC          → 3.0.0`
  - package removed from the new resolved lock relative to the current on-disk lock:
    - `pkgD 1.0.5 →`
  - package version/reference changed:
    - `pkgA 1.0.0 → 2.0.0`
  - package unchanged:
    - print under `Unchanged Packages`
- JSON output:
  - JSON should mirror the console structure with two top-level sections:
    - `packageChanges`
    - `unchangedPackages`
  - recommended shape:
    - `packageChanges`: array of objects with `id`, `from`, and `to`
    - `unchangedPackages`: array of objects with `id` and `version`
  - initial target example:
    `{ "packageChanges": [...], "unchangedPackages": [...] }`
- Example commands:
  - `slt lock update --dry-run`
  - `slt lock update -f /path/to/pkg.slt --dry-run`
  - `slt lock update -f /path/to/pkg.slt --lockfile /path/to/pkg.lock --dry-run`
  - `slt lock update -f /path/to/pkg.slt --lockfile /path/to/pkg.lock --dry-run --json`
- Related ticket:
  `MCUDT-39624`

### Derived functional requirements for use case #10

- Extend `slt lock update` with `--dry-run`.
- Keep the same recipe-path and lockfile-path normalization rules as the current `slt lock update`.
- In dry-run mode, require that the target lockfile already exists.
- In dry-run mode, parse the current lockfile from disk to use as the diff baseline.
- In dry-run mode, reuse the existing update resolution path (`prepareLockUpdateInputs(...)`, `resolveLockCreate(...)`) to compute the would-be new lock result.
- In dry-run mode, do **not** call the shared write path (`writeResolvedLock(...)`).
- Add a dedicated diff formatter for:
  - human-readable console output
  - JSON output
- The diff must include both:
  - changed packages
  - unchanged packages
- The diff must compare the current on-disk lockfile against the newly resolved lock result, even if the current lockfile is stale or inconsistent with the recipe.

### Error-handling requirements for use case #10

- Error if the recipe file does not exist.
- Error if the target lockfile does not exist.
- Error if the existing lockfile cannot be read or parsed.
- Error if the recipe is invalid.
- Error if dependency resolution fails in any engine.
- Error if required engine information cannot be determined from the manifest.

### Non-goals for use case #10

- No lockfile writes.
- No install behavior.
- No package-scoped updates (`#7`, `#8`).
- No recipe-to-lock verification logic.
- No offline mode on `slt lock update`.

### Current implementation slice: use case #3

- Related focused dev plan:
  - active sibling-lock install flow: [lock-install-flow.md](lock-install-flow.md)
- Primary use case:
  Install dependencies constrained by `pkg.lock` when installing from `pkg.slt` with a sibling lock (recipe roots + lock-manifest / lock Conan refs).
- Command entry behavior:
  - `slt install` with no `-f`:
    - resolve the default recipe path as `<cwd>/pkg.slt`
    - derive the sibling lock path `<cwd>/pkg.lock`
    - if the sibling lock exists, use lock-driven install behavior (`installRecipeWithSiblingLockV2`)
    - if the sibling lock does not exist, keep the current recipe-install flow unchanged
  - `slt install -f /path/to/recipe.slt`:
    - use the explicit recipe path
    - derive the sibling lock path `/path/to/recipe.lock`
    - if the sibling lock exists, use lock-driven install behavior (`installRecipeWithSiblingLockV2`)
    - if the sibling lock does not exist, keep the current recipe-install flow unchanged
  - `slt install -f /path/to/recipe.lock`:
    - historically: keep existing explicit-lock handling
    - **superseded / refined by use case #14.1**: explicit `.lock` install is allowed only when lock schema version is **< 2**; version **>= 2** must fail
    - recipe install with a sibling lock (including sibling version **< 2**) follows use case **#14.3** (V2), not the explicit-lock path
- Validation behavior:
  - **install path (14.3 V2):** no recipe↔lock validation
  - `recipeLockValidation(...)` / `slt lock test` remain available as standalone validation tooling; not invoked by sibling-lock install
- Hidden validation test command:
  - a hidden CLI helper command exists for manual validation testing: `slt lock test -f <path>`
  - this command is intended for development / testing only; it is not part of the normal user-facing lock workflow
  - the command calls `Core.LockValidate(path string) error`
  - accepted input:
    - a `.slt` file path
    - a folder path
  - file behavior:
    - input must have `.slt` extension, otherwise return error
    - derive the sibling `.lock` file and validate the pair when that sibling exists
    - if the sibling `.lock` file is absent, skip without error
  - folder behavior:
    - recursively scan the root folder and all subfolders for `.slt` files
    - for each `.slt`, derive only its sibling `.lock` file
    - validate each discovered sibling pair
    - skip `.slt` files that do not have a sibling `.lock`
    - combine all validation failures into one returned error string
  - implementation note:
    - `LockValidate(...)` may still reuse preparation similar to legacy `installRecipeWithSiblingLock(...)` for validation-only; it must not perform installation side effects
- Install behavior while using a sibling lockfile (14.3 V2):
  - recipe packages = roots; lock-manifest for Archive; lock Conan refs via `--deps`; Conan remotes from lock; graph resolution still runs
  - print `Using lock file: <path>` when selected
  - post-success lock overwrite + schema write rule unchanged in intent (full rewrite; see 14.3)
- Error-handling requirements:
  - missing Conan `ref` in lock → fail before engines
  - archive id/version in lock missing from generic manifest → fail (`buildLockManifest`)
  - if the sibling lockfile is absent, do not treat that as an error; fall back to the current recipe-install flow
- Non-goals for this slice:
  - explicit `slt install -f <path/to/pkg.lock>` behavior for lock schema version **>= 2** is now owned by use case **#14.1** (must fail); version **< 2** keeps the historical direct-lock path
  - no changes to `--check-updates`
  - lock-write details (delete-before-write; omit settings) tracked in [lock-install-flow.md](lock-install-flow.md) Step 8
  - Conan engine `--deps` consumer behavior may be parallel work (see lock-install-flow follow-ups)

### Current implementation slice: use case #4

- Primary use case:
  Re-install the latest dependency set allowed by the recipe, and refresh the sibling lockfile, by forcing the no-sibling-lock install path (#14.2).
- Conceptual flow (must match product intent):
  1. resolve the recipe path
  2. derive the sibling lock path (`DeriveLockFilePath` / same naming as install: `pkg.slt` → `pkg.lock`, `my_pkg.toml` → `my_pkg.lock`)
  3. if the sibling `.lock` exists, delete it; if absent, proceed with no error
  4. print an explicit English line that the lock file is being removed (when a delete actually happens)
  5. run the existing recipe `Install` path for that recipe (all dependency / engine / settings info comes from the recipe — do not invent a parallel resolver)
- Why this works with #14:
  - deleting the sibling lock makes the following install take **#14.2** (recipe without sibling lock → re-resolve latest → write new lock at schema rules for a new lock)
  - this intentionally bypasses **#14.3** lock-pinned install; no `SLT_SKIP_LOCK_CHECK` required
- Command entry behavior (CLI):
  - **Existing package-update modes stay unchanged:** package ids, `-p` / `--path`, `-a` / `--all`, `-l` / `--list`, `--self`, `--engine` (hidden), `--force-update` (hidden), `--no-cleanup`, `--skip-running-check`
  - Add `-f, --file` for an explicit recipe path used by the recipe-update flow
  - Bare `slt update` (no ids, no `-p` / `--all` / `--list` / `--self` / engine-self paths):
    - look for `<cwd>/pkg.slt`
    - if that file exists → run the recipe-update flow for it
    - if it does not exist → keep today’s behavior (print help)
  - `slt update -f <path>`:
    - run the recipe-update flow for `<path>`
    - accepted input: any file extension **except** `.lock` (e.g. `.slt`, `.toml`, or other)
    - reject `.lock` with a clear error (recipe update must not take a lock file as input)
- Mutual exclusion / conflicts (hard errors):
  - `-f` must not be combined with package ids, `-p`, `--all`, `--list`, or `--self` (and the other existing update-only modes that mean “package update,” not “recipe update”)
- Lock path rules:
  - sibling lock only; **no `--lockfile`** flag for this use case
  - missing sibling lock is **not** an error
- Install handoff:
  - Core owns orchestration (delete sibling lock, then install)
  - pass the recipe path into the existing install machinery; do not add recipe-update-specific install flags in this slice
  - install defaults / recipe contents drive resolution (including whatever install already does for check-updates, engines, settings from the recipe)
  - after a successful install, lock rewrite / schema version behavior is whatever #14.2 already does for “recipe install with no sibling lock”
- Failure semantics:
  - if install fails after the sibling lock was deleted, the old lock may be gone — **accepted**
  - always run install when the recipe-update flow is selected; there is **no** early “nothing to update” exit
- Core locking note:
  - both `Update` and `Install` currently take `core.lock`
  - recipe-update orchestration must call a lock-free install entry (or equivalent) so Core does not double-lock
- User-facing output:
  - when a sibling lock is deleted: print an explicit line, e.g. `Removing lock file: <path>`
  - then surface the normal install result / progress for that recipe
  - when `--json` is used on this path, follow install’s JSON result shape for the install step (not the package-update `[]UpdatePkg` list format)
- Example commands:
  - `slt update` (cwd has `pkg.slt`)
  - `slt update -f pkg.slt`
  - `slt update -f /path/to/my_pkg.toml`
- Error-handling requirements:
  - bare `slt update` with no `<cwd>/pkg.slt` → **help** (not an error)
  - error if **explicit** `-f` path is missing / unreadable
  - error if `-f` path has extension `.lock`
  - error if `-f` is combined with conflicting package-update flags/args
  - error if recipe install itself fails (same as `slt install -f …`)
  - **not** an error if sibling `.lock` is absent
- Non-goals for this slice:
  - `--dry-run` / diff output (use case #5)
  - `--lockfile` alternate lock path
  - package-scoped recipe updates (use cases #7 / #8 — skipped)
  - changing existing package-update behavior for ids / `-p` / `--all` / `--list` / `--self`
  - a separate “check whether updates exist” gate before install

### Current implementation slice: use case #5

- Primary use case:
  Preview what `slt update` (use case #4) would change, without deleting the lock, installing packages, or writing any files.
- Why this is not “#4 with different output”:
  - `#4` deletes the sibling lock then runs recipe install
  - dry-run must not delete the lock and must not install
  - therefore `#5` re-resolves from the recipe and diffs against **installed packages**, not against the lockfile
- Conceptual flow:
  1. resolve the recipe path (`-f` or default `<cwd>/pkg.slt`)
  2. read / parse the recipe
  3. resolve the full latest dependency graph from the recipe (same install-style / cross-boundary resolution used for recipe-driven installs and lock create)
  4. obtain installed packages from each relevant engine via a **new** `EngineAPI` method (working name: `GetInstalledPackages`)
  5. diff the resolved graph against that installed set
  6. print the diff in the use case #10 console / JSON format
- Lockfile:
  - **not read**, **not written**, **not required**
  - missing sibling `.lock` is irrelevant (ignored)
- Command entry behavior (CLI):
  - `slt update --dry-run` — discover `<cwd>/pkg.slt` (same as `#4`); if that file exists → run dry-run; if missing → print help (same as bare `slt update` / use case #4)
  - `slt update -f <path> --dry-run` — use explicit recipe path; **error** if that path is missing / unreadable
  - accepted recipe extensions: same as `#4` — any extension **except** `.lock`
  - reject `.lock` with a clear error
  - when `--dry-run` is set, the **only** other allowed recipe-update arg is `-f` / `--file` (plus global `--json`)
  - reject combining `--dry-run` with package ids, `-p`, `--all`, `--list`, `--self`, or other package-update modes
- New engine API:
  - add `GetInstalledPackages` to `EngineAPI` in `slt_engines/engines_api/api.go`
  - for v1, engines return the full installed set (`id=*`); Core filters to the resolved graph when diffing
  - Core calls it on each relevant engine, then merges results for diffing
  - **Archive engine:** implement by reading archive packages from `local.json` (all archive packages are recorded there, including archive dependents such as `slc-cli` under a root like `platform`). When multiple versions of the same package id are present, return **only the latest version per id** (same “latest installed per pkg” rule as Conan).
  - **Conan engine:** read Conan packages from `local.json` (same source as `slt locate`), latest version per id. Do **not** use Conan `--local-cache` — cache contents from dependency resolution / downloads are not SLT installs and would falsely show as unchanged in dry-run.
- Diff baseline / comparison rules:
  - compare only packages that appear in the **newly resolved graph** (do not treat unrelated `local.json` entries as removals)
  - for each resolved package id, look up the installed version from the merged engine installed lists
  - version changed → `Package Changes` (`from → to`)
  - not installed → `Package Changes` (add: empty `from`, `to` = resolved version)
  - same version → `Unchanged Packages`
  - removals (`from` set, empty `to`): **not expected** for predicting `#4` (install does not prune unrelated / removed locals); omit unless a later decision says otherwise
- Output behavior:
  - reuse the use case #10 formatter / structure:
    - console sections: `Package Changes` and `Unchanged Packages`
    - JSON: `{ "packageChanges": [...], "unchangedPackages": [...] }` with the same field shapes as #10
  - Core owns the logical diff content; CLI may apply the same colorized presentation used for `slt lock update --dry-run`
  - when nothing would change, still emit both sections (possibly empty changes + populated unchanged), and support `--json`
- Side-effect rules (`--dry-run` must not):
  - delete or write any `.lock`
  - install / uninstall packages
  - modify `local.json`, `tools.json`, `sdks.json`, shortcuts
  - run postinstall hooks
  - generate `.slconf`
- Orchestration:
  - Core owns the dry-run flow (resolve → get installed → diff → format)
  - CLI is thin: path / flag validation, forward `--dry-run` + recipe path + `--json`, print result
- Example commands:
  - `slt update --dry-run`
  - `slt update -f pkg.slt --dry-run`
  - `slt update -f /path/to/my_pkg.toml --dry-run`
  - `slt update -f pkg.slt --dry-run --json`
- Error-handling requirements:
  - bare `slt update --dry-run` with no `<cwd>/pkg.slt` → **help** (not an error); same discovery rule as use case #4
  - error if **explicit** `-f` path is missing / unreadable / invalid
  - error if `-f` has extension `.lock`
  - error if `--dry-run` is combined with disallowed update flags/args
  - error if dependency resolution fails
  - error if `GetInstalledPackages` fails for a required engine
  - **not** an error if sibling `.lock` is absent
- Open item (Conan source — **resolved / revised**):
  - Conan `GetInstalledPackages` uses `local.json` (installer type `conan`), matching `slt locate`. Earlier `--local-cache` choice was reversed after manual validation.
- Non-goals for this slice:
  - performing use case #4 side effects
  - lockfile-based diff (that remains use case #10 / `slt lock update --dry-run`)
  - `--lockfile` flag
  - package-scoped dry-run (`#7` / `#8`)
  - changing existing non-dry-run `slt update` package modes

### MVP scope recommendation

- Phase 1 (complete):
  implement and validate `slt lock create` for Conan-backed projects first.
- Phase 2 (complete):
  implement `slt lock update` Conan-first, reusing the shared lock helper layer from use case #2.
- Phase 3 (complete):
  add `slt lock create --offline` with local-cache-only resolution. Initial delivery was Conan-first; archive offline support was added later.
- Phase 4 (complete for current lockfile scope):
  extend archive-backed resolution for create/update parity and archive offline create behavior.

This matches the Studio design note that Conan should go first for MVP, while archive support may depend on `MCUDT-39051`.

### Explicit out-of-scope items for use case #6

- `--output` flag (belongs to `slt lock create` only).
- `--offline` on `slt lock update` (implemented on `slt lock create` only as use case #9).
- `--dry-run` remains use case #10.
- Package-scoped updates remain use cases #7 and #8.
- Archive engine changes were not part of the first Conan-first pass; they were added later in follow-up archive resolution work.
- Archive-specific completion is not required before the first Conan-based lock update path is working.

### Explicit out-of-scope items for the first implementation pass (use case #2)

- `--offline` was intentionally deferred from the first use case #2 pass and implemented later as use case #9 on the same `slt lock create` command.
- Archive-specific completion is not required before the first Conan-based implementation is working.

### Important design/code observations from the current branch

- There is already lockfile writing logic in `slt_core/commands/install.go`, but it only runs after real installation via `generateLockAndConf(...)`.
- Current install flow also performs side effects that are not acceptable for this use case:
  - package installation
  - local registry updates
  - tools sync
  - SDK sync
  - postinstall hooks
  - `.slconf` generation
- Dependency-only resolution already exists in Core via `splitIntoDependentRefs()` and `buildDependencyGraph()`, which call engine `GetDependencies(...)`.
- Engine API already exposes the right primitive for this feature:
  `GetDependencies(params *EngineParams)`.
- This makes the lockfile feature a good candidate for a shared "resolve-only" core path that can later support:
  - `lock create`
  - `lock update`
  - dry-run variants
  - future recipe-versus-lock verification helpers


## 2. Dev Steps

### Shared implementation strategy

- Build a reusable resolve-only lockfile path in Core first.
- Keep CLI subcommands thin and focused on argument parsing and user-facing output.
- Refactor common lockfile generation helpers out of install-only flows so future use cases can reuse them.
- Treat `use case #2` as the first vertical slice, but avoid naming internals too narrowly if they are clearly reusable for later use cases.

### Shared foundation steps

#### Step F1: Add CLI surface for the `slt lock` command family

- Add a new `lock` parent command under `slt_cli/cmd`.
- Add `create` first.
- Leave structure ready for future subcommands such as `update`.

#### Step F2: Extend Core API with dedicated lockfile entrypoints

- Add a new Core API method for lock creation, likely named something like:
  - `LockCreate(args Args) (string, error)`
  or
  - `CreateLock(args Args) (string, error)`
- Consider a naming scheme that can grow cleanly for future use cases, for example:
  - `LockCreate`
  - `LockUpdate`
  - `LockPreview`

#### Step F3: Introduce a reusable resolve-only dependency flow

- Add a new internal path that performs:
  1. recipe read
  2. manifest read
  3. recipe-to-engine partitioning
  4. dependency resolution through `splitIntoDependentRefs()` / `buildDependencyGraph()`
- Keep it free of installation side effects.
- Design it so later use cases can reuse it with different write/update behaviors.

#### Step F4: Refactor lockfile construction into reusable helpers

- Extract lockfile-building logic from `generateLockAndConf(...)` into helpers such as:
  - `buildLockRecipe(...)`
  - `writeLockRecipe(...)`
  - `defaultLockFilePath(...)`
- This helper layer should be reusable by:
  - `install`
  - `lock create`
  - future `lock update`

#### Step F5: Add lockfile-focused test coverage

- Add tests around:
  - resolve-only dependency behavior
  - lockfile content generation
  - path defaults
  - side-effect avoidance
- Keep these tests reusable as the command family grows.

### Use case #2 implementation steps

#### Step 1: Add CLI surface for `slt lock create`

- Support these flags:
  - `-f, --file`
  - `--output`
- Default the input file to `<cwd>/pkg.slt` when not provided.
- Keep the first version non-installing and argument-light.

#### Step 2: Normalize input/output paths

- Resolve the input recipe path to absolute.
- Derive the default output path when missing.
- Reuse the existing lock naming rule already present in `getLockFileName(...)`.

#### Step 3: Reuse existing recipe parsing and manifest lookup

- Use:
  - `ReadRecipeFile(...)`
  - `readRecipeToMap(...)`
- Reuse manifest loading and installer detection logic.
- Reuse `setRemotesInEngineOptions(...)` so dependency resolution sees recipe remotes consistently.

#### Step 4: Decide the lock source-of-truth shape for resolved packages

There is one design choice to settle during implementation:

- Option A:
  build the lockfile from `metadata.Dependency` results directly.
- Option B:
  convert resolved dependencies into a temporary installed-like package representation and reuse more of the current lock writer.

Recommended:
use `metadata.Dependency` as the source of truth for `lock create`, then only map into `RecipePackage` at file-write time. This keeps the new flow honest about being resolution-only, not install-based.

#### Step 5: Write the lockfile without extra side effects

- Persist the generated lockfile with `SaveRecipeFile(...)`.
- Do not create `.slconf`.
- Do not write local package registries.
- Do not run hooks.
- Return a clean success message with the output path.
- For JSON mode, match existing install lock output style:
  `{ "lock": "<path>" }`

#### Step 6: Add focused tests for use case #2

- CLI tests:
  - `slt lock create` defaults to local `pkg.slt`
  - `--file` path is honored
  - `--output` path is honored
- Core tests:
  - creates lock from recipe without calling install path
  - uses dependency resolution path
  - writes exact versions and references
  - preserves remotes/settings/engine settings
  - fails cleanly on missing file
  - fails cleanly on invalid recipe
  - fails cleanly on dependency resolution error
  - does not touch locals/tools/slconf/postinstall flow
- Regression tests:
  - existing `install` lock generation still works unchanged
  - `getLockFileName(...)` naming stays consistent

#### Step 7: Validate Conan-first, then archive

- Confirm Conan-backed recipes work through `GetDependencies(...)` and produce a usable lock.
- Keep the first implementation target explicitly Conan-first.
- Do not expand scope to offline mode in this pass.
- Validate archive-backed behavior later as a second phase.
- If archive version-range support blocks correctness, record that explicitly as a follow-on item instead of expanding the first implementation scope.

### Use case #6 implementation steps

#### Step 1: Add CLI surface for `slt lock update`

- Add `update` subcommand under the existing `slt lock` parent command.
- Support these flags only:
  - `-f, --file` (optional recipe path)
  - `--json`
- Do **not** add `--output` or `--lockfile` in this slice.
- When `--file` is omitted, default recipe path is `<cwd>/pkg.slt` via `os.Getwd()`.
- Always derive the lockfile path from the recipe path (`defaultLockFilePath(...)`); never accept a user lock path.
- Forward recipe path and derived lock path to Core through existing arg keys (`metadata.ArgFileName`, `metadata.ArgOutput`) in the original use case #6 slice. Current code later switched to explicit `metadata.ArgLockfile` support as part of manual use case #11.
- Forward `--json` through `metadata.ArgJsonOutput`.

#### Step 2: Normalize recipe and derived lock paths

- Reuse or generalize path helpers from `lock create`:
  - extract shared recipe normalization (absolute path, default `<cwd>/pkg.slt`)
  - always derive lock path with `defaultLockFilePath(...)` / `defaultCoreLockFilePath(...)`
- Example: `-f /my-path/recipe.slt` → recipe `/my-path/recipe.slt`, lock `/my-path/recipe.lock`.
- Example: no `-f` in `/project` → recipe `/project/pkg.slt`, lock `/project/pkg.lock`.
- Optionally record whether the derived lockfile already exists (for user-facing "updated" vs "created" messaging only).

#### Step 3: Add Core API entrypoint `LockUpdate`

- Add `LockUpdate(args Args) (string, error)` to the Core API and mock.
- Mirror the overall structure of `LockCreate(...)`:
  - acquire core lock
  - prepare inputs (recipe path + derived lock path)
  - resolve dependencies via shared `resolveLockCreate(...)` (same as create)
  - build lock recipe via shared `writeResolvedLock(...)`
  - return path / JSON (updated vs created messaging only)
- In the original use case #6 slice, Core received the derived lock path via `metadata.ArgOutput` internally even though the CLI exposed no output flag. Current code later generalized this to explicit `metadata.ArgLockfile` support from manual use case #11.
- Missing lockfile on disk is not an error; write the derived path either way.

#### Step 4: ~~Introduce an explicit lock resolution mode~~ — cancelled

**Decision (revised):** `slt lock update` uses the **same** resolve-and-write path as `slt lock create`. No separate create vs update resolution mode.

- Recipe drives lock; the lockfile is always fully rewritten from a fresh resolution.
- `LockUpdate(...)` calls `resolveLockCreate(...)` and `writeResolvedLock(...)` from `lock_create.go`.
- No `lock_resolution.go`, no `lockResolutionMode`, no engine-level create/update differentiation for this slice.
- Partial/package-scoped updates remain future work (use cases #7, #8).

#### Step 5: Reuse shared lockfile construction and write path

- Keep `metadata.Dependency` as the source of truth at the resolution boundary.
- Map resolved dependencies into lock packages through the same helper used by create:
  - `buildLockCreateResolution(...)` / `recipePackageFromResolvedDependency(...)` can be renamed/generalized if helpful, e.g. `buildLockResolution(...)`.
- Reuse:
  - `buildLockRecipe(...)`
  - `populateMissingLockRecipeRemotes(...)`
  - `writeLockRecipe(...)`
  - `formatLockLocationJSON(...)`
- Preserve force/reference/package-type fields in the lock output.
- Because update re-resolves from `pkg.slt`, packages removed from the recipe are naturally omitted from the new lockfile (use case #11 behavior).

#### Step 6: Add focused tests for use case #6

- CLI tests:
  - `slt lock update` defaults to `<cwd>/pkg.slt` and derives `<cwd>/pkg.lock`
  - `slt lock update -f /path/recipe.slt` derives `/path/recipe.lock`
  - no `--output` flag is registered on the update command
  - relative `-f` path normalization
  - `--json` forwarding and output handling
  - original use case #6 slice forwarded the derived lock path to Core via `metadata.ArgOutput`
- Core tests:
  - updates lock from recipe without calling install path
  - uses same dependency resolution path as `lock create` (`resolveLockCreate`)
  - succeeds when derived lockfile does not exist yet (create/regenerate path)
  - fully overwrites existing lockfile content (no merge with old lock)
  - removes packages no longer present in the recipe
  - preserves remotes/settings/engine settings
  - fails cleanly on missing recipe
  - fails cleanly on dependency resolution error
  - does not touch locals/tools/slconf/postinstall flow
- Regression tests:
  - `slt lock create` behavior unchanged (including its `--output` flag)
  - existing `install` lock generation unchanged
  - shared path helpers remain consistent between create and update

#### Step 7: Validate Conan-first, then archive

- Run `slt lock update` on sample recipes already used in use case #2 manual validation:
  - `version_range.slt`
  - `force.slt`
  - tilda/range variants under `slt_cli/docs/sanity`
- Confirm update **fully overwrites** the lockfile from the recipe (same resolution output as `slt lock create` for the same recipe) and does not install anything locally.
- Where a lockfile already exists, confirm stale packages removed from the recipe are absent after update.
- Validate archive-backed recipes second; archive parity remains deferred per MCUDT-39051.

### Use case #9 implementation steps

#### Step 1: Add CLI `--offline` flag to `slt lock create`

- Add `lockOffline` bool flag on `slt_cli/cmd/lock_create.go`.
- Register `--offline` on `slt lock create`.
- Forward `metadata.ArgOffline` in the Core `argsMap`.
- Reset `lockOffline` in CLI test cleanup (`clearAllCommandLine`).

#### Step 2: Add Core argument handling

- Add `metadata.ArgOffline` in `slt_core/metadata/common.go`.
- In `prepareLockCreateInputs(...)`, extract the offline flag with default `false`.
- When `true`, after recipe remotes are applied:
  - set `engineOpts.Options["offline"] = true`
  - force `engineOpts.Options["checkupdates"] = false`
  - force `engineOpts.Options["update"] = false`

#### Step 3: Pass offline through Conan engine dependencies command

- Extend `slt_engines/conan_engine/conan_engine.json` dependencies command template with:
  - `${offline?--offline:}`

#### Step 4: Add focused tests for use case #9

- CLI tests in `slt_cli/cmd/lock_test.go`:
  - default `ArgOffline: false` in existing `TestLockCreateCmd` cases
  - `forwards offline flag` case for `--offline`
  - `TestLockCreateCmdHasOfflineFlag`
  - register `lock create` in `TestJsonStealsStdoutProperly`
  - update root command count in `TestOutdatedAlertForStdoutSteal`
- Core tests in `slt_core/commands/lock_create_test.go`:
  - `TestPrepareLockCreateInputsSetsOfflineOption`
  - `TestPrepareLockCreateInputsOfflineClearsCheckUpdates`
  - `TestPrepareLockCreateInputsValidationErrors/wrong offline type`
  - assert offline is absent by default in `TestPrepareLockCreateInputs`
  - `TestLockCreateForwardsOfflineToDependencyResolution`
- CLI JSON stdout safety valve added to `lock create` and `lock update` while extending lock command tests.

#### Step 5: Validate Conan offline create manually

- Run `slt lock create --offline` against a recipe whose dependencies are already present in the local Conan cache.
- Confirm generated lockfile matches the non-offline create shape and installs nothing.

### Release-stream-aware `slt lock create` enhancement steps

**Status:** implemented with focused automated coverage. This enhancement integrates the existing release-stream resolution behavior into the older lock-create flow; it does not add a new resolution algorithm. `slt lock update` is handled by the separate RSLU steps below.

#### Step RSLC1: Freeze the behavior contract

- Use the flow in [reqs.md](../../reqs.md#slt-lock-create-flow) and the requirements in this document as the implementation contract.
- Read `release-stream` only from the input `.slt` recipe.
- Keep the existing recipe gates:
  - `release-stream` present with recipe `version < 1` → fail
  - `release-stream` present but empty / whitespace → fail
  - `release-stream` omitted → preserve existing lock-create behavior
- Keep release streams Conan-only:
  - stream-aware Conan package → apply recipe stream as channel
  - `escape=true` → do not apply recipe stream
  - non-stream-aware Conan package → leave its channel unchanged
  - Archive / non-Conan package → unchanged
- Do not persist top-level `release-stream` in the lock. Persist the selected stream only through the exact resolved Conan refs.
- Do not add flags or change human / JSON command output.

#### Step RSLC2: Add the release-stream handoff to lock-create preparation

- In `slt_core/commands/lock_create.go`, update `prepareLockCreateInputs(...)` after the recipe has been parsed.
- Reuse `setReleaseStreamInEngineOptions(&engineOpts, userRecipe)`; do not introduce a second release-stream parser or resolver.
- Keep the existing remotes and `--offline` options in the same `EngineOptions` object.
- Do not call `emitReleaseStreamInstallInfo(...)`; `slt lock create` keeps its existing output.
- Do not change `prepareLockUpdateInputs(...)` in this enhancement.

#### Step RSLC3: Reuse the existing dependency-resolution and lock-write paths unchanged

- **Status: complete (audit only, 2026-12-01).**
- Continue through `resolveLockCreate(...)` → `splitIntoDependentRefs(...)` → `buildDependencyGraph(...)` / engine `GetDependencies(...)`.
- Rely on existing `apack_engine.GetDependencies` behavior to:
  - build the stream-aware package index from the generic manifest
  - skip stream overwrite for `escape=true`
  - apply the recipe stream to eligible Conan refs
  - strip global `relstream` before invoking the Conan CLI
- Do not add release-stream branching to `resolveLockCreate`, `recipePackageFromResolvedDependency`, `buildLockRecipe`, or `SaveLockFile`.
- Continue writing schema version 2. The exact stream-qualified refs returned by dependency resolution are the lock representation of stream selection.

Audit result:

- `resolveLockCreate(...)` already passes the generic manifest and prepared engine options into the dependency graph.
- `getDepsByEngine(...)` already forwards them as `EngineParams.Manifest` and `EngineParams.EngineOps`.
- `apack_engine.GetDependencies(...)` already consumes `relstream` and applies stream-aware, non-stream-aware, and `escape=true` behavior while constructing Conan refs.
- Returned Conan refs already pass unchanged through `getDepsByEngine(...)` and `recipePackageFromResolvedDependency(...)`; only Archive refs are cleared.
- `buildLockRecipe(...)` does not copy top-level `ReleaseStream`, and `SaveLockFile(...)` preserves Conan refs while enforcing the existing lock shape.
- No production source changes were required for RSLC3. Unit tests and runtime verification remain RSLC4 / RSLC6 work.

#### Step RSLC4: Add focused Core integration tests

- **Status: complete (2026-12-01).**
- In `slt_core/commands/lock_create_test.go`, cover:
  - recipe with `release-stream = "2026-12"` → prepared engine options contain `EngineOptionsReleaseStream: "2026-12"`
  - recipe without `release-stream` → the option is absent
  - `GetDependencies` receives the stream option together with the generic manifest and existing remotes / offline options
  - generated lock remains schema version 2, retains a returned stream-qualified Conan ref, and does not persist top-level `release-stream`
- Keep disk fixtures under the shared `slt_test_lib` sandbox.
- Treat the existing `TestGetDependenciesReleaseStreamChannel` engine test as coverage for stream-aware, non-stream-aware, and `escape=true` per-package behavior; add engine tests only if a missing boundary is discovered.

Implementation result:

- Added table-driven `TestLockCreateReleaseStreamHandoff` at the end of `lock_create_test.go`.
- Covered stream-present and stream-omitted recipes in one test.
- Verified engine option/manifest/remotes handoff, schema version 2, exact returned Conan ref persistence, and absence of top-level `release-stream` in the written lock.
- Reused existing engine tests for stream-aware, non-stream-aware, and escaped package ref construction.

#### Step RSLC5: Update supporting documentation and comments

- **Status: complete (2026-12-01).**
- Keep [reqs.md](../../reqs.md#slt-lock-create-flow), this lock plan, and [release-stream-dev.md](../../release-stream-dev.md) aligned with the final behavior.
- Update the stale `EngineOptionsReleaseStream` comment in `slt_engines/engines_api/api.go`; it is not update-only.
- Add the user-visible changelog entry only after explicit approval of its exact wording.
- Do not add a new `features.md` row because the existing lock feature note remains the entry point.

Implementation result:

- Updated the stale `EngineOptionsReleaseStream` comment to describe the in-process dependency-resolution handoff.
- Added the explicitly approved changelog entry: `Enhance slt lock create with release-stream-aware dependency resolution`.
- Existing feature index entry remains unchanged.

#### Step RSLC6: Verify the enhancement

- **Status: focused automated verification complete; CI/CD full suite and owner-driven manual validation remain.**
- Run focused tests:
  - `go test ./slt_core/commands/...`
  - run `slt_engines/engines_manager` and `slt_libs/engine_data` tests only if those packages change or their existing release-stream coverage is adjusted
- Full `build.py --test` execution is CI/CD-only per owner direction; do not run it locally.
- Manually verify:
  1. create a lock from a recipe with `release-stream = "2026-12"`
  2. confirm stream-aware Conan pins contain `@silabs/2026-12`
  3. confirm escaped and non-stream-aware refs are not overwritten
  4. confirm the lock has no top-level `release-stream`
  5. run `slt install -f <recipe>` with the generated sibling lock and confirm its stream-qualified requirements match the lock pins
  6. confirm the schema-v2 sibling lock remains unchanged during install

#### Step RSLC7: Record completion

- **Status: complete (2026-12-01).**
- After each RSLC step, update the dedicated release-stream-aware lock-create subsection in `## 3. Implementation Log`.
- Record files changed, focused/full verification commands and results, manual validation, and any deferred work.
- Keep release-stream support for `slt lock update` recorded as a separate enhancement; do not fold its implementation history into RSLC.

### Release-stream-aware `slt lock update` enhancement steps

**Status:** source implementation, focused Core coverage, documentation, changelog, and manual lock-update validation complete; optional owner-driven install acceptance remains. This enhancement integrates the existing release-stream resolution behavior into lock update and makes dry-run accurately report complete-reference changes. It does not add a new resolution algorithm, lock schema, CLI flag, or output section.

#### Step RSLU1: Freeze the behavior contract

- Use the `SLT lock update flow` in [reqs.md](../../reqs.md#slt-lock-update-flow) and the requirements in this document as the implementation contract.
- Read `release-stream` only from the input `.slt` recipe.
- Keep the existing recipe gates:
  - `release-stream` present with recipe `version < 1` → fail
  - `release-stream` present but empty / whitespace → fail
  - `release-stream` omitted → preserve existing lock-update behavior
- Keep release streams Conan-only:
  - stream-aware Conan package → apply recipe stream as channel
  - `escape=true` → do not apply recipe stream
  - non-stream-aware Conan package → leave its channel unchanged
  - Archive / non-Conan package → unchanged
- Do not persist top-level `release-stream` in the lock. Persist stream selection only through exact resolved Conan refs.
- Require dry-run to report same-version full-reference changes, including channel, revision, and flags.
- Do not add flags or change the dry-run JSON schema.

#### Step RSLU2: Add the release-stream handoff to lock-update preparation

- In `slt_core/commands/lock_update.go`, update `prepareLockUpdateInputs(...)` after the recipe has been parsed.
- Reuse `setReleaseStreamInEngineOptions(&engineOpts, userRecipe)`; do not introduce a second release-stream parser or resolver.
- Keep existing remote preparation in the same `EngineOptions` object.
- Do not call `emitReleaseStreamInstallInfo(...)`; `slt lock update` keeps its existing normal and dry-run output.

#### Step RSLU3: Reuse the existing dependency-resolution and lock-write paths unchanged

- Continue through `resolveLockCreate(...)` for write mode, missing-lock creation, and dry-run candidate resolution.
- Rely on existing `apack_engine.GetDependencies` behavior for stream-aware, non-stream-aware, and `escape=true` handling.
- Do not add release-stream branching to `resolveLockCreate`, `recipePackageFromResolvedDependency`, `buildLockRecipe`, or the lock write helpers.
- Continue writing schema version 2 with exact resolved Conan refs and no top-level `release-stream`.
- Record the source audit result in the implementation log even if this step needs no production code change.

#### Step RSLU4: Make dry-run comparison complete-reference aware

- Compare package identity, version, and exact `Reference`; do not collapse a package to version alone when a reference exists.
- Treat any complete-reference difference as a change, including user, release-stream channel, revision, or flags.
- Preserve current version-oriented `from` / `to` values when versions differ.
- When versions are equal but references differ, use the complete old/new references as `from` / `to`; when one side has no reference, use its version as the fallback display value.
- Keep added/removed package presentation and the existing human/JSON output structure unchanged.
- Keep dry-run read-only.

#### Step RSLU5: Add focused Core tests

- Append table-driven tests to `slt_core/commands/lock_update_test.go`.
- Cover stream-present and stream-omitted preparation.
- Verify normal update and missing-lock creation forward the generic manifest plus `relstream`, preserve returned stream-qualified refs, and omit top-level `release-stream`.
- Verify dry-run uses the same stream-aware resolution while leaving the target lock unchanged.
- Verify same-version changes to channel, revision, and flags are reported with complete old/new refs.
- Update the existing same-version metadata test: reference differences are changes; unrelated package-type-only differences may remain unchanged.
- Reuse existing engine tests for stream-aware, non-stream-aware, and escaped package ref construction unless a missing engine boundary is discovered.

#### Step RSLU6: Update supporting documentation and changelog

- Keep [reqs.md](../../reqs.md#slt-lock-update-flow), this lock plan, and [release-stream-dev.md](../../release-stream-dev.md) aligned with the final behavior.
- Do not add a new `features.md` row because the existing lock feature note remains the entry point.
- Add the user-visible changelog entry only after explicit approval of its exact wording.

#### Step RSLU7: Verify the enhancement

- Run focused tests for the changed Core command package.
- Run engine tests only if engine code or existing engine coverage changes.
- Do not run `build.py --test` locally; it is CI/CD-only per owner direction.
- Manually verify normal update changes stream-aware Conan refs to the recipe stream and produces a sibling lock usable by `slt install -f <recipe>`.
- Manually verify `--dry-run` displays a same-version channel change with complete old/new refs and leaves the lock byte-for-byte unchanged.
- Manually verify escaped and non-stream-aware refs are not overwritten.

#### Step RSLU8: Record completion

- After each RSLU step, update the dedicated release-stream-aware lock-update subsection in `## 3. Implementation Log`.
- Record files changed, focused verification commands and results, manual validation, and deferred work.
- Keep source and unit-test work as separate recorded steps so implementation can resume safely after interruption.

### Use case #4 implementation steps

#### Step 1: Extend CLI `slt update` for recipe-update entry

- Add `-f, --file` to `updateCmd`.
- Bare `slt update` with no package-update mode selected:
  - if `<cwd>/pkg.slt` exists → enter recipe-update flow
  - else → keep printing help
- Reject `-f` combined with ids / `-p` / `--all` / `--list` / `--self`.
- Reject `-f` when the path extension is `.lock`.
- Forward the recipe path to Core (reuse `metadata.ArgFileName` or an explicit recipe-update arg — prefer existing install key if it keeps the handoff simple).

#### Step 2: Core recipe-update orchestration

- Add / extend Core entry so recipe-update:
  1. normalizes the recipe path
  2. derives sibling lock via `DeriveLockFilePath`
  3. deletes the sibling lock when present (no error when absent)
  4. emits the explicit `Removing lock file: <path>` line when a delete occurs
  5. runs existing recipe install without re-acquiring `core.lock`
- Preserve all existing package-update `Update(...)` behavior when recipe-update is not selected.

#### Step 3: Focused tests

- CLI:
  - bare update picks `pkg.slt` when present; help when absent
  - `-f` forwarding and conflict / `.lock` rejection
  - existing `-p` / ids / `--all` / `--list` paths unchanged
- Core:
  - deletes sibling lock then installs
  - missing lock is fine
  - `.lock` input rejected
  - no double-lock when calling install from update
  - install failure after delete does not attempt to restore the old lock

#### Step 4: Manual validation

- Recipe + sibling lock: `slt update -f pkg.slt` removes lock, re-resolves/installs, writes a new lock (#14.2).
- Recipe without lock: same command proceeds and creates a lock on success.
- Bare `slt update` in a folder with `pkg.slt` matches `-f pkg.slt`.
- Existing `slt update -p …` / ids / `--list` still behave as today.

### Use case #5 implementation steps

#### Step 1: Extend CLI `slt update` with `--dry-run`

- **Status: complete**
- Added `--dry-run` to `updateCmd`.
- When `--dry-run` is set:
  - allow optional `-f` / `--file` only (plus `--json`)
  - reject ids / `-p` / `--all` / `--list` / `--self` / other package-update modes
  - if `-f` omitted, look for `<cwd>/pkg.slt`; if missing → print help (same as bare `#4`); if present → dry-run
  - if `-f` is set and the path is missing → error
  - reject `.lock` recipe paths
- Forwards recipe path + `dryRun` + `json` + `checkUpdates` to Core via `UpdateRecipeDryRun`.
- Shared console dry-run printer extracted as `printPackageDiffDryRunResult` (reused by `slt lock update --dry-run`).
- CLI tests: `TestUpdateDryRun*` in `slt_cli/cmd/update_test.go`.

#### Step 2: Add `EngineAPI.GetInstalledPackages`

- **Status: complete**
- Declared `GetInstalledPackages() ([]metadata.LocalPackage, error)` on `EngineAPI`.
- **Archive (`SltEngine`):** read `local.json`, keep archive non-system pkgs, return **latest version per id**.
- **Conan / apack (`apackEngine`):** `local.json` filtered by engine installer type; **latest version per id** (same source as `slt locate`; not Conan local cache).
- Mock updated: `MockEngineAPI.GetInstalledPackages`.
- Tests: `slt_engine_installed_test.go`, `TestApackEngineGetInstalledPackages*`.

#### Step 3: Core dry-run orchestration

- **Status: complete**
- `UpdateRecipeDryRun` in `slt_core/commands/update_recipe_dry_run.go`:
  - normalize / validate recipe path (reject `.lock`, missing file)
  - force `checkUpdates` from CLI args only (same install policy; do not Core-force `true`)
  - reuse `prepareLockCreateInputs` + `resolveLockCreate` (resolve-only; no install / lock write)
  - `collectInstalledPackagesForEngines` via `GetEngines` + `GetInstalledPackages` for engines present in the **resolved** graph (not only recipe top-level `pkgsByEngine` — transitive archive deps like `zap` must be queried too)
  - `buildInstalledBaselineForResolved` — only packages in the resolved graph (no unrelated-local removals)
  - reuse `#10` `buildLockUpdateDiff` + `formatLockUpdateDryRunOutput`
- CLI dry-run forwards CLI-resolved `ArgCheckUpdates` (same as install / `#4`; Core does not force `true`).
- Core tests: `TestUpdateRecipeDryRun*` / `TestBuildInstalledBaselineForResolved` in `update_recipe_dry_run_test.go`.

#### Step 4: Focused tests

- **Status: complete**
- CLI (`slt_cli/cmd/update_test.go`): path discovery, `-f`, conflict rejection, `.lock` rejection, `--json` + `checkUpdates` forwarding (`TestUpdateDryRun*`, `TestUpdateCmdHasDryRunFlag`).
- Archive (`slt_engine_installed_test.go`): `GetInstalledPackages` from `local.json`, latest per id, filters non-archive / system.
  - Conan/apack (`TestApackEngineGetInstalledPackages*`): `local.json` filtered by engine type, latest per id.
- Core (`update_recipe_dry_run_test.go`): resolve + diff vs installed; sibling lock untouched; empty-change still structured (text + JSON); `GetInstalledPackages` errors propagate.
- Verification:
  - `go test ./slt_cli/cmd -run "TestUpdateDryRun|TestUpdateCmdHasDryRunFlag" -count=1`
  - `go test ./slt_core/commands -run "TestUpdateRecipeDryRun|TestBuildInstalledBaselineForResolved" -count=1`
  - `go test ./slt_engines/slt_engine -run "TestSltEngineGetInstalledPackages|TestLatestLocalPackagesPerID" -count=1`
  - `go test ./slt_engines/engines_manager -run "TestApackEngineGetInstalledPackages" -count=1`

#### Step 5: Manual validation

- Recipe whose archive transitive (e.g. `slc-cli`) has a newer version in remotes than in `local.json` → dry-run shows that bump.
- Confirm no lock delete / no install / no lock write.
- Compare console shape with `slt lock update --dry-run` (#10).

### Future use-case extension points

When work starts on later use cases, extend this section by adding subsections such as:

- `Use case #7 implementation steps`
- `Use case #12 / #13 implementation steps`

Likely shared follow-on capabilities:

- package-scoped lock updates (use cases #7 / #8 — currently skipped)
- offline dependency resolution mode on `slt lock update` (use case #9 delivered offline on `slt lock create` only)


## 3. Implementation Log

### Status

- Plan created
- Use case #2 complete (steps 1–7)
- Use case #6 complete (steps 1–7)
- Use case #9 complete (steps 1–5)
- Use case #10 implemented in code with focused automated coverage; manual validation pending
- Use case #11 manual behavior captured in this document
- Use case #14.1 complete (explicit `.lock` install gate for schema version >= 2)
- Use case #14.2 complete (recipe install without sibling lock writes schema version 2)
- Use case #14.3 Phase A/B complete historically (skip-re-resolution handoff) — **superseded** by V2 rework
- Use case #14.3 V2 rework in progress ([lock-install-flow.md](lock-install-flow.md)): Steps 1–6 + 3b + 8 done; Step 7 deferred
- Use case #14.4 historically complete — **superseded for sibling-lock routing** (`SLT_SKIP_LOCK_CHECK` no longer bypasses V2)
- Use case #4 complete (steps 1–3 automated; step 4 manual validation pending)
- Use case #5 — Steps 1–4 complete (CLI, `GetInstalledPackages`, Core dry-run, focused tests); Step 5 manual validation pending
- Release-stream-aware `slt lock create` — implementation and focused automated coverage complete; CI/CD full suite and owner-driven manual validation remain
- Release-stream-aware `slt lock update` — source implementation, focused Core coverage, documentation, changelog, and manual lock-update validation complete; optional install acceptance pending
- Step 1 CLI surface implemented (`lock create`)
- Step 2 path normalization implemented (`lock create`)
- Step 3 recipe parsing and manifest lookup implemented (`lock create`)
- Step 4 source-of-truth mapping implemented (`lock create`)
- Step 4 shared lockfile helper refactor completed
- Step 5 use case #2 implementation completed
- Step 7 targeted manual checks completed (`lock create`)
- Mock-based CLI unit tests added (`lock create`)
- Focused CLI tests passed (`lock create`)
- Focused Core tests passed (`lock create`)

### Suggested log structure

For future extensibility, keep the implementation log grouped like this:

1. shared infrastructure changes
2. per-use-case changes
3. tests
4. open issues / deferred items

**Process rule:** after completing each numbered implementation step for a use case, update this implementation log before moving to the next step. Record what changed (CLI, Core, tests), verification run, and any deferred items discovered during that step.

### Proposed implementation order

Completed for use case #2:

1. Add shared `slt lock` CLI skeleton.
2. Add shared Core lockfile API shape.
3. Add resolve-only dependency flow.
4. Refactor lockfile builder out of install path.
5. Implement use case #2 on top of that foundation.
6. Write focused unit tests.
7. Run targeted manual checks with sample `pkg.slt` files.

Next for use case #6:

1. ~~Add `slt lock update` CLI surface and path normalization.~~ Done (steps 1–7).

Completed for use case #9:

1. ~~Add `--offline` to `slt lock create`.~~ Done.
2. ~~Forward offline through Core engine options.~~ Done.
3. ~~Pass offline to Conan dependencies command.~~ Done.
4. ~~Add focused CLI/Core tests.~~ Done.
5. Manual Conan offline validation — pending / optional follow-up.

Current for use case #10:

1. ~~Add `--dry-run` to `slt lock update`.~~ Done.
2. ~~Reuse `lock update` resolution path but skip lock writes in dry-run mode.~~ Done.
3. ~~Add human-readable and JSON diff output with changed + unchanged sections.~~ Done.
4. ~~Add focused CLI/Core tests.~~ Done.
5. Manual validation — pending / optional follow-up.

Current for use case #14:

1. ~~14.1 — reject explicit `slt install -f *.lock` when schema version >= 2.~~ Done.
2. ~~14.2 — recipe install without sibling lock writes schema version 2; no lock/conf on install errors.~~ Done.
3. 14.3 — **rework** (active plan: [lock-install-flow.md](lock-install-flow.md)):
   1. ~~Phase A — precompute `enginesDepsMap` / skip re-resolution.~~ Done historically; **unused** (superseded by V2).
   2. ~~Phase B — post-success full lock overwrite + schema version write rule.~~ Done; still applies to V2 write path.
   3. V2 active flow — progress:
      - ~~Helpers (`verifyLock`, `buildLockManifest`, `collectLockRefsByEngine`).~~ Done.
      - ~~Archive `manifestonly`.~~ Done.
      - ~~`installRecipeWithSiblingLockV2` entry + lock Conan remotes (Step 3 + 3b).~~ Done.
      - ~~Conan `--deps` stub + e2e wiring audit (Steps 4–5).~~ Done.
      - ~~Broader automated tests (Step 6).~~ Done.
      - Step 7 manual checklist — **deferred** until after code completion.
      - ~~Step 8 lock-write (remove-before-write + omit settings).~~ Done.
4. ~~14.4 — `SLT_SKIP_LOCK_CHECK=1` legacy path.~~ Done historically; **routing superseded** (sibling lock always V2).

### Shared infrastructure log

- Added shared Core API entrypoint shape for lock creation:
  - `LockCreate(args Args) (string, error)`
- Added shared argument key:
  - `metadata.ArgOutput`
- Added shared argument key for offline lock creation:
  - `metadata.ArgOffline`
- Added initial Core stub implementation for `LockCreate(...)` so CLI wiring compiles before resolve-only implementation is added.
- Extended the GoMock Core API mock with `LockCreate(...)`.
- Updated CLI test reset helper to clear new `lock create` state between tests.
- Added reusable CLI helper functions for path handling:
  - `normalizeLockCreatePaths(...)`
  - `defaultLockFilePath(...)`
- Added reusable Core preparation helper:
  - `prepareLockCreateInputs(args Args)`
- Added internal preparation structure for the incremental Core pipeline:
  - `lockCreateInputs`
- Added explicit lock-create resolution structures/helpers:
  - `lockCreateResolution`
  - `buildLockCreateResolution(...)`
  - `recipePackageFromResolvedDependency(...)`
- Added shared lockfile helper layer reused by both `install` and `lock create`:
  - `defaultCoreLockFilePath(...)`
  - `buildLockRecipe(...)`
  - `buildInstalledLockPackages(...)`
  - `recipePackageFromInstalledPackage(...)`
  - `populateMissingLockRecipeRemotes(...)`
  - `writeLockRecipe(...)`
  - `formatLockLocationJSON(...)`
- Refactored `generateLockAndConf(...)` to use the shared helper layer instead of maintaining its own lock recipe construction and JSON formatting logic.
- Added shared lock/recipe path utilities in `slt_libs/util/path_util.go`:
  - `DefaultRecipeFileName`, `DefaultRecipePath`, `NormalizeAbsolutePath`, `NormalizeLockRecipePath`, `DeriveLockFilePath`, `NormalizeLockCreatePaths`, `NormalizeLockUpdatePaths`, `FileExists`
  - exposed on `UtilAPI` for use from both `slt_cli` and `slt_core`

### Use case #2 log

- Added new CLI parent command:
  - `slt lock`
- Added new CLI subcommand:
  - `slt lock create`
- Added flags for `slt lock create`:
  - `-f, --file`
  - `--output`
  - `--offline` (use case #9)
- Implemented current CLI argument shaping:
  - when `--file` is omitted, command forwards `<cwd>/pkg.slt`
  - when `--output` is omitted, command forwards a sibling lock path derived from the recipe path
  - example: `pkg.slt` -> `pkg.lock`
  - example: `project.slt` -> `project.lock`
  - relative `--file` values are normalized to absolute paths
  - relative `--output` values are normalized to absolute paths
  - `--json` is forwarded through `metadata.ArgJsonOutput`
- Current CLI behavior forwards a Core call to:
  - `coreAPI.LockCreate(argsMap)`
- Current CLI `argsMap` fields:
  - `metadata.ArgFileName`
  - `metadata.ArgOutput`
  - `metadata.ArgJsonOutput`
  - `metadata.ArgOffline` (use case #9; default `false`)
- JSON mode already wires `SetProgressInfo(...)` in the same style as existing CLI commands.
- JSON mode uses the stdout safety valve (`activateOutputSafetyValveIfJson`) so only the Core result is emitted.
- Implemented current Core preparation flow for `LockCreate(...)`:
  - acquire core lock
  - read manifest through existing `readManifest(...)`
  - parse recipe through existing `readRecipeToMap(...)`
  - build initial engine passthrough options with `createEngineOptions(...)`
  - apply recipe remotes through existing `setRemotesInEngineOptions(...)`
  - when `metadata.ArgOffline` is `true`, set `engineOpts.Options["offline"] = true`
- Current Core preparation output contains:
  - normalized file name
  - output path from CLI
  - JSON mode flag
  - manifest packages
  - parsed user recipe
  - recipe packages partitioned by engine
  - engine options populated with recipe remotes where applicable
- Step 3 specifically confirms that installer detection continues to come from manifest lookup when the recipe does not specify installer type.
- Implemented Step 4 decision explicitly in code:
  - resolved `metadata.Dependency` is now the lock-create source of truth
  - lockfile package entries are derived from dependencies only at the lockfile-construction boundary
- Current `LockCreate(...)` implementation now completes the full use case:
  - resolve dependencies through the shared resolve-only path
  - build a lock recipe from resolved dependencies
  - backfill engine remotes into the lock recipe when the input recipe does not carry them
  - write the lockfile without install side effects
  - return the lockfile path in the same JSON shape used by install
- Current dependency-to-lock mapping preserves:
  - `Id`
  - `Version`
  - `InstallerType`
  - `PackageType`
  - `Reference`
  - `Force`
- Current implementation intentionally does **not** route lock creation through any temporary installed-package representation.
- Core path normalization now also happens inside `prepareLockCreateInputs(...)`, so relative file/output paths are normalized even when `LockCreate(...)` is called directly rather than only through the CLI.
- `LockCreate(...)` now reuses the same shared helper layer as `install` for:
  - base lockfile path derivation
  - lock recipe construction
  - lockfile writing
  - lockfile-location JSON formatting

### Notes to capture during implementation

- Which existing helpers were reused as-is
- Which install-only helpers were split or refactored
- Whether `metadata.Dependency` was sufficient for lockfile generation
- Any Conan-specific quirks in `GetDependencies(...)`
- Any archive limitations discovered
- Final command syntax and output examples
- Test cases added
- Known gaps deferred to later use cases

### Tests

- Added CLI unit test file:
  - `slt_cli/cmd/lock_test.go`
- Added table-driven test:
  - `TestLockCreateCmd`
- Added table-driven helper test:
  - `TestNormalizeLockCreatePaths`
- Covered cases:
  - default local `pkg.slt` path when no `--file` is provided
  - default sibling `pkg.lock` path when no `--output` is provided
  - default output derivation from an explicit recipe path
  - explicit `--file` and `--output` forwarding
  - relative path normalization for both input and output
  - `--json` forwarding and output handling
  - `--offline` forwarding (default `false`; explicit `--offline` sets `metadata.ArgOffline: true`)
- Added CLI regression tests for the lock command family:
  - `TestLockCreateCmdHasOfflineFlag`
  - `TestJsonStealsStdoutProperly/No_args_lock_create`
  - root command count updated in `TestOutdatedAlertForStdoutSteal` after adding `slt lock`
- Test strategy:
  - use `MockCoreAPI`
  - verify the exact `commands.Args` forwarded to `coreAPI.LockCreate(...)`
  - capture stdout/stderr using the existing command test helpers
- Verification run completed:
  - `go test ./slt_cli/cmd -run "TestLockCreateCmd|TestNormalizeLockCreatePaths" -count=1`
- Added Core unit test file:
  - `slt_core/commands/lock_create_test.go`
- Added Core table-driven preparation test:
  - `TestPrepareLockCreateInputs`
- Added Core path normalization regression test:
  - `TestPrepareLockCreateInputsNormalizesRelativePaths`
- Added Core source-of-truth mapping test:
  - `TestBuildLockCreateResolution`
- Added shared helper coverage:
  - `TestBuildInstalledLockPackages`
  - `TestPopulateMissingLockRecipeRemotes`
- Added end-to-end lock-create behavior test:
  - `TestLockCreateWritesLockFileAfterPreparation`
- Added error-path coverage:
  - `TestLockCreateReturnsDependencyResolutionError`
  - `TestLockCreateReturnsMissingRecipeError`
- Core cases covered:
  - manifest is read through existing manifest-loading path
  - recipe is parsed through existing recipe parser
  - installer type is resolved from manifest for recipe packages
  - recipe remotes are copied into engine options
  - resolved dependencies map directly into lockfile recipe packages
  - lock package mapping preserves version, installer, package type, reference, and force fields
  - relative file and output paths are normalized in Core
  - shared installed-package mapping preserves force/reference information
  - missing lockfile remotes can be filled from engine `Remotes()` when needed
  - `LockCreate(...)` writes the lockfile and returns the lock path instead of stopping at a stub boundary
  - manifest-loading errors are propagated
  - recipe parsing errors are propagated
- Added Core offline coverage for use case #9:
  - `TestPrepareLockCreateInputsSetsOfflineOption`
  - `TestPrepareLockCreateInputsOfflineClearsCheckUpdates`
  - `TestPrepareLockCreateInputsValidationErrors/wrong offline type`
  - default offline-not-set assertion in `TestPrepareLockCreateInputs`
  - `TestLockCreateForwardsOfflineToDependencyResolution`
- Core verification run completed:
  - `go test ./slt_core/commands -run "TestPrepareLockCreateInputs|TestPrepareLockCreateInputsNormalizesRelativePaths|TestLockCreateWritesLockFileAfterPreparation|TestBuildLockCreateResolution|TestBuildInstalledLockPackages|TestPopulateMissingLockRecipeRemotes|TestLockCreateReturnsDependencyResolutionError|TestLockCreateReturnsMissingRecipeError|TestGetRemotes|TestPrepareRemotes|TestInstallBasic" -count=1`
  - `go test ./slt_cli/cmd -run "TestLockCreateCmd|TestNormalizeLockCreatePaths" -count=1`

### Manual validation

- CLI smoke check completed:
  - `go run ./slt_cli lock create --help`
- Manual check #1 completed against Conan version-range sample:
  - input: `slt_cli/docs/sanity/version_range.slt`
  - command:
    - `go run ./slt_cli lock create -f "C:/Development/slt/slt/slt_cli/docs/sanity/version_range.slt" --output "C:/Egor/temp/SLT/lock/manual-version-range.lock"`
  - result:
    - command succeeded
    - lockfile was written to the requested external output path
    - output lock contained full resolved references for Conan packages
    - output lock also preserved archive-resolved packages present in the dependency graph
    - recipe remotes were preserved in the generated lockfile
- Manual check #2 completed against Conan force/remotes sample:
  - input: `slt_cli/docs/sanity/force.slt`
  - command:
    - `go run ./slt_cli lock create -f "C:/Development/slt/slt/slt_cli/docs/sanity/force.slt" --output "C:/Egor/temp/SLT/lock/manual-force.lock" --json`
  - result:
    - command succeeded
    - JSON output returned the expected shape:
      - `{ "lock": "<path>" }`
    - generated lockfile preserved the forced Conan package with a complete reference
    - recipe remotes were preserved in the generated lockfile
- Side-effect checks completed for the targeted manual runs:
  - no new `.slconf` files were created in `slt_cli/docs/sanity`
  - lockfiles were written only to the explicitly requested output paths under `C:/Egor/temp/SLT/lock`
  - `git status --short` remained empty after the manual checks
- Current conclusion for use case #2:
  - `slt lock create` has now been validated through both focused automated coverage and targeted manual Conan-backed sample recipes
  - within the currently scoped first implementation slice, the proposed implementation order steps `1` through `7` are complete

### Use case #6 log

- Status: complete (steps 1–7)
- Planned CLI subcommand:
  - `slt lock update`
- Planned CLI flags:
  - `-f, --file` (optional)
  - `--json` (optional)
  - original use case #6 slice: no `--output`, no `--lockfile`
  - current command state after manual use case #11: still no `--output`, but `--lockfile` is supported
- Planned Core entrypoint:
  - `LockUpdate(args Args) (string, error)` — implemented; reuses `resolveLockCreate` + `writeResolvedLock` from `lock_create.go`
- Resolved CLI/path behavior:
  - default recipe: `<cwd>/pkg.slt` via `os.Getwd()`
  - explicit recipe: `-f <path>/recipe.slt`
  - derived lock always: `<same-dir>/<recipe-base>.lock`
  - existing lock → update; missing lock → create (same Core path)
  - missing recipe → error
- Planned reuse from use case #2:
  - `slt lock` parent command
  - path helpers in `slt_libs/util/path_util.go`
  - `resolveLockCreate(...)`, `writeResolvedLock(...)`, `buildLockRecipe(...)`, `populateMissingLockRecipeRemotes(...)`, `writeLockRecipe(...)`, `formatLockLocationJSON(...)`
  - resolve-only graph build via `splitIntoDependentRefs()` / `buildDependencyGraph()`
- Divergence from use case #2 (CLI/UX only):
  - no user-facing lock path override on CLI (`--output` not exposed on update)
  - user message: "Lock file updated" vs "Lock file created" based on whether derived lock existed before the command ran
- Resolved design decisions:
  - **full lockfile rewrite** — same resolve-and-write as `lock create`; recipe drives lock
  - no separate create vs update resolution mode
  - no engine override flags
  - missing lockfile → create/regenerate, not an error
  - no archive engine changes in this pass (Conan-first)
  - package-scoped partial updates (#7, #8) deferred

#### Step 1: CLI surface (`slt lock update`)

- Added CLI subcommand:
  - `slt_cli/cmd/lock_update.go`
- Registered under existing `slt lock` parent command.
- CLI flags:
  - `-f, --file` (optional recipe path)
  - `--json` via global flag
  - original use case #6 implementation: no `--output`, no `--lockfile`
- CLI forwards to Core:
  - `coreAPI.LockUpdate(argsMap)`
  - original use case #6 implementation: `metadata.ArgFileName`, `metadata.ArgOutput` (derived), `metadata.ArgJsonOutput`
  - current code after manual use case #11: `metadata.ArgFileName`, `metadata.ArgLockfile`, `metadata.ArgJsonOutput`
- Added Core API surface and stub:
  - `LockUpdate(...)` on `CoreAPI` in `slt_core/commands/api.go`
  - stub in `slt_core/commands/lock_update.go`
  - mock method in `slt_libs/mocks/core/core_api_mock.go`
- Tests added:
  - `TestLockUpdateCmd`
  - `TestLockUpdateCmdHasNoOutputFlag`
  - path normalization tests live in `slt_libs/util/path_util_test.go`
- Verification:
  - `go test ./slt_cli/cmd -run "TestLockUpdateCmd|TestLockUpdateCmdHasNoOutputFlag" -count=1`
  - `go run ./slt_cli lock update --help`

#### Step 2: Normalize recipe and derived lock paths

- Centralized shared path helpers in:
  - `slt_libs/util/path_util.go`
  - package functions: `DefaultRecipePath`, `NormalizeAbsolutePath`, `NormalizeLockRecipePath`, `DeriveLockFilePath`, `NormalizeLockCreatePaths`, `NormalizeLockUpdatePaths`, `FileExists`
  - `UtilAPI` methods delegate to the same package functions
- CLI wiring:
  - `slt_cli/cmd/lock_create.go` → `utilAPI.NormalizeLockCreatePaths(...)`
  - `slt_cli/cmd/lock_update.go` → `utilAPI.NormalizeLockUpdatePaths(...)`
  - removed `slt_cli/cmd/lock_paths.go`
- Core wiring:
  - `(Core) prepareLockUpdatePaths(...)` in `slt_core/commands/lock_update.go` uses `context.util` path methods
  - `prepareLockCreateInputs(...)` uses `context.util.NormalizeAbsolutePath(...)` and `context.util.DeriveLockFilePath(...)`
  - `defaultCoreLockFilePath(...)` and `getLockFileName(...)` delegate to `util.DeriveLockFilePath(...)`
  - removed `slt_core/commands/lock_paths.go`
- Core update path behavior:
  - original use case #6 implementation always re-derived the lock path from the recipe via `DeriveLockFilePath(...)`
  - current code after manual use case #11 derives by default, but honors explicit `--lockfile`
  - original use case #6 implementation ignored `metadata.ArgOutput` from the caller
  - current code after manual use case #11 reads `metadata.ArgLockfile` when provided
  - `lockExists` recorded via `util.FileExists(...)` for future user-facing updated vs created messaging
- `LockUpdate(...)` validates path preparation before returning the not-implemented stub.
- Tests:
  - `slt_libs/util/path_util_test.go` — path normalization and `UtilAPI` delegation
  - `slt_core/commands/lock_update_test.go` — `prepareLockUpdatePaths` integration via real `UtilAPI`
  - updated `lock_create_test.go` util mocks to expect path helper calls
- Verification:
  - `go test ./slt_libs/util -run "TestNormalizeLockCreatePaths|TestNormalizeLockUpdatePaths|TestDeriveLockFilePath|TestUtilPathMethodsDelegateToPackageFunctions|TestFileExists" -count=1`
  - `go test ./slt_cli/cmd -run "TestLock" -count=1`
  - `go test ./slt_core/commands -run "TestPrepareLockUpdatePaths|TestDefaultCoreLockFilePath|TestPrepareLockCreateInputs" -count=1`

#### Step 3: Add Core API entrypoint `LockUpdate`

- Implemented full `LockUpdate(args Args) (string, error)` in `slt_core/commands/lock_update.go`:
  - acquire core lock
  - `prepareLockUpdateInputs(...)` — paths + manifest + recipe + engine options
  - `resolveLockCreate(...)` — same resolve-only path as `lock create`
  - `writeResolvedLock(...)` — shared write path from `lock_create.go`
  - `formatLockUpdateOutput(...)` — "Lock file updated" vs "Lock file created" based on `lockExists`
- Tests added in `slt_core/commands/lock_update_test.go`:
  - `TestPrepareLockUpdateInputs`
  - `TestLockUpdateWritesLockFileAfterPreparation`
  - `TestLockUpdateCreatesLockWhenMissing`
  - `TestLockUpdateReturnsMissingRecipeError`
  - `TestLockUpdateReturnsDependencyResolutionError`
- Verification:
  - `go test ./slt_core/commands -run "TestPrepareLockUpdate|TestLockUpdate" -count=1`
  - `go test ./slt_cli/cmd -run "TestLockUpdate" -count=1`

#### Step 4: Align update with create resolution (cancelled separate mode)

- **Revised decision:** no separate update resolution mode. `slt lock update` is a full lockfile rewrite using the same logic as `slt lock create`.
- Removed `slt_core/commands/lock_resolution.go` and `lockResolutionMode` from `installParams`.
- Moved resolution helpers into `lock_create.go`:
  - `resolveLockCreate(...)` — inline resolve (no mode flag)
  - `flattenLockCreateDependencies(...)`
  - `writeResolvedLock(...)` — shared by both `LockCreate` and `LockUpdate`
- `LockUpdate` remains a separate Core API entrypoint; it calls the shared create helpers internally.
- Removed test `TestResolveLockUpdateUsesUpdateMode` (mode no longer exists).
- Verification:
  - `go test ./slt_core/commands -run "TestLock|TestFlattenLockCreate|TestPrepareLockUpdate" -count=1`
  - `go test ./slt_cli/cmd -run "TestLock" -count=1`

#### Step 6: Focused tests for use case #6

- CLI tests in `slt_cli/cmd/lock_test.go`:
  - `TestLockUpdateCmd` — default `pkg.slt`, explicit `-f`, `--json`
  - `TestLockUpdateCmdHasNoOutputFlag`
- Path tests in `slt_libs/util/path_util_test.go`:
  - `TestNormalizeLockUpdatePaths`, `TestDeriveLockFilePath`, etc.
- Core tests in `slt_core/commands/lock_update_test.go`:
  - `TestPrepareLockUpdatePaths`, `TestPrepareLockUpdateInputs`
  - `TestLockUpdateWritesLockFileAfterPreparation`
  - `TestLockUpdateCreatesLockWhenMissing`
  - `TestLockUpdateReturnsMissingRecipeError`
  - `TestLockUpdateReturnsDependencyResolutionError`
- Verification:
  - `go test ./slt_cli/cmd -run "TestLock" -count=1`
  - `go test ./slt_core/commands -run "TestPrepareLockUpdate|TestLockUpdate" -count=1`
  - `go test ./slt_libs/util -run "TestNormalizeLockUpdatePaths|TestDeriveLockFilePath" -count=1`

#### Step 7: Manual validation (Conan-first)

- Working directory for manual runs: `C:/Egor/temp/SLT/lock/manual-update/` (recipe copies from `slt_cli/docs/sanity`; lockfiles written alongside recipes).
- CLI smoke check:
  - `go run ./slt_cli lock update --help`
- Manual check #1 — `version_range.slt`:
  - command: `go run ./slt_cli lock update -f "C:/Egor/temp/SLT/lock/manual-update/version_range.slt"`
  - result:
    - first run (no lock): `Lock file created: .../version_range.lock`
    - second run (lock exists): `Lock file updated: .../version_range.lock`
    - stale lock content (`removed_pkg`) was fully replaced; resolved Conan packages and `conan-repos` preserved
- Manual check #2 — `force.slt` with `--json`:
  - command: `go run ./slt_cli lock update -f ".../force.slt" --json`
  - result:
    - JSON shape `{ "lock": "<path>" }`
    - forced `wifi_everest_internal` package with full reference in lock
    - recipe `conan-repos` preserved
- Manual check #3 — `tilda.slt`:
  - command: `go run ./slt_cli lock update -f ".../tilda.slt"`
  - result: lock created successfully at sibling `tilda.lock`
- Manual check #4 — create vs update equivalence:
  - on fresh copy under `manual-update/compare/`, ran `lock create` then `lock update` on the same recipe
  - result: `fc` reported no differences between the two lockfile writes (same resolution output)
- Side-effect checks:
  - no `.slconf` files under `slt_cli/docs/sanity`
  - lockfiles written only under `C:/Egor/temp/SLT/lock/manual-update/`
- Current conclusion for use case #6:
  - `slt lock update` validated through automated tests and targeted manual Conan-backed sample recipes
  - steps `1` through `7` are complete for the scoped MVP slice

### Use case #9 log

- Status: complete (steps 1–4); manual Conan offline validation is owner-driven (step 5)
- CLI changes:
  - `slt_cli/cmd/lock_create.go`
    - added `lockOffline` flag variable
    - registered `--offline` on `slt lock create` with usage: `resolve dependencies from local cache only`
    - forwards `metadata.ArgOffline` to Core
    - uses JSON stdout safety valve before printing Core output
  - `slt_cli/cmd/lock_update.go`
    - uses JSON stdout safety valve (shared with other JSON commands)
  - `slt_cli/cmd/cmd_test.go`
    - resets `lockOffline` in `clearAllCommandLine`
    - registers `lock create` in `TestJsonStealsStdoutProperly`
    - updates expected root command count for `slt lock`
- Core changes:
  - `slt_core/metadata/common.go`
    - added `metadata.ArgOffline`
  - `slt_core/commands/lock_create.go`
    - reads `metadata.ArgOffline` in `prepareLockCreateInputs(...)`
    - when offline: sets `engineOpts.Options["offline"] = true`
    - when offline: forces `checkupdates` and `update` engine options to `false`
- Engine changes:
  - `slt_engines/conan_engine/conan_engine.json`
    - dependencies command template now supports `${offline?--offline:}`
- Behavior:
  - offline affects Conan dependency resolution only; lock write path is unchanged from use case #2
  - when offline is set, `checkupdates` and `update` are forced off in engine options before resolution
  - archive offline support was added later; mixed recipes now resolve archive dependencies from local archive cache in offline mode
  - default remains online resolution when `--offline` is omitted
  - `slt lock update` does not expose `--offline` (explicit product decision)
- Tests added:
  - CLI: `slt_cli/cmd/lock_test.go`
    - offline forwarding and flag registration (`resolve dependencies from local cache only`)
  - Core: `slt_core/commands/lock_create_test.go`
    - offline engine-option preparation
    - offline clears `checkupdates` / `update` even when `ArgCheckUpdates` is supplied
    - wrong-type validation
    - end-to-end propagation into `GetDependencies(...).EngineOps`
- Verification runs completed:
  - `go test ./slt_cli/cmd -run "TestLockCreate" -count=1`
  - `go test ./slt_core/commands -run "TestPrepareLockCreateInputs|TestLockCreateForwardsOffline|TestPrepareLockCreateInputsValidationErrors" -count=1`
- Deferred / follow-up:
  - manual offline validation with a cache-populated Conan recipe (owner-driven)
  - archive offline passthrough when archive engine support is added

### Use case #10 log

- Status: implemented in code with focused automated coverage; manual validation pending
- CLI changes:
  - `slt_cli/cmd/lock_update.go`
    - added `lockUpdateDryRun` flag variable
    - registered `--dry-run` on `slt lock update` with usage: `preview lockfile changes without writing`
    - forwards `metadata.ArgDryRun` to Core
  - `slt_cli/cmd/cmd_test.go`
    - resets `lockUpdateDryRun` and `lockUpdateLockfile` in `clearAllCommandLine`
    - registers `lock update` in `TestJsonStealsStdoutProperly`
  - `slt_cli/cmd/lock_test.go`
    - covers `--dry-run` forwarding
    - covers dry-run flag registration
- Core changes:
  - `slt_core/metadata/common.go`
    - added `metadata.ArgDryRun`
  - `slt_core/commands/api.go`
    - updated `LockUpdate` argument documentation for `lockfile` and `dryRun`
  - `slt_core/commands/lock_update.go`
    - reads `metadata.ArgDryRun`
    - requires existing target lockfile in dry-run mode
    - reads the current on-disk lockfile as the diff baseline
    - reuses `resolveLockCreate(...)` for the would-be updated lock result
    - skips `writeResolvedLock(...)` in dry-run mode
    - formats dry-run output as either:
      - human-readable `Package Changes` / `Unchanged Packages`
      - JSON `{ "packageChanges": [...], "unchangedPackages": [...] }`
    - diff logic includes:
      - package additions
      - package removals
      - changed package versions
      - unchanged packages
      - packages are matched by `Id`
      - equality is based on displayed lock value (`Version`, or `Reference` fallback when `Version` is empty)
      - metadata-only differences are treated as unchanged when `Id` and displayed value are unchanged
- Behavior:
  - dry-run reuses the same dependency resolution semantics as normal `slt lock update`
  - dry-run compares the newly resolved result against whatever lockfile is currently on disk
  - dry-run does not write the lockfile
  - dry-run does not install packages or trigger other lock-write side effects
  - Core returns the logical dry-run sections; CLI applies non-JSON color/tabular formatting only at print time
- Tests added:
  - CLI: `slt_cli/cmd/lock_test.go`
    - `TestLockUpdateCmd` dry-run case
    - `TestLockUpdateCmdHasDryRunFlag`
    - `TestLockUpdateCmdFormatsDryRunWithColors`
    - `TestPrintLockUpdateDryRunResult`
    - `TestLockCmdShowsHelp`
  - Core: `slt_core/commands/lock_update_test.go`
    - dry-run flag extraction and wrong-type validation in `TestPrepareLockUpdatePaths`
    - missing-lockfile error in dry-run mode
    - `TestLockUpdateDryRunReturnsDiffAndDoesNotWriteLockFile`
    - `TestLockUpdateDryRunReturnsJSONDiff`
    - `TestLockUpdateDryRunTreatsSameVersionMetadataDifferencesAsUnchanged`
    - `TestPrepareLockUpdatePathsAdditionalValidation`
    - `TestPrepareLockUpdateInputsDryRunReadLockErrors`
    - `TestPrepareLockUpdateInputsReadManifestError`
    - `TestBuildLockUpdateDiffAdditionalCases`
    - `TestFormatLockUpdateOutputBranches`
    - `TestLockUpdateCancelledBranches`
    - `TestLockUpdateHelperFunctions`
  - CLI JSON stdout safety valve regression:
    - `TestJsonStealsStdoutProperly/No_args_lock_update`
- Verification runs completed:
  - `go test ./slt_cli/cmd -run "TestLock|TestJsonStealsStdoutProperly" -count=1`
  - `go test ./slt_core/commands -run "TestPrepareLockUpdate|TestLockUpdate|TestBuildLockUpdateDiffAdditionalCases|TestFormatLockUpdateOutputBranches|TestLockUpdateCancelledBranches|TestLockUpdateHelperFunctions|TestPrepareLockUpdateInputsReadManifestError" -count=1`
  - `go test ./slt_core/commands -coverprofile cover.out -count=1`
  - `go tool cover -func cover.out`
- Coverage snapshot after the final focused additions:
  - `slt_core/commands/lock_update.go`: `90.6%` statement coverage
- Deferred / follow-up:
  - manual CLI validation against sample recipes / lockfiles

### Use case #11 log

- Status: complete manually
- Behavior added on top of the original use case #6 slice:
  - `slt lock update` now accepts `--lockfile`
  - when provided, the explicit lockfile path is used instead of the derived sibling `.lock`
- Resolution / write behavior remains the same as use case #6:
  - full resolve from `pkg.slt`
  - lockfile is completely rewritten
  - packages removed from `pkg.slt` are naturally omitted from the rewritten lock
- This manual follow-up is the reason current code no longer matches the original "no `--lockfile` in use case #6 slice" statements.

### Archive engine follow-up review

Review of current code against the lock/search behavior after `SearchManifestPackage` landed:

- Use cases impacted:
  - #2 — lock create
  - #6 — lock update
  - #9 — lock create --offline
  - #11 — lock update after recipe dependency removal

- Remaining archive-engine changes identified:

  1. Archive dependencies should populate `Reference` before lock write.
     - Why:
       `recipePackageFromResolvedDependency(...)` writes `dep.Reference` into the lockfile.
       Current archive dependency resolution fills `Id`, `Version`, and `InstallerType`, but not `Reference`.
     - Impact:
       Use cases #2 / #6 / #11 can produce archive lock entries without the expected full package reference.
  1. - completed

  2. Recursive archive dependency resolution should use the same remote fallback as first-level archive deps.
     - Why:
       Top-level and first-level archive dependencies retry through remote metadata lookup when manifest lookup fails
       or when a ranged dependency resolves to a different concrete version.
       Deeper recursive archive->archive dependencies currently do manifest-only lookup and fail immediately.
     - Impact:
       Use cases #2 / #6 / #11 can still fail for archive graphs whose transitive archive dependencies are not
       fully represented in the local manifest slice.
  2. - completed

  3. Archive offline parity uses local-cache-only archive resolution.
     - Behavior:
       In offline mode, archive resolution searches the local cache only for archive packages.
       It does not use remote lookup.
       The archive engine calls `Util.ReadLocals()` to get all locally cached packages.
       The returned `[]metadata.LocalPackage` can contain archive, Conan, and future installer types.
       The implementation filters that slice to archive packages only, converts them to `[]metadata.Package`
       via `LocalPackage.ConvertToPackage()`, and then uses `SearchManifestPackage(...)` for archive resolution.
     - Resolution model:
       The converted local archive package slice is reused for recursive archive dependency resolution too.
       If a required archive package or transitive archive dependency cannot be resolved from that offline slice,
       the operation fails.
       The common dependency traversal remains shared; only the archive package resolution source changes:
       online uses manifest plus remote fallback, while offline uses the prebuilt local archive package slice.
     - Scope:
       This changes archive resolution only.
       Non-archive dependency metadata may still come from the manifest when needed for cross-boundary entries.
  3. - completed

- Conclusion:
  - For archive engine, the identified follow-ups for use cases #2 / #6 / #9 / #11 are implemented:
    - populate `Reference`
    - add recursive remote fallback consistency
    - add offline archive resolution based on `ReadLocals()`, archive filtering,
      `ConvertToPackage()`, and `SearchManifestPackage(...)`

### Use case #14.1 log

- Status: complete (code + focused unit tests)
- Requirement:
  - explicit `slt install -f <path>.lock` fails when lock schema version is **>= 2**
  - version **< 2** keeps the historical direct-lock install path
  - unreadable / invalid schema version fails
  - recipe install with sibling lock is **not** gated by 14.1 (stays on 14.3 / 14.4 path)
- Core changes:
  - `slt_core/commands/install.go`
    - `installRecipe(...)` calls `rejectDirectLockInstallIfVersionAtLeast2(...)` when input extension is `.lock`
    - gate runs before sibling-lock discovery / `prepareInstallRecipe`
  - helper behavior:
    - `ReadRecipeFile(lockFile)` to load schema version
    - missing/empty version treated as `0`
    - schema version parsed as integer via `strconv.Atoi` (not semver)
    - compare against shared `lockSchemaVersionV2` (`2`)
    - error on version >= 2: `direct install of lock file is not allowed: <path>`
    - error on non-integer version: `invalid lock version`
- Tests:
  - `slt_core/commands/install_test.go`
    - `TestInstallRecipeUseCase14_1DirectLockVersionGate`
    - covers allow (`0`, `1`, omitted), reject (`2`, `3`), invalid version, missing file
    - covers scope: recipe + sibling lock version `2` still uses sibling-lock validation path
- Verification:
  - `go test ./slt_core/commands -run "TestInstallRecipeUseCase14_1DirectLockVersionGate" -count=1`

### Use case #14.2 log

- Status: complete (code + focused unit tests)
- Requirement:
  - recipe install **without** sibling `.lock` creates `<recipe>.lock`
  - new lock schema version is **2** (shared write rule with empty previous → `2`)
  - do not create `.lock` / `.conf` when installation has errors
  - after success, lock package content comes from the installed package set
- Core changes:
  - `slt_core/commands/lock_recipe.go`
    - added `lockSchemaVersionV2 = 2`
    - added `resolveLockSchemaVersionForInstall(previousVersion string)`:
      - empty / invalid / `< 2` → `"2"`
      - `>= 2` → leave previous unchanged
  - `slt_core/commands/install.go` / `generateLockAndConf(...)`
    - when `fileNameRecipe` is **not** `.lock` (recipe install path), set
      `recipe.Version = resolveLockSchemaVersionForInstall("")` → `"2"`
    - when `fileNameRecipe` **is** `.lock` (explicit 14.1 allowed path), keep original schema version
      from `buildLockRecipe` / `userRecipe` (do not bump to 2)
  - no-lock/conf-on-error:
    - already enforced in `doInstall` before `generateLockAndConf`:
      `!params.noLock && len(installedPkgs) > 0 && installErrors.Len() == 0 && !cancelled`
    - no additional gate was required for 14.2
  - package content:
    - unchanged rewrite-from-installed-packages path (`buildInstalledLockPackages`)
  - `slt lock create` / `slt lock update` unchanged (still use `buildLockRecipe` without install write-rule override)
- Tests:
  - `slt_core/commands/install_test.go`
    - `TestInstallUseCase14_2LockSchemaVersion`
    - helper cases: empty/`0`/`1` → `2`; `2`/`3` kept; invalid → `2`
    - `generateLockAndConf` cases:
      - `.slt` writes schema `2` even when recipe version is `1` or `5`
      - explicit `.lock` preserves schema `0` / `1`
- Verification:
  - `go test ./slt_core/commands -run "TestInstallUseCase14_2LockSchemaVersion" -count=1`
- Deferred to later slices:
  - 14.3 sibling-lock overwrite version/content behavior
  - 14.4 `SLT_SKIP_LOCK_CHECK`

### Use case #14.3 V2 rework log

- Status: **in progress** (focused plan: [lock-install-flow.md](lock-install-flow.md))
- Active path: `installRecipeWithSiblingLockV2` (legacy Phase A/B handoff unused)
- Done (2026-08-02 / 2026-08-03):
  - Helpers: `verifyLock`, `buildLockManifest`, `collectLockRefsByEngine`
  - Archive `EngineOptionsManifestOnly` / manifest-only resolve
  - V2 entry wiring from `installRecipe` when sibling `.lock` exists
  - Conan remotes from lock (`setRemotesInEngineOptions(..., lockInputs.userRecipe)`) for resolve + install
  - `SLT_SKIP_LOCK_CHECK` no longer changes sibling-lock routing
  - Conan `--deps` accept/log stub; Step 5 e2e wiring verified (nil `enginesDepsMap` → graph resolve; lock-manifest on resolve + install)
  - Step 6 tests: install-path errors / no-sibling; resolve+install lock-manifest e2e
- Still open in lock-install-flow: Step 7 manual checklist deferred until after code completion
- Step 8: `SaveRecipeFile` remove-before-write for `.lock`; omit settings from `.lock` writes; `buildLockRecipe` no longer copies/defaults settings
- Files: see implementation log table in [lock-install-flow.md](lock-install-flow.md)

### Use case #14.3 Phase A log

- Status: complete historically — **superseded by V2** (code kept unused)
- Scope:
  - implement [lock-install-flow.md](lock-install-flow.md) only
  - after validation, install exact packages from sibling lock without calling `splitIntoDependentRefs()` / graph re-resolution
  - **not** included: post-success lock overwrite / schema version bump (Phase B)
- Design:
  - keep the existing sibling-lock install flow structure unchanged
  - reuse the existing `doInstall` fast path when `params.enginesDepsMap != nil`
  - no new `enginesDepsMapFromLockRecipeFn` Core hook; helper is a pure function and handoff is asserted via `doInstallFn`
- Core changes:
  - `slt_core/commands/install.go`
    - added `enginesDepsMapFromLockRecipe(lockRecipe *metadata.Recipe) metadata.EnginesDepsMap`
      - source of truth: lock recipe packages only
      - preserves `id`, `version`, `installer`, `ref`, `force`, `type` (`PackageType`)
      - groups by installer/engine
      - deduplicates with `Dependency.Equal`
      - skips packages with empty installer
      - does **not** set `Path` / `LocalPackage` (no locals enrichment)
    - extended `executePreparedRecipeInstall(...)` with optional `enginesDepsMap` argument passed into `installParams`
    - `installRecipeWithSiblingLock(...)` after validation builds the map from `lockInputs.userRecipe` and passes it through
    - non-sibling / explicit-`.lock` paths still pass `nil` (unchanged resolution behavior)
- Related focused plan:
  - [lock-install-flow.md](lock-install-flow.md) todos `lock-map-helper`, `install-handoff`, and `install-tests` marked completed
- Tests:
  - `slt_core/commands/install_test.go`
    - `TestInstallUseCase14_3PhaseALockInstallHandoff`
    - helper coverage: nil/empty recipe, skip missing installer, preserve fields + group by engine, dedupe, keep different versions
    - flow coverage via `doInstallFn`:
      - sibling lock → precomputed `enginesDepsMap` with exact lock packages
      - missing sibling → `enginesDepsMap == nil`
      - explicit `.lock` input → `enginesDepsMap == nil` (not sibling handoff)
      - validation error → `doInstall` not called
- Verification:
  - `go test ./slt_core/commands -run "TestInstallUseCase14_3PhaseALockInstallHandoff" -count=1`
- Deferred to Phase B / 14.4:
  - ~~full sibling lock overwrite after successful install + version write rule using previous lock schema version~~ Done in Phase B
  - ~~distinguish sibling-lock overwrite from explicit `.lock` version-preserve path in `generateLockAndConf`~~ Done in Phase B
  - `SLT_SKIP_LOCK_CHECK`

### Use case #14.3 Phase B log

- Status: complete (code + focused unit tests)
- Scope:
  - after successful sibling-lock install, **always full-overwrite** the sibling `.lock` from the installed package set
  - apply shared schema version write rule using the **previous** sibling lock schema version
  - keep explicit `.lock` installs on the version-preserve path (14.1)
- Core changes:
  - `slt_core/commands/install.go`
    - `installParams` gained:
      - `applyLockSchemaWriteRule bool`
      - `previousLockSchemaVersion string`
    - `executePreparedRecipeInstall(...)` forwards those fields into `doInstall`
    - `installRecipeWithSiblingLock(...)` sets `applyLockSchemaWriteRule=true` and
      `previousLockSchemaVersion` from the current sibling lock recipe version
    - plain recipe install (no sibling, 14.2) sets `applyLockSchemaWriteRule=true` with previous `""`
    - explicit `.lock` install sets `applyLockSchemaWriteRule=false` (preserve schema version)
    - `generateLockAndConf(...)` no longer keys off `.lock` file extension alone:
      - if `applyLockSchemaWriteRule` → `resolveLockSchemaVersionForInstall(previousLockSchemaVersion)`
      - else → keep `buildLockRecipe` / `userRecipe` version (explicit lock path)
    - package content remains full rewrite via `buildInstalledLockPackages` + `writeLockRecipe`
  - follow-up cleanup (same slice):
    - introduced `recipeInstallParams` struct
    - `executePreparedRecipeInstall(params recipeInstallParams)` now takes that struct instead of a long positional arg list
- Tests:
  - `slt_core/commands/install_test.go`
    - `TestInstallUseCase14_3PhaseBLockSchemaOverwrite`
    - `generateLockAndConf` cases: previous `0`/`1` → `2`; `2`/`3` kept; write-rule disabled preserves `1`
    - sibling-lock flow via `doInstallFn` asserts write-rule flag + forwarded previous schema version
  - existing `TestInstallUseCase14_2LockSchemaVersion` updated to set `applyLockSchemaWriteRule` explicitly
- Verification:
  - `go test ./slt_core/commands -run "TestInstallUseCase14_3PhaseBLockSchemaOverwrite|TestInstallUseCase14_2LockSchemaVersion" -count=1`
  - `go test ./slt_core/commands -run "TestInstallRecipeUseCase3|TestInstallRecipeUseCase14|TestInstallUseCase14" -count=1` (after `recipeInstallParams` refactor)
- Deferred:
  - ~~14.4 `SLT_SKIP_LOCK_CHECK`~~ Done
  - keep `Recipe.Version` as `string` for now (on-disk quoted schema version); `int` would not simplify enough

### Use case #14.4 log

- Status: complete (code + focused unit tests)
- Requirement:
  - when `SLT_SKIP_LOCK_CHECK=1`:
    - no recipe↔lock validation
    - re-resolve / install from the recipe as if no sibling lock were driving install
    - if a sibling `.lock` exists, preserve its schema version on rewrite (do not force `0` or bump via write rule)
- Core changes:
  - `slt_core/commands/install.go`
    - added `envSkipLockCheck = "SLT_SKIP_LOCK_CHECK"`
    - added `skipLockCheckEnabled()` (`os.Getenv(...) == "1"` only)
    - `installRecipe(...)`:
      - sibling lock present + skip enabled → do **not** call `installRecipeWithSiblingLock`
      - read previous sibling lock schema version via `ReadRecipeFile`
      - continue with recipe-driven install (`enginesDepsMap == nil`, normal resolution)
      - set `preserveLockSchemaVersion=true` and forward previous lock schema version
      - sibling lock present + skip disabled → unchanged 14.3 path
      - no sibling lock → unchanged 14.2 write-rule path (even if skip is set)
    - `recipeInstallParams` / `installParams` gained `preserveLockSchemaVersion`
    - `generateLockAndConf(...)` schema version policy:
      - `preserveLockSchemaVersion` → keep previous (empty → `"0"`)
      - else `applyLockSchemaWriteRule` → shared write rule (14.2 / 14.3)
      - else → keep `buildLockRecipe` / explicit `.lock` version (14.1)
- Tests:
  - `slt_core/commands/install_test.go`
    - `TestInstallUseCase14_4SkipLockCheck`
    - skip=`1` with sibling: no validation, no lock handoff map, recipe `fileName`, preserve previous versions `0`/`1`/`3`
    - skip unset / `0`: still uses 14.3 sibling-lock path
    - skip=`1` without sibling: recipe write-rule path
    - `generateLockAndConf` preserve cases including empty → `0`
    - `skipLockCheckEnabled` exact-`1` semantics
- Verification:
  - `go test ./slt_core/commands -run "TestInstallUseCase14_4SkipLockCheck|TestInstallUseCase14_3|TestInstallRecipeUseCase3LockSelection" -count=1`

### Use case #4 log

- CLI (`slt_cli/cmd/update.go`):
  - added `-f, --file` for recipe-update entry
  - bare `slt update` uses `<cwd>/pkg.slt` when present; otherwise keeps help
  - rejects `.lock` input and conflicts with ids / `-p` / `--all` / `--list` / `--self`
  - recipe path calls `Core.UpdateRecipe` with CLI-resolved `checkUpdates` (same policy as `slt install`: flag default `true`, settings override when flag unset) and prints install-style result
- Core:
  - added `CoreAPI.UpdateRecipe` / `Core.UpdateRecipe`
  - deletes sibling lock when present (`Removing lock file: <path>`), then calls `installRecipe` under the existing `Update` core lock (no double-lock via `Install`)
  - missing sibling lock is not an error
- Mock:
  - `MockCoreAPI.UpdateRecipe` added in `slt_libs/mocks/core/core_api_mock.go`
- Tests:
  - CLI: `TestUpdateRecipeFromFileFlag`, `TestUpdateRecipeFromDefaultPkgSlt`, `TestUpdateRecipeRejectsLockExtension`, `TestUpdateRecipeRejectsConflicts`; `TestUpdateHelp` now mocks missing `pkg.slt`
  - Core: `TestUpdateRecipeDeletesSiblingLockThenInstalls`, `TestUpdateRecipeMissingLockProceeds`, `TestUpdateRecipeRejectsLockFile`, `TestUpdateRecipeMissingRecipe`, `TestUpdateRecipeRequiresFileName`
- Verification:
  - `go test ./slt_core/commands -run "TestUpdate" -count=1`
  - `go test ./slt_cli/cmd -run "TestUpdate" -count=1`
- Deferred:
  - manual validation (step 4)
  - use case #5 (`slt update --dry-run`)

### Use case #5 log

- Step 1 (CLI `--dry-run`):
  - `slt_cli/cmd/update.go`: `--dry-run` flag; `runUpdateRecipeDryRun` path discovery / conflicts / `.lock` / missing `-f` error / help when no cwd `pkg.slt`
  - `CoreAPI.UpdateRecipeDryRun` + stub + mock (full orchestration deferred to Step 3)
  - `printPackageDiffDryRunResult` shared with lock-update dry-run formatting
  - CLI tests: `TestUpdateDryRunFromFileFlag`, `TestUpdateDryRunFromDefaultPkgSlt`, `TestUpdateDryRunWithoutPkgSltShowsHelp`, `TestUpdateDryRunMissingExplicitFileErrors`, `TestUpdateDryRunRejectsLockExtension`, `TestUpdateDryRunRejectsConflicts`, `TestUpdateDryRunForwardsJson`, `TestUpdateCmdHasDryRunFlag`
  - Verification: `go test ./slt_cli/cmd -run "TestUpdateDryRun|TestUpdateHelp|TestUpdateRecipe" -count=1`
- Step 2 (`EngineAPI.GetInstalledPackages`):
  - `engines_api/api.go`: new method
  - Archive: `slt_engines/slt_engine/slt_engine_installed.go` — `local.json`, latest per id
  - Conan/apack: `engines_manager/apack_engine.go` — `local.json`, latest per id (not Conan local cache)
  - Mock: `slt_libs/mocks/engine/engines_api_mock.go`
  - Tests: `TestSltEngineGetInstalledPackages*`, `TestApackEngineGetInstalledPackages*`
  - Verification: `go test ./slt_engines/slt_engine -run "TestSltEngineGetInstalledPackages|TestLatestLocalPackagesPerID" -count=1`; `go test ./slt_engines/engines_manager -run "TestApackEngineGetInstalledPackages" -count=1`
- Step 3 (Core dry-run orchestration):
  - `slt_core/commands/update_recipe_dry_run.go`: resolve via lock-create primitives; installed baseline; `#10` diff format
  - CLI forwards CLI-resolved `checkUpdates` (same as install); Core does not force `true`
  - Does not read/write/delete sibling `.lock`
  - Core tests in `update_recipe_dry_run_test.go`: `TestUpdateRecipeDryRunReturnsDiffAgainstInstalledAndDoesNotTouchLock`, `TestUpdateRecipeDryRunReturnsJSONDiff`, `TestUpdateRecipeDryRunForwardsCheckUpdates`, path-validation cases, `TestBuildInstalledBaselineForResolved`
  - Verification: `go test ./slt_core/commands -run "TestUpdateRecipeDryRun|TestBuildInstalledBaselineForResolved" -count=1`
- Step 5 (manual validation) / bugfix:
  - Bug: conan-only recipe left transitive archive pkgs (e.g. `zap`) out of installed baseline because Core queried only `pkgsByEngine` engines
  - Fix: `enginesFromResolvedPackages` → query `GetInstalledPackages` for every installer type in the resolved graph
  - Regression: `TestUpdateRecipeDryRunQueriesEnginesFromResolvedGraph`
  - Bug: Conan `GetInstalledPackages` used `--local-cache`, so dry-run treated cache hits (incl. deps just resolved) as installed/`unchanged` while `slt locate` showed nothing
  - Fix: Conan/apack `GetInstalledPackages` now reads `local.json` (align with archive + locate)
- Step 4 (focused tests):
  - Fixed CLI dry-run mocks to expect CLI-resolved `ArgCheckUpdates` (default true when settings omit it)
  - Added Core `TestUpdateRecipeDryRunEmptyChangeStillStructured`, `TestUpdateRecipeDryRunGetInstalledPackagesError`
  - Re-ran CLI / Core / archive / apack focused suites (all pass)

### Follow-up: recipe update `checkUpdates` parity with install

- Problem: `slt update -f pkg.slt` hardcoded `ArgCheckUpdates: true`, so Conan always got `--check-updates`, while `slt install -f pkg.slt` could omit it when settings had `checkUpdates=false`.
- Goal: recipe update ≡ delete sibling lock + `slt install -f` for check-updates policy.
- Changes:
  - CLI: shared `resolveCheckUpdates(...)` in `cmd` used by install and update
  - CLI: `slt update --check-updates` (default true; settings override when flag unset)
  - CLI: `--dry-run` / explicit `--check-updates` are recipe-update only (`-f` or default `pkg.slt`); rejected with package modes (`ids`, `--path`, `--all`, `--list`, `--self`, `--engine`); both may be combined together
  - CLI: recipe update + dry-run forward resolved value (no hardcoded true)
  - Core: `UpdateRecipeDryRun` no longer forces `ArgCheckUpdates=true`
  - Tests: `TestResolveCheckUpdates` (CLI), `TestUpdateRecipeCheckUpdates*`, `TestUpdateCheckUpdatesRejectsConflicts`, `TestUpdateDryRunWithCheckUpdatesAllowed`, `TestUpdateRecipeDryRunForwardsCheckUpdates`
- Verification:
  - `go test ./slt_cli/cmd -run "TestResolveCheckUpdates|TestUpdateRecipe|TestUpdateDryRun|TestUpdateCheckUpdates|TestInstallCheckUpdates" -count=1`
  - `go test ./slt_core/commands -run "TestUpdateRecipeDryRun" -count=1`

### Resolved decisions (reference)

Decisions captured during use case #6 planning:

| Topic | Decision |
|---|---|
| Archive limitations doc (MCUDT-39051) | No separate documentation in this deliverable |
| Engine override flags | No; recipe/manifest-driven only |
| Resolution / write semantics | **Same as `lock create`** — full resolve from recipe; complete lockfile overwrite |
| Separate create vs update resolution mode | **No** — cancelled; no `lock_resolution.go` |
| Missing derived lockfile | Create/regenerate; not an error |
| CLI lock path override | No `--output` on `slt lock update`; current code also supports optional `--lockfile` from manual use case #11 |
| Default recipe location | `<cwd>/pkg.slt` via `os.Getwd()` |
| Lock path | Always derived from recipe; e.g. `recipe.slt` → `recipe.lock` |
| Archive engine changes | Initially deferred for the Conan-first pass; later implemented for archive dependency references, recursive remote fallback, and archive offline create resolution |
| Package-scoped partial updates (#7, #8) | Deferred |
| Offline lock create (`--offline`) | Implemented on `slt lock create` only (use case #9); **not** on `slt lock update` |
| Conan offline passthrough | `engineOpts.Options["offline"]` → `conan slt dependencies --offline` |
| Offline + check updates | When offline is true, Core forces `checkupdates=false` and `update=false` before resolution |
| Archive offline | Implemented for archive resolution in offline mode: use `ReadLocals()` cache only for archive packages, filter archive entries, convert via `ConvertToPackage()`, and use `SearchManifestPackage(...)`; fail if archive deps cannot be resolved from that offline slice |

Decisions captured for use case #14:

| Topic | Decision |
|---|---|
| Implementation order | **14.1 → 14.2 → 14.3 → 14.4** |
| Direct `slt install -f *.lock` when version **>= 2** | **Fail** (14.1) |
| Direct `slt install -f *.lock` when version **< 2** | Allowed; current flow; no recipe↔lock validation; overwrite lock; **keep original schema version** |
| Explicit `.lock` unreadable / invalid / bad schema version | **Fail** |
| Recipe install + sibling lock (any sibling version, including **< 2**) | Use **14.3 V2** (`installRecipeWithSiblingLockV2`); **not** the 14.1 direct-lock gate; `SLT_SKIP_LOCK_CHECK` does **not** divert |
| Lock schema version after successful recipe-driven install (14.2 / 14.3) | **< 2 → set to 2**; **> 2 → leave as-is**; **== 2 → leave as 2** |
| `SLT_SKIP_LOCK_CHECK=1` | **Superseded for sibling-lock routing** — no longer bypasses 14.3; historical preserve-schema path unused |
| Lock schema version type | Integer string in TOML (`"0"`, `"1"`, `"2"`, …); compare with `strconv.Atoi`, not semver |
| 14.2 post-success lock package content | Rewrite from **installed package set** via existing `generateLockAndConf` / `buildInstalledLockPackages` |
| 14.2 no lock/conf on install error | Already enforced in `doInstall` before calling `generateLockAndConf` (`installErrors.Len() == 0`) |
| 14.3 post-success sibling lock overwrite | **Always full lockfile overwrite** from installed package set + version write rule; never version-only patch (even if only schema version would change, e.g. `0` → `2`) |
| 14.3 V2 handoff (active) | Recipe roots; lock-manifest + `manifestonly` (Archive); lock refs via `deps` / `--deps` (Conan); Conan remotes from lock; graph resolution still runs; no `recipeLockValidation` |
| 14.3 Phase A handoff (legacy) | Precompute `enginesDepsMap` from lock packages; skip re-resolution — **unused** |
| 14.3 Phase B schema version policy | Sibling-lock / recipe installs set `applyLockSchemaWriteRule`; previous lock version feeds `resolveLockSchemaVersionForInstall`; explicit `.lock` keeps preserve behavior |
| 14.4 `SLT_SKIP_LOCK_CHECK` (legacy) | Was env `"1"` → skip validation + lock handoff; **routing superseded** by always-V2 sibling path |

Decisions captured for use case #4:

| Topic | Decision |
|---|---|
| Command | `slt update` / `slt update -f <recipe>` |
| Bare `slt update` | If `<cwd>/pkg.slt` exists → recipe update; else **help** |
| Explicit `-f` missing | **Error** (unlike bare discovery → help) |
| Recipe extensions | Any except `.lock` |
| Core flow | Delete sibling lock (if any) → `installRecipe` (#14.2 path) |
| Missing lock | Not an error |
| Failed install after delete | Old lock may be gone — accepted |
| Always install | Yes; no “nothing to update” gate |
| `--check-updates` | Same policy as `slt install` (default true; settings override when flag unset) |
| `--lockfile` | Not supported |
| `--dry-run` | Use case #5 (out of scope) |
| Orchestration | Core (`UpdateRecipe`); avoid double-lock by calling `installRecipe` |

Decisions captured for use case #5:

| Topic | Decision |
|---|---|
| Command | `slt update --dry-run` / `slt update -f <recipe> --dry-run` |
| Bare `--dry-run` | Discover `<cwd>/pkg.slt`; if missing → **help** (same as #4); error only for explicit `-f` missing path |
| Relationship to #4 | Preview of #4 outcome; **not** delete-lock + install |
| Diff baseline | Installed packages via per-engine `GetInstalledPackages` |
| Lockfile | Unused (not read / not written / not required) |
| `--check-updates` | Same resolved value as `#4` / install (Core does not force true) |
| Archive installed source | `local.json` archive packages; **latest version per id** if multiple are installed |
| Conan installed source | `local.json` packages with installer type `conan` (latest per id); **not** Conan `--local-cache` |
| Installed query breadth | Full installed set (`id=*`); Core filters to resolved graph |
| Diff scope | Only packages in the newly resolved graph |
| Output | Reuse #10 console + JSON formatter |
| Flags with `--dry-run` | Only `-f` (optional) + `--json`; reject other update modes |
| New API | `EngineAPI.GetInstalledPackages` |

### Archive recipe test set

Archive-focused `.slt` recipes created in `C:\Egor\temp\SLT\lock\Archive` for use cases #2, #6, and #11:

| File | Primary use cases | Recipe dependency for archive pkg | Expected dependency resolution in lock file |
|---|---|---|---|
| `archive_sdm_range.slt` | #2, #6 | `sdm = ">=0.99.71 <0.100.0"` | `sdm/0.99.87`, `sdm-cli/0.99.87`, `sdm-service/0.99.87`, `sdm-ui/0.99.87`, `sdm-meta/0.99.87`, `sdm-talon/0.99.87`, `commander/1.19.1` |
| `archive_slc_tilde.slt` | #2, #6 | `slc-cli = "~6.0.20"` | `slc-cli/6.0.23`, `python/3.10.3`, `java21/21.0.6` |
| `archive_combo_before.slt` | #2, #6, #11 (before removal) | `sdm = ">=0.99.71 <0.100.0"` and `slc-cli = "~6.0.20"` | `sdm/0.99.87`, `sdm-cli/0.99.87`, `sdm-service/0.99.87`, `sdm-ui/0.99.87`, `sdm-meta/0.99.87`, `sdm-talon/0.99.87`, `commander/1.19.1`, `slc-cli/6.0.23`, `python/3.10.3`, `java21/21.0.6` |
| `archive_combo_after.slt` | #11 (after removal) | `sdm = ">=0.99.71 <0.100.0"` | `sdm/0.99.87`, `sdm-cli/0.99.87`, `sdm-service/0.99.87`, `sdm-ui/0.99.87`, `sdm-meta/0.99.87`, `sdm-talon/0.99.87`, `commander/1.19.1` |

Use case #11 check with this set:
- Start from the lock generated from `archive_combo_before.slt`.
- Replace the recipe with `archive_combo_after.slt`.
- Run `slt lock update`.
- Expected result: `slc-cli/6.0.23`, `python/3.10.3`, and `java21/21.0.6` are removed from the lock file, while the `sdm` graph remains.

### MCUDT-39882 log — lock create/update PackageType asset backfill

- Status: complete (code + unit tests)
- Problem:
  - On a clean Conan cache, `slt lock create` omitted TOML `type` for some Conan transitive packages (`cmake`/`ninja` → `apack`, `gcc-arm-none-eabi` → `toolchain`) because Conan returned empty `package_type`
  - `slt install` filled those types via `readPkgTypesFromAssets` / `setPackagesTypes` before writing the lock
  - A later `slt lock create` after install looked correct only because `UpdateDependenciesWithLocalPkgs` copied `PackageType` from `local.json`
- Goal:
  - `slt lock create` and `slt lock update` must backfill missing `PackageType` from the same `packages_types.json` asset install uses
  - **only when empty** — never overwrite a type already set by Conan / resolve / locals
- Core changes (`slt_core/commands/lock_create.go`):
  - `resolveLockCreate(...)` calls `enrichLockPackagesPackageTypes(...)` after building lock packages (shared by create and update)
  - `enrichLockPackagesPackageTypes(...)` skips asset load when every package already has a type; otherwise loads via `readPkgTypesFromAssets()` and fills empties
  - `fillMissingLockPackageTypesFromAssets(...)` looks up by package id using existing `dependencyResolverPkgTypeByID`
  - Asset sync/read failure while enrichment is needed returns an error (`could not enrich lock package types: ...`)
- Tests (`slt_core/commands/lock_create_test.go`):
  - `TestFillMissingLockPackageTypesFromAssets` — fill / preserve / unknown id / empty list
  - `TestEnrichLockPackagesPackageTypes` — skip asset when complete; fill from asset; asset sync error
  - `TestLockCreateFillsMissingPackageTypesFromAssets` — end-to-end lock file write with mixed empty/set types
  - Existing create/update tests that returned empty `PackageType` in mocked deps updated so enrichment is not spuriously triggered against a non-JSON asset path
- Verification:
  - `go test ./slt_core/commands -run "TestFillMissingLockPackageTypesFromAssets|TestEnrichLockPackagesPackageTypes|TestLockCreateFillsMissingPackageTypesFromAssets|TestLockCreate|TestLockUpdate" -count=1`
- Manual check (recommended):
  - Clean Conan cache + locals
  - `slt lock create -f aiml.slt`
  - Confirm `cmake`/`ninja` have `type = "apack"` and `gcc-arm-none-eabi` has `type = "toolchain"` without a prior install

### Release-stream-aware `slt lock create` implementation log

| Step | Status | Date | Notes | Files |
|---|---|---|---|---|
| RSLC1 — behavior contract | complete | 2026-12-01 | Defined recipe-only stream source, existing per-package stream/escape behavior, schema-v2 lock representation, unchanged command output, and deferred `slt lock update` scope. | `slt_cli/docs/dev/reqs.md`, `slt_cli/docs/dev/features/lock/lock-dev.md`, `slt_cli/docs/dev/release-stream-dev.md` |
| RSLC2 — Core handoff | complete (source only) | 2026-12-01 | `prepareLockCreateInputs(...)` now calls the existing `setReleaseStreamInEngineOptions(...)` helper after recipe/remotes preparation. No new resolution logic was added. | `slt_core/commands/lock_create.go` |
| RSLC3 — reuse existing resolution/write paths | complete (audit only) | 2026-12-01 | Verified the existing graph/engine/write pipeline forwards engine options and the generic manifest, applies per-package stream behavior, preserves resolved Conan refs, omits Archive refs, and does not copy top-level `release-stream` into the lock. No production source changes were required. | |
| RSLC4 — focused Core integration tests | complete | 2026-12-01 | Added one table-driven integration test covering stream-present and stream-omitted lock creation, engine handoff, schema/ref persistence, and no top-level stream in the lock. | `slt_core/commands/lock_create_test.go` |
| RSLC5 — supporting comments/changelog | complete | 2026-12-01 | Updated the stale engine-option comment and added the explicitly approved changelog entry. Existing design notes were already aligned; no feature-index row was needed. | `slt_engines/engines_api/api.go`, `slt_core/commands/change_log.txt` |
| RSLC6 — focused/full/manual verification | focused complete; CI/manual pending | 2026-12-01 | Core command and release-stream engine package tests pass. Owner clarified that `build.py --test` is CI/CD-only; owner-driven manual install remains deferred. | |
| RSLC7 — record completion | complete | 2026-12-01 | Plan steps and implementation log now record the completed implementation, focused coverage, and deferred CI/manual checks. | `slt_cli/docs/dev/features/lock/lock-dev.md` |

RSLC2 verification performed:

- IDE diagnostics for `slt_core/commands/lock_create.go`: no errors.
- `git diff --check -- projects/slt_core/commands/lock_create.go`: passed.
- Unit tests were intentionally not added or run in this step; they remain RSLC4 work.

RSLC3 audit performed:

- `resolveLockCreate(...)` passes `inputs.manifest` and `inputs.engineOpts` into the existing dependency graph.
- `getDepsByEngine(...)` forwards them as `EngineParams.Manifest` and `EngineParams.EngineOps`.
- `apack_engine.GetDependencies(...)` already consumes `relstream`, applies the existing stream-aware / `escape=true` rules while building Conan refs, and strips the global option before the Conan CLI call.
- `getDepsByEngine(...)` preserves each returned dependency `Reference`; `recipePackageFromResolvedDependency(...)` retains Conan refs and clears only Archive refs.
- `buildLockRecipe(...)` does not copy `ReleaseStream`; `SaveLockFile(...)` preserves Conan refs while enforcing the existing lock shape.
- No production source changes were necessary for RSLC3.
- Unit tests and runtime verification were intentionally deferred to RSLC4 / RSLC6.

RSLC4–RSLC6 implementation and verification:

- Added `TestLockCreateReleaseStreamHandoff` as a table-driven test at the end of `slt_core/commands/lock_create_test.go`.
- `go test ./slt_core/commands/...` — passed.
- `go test ./slt_engines/engines_manager/... ./slt_libs/engine_data/...` — passed, including existing release-stream / `escape=true` coverage.
- IDE diagnostics for edited files — no errors.
- `git diff --check` — passed (Git reported only the repository's expected Windows line-ending warning for the Go test file).
- A local `build.py --test` attempt encountered mixed Go 1.26 / 1.25.7 toolchain artifacts; the owner clarified that this runner is CI/CD-only, so the local process was stopped and no local full-suite result is required.
- Manual `slt install` acceptance remains owner-driven because it installs packages and changes local installation state.
- `slt lock update` release-stream awareness is implemented as the separate RSLU enhancement below.

### Release-stream-aware `slt lock update` implementation log

| Step | Status | Date | Notes | Files |
|---|---|---|---|---|
| RSLU1 — behavior contract | complete | 2026-12-01 | Defined recipe-only stream handoff for normal update, missing-lock creation, and dry-run; retained existing stream-aware/non-stream-aware/escape rules; required exact-reference dry-run comparison and full-ref display for same-version changes. | `slt_cli/docs/dev/reqs.md`, `slt_cli/docs/dev/features/lock/lock-dev.md`, `slt_cli/docs/dev/release-stream-dev.md` |
| RSLU2 — Core handoff | complete (source only) | 2026-12-01 | `prepareLockUpdateInputs(...)` now calls the existing `setReleaseStreamInEngineOptions(...)` helper after recipe/remotes preparation. No new stream-resolution logic was added. Unit tests remain RSLU5 work. | `slt_core/commands/lock_update.go` |
| RSLU3 — reuse existing resolution/write paths | complete (audit only) | 2026-12-01 | Verified normal update, missing-lock creation, and dry-run candidate resolution reuse the shared lock-create pipeline. Prepared engine options and manifest reach the engine; exact Conan refs reach the candidate lock; normal mode writes schema v2 without top-level `release-stream`. No production source changes were required. | |
| RSLU4 — complete-reference dry-run diff | complete (source only) | 2026-12-01 | `slt lock update --dry-run` now uses a reference-aware wrapper around the shared diff builder. Same-version ref changes use complete old/new refs; `slt update --dry-run` retains its existing version-oriented behavior. | `slt_core/commands/lock_update.go` |
| RSLU5 — focused Core tests | complete | 2026-12-01 | Added table-driven release-stream handoff and complete-reference coverage, updated obsolete expectations, and verified the separate recipe-update dry-run behavior remains unchanged. | `slt_core/commands/lock_update_test.go` |
| RSLU6 — supporting docs/changelog | complete | 2026-12-01 | Design documents are aligned and the explicitly approved changelog line was added. | `slt_cli/docs/dev/reqs.md`, `slt_cli/docs/dev/features/lock/lock-dev.md`, `slt_cli/docs/dev/release-stream-dev.md`, `slt_core/commands/change_log.txt` |
| RSLU7 — focused/manual verification | focused + lock-update manual complete; install pending | 2026-12-01 | Focused and full Core command package tests pass. Manual missing-lock creation, unchanged dry-run, channel-only diff, dry-run no-write, normal channel repair, and clean follow-up dry-run pass. Local `build.py --test` remains excluded; optional install acceptance was not run. | |
| RSLU8 — record completion | complete | 2026-12-01 | Source scope correction, tests, verification, changelog approval, completed lock-update manual checks, and optional pending install acceptance are recorded. | `slt_cli/docs/dev/features/lock/lock-dev.md` |

RSLU2 verification performed:

- Confirmed normal update, missing-lock creation, and dry-run all consume the same prepared `lockCreateInputs.engineOpts`.
- IDE diagnostics for `slt_core/commands/lock_update.go`: no errors.
- `git diff --check` for the source and development log: passed.
- Unit tests were intentionally not added or run in this source-only step; they remain RSLU5 work.

RSLU3 audit performed:

- `LockUpdate(...)` always calls `resolveLockCreate(&inputs.lockCreateInputs)` after the shared update preparation, whether the target lock exists or the command is in dry-run mode.
- `resolveLockCreate(...)` passes the prepared generic manifest, recipe packages, recipe, and `engineOpts` into the existing cross-boundary dependency graph.
- `getDepsByEngine(...)` forwards those values as `EngineParams.Manifest`, `RecipePkgs`, and `EngineOps`.
- `apack_engine.GetDependencies(...)` consumes `relstream`, applies the established per-package stream-aware / non-stream-aware / `escape=true` behavior, and removes the global option before invoking Conan.
- Returned dependency references pass through `getDepsByEngine(...)`, `recipePackageFromResolvedDependency(...)`, and `buildLockRecipe(...)`; only Archive refs are cleared.
- Normal mode calls `writeResolvedLock(...)`, which writes schema version 2 through `SaveLockFile(...)`; `buildLockRecipe(...)` does not copy top-level `ReleaseStream`.
- Dry-run uses the same resolved candidate packages and exits through diff formatting before the write path.
- No production source changes were required for RSLU3. Complete-reference dry-run comparison remains RSLU4, and tests remain RSLU5.

RSLU4 implementation and verification:

- `lockPackagesAreUnchanged(...)` now requires matching package id, version, and exact `Reference`.
- `lockPackageChangeValues(...)` keeps existing version-oriented values for version changes.
- When versions match but references differ, dry-run uses the complete reference on each side; a missing reference falls back to that side's version.
- Exact reference comparison includes any encoded user, channel/release stream, revision, and flags without parsing or normalizing them.
- Added/removed package output and the existing human/JSON schemas are unchanged.
- IDE diagnostics for `slt_core/commands/lock_update.go`: no errors.
- `gofmt` and `git diff --check` passed.
- Unit tests were intentionally not added or run in this source-only step; they remain RSLU5 work.

RSLU5 progress and discovered blocker:

- Updated obsolete lock-update expectations so same-version Conan reference changes are reported as changes.
- Appended table-driven coverage for normal update, missing-lock creation, dry-run, stream omission, channel changes, revision changes, flag changes, missing-ref display fallback, version changes, and package-type-only differences.
- Focused RSLU5 tests pass.
- Full `go test ./slt_core/commands/... -count=1` fails because `buildLockUpdateDiff(...)` is shared with `slt update --dry-run`; its installed-package baseline can have a different revision from the resolved candidate while representing the same installed version.
- Required correction: keep the complete-reference comparison for `slt lock update --dry-run`, while preserving the existing version-oriented comparison for `slt update --dry-run`.
- No production source correction was made during this test-only step.

RSLU4 correction and RSLU5–RSLU8 completion:

- Added `buildLockUpdateReferenceDiff(...)` as the lock-update-only reference-aware entry point.
- Preserved `buildLockUpdateDiff(...)` as the existing version-oriented entry point used by `slt update --dry-run`.
- `LockUpdate(...)` uses the reference-aware entry point only for its own `--dry-run` result.
- Release-stream handoff coverage includes normal existing-lock update, missing-lock creation, dry-run, and stream omission.
- Complete-reference coverage includes channel, revision, flags, missing-ref display fallback, version changes, and package-type-only differences.
- Focused regression selection passed, including `TestBuildUpdateDryRunBaselineResolvedAlreadyInstalled`.
- `go test ./slt_core/commands/... -count=1` — passed.
- `gofmt`, IDE diagnostics, and `git diff --check` — passed.
- No engine code changed; existing engine stream-aware / non-stream-aware / `escape=true` coverage remains the boundary coverage.
- Local `build.py --test` was not run per owner direction.
- Owner-driven manual update/install validation remains pending.
- Added the explicitly approved changelog line: `Enhance slt lock update with release-stream-aware resolution and full-reference dry-run changes`.

RSLU7 manual validation:

- Used `C:\Egor\temp\MCUDT-40350\pkg.slt` with isolated target `pkg.manual.lock`.
- Missing-lock update created a schema-v2 lock with stream-aware Conan refs on `@silabs/2026-12` and no top-level `release-stream`.
- Immediate dry-run reported `Package Changes: none`.
- Changed only the `bluetooth_le` channel in the test lock from `2026-12` to `manual-test`, preserving version and revision.
- Dry-run reported the complete old/new refs and proposed `manual-test` → `2026-12`.
- Binary file comparison confirmed dry-run left the lock unchanged.
- Normal update restored the exact `@silabs/2026-12` ref.
- Final dry-run reported `Package Changes: none`.
- Optional `slt install -f <recipe>` acceptance was not run because it changes local installation state.
