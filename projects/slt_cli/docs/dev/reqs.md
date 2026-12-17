# Release-stream install flow (no sibling .lock)

## When this flow runs

- `slt install [-f recipe]` (or `<cwd>/pkg.slt`)
- No sibling `.lock` next to the recipe
- Recipe `version >= 1` and non-empty `release-stream`

## What happens

1. **Read and validate the recipe.**
   - If the recipe has `release-stream` but recipe version is less than 1 → fail (`release-stream` requires recipe version `>= 1`).
   - If recipe version `>= 1` and `release-stream` is present but empty → fail.
   - Recipe dependencies are what get resolved and installed.

2. **Release-stream handoff**:
   - Use that stream for Conan resolution (set `relstream` / per-package channel overwrite).
   - Inform the user: `Using release-stream: <stream>`.
   - For each Conan dependency:
     - `escape=true` → keep the dependency’s own channel (do not apply the stream).
     - package is release-stream-aware in the manifest → overwrite channel with the recipe’s `release-stream` (so an explicit channel like `"2025-12"` in the recipe does not win).
       - **release-stream-aware:** the package id has at least one version row in the generic manifest whose `sltPropertyMap.releaseStream` (or equivalent) is set/non-empty.
     - otherwise → leave the dependency channel as written in the recipe.

3. **Remotes** come from the recipe (not from a lock).

4. **Resolve and install** the package set from the recipe + generic manifest.

5. **After a successful install:**
   - Write sibling `pkg.lock` (normal lock write; the lock does not store `release-stream`).
   - Generate `.slconf` as usual.
   - On failure: do not create/overwrite the lock.

## Note

If a sibling `.lock` with schema version `>= 2` exists, this flow does not run — see **SLT lock-install flow** below.

---

# SLT lock-install flow

## When this flow runs

- `slt install [-f recipe]` (or `<cwd>/pkg.slt`)
- A sibling `.lock` exists next to the recipe
- Lock schema version is `>= 2`
- Archive + Conan only
- Covers **both**:
  - recipe **with** non-empty `release-stream`
  - recipe **without** `release-stream` (omitted)

## If there is no sibling lock, or lock version is `< 2` (missing / 0 / 1)

- This flow does not run — normal recipe install (see release-stream no-lock flow above when stream is set)
- Success overwrites `pkg.lock`; failure leaves the existing lock alone
- If a normal install keeps a newer single-version Archive package, lock the retained version and its dependencies. Example: recipe `zap/1.2.3`, installed `zap/3.4.5` → keep and lock `3.4.5`; do not combine that pin with the `1.2.3` subpackage list.

## This flow (version >= 2)

1. **Read the recipe and the sibling lock.**  
   Recipe packages are the roots (what the project asked for).  
   Every Conan package in the lock is sent to `conan_engine` as a dependency (the full lock Conan set — not only packages that also appear in the recipe).  
   Archive packages in the lock become the lock-manifest (step 3).

2. **Check the lock.**  
   Every Conan package must have a ref (any non-empty text; no format check).  
   If the lock has any Conan package, it must also list Conan remotes.  
   Fail the install if either check fails.

3. **Build a lock-manifest from archive packages in the lock.**  
   Look up each lock archive id/version in the generic manifest.  
   Missing package → fail the whole install.  
   After this, archive resolve/install uses only that lock-manifest (no remotes).

4. **Release-stream (optional — only if recipe `release-stream` is non-empty).**
   - Apply the same channel handoff as the no-lock release-stream install:
     - set `relstream` / per-package channel overwrite for stream-aware recipe roots
       (**release-stream-aware:** package id has at least one manifest version with `releaseStream` set/non-empty)
     - `escape=true` → no channel overwrite for that package
     - inform the user: `Using release-stream: <stream>`
   - Versions and revisions still come from lock-pinned refs (not re-resolved as if there were no lock).
   - Do **not** print `Ignoring release-stream`.
   - If recipe stream disagrees with channels already baked into the lock, resolve/install may fail; user should run `slt update` or `slt pkg upgrade`.
   - If the recipe has **no** `release-stream`: skip this step (no `Using release-stream` message; no channel overwrite from stream).

