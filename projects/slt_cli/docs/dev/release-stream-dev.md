# SLT Release Stream Development Plan

General rule: update the implementation details section after each step completion.

**Placement rule:** the **Manual test use cases** section must always remain the **last section** of this document (easy to find). When appending new content, insert it above that section — do not bury the test list.

## 1. Spec

### Goal and scope

This document is the working development plan for SLT **release streams**.

Release streams keep dependency resolution inside a selected stream (for example `2026-12`, `2027-06`) so the local cache and installs do not accidentally mix packages from different streams.

**Prerequisite / related work:** Release Streams builds on the SLT lockfile feature set. Lockfile use cases, lock creation, install/update flows with sibling `.lock` files, and related decisions are documented in [lock-dev.md](features/lock/lock-dev.md). Prefer that document for lockfile behavior; this plan covers stream-specific commands and constraints on top of lockfiles.

**Ownership / implementation boundary (this plan):**

- **In scope:** SLT Core (and the SLT CLI that calls into Core) — recipe/`pkg.slt` handling (`release-stream`, lint, add/remove/upgrade/update orchestration), passing release-stream context into the engine layer on **recipe installs that use the stream** (update / pkg add|remove|upgrade / plain `slt install -f *.slt`, including sibling lock v2+ for **channel** handoff), and the implemented handoff for `slt lock create` / `slt lock update` plus complete-reference comparison for lock-update dry-run.
- **Engine handoff:** When recipe `version >= 1` and `release-stream` is non-empty, Core sets `EngineOps.relstream`. `apack_engine.GetDependencies` applies **per-package** channel overwrite from that value, then **strips** global `relstream` before the Conan CLI (refs carry the channel). How Conan applies channels / remotes / resolution is **out of scope** (Conan engine owner).
- **`slt install` + release-stream:**
  - **No sibling lock** (or lock schema `< 2` ignored path): set `relstream` when stream non-empty; print `Using release-stream: <stream>` (human mode). Versions resolve from the recipe + generic manifest.
  - **Sibling lock v2+** (`installRecipeWithSiblingLockV2`): still use lock-pinned refs / lock-manifest / lock remotes for **what** is installed (versions/revisions). **Also** set `relstream` when recipe stream is non-empty so stream-aware recipe **roots** get the same per-pkg channel overwrite as no-lock install (needed so Conan consumer requires match lock pins that include `@user/channel`). Print `Using release-stream: <stream>` and `Using lock file: <path>` (human mode). Do **not** print `Ignoring release-stream`.
  - Recipe `version` 0 / missing **without** `release-stream` keeps the **legacy install** flow.
  - `release-stream` key present with `version < 1` → parse error (see early gates).
- **`slt lock create` + release-stream (implemented):** set `relstream` when the input recipe stream is non-empty so stream-aware Conan dependencies resolve to refs containing the selected channel. Persist those resolved refs in the lock, but do **not** persist the top-level `release-stream` property. Keep existing lock-create output unchanged.
- **`slt lock update` + release-stream (implemented):** use the same `relstream` handoff for normal update, missing-lock creation, and dry-run candidate resolution. Normal mode persists exact stream-qualified refs without a top-level stream property. Lock-update dry-run compares exact refs as well as versions and displays complete old/new refs when only user, channel, revision, or flags change; the separate `slt update --dry-run` comparison remains version-oriented.
- **Update vs install-lock:** these features **do not meet** on the lock *file* (update backs up the sibling lock before install). Stream handoff itself **does** apply on sibling lock-install v2 for channel (see above).
- **Engine scope:** release streams are a **Conan-only** feature. Archive and other engines are unchanged for stream constraints.
- **Out of scope for Core/CLI plan:** implementing changes inside `conan_engine` / Conan executable upgrades (other owner). Escape **profile** behavior for `dependencies` is **specified** in § Escape the release stream for that owner.
- **Backward compatibility:** `slt install` must keep supporting recipes **without** `release-stream` and with `version` 0 / missing using today’s (pre–release-stream) flow. `slt update` requires recipe `version >= 1`.

### Example `pkg.slt`

```toml
version = 1

release-stream = "2026-12"

[dependency]
matter = "~"
```

Recipe/lock schema `version` is an **integer** in the model (`metadata.Recipe.Version int`), matching TOML `version = 1` (quoted `version = "1"` is still accepted when reading). Missing `version` parses as `0`.

### Release mechanics with Conan Channels

Source: `C:\Egor\temp\Release mechanics with Conan Channels.md` (background / mechanics — not the command requirements).

**Problem:** Conan resolves versions from user and recipe ranges. That works with a single stream. With multiple active streams (e.g. `2026-12`, `2027-06`), the same range can match packages from more than one stream. Separating streams by **remote alone** is not enough: Conan prefers packages already in the **local cache**, so a developer with another stream installed can get a mixed graph that Conan considers valid but Silicon Labs has not validated as a release stream. SLT must constrain resolution to one stream.

**Proposal:** use Conan **channels** as stream membership. A package reference is:

```text
name/version@user/channel
```

Effects:

- Accidental mixing of streams is prevented.
- Multiple streams can coexist in the local cache (channel is part of package identity).
- Normal version-range resolution continues **within** a stream.

**Channel meaning (important):** channel is **release-stream membership**, not package quality/maturity/lifecycle. A package does **not** move from e.g. `testing` → `stable`. A build for `2026-12` is a different package from one for `2027-06` even from the same source revision. Internally streams may be spoken of as `<year>.<month>`; Conan channels avoid `.`, so names are **`<year>-<month>`** (e.g. `2026-12`).

**Remotes vs channels:**

| Role | Meaning |
|------|---------|
| Remotes | **Where** packages are downloaded from (GA, testing, product-specific, …). |
| Channels | **Which release stream** those packages belong to. |

Example remotes (engine inventory; not Core-owned): `conan.silabs.net` (GA, partitioned by channel), `testing.silabs.net` (dev/future streams), product remotes similarly partitioned.

**Local cache coexistence (illustration):**

```text
bluetooth/1.0.0@silabs/2026-12
bluetooth/1.0.1@silabs/2027-06
platform/1.0.0@silabs/2026-12
platform/1.0.1@silabs/2027-06
```

**User workflow (this plan):** the recipe selects the stream with top-level `release-stream` (not by repeating `channel=` on every dep). On `slt update`, Core passes that value to Conan (`relstream`). New versions published into that channel become candidates on update. Customers update the **whole** stream via `slt update` (**R5**). Switching streams means editing `pkg.slt` (**R6**). Individual package updates from a lockfile (e.g. `slt update bluetooth`) are **not** supported (**R4**).

**Testing remote (optional):** customers can point at a testing remote via recipe engine remotes while still resolving inside the selected stream — remotes change *source*, channel/stream still constrains *membership*.

**High-level product constraints (from mechanics doc):**

| ID | Requirement |
|----|-------------|
| R1 | Customers can install untested combinations when explicitly escaping the release stream. |
| R2 | Internal developers can bypass release stream constraints. |
| R3 | Customer escape mechanism is intentionally undocumented. |
| R4 | Individual package updates from a lockfile are not supported. |
| R5 | Customers update an entire release stream. |
| R6 | Switching streams requires editing `pkg.slt`. |

ConanFile recipe-authoring examples and full remote inventory remain with the Conan engine owner. This plan does not implement channel resolution inside Conan.

### Escape the release stream

Source: mechanics doc § “Escape the release stream” (adapted to this plan’s top-level `release-stream`).

Development frequently requires testing unpublished packages or a package from another stream while keeping the rest of the project on the selected release stream.

For example, a developer may validate the latest `rail` from another channel while every other package stays on `2026-12`:

```toml
version = 1
release-stream = "2026-12"

[dependency]
bluetooth = { version = ">=1.0.0 <3.0.0", user = "silabs" }
rail = { version = "1.0.1", user = "silabs", channel = "2027-06", escape = true }
```

Without escape guidance, Conan can end up with both stream-bound and escaped refs for the same package id in the graph (e.g. `rail/…@silabs/2026-12` vs `rail/1.0.1@silabs/2027-06`) and fail resolution.

`escape = true` tells SLT/Conan that this dependency **intentionally leaves** the recipe’s release-stream constraints.

**Core (done):** parse/write `escape`; forward as `|escape` on the SLT ref (same pattern as `force` / `prerelease`). Escaped deps skip package-level lint. Core does **not** pass `--profile` to the engine today (normal `slt install -f` path).

**Wire format example** (after Core / `apack_engine` ref build; channel not overwritten for escaped deps):

```text
rail/1.0.1@silabs/2027-06|escape
```

With `tool-requires` as well: `rail/1.0.1@silabs/2027-06|tool-requires|escape`.

**`conan_engine` `dependencies` (v1 — implemented):** honor `|escape` by temporarily updating the Conan **profile** (not the generated dependencies `.py` recipe). Required behavior:

1. If **no** ref has `|escape` → do not touch any profile (no-op).
2. **Active profile** for this run (same idea as `install`):
   - If `--profile <name>` was passed into `conan_engine dependencies` → that profile under Conan home (e.g. `…/profiles/<name>`).
   - Else → use **`default`** explicitly: pass `--profile default` to Conan (mirror `install`; do **not** omit `--profile` and rely on `core:default_profile`). Active file is `profiles/default` (created by `conan_engine initialize`; users may also edit it).
   - No special OS/arch logic for escape: only the active profile above matters. (Core does not set `--os`/`--arch` on the normal path.)
3. Backup the active profile file, then surgically add lines under:
   - `[replace_requires]` for normal escaped requires
   - `[replace_tool_requires]` when the escaped ref also has `tool-requires`
   Leave all other profile content unchanged. Create the section if missing.
4. Line form (wildcard LHS is required):

```text
[replace_requires]
rail/*@*/*: rail/1.0.1@silabs/2027-06

[replace_tool_requires]
cmake/*@*/*: cmake/3.24.2@silabs/stable
```

   RHS = the escaped package ref **without** `|escape` / other SLT flags (same string that goes into `self.requires(...)` after `VersionConversion` / latest resolve for bare `~`). Emit even when the recipe has **no** `release-stream`.
5. **Duplicates (v1):** skip adding a line only when the **entire line** already exists exactly. Same LHS with a different RHS may result in two lines — acceptable for v1.
6. Do **not** put `|escape` into the generated dependencies `.py` `requires` / `tool_requires` strings (strip the flag like other SLT-only flags).
7. Resolve dependencies as today otherwise (Conan called with the active `--profile`).
8. Always restore the original profile from the pre-run backup (`defer`, including on error/cancel).

**`conan_engine` `install`:** out of scope for v1. After `dependencies`, Core installs already-resolved complete refs (e.g. `aiml/3.0.1@silabs#rev`); those refs no longer carry `|escape`. Revisit install profile patching only if escape+stream install still conflicts in practice.

**Concurrency:** SLT Core already serializes installs; parallel profile races are not a v1 concern.

Assumptions (from mechanics): the replacement package is API-compatible with the package being replaced, and the downstream graph remains compatible.

This workflow is primarily for internal development and advanced customer support (**R1**, **R2**, **R3**); it is not a documented customer path.

**Lint implication (this plan):** a dependency with **`escape = true`** is outside stream lint rules. After installer resolution, **skip package-level lint checks** (check 1 version + check 2 channel) for that package. Recipe-level check 3 (`release-stream` required) is unchanged.

### Commands (source requirements)

Source: `C:\Egor\temp\Release_Stream_Commands.md`.

Each release stream command below is a separate implementation slice. Discrete actions are design-level orchestration notes; Core may implement equivalent behavior without literally shelling out to those commands.

#### 1. `slt update`

```bash
slt update [-f my_pkg.slt] [--force] [--json] [--dry-run]
```

- Updates project dependencies using the latest packages defined in `pkg.slt` and recreates existing lockfiles.
- Requires recipe schema **`version >= 1`**. Recipes with missing / `0` version **fail update immediately**.

Discrete actions (exact recipe-`slt update` behavior; Core orchestration — do not shell out):

```text
# CLI (recipe path — this Spec; not slt update <id> / --all / --self)
#   slt update [-f recipe] [--force] [--json] [--dry-run]
#   recipe: -f or, if no ids/--all/--list/--path/--self, <cwd>/pkg.slt when that file exists
#   missing file → error; .lock path → error
#   --force is long-only (-f is --file)
#   --force / --dry-run cannot combine with package ids, --path, --all, --list, --self
#   global --json; --check-updates forwarded to engine options (same as install)
#   does not edit the recipe (no recipe .bak)
#   R4: whole-recipe stream update only — not slt update bluetooth

# Early gates (before lint / lock backup)
#   read and parse the recipe
#   version missing or < 1 → fail (requires version >= 1)
#   release-stream key present but empty/whitespace → fail
#   --force does not bypass these

# release-stream (recipe only; never from manifest; not written to lock)
#   non-empty "2026-12":
#     after lint, set engine relstream as-is for the subsequent no-lock install
#   omitted:
#     PkgLint finding “release-stream is not set”
#     no --force → fail update (lock untouched)
#     --force → warning, proceed without relstream
#   present empty/whitespace → hard fail at early gates (--force does not bypass)
#   plain slt install (no sibling lock v2): also sets relstream when stream non-empty
#   sibling lock-install v2: also sets relstream when stream non-empty (channel on roots;
#     versions still from lock pins) — see Goal § install
#   handoff is Conan-only; how Conan applies the channel is out of scope

# Without --force (normal update, not dry-run):
#   early gates
#   PkgLint (always; installer resolution + Conan-only checks; lazy manifest only)
#     fail → stop (sibling lock untouched)
#     ok   → continue
#   if sibling <recipe>.lock exists (DeriveLockFilePath: pkg.slt → pkg.lock):
#     remove stale <recipe>.lock.bak, then rename lock → <recipe>.lock.bak
#     missing lock → skip backup
#   set relstream if stream non-empty
#   installRecipe (sibling lock is aside → no-lock install regenerates lock)
#     success → delete .lock.bak
#     fail/cancel → restore lock from .bak (drop any new partial lock first)

# With --force:
#   same early gates
#   PkgLint in warning mode (exit 0) → continue
#   same lock .bak + relstream + install restore/delete rules

# --dry-run:
#   same early gates + lint / --force
#   resolve latest graph (relstream when stream non-empty)
#   compare resolved targets vs local.json (see § Update dry-run baseline)
#   print diff (no install); does NOT backup / rename / restore sibling lock or .bak
```