5. **Tell the user the lock is in use** (human mode: `Using lock file: <path>`).

6. **Resolve dependencies.**
   - Archive: search the lock-manifest for the requested version first. On a version miss for a **direct recipe requirement**, use the sole pin for that ID if it is a single-version Archive package and the generic manifest contains an Archive version satisfying the recipe requirement. For exact versions, both the requested and pinned versions must therefore exist in the generic manifest. The pin may be older or newer. Resolve its dependencies normally. Missing, unavailable, or ambiguous pins fail; transitive requirements and multi-version packages get no exception.
   - Conan: recipe packages as usual (with stream channel on stream-aware roots when step 4 applied), plus every lock Conan ref as extra deps.
   - Conan remotes come from the lock, not the recipe.

7. **Install the resolved set** (same lock-manifest and lock remotes).

8. **Do not change `pkg.lock`** — not on success, not on failure.  
   Still generate `.slconf` as usual.

---

# SLT update flow

## When this flow runs

- `slt update [-f recipe] [--dry-run]` (or `slt update` when `<cwd>/pkg.slt` exists)
- Recipe path only — **not** `slt update <package-id>`, `--all`, `--list`, `--path`, or `--self`
- Does **not** accept a `.lock` file as `-f`
- Recipe `version >= 1` required (missing or `0` → fail before lint or lock backup)

## What happens

1. **Read and validate the recipe (early gates).**
   - `version` missing or `< 1` → fail immediately.
   - `release-stream` key **present** but empty / whitespace → fail (`--force` does not bypass).
   - The recipe file is **not** edited (no recipe `.slt.bak`).

2. **Lint the recipe** (`PkgLint`, all checks).
   - Without `--force`: lint errors → stop; sibling lock **untouched**.
   - With `--force`: findings become warnings; update continues.

3. **`release-stream` handling (recipe only; never from manifest; not written to lock).**
   - Non-empty `release-stream` → set `relstream` for the subsequent install (Conan channel overwrite on stream-aware deps; `escape=true` skips overwrite).
   - Omitted `release-stream` → lint finding; without `--force` stop (lock untouched); with `--force` warn and install **without** `relstream`.

4. **Sibling lock backup** (when `<recipe>.lock` exists next to the recipe).
   - Remove stale `<recipe>.lock.bak` if present.
   - Rename lock → `<recipe>.lock.bak`.
   - No sibling lock → skip backup.
   - Lint failure (step 2) → lock never moved.

5. **Resolve and install** (no-lock install path — sibling lock is aside).
   - Remotes from the recipe; resolve from recipe + generic manifest.
   - When `relstream` is set: inform the user `Using release-stream: <stream>`.
   - Same release-stream / escape / stream-aware rules as the no-lock install flow.

6. **After install:**
   - **Success** → write a new sibling `pkg.lock` (lock does not store `release-stream`), generate `.slconf`, delete `.lock.bak`.
   - **Failure or cancel** → restore lock from `.lock.bak` (drop any partial new lock first); recipe unchanged.

## `--dry-run`

- `slt update --dry-run [-f recipe]` is available: same early gates and lint/`--force` as a normal update, resolves the latest dependency graph, and prints a change preview.
- Does **not** back up, rename, or restore the sibling lock; does **not** install packages or write files.

## Note

- Update **does not** use the sibling lock-install path — it moves the lock aside first, then regenerates it on success. Contrast with **SLT lock-install flow** (install keeps the lock read-only).
- `slt pkg add`, `slt pkg remove`, and the install phase of `slt pkg upgrade` reuse this post-lint path (lint → lock `.bak` → install).

---

# SLT pkg upgrade flow

## When this flow runs

- `slt pkg upgrade [-f recipe] [--release-stream=<stream>]` (or `<cwd>/pkg.slt`)
- Recipe `version >= 1` and non-empty `release-stream`
- Target stream: `--release-stream=<stream>` or, when omitted, **latest** stream found in the generic manifest (`sltPropertyMap.releaseStream` on any package row)