##### `slt update` requirements

Exact sequence, `--force`, empty-vs-omitted stream, lock `.bak`, and `--dry-run` are in **Discrete actions** above. Extra notes:

1. **Ownership** — Core API `UpdateRecipe` / `UpdateRecipeDryRun` (CLI thin). Shared by CLI and UI/daemon. Do not shell out to `slt pkg lint` / `slt install`.
2. **Update vs sibling-lock install** — These paths do not meet. Update moves the sibling lock aside before install, so install runs without a present sibling lock and can regenerate the lock on success. Sibling-lock v2+ install rules remain install-only ([lock-install-flow.md](features/lock/lock-install-flow.md)).
3. **Engine scope** — Release-stream handoff on update is Conan-only. Core accepts the recipe value and passes `relstream` when required; Conan internals are out of scope.

#### 2. `slt pkg lint`

```bash
slt pkg lint [-f my_pkg.slt] [--checks <ids>] [--force] [--json]
```

Validates `pkg.slt`. By default runs **all** applicable checks; `--checks` limits which rules run. Reports **every** finding from enabled checks (do not fail-fast). Human text or `--json`. Command is **`slt pkg lint`** (not bare `slt lint`).

Discrete actions (exact `slt pkg lint` behavior; Core `PkgLint` — also called from update / pkg add / pkg remove):

```text
# CLI
#   slt pkg lint [-f recipe] [--checks <ids>] [--force] [--json]
#   recipe: -f or <cwd>/pkg.slt; missing → error
#   no package arg; no --escape / --engine
#   does not edit the recipe; no recipe .bak; no lock backup; no install
#   update / pkg add / pkg remove early gates are NOT applied
#     (those fail when version < 1; lint instead skips checks — see Version gate)
#   --checks: optional; which lint rules to run (see Requirements § --checks)
#     omitted or "all" → run every rule (default)
#     "none" → run no rules; exit 0 with lint - OK / empty JSON (no findings, no warnings)
#     comma-separated IDs: release-stream, version, channel (any combination)
#     unknown ID, empty list, or all+none together → error before lint
#     only on slt pkg lint; update / pkg add / pkg remove always run all rules

# Load the recipe
#   empty [dependency] → error "Recipe: no dependencies are defined" (not a lint finding)
#   version >= 1 and release-stream key present but empty/whitespace
#     → error "release-stream is empty" (not a lint finding)
#   set installer must be in config engines (default archive|conan); else recipe is not valid

# Version gate
#   version >= 1 → run checks below
#   version missing or 0 → skip ALL checks, exit 0
#     human: lint - skipped: recipe version is 0 (release-stream lint applies when version >= 1)
#     JSON: { status:"ok", recipe, errors:[], warnings:[] }  (no skipped/message fields;
#       human skip text suppressed under --json)

# Collect ALL findings from ENABLED checks (no fail-fast). Then:
#   no --force → findings are errors, non-zero (lint failed with N error(s))
#   --force    → same findings are warnings, exit 0
#   no findings → exit 0

# Check 3 — release-stream required (recipe-level; package "")
#   TrimSpace(release-stream) == "" → finding: "release-stream is not set"
#   omitted stream is this finding; present-empty never reaches here when version >= 1 (parse error)
#   even with no other package issues

# Installer resolution (once, for Conan-only checks 1–2; not channel source)
#   per package: recipe installer if set
#   else lazy-load manifest only if some dep still lacks installer
#     look up id/version in the generic manifest:
#       empty or "~" → newest; "~1.2" → tilde match; ">" / "<" ranges → comparison match;
#       exact pin → that row; bare numeric MAJOR.MINOR (e.g. "3.0") → ~MAJOR.MINOR band
#     use manifest installerType if set
#   still unknown → assume Conan
#   when every dep already has installer → do not read manifest
#   manifest load failure when needed → hard error
#     (pkg lint: could not read manifest for installer resolution)

# Check 1 — patch-pinned exact version (Conan only, after installer resolution)
#   skip if installer != conan
#   skip if escape=true
#   skip if not exact: empty, "~", prefix "~" / ">" / "<", or contains space (ranges)
#   fail if exact AND the version has a patch (third numeric segment):
#     strip -/+ suffix, then >= 3 dotted parts whose first three are all digits
#     examples fail: 1.2.3, 1.2.3-rc1, 1.2.3.4, 2026.6.1
#     examples skip: ~, ~1.2, ranges, 1.2, 1, empty
#   message: version "<ver>" is pinned to a patch version (use ~ or a range)

# Check 2 — channel duplicates release-stream (Conan only, after installer resolution)
#   skip entire check if release-stream is missing/empty (check 3 covers that)
#   skip if installer != conan
#   skip if escape=true
#   channel value from recipe only (not manifest conanChannel):
#     1. pkg.Reference → parse user/channel from ref
#     2. else pkg.Channel if set
#     missing channel → OK
#   fail if that channel == top-level release-stream
#   different channel → OK
#   message: channel "<ch>" duplicates release-stream "<stream>"

# Output — human
#   skip v0:   lint - skipped: ...
#   success:   lint - OK
#   errors:    Lint errors:  then [check] ... lines
#   warnings:  Lint warnings: (same lines, --force)
#   recipe-level: [release-stream] release-stream is not set in <path>
#   package:      [version] zap: ...   [channel] aiml: ...

# Output — JSON always { status, recipe, errors[], warnings[] }
#   check = release-stream | version | channel
#   package "" for recipe-level
#   skip v0 / success: status ok, both arrays empty
#   errors (no --force): status error, findings in errors
#   --force: status ok, findings in warnings
```

##### `slt pkg lint` requirements

Exact flags, gates, checks, installer resolution, and output shapes are in **Discrete actions** above. Extra notes:

1. **Ownership** — Core API `PkgLint` (CLI thin). Update / pkg add / pkg remove call the same method and forward `--force` (always all checks; no `--checks` on those commands).

2. **Selectable checks (`--checks`)** — one CLI flag on **`slt pkg lint`** only; drives which lint rules run. Check IDs match human/JSON output tags: `release-stream`, `version`, `channel`. Special tokens: `all`, `none`. More rules may be added later using the same ID scheme.

   - **Syntax:** `--checks <ids>` where `<ids>` is comma-separated (e.g. `--checks version,channel`) or the literal tokens `all` / `none`.
   - **Default:** flag omitted → **all** checks (backward compatible). `--checks all` is equivalent.
   - **`none`:** run **no** rules; exit 0 with `lint - OK` (or JSON ok + empty arrays). No findings and no warnings even if the recipe would fail other checks. Does not load the manifest.
   - **Combinations:** any non-empty subset of rule IDs is allowed (e.g. `version` only, `channel` + `release-stream`). Cannot combine `all` with `none`.
   - **Validation:** unknown check name → hard error before lint (list allowed IDs in message). Empty list (`--checks ""`) → hard error.
   - **Scope:** only **enabled** checks run; output lists findings from enabled checks only. Disabled rules produce no findings even if the recipe would violate them.
   - **Internal callers:** `slt update`, `slt pkg add`, and `slt pkg remove` always invoke `PkgLint` with **all** checks; they do not expose `--checks`.
   - **Installer resolution:** lazy manifest load runs only when at least one **enabled** check needs it (`version` or `channel`). `release-stream` alone or `none` does not load the manifest.
   - **Channel vs release-stream:** check 2 (channel) still skips when top-level `release-stream` is missing/empty, even if `release-stream` is not in `--checks` (same as today).
   - **Extensibility:** new rules register a stable ID, add one gated block in Core, and document in this list; `--checks` parser validates against the registry.

   **Examples:**

   ```bash
   slt pkg lint -f pkg.slt                          # all checks (default)
   slt pkg lint -f pkg.slt --checks all             # explicit all
   slt pkg lint -f pkg.slt --checks none            # skip all rules; lint OK
   slt pkg lint -f pkg.slt --checks version,channel # patch-pin + channel only
   slt pkg lint -f pkg.slt --checks release-stream  # stream required only
   ```

**Example recipe** (illustrates several checks on one file — not channel-only):

```toml
version = 1
release-stream = "2026-12"

[dependency]
matter = "~"                                    # OK
zap = "~1.2"                                    # OK
# zap = "1.2.3"                                 # FAIL — check 1 (patch-pinned exact)
# pkg = "1.2.3-rc1"                             # FAIL — check 1 (third numeric segment + prerelease)
# pkg = "1.2.3.4"                               # FAIL — check 1 (four-part / third+ segment)
# simplicity-sdk = "2026.6.1"                   # FAIL — check 1 (patch-pinned exact)
# aiml = { channel = "2026-12" }                # FAIL — check 2 (channel duplicates release-stream)
# aiml = { channel = "2025-12" }                # OK — different channel
```

**Output — human (default):**

Skipped (`version = 0`), exit 0:

```text
lint - skipped: recipe version is 0 (release-stream lint applies when version >= 1)
```

Success (no findings), exit 0:

```text
lint - OK
```

Errors (findings, no `--force`), non-zero exit:

```text
Lint errors:

[release-stream] release-stream is not set in C:/path/to/pkg.slt
[version] zap: version "1.2.3" is pinned to a patch version (use ~ or a range)
[channel] aiml: channel "2026-12" duplicates release-stream "2026-12"
```

Warnings (same findings, with `--force`), exit 0:

```text
Lint warnings:

[release-stream] release-stream is not set in C:/path/to/pkg.slt
[version] zap: version "1.2.3" is pinned to a patch version (use ~ or a range)
[channel] aiml: channel "2026-12" duplicates release-stream "2026-12"
```

**Output — `--json`:**

Success / skipped `version = 0` (exit 0) — identical shape; no `skipped` / `message` fields:

```json
{
  "status": "ok",
  "recipe": "C:/path/to/pkg.slt",
  "errors": [],
  "warnings": []
}
```

Errors (no `--force`, non-zero exit):

```json
{
  "status": "error",
  "recipe": "C:/path/to/pkg.slt",
  "errors": [
    {
      "check": "release-stream",
      "package": "",
      "message": "release-stream is not set"
    },
    {
      "check": "version",
      "package": "zap",
      "message": "version \"1.2.3\" is pinned to a patch version (use ~ or a range)"
    },
    {
      "check": "channel",
      "package": "aiml",
      "message": "channel \"2026-12\" duplicates release-stream \"2026-12\""
    }
  ],
  "warnings": []
}
```

Warnings (`--force`, exit 0):

```json
{
  "status": "ok",
  "recipe": "C:/path/to/pkg.slt",
  "errors": [],
  "warnings": [
    {
      "check": "release-stream",
      "package": "",
      "message": "release-stream is not set"
    },
    {
      "check": "version",
      "package": "zap",
      "message": "version \"1.2.3\" is pinned to a patch version (use ~ or a range)"
    },
    {
      "check": "channel",
      "package": "aiml",
      "message": "channel \"2026-12\" duplicates release-stream \"2026-12\""
    }
  ]
}
```

`check` values: `release-stream` | `version` | `channel`. `package` is empty for recipe-level findings.

#### 3. `slt pkg upgrade`

```bash
slt pkg upgrade [-f my_pkg.slt] [--release-stream=<stream>] [--force] [--json]
```

Moves a recipe onto a target release stream (specified or **latest** from the manifest), rewrites eligible dependency versions to `~`, then runs the same Core path as **`slt update`** (lint → sibling lock `.bak` → install with `relstream`). Upgrade does **not** add its own lock-backup logic — it reuses `UpdateRecipe` / `backupSiblingLockAndInstall` exactly (see update § lock `.bak`). Does **not** change `slt update` itself. Does **not** modify engines (`conan_engine` / archive / git). **No recipe `.bak`** in v1 (unlike pkg add/remove; lint fail after save leaves the edited recipe on disk — may add rollback later). **No `--dry-run`** in v1.

**Core vs channel:** SLT Core uses manifest `sltPropertyMap.releaseStream` (and recipe top-level `release-stream`) only. Core **never** associates Conan `channel` with release-stream. Upgrade rewrite touches **`version` only** — it does not set, clear, or interpret `channel` / `user` / `ref`.

Discrete actions (exact `slt pkg upgrade` behavior; Core orchestration — do not shell out):