## What happens

1. **Read and validate the recipe.**
   - Early gates: `version >= 1`; present-but-empty `release-stream` → fail.
   - Omitted / unset `release-stream` → fail (`release-stream is not set in recipe`).

2. **Resolve target release stream from the manifest.**
   - Scan all synced manifest sources; collect distinct non-empty `releaseStream` values.
   - Zero streams → fail (`no release streams found in manifest`).
   - `--release-stream` omitted → pick **latest** by SLT version ordering (not lexicographic string sort).
   - `--release-stream X` → `X` must appear in the collected set; else fail.

3. **Update recipe `release-stream` when target differs from current.**
   - Example: `release-stream = "2027-06"` → `release-stream = "2026-12"` when upgrading onto `2026-12`.

4. **Rewrite dependency versions in the recipe** 
   For **each** `[dependency]` entry (`RecipePackage` row; array entries evaluated independently):
   | Condition | Recipe change |
   |-----------|----------------|
   | `escape = true` | **Skip** — leave the row unchanged (version, channel, ref, etc.). |
   | Package id **not** in manifest | **Skip** rewrite; emit warning (`package "<id>" not found in manifest`). |
   | Id in manifest but **not** release-stream-aware | **Skip** — leave version as written. |
   | **Release-stream-aware** (id has ≥1 manifest row with non-empty `releaseStream`) | Set **`version = "~"` only**. |

   **Release-stream-aware:** same rule as install — package id has at least one version row in the generic manifest whose `sltPropertyMap.releaseStream` is set/non-empty.

   **Not modified by upgrade:** `channel`, `user`, `ref`, `escape`, `installer`, or any other fields — **version only**.

   **When rewrites run:**
   - Target stream **differs** from recipe stream → set stream + rewrite eligible deps to `~`.
   - Already on target stream but some stream-aware deps are **not** yet `~` → still rewrite those to `~` (refresh-to-`~`).
   - Dep already `version = "~"` → no change for that row.

   **Examples** (target `2026-12`; recipe stream was `2025-12`):

   ```toml
   # Before → after (stream-aware Conan deps)
   aiml = { version = ">=3.1.0 <3.2.0", installer = "conan", prerelease = true }
   → aiml = { version = "~", installer = "conan", prerelease = true }

   simplicity-sdk = "~2026" → simplicity-sdk = "~"

   aiml = { channel = "2025-12", version = "1.2" }
   → aiml = { channel = "2025-12", version = "~" }   # channel untouched; lint may warn if channel duplicates stream

   # Unchanged
   matter = { version = "~", installer = "conan" }     # already ~
   zap = "2025.12"                                     # not stream-aware in manifest
   gcc-arm-eabi = { version = "1.2.3", escape = true } # escape skips rewrite
   ```

5. **Save the recipe** when stream changed and/or at least one dep version would change (or refresh-to-`~` applies).  
   No recipe `.slt.bak` in v1 — saved edits remain if a later step fails.

6. **Lint, then install** — same post-edit path as `slt update` (sibling lock `.bak` when present, resolve/install under the target stream, regenerate lock on success). Inlined in `PkgUpgrade`; not a separate CLI invocation.

7. **Human messaging (non-`--json`):**
   - Stream unchanged: `<target> is already set in recipe` (lint + install still run).
   - Stream would change but no dep versions would change: `release-stream would change to <target>; no dependency versions changed`.
   - Stream actually changed: `release-stream is set to <target>` before install output.

---

# Edge cases

*(Section updated incrementally.)*

## Direct lock install (schema `>= 2`)

- `slt install -f pkg.lock` when the lock schema version is `>= 2` → **rejected** (direct lock install not allowed).
-- Error: `direct install of lock file is not allowed: <path>`.
- If version is 0,1 or absent: direct lock install will work

---

# SLT lock create flow

## When this flow runs

- `slt lock create [-f recipe] [--output lockfile] [--offline] [--json]`
- If `-f` is omitted, use `<cwd>/pkg.slt`
- If `--output` is omitted, write the sibling lock (`pkg.slt` → `pkg.lock`)
- The recipe may contain a non-empty `release-stream` or may omit it
- This command resolves dependencies and writes a lock; it does **not** install packages

## What happens

1. **Resolve and validate paths.**
   - Normalize the input recipe path.
   - Derive the sibling `.lock` path unless `--output` supplies an explicit target.
   - Missing recipe → fail without creating a lock.

2. **Read the generic manifest and parse the recipe.**
   - Apply the existing recipe validation rules.
   - If the recipe has `release-stream` but recipe version is less than 1 → fail (`release-stream` requires recipe version `>= 1`).
   - If recipe version `>= 1` and `release-stream` is present but empty / whitespace → fail.
   - Recipe dependencies are the roots for full dependency-graph resolution.

3. **Prepare dependency-resolution options.**
   - Remotes come from the recipe; when required remotes are absent, use the existing lock-generation remote discovery behavior.
   - `--offline` restricts resolution to the local cache and disables update/check-update engine options.
   - If recipe `release-stream` is non-empty, set `relstream` for dependency resolution.
   - If `release-stream` is omitted, do not set `relstream`; preserve the pre–release-stream lock-create behavior.
   - Do not print `Using release-stream`; keep existing lock-create command output unchanged.

4. **Resolve the complete dependency graph without installing.**
   - Reuse the normal cross-boundary dependency-resolution flow.
   - For each Conan dependency when `relstream` is set:
     - `escape=true` → do not apply the recipe stream;
     - package is release-stream-aware in the generic manifest → overwrite its Conan channel with the recipe stream;
     - package is not release-stream-aware → leave its channel unchanged.
   - **Release-stream-aware:** the package id has at least one version row in the generic manifest whose `sltPropertyMap.releaseStream` (or equivalent) is set/non-empty.
   - Archive and other non-Conan dependencies are not constrained by release stream.

5. **Build a schema-v2 lock from the resolved graph.**
   - Include every resolved dependency required by the recipe.
   - Store exact resolved Conan refs, including `@user/<stream>` for stream-aware packages and their resolved revisions.
   - Store Archive package id/version data; do not persist Archive refs.
   - Preserve lock remotes according to existing lock-generation rules.
   - Backfill missing package `type` values using the existing package-types asset.
   - Do **not** copy recipe `[settings]` / `[*.settings]` sections into the lock.
   - Do **not** store top-level `release-stream` in the lock. The recipe remains the source of the selected stream; the lock carries stream identity in its resolved Conan refs.

6. **Write the lock.**
   - Write schema `version = 2`.
   - Completely replace an existing target lock; do not merge with it.
   - Dependency-resolution failure or cancellation before writing → do not create or replace the target lock.
   - Do not modify the recipe, `local.json`, installed packages, shortcuts, or `.slconf`.

7. **Report the result.**
   - Human mode: `Lock file created: <path>`.
   - JSON mode: `{ "lock": "<path>" }`.

## Note

- A lock created from a release-stream recipe must contain stream-qualified Conan pins so a later `slt install -f <recipe>` with that sibling lock can match its stream-qualified consumer requirements.
- This section covers `slt lock create` only. The corresponding update behavior is defined in the next section.

---

# SLT lock update flow

## When this flow runs

- `slt lock update [-f recipe] [--lockfile lockfile] [--dry-run] [--json]`
- If `-f` is omitted, use `<cwd>/pkg.slt`
- If `--lockfile` is omitted, use the sibling lock (`pkg.slt` → `pkg.lock`)
- The recipe may contain a non-empty `release-stream` or may omit it
- Normal mode resolves dependencies and writes a complete replacement lock
- `--dry-run` resolves the same candidate lock and reports what normal mode would change, without writing

## What happens

1. **Resolve and validate paths.**
   - Normalize the input recipe path.
   - Derive the sibling `.lock` path unless `--lockfile` supplies an explicit target.
   - Missing recipe → fail.
   - Normal mode: a missing target lock is allowed and produces a new lock.
   - Dry-run mode: the target lock must already exist because it is the comparison baseline.