```text
# CLI
#   slt pkg upgrade [-f recipe] [--release-stream=<stream>] [--force] [--json]
#   recipe: -f or <cwd>/pkg.slt; missing → error; .lock path → error
#   no package arg; no --dry-run
#   --release-stream omitted → target = latest releaseStream in manifest (see below)
#   --release-stream X → target = X; X must appear as some package's
#     sltPropertyMap.releaseStream in the collected manifest set; else hard error
#   --force / --json: no upgrade-specific force logic; --force forwarded into
#     the subsequent update path (PkgLint warnings / exit 0, same as slt update)
#   --force does NOT: skip idempotency, rewrite escaped deps, ignore unknown
#     --release-stream, or bypass early gates

# Load recipe + early gates (stricter than update for stream presence):
#   version >= 1 required (same as update / pkg add)
#   present-but-empty release-stream → hard fail in ReadRecipeFile (version >= 1)
#   omitted / unset release-stream in recipe → hard error before upgrade
#     (upgrade does not set release-stream on a recipe that lacks it; set manually first)

# Resolve target stream (manifest)
#   Reuse getPackageIdsAndReleaseStreams() data path: syncManifestDirs() loads
#     every configured manifest source (public update-site + restricted-access
#     manifests when available/authenticated), reads all JSON files in each
#     synced directory, and scans every package row.
#   Collect distinct non-empty sltPropertyMap["releaseStream"] values.
#   Zero streams collected → hard error (e.g. no release streams in manifest)
#   "Latest" (--release-stream omitted) = greatest stream by SLT version ordering
#     (new metadata helper; search__manifest_package.go Ordering rules).
#     Not lexicographic string sort (do not use sort.Strings on streams).
#   Example: among "2025-12", "2026-1", "2026-12" → latest is "2026-12"

# Idempotency / informational messages (human mode; still runs lint + install)
#   If TrimSpace(recipe.release-stream) == target:
#     human: print "<target> is already set in recipe", then continue
#     still may rewrite stream-aware deps that are not already "~" (v1 keep-as-is)
#   Else if zero deps would change:
#     human: print "release-stream would change to <target>; no dependency versions changed", then continue
#   --json: informational text is not emitted; install/lint JSON unchanged

# Recipe stream write (when target differs from current recipe stream)
#   Set recipe.release-stream = target
#   Example: release-stream="2025-12" → release-stream="2026-12"

# Dependency version rewrite (per RecipePackage row)
#   Runs when stream changes OR when already on target but some stream-aware deps
#     are not yet version="~" (refresh-to-~; v1 keep-as-is — see Resolved decisions)
#   Multi-version same id (array entries) → each row evaluated independently
#   Gate: escape=true → skip rewrite entirely (leave entry unchanged)
#   Index all manifest rows by package id (same manifest scan as above)
#   Id absent from manifest → warning + skip rewrite; if later update/install
#     fails for that dep, print the warning again
#   Package is release-stream aware iff ANY manifest row for that id has non-empty
#     sltPropertyMap.releaseStream (not per recipe version constraint)
#   Not stream-aware → leave entry unchanged
#   Stream-aware → set recipe dep version = "~" ONLY
#     do not modify channel, user, ref, escape, installer, or other fields
#   Already version="~" → counts as no change for that dep (still stream-aware)

# Nothing to rewrite → still run update
#   Stream differs but zero deps would change: print message (human), save new stream,
#     then lint + install (same as other upgrade paths)

# When at least one dep would change, stream-only change, or already-on-target refresh:
#   Save recipe (no recipe .slt.bak in v1 — intentional; see Resolved decisions)
#   then run the same post-edit path as slt update:
#     PkgLint (all checks; --force as forwarded)
#       lint fail → recipe keeps saved edits; sibling lock untouched (same as update)
#     backup sibling lock → install (relstream when stream non-empty)
#       (lock .bak comes from update path — upgrade does not need its own .slt.bak)
#     human (non --json): print "release-stream is set to <target>" before install output
#       only when stream actually changed
#     success / fail / cancel: same .lock.bak rules as update (no extra lock .bak)
#   Do NOT separately rm lock; do NOT call plain install; do NOT change update flow
#   No --dry-run for upgrade in v1 (not requested)

# Examples (target = 2026-12; recipe stream was 2025-12; before → after)
#   matter = { version = "~", installer = "conan" } → unchanged (already ~)
#   zap = "2025.12" → unchanged (no zap row has releaseStream)
#   simplicity-sdk = "~2026" → "~"
#   aiml = { channel = "2025-12", version = "1.2" } → { channel = "2025-12", version = "~" }
#   gcc-arm-eabi = { version = "1.2.3", escape = true } → unchanged (escape skips rewrite)
#   platform_core = { version = "1.2.0" } → warning + skip (id not in manifest)

# Future: package rename migration rules (out of scope for this Spec slice)
```

##### `slt pkg upgrade` requirements

1. **Ownership** — Core API `PkgUpgrade` (CLI thin). After recipe edits, call `backupSiblingLockAndInstall` / `UpdateRecipe` post-edit path. Do not shell out. Do not change engines.

2. **Early gates** — `version >= 1`; present-but-empty `release-stream` hard-fail (parse); **recipe must already have non-empty `release-stream`** or upgrade errors (upgrade does not introduce stream on a recipe that lacks it).

3. **Latest stream** — collect streams via `getPackageIdsAndReleaseStreams()` manifest scan (all JSON files, public + restricted sources when synced); pick greatest with exported SLT ordering helper. `--release-stream` omitted → that latest. Zero streams → hard error. Flag set → must exist in collected set or hard error.

4. **Already on target** — literal `TrimSpace(recipe.release-stream) == target` → human prints `"<target> is already set in recipe"`, then **lint + install**. **v1 keep-as-is:** if some stream-aware deps are not already `~`, still rewrite those deps to `~` and save (refresh-to-~), even though the stream string did not change.

5. **Rewrite rule** — set stream when target differs; per `RecipePackage` row (whether stream changed or already-on-target refresh): `escape` → skip; id missing from manifest → warn + skip (repeat on install fail); stream-aware if **any** manifest row for id has `releaseStream`; else skip; stream-aware → **`version = "~"` only**. Core never reads/writes `channel` for stream logic. Leftover `channel` duplicating stream may fail lint check 2 — **expected**.

6. **Nothing to rewrite (deps)** — stream change with zero dep version fields change → human prints message, **save new stream**, then **lint + install**.

7. **Lock backup** — reuse update’s sibling `.lock.bak` flow only (`backupSiblingLockAndInstall`); no separate upgrade lock backup. That is the backup that matters for install failure/cancel.

8. **Recipe backup** — **no recipe `.slt.bak` in v1** (contrast pkg add/remove). **Intentional:** upgrade then calls the update install path, which backs up the **sibling lock**. Lint fail after save leaves the edited recipe on disk (no recipe rollback). May add recipe `.bak` later if product asks.

9. **`--force` / `--json`** — `--force` pass-through to update path only. Informational human text only (not JSON wrapper objects).

10. **Scope** — SLT Core / CLI only. No `conan_engine` / archive / git changes. **No `--dry-run` for upgrade in v1** (not requested; update has its own `--dry-run`).

#### 4. `slt pkg add`

```bash
slt pkg add <package>[/<version>] [-f my_pkg.slt] [--force] [--json] [--escape] [--engine archive|conan]
```

Adds a dependency to the recipe, lints, then installs via the same lock-backup + install path as `slt update`.

**Conflict with [lock-dev.md](features/lock/lock-dev.md) use case #13:** lock-dev described resolve-first / edit lock directly / `@user` support. **Release-stream wins.** Use case #13 must follow this flow (recipe edit → lint → lock `.bak` → install; no `user`/`channel` on add). Keep highlighting this whenever the docs diverge.

Discrete actions (exact `slt pkg add` behavior; Core orchestration — do not shell out):

```text
# CLI
#   slt pkg add <id>[/<version>] [-f recipe] [--force] [--json] [--escape] [--engine archive|conan]
#   recipe: -f or <cwd>/pkg.slt; missing → error; .lock path → error
#   arg: matter | matter/~ | matter/~1.2 | matter/1.2
#   omitted version → "~"
#   no user/channel; no comparison ranges
#   --engine: archive|conan only (written as installer); omit → installer unset
#   invalid --engine → fail before edit
#   patch-pinned exact (matter/1.2.3, matter/1.2.3-beta) is not rejected here;
#     PkgLint fails after add (recipe rollback if no --force)

# Write shapes (after add)
#   no flags:           matter = "~"
#   --escape:           matter = { version = "~", escape = true }
#   --engine archive:   matter = { version = "~", installer = "archive" }
#   both:               matter = { version = "~", installer = "archive", escape = true }
#   --escape + archive is allowed (Conan-only lint rules do not apply)

# Duplicate id (after ReadRecipeFile + early gates; before backup/edit)
#   ReadRecipeContent flattens [dependency] into recipe.Packages:
#     scalar        matter = "~"
#     inline table  matter = { version = "...", ... }
#     array         matter = [ { ... }, { ... } ]  → one RecipePackage per element, same id
#   match is id only (existing.Id == pkgRef.Id)
#   version / installer / escape are ignored
#   example: adding matter/~1.2 fails if any matter is already present
#   error: package "<id>" already exists in recipe
#   no recipe .bak, no save

# Without --force:
#   early gates (version >= 1; present-but-empty release-stream hard-fail;
#     --force does not bypass these)
#   omitted stream → PkgLint finding (error on this path)
#   duplicate-id check (above)
#   backup recipe → <recipe>.bak  (remove stale .bak first)
#   add package to recipe + save
#   PkgLint (installer resolution + Conan-only checks; lazy manifest only)
#     fail → restore recipe from .bak, print rollback, exit (lock untouched)
#     ok   → delete recipe .bak
#   backup sibling lock → <recipe>.lock.bak (same as update)
#   install (relstream when stream non-empty)
#     success → delete .lock.bak
#     fail/cancel → restore lock from .lock.bak (recipe keeps the new dep)

# With --force:
#   same early gates + duplicate-id check
#   add package (no recipe backup)
#   PkgLint in warning mode (exit 0)
#   backup lock → install (same restore/delete rules; no recipe rollback)
```

##### `slt pkg add` requirements

Exact sequence, flags, write shapes, and duplicate-id matching are in **Discrete actions** above. Extra notes:

1. **Ownership** — Core API `PkgAdd` (CLI thin). Shared early gates / lint / lock-backup+install helpers with update; do **not** call full `UpdateRecipe` before the package is added (that would lint too early). After lint succeeds, run the same post-lint lock-backup + install phase as update.
2. **Recipe `.bak`** — Lint-stage only (no `--force`). Not retained into the install phase. Naming mirrors lock: e.g. `pkg.slt` → `pkg.slt.bak`.

#### 5. `slt pkg remove`

```bash
slt pkg remove <package>[/<version>] [-f my_pkg.slt] [--force] [--json]
```

Removes matching dependencies from the recipe, lints, then installs via the same lock-backup + install path as `slt update` / `slt pkg add`. Does **not** uninstall packages from the machine.

**Conflict with [lock-dev.md](features/lock/lock-dev.md) use case #12:** lock-dev described resolve-first, edit lock, `@user` / `--engine`. **Release-stream wins.** Edit recipe → lint → lock `.bak` → install (same Core path as update). No `user` / `channel` / `--engine` on remove.

Discrete actions (exact `slt pkg remove` behavior; Core orchestration — do not shell out):

```text
# CLI
#   slt pkg remove <id>[/<version>] [-f recipe] [--force] [--json]
#   recipe: -f or <cwd>/pkg.slt; missing → error; .lock path → error
#   arg: matter | matter/~ | matter/~1.2 | matter/1.2
#   omitted version → all versions of that id (NOT default "~"; unlike add)
#   no user/channel; no comparison ranges
#   no --escape / --engine
#   does not uninstall packages from the machine

# Match (after ReadRecipeFile + early gates; before backup/edit)
#   ReadRecipeContent flattens [dependency] into recipe.Packages:
#     scalar        matter = "~"
#     inline table  matter = { version = "...", ... }
#     array         matter = [ { ... }, { ... } ]  → one RecipePackage per element, same id
#   empty recipe Version is defaulted to "~" on read
#   omitted CLI version: drop every entry with that id
#   CLI version set: drop only entries whose pkg.Version equals that string exactly
#     (matter/1.2, matter/~, matter/~1.2 — no range comparison)
#   examples:
#     matter           → remove all matter (including arrays)
#     matter/1.2       → remove only version "1.2"
#     matter/~         → remove only version "~"
#   nothing found:
#     no id        → error: package "<id>" not found in recipe
#     id, no ver   → error: package "<id>" version "<ver>" not found in recipe
#     no recipe .bak, no save
#   last remaining dependency:
#     if remaining Packages would be empty → error: Recipe: no dependencies are defined
#     fail before backup/save (same as ReadRecipeContent empty-[dependency] rule)
#     removing one array entry is OK if at least one other dep remains

# Without --force:
#   early gates (version >= 1; present-but-empty release-stream hard-fail;
#     --force does not bypass these)
#   omitted stream → PkgLint finding (error on this path)
#   match / empty-remaining checks (above)
#   backup recipe → <recipe>.bak  (remove stale .bak first)
#   save remaining packages (SaveRecipeFile: scalar / inline table / array)
#   PkgLint (installer resolution + Conan-only checks; lazy manifest only)
#     fail → restore recipe from .bak, print rollback, exit (lock untouched)
#     ok   → delete recipe .bak
#   backup sibling lock → <recipe>.lock.bak (same as update)
#   install (relstream when stream non-empty)
#     success → delete .lock.bak
#     fail/cancel → restore lock from .lock.bak (recipe keeps the removal)

# With --force:
#   same early gates + match / empty-remaining checks
#   save remaining packages (no recipe backup)
#   PkgLint in warning mode (exit 0)
#   backup lock → install (same restore/delete rules; no recipe rollback)
```

##### `slt pkg remove` requirements

Exact sequence, flags, matching, and empty-recipe rules are in **Discrete actions** above. Extra notes:

1. **Ownership** — Core API `PkgRemove` (CLI thin). Shared early gates / lint / lock-backup+install helpers with update/`pkg add`. After lint succeeds, run the same post-lint lock-backup + install phase as update (`backupSiblingLockAndInstall`). Do **not** shell out to `slt update`.
2. **Recipe `.bak`** — Lint-stage only (no `--force`). Same naming as add: `pkg.slt` → `pkg.slt.bak`.
3. **Machine uninstall** — **No.** Recipe + lock via update/install only; do not uninstall packages from the local install.

### SyncSDKs / SiSDK grouping (`sdks.json`)

**Status:** Core grouping complete. GUI hide-from-flat-list complete. Does **not** change `slt update -l` / `-a` / named ids (`compatibleVersion` stays the update gate).

Installed Simplicity SDK packages are grouped for `~/.silabs/sdks.json` (written by `SyncSDKs` on install/uninstall and on GUI `GET /api/locatesisdk`). Package Manager **Simplicity SDKs** is that grouped view.

#### Current behavior

- A group exists only if **simplicity-sdk** is present, `packageType == sdk`, and it has LTS tag(s) (`sdkLtsTag` / `sdkLtsTags`).
- Group **id** is the SDK **version** (e.g. `2026.6.1`). Other SDK packages join when their LTS tag(s) match that id.
- `sdkLtsTags` can list several values, so one extension can sit in several groups. `sdkLtsTags` wins over `sdkLtsTag` if both are set.
- Packages with no LTS tags are not grouped. Tagged packages are hidden from the generic SDK list in the GUI.

#### Proposed behavior (release stream wins)

- If a package has `releaseStream`, that is the **only** grouping key — its LTS tags are ignored for grouping.
- If a package has no `releaseStream`, behavior is unchanged: `sdkLtsTags` if set, otherwise `sdkLtsTag`.
- A simplicity-sdk group is created when the package has id `simplicity-sdk` and `packageType == sdk`, and has either a release stream or LTS tag(s).
  - If release stream is used — group id is the release stream (e.g. `2026-12`).
  - If LTS tag(s) is used — group id is the SDK version (e.g. `2026.6.1`).
- LTS: `sdkLtsTags` can list several values, so one extension can sit in several SDK groups.
- Release stream: a single `releaseStream` string, so the extension joins **one** SDK group.
- Two `simplicity-sdk` roots with the **same** stream collapse to **one** group (same id); the second root is appended to `Extensions`. Two LTS versions remain two groups.
- GUI: hide packages with `releaseStream` from the flat SDK list the same way LTS-tagged packages are hidden today (avoid showing both a flat row and a SiSDK card). `SiSDKPage` / `/api/locatesisdk` need no new grouping logic if Core returns the extra groups.

### Related work items (from design)

Total story points (design estimate): **43** (whole feature including out-of-scope engine work).

Key work items called out in the design, tagged for ownership:

| Work item | This plan (SLT Core / CLI) |
|-----------|----------------------------|
| Release stream manifest support | In scope (as needed for Core to know streams / latest) |
| `slt pkg add` / `slt pkg remove` / `slt update` / `slt pkg upgrade` / `slt pkg lint` | In scope |
| `slt lock create` release-stream handoff | **Implemented** — apply recipe stream during dependency resolution; persist it through resolved Conan refs, not as a top-level lock property |
| `slt lock update` release-stream handoff + dry-run ref comparison | **Implemented** — apply the same recipe stream during candidate resolution; lock-update dry-run reports complete-ref changes, including same-version channel changes |
| SyncSDKs / `sdks.json` SiSDK grouping + GUI hide-from-flat-list | In scope (complete) |
| Escape property support | **Done** — Core parse/write + `\|escape` ref; **`conan_engine` `dependencies`:** profile `[replace_requires]` / `[replace_tool_requires]` (`escape_profile.go`). **`install` escape profile:** out of scope v1. |
| Conan engine release-stream / escape implementation | **Out of scope for Core/CLI plan** (other owner). Spec for escape profile behavior is in § Escape the release stream. |
| Conan executable upgrade | **Out of scope** (other owner) |

Core responsibility toward Conan: set `EngineOps.relstream` when the recipe stream is non-empty on paths that use the stream (update / pkg add|remove|upgrade / plain no-lock install / **sibling lock-install v2** for channel / `slt lock create` / `slt lock update`). `apack_engine` applies per-ref channel overwrite and strips global `relstream` before the Conan CLI. Forward `escape` as a ref flag (`\|escape`), same as other dep flags — **not** a DTO. Profile `[replace_requires]` / `[replace_tool_requires]` is **`conan_engine` `dependencies` only** (see § Escape).

### Resolved decisions

| Topic | Decision |
|-------|----------|
| Stream string in recipe / `--release-stream` | Passed **as-is**. User sets `release-stream` in the `.slt` recipe; Core does not normalize aliases. |
| Engines | **Conan only.** |
| `slt install` + release-stream | **No-lock install:** set `relstream` when stream non-empty + print `Using release-stream: …`. **Sibling lock v2+:** lock pins versions/revisions; **also** set `relstream` when stream non-empty (same per-pkg channel overwrite for stream-aware roots) + print `Using release-stream: …` and `Using lock file: …`. Legacy: no stream + version 0 → unchanged. |
| `slt lock create` + release-stream | **Implemented:** when recipe stream is non-empty, set `relstream` for dependency resolution so generated stream-aware Conan pins contain `@user/<stream>`. Do not add a top-level stream property to the lock and do not change lock-create output. |
| `slt lock update` + release-stream | **Implemented:** use the same handoff for normal update, missing-lock creation, and dry-run candidate resolution. Lock-update dry-run compares exact refs and reports same-version channel/revision/flag changes using complete old/new refs. |
| Update vs install-lock | **Lock file:** never meet — update backs up sibling lock to `.bak` before install. **Stream:** sibling lock-install v2 **does** apply recipe `release-stream` for channel (same as no-lock). |
| `escape` | Per-dependency; Core parses/writes and forwards as `\|escape` on the SLT ref (like `force`). Escaped deps skip package-level lint (version + channel). **`conan_engine` `dependencies`:** always pass `--profile` (`default` if none); temporary patch of that active profile’s `[replace_requires]` / `[replace_tool_requires]`; LHS `pkg/*@*/*`; full-line dedupe; restore after run; no `|escape` in generated `.py`. **Install escape profile:** out of scope v1. See § Escape the release stream. |
| When to set `relstream` | Recipe stream non-empty on: update / dry-run resolve / pkg add|remove|upgrade install / plain no-lock `installRecipe` / **sibling lock-install v2** / `slt lock create` / `slt lock update`. |
| Empty vs omitted `release-stream` | **Present but empty/whitespace** → hard-fail at parse when `version >= 1` (`--force` does not bypass). **Present with `version < 1`** → hard-fail: stream requires `version >= 1`. **Omitted** → lint finding; without `--force` fail update (lock untouched); with `--force` warn and proceed without `relstream`. |
| `slt pkg lint` command | `slt pkg lint` (not `slt lint`). |
| `slt pkg lint` file discovery | Same as install/update: `-f` → that file (error if missing); else `<cwd>/pkg.slt` (error if missing). |
| `slt pkg lint` scope | `[dependency]` only (+ top-level `version` / `release-stream`). |
| `slt pkg lint` recipe version gate | Checks run only when recipe `version >= 1`. If `version = 0`: skip checks, exit 0. Human prints skip info; JSON is plain `{ status:"ok", errors:[], warnings:[] }` (no skipped fields; human text suppressed by existing JSON safety valve). |
| `slt pkg lint` reporting | Collect **all** findings from **enabled** checks (default: all). No `--force` → errors + non-zero. `--force` → warnings + exit 0. |
| `slt pkg lint` `--checks` | Optional on **`slt pkg lint` only**. Comma-separated rule IDs: `release-stream`, `version`, `channel`, or tokens `all` / `none`. Default omitted → all. `none` → no rules, lint OK. Update / pkg add / pkg remove always run all checks. |
| `slt pkg lint` check 1 (version) | **Conan only** (after installer resolution). Fail when exact version has a **third numeric segment**, including prerelease (`1.2.3-rc1`) and four-part (`1.2.3.4`). **Valid:** `~`, `~1.2`, ranges, exact without third segment (`1.2`, `1`), empty. Non-Conan → skip. Skip if `escape=true`. |
| `slt pkg lint` check 2 (channel) | **Conan only** (after installer resolution). Fail if recipe `channel` or `ref` channel **equals** top-level `release-stream`. Missing / different channel → OK. Channel **value** from recipe only (not manifest `conanChannel`). Skip if `escape=true`. Skip check if stream missing. |
| `slt pkg lint` installer resolution | Recipe `installer` if set; else **lazy** manifest `installerType` (same lookup as generic manifest search: empty/`~` → newest, `~1.2` → tilde, ranges → comparison, exact → that row, bare numeric `MAJOR.MINOR` → `~MAJOR.MINOR` band); else assume Conan. Skip manifest when every dep already has `installer`. **No** pkg-types / `packages_types.json`. |
| `slt pkg lint` check 3 (release-stream) | **Omitted** / unset `release-stream` → finding (even with no dependencies). Present-but-empty is handled by **update early gate** (hard fail), not as a soft lint finding. |
| `slt pkg lint` output | Human: skip info / `lint - OK` / `Lint errors:` / `Lint warnings:`. JSON: `{ status, recipe, errors[], warnings[] }` only. `check` = `release-stream` \| `version` \| `channel`. |
| `slt pkg lint` Spec revision | Rules above implemented in Core (`PkgLint` Step 3). |
| `slt update` recipe version | **`version >= 1` required.** Missing or `< 1` → fail update immediately (before lint / lock backup). Same for `--dry-run`. |
| `slt update` + omitted `release-stream` | Lint finding unless `--force` (with `--force`, warning + exit 0 → update may proceed without `--release-stream`). |
| `slt update` orchestration | **Core** (`UpdateRecipe`) — shared by CLI and UI. |
| `slt update` order | Early gates → lint → backup sibling lock to `.bak` → install (optional `relstream`) → delete `.bak` on success / restore lock on failure or cancel. |
| `slt update` + lint `--force` | Lint warnings under `--force` are exit 0 → `UpdateRecipe` continues to lock backup / install. Does not bypass version / empty-stream early gates. |
| `slt update --dry-run` | Same early gates + lint/`--force` as normal update. Lock not backed up, renamed, or restored. Baseline from **`local.json`** (`ReadLocals`): if resolved target (id/version/user/channel) is already registered → **Unchanged** (see § Update dry-run baseline). |
| Stream source | **Recipe only.** Never take `release-stream` from the package manifest (lint, update, or otherwise). |
| Direct package install | Unaffected by release-stream; stream is not inferred from manifest. |
| `release-stream` in lockfile | **No** — recipe property only; do not persist into lock. |
| Generic / update-site manifest | Shall be updated (Will). |
| Install vs lock v2+ | `slt install` must never touch/update a lock when lock schema version ≥ 2 (existing lock rules). |
| Update vs lock backup | `slt update` backs up sibling lock to `.bak` after lint (not a hard delete); restore on install failure/cancel; delete `.bak` on success. Dry-run does not touch the lock. |
| Recipe `installer` validation | In `ReadRecipeContent` via `validateRecipePackage`: if `installer` is set, it must appear in util config `engines` (space-separated, default `archive conan`). Unset `installer` is OK. **Archive property denies (`escape` / `channel` / …) skipped for v1** (stubs only). |
| `slt pkg add` vs lock-dev #13 | **Release-stream wins.** Flow: early gates → (recipe `.bak` if no `--force`) → add → `PkgLint` → (delete recipe `.bak` on lint OK) → lock `.bak` → install. Not lock-dev’s resolve-first / edit-lock path. No `user`/`channel` on add. |
| `slt pkg add` flags | `-f`, `--force`, `--json`, `--escape`, `--engine archive\|conan`. Default version `~`. Duplicate id (incl. arrays) → error. Missing recipe → error. |
| `slt pkg add` recipe backup | Lint-only, and only without `--force`. Success → delete `.bak` before lock backup. Lint fail → restore recipe + print rollback. Install fail does **not** roll back recipe. |
| `slt pkg add` / `slt update` version gate | Shared early gates: recipe `version >= 1`. |
| `slt pkg add` auto-write installer | **Not implemented.** Without `--engine`, leave `installer` unset; lint/install keep lazy resolution. Do not resolve-from-manifest and persist on add unless someone asks later. |
| `SaveRecipeFile` single-dep write shape | Single id → scalar `id = "ver"` (version-only) or `id = { ... }` (other fields). Multi-version same id → `id = [ {...}, ... ]`. Applies to recipes and locks. |
| `slt pkg remove` vs lock-dev #12 | **Release-stream wins.** Flow: early gates → (recipe `.bak` if no `--force`) → remove → `PkgLint` → (delete recipe `.bak` on lint OK) → lock `.bak` → install. No `@user` / `--engine`. No machine uninstall. |
| `slt pkg remove` flags / match | `-f`, `--force`, `--json`. One `id` or `id/version`. Id-only removes all entries for that id; version is exact string match. Fail if nothing found. Fail if remove would empty `[dependency]`. |
| `slt pkg upgrade` | Recipe must have non-empty `release-stream`. Target = `--release-stream` or latest. Already on target → print message + may still refresh stream-aware deps to `~` (v1) + lint/install. Stream change + zero dep rewrites → print message + save stream + lint/install. Else rewrite stream-aware deps to `version="~"` only, save, then update path (lock `.bak`; **no recipe `.slt.bak`** — lock backup via update is enough). Human: `"release-stream is set to <target>"` when stream changed. **No `--dry-run`** (not requested). |

### Open questions