2. **Read the generic manifest and parse the recipe.**
   - Apply the existing recipe validation rules.
   - If the recipe has `release-stream` but recipe version is less than 1 → fail (`release-stream` requires recipe version `>= 1`).
   - If recipe version `>= 1` and `release-stream` is present but empty / whitespace → fail.
   - Recipe dependencies are the roots for full dependency-graph resolution; the existing lock is not a resolution input.

3. **Prepare dependency-resolution options.**
   - Remotes come from the recipe; when required remotes are absent, use the existing lock-generation remote discovery behavior.
   - If recipe `release-stream` is non-empty, set `relstream` for dependency resolution.
   - If `release-stream` is omitted, do not set `relstream`; preserve the pre–release-stream lock-update behavior.
   - Do not print `Using release-stream`; keep existing lock-update output unchanged.
   - `slt lock update` does not add `--offline` as part of this enhancement.

4. **Resolve the complete candidate dependency graph without installing.**
   - Reuse the same cross-boundary dependency-resolution flow as `slt lock create`.
   - For each Conan dependency when `relstream` is set:
     - `escape=true` → do not apply the recipe stream;
     - package is release-stream-aware in the generic manifest → overwrite its Conan channel with the recipe stream;
     - package is not release-stream-aware → leave its channel unchanged.
   - **Release-stream-aware:** the package id has at least one version row in the generic manifest whose `sltPropertyMap.releaseStream` (or equivalent) is set/non-empty.
   - Archive and other non-Conan dependencies are not constrained by release stream.

5. **Build the schema-v2 candidate lock.**
   - Include every resolved dependency required by the recipe.
   - Store exact resolved Conan refs, including `@user/<stream>`, revisions, and flags.
   - Store Archive package id/version data; do not persist Archive refs.
   - Preserve lock remotes and package-type backfill according to existing lock-generation rules.
   - Do **not** copy recipe `[settings]` / `[*.settings]` sections into the lock.
   - Do **not** store top-level `release-stream` in the lock. The recipe remains the source of the selected stream; the lock carries stream identity in its resolved Conan refs.

6. **Normal mode: replace the lock.**
   - Write schema `version = 2`.
   - Completely replace the target lock; do not merge with it.
   - If the target did not exist, create it using the same candidate-lock path.
   - Dependency-resolution failure or cancellation before writing → do not create or replace the target lock.
   - Do not modify the recipe, `local.json`, installed packages, shortcuts, or `.slconf`.

7. **Dry-run mode: compare without writing.**
   - Compare the on-disk lock against the complete candidate lock that normal update would write.
   - Compare package id, version, and exact full reference.
   - A same-version reference difference is a change, including a different user, release-stream channel, revision, or flags.
   - If versions differ, keep the existing version-oriented `from` / `to` values.
   - If versions are equal but refs differ, put the complete old/new refs in `from` / `to`; when one side has no ref, use that side's version as the display fallback.
   - Keep added/removed package presentation and the existing human/JSON structure unchanged.
   - Leave the target lock byte-for-byte unchanged and perform no install side effects.

8. **Report the result.**
   - Normal human mode: `Lock file updated: <path>` when replacing an existing lock, or `Lock file created: <path>` when the target was missing.
   - Normal JSON mode: `{ "lock": "<path>" }`.
   - Dry-run human mode: retain the existing `Package Changes` and `Unchanged Packages` sections.
   - Dry-run JSON mode: retain the existing `packageChanges` and `unchangedPackages` fields.

## Note

- Normal update, missing-lock creation, and dry-run candidate resolution must use the same release-stream-aware dependency-resolution path.
- `slt lock update` resolves from the recipe without installing. If `slt install -f pkg.slt` retained and locked `zap/3.4.5` for a recipe requesting `1.2.3`, `slt lock update -f pkg.slt` can write `1.2.3` instead. The installed ZAP stays at `3.4.5`; a clean machine using the updated lock installs `1.2.3`. This difference is intentional.
- Dry-run is an exact preview: if normal `slt lock update` would change only a Conan channel while keeping the package version, dry-run must show that full-reference change.