1. ~~**Recipe missing `release-stream`, but package has stream in manifest**~~ → **resolved:** never take stream from manifest (recipe only).
2. ~~**Direct package install + manifest stream**~~ → **resolved:** direct install unaffected; stream only from recipe.
3. ~~**Lockfile persistence of `release-stream`**~~ → **resolved:** recipe-only; not saved to lock.
4. ~~**`slt pkg upgrade` / latest stream**~~ → **resolved:** latest = greatest distinct `sltPropertyMap.releaseStream` in the manifest by SLT version ordering. See Spec § `slt pkg upgrade`.
5. ~~**`--release-stream` / `relstream` handoff**~~ → **resolved:** Core sets `relstream` when stream non-empty on no-lock recipe installs, dry-run resolve, **sibling lock-install v2**, `slt lock create`, and `slt lock update`. `apack_engine` applies per-ref channels and strips global CLI `relstream`. **`escape` Core handoff done** via `\|escape`. **`conan_engine` `dependencies` escape** → profile `[replace_requires]` / `[replace_tool_requires]` (spec in § Escape); **install** escape profile out of scope v1.
6. ~~**Package ranges on stream switch / already-on-target**~~ → **resolved (v1):** stream-aware deps rewrite to `version = "~"` when stream changes **or** when already on target but deps are not yet `~` (refresh-to-~ keep-as-is). `escape` / id missing / not stream-aware → skip. Core does not touch `channel`.
7. ~~**Update manifest**~~ → **resolved:** yes, generic manifest shall be updated.
8. ~~**Lint version check if range**~~ → **resolved in Spec.**
9. ~~**Lint / update `--force`**~~ → **resolved in Spec.**
10. ~~**`slt update --dry-run` + lint**~~ → **resolved and implemented:** same lint/`--force` behavior as normal update.
11. ~~**Update dry-run false downgrade (multi-stream / duplicate id in local.json)**~~ → **resolved:** baseline matches resolved Conan coordinates against `local.json`; already-installed target → Unchanged (§ Update dry-run baseline).
12. ~~**Update lock-delete vs install**~~ → **resolved (updated):** update backs up sibling lock to `.bak` after lint (restore on failure/cancel; delete `.bak` on success); install lock v2+ never modifies the lock; sibling lock-install **applies** recipe `release-stream` for channel on stream-aware roots (versions from lock pins).
13. ~~**Update recipe version gate**~~ → **resolved:** update requires `version >= 1`; install keeps legacy for `version` 0 / missing without stream; stream present requires `version >= 1` at parse.
14. ~~**`slt pkg add` flow**~~ → **resolved:** see Spec § `slt pkg add` requirements; release-stream wins over lock-dev #13.
15. ~~**Lint installer resolution**~~ → **resolved:** recipe `installer` → lazy manifest `installerType` only → assume Conan. No pkg-types. Conan-only package checks.
16. ~~**Recipe installer allow-list**~~ → **resolved:** `ReadRecipeContent` accepts only `archive` / `conan` (lowercase) when set; `p2` etc. fail (tests-only legacy).
17. ~~**`slt pkg remove` flow**~~ → **resolved:** see Spec § `slt pkg remove` requirements; release-stream wins over lock-dev #12.
18. ~~**`slt pkg upgrade` recipe `.bak` / dry-run**~~ → **resolved:** **no recipe `.slt.bak` in v1** (OK — upgrade uses update’s **lock** `.bak`). **No upgrade `--dry-run`** (not requested).

**Core / CLI release-stream plan: complete for v1** (excluding `conan_engine` owner work and optional later Archive property denies). Release-stream handoff for both `slt lock create` and `slt lock update` is implemented with focused Core coverage.

### Per-package release stream in dependency resolution (`GetDependencies`)

**Scope:** `apack_engine.GetDependencies` only, plus helpers in `slt_libs/engine_data/reference_manager.go`.

**Status:** implemented. Core still sets `EngineOps.relstream` as the in-process signal; `apack_engine` reads it for per-pkg channel overwrite, then **`removeReleaseStream`** strips it before Conan CLI mapping (global `--release-stream` is **not** passed). Per-ref channel overwrite is the source of truth for Conan.

When `EngineParams.EngineOps` contains non-empty `relstream` (recipe top-level `release-stream` via Core on no-lock install / update / dry-run / `slt lock create` / `slt lock update`):

1. Build a **stream-aware-by-id** index once per `GetDependencies` call from `params.Manifest` (same rule as `slt pkg upgrade`: package id is stream-aware iff **any** manifest row for that id has non-empty `sltPropertyMap.releaseStream`).
2. For each `RecipePackage` in `params.RecipePkgs` (mutate `&params.RecipePkgs[i]` in place so repeated `GetDependencies` during dependency resolution skips already-resolved rows):

| Order | Condition | `RecipePackage.ReleaseStream` (transient) | `ReleaseStreamResolved` |
|-------|-----------|-------------------------------------------|-------------------------|
| 1 | already `ReleaseStreamResolved` | unchanged | stay `true` |
| 2 | `escape == true` | `""` | `true` |
| 3 | id stream-aware in manifest index | global `relstream` value | `true` |
| 4 | else | `""` | `true` |

No warnings when a package is not stream-aware or when `escape` clears the stream.

**Ref building** — `engine_data.CreateEngineReference(engine, pkg)`:

| Engine | Behavior |
|--------|----------|
| Non-Conan | `Reference` if set, else `MakeRef()` — ignore transient `ReleaseStream` |
| Conan | Parse/build ref (including explicit recipe `ref=`); when transient `ReleaseStream != ""`, **overwrite channel** in the Conan ref before passing to the engine |

`RecipePackage.MakeRef` (Conan / non-archive): if **channel is set** and **user is empty**, emit `@silabs/<channel>` (Conan requires user whenever channel is set). Does **not** inject `@silabs` when there is no channel. Does not mutate the in-memory `User` field (ref string only).

**Transient fields on `RecipePackage`:**

- `ReleaseStream string` — already on the model; used in-memory during resolution (not persisted to recipe/lock TOML in this slice).
- `ReleaseStreamResolved bool` (`toml:"-" json:"-"`) — skip re-evaluation when dependency resolution calls `GetDependencies` again for the same in-memory recipe slice.

**Examples** (recipe `release-stream = "2026-12"`, `relstream` set):

```text
matter = "~"                              → ref channel 2026-12 when id is stream-aware (user defaults to silabs if unset)
rail = { escape = true, version = "1.0" } → no channel overwrite (ReleaseStream "")
aiml = { ref = "aiml/1.0@silabs/2025-12" } → aiml/1.0@silabs/2026-12 when stream-aware
zap = "~"                                 → unchanged ref when id not stream-aware in manifest
aiml = { version = ">=3.0.1 <3.0.2" } + stream → aiml/>=3.0.1 <3.0.2@silabs/<stream>|… (default user)
```

## 2. Dev Steps

### `slt pkg lint` implementation steps

#### Step 1: CLI surface + Core API stub

- Add `slt pkg` parent command and `slt pkg lint` subcommand (`-f`, `--force`; reuse global `--json`).
- Normalize recipe path and require the file to exist (same discovery rules as Spec).
- Extend `CoreAPI` with `PkgLint(args Args) (string, error)` and a stub implementation.
- CLI builds `commands.Args` (`fileName`, `force`, `json`) and calls `coreAPI.PkgLint`.
- Regenerate Core API mocks; add focused CLI tests for arg forwarding / discovery.

#### Step 2: Core lint logic

- Implement checks 1–3 per Spec; text + JSON output; Core unit tests.
- **Status: complete** (later superseded by Spec revision — see Step 3)

#### Step 3: Align Core lint with revised Spec

- Recipe `version < 1`: skip checks (human skip info; JSON ok with empty errors/warnings).
- Invert version check (fail patch-pinned exact); invert channel check (fail duplicate of release-stream via ref/`channel` only).
- `--force` → warnings + exit 0; otherwise errors + non-zero.
- Update CLI help text; refresh Core + UpdateRecipe lint-gate tests.
- **Status: complete**

### `slt update` (release-stream) implementation steps

#### Step 1: CLI `--force` + arg forwarding

- Add long-only `--force` on the recipe-update path in `slt_cli/cmd/update.go` (short `-f` is already `--file`).
- Forward `metadata.ArgForce` into `UpdateRecipe` args (recipe path only; leave `--dry-run` unchanged).
- Core may ignore `force` until Step 2 (same stub pattern as lint).
- Add/extend CLI tests for force forwarding.
- **Status: complete**

#### Step 2: Core lint gate in `UpdateRecipe`

- In Core `UpdateRecipe`: after sibling lock delete, always call `PkgLint` with the same recipe path and `force`; on lint error, return without install.
- Leave `--dry-run` path with lint/`--force` (see Step 3).
- Add/extend Core tests for lint-before-install stop and force pass-through to lint.
- **Status: complete**

#### Step 3: Dry-run lint gate

- CLI: forward `metadata.ArgForce` into `UpdateRecipeDryRun`.
- Core: always call `PkgLint` before dry-run resolve (no lock delete); lint errors stop; `--force` → warnings + continue.
- Tests: CLI force forwarding; Core `TestUpdateRecipeDryRunLintGate`.
- **Status: complete**

#### Step 4: Early gates (`version` + empty `release-stream`)

- In `UpdateRecipe` and `UpdateRecipeDryRun`, **before** sibling lock delete (dry-run: before lint/resolve):
  - Fail if recipe `version` missing or `< 1`.
  - Fail if `release-stream` key is **present** but empty/whitespace (`--force` does not bypass). Distinguish present vs omitted using recipe parse (raw key presence).
- Add/extend Core (+ CLI if needed) tests for: version 0 / missing fail; empty stream fail before lock delete; omitted stream still reaches lint.
- **Status: complete**

#### Step 5: `--release-stream` handoff on update install path

- On `UpdateRecipe` → install only: when `version >= 1` and stream non-empty, set engine option `relstream` so Conan **dependencies** and **install** receive `--release-stream` (see `conan_engine.json`).
- Do **not** set `relstream` on plain `slt install`.
- With `--force` and omitted stream: install without `relstream`; lock regenerated after success (no sibling lock after delete).
- Tests: update with stream sets `relstream`; install path does not; omitted+force omits flag.
- **Status: complete**

### Per-package release stream in `GetDependencies` implementation steps

#### Step 1: Helpers + model field

- Add `ReleaseStreamResolved` on `metadata.RecipePackage`.
- Add `slt_libs/engine_data/reference_manager.go`: `BuildStreamAwareIndex`, `ResolveRecipePackageReleaseStream`, `CreateEngineReference`.
- Unit tests in `reference_manager_test.go`.
- **Status: complete**

#### Step 2: Wire `apack_engine.GetDependencies`

- When `relstream` is non-empty: build manifest index once; resolve stream per pkg in place; build `ref` arg via `CreateEngineReference`.
- Keep existing `relstream` in `EngineOptionsToCmdMapping` (global `--release-stream` deferred removal).
- Extend `apack_engine_test.go`.
- **Status: complete**

### SyncSDKs / SiSDK grouping implementation steps

#### Step 1: Core grouping (`CreateSiSDKs`)

- Per package: nonempty `releaseStream` → grouping keys = `[releaseStream]` only; else existing `sdkLtsTags()` (`sdkLtsTags` then `sdkLtsTag`).
- Root still `id == simplicity-sdk` && `packageType == sdk` && keys nonempty.
- Stream root: SiSDK `Id` = stream. LTS-only root: `Id` = package version (unchanged).
- Extensions attach using **their** keys only (stream packages: one group; LTS `sdkLtsTags`: still multiple).
- Same stream on two roots → one group; the second root is **appended** to `Extensions` (not dropped).
- Keep existing LTS unit tests green; add stream / mixed / dual-property cases in `sync_sdks_test.go`.
- **Status: complete**

#### Step 2: GUI hide-from-flat-list

- `locatePkgsCategorised`: also skip packages with `sltPropertyMap.releaseStream` (same as LTS tags).
- Vitest coverage for the hide. No new SiSDK page / API grouping.
- **Status: complete**

## 3. Implementation Log

### Status

- `slt pkg lint` Step 1 (CLI + Core stub) — complete
- `slt pkg lint` Step 2 (Core lint logic) — complete
- `slt pkg lint` Step 3 (revised Spec alignment) — complete
- `slt pkg lint` `--checks` (selectable rules) — **implemented**
- `slt pkg upgrade` — **implemented** (Core `PkgUpgrade`, CLI `slt pkg upgrade`, unit tests)
- `slt update` release-stream Step 1 (CLI) — complete
- `slt update` release-stream Step 2 (Core) — complete
- `slt update` release-stream Step 3 (dry-run lint) — complete
- `slt update` release-stream Step 4 (early gates) — complete
- `slt update` release-stream Step 5 (`relstream` handoff) — complete
- Per-package release stream in `GetDependencies` — **implemented**
- `slt update --dry-run` baseline matching (`local.json` / Approach A) — **implemented**
- SyncSDKs / `sdks.json` release-stream grouping (Core `CreateSiSDKs`) — **complete**
- GUI hide stream packages from flat SDK list — **complete**

### SyncSDKs / SiSDK grouping Step 1 log

- `CreateSiSDKs`: grouping keys from nonempty trimmed `releaseStream`, else `sdkLtsTags()` (`sdkLtsTags` then `sdkLtsTag`).
- Stream root: SiSDK `Id` is the stream. LTS-only root: `Id` remains package version. Label/description still use the root package version.
- Second root with the same group id is appended to `Extensions` instead of replacing the group.
- Tests: `TestCreateSiSDKs_ReleaseStreamGrouping` in `sync_sdks_test.go`.

### SyncSDKs / SiSDK grouping Step 2 log

- `locatePkgsCategorised` skips packages with nonempty trimmed `sltPropertyMap.releaseStream`, same as LTS tags.
- Tests: `test locatePkgsCategorised hides stream and LTS grouped packages` in `package.spec.ts`.

### Per-package release stream in `GetDependencies` log

- `metadata.RecipePackage`: added transient `ReleaseStreamResolved` (`toml:"-" json:"-"`).
- `slt_libs/engine_data/reference_manager.go`: `BuildStreamAwareIndex`, `ResolveRecipePackageReleaseStream`, `CreateEngineReference` (Conan / non-archive channel overwrite when transient `ReleaseStream` is set).
- `apack_engine.GetDependencies`: when `relstream` is non-empty, resolve stream per recipe pkg in place and build `ref` via `CreateEngineReference`; global `relstream` CLI mapping unchanged (removal deferred).
- Tests: `reference_manager_test.go`, `TestGetDependenciesReleaseStreamChannel` in `apack_engine_test.go`.

### `slt pkg lint` Step 1 log

- Added `slt pkg` parent (`pkg.go`) and `slt pkg lint` (`pkg_lint.go`) with `-f` / `--force`; global `--json`.
- CLI normalizes recipe path via `NormalizeLockRecipePath`, errors if file missing, forwards `fileName` / `force` / `json` to Core.
- Added `CoreAPI.PkgLint` + stub in `slt_core/commands/pkg_lint.go` (returns `lint - OK` / JSON ok placeholder).
- Regenerated `slt_libs/mocks/core/core_api_mock.go`.
- Tests: `slt_cli/cmd/pkg_lint_test.go`, `slt_core/commands/pkg_lint_test.go`.

### `slt pkg lint` Step 2 log

- Recipe model: `Recipe.Version` is `int` (spec `version=0`); `Recipe.ReleaseStream` (`release-stream`), `RecipePackage.Escape` (`escape`); parse/save in `ReadRecipeContent` / `makeRecipePkg` / `SaveRecipeFile`.
- Manifest model: `Package.ConanChannel` (`conanChannel`) for check 2 when `ref` is absent.
- `PkgLint` implements checks 1–3, collects all findings, human + JSON output; returns report string + error when findings exist.
- Channel resolution priority: `ref` → recipe `Channel` → `manifest.ConanChannel`; must equal top-level `release-stream`; skip package on `escape`; skip entire check on `--force`.
- Tests: table-driven `TestPkgLint` plus helpers for patch detection and ref channel parsing.

### `slt pkg lint` Step 3 log

- Aligned `PkgLint` to revised Spec: version gate (`version >= 1`), inverted version/channel rules, force → warnings (exit 0).
- JSON always includes `errors` and `warnings` arrays; no `skipped` fields for version 0.
- Channel check uses explicit recipe `channel` / `ref` only (no manifest); honor `escape`.
- CLI `--force` help updated; `TestPkgLint` / `TestUpdateRecipeLintGate` refreshed.

### `slt pkg lint` `--checks` log

- CLI: `--checks` string flag on `slt pkg lint` only; omitted → all; when set, forwards `[]string` via `ArgPkgLintChecks`.
- Core: `parsePkgLintChecks` / registry (`release-stream`, `version`, `channel`, `all`, `none`); unknown/empty/`all`+`none` → hard error before lint.
- `none` → empty check set; `lint - OK` / JSON ok with no findings; no manifest load.
- `collectPkgLintFindings` gates each check; lazy manifest load only when `version` or `channel` enabled.
- Update / pkg add / pkg remove unchanged (omit `checks` → all).
- Tests: `TestParsePkgLintChecks`, `TestPkgLintChecksSelection`, CLI forwards `--checks`.

### `slt update` Step 1 log

- Added long-only `--force` on recipe-update path (`updateForce`); `-f` remains `--file`.
- Recipe-update `UpdateRecipe` args now include `metadata.ArgForce` (`updateForce`); `--dry-run` path unchanged.
- Reset `updateForce` in `updateSetup` / `clearAllCommandLine`.
- Tests: existing recipe-update expectations include `ArgForce: false`; added `TestUpdateRecipeForwardsForce` and `TestUpdateCmdHasForceFlag`.

### `slt update` Step 2 log

- Core `UpdateRecipe`: after sibling lock delete, always calls `PkgLint` with normalized recipe path + `force` + `json`; lint failure returns lint report and skips install.
- `CoreAPI.UpdateRecipe` docs note `force` forwarded to `PkgLint`.
- Tests: existing install-reach tests use lint-valid recipes + dual `readManifestFn` calls; added `TestUpdateRecipeLintGate` (stop without force, force continues, JSON lint report, lock deleted before failed lint).

### `slt update` Step 3 log

- CLI dry-run forwards `metadata.ArgForce` to `UpdateRecipeDryRun`.
- Core `UpdateRecipeDryRun` always runs `PkgLint` before resolve; does not delete sibling lock; lint errors stop dry-run; `--force` continues.
- Tests: `TestUpdateDryRunForwardsForce`, `TestUpdateRecipeDryRunLintGate`; existing dry-run expectations include `ArgForce`.

### `slt update` Step 4 log

- Early gates in `UpdateRecipe` / `UpdateRecipeDryRun` before lock delete: `version >= 1` required; present-but-empty `release-stream` rejected in `ReadRecipeContent` when `version >= 1` (`ReleaseStreamPresent` tracks key presence).
- Tests: `TestValidateUpdateRecipeEarlyGates`, `TestReadRecipeContentEmptyReleaseStream`, `TestUpdateRecipeEarlyGatesAndRelstream`, updated lint/dry-run gates.

### `slt update` Step 5 log

- `setReleaseStreamInEngineOptions` sets `relstream` when stream non-empty on: update install, dry-run resolve, plain `installRecipe` (no sibling lock v2), **and sibling lock-install v2**.
- Sibling lock-install v2: lock pins versions (`--deps` / lock-manifest); stream still applied for per-pkg channel on stream-aware roots. `emitReleaseStreamInstallInfo(true, …)` / `emitUsingLockFile` via **`progressInfo`**. **Do not** emit Ignoring release-stream on this path.
- Constant `enginesapi.EngineOptionsReleaseStream` (`relstream`) matches apack placeholder; `apack_engine` strips before Conan CLI.
- Tests: `TestInstallRecipeSiblingLockAppliesReleaseStream` (relstream set + Using message + Using lock file). Other: `TestUpdateRecipeEarlyGatesAndRelstream`, `TestInstallRecipeDoesNotSetRelstream` (legacy no stream), `TestInstallRecipeSetsRelstreamWhenStreamPresent`, `TestSetReleaseStreamInEngineOptions`, `TestEmitReleaseStreamInstallInfo`.

### `slt update` Step 6 log (lock backup / restore)

- `UpdateRecipe` order: early gates → lint → backup sibling lock to `<recipe>.lock.bak` → install → delete `.bak` on success / restore lock on failure or cancel.
- Stale `.bak` is removed before rename. Lint failure leaves the sibling lock untouched. `--dry-run` unchanged (no backup).
- Tests: `TestUpdateRecipeBacksUpSiblingLockThenRestoresOnInstallFailure`, `TestUpdateRecipeRemovesLockBackupOnInstallSuccess`; lint/early-gate expectations updated for restore semantics.

### Recipe validation + `slt pkg add` implementation steps

Four-step slice (release-stream wins over lock-dev #13):

1. **Recipe validation** (installer allow-list; extensible per-installer property rules) — complete
2. **Lint** — lazy installer resolution + Conan-only package lint checks — complete
3. **`slt pkg add`** — CLI + `PkgAdd` orchestration — complete
4. **`slt pkg remove`** — CLI + `PkgRemove` orchestration — complete

#### Step 1: Recipe validation (`ReadRecipeContent`)

- Add `validateRecipePackage` / installer-type + installer-property dispatch (`recipe_validate.go`).
- Allowed when `installer` is set: lowercase `archive` | `conan`; unset OK. `p2` and other values fail parse.
- `validateArchiveRecipePackage` / `validateConanRecipePackage` are stubs for future Archive denies (`escape`, `channel`, …).
- Wire into `ReadRecipeContent` after version/ref defaults.
- **Status: complete**

#### Step 2: Lint lazy installer resolution

- When recipe `installer` is set, use it; otherwise lazy-load **manifest only** if some deps lack installer; resolve via `SearchManifestPackage` (`installerType`); else assume Conan.
- **No** pkg-types / `packages_types.json` (package type ≠ installer type).
- Package lint checks (version + channel) are **Conan only** after installer resolution; Archive / non-Conan are skipped.
- Hard-fail on manifest error when lookup is needed.
- **Status: complete** (updated: drop pkg-types)

#### Step 3: `slt pkg add`

- CLI + Core `PkgAdd` per Spec (recipe `.bak`, lint, lock bak + install; `--force` path).
- Shared early gates with update; shared `backupSiblingLockAndInstall` post-lint path.
- **Status: complete**

#### Step 4: `slt pkg remove`

- CLI + Core `PkgRemove` per Spec (recipe `.bak`, lint, lock bak + install; `--force` path).
- Matching: omitted version removes every entry for that id; version is exact string match (no ranges).
- Fail if nothing found; fail before save if `[dependency]` would be empty.
- Shared early gates with update; shared `backupSiblingLockAndInstall` post-lint path. No machine uninstall.
- **Status: complete**

### Recipe validation Step 1 log

- New `slt_core/commands/recipe_validate.go` with per-package / per-installer hooks.
- `ReadRecipeContent` collects unsupported-installer errors into `recipe is not valid:`.
- Tests: `TestValidateRecipePackage`, `TestReadRecipeContentRejectsUnsupportedInstaller`.

### Lint Step 2 log (lazy installer resolution)

- `collectPkgLintFindings` resolves installers via `resolvePkgLintInstallers` before Conan-only version and channel checks.
- Lazy path: load manifest (`readManifestFn`/`readManifest`) only when some deps lack `installer`.
- Resolution order: recipe installer → manifest `installerType` (`SearchManifestPackage`) → assume Conan. **No** pkg-types.
- Check 1 (patch-pinned exact version) and check 2 (channel) both skip non-Conan packages and packages with `escape=true`.
- Tests: `TestResolvePkgLintInstaller`, `TestPkgLintInstallerResolutionLazy`; update/dry-run fixtures set explicit `installer` where install stubs share `readManifestFn`.

### `slt pkg add` Step 3 log

- CLI: `slt pkg add <id>[/<version>]` with `-f`, `--force`, `--escape`, `--engine`, global `--json`; default recipe `<cwd>/pkg.slt`; missing file errors before Core.
- Core `PkgAdd`: early gates → optional recipe `.bak` → append dep + `SaveRecipeFile` → `PkgLint` → delete recipe `.bak` / restore on lint fail → `backupSiblingLockAndInstall` (same as update, including `relstream`).
- `--engine` must be `archive` or `conan`; omitted → installer unset. Default version `~`. Duplicate id → error.
- `UpdateRecipe` refactored to call shared `backupSiblingLockAndInstall`.
- Tests: `slt_cli/cmd/pkg_add_test.go`, `slt_core/commands/pkg_add_test.go`; CoreAPI mock regenerated.

### `slt pkg remove` Step 4 log

- CLI: `slt pkg remove <id>[/<version>]` with `-f`, `--force`, global `--json`; no `--escape` / `--engine`; default recipe `<cwd>/pkg.slt`; missing file errors before Core.
- Core `PkgRemove`: early gates → find matches → fail if none or if remaining deps would be empty → optional recipe `.bak` → save remaining + `PkgLint` → delete recipe `.bak` / restore on lint fail → `backupSiblingLockAndInstall` (same as update, including `relstream`).
- Omitted version removes every entry for that id (including arrays). Version is exact `pkg.Version` string match.
- Install failure/cancel restores lock only; recipe keeps the removal. No machine uninstall.
- Tests: `slt_cli/cmd/pkg_remove_test.go`, `slt_core/commands/pkg_remove_test.go`; CoreAPI mock regenerated.

### `slt pkg upgrade` log

- CLI: `slt pkg upgrade` with `-f`, `--release-stream`, `--force`, global `--json`; no package arg; **no `--dry-run`** (not requested).
- Core `PkgUpgrade`: early gates (`version >= 1`, recipe must have non-empty `release-stream`) → manifest scan via `collectManifestReleaseStreamData` → target = flag or `metadata.PickLatestVersionString` → informational human messages (already-on-target / no dep changes) then **continue** lint + install → rewrite stream-aware deps to `version = "~"` when stream changes **or** already-on-target refresh-to-~ → save (**no recipe `.slt.bak`**; lock `.bak` via update path) → `PkgLint` → `backupSiblingLockAndInstall`.
- Metadata: exported `CompareVersionStrings` / `PickLatestVersionString`; `ArgReleaseStream`.
- Tests: `slt_cli/cmd/pkg_upgrade_test.go`, `slt_core/commands/pkg_upgrade_test.go`, `slt_core/metadata/version_compare_test.go`; CoreAPI mock updated.

### Core / CLI v1 completion log

- Early gates unified: `validateRecipeEarlyGates` modes Content / Update / DirectLockInstall (`common.go`).
- Install stream messaging: `Using release-stream` on no-lock **and** sibling lock v2 when stream non-empty; `Using lock file` on sibling lock v2; no Ignoring on lock-install.
- Doc aligned with: stream applied for channel on lock-install; lock still pins versions; escape via `\|escape`; upgrade refresh-to-~ when already on target; no upgrade `.slt.bak` / dry-run.
- Remaining outside Core/CLI implementation: ~~`conan_engine` `dependencies` escape profile behavior~~ → **implemented** (see § Escape + `escape_profile.go`). Install escape profile deferred.
- `slt list --json` (full id list, not `packageIds=true`): `{ "releaseStreams": [...], "packages": [...] }`. `packageIds=true` keeps bare `[]string` for web_server compat.

### Update dry-run baseline (investigation)

**Status:** implemented (`slt_core/commands/update_recipe_dry_run.go`).

Manual testing with `aiml.slt` (`release-stream = "2027-06"`) exposed a dry-run vs real-update mismatch:

| Command | Observed |
|---------|----------|
| `slt update --dry-run -f aiml.slt` | `aiml 3.1.0-alpha.6 → 3.1.0-alpha.3` (looked like a downgrade) |
| `slt update -f aiml.slt` | No package change |

**Why resolution is not wrong.** With a non-empty recipe stream, Conan resolves stream-aware packages on the stream **channel**. For `aiml`, the graph target was `3.1.0-alpha.3@silabs/2027-06`. That is a **different Conan identity** from `3.1.0-alpha.6@silabs` (no channel). Both can legitimately coexist in the local cache and in `local.json` (`slt locate aiml --all`).

**Why real update did nothing.** The install path skips reinstall when the resolved ref is already on disk. Alpha.3 on `@silabs/2027-06` was already installed; alpha.6 on `@silabs` is irrelevant to this stream-scoped update.

**Why dry-run lied (before fix).** Dry-run built the “from” side by querying each engine’s `GetInstalledPackages()` and matching baseline entries **by package id** (with id-only fallback). When multiple locals share an id (different channels), baseline could pick the wrong row — e.g. alpha.6 as “installed” while resolution targeted alpha.3 on the stream channel → false downgrade in the diff.

**Approaches considered**

| Approach | Outcome |
|----------|---------|
| **A — Unchanged (preferred)** | If resolved target coordinates exist in `local.json`, treat as already installed → show **Unchanged**. Light change; matches real update skip behavior. **Implemented.** |
| B — Full install simulation | Reuse install’s installed-package collection from engine deps map. Correct but heavier; reverted in favor of A. |
| C — Resolution-only | Compare Conan output to locals by id only. **Insufficient** on multi-stream setups (this bug). |

**Implementation (Approach A)**

1. `UpdateRecipeDryRun` reads **`util.ReadLocals()`** instead of per-engine `GetInstalledPackages()`.
2. `buildUpdateDryRunBaseline` calls **`findLocalMatchingResolvedTarget`** before id/key fallback:
   - **Conan:** match id + version + user + channel (revision stripped from ref; default user `silabs` when channel is set).
   - **Archive:** match id + version + installer type.
3. When a match exists, that `local.json` entry becomes the dry-run baseline → diff shows **Unchanged** for that package.

**Verification**

- Core unit test: `TestBuildUpdateDryRunBaselineResolvedAlreadyInstalled` (locals: alpha.6 `@silabs` + alpha.3 `@silabs/2027-06`; resolved: alpha.3 on stream → unchanged).
- Manual: rebuild `slt`, then `slt update --dry-run -f aiml.slt` → `aiml 3.1.0-alpha.3` under **Unchanged Packages**, not alpha.6 → alpha.3.

### Update dry-run baseline log

- `UpdateRecipeDryRun`: baseline from `util.ReadLocals()` instead of per-engine `GetInstalledPackages()`.
- `buildUpdateDryRunBaseline` + `findLocalMatchingResolvedTarget`: match resolved Conan coordinates (id/version/user/channel) or archive id/version/installer against `local.json`; already-installed target → Unchanged in diff.
- Tests: `TestBuildUpdateDryRunBaselineResolvedAlreadyInstalled`; dry-run tests mock `ReadLocals`.

### `conan_engine` escape (`dependencies`) — implementation log

**Status:** implemented (`slt_engines/conan_engine/cmd/escape_profile.go`, wired from `dependencies.go`).

- `FLAG_ESCAPE`; collect escaped refs from `--ref` / `--id` / `--id-file` inputs only.
- Active profile = `--profile` if set, else **`default`**; `BuildConanSltDependenciesCmd` always passes `--profile` (mirror install).
- Backup profile → append `[replace_requires]` / `[replace_tool_requires]` lines (`pkg/*@*/*: <ref>`; RHS via `getPkgId` / `VersionConversion`) → run Conan → restore (`defer`).
- Full-line dedupe; no-op when no `\|escape` refs; `\|escape` not written into generated `.py` (flags excluded from `getPkgId()`).
- Tests: `escape_profile_test.go`; updated `BuildConanSltDependenciesCmd` expectations.

### `conan_engine` escape (`dependencies`) — engine owner notes

**Status:** specified; not implemented in this Core/CLI plan.

Summary of the agreed contract (full detail in Spec § Escape the release stream):

| Topic | Decision |
|-------|----------|
| Command | `conan_engine` **`dependencies` only** (install out of scope v1) |
| Input | SLT refs may include `\|escape` (and optionally `\|tool-requires`) |
| Profile target | Active profile = `--profile` if passed into `conan_engine dependencies`; else **`default`** (engine must pass `--profile default` to Conan, like `install`). Escape patches that file only (`profiles/default` or `profiles/<name>`). No OS/arch-specific escape logic. |
| Profile edit | Backup → add lines to `[replace_requires]` / `[replace_tool_requires]` → run resolve with that `--profile` → restore backup |
| Line form | `pkg/*@*/*: <ref-without-SLT-flags>` |
| Dedupe | Exact **full line** match only (v1) |
| Generated `.py` | No `\|escape` in `requires` / `tool_requires` strings |
| No escape refs | No profile touch |
| No `release-stream` | Still emit replace lines when `\|escape` present |

---

## SLT identity

> Placed above **Manual test use cases** (that section stays last per file rule).

### Problem (brief)

Conan package identity is `name/version@user/channel`. Two installs can share the same `id`/`version` but differ by channel (e.g. `boards/1.2.0@silabs` vs `boards/1.2.0@silabs/2027-06`). They must **coexist** in the local cache and in SLT metadata.

Historically SLT treated **archive and Conan** as `id/version` for match / merge / uninstall / locate. On install, `mergeInstalledLocalPackages` replaced the existing local row when `id`+`version` matched, so installing a stream-aware package **overwrote** the non-stream (or other-channel) row in `local.json`. Uninstall `--all` then only knew about what remained in `local.json`; the other Conan recipe and often a `tools.json` path stayed behind, so `slt locate` still reported packages after a “successful” uninstall.

**Partial fix already in tree:** install merge and Conan uninstall engine refs use shared install identity (`metadata.InstallIdentity` / `SameInstallIdentity`) so both rows can be kept in `local.json` and Conan remove gets `@user[/channel]`. Most other call sites still match on `id`+`version` only — those must move to the same API or dual-stream metadata becomes unsafe (e.g. uninstalling one stream can wipe both local rows).

### Solution

Introduce a single **install identity** string per installed (or to-be-installed) package, and use it everywhere SLT decides “same package” vs “different package”: merge, uninstall engine refs, delete from `local.json`, locate, deps, update, etc.
From local.json, identity is built as:
Conan → normalize the stored ref (|flags and #revision stripped) → id/version@user or id/version@user/channel. If ref is missing, fall back to id/version.
Archive → id/version only (ref is ignored even if present).

API lives in `slt_core/metadata/install_identity.go`:

| Helper | Role |
|--------|------|
| `InstallIdentity` / `LocalPackage.InstallIdentity()` / `RecipePackage.InstallIdentity()` | Produce the canonical string |
| `NormalizeInstallRef` | Strip SLT `\|flags` and `#revision` from a stored `ref` (no-op for plain archive `id/version`) |
| `ParseInstallIdentity` | Parse CLI / engine strings into id, version, user, channel |
| `SameInstallIdentity` | Equality for merge / delete / dedupe |

**How identity is built**

- **Archive** — always `id/version` (Conan-looking `ref` fields are ignored).
- **Conan** — take the complete stored `ref`, normalize to `id/version@user` or `id/version@user/channel`. If `ref` is missing, fall back to `id/version` (legacy / incomplete rows only).

**Matching rules (intent)**

- Same identity → one install row (revisions/`#rev` and flags do not create a second identity).
- Different Conan user/channel with the same `id/version` → **two** identities → coexist in `local.json` and the Conan cache.
- Engine uninstall / remove uses that same string so Conan is told `…@user[/channel]`, not bare `id/version`.

Call sites must not invent a second matcher (e.g. `id`+`version` only). Until every path uses this API, dual-stream metadata remains unsafe in the remaining places (see Dev plan).

### Canonical install identity

| Engine | Identity string |
|--------|-----------------|
| **archive** | `id/version` |
| **conan** | `id/version@user` or `id/version@user/channel` |

Derived from the stored complete Conan `ref` (SLT always persists a full Conan `ref` on install). Strip `|flags` and `#revision` for matching. Same channel + new revision → **replace**. Different channel → **coexist**.

CLI (target behavior):

- `id` / `id/version` — keep working when **one** install identity matches; if multiple Conan streams share `id/version`, prefer **error + list identities** (safest) for mutating commands; `locate` may list all.
- `id/version@user` / `id/version@user/channel` — exact.
- `--all` — every identity present in `local.json`.

### `tools.json` (external)

`~/.silabs/tools.json` is shared outside SLT. Schema today: `id → [{version, path, type}, …]`. Multiple rows with the **same version and different paths** are already allowed; other tools typically need a path, not a Conan channel.

- **Do not** change top-level map keys to full Conan refs (breaking).
- Prefer keeping path-based rows; optional additive `ref` later only if a consumer must pick a stream.
- SLT stream truth stays in `local.json`; `tools.json` SLT-owned rows are a **projection** of local. SyncTools must not drop sibling stream paths on overwrite, and must not leave stale paths that local no longer claims. This requires a reconcile step (not yet implemented — see § 4 in the dev plan).

### Backward compatibility

Release-stream is not GA for end users yet. Existing Conan locals already carry a complete `ref` (`…@silabs…`). One row per `id/version` remains one identity after the change — no `local.json` migrator required for typical installs. Machines that already mixed channels (dev/sanity) may still have cache / `tools.json` orphans until a clean uninstall/reinstall.

### Dev plan

Shared rule: **one identity type, one parser, one matcher** — used for map keys, `IndexFunc`, delete, and dedupe. Do not special-case Conan only in install merge.

#### 1. `slt_core/metadata/install_identity.go` (foundation) — **done**

Added:

- `InstallIdentity(...)` / `LocalPackage.InstallIdentity()` / `RecipePackage.InstallIdentity()` — archive → `id/version`; Conan → normalize stored `ref` to `id/version@user[/channel]`.
- `ParseInstallIdentity(s)` — parse CLI / engine strings (`id`, `id/version`, `id/version@user`, `id/version@user/channel`).
- `SameInstallIdentity(a, b)` — equality used by merge / uninstall / locate / etc.
- `NormalizeInstallRef` — strip `|flags` and `#rev`.

Commands now use these helpers for Conan uninstall engine refs and install merge (`SameInstallIdentity`). Unit tests in `install_identity_test.go` (+ uninstall coverage still asserts `LocalPackage.InstallIdentity()`).

**Recipe-revision axis (added later — see “Recipe revision coexistence” below):**

- `InstallIdentityParts.Rrev` — recipe revision, captured by `ParseInstallIdentity` and rendered by `String()` as `…#rrev`.
- `InstallRefRevision(ref)` — extract the `#…` part; flags may precede it (`id/ver@user|force#rrev`).
- `SameInstallIdentityWithRevision(a, b)` — equality that treats different revisions as **distinct installs**.

`InstallIdentity()` / `NormalizeInstallRef` stay **revision-free** — that is what keeps a bare ref matching every installed revision.

Two matchers now coexist deliberately:

| Matcher | Revision | Use for |
|---|---|---|
| `SameInstallIdentity` | ignored | query matching — locate, uninstall, shortcuts; a bare ref must hit every installed revision |
| `SameInstallIdentityWithRevision` | significant | storage — deciding whether an incoming install replaces an existing `local.json` row |

#### 2. Install flow — **done**

- `mergeInstalledLocalPackages` uses **`SameInstallIdentityWithRevision`** for normal installs, so a second Conan recipe revision of the same `id/version@user` is kept as its own row instead of overwriting the sibling.
- Overwrite merge (`sameOverwriteMergeSlot`): archive still matches `Id` + `Overwrite` (version may change); Conan also requires the same user/channel so a sibling stream is not wiped.
- `setPackagesTypes` copies `Editable` / `PackageType` from locals via `SameInstallIdentity` (not bare `id`+`version`). Left **revision-free on purpose**: package type is a property of `id/version`, not of a recipe revision, and a revision-aware match here would make a newly resolved revision fall through to the `pkgTypes` lookup and risk “Cannot determine package type for orphan”.

#### 3. Uninstall flow (must-fix before dual rows are safe) — **done**

- `uninstallUpdateFiles` delete / reconcile uses **SameInstallIdentity** (uninstalling one Conan channel no longer removes the sibling local row).
- `findLocalPkgForRef` / `resolveLocalPkgForRef` / `addEffectiveRef` are identity-aware; dedupe key is install identity.
- CLI refs accept `id/version@user[/channel]` via `ParseInstallIdentity`. Bare `id` / `id/version` errors with a listed identity set when multiple streams match.
- `--all` already keyed by install identity; `removeAndUpdateShortcuts` matches the same way (Conan `@user/channel` refs work).

#### 4. Locate + SyncTools — **Locate done; SyncTools reverted, no longer needed for `#rrev`**

**Locate (done):**

- `doSearch` / `locatePkgSatisfiesRef`: `ParseInstallIdentity`; bare `id`/`id/version` returns **all** matching rows (including sibling channels); `@user[/channel]` is exact.
- `doLocate` enrich: bind tools → local via Id+Version+**Path** (or `SameInstallIdentity`), not Id+Version alone.
- ~~`--latest`: latest **per stream**~~ **Reverted:** the latest-filter groups by **bare `Id`** for every installer type. Per-stream grouping made `slt locate <id>` (without `--all`) and `slt where <id>` return one row *per stream*, breaking their single-result contract — e.g. `aiml` returned both `3.1.0-alpha.3@silabs/2027-06` and `3.1.0-alpha.7@silabs`. Sibling streams now compete on version, so `3.1.0-alpha.7` wins; `--all` bypasses the filter and still shows every stream.
  - The channel is a **stream id, not a version** — never prefer `@silabs/2027-06` over `@silabs` just because the stream name looks newer.
  - Archive is unaffected: the old key already returned bare `Id` for non-Conan packages.
  - `locateStreamKey` was removed (no remaining callers).
  - **Open — equal-version ties.** When two rows share the highest version, the first encountered wins (input order from `local.json`), with no stream preference. Newly reachable in two ways: same version in two streams, and two `#rrev` rows of one version. A deliberate tie-break (slconf/release-stream context → channel-less → newest install) is still unimplemented.
  - **Open — explicit-version queries.** `locate`/`where` with an explicit `id/version` go through the `exactRefs` branch, which is deduped by install identity, so two streams at that exact version still return two rows.
  - Also affects `LocateApacks` when `locateAll` is false (it shares `coreLocate`); `doLocate`'s other callers (uninstall, launch, unregister, register) bypass the filter entirely.

**SyncTools (reverted — back to master):**

The upsert-by-path overwrite change was reverted. It replaced the master's whole-slice overwrite (`toolsPackages[addPkg.Id] = []ToolsPackage{single entry}`) with a path-scoped upsert (find by path → update; not found → append). The intent was to preserve a dual-stream sibling when overwriting, but the side effect was that reinstalls of the **same** identity with a new Conan `#rrev` (different `p\…` folder) **appended** instead of replacing — creating ~20 stale-path orphan rows in `tools.json` while `local.json` only kept one row per identity. That made tools.json drift from local.json.

**Root cause:** SyncTools only receives `addedPkgs` / `removedPkgs` deltas. On a same-identity reinstall (new `#rrev`), local replaces the row (same identity, new path). The old path is never in `removedPkgs` because it wasn't explicitly uninstalled — so SyncTools has no signal to drop it.

**Design constraint for the real fix:**

- `tools.json` is a **projection** of `local.json` for SLT-owned rows. The SLT part of tools must match local 100%.
- Foreign rows (other products' tools) must not be touched.
- The fix should be a **reconcile** step: after processing add/remove deltas, walk SLT-owned tools rows and remove any whose path is not in current `local.json`. An SLT-owned row = path under SLT install roots (e.g. `…/slt/installs/…`) or any path present in `local.json`.
- Do **not** wipe the entire slice for an id on overwrite (kills dual-stream siblings). Do **not** key tools on `#rrev` (archive has none; path already discriminates Conan folders).
- This reconcile approach also fixes any other source of drift (repair, migrate, partial failure) — not just the `#rrev` case.

**Superseded for the `#rrev` case:** fixed from the `local.json` side instead — see “Recipe revision coexistence”. `SyncTools` needs **no change**: its append-on-new-path behaviour became correct once `local.json` keeps a row per revision. A reconcile pass remains the right answer for *other* drift sources (repair, migrate, partial failure).

### Recipe revision coexistence (`#rrev` as a second identity axis)

**Not a release-stream/channel case.** Both rows are `board_drivers/1.0.0@silabs` — same user, no channel. Channels cannot express this; only the recipe revision can.

**Repro (clean env, `~/.silabs` removed first):**

| Step | Command | Resolves | Revision | Cache folder |
|---|---|---|---|---|
| 1 | `install -f multiple_forces.slt` | `base_sdk/2025.12.1` | `c71c5dd2…` | `board095a7fab73021` |
| 2 | `install --check-updates=false -f multiple_forces.slt` | unchanged | `c71c5dd2…` | — (no-op) |
| 3 | `install -f slconf.slt` | `base_sdk/2025.12.0` | `049d5c5e…` | `boarde5f6e0a94b744` |

Before the fix: `tools.json` = both rows, `local.json` = step 3's row only.

**Why both are legitimate:** each `base_sdk` version pins its own `board_drivers/1.0.0@silabs` revision. Neither supersedes the other — re-running step 1 resolves `c71c5dd2…` again. Both folders exist and both are referenced, so hiding either from `slt locate` is a bug.

**Fix:** `mergeInstalledLocalPackages` matches with `SameInstallIdentityWithRevision`, so `local.json` keeps one row per revision. `locate` needs no change (it already prints `Reference`; the ref-less row previously seen in its output was a `tools.json`-only orphan — an enrichment gap, not a display gap). `tools.json` needs no new field: `path` already discriminates revisions.

#### Uninstall: known limitation (accepted for now)

**Decision:** uninstall keeps removing by **bare ref**, which makes Conan drop *all* recipe revisions of `id/version@user`. Per-revision uninstall is deliberately out of scope; add it later if a use case appears.

This stays self-consistent only because the delete path is revision-**free**:

- `uninstallUpdateFiles` matches with `SameInstallIdentity` + `slices.DeleteFunc`, so **all** rows sharing the identity are dropped from `local.json` — mirroring Conan removing all revisions.
- `distinctInstallIdentities` sees sibling revisions as **one** identity, so a bare `id` does not raise a false ambiguity error.

Cases to be aware of:

1. **`resolveLocalPkgForRef` returns only the first match.** With two revisions sharing an identity, the `parts.User != ""` loop returns whichever row comes first, so `allUninstalledPackages` holds one row while two are actually removed. Harmless today (the delete is identity-wide), but any future per-revision uninstall must resolve the full set instead.
2. **`SyncTools` receives only that one row as `removedPkgs`.** Removal there is keyed by version + exact path, so the sibling revision's `tools.json` row is not matched by the delta; it is cleaned up only by the later `OSIsNotExist` sweep, because Conan deleted both cache folders. Correct in practice, but dependent on that sweep — a reconcile pass would make it robust.
3. **`parts.String()` now carries `#rrev`, `InstallIdentity()` does not.** `resolveLocalPkgForRef` compares the two (`want := parts.String()` vs `candidates[i].InstallIdentity()`). A user-typed ref normally has no revision, so `Rrev` is empty and the comparison is unchanged. But a revision-qualified CLI ref (`slt uninstall id/ver@user#rrev`) would build `want` **with** the revision, match nothing, and fail with “has no local installation matching”. Accepted for now; fix together with per-revision uninstall.

#### Open: unbounded row growth

`slt install` without an explicit `#rrev` always resolves to latest, so every upstream republish of the same version now **adds** a row rather than replacing one. Bare-ref uninstall clears them all, so it is recoverable, but rows and cache folders accumulate silently until then. Accepted deliberately; the eventual answer is reference-counted pruning (drop a revision when no recipe or lock still pins it), not a narrower identity.

#### 5. Dependency resolution — **deferred (do not touch for now)**

**Decision:** leave dependency-resolution code unchanged. Install identity is for **installed** packages (`local.json` merge / uninstall / locate / SyncTools). Dependency graph nodes are **packages to be installed**; wiring `InstallIdentity` into resolve was judged too risky while the install flow already works in testing.

Possible follow-ups later (not now): `Dependency.Equal` ignores `Reference`; `addNewRecipePkg` / `FindDependency` / `findRef` may collapse sibling channels — revisit only if a concrete dual-stream resolve bug appears.

#### 6. Update / unregister / lock — **later**

- `pickLatestVersion` and update attribution: do not collapse by `Id` alone across channels.
- Unregister local remove map: key by install identity (`IdVersion()` today removes both streams).
- Lock update identity / “unchanged” checks: include Conan user/channel (or full install identity), not version alone when `ref` differs.

#### 7. CLI / UX

- Thin commands keep passing strings; Core parses via `ParseInstallIdentity`.
- Document ambiguous `id/version` when two streams exist (error + list for mutating commands).
- Human output: prefer printing install identity (or `ref`) so channels are visible.

#### 8. Verification

- Unit tests per area above.
- Sanity: `test_slt.sh` through install (incl. release-stream) → `uninstall --all` → `locate --all` expects empty / error (no `tools.json` orphans for uninstalled streams).
- Manual: two channels of same `id/version` in `local.json`; uninstall one; other remains; `--all` clears both.

#### Suggested implementation order

1. ~~`metadata/install_identity.go` + tests; migrate existing `commands` helpers.~~ **done**
2. ~~Install flow (merge overwrite slot + `setPackagesTypes`).~~ **done**
3. ~~Uninstall metadata match (`uninstallUpdateFiles` + resolve/dedupe).~~ **done**
4. ~~Locate~~ **done**; SyncTools — **reverted**, needs reconcile approach (see § 4 above).
5. ~~Dependency leftovers~~ — **deferred**.
6. Update / unregister / lock — **later**.
7. CLI ambiguity + docs; sanity re-run.

## Manual test use cases

> **Keep this section last** in this file. Add new Spec / implementation notes above it.

Use-case checklist for Core/CLI release-stream manual verification (not step-by-step). Engine-owner escape profile checks are listed as smoke / engine-owned where noted.

### Install (legacy / no stream)

1. `slt install -f pkg.slt` — recipe `version` 0/missing, **no** `release-stream`, **no** sibling lock → same as pre–release-stream (legacy).
2. `slt install -f pkg.slt` — version 0, **no** stream, sibling lock present (any schema) → basic install path; lock not used for resolve if schema `< 2`; no stream messages.
3. Direct `slt install pkg/version` (no recipe) → unaffected by release-stream.

### Install (stream, no sibling lock)

4. `slt install -f pkg.slt` — `version >= 1`, non-empty `release-stream`, **no** sibling lock → stream applied (`relstream` / per-pkg path); human shows `Using release-stream: <stream>`.
5. Same as (4) with `--json` → install succeeds; stream still applied; message via progress/log (not dumped into JSON result as a fake package list).
6. Recipe has `release-stream` key but `version = 0` → **fail** with message that stream requires `version >= 1`.
7. Recipe `version >= 1`, `release-stream = ""` / whitespace → **fail** (`release-stream is empty`).

### Install (sibling lock v2+)

8. `slt install -f pkg.slt` — non-empty stream + sibling lock schema `>= 2` → lock-install; versions from lock pins; **stream applied for channel** on stream-aware recipe roots (same per-pkg overwrite as no-lock); human: `Using release-stream: …` and `Using lock file: …` (not Ignoring).
9. Same as (8) with `--json` → lock-install; `relstream` set; messages via progress/log.
10. Sibling lock schema `< 2` + stream on recipe → **not** lock-install; stream **used** (like no-lock), may overwrite lock after success.
11. Lock-install + stream on recipe that **matches** lock pin channels (e.g. first install created lock under that stream) → 2nd install succeeds (Conan require `@user/<stream>` matches lock pins).
12. Lock-install + user changed recipe `release-stream` so it **differs** from channels in existing lock → expect resolve/install failure or mismatch; user should `slt update` / `slt pkg upgrade` to regenerate lock.

### Direct lock install

13. `slt install -f pkg.lock` with lock schema `>= 2` → rejected (direct lock install not allowed).
14. `slt install -f pkg.lock` with schema `< 2` (missing / `0` / `1`) → still allowed on the historical direct-lock path: install from the lock file itself (not sibling lock-install v2); lock schema version is preserved on rewrite.

### Update

15. `slt update -f pkg.slt` — `version >= 1`, non-empty stream, no sibling lock → lint → install with stream; `Using release-stream: …`.
16. Same with sibling lock → lock `.bak` → no-lock install with stream → success deletes `.bak`; fail/cancel restores lock.
17. `version` missing/`0` → fail early (`version >= 1`); lock untouched.
18. Present empty `release-stream` → fail at parse; lock untouched; `--force` does **not** bypass.
19. Omitted `release-stream` → lint error; without `--force` stop (lock untouched); with `--force` warn and continue **without** stream.
20. `slt update --dry-run -f pkg.slt` — same early gates + lint; sets stream on resolve when present; **does not** touch lock / `.bak`. Baseline from `local.json`: if resolved ref (incl. Conan user/channel) is already registered → **Unchanged** (not a version change). See § Update dry-run baseline — e.g. `aiml` with stream `2027-06` when both `alpha.6@silabs` and `alpha.3@silabs/2027-06` exist locally.
21. Update does **not** accept `.lock` as `-f`.

### Pkg lint

22. `slt pkg lint` — `version >= 1`, omitted stream → finding `release-stream is not set`.
23. Patch-pinned Conan exact (e.g. `1.2.3`) → version check finding; `escape=true` skips.
24. Recipe `channel` (or ref channel) equals top-level stream → channel finding; `escape=true` skips.
25. `version = 0` → skip all checks; human skip message; JSON ok empty.
26. `--checks none` / `--checks version,channel` / `--checks release-stream` behave as Spec.
27. `--force` → findings as warnings, exit 0.

### Pkg add / remove

28. `slt pkg add` — early gates `version >= 1`; omitted stream fails lint (unless `--force`); then lock `.bak` + install with stream when set.
29. `slt pkg add --escape` / `--engine archive|conan` write shapes; duplicate id fails.
30. Lint fail without `--force` → recipe restored from `.slt.bak`; lock untouched.
31. Install fail after successful lint → recipe keeps add; lock restored from `.lock.bak`.
32. `slt pkg remove` — match id / id/version; last dep cannot be removed; same bak/lint/install/stream behavior as add (no `--escape`/`--engine`).

### Pkg upgrade

33. Missing / empty recipe stream → fail (upgrade does not invent stream).
34. `--release-stream` omitted → target = latest from manifest; flag set → must exist in manifest or fail.
35. Already on target → info message; may still rewrite non-`~` stream-aware deps to `~` (v1); then lint + install (lock `.bak` via update path).
36. Stream change + stream-aware deps → set stream, rewrite to `~` only; `escape` skipped; missing id → warn; then lint + install.
37. No recipe `.slt.bak`; no `--dry-run`.
38. Human: `release-stream is set to <target>` when stream actually changed.

### List

39. `slt list` (human) → shows Release Streams + Packages.
40. `slt list --json` (no packageIds) → `{ "releaseStreams": [...], "packages": [...] }`.
41. `packageIds=true` / web-style list hop → still bare package-id `[]string` (compat).

### Cross-cutting / messaging

42. UI/daemon path (if available): `Using release-stream` / `Using lock file` appear via progress callbacks (not only CLI stdout). No Ignoring on sibling lock-install when stream is applied.
43. Lockfile after update/install does **not** contain `release-stream`.
44. Escaped dep (Core): `|escape` in ref path; no stream channel overwrite for that pkg; lint skips package checks.

### SiSDK grouping / `sdks.json`

45. LTS-only `simplicity-sdk` (tags, no `releaseStream`) → `sdks.json` group id = SDK version; GUI **Simplicity SDKs** card as today.
46. Stream `simplicity-sdk` (`releaseStream` set, even if LTS tags also present) → group id = stream; LTS tags ignored for that package.
47. Extension with `releaseStream` joins that one stream group; extension with only `sdkLtsTags` can still join several LTS groups.
48. Stream-only extension does **not** also appear as a flat SDK package in Package Manager (hidden like LTS-tagged pkgs).
49. Two `simplicity-sdk` versions, same stream → one group in `sdks.json`.

### Explicitly out of this plan (smoke only / engine owner)

50. `conan_engine` `dependencies` escape: always `--profile` (`default` if unset); patch that profile’s `[replace_requires]` / `[replace_tool_requires]` with `pkg/*@*/*` LHS; full-line dedupe; restore after run; no `|escape` in generated `.py` → engine owner (see § Escape).
51. Escape profile on `conan_engine` **install** → out of scope v1 (revisit if install still conflicts).
52. Archive denying `escape`/`channel` → skipped for v1.
