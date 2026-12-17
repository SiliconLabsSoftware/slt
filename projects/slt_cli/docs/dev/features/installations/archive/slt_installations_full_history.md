# Requirements

- This feature introduces the term **installation**: the set of SLT service files and folders under an Installation Directory.
- There can be multiple installations. Exactly one is **active** (used for all SLT operations: install, uninstall, locate, launch, and so on).
- The **default** installation path is the current SLT folder: `<user-home>/.silabs/slt`  
  Example: `C:\Users\egbaykov\.silabs\slt`.
- On first SLT run with no installations yet, that default folder is created and becomes the active installation.
- On first SLT run that supports this feature, if `<user-home>/.silabs/slt` already exists (upgrade), it is registered as the default installation, including whatever packages are already in it, and it is active.
- SLT lets the user list / add (create) / select (switch) / delete installations.
- This phase is **CLI only**. UI (Installation Page, list page) comes later; use cases may mention UI as future behavior.

## What is inside vs outside an installation

`<user-home>/.silabs/slt` is both the **default installation root** and the **global control directory**. Those two roles share a folder but not the same files.

Only the **default** folder mixes global (installation-independent) files with installation-dependent files. That mix exists for backward compatibility. A non-default installation directory contains **only** installation-dependent content.

**Installation-independent** (not deleted when the default installation is removed via `slt settings installation delete`; recreate/preserve if missing after an SLT-managed delete):

- `settings.toml` — global settings and the installation catalog
- `auth.json` / `auth.lock` — Salesforce login cache
- `core.lock` — global package/installations operation lock
- `daemon/` — global daemon state and lock
- `temp/` — existing Conan deps temp (`temp/deps.json`); keep the current location
- any future global service files in this folder

**Installation-dependent** (this is what `delete` of an install removes; for the default install this is a subset of `<user-home>/.silabs/slt`):

- `local.json` / `local.lock` (and transient `local.json.copy`)
- `assets/` — manifests, package types, GUI.zip, and similar
- `engines/` — engine binaries (`conan_engine`, and others), created on demand
- `installs/archive/`
- `installs/conan/`
- `installs/<future>/`
- `apack_registry.json` / `apack_registry.lock` (and transient `apack_registry.json.copy`)

**Outside `<user-home>/.silabs/slt` entirely:**

- logs (e.g. `<user-home>/.silabs/logs`)
- `tools.json` (e.g. `<user-home>/.silabs/tools.json`)
- `sdks.json` (e.g. `<user-home>/.silabs/sdks.json`)

**Remotes** (`[[remotes.sources]]` in global `settings.toml`) are global. They do not depend on which installation is active.

**Manual delete of `<user-home>/.silabs/slt`:** treated as **global cleanup**. Catalog and other installation records in `settings.toml` are lost. The user must `set` other install dirs again. SLT shall preserve installation-independent files (`settings.toml`, auth files, `core.lock`, `daemon/`, `temp/`) when SLT itself deletes or recreates the default installation; transient files are recreated when needed. Installation-dependent content including `engines/` **is** removed.

## `tools.json`

- There is always **one** `tools.json` on the host, **outside** the installation folder.
- SLT-owned rows are projected whenever the active installation changes and updated incrementally when packages in the active installation change.
- SLT-owned rows describe the **active** installation: `slt` executable plus tools/SDKs from that install, with paths into that installation. Rows owned by other Silicon Labs products are preserved.

## `sdks.json`

- There is one shared `<user-home>/.silabs/sdks.json`.
- Its SLT SDK content follows the active installation and is projected on installation switch/delete.

## Installation catalog

- SLT **remembers** every installation it created or selected, even if the user later deletes the folder on disk by hand.
- A missing folder is still on the list until `slt settings installation delete` removes it, or `set` recreates it.
- If the user `set`s a remembered path whose folder is gone: create a **new empty** installation at that path and make it **active** (use case 9).

## Path rules

- `list` and persisted catalog entries use **resolved absolute** paths.
- `set` and `delete` accept **absolute or relative** paths; resolve relative paths against the current working directory, then persist/print absolute paths.

### `set <path>` — create vs select

- If `<path>` (after resolve) is **already in the catalog** as an installation directory (it already ends with `slt`): **select** it as active. Do **not** append another `slt`.
- Otherwise **create**:
  - Always append a last segment `slt`, even if the given path already ends with `slt`.
  - Examples:
    - `set D:\work` → create/use `D:\work\slt`
    - `set D:\work\slt` when **not** in the catalog → create `D:\work\slt\slt`
    - `set D:\work\slt` when **in** the catalog → switch to `D:\work\slt`
  - The new installation becomes **active**.
  - Create `local.json` and the rest of the initial SLT file set under that folder.
  - If `D:\work` already has unrelated files, that is allowed; still create `D:\work\slt`.
- The previous installation’s files on disk stay unchanged.

### Overlap

- Fail `set` (create) if the new installation path **overlaps** any existing catalog path **either way**:
  - new path is inside an existing installation, or
  - an existing installation is inside the new path.
- Distinct roots are allowed (`C:\slt` and `D:\slt`).

### Writable

- Fail `set` (create) if the new installation folder is not writable.

### `delete <path>`

- The user must pass the **complete** installation directory, including `slt` at the end.
- SLT does **not** append `slt` on delete.
- Example: `delete D:\work` fails; `delete D:\work\slt` is the form to delete that installation.
- Path may be absolute or relative (then resolved to absolute).

## List order and which install becomes active after delete

- `slt settings installation list`: **active first**, then the others in **creation order**.
- After **deleting the active** installation: the **oldest remaining** installation (creation order) becomes active.
- Deleting a **non-active** installation is allowed without switching to it first.
- Deleting the **default** `<user-home>/.silabs/slt` is allowed.
- If **all** installations are removed: create a new **empty** default installation at `<user-home>/.silabs/slt` and make it active (even if that was the folder just deleted).

## Running check

- Before `set` (create or switch) and before `delete`, run the same **running-check** as `slt uninstall` (`ensureRunningProcessesStopped`): list processes from the **affected** install’s `local.json`; interactive: prompt to stop `[y/n]`; non-interactive/`--json`: stop without prompt; user **n** or stop failure: do not continue.


## Confirmation on delete

- `slt settings installation delete` supports `--force`.
- Ask for confirmation unless **`--force`** or **`--non-interactive`** is used or **`SLT_CI=true`**.

## Shortcuts and menu items

- Desktop shortcuts, Start Menu / application menu, and `tools.json` always reflect the **active** installation.
- Switching to an empty install removes previous launchers; switching back restores launchers for packages in that install.
- Implementation of launcher create/remove/retarget is owned separately. This feature must **define any new Shortcuts manager API** needed so `set` / `delete` can refresh launchers; the shortcut implementation itself is not this task.

## Scope of this phase

- Implement CLI: `slt settings installation list | set | delete`.
- UI flows in the use cases are out of scope until after CLI.

See use cases below for the operator-facing stories.

# Use Cases

## 1. Fresh SLT installation

**Precondition:** No previous installation.

**Best course of action:**

User launches SLT (UI or CLI) for the first time after installation:

- Active installation is `<user-home>/.silabs/slt`.

## 2. Install some packages into default installation

**Precondition:** No previous installation (or only the empty default exists).

**Best course of action:**

Using CLI or UI, the user installs two packages: **v6** and **Simplicity-Sdk**.

- v6 (archive package) is installed at `<user-home>/.silabs/slt/installs/archive/<v6 special folder>`.
- Simplicity-Sdk (Conan package) is installed at `<user-home>/.silabs/slt/installs/conan/<sdk special folder>`.
- "Simplicity Studio" shortcut and "Silicon Labs" Application menu with "Simplicity Studio" item are created.
- `tools.json` (e.g. `<user-home>/.silabs/tools.json`) contains:
  - `slt` executable
  - `v6`
  - `sisdk`

## 3. Setup new installations

**Precondition:** Use case 2 is completed.

**Best course of action:**

Via CLI, the user types:

```shell
slt settings installation set <path to a new installation directory>
```

Via SLT UI (later), the user goes to the Installation Page and sets the new install folder.

- Run uninstall-style process handling for the current active installation; continue only if no processes remain.
- If `<path>` (after resolve and, for create, after appending `slt`) is already in the catalog, see use case 6 (switch).
- Otherwise create:
  - Fail if the new path overlaps any existing installation either way.
  - Fail if the new install folder is not writable.
  - Always append `slt`: complete path is `<path to a new installation folder>/slt`.
  - Create an empty `local.json`; assets and engine homes are created on first use.
- Previous SLT installation on disk remains unchanged.
- Previous shortcuts and menu items are removed (new install is empty).
- `tools.json` contains only the `slt` executable.

## 4. List installations

**Precondition:** Use case 3 is completed.

**Best course of action:**

Via CLI, the user types:

```shell
slt settings installation list
```

- Lists all remembered installations as absolute paths; active on top, the rest in creation order:

```text
<path to a new installation folder>/slt - active
<user-home>/.silabs/slt
```

Via SLT UI (later): some page shall present the installations.

## 5. Install some packages into new directory

**Precondition:** Use case 3 is completed.

**Best course of action:**

Using CLI or UI, the user installs two packages: **v6** and **Simplicity-Sdk**.

- v6 is installed at `<path to a new installation folder>/slt/installs/archive/<v6 special folder>`.
- Simplicity-Sdk is installed at `<path to a new installation folder>/slt/installs/conan/<sdk special folder>`.
- "Simplicity Studio" shortcut and "Silicon Labs" Application menu item point to packages in the **active** installation.
- `tools.json` is rewritten for the active installation:
  - `slt` executable
  - `v6`, path under the new installation
  - `sisdk`, path under the new installation

## 6. Switch install directory

**Precondition:** Use case 5 is completed.

**Best course of action:**

Using CLI (`slt settings installation set <user-home>/.silabs/slt`) or UI (later), the user selects the default installation.

- Run uninstall-style process handling for the current active installation; continue only if no processes remain.
- `<path to a new installation folder>/slt` on disk remains unchanged.
- `<user-home>/.silabs/slt` is active.
- `slt locate` (and later SLT UI) lists packages of the active installation.
- Shortcuts and menu match the active installation.
- `tools.json` is rewritten for the active installation.

## 7. Delete entire installation

**Precondition:** Use case 6 is completed. More than one installation exists. Delete may target the **active** or a **non-active** install; deleting default is allowed.

**Best course of action:**

```shell
slt settings installation delete <absolute or relative path ending in slt> [--force]
```

- Path must already include `slt`; SLT does not append it.
- Confirm unless `--force` / `--non-interactive` or `SLT_CI=true`.
- Run uninstall-style process handling using `local.json` from the installation being deleted; continue only if no processes remain.
- The installation directory is completely removed from disk and from the catalog.
- If the deleted install was active: oldest remaining installation (creation order) becomes active.
- If the catalog is empty: create empty default `<user-home>/.silabs/slt` and make it active.
- Shortcuts/menu and `tools.json` match the (possibly new) active installation.

## 8. Shortcuts and menu items update

**Precondition:**

- Installation 1 is active and contains:
  - `app1` and `app2` packages
  - `app1` shortcut
  - `app2` shortcut
  - "Silicon Labs" menu with `app1` and `app2` items

**Best course of action:**

User creates Installation 2:

- Installation 2 becomes active.
- All icons and shortcuts from Installation 1 are gone.
- `tools.json` contains the `slt` executable only.

User switches to Installation 1:

- `app1` and `app2` shortcuts and menu items are restored.
- `tools.json` contains `app1`, `app2`, and the `slt` executable.

User switches to Installation 2:

- All icons and shortcuts are gone.
- `tools.json` contains the `slt` executable only.

`slt install v6` (Installation 2 still active):

- "Simplicity Studio" shortcut and menu is created for Installation 2.
- `tools.json` contains `v6` and the `slt` executable only (not `app1` / `app2`; those remain in Installation 1).

## 9. Unavailable installation

**Precondition:**

- Two installations in the catalog:
  - Installation 1 — active
  - Installation 2

**Best course of action:**

- User **manually** deletes the Installation 2 folder on disk. It remains in the catalog.
- User `set`s Installation 2:
  - Run uninstall-style process handling on current active Installation 1; continue only if no processes remain.
  - New empty installation is created at the Installation 2 path.
  - It becomes **active**.
  - Previous shortcuts/icons (from Installation 1) are gone.
  - `tools.json` contains the `slt` executable only.

## 10. SLT installation CLI command

`slt settings installation` operates installations (this phase):

- `slt settings installation list` — list remembered installations as absolute paths; active highlighted / listed first; remaining in creation order.
- `slt settings installation set <path>` — create or select:
  - Resolve relative paths; persist absolute.
  - Run uninstall-style process handling; stop on refusal/failure.
  - Select if the resolved path is already a catalog installation (path includes `slt`); it becomes active; do not append `slt`.
  - Else create: always append `slt`; overlap and writable checks; new install becomes active; rewrite `tools.json`; refresh shortcuts via Shortcuts manager API.
- `slt settings installation delete <path> [--force]` — delete:
  - Path must include `slt` (no append).
  - Confirm unless `--force` / `--non-interactive` or `SLT_CI=true`.
  - Run uninstall-style process handling using the target installation's `local.json`; stop on refusal/failure.
  - Remove folder/content first, then catalog entry; if it was active, activate oldest remaining; if none, recreate empty default; project `tools.json`/`sdks.json`; refresh shortcuts.

# Detailed design

This section is the implementation reference. The numbered discussion below preserves the decisions and their rationale.

## 1. Terminology and invariants

- **Global SLT directory:** fixed `<user-home>/.silabs/slt`, returned by `GlobalSltDir()`.
- **Installation directory:** one catalogued local directory containing package state.
- **Default installation:** installation content colocated with the global directory at `<user-home>/.silabs/slt`.
- **Active installation:** the single catalog entry used by package, asset, locate, launch, and engine operations; returned by `SltDir()`.
- Multiple installations may be remembered, but exactly one is active.
- Package operations and installation mutations are globally serialized.
- Global control data is not part of the default installation's deletable content.

## 2. Filesystem ownership

### Global control data

Stored under `GlobalSltDir()` and preserved when SLT deletes the default installation:

```text
<user-home>/.silabs/slt/
  settings.toml
  auth.json
  auth.lock
  core.lock
  daemon/
    daemon.lock
  temp/
    deps.json
```

`auth.json` may not exist before login and lock files may be transient. “Preserve” means default-install deletion must not target these paths.

Only this default folder also contains installation-dependent files (backward compatibility).

### Per-installation data

```text
<installation>/
  local.json
  local.lock
  apack_registry.json
  apack_registry.lock
  assets/
  engines/
  installs/
    archive/
    conan/
    <future>/
```

A newly created installation initially needs only an empty `local.json`. Assets, engines, and engine homes (`installs/`) are created on first use. Do not copy `engines/` from another installation.

For a non-default installation, delete removes the complete catalogued installation directory. For the default installation, delete removes all installation-dependent content (`local.json`, `apack_registry.json`, `assets/`, `engines/`, `installs/`); it preserves installation-independent files sharing that directory.

### Shared files outside an installation

```text
<user-home>/.silabs/
  tools.json
  sdks.json
  logs/slt/
```

Resolve `tools.json` and `sdks.json` from `filepath.Dir(GlobalSltDir())`, never from `filepath.Dir(SltDir())`.

`slt.ini` / `slt_default.ini` are not installation data. Keep the existing search in the `slt` executable directory, `sltFolder+"/../.."`, and `sltFolder+"/../../.."`. Do not search under `SltDir()`. Stop using `slt_template.ini` (leave the code in place, unused).

## 3. Catalog schema and settings integration

Use the current `slt_libs/settings` architecture: strict typed validation,
comment-preserving mutation, and atomic persistence. Do not add an independent
TOML writer.

### Installation compatibility with strict generic settings

`settings.toml` remains strict for generic `slt_libs/settings` consumers, as
its header states: generic reads and mutations reject every undeclared key.
The installations section is the narrow compatibility exception because it
must adopt an existing default installation without letting unrelated legacy
or future settings prevent `SltDir()` resolution.

- `EnsureInstallations`, `LoadInstallations`, and `SetInstallations` parse the
  file and validate only `[installations]`; they reject unknown keys within
  that namespace, such as `installations.typo`.
- Those helpers preserve unrelated bytes verbatim and atomically append or
  replace only `[installations]`. A valid legacy `[install]` /
  `check_updates` section, or any future unrelated section, must not prevent
  catalog migration, catalog updates, or `SltDir()` resolution. This includes
  unrelated TOML multi-line strings.
- The generic settings APIs retain their full-file strict validation. Other
  features that use them continue to reject undeclared settings according to
  the published schema contract.
- Add compatibility tests containing legacy `[install]` and arbitrary future
  sections, covering migration, catalog loading, and catalog replacement.

```toml
[installations]
active = "D:\\work\\slt"

[[installations.entries]]
path = "C:\\Users\\me\\.silabs\\slt"

[[installations.entries]]
path = "D:\\work\\slt"
```

- Entry order is creation order.
- `active` must be non-empty and identify exactly one entry after normalization.
- Remotes remain a separate global section in the same file.
- Add the installations settings section in `slt_libs/settings`.
- Add `slt_libs/installations` with `api.go`, implementation, and generated mock.
- The installations API owns catalog read/list/select/add/remove and path/catalog validation. Core owns operation orchestration.

### First-run migration

When `settings.toml` has no installations section:

1. Preserve all existing settings, including remotes.
2. Add normalized `GlobalSltDir()` as the first entry.
3. Set it active.
4. Do not modify existing `local.json`, assets, engines, or installed packages.

Manual deletion of all of `GlobalSltDir()` is global cleanup: catalog, auth metadata, and installation knowledge may be lost. Other installation directories remain on disk and must be added again with `set`.

### Catalog repair

On catalog load:

1. Normalize paths.
2. Remove duplicate entries, keeping the first.
3. If a valid local `active` path is missing from entries, append it.
4. Fail if `active` is missing/empty, cannot be normalized/validated, or distinct entries overlap.

Persist successful repairs atomically.

## 4. Path model

Every `set` and `delete` argument:

1. Resolve relative paths against the current working directory.
2. Convert to a cleaned, native-separator, absolute path.
3. Require a local filesystem path.
4. Reject OS-specific non-local aliases: on Windows, UNC/network paths and
   junctions; on every platform, symlinks and equivalent aliases. Do not apply
   a Windows UNC rule on Linux or macOS.
5. Compare using the host filesystem's path semantics: case-insensitively on
   Windows; case-sensitively on Linux and macOS unless a future platform
   identity implementation establishes a different filesystem-specific rule.

For `set`:

- First compare the normalized argument with catalog entries. Exact match means **select** and no suffix is appended.
- Otherwise it means **create**: always append a final `slt`, normalize again, then validate.
- Reject a new path if it is inside an existing install or contains an existing install.
- Reject a non-writable destination.

For `delete`:

- The supplied relative or absolute path is the complete installation path and must include the final `slt`; never append it.
- Require an exact normalized catalog match. A path merely ending in `slt` is insufficient.
- If no entry matches, return an error without touching disk.

## 5. Util and active-directory behavior

Extend `UtilAPI` with `GlobalSltDir()`.

- `GlobalSltDir()` returns fixed `<user-home>/.silabs/slt`.
- `SltDir()` returns the catalog-validated `[installations].active` value.
- `SltDir()` must not retain a stale first active path for the process
  lifetime. It may use the shared installations cache when that cache reliably
  invalidates on local and external settings changes.

This is required for the long-running daemon: a CLI process may change the active installation while the daemon continues serving requests. Both singleton and per-operation Core instances must observe the next catalog value when they call `SltDir()`.

An implementation may cache parsed settings only if it reliably invalidates on external file changes; correctness must not depend on Core recreation.

## 6. Public APIs and package boundaries

Core adds thin orchestration methods:

```go
InstallationList(args Args)
InstallationSet(args Args)
InstallationDelete(args Args)
```

Final Go return types should follow existing Core/CLI conventions and support both text and JSON rendering. Cobra code performs argument parsing, interactive confirmation, and output only.

Existing `ShortcutsManagerAPI` methods remain unchanged. Add:

```go
ReconcileInstallationShortcuts(
    previousPkgs []metadata.LocalPackage,
    activePkgs []metadata.LocalPackage,
) error
```

The method removes launchers recorded by the previous install and creates launchers for the new active install using existing latest-version/tag rules. It supports empty slices. It updates active locals; Core handles persistence of previous locals if cleared shortcut fields must be saved. Do not call it when deleting a non-active installation.

## 7. Global locking and concurrency

Move the existing `core.lock` path to:

```text
GlobalSltDir()/core.lock
```

Reuse `lockCoreFn` for package install/uninstall and installation set/delete. One global lock ensures two SLT processes cannot mutate different active trees or the catalog in parallel.

`tools.json` is shared with non-SLT products. Keep the existing SLT-side `tools.json.lock`, but do not claim it is a cross-product lock.

The CLI normally starts incremental `SyncTools(nil, nil)` asynchronously. For `slt settings installation *`, skip this startup sync. `set` and active `delete` perform the authoritative full projection after catalog mutation; allowing an old-active startup sync to finish later could restore stale rows.

## 8. Discovery-file projection

Keep existing fast incremental paths on **CoreAPI** for ordinary startup/package changes:

- `SyncTools`
- `SyncSDKs`
- `GetSDKs` (read without writing)

Do not expose installation projections on CoreAPI. `InstallationSet` / `InstallationDelete` (later Core methods) call unexported helpers after catalog commit:

- `syncToolsInstallation` (optional stale roots for delete)
- `syncSDKsInstallation`

The projection rebuilds SLT-owned discovery state from the active installation. It removes rows belonging to the previous SLT installation even when their package paths still exist.

`tools.json` can contain rows owned by other Silicon Labs products. Preserve foreign rows; never replace the entire file. `sdks.json` content follows the active SLT installation and remains at its current shared location.

## 9. Engines, assets, and hard-coded paths

- Engine binaries are installation-dependent at `<SltDir()>/engines`. Engine Manager installs into the active installation only, on demand. It does not track other installations.
- Before every Conan-engine invocation, Engine Manager sets `SLT_CONAN_HOME=<SltDir()>/installs/conan` on the child process; do not change `GetConanHomeDir()` / `GetUserHomeDir()`.
- Before every Archive-engine invocation, call Wing `SetDownloadCacheDirectory` with `<SltDir()>/` plus `archiveCacheFolder` (normally `installs/archive`). It must configure both Wing cache accessors; Wing-Go global Silabs roots remain unchanged.
- Asset APIs continue using `<SltDir()>/assets`; they create the directory on sync. No dedicated assets changes.
- `apack_registry.json` follows the active installation.

Setup must occur for every invocation and must not be cached at daemon startup. A dedicated Engine Manager / apack workstream covers cache invalidation if process-global engine/apack state is stale after an active switch (**57**).

Perform a separate repository-wide path audit. Every hard-coded `.silabs/slt`, `engines`, assets, remotes-copy, cache, and temporary dependency path must be classified as global or active-install data and changed to the appropriate accessor.

## 10. Auth, daemon, and web server

Authentication is one Salesforce session per machine/user:

- OS keyring service `slt-oauth` remains global.
- `auth.json` and `auth.lock` use `GlobalSltDir()`.
- No login/logout, keyring rebinding, or `RemoteLogin` is triggered by installation switch.
- Preserve auth files when deleting default-install content.

The next restricted Conan operation authenticates its active Conan home through the existing `ensureRemoteAuth` flow using the global token.

Daemon state is global:

- `daemon/` and `daemon.lock` use `GlobalSltDir()`.
- Logs remain outside installations.
- `slt daemon` hosts `slt_web_server` in a long-lived child process.

The web server does not create a new Core for every request: list/locate/launch/running and related operations reuse a service Core; install/uninstall/update create progress-scoped Cores. This is safe only because `SltDir()` reads the current active catalog value rather than retaining the path from daemon start.

GUI.zip is synchronized through the assets library and therefore follows active `SltDir()`.

## 11. Running-process handling

Before `set`, check packages in the current active installation. Before every `delete`, check packages from the target installation's `local.json`, regardless of whether it is active.

Follow existing CLI uninstall/update behavior:

- Interactive: show running processes and ask whether to stop them.
- Yes: call `StopRunning`, then continue only on success.
- No or stop failure: leave state unchanged.
- Non-interactive/JSON: stop without prompting.

Implementation may parameterize `Running` with target locals/path or add a helper; it must not temporarily change the active catalog entry.

## 12. Operation algorithms

### List

1. Acquire/read validated catalog.
2. Return active first.
3. Return all other entries in creation order, including remembered paths whose folders were manually removed.

### Set

1. Normalize the input and determine select versus create.
2. Acquire global Core lock.
3. Run active-install process handling.
4. For create: append `slt`, validate no overlap and writable/local destination, then create empty `local.json`.
5. For a remembered missing path: recreate empty `local.json` at the exact catalogued path.
6. Read previous and target locals needed for projections/shortcuts.
7. Persist catalog atomically with target active.
8. Ensure subsequent context uses the new `SltDir()`.
9. Project `tools.json` and `sdks.json`.
10. Reconcile shortcuts.

### Delete

1. Normalize the complete target path and require exact catalog match.
2. Confirm unless `--force`, `--non-interactive`, or `SLT_CI=true`.
3. Acquire global Core lock.
4. Read target `local.json`; run target-install process handling.
5. Determine successor if target is active (oldest remaining entry).
6. Delete filesystem content first:
   - non-default: complete target directory;
   - default: `local.json`, `assets/`, and `installs/` only.
7. Remove catalog entry. If no entries remain, create empty default and add/activate it.
8. If active changed, project `tools.json`/`sdks.json` and reconcile shortcuts.

Deleting a non-active installation does not alter discovery files or shortcuts.

## 13. Failure semantics

- Folder deletion failure: return error and leave catalog unchanged.
- Catalog write failure after folder deletion: return error; catalog may remember a missing path. A subsequent `delete` removes that entry.
- Projection/shortcut failure after active catalog commit: keep the new active value and return a partial-failure error.
- Ctrl+C or crash can interrupt post-commit reconcile. The initial implementation follows commit-then-report; during implementation, reconsider a dirty marker or retry-on-next-start if needed.
- All settings/catalog mutations are atomic and occur while the global Core lock is held.

## 14. CLI and JSON

Commands:

```text
slt settings installation list
slt settings installation set <path>
slt settings installation delete <path> [--force]
```

All support global `--json`. `list`, successful `set`, and successful `delete` return the post-operation catalog:

```json
{
  "active": "C:\\Users\\me\\.silabs\\slt",
  "installations": [
    "C:\\Users\\me\\.silabs\\slt",
    "D:\\work\\slt"
  ]
}
```

Text output marks active and preserves the same order. Errors use non-zero exit and existing JSON error conventions.

## 15. Development plan

1. Add installations settings section, migration, validation/repair, and tests.
2. Add `slt_libs/installations/api.go`, implementation, generated mock, and tests.
3. Add `GlobalSltDir()`; redefine dynamic `SltDir()`; move global consumers.
4. Move `core.lock`, daemon state, auth, tools, and SDK paths to global accessors; route engines and apack registry to the active installation.
5. Add Core list/set/delete orchestration and target-install running checks.
6. Add authoritative tools/SDK projection APIs and skip startup SyncTools for installation commands.
7. Integrate the new ShortcutManager reconcile API.
8. Set Conan/Wing active homes on every engine invocation.
9. Keep executable-relative `slt.ini` / `slt_default.ini` search; stop using `slt_template.ini`.
10. Perform the separate hard-coded-path audit.
11. Add CLI commands, confirmation, text/JSON output, and command/Core tests.
12. Add end-to-end coverage for migration, create/select/delete, missing dirs, active switching, daemon visibility, partial failures, and default preservation.

# Design discussion (questions / concerns / ideas)

Keep this numbering. New items are appended. Closed items keep their number and record the **resolution**.

## 1. Global settings vs installation settings — **Closed**

**Resolution:** `<user-home>/.silabs/slt` holds **both** the default installation content and global control files. Installation-independent: `settings.toml`, auth files, `core.lock`, `daemon/`, `temp/`, and future global service files. Installation-dependent: `assets/`, `engines/`, `local.json`, `apack_registry.json`, `installs/archive`, `installs/conan`, `installs/<future>`. `slt settings installation delete` of the default install removes **only** installation-dependent content. See **47**.

## 2. Deleting default / control directory — **Closed**

**Resolution:** If the user **manually** deletes `<user-home>/.silabs/slt`, that is **global cleanup**: catalog and knowledge of other installations are lost; the user must `set` those dirs again. For SLT-managed delete/recreate of the default installation: preserve installation-independent files (`settings.toml`, auth files, `core.lock`, `daemon/`, `temp/`); delete all installation-dependent content including `engines/`. Recreate transient files when needed.

## 3. Remotes scope — **Closed**

**Resolution:** Remotes are **global**. They live in the global `settings.toml` and do not depend on the active installation.

## 4. Settings schema for catalog — **Closed**

**Resolution:** Use a section compatible with `slt_libs/settings`, for example:

```toml
[installations]
active = "D:\\work\\slt"

[[installations.entries]]
path = "C:\\Users\\egbaykov\\.silabs\\slt"

[[installations.entries]]
path = "D:\\work\\slt"
```

Array order is creation order; no timestamp field required.

## 5. How to persist catalog — **Closed**

**Resolution:** Follow the **current** `slt_libs/settings` library (strict
typed sections, comment-preserving mutations, no general Write API). Add an
installations section (e.g. `section_installations.go`). Its three catalog
helpers are the narrow exception: validate `[installations]` only while
preserving unrelated existing or future settings. Do not follow the old
design’s direct TOML encode of `SettingsToml`.

## 6. Malformed catalog: empty/missing `active` — **Closed**

**Resolution:** If `active` is missing or empty, **fail** (settings validation error). Do not auto-repair.

Remaining catalog-corruption cases (active path not in `entries`, duplicate paths, overlap in a hand-edited file) are **42**.

## 7. `GlobalSltDir()` vs `SltDir()` — **Closed**

**Resolution:** Add `GlobalSltDir()` for the fixed `<user-home>/.silabs/slt` (global settings, catalog, auth, lock, daemon). Keep `SltDir()` as the **active installation directory**. When the default install is active, they resolve to the same path. Engines follow `SltDir()` (**47**).

## 8. Reuse `lockCoreFn` for installation operations — **Closed**

**Resolution:** Requirement: multiple remembered installations, **only one active** for SLT operations. Therefore two package installs into two different folders must not run in parallel.

Reuse the existing `lockCoreFn` / `core.lock` mechanism for **both** package install/uninstall **and** `slt settings installation` set/delete. Place the lock file at **`GlobalSltDir()/core.lock`** (`<user-home>/.silabs/slt/core.lock`), not under the active `SltDir()`. One global lock serializes catalog mutations and package operations across processes.

## 9. `slt.ini` — **Closed** (decision; work is on the plan)

**Resolution:** `slt.ini` is **not** per-installation and must **not** use `SltDir()`. Keep the existing search in the `slt` executable directory, `sltFolder+"/../.."`, and `sltFolder+"/../../.."`. Stop using `slt_template.ini` (keep the code, do not call it). Details in **62**.

## 10. Package location for installation logic — **Closed**

**Resolution:** New component under **`slt_libs`** (not `slt_core`), similar isolation to shortcuts but in libs because path resolution is needed by util, settings, engines, and Core.

## 11. Public API + mock — **Closed**

**Resolution:** The installations package exposes `api.go` with an interface, and a generated mock (same pattern as other libs).

## 12. Global lock vs per-install `core.lock` — **Closed** (same as **8**)

**Resolution:** `core.lock` moves from active `SltDir()` to **`GlobalSltDir()`**. Same lock for package install flow and installations flow.

## 13. Startup `SyncTools` race / `tools.json` locking — **Closed**

**Clarification:** `tools.json` lives under `~/.silabs` (not `~/.silabs/slt`) because **other Silabs tools** also use it. SLT does not own the file, so there is no generic lock all writers honor. Package install today does **not** take a dedicated extra lock around `tools.json` beyond what `SyncTools` already does (`tools.json.lock` is SLT-internal only; other tools may ignore it). Same posture for the installations feature: **do not invent a new `tools.json` lock**.

**Extra side effects vs install if we still do not lock it:** the cross-tool races are the same as install (last SLT/other-tool writer wins; possible torn JSON if a non-SLT writer skips `tools.json.lock`). Install is mostly additive. Switch/delete is a **projection change**:

- CLI always starts `SyncTools(nil, nil)` in a goroutine (`root.go`) **before** the command. That call still sees the **old** active `SltDir()` / `local.json`. If it finishes **after** `installation set`/`delete` rewrites `tools.json`, incremental merge **re-adds previous-install packages** (those paths still exist on disk — see **14**). If it finishes first, set/delete may still overwrite; last writer wins.
- A second `slt` process can do the same with a stale view of active, even with global `core.lock` on the command itself, because startup `SyncTools` does **not** take `core.lock`.

**Resolution:** These are SLT-internal ordering issues, not a reason for a new shared-file lock. **Skip** the normal startup `SyncTools(nil, nil)` for every `slt settings installation *` command. `set` and active `delete` run one authoritative installation projection after the catalog operation. `list` does not need to mutate discovery files.

## 14. `tools.json` incremental sync is wrong for switch — **Closed**

**Resolution:** Leave existing `SyncTools` as the fast **one-way / incremental** path (startup, install, uninstall). Add an unexported Core helper (`syncToolsInstallation`) that performs a **full projection** of the **active** installation into `tools.json`. `InstallationSet` / active `InstallationDelete` call it internally, not every CLI start.

Rationale: `SyncTools` is already on the hot path and stays cheap. Switch/delete is rare; that is where previous-install rows must be dropped even though those paths still exist on disk. How non-SLT / foreign rows are treated is **15**. Startup `SyncTools(nil, nil)` can still overwrite a completed projection if it already read the old file (**13**).

## 15. Foreign `tools.json` entries — **Closed**

**Resolution:** `tools.json` may contain entries from **other Silabs tools**. SLT must reconcile **SLT-owned packages only** (active-install projection via `syncToolsInstallation`, plus existing `SyncTools` incremental updates). Do **not** replace or wipe the whole file. Foreign rows stay unless their paths are gone and existing cleanup already drops missing files.

## 16. `sdks.json` on switch — **Closed**

**Resolution:** `sdks.json` did not exist in the original installations design. It is **installation-dependent** (content follows the **active** install) and must be updated **the same way as `tools.json`**: keep the existing fast `SyncSDKs` path for install/uninstall; add the unexported full-projection helper `syncSDKsInstallation` for `InstallationSet` / active `InstallationDelete`.

**Location stays** `<user-home>/.silabs/sdks.json` (next to `tools.json`), not inside an installation. **`SyncSDKs` and `SyncTools`** (and the installation projection helpers) must resolve those files from **`filepath.Dir(GlobalSltDir())`**, not `filepath.Dir(SltDir())`.

## 17. ShortcutsManager API insufficient — **Closed**

**Resolution:** Existing methods stay **unchanged**. They are not sufficient for `installation set`/`delete` of the active install. A **new** method is required (**18**). Request that from the shortcuts owner (separate ticket).

## 18. Suggested ShortcutsManager API — **Closed**

**Resolution:** Present `ShortcutsManagerAPI` remains unchanged:

- `UpdateInstalledShortcuts(installedPkgs, localPkgs []metadata.LocalPackage) error`
- `RemoveAndUpdateShortcuts(refs []string, localPkgs []metadata.LocalPackage) error`
- `GetPackageShortcuts(pkg *metadata.LocalPackage, tagPrefix string) []string`

**Add** (shortcuts-owner ticket):

```go
ReconcileInstallationShortcuts(previousPkgs, activePkgs []metadata.LocalPackage) error
```

Removes OS desktop / Start Menu (or equivalent) shortcuts recorded on `previousPkgs`, then creates shortcuts for `activePkgs` using the same latest-version + shortcut-tag rules as install. Empty `previousPkgs`: nothing to remove. Empty `activePkgs`: remove only (empty install). Mutates `Shortcuts` on both slices in place. Saves active locals via `SaveLocals` (`SltDir` is already the new active). Does not `SaveLocals` for `previousPkgs`; Core writes previous `local.json` if cleared shortcut paths must be persisted there.

Call after catalog commit on `installation set`, and on `delete` when the active install changes. Do **not** call when deleting a non-active install.

## 19. Shortcut / `tools.json` failure after catalog commit — **Closed** (may revisit in implementation)

**Resolution:** Commit the catalog first (new active install is persisted). Then reconcile `tools.json` / `sdks.json` / shortcuts. If reconcile fails, **keep** the new active and return a **partial-failure** error. Do not roll back the catalog (OS shortcuts and shared JSON are hard to unwind).

**Implementation note:** This is a hard failure-mode problem. Examples: Ctrl+C during reconcile, crash after catalog write but before `syncToolsInstallation` / `ReconcileInstallationShortcuts`, or a half-updated `tools.json`. The commit-then-report approach is the starting rule; **reconsider during actual implementation** if we need interrupt handling, a “dirty reconcile” flag, or a retry-on-next-start path.

## 20. How auth is affected by installations — **Closed**

**Resolution (confirmed):** One Salesforce login per machine/user. Auth needs **no** new logic on installation create / switch / delete. `~/.silabs/slt/auth.json` is a **login cache**, installation-independent.

Changes required:

1. Auth storage uses **`GlobalSltDir()`** instead of `SltDir()` (`auth.json` / `auth.lock`).
2. `slt settings installation delete` of the **default** install must **not** delete `auth.json` (or `auth.lock`).

No per-install keyring keys, no storage rebind on switch, no `RemoteLogin` on `installation set`. Manual wipe of `~/.silabs/slt` is global cleanup (same as today: file gone, keyring may still hold `slt-oauth` tokens).

### Background

Auth was added after the original installations design. Today it is **not** installation-aware. Effects if `SltDir()` becomes the **active** install:

### What auth is today (three layers)

1. **OS keyring** — service `slt-oauth`, users `access_token` / `refresh_token`. One slot per OS user. **Not** under any SLT directory.
2. **`auth.json` + `auth.lock`** — under `SltDir()` via `InitAuthStorage()` (package globals `authJSONPath` / `lockFilePath`). Holds token *metadata*, user info, `refresh_token_last_used`, and **HR (hidden restricted) `manifest_remotes`**. Secrets are not in this file.
3. **Process memory** — `GetAuth` cache, ephemeral session (`--token-file` / `SLT_SECURE_TOKEN`), and those path globals. Ephemeral never writes disk/keyring.

Manifest construction injects HR remotes from `auth.json` at runtime (not stored in `settings.toml`). Engine restricted remotes use `GetAccessToken()` from this session. `slt login` / `logout` / `status` all go through this stack.

`GetAuth` treats “no session” if `auth.json` has neither token metadata nor user info — **even if the keyring still holds tokens**.

### What breaks or splits if we do nothing

| Situation | Effect |
|---|---|
| `slt settings installation set` to a non-default dir | Next process calls `InitAuthStorage()` with new `SltDir()`. `auth.json` stays in the **previous** tree (usually `~/.silabs/slt`). New tree has no `auth.json` → `GetAuth` is empty → user looks **logged out**; keyring tokens **remain**. HR remotes vanish from the manifest. `slt login` writes a **second** `auth.json` in the new tree; keyring is overwritten (one token pair). |
| Login while default is active, then switch | Same split: metadata/HR remotes in default dir; secrets in keyring. |
| Delete **default** install (`slt settings installation delete`) | If `auth.json` is treated as default-install content, login metadata and HR remotes are **deleted**. Keyring tokens remain. If treated as a global service file (like `settings.toml`), it must **not** be deleted. Today it lives next to `local.json` / `assets`, so it is easy to delete by accident. |
| Delete a **non-default** install that happened to contain `auth.json` | Same as above if that dir was `SltDir()` when the user logged in. |
| Long-running **daemon** | `InitAuthStorage` runs once. Path globals keep pointing at the `SltDir` from daemon start. Another CLI can switch the catalog; the daemon still reads/writes the old `auth.json`. |
| `installation set` **inside one process** (unlikely for CLI; possible for daemon/GUI) | Path globals and `GetAuth` cache do not follow `SltDir()` unless storage is re-inited and `ClearAuthCache()` is called. |
| Ephemeral (`--token-file`) | Unaffected by disk layout; still process-scoped. |
| Engine `RemoteLogin` / Conan creds | SLT access token stays global (keyring). Conan stores login state in **that install’s** `CONAN_HOME` (`slt_managed_remotes.json`, etc.). After switch, the **new** Conan home has no engine login yet. The user does **not** run `slt login` again. The next restricted `slt install` already calls `ensureRemoteAuth` → `RemoteLogin` with the existing global token. No extra RemoteLogin on `installation set`. Logout/`ClearAllEngineAuth` only clears the **active** Conan home; other installs may keep leftover engine creds on disk. |
| Manual delete of `~/.silabs/slt` | Global cleanup: `auth.json` gone; keyring still has `slt-oauth` tokens. |

## 21. Auth scope — **Closed**

**Resolution:** One Salesforce login for the machine/user. Session is **global**, not per installation. OS keyring `slt-oauth` stays a single slot.

## 22. If auth is global — **Closed**

**Resolution:** Same as **20**: `InitAuthStorage` anchors `auth.json` / `auth.lock` to `GlobalSltDir()`. Ephemeral `--token-file` / `SLT_SECURE_TOKEN` stays process-wide. Preserve those files when deleting the default installation.

## 23. If auth is per installation — **N/A**

**Resolution:** Not used. Per-install keyring keys and storage rebind on switch are not required.

## 24. Conan home / `SLT_CONAN_HOME` — **Closed** (Engine Manager sets env)

**Resolution:** `SLT_CONAN_HOME` is Conan **home** (config + package cache under `installs/conan`), not the `conan_engine` binary (`engines/conan`). `slt_core` does not set it today; the engine falls back to hardcoded `~/.silabs/slt/installs/conan`.

On **every** `conan_engine` invocation, **SLT Engine Manager** sets `SLT_CONAN_HOME=<active SltDir()>/installs/conan` on that child process. `GetConanHomeDir()` already returns that env value. No change to `GetUserHomeDir` / `GetConanHomeDir` semantics. Details in **43**.


## 25. Archive home / Wing cache — **Closed**

**Resolution:** On **every** Archive-engine invocation, call existing `SetDownloadCacheDirectory` with `<active SltDir()>/` + `archiveCacheFolder` (typically `installs/archive`). The SLT wrapper configures both settable Wing accessors (`w_pkg.DownloadCacheDirectory()` and `w_api.DownloadCacheDirectory()`). `~/.silabs` Wing roots stay global. Details in **45**.


## 26. Engine binaries location — **Closed** (superseded by **47**)

**Resolution:** Original decision (global engines) is **replaced**. Engine binaries are installation-dependent at `<SltDir()>/engines`. See **47**, **56**, **58**.


## 27. Hard-coded default paths — **Closed** (audit task)

**Resolution:** Audit the whole codebase for paths that bypass `SltDir()` / `GlobalSltDir()` (Conan default home, remotes copy target, temp deps, engine install/update, Wing defaults, and similar). Map each to **active install** vs **global** (`GlobalSltDir()`). Do not assume “no engine changes.”

This is a **separate task** in the design and the dev plan (plan step **18**), not folded into Engine Manager / `SLT_CONAN_HOME` setup. Include production `conan_engine` helpers that join `GetUserHomeDir()` + `SLT_CONAN_HOME_DEFAULT_DIR_PATH` instead of `GetConanHomeDir()`.


## 28. Initial empty-install contents — **Closed**

**Resolution:** A new empty installation needs an empty `local.json` (enough for Core to treat it as an install). Do **not** copy `engines/` or global `settings.toml`. Do **not** pre-create `assets/` or `engines/`.

Asset sync already creates `<SltDir()>/assets/...` on first use. Engine Manager installs engines into `<SltDir()>/engines` on demand (**56**). `installs/archive` and `installs/conan` are created when those engines first run (**24**, **25**).


## 29. Running check for non-active delete — **Closed**

**Resolution:** Every `slt settings installation delete` runs a running-check, whether the target is active or not. Use **`local.json` of the installation being deleted**. Follow **the same CLI logic as uninstall/update** (`ensureRunningProcessesStopped`): prompt *“processes are running… Do you want to stop these processes and their dependencies now? [y/n]”*; **n** (or stop failure) → do not delete; **y** → `StopRunning` then continue. Non-interactive / `--json`: stop without prompt. Not a silent abort when processes are running.


## 30. Daemon / `slt_web_server` vs installations — **Closed**

**Resolution:**

- `daemon.lock` and the **`daemon/` folder** are installation-independent: **`GlobalSltDir()/daemon`**. One daemon per machine.
- Logs stay `~/.silabs/logs/slt/` (already independent).
- Auth on daemon `Run`: `GlobalSltDir()` (**20**).
- **GUI.zip:** yes — `GetGuiDir` → `assets.SyncAssetByType(AssetTypeGui)`. Assets already write `<SltDir()>/assets/...`. Once `SltDir()` is the **active** install, GUI sync follows; no extra GUI path logic.
- **Note (active dir / long-lived daemon Core):** `util.SltDir()` returns the
  validated active install directory (`[installations].active` in global
  `settings.toml`) through the shared invalidating installations cache. It
  must not retain a stale first path for the process lifetime.
  `GlobalSltDir()` stays `~/.silabs/slt`. A daemon Core created once therefore
  observes a CLI `installation set` as long as its operation goes through
  `SltDir()` (engine homes are set from that on each invoke — **24**, **25**).


**Daemon vs web server:** `slt daemon` (CLI) starts **`slt_web_server/daemon`**, which hosts the HTTP/GUI app. Same process.

**Active dir without restart:** Core (via `util.SltDir()`) must obtain the
validated active path from the invalidating installations service, not keep a
stale first path for the process lifetime.

**Fix:** `util.SltDir()` returns the validated catalog
**`[installations].active`** through the shared invalidating cache.
`GlobalSltDir()` stays `~/.silabs/slt`. The daemon’s long-lived Core is then
fine as long as it goes through `SltDir()` (and engine homes are set from that
on each invoke).

**Verified: daemon does *not* always create a new Core per request.** `slt daemon --start` re-execs the same `slt` binary as `daemon --run` (long-lived web-server process). `createApp()` calls `install.NewService()` **once**, which does `coreAPI = newCoreAPI()` **once**.

| API | Core instance |
|---|---|
| Install, Uninstall, Update (progress path) | **New** `GetCoreInstance` → `commands.NewCoreAPI()` |
| List, Locate, SyncSDKs, Launch, Running, StopRunning, recipe, log export, SyncTools, FetchUpdates (list path) | **Singleton** `install.coreAPI` from daemon start |
| `webutil.NewWebUtilAPI` | Another Core created at service start (`webutil.coreAPI`); `GetGuiDir` uses assets, not that Core for install |

So the use case is real: CLI `installation set` while the daemon is up → GUI **list/locate/launch** keep using the start-of-daemon Core.

The old process-wide cached `sltDir` is removed. Each long-lived `Util` uses
the shared invalidating installations cache, so a Core in the same daemon
process observes a validated external catalog change without recreation.

## 31. Windows path identity — **Closed**

**Resolution:** Any user path (`set` / `delete`) is **normalized to an OS-correct local absolute path** (resolve relative against cwd, `Clean`, native separators). Persist and compare that form.

**Local only.** Reject (fail the command):

- on Windows: network / UNC paths and junctions
- on every platform: symlinks and other non-local aliases (same class: not a
  real local directory)

Do not resolve those into a target and accept them. Catalog match / overlap use
the host OS path semantics: Windows is **case-insensitive** after
normalization; Linux and macOS are **case-sensitive**. Platform-specific
filesystem identity checks may refine these rules later, but must not make
Windows path logic the default on POSIX hosts.

## 32. Delete safety — **Closed**

**Resolution:** `delete` takes a **relative or absolute** path to the **installation directory**. It **must include** the `slt` segment (do not append `slt`). Normalize (**31**), then require an **exact catalog match**. If that path is **not** in the installations list: **error**, do not delete anything on disk.


## 33. Transaction order for `set` — **Closed**

**Resolution:** Resolve/validate → global lock → running check → bootstrap target → read previous/new locals → persist catalog atomically → reload active context → rebuild `tools.json` / `sdks.json` → reconcile shortcuts.

## 34. Transaction order for `delete` — **Closed**

**Resolution:** Normalize / require catalog match → global lock → running check on **target** (`local.json` of the install being deleted) → pick successor if active → **delete directory (or default-install content) first**, then **drop catalog entry** → reload → rebuild projections and shortcuts.


## 35. Delete failure ordering — **Closed**

**Resolution:** **Folder first, catalog second.** If the directory (or default-install content) cannot be removed: leave the catalog unchanged, return error, user retries. If the folder is gone but the catalog write fails: the path may still appear on `list` with a missing folder (same as a manual folder delete); user can `delete` again to drop the catalog row. Do not drop the catalog entry while files remain on disk.

## 36. Core CLI surface — **Closed**

**Resolution:** Thin Core APIs: `InstallationList`, `InstallationSet`, `InstallationDelete`. CLI is Cobra parse / confirm / output only.

## 37. Confirmation ownership — **Closed**

**Resolution:** CLI handles interactive confirm (`delete`, running-check `[y/n]`). Core receives flags such as `force` / `nonInteractive`. Future UI confirms in the client, then calls the same Core APIs.

## 38. JSON output — **Closed**

**Resolution:** `list` / `set` / `delete` support global `--json` in this phase. Keep a **simple** shape, for example:

```json
{
  "active": "C:\\Users\\egbaykov\\.silabs\\slt",
  "installations": [
    "C:\\Users\\egbaykov\\.silabs\\slt",
    "D:\\work\\slt"
  ]
}
```

`list` prints this. `set` / `delete` print the catalog **after** the operation (same shape). Errors stay non-zero exit; JSON error handling follows existing CLI `--json` commands. Exact keys can be tweaked in implementation if they must match other `slt` JSON.

## 39. First-run migration — **Closed**

**Resolution:** If there is no installations section yet: keep existing `settings.toml` remotes; add the default absolute path (`GlobalSltDir()`) as the first catalog entry; set it **active**; do not touch existing packages.

## 40. Old design items to keep — **Closed** (guidance)

Keep: settings-backed catalog, accessors, Core orchestration, Wing cache, `SLT_CONAN_HOME`, active-only shortcuts/tools, thin CLI, adopt existing `~/.silabs/slt`.

## 41. Old design items to drop/update — **Closed** (guidance)

Drop/update: double-`slt` default path, `GetInstallDir` returning a settings file, extra `/slt` on apack/archive, “SltDir has no changes,” “no engine changes,” ambiguous “top installation,” UI in this phase. Engines are per-install (**47**).

## 42. Other malformed-catalog cases — **Closed**

**Resolution:** **Repair first**; if the catalog is still invalid, **fail**.

Repair (hand-edited / corrupt `settings.toml`):

- Duplicate paths (after **31** normalization): keep the **first** entry (creation order), drop later duplicates.
- `active` set but not in `[[installations.entries]]`: **append** that path to entries (it becomes last in creation order) if it is a usable local install dir; otherwise fail.
- Overlapping distinct paths: do **not** guess which to drop — **fail** after duplicate/`active` repairs.

Empty or missing `active` stays **6** (fail, no auto-repair).

## 43. Conan engine / `SLT_CONAN_HOME` implementation — **Closed**

**Resolution:** Do **not** change `conan_engine` home-resolution internals (`GetUserHomeDir`, `GetConanHomeDir`, default `SLT_CONAN_HOME_DEFAULT_DIR_PATH` = `.silabs/slt/installs/conan`).

Preferred override (already implemented in `GetConanHomeDir()`): before every `conan_engine` invocation, **SLT Engine Manager** sets existing `SLT_CONAN_HOME` to the **full Conan home** `<active SltDir()>/installs/conan`. `GetConanHomeDir()` reads that env var and returns it as-is. Do not set `SLT_CONAN_HOME` to a user-home substitute that would then be joined with `.silabs/slt/installs/conan`.

Constraints:
- `SLT_CONAN_HOME` is already used by `conan_engine` unit tests to override Conan home; keep that behavior.
- `GetConanEngineInstallDir()` remains the **engine binary** dir of the **running** `conan_engine` (`os.Executable()`), which SLT launches from `<active SltDir()>/engines/conan`. Fallback remains the current default `~/.silabs/slt/engines/conan`. Config zip still copies from that engine dir into the **active** Conan home (`SLT_CONAN_HOME`). Direct `conan_engine` CLI outside Core is out of scope (**60**).
- Prefer passing `SLT_CONAN_HOME` on the **child** `conan_engine` process environment (Engine Manager) rather than mutating daemon process-global env, so concurrent requests cannot leak homes.
- Do **not** introduce `SLT_INSTALL_HOME` in this phase. Whether a shared install-home env for current and future engines is useful is a later implementation TODO.

Remaining helpers that still join `GetUserHomeDir()` + `SLT_CONAN_HOME_DEFAULT_DIR_PATH` instead of `GetConanHomeDir()` are **not** a separate workstream. They are covered by the dedicated hard-coded-path audit (**27**, plan step **18**). Classify and fix only bypasses that would keep Conan data on the default install after `SLT_CONAN_HOME` is set; do not redesign `GetConanHomeDir()` / `GetUserHomeDir()`.

## 44. Assets follow `SltDir()` — **Closed**

**Resolution:** No dedicated assets-package work. Asset APIs already write `<SltDir()>/assets`. After `SltDir()` returns the catalog active path, manifests, GUI.zip, and other asset types follow the active installation. Path audit only: no hard-coded `~/.silabs/slt/assets`.

## 45. Wing-Go / archive cache — **Closed**

**Resolution:** Wing-Go's cache-directory accessor is settable for installations; global Wing roots remain unchanged.

- Archive/SLT engine already has `SetDownloadCacheDirectory`. Before every Archive-engine operation, set it to `<active SltDir()>/` + `archiveCacheFolder` (normally `installs/archive`).
- Wing-Go package install/uninstall/local.json uses `w_pkg.DownloadCacheDirectory()`. The SLT wrapper also configures `w_api.DownloadCacheDirectory()` so either cache accessor resolves the active installation during an Archive operation.
- Wing-Go operation from `~/.silabs` (`SilabsDirectory()` and related global Wing roots) must **not** follow the active installation.

## 46. Backward compatibility of existing `~/.silabs/slt` — **Closed**

**Resolution:** Yes. Previous install dir `<user-home>/.silabs/slt` remains the **default** installation. First-run migration (**39**) registers that path as first catalog entry and **active**, without moving or rewriting existing packages, remotes, or `local.json`. The user does not have to migrate. They may later `slt settings installation set <path>` to add/switch to another installation.

## 47. `sdks.json` location and complete `~/.silabs/slt` layout — **Closed**

**Resolution:** `sdks.json` is always `<user-home>/.silabs/sdks.json`. It is **not** under `~/.silabs/slt`. Same for `tools.json` at `<user-home>/.silabs/tools.json`. Files outside `~/.silabs/slt` are installation-independent by default.

Complete layout **inside** `~/.silabs/slt` (the only mixed default folder):

Installation-independent: `settings.toml`, `core.lock`, `auth.json` / `auth.lock`, `daemon/`, `temp/` (keep current `temp/deps.json` location — **61**), future global service files.

Installation-dependent: `local.json` / `local.lock`, `assets/`, `engines/`, `installs/` (archive, conan, future), `apack_registry.json` / lock/copy (**55**).

Only the default folder mixes both. Non-default installations contain only installation-dependent files.

## 48. New-install engine initialization — **Closed** (same as **56**)

**Resolution:** See **56**.

## 49. (reserved / covered by **47**) — **Closed**

**Resolution:** Layout and `sdks.json` covered by **47**.

## 50. Engine Manager and active installation only — **Closed** (cache details **57**)

**Resolution:** SLT installs engines into the **active** installation only. Engine Manager manages one engine set: the active `SltDir()/engines`. It does not hold a list of installations. Package install/uninstall/update already go through Core under `core.lock` (**52**, **59**). Whether process-global Engine Manager / apack caches must be reset is **57**.

## 51. Engine version vs SLT Core — **Closed**

**Resolution:** Each engine version in an installation must match the SLT Core version. Same logic as today (`checkAndUpdateEngine`).

## 52. No install-while-switch — **Closed**

**Resolution:** This use case is not possible. Installation set/delete and package install/uninstall/update share `core.lock` at `GlobalSltDir()`. If an install is in progress, the catalog cannot change.

## 53. On-demand engines — **Closed** (same as **56**)

**Resolution:** See **56**.

## 54. Conan with per-install engines — **Closed**

**Resolution:** Each installation has its own `engines/conan` (binary + `slt-conan-config.zip`) and its own `installs/conan` (Conan home). Engine Manager still sets `SLT_CONAN_HOME` to the active Conan home before invoking the **active** `conan_engine`. `GetConanEngineInstallDir()` uses `os.Executable()` of that invoked binary. Default `~/.silabs/slt` remains the unique mix of installation-dependent and installation-independent files. Direct standalone `conan_engine` use is out of scope (**60**). Path-audit hard-coded default Conan engine/home joins (**27**).

## 55. `apack_registry` is installation-dependent — **Closed**

**Resolution:** Yes. `apack_registry.json`, `apack_registry.lock`, and `apack_registry.json.copy` live under the installation directory. Engine apack files (`engines/conan/conan_engine.json` and similar) live under that installation’s `engines/`. Package `apack.json` files stay with the installed packages.

## 56. Engines created on demand — **Closed**

**Resolution:** Do not copy or pre-create `engines/` when `set` creates or recreates an installation. Engine Manager installs required engines into the active installation on first use (`GetEngines` / package flow / `update --self`).

## 57. Engine Manager / apack process cache after switch — **Closed**

**Resolution:** Engine Manager keys its package-global engine cache to the
active directory (Step 6b). Apack keys its package-level `apacksMap` and each
instance's in-memory `apackRegistry` to the active directory (Step 6d). A
switch discards stale cache entries before the next operation reads the new
installation tree. No extra `core.lock` is added inside Engine Manager (**59**).

## 58. Delete removes all installation-dependent content — **Closed**

**Resolution:** Yes. Non-default: delete the whole catalogued directory. Default: delete installation-dependent files only, including `engines/`, `assets/`, `installs/`, `local.json`, and `apack_registry.json`. Preserve installation-independent files.

## 59. No extra Engine Manager `core.lock` — **Closed**

**Resolution:** Do not add `core.lock` logic in Engine Manager. Engine install/update already happens under Core install / uninstall / update, which hold `core.lock`.

## 60. No standalone engine CLI requirement — **Closed**

**Resolution:** All engine interactions go through Core. No extra design for users running `conan_engine` directly.

## 61. `temp/deps.json` location — **Closed**

**Resolution:** Keep as is: `<user-home>/.silabs/slt/temp` (installation-independent in the default tree). Do not relocate per installation in this phase.

## 62. `slt.ini` search and `slt_template.ini` — **Closed**

**Resolution:** Keep the existing search locations: `slt` executable directory, `sltFolder+"/../.."`, and `sltFolder+"/../../.."`. Do not search under the installation directory. Leave `slt_template.ini` code in the tree but **do not use it** (stop calling `createTemplateFile` from config load).

# CLI Installations Development Plan

## Scope and delivery strategy

- Implement `slt settings installation list|set|delete` only; do not add GUI controls or new HTTP installation endpoints.
- Preserve existing package command behavior while making every package operation use the active installation.
- Backward compatibility: an existing `<user-home>/.silabs/slt` tree is adopted as the default active installation; the user is not required to recreate or move it.
- Treat ShortcutManager implementation as an external dependency: consume the agreed new API once available; do not redesign its existing methods.
- Engine binaries are per-installation at `SltDir()/engines`, created on demand; do not copy engines on `set`.
- Do not change `conan_engine` home-resolution internals. Engine Manager / Archive engine set homes per invocation; the only Wing-Go change is the settable `w_api.DownloadCacheDirectory()` override, while global Wing roots remain unchanged.
- Dedicated workstream for Engine Manager and apack cache behavior after an active switch (**57**).
- Do not add `SLT_INSTALL_HOME` in this phase (optional later TODO).
- Prefer multiple reviewable changes in dependency order, with the repository-wide hard-coded-path audit as an explicit workstream.

## 1. Add the installations settings schema; MCUDT-39162 — complete

Files:
- [slt_libs/settings/settings.go](slt_libs/settings/settings.go)
- New `slt_libs/settings/section_installations.go`
- New `slt_libs/settings/section_installations_test.go`
- Possibly [slt_libs/settings/mutate.go](slt_libs/settings/mutate.go)

Work:
- Add typed schema for `[installations] active` and ordered `[[installations.entries]] path` values.
- Add settings helpers that read and atomically replace the complete installations section in one commit. Updating `active` and entries separately is unsafe.
- Preserve all bytes/comments outside the installations section. The
  installation-specific helpers validate only `[installations]` before an
  atomic rename; generic settings helpers continue to validate the complete
  strict `SettingsToml` candidate.
- Implement dynamic first-run bootstrap because the default path is computed at runtime. Do not rely on a static registry template containing a user-specific path.
- Distinguish an absent section (migration) from an explicitly malformed section (error).
- Test missing-file bootstrap, append-to-existing settings, comments/remotes
  preservation, installations-namespace unknown-key rejection, legacy/future-
  section compatibility through migration/load/replacement, empty active,
  ordered entry round-trip, and failed-candidate no-write behavior.

## 2. Create `slt_libs/installations`; MCUDT-39162 — complete

Files:
- New `slt_libs/installations/api.go`
- New `slt_libs/installations/catalog.go`
- New `slt_libs/installations/paths.go`
- New `slt_libs/installations/filesystem.go`
- New corresponding `*_test.go` files

Public model:
- `Catalog { Active string; Entries []Entry }`, where entry order is creation order.
- `InstallationsAPI` methods for migrate/load/repair, resolve set/delete targets, persist set/delete, create an empty installation, delete installation content, and identify the default installation.
- Keep the package independent of `slt_libs/util` to avoid `util -> installations -> util`. It may depend on `settings`, `os`, and `filepath`, with a narrow package-local filesystem seam for tests.

Catalog behavior:
- First-run / upgrade migration registers `GlobalSltDir()` (`<user-home>/.silabs/slt`) as first and active while preserving remotes, `local.json`, assets, and existing package files. No extra user step is required for a previous single-folder install.
- Normalize all loaded paths.
- Require every catalog entry and `active` to be a normalized local path whose final path component is exactly `slt`; hand-edited entries that violate this invariant fail validation.
- Repair duplicates by keeping the first entry.
- If non-empty valid `active` is absent from entries, append it.
- Fail on missing/empty active, invalid active, or overlap between distinct entries.
- Persist successful repairs atomically.

Path behavior:
- Resolve relative input against cwd; clean and convert to native absolute form.
- Compare using host OS semantics: case-insensitive on Windows and
  case-sensitive on Linux/macOS.
- Reject symlinks and equivalent aliases on every platform; additionally
  reject UNC/network paths and junctions on Windows.
- For `set`, exact catalog match means select; otherwise always append `slt`, then check overlap and writability.
- For `delete`, never append `slt`; require the complete path including `slt` and an exact catalog match.
- Test the unusual required case: an uncatalogued `D:\work\slt` passed to `set` creates `D:\work\slt\slt`.

Filesystem behavior:
- New install: create its directory and atomically write empty `local.json`; do not pre-create assets, engines, or engine homes.
- Non-default delete: remove the entire catalogued directory.
- Default delete: remove all installation-dependent content (`local.json`, `apack_registry.json`, `assets/`, `engines/`, `installs/`); preserve `settings.toml`, auth, `core.lock`, `daemon/`, and `temp/`.

## 3. Add global and active directory accessors; MCUDT-39163 — complete

Files:
- [slt_libs/util/api.go](slt_libs/util/api.go)
- [slt_libs/util/config.go](slt_libs/util/config.go)
- New/updated util tests

Work:
- Add `GlobalSltDir() string`, fixed at `<user-home>/.silabs/slt`.
- Redefine `SltDir()` as the current catalog active path, not the fixed global
  path and not a stale process-lifetime value.
- Add an error-returning active resolver/preflight path so malformed catalog data produces a user-facing failure rather than silently falling back to the default. Keep the existing `SltDir() string` compatibility surface for already validated operations; CLI startup and daemon request boundaries must validate before package work.
- Ensure a long-running daemon sees an externally changed `active` value. A cache is allowed only with reliable settings-file change invalidation; start with direct re-read for correctness.
- Separate the fixed global-dir initialization from legacy INI loading so resolving `GlobalSltDir()` cannot recurse through `SltDir()`.
- Test active switching within one process, stable global path, malformed catalog preflight, migration, and concurrent reads during atomic catalog replacement.
- Before marking this step complete, cross-check every dependency found by the
  Step 3.1 audit: global-directory initialization, legacy INI lookup,
  `SltDir()` caching, active-catalog reads, affected `UtilAPI` callers, and
  associated mocks/tests. Record any intentionally deferred caller migration
  under its owning later plan step.

### Step 3.6 — generic settings-file monitor — complete

- Add a shared, cross-platform `settings.toml` monitor in `slt_libs/settings`.
  It watches the parent directory so atomic catalog replacement is observed.
- Expose a thread-safe subscription API for raw settings-file change/revision
  notifications. Any future section may subscribe; callbacks run outside the
  monitor lock and duplicate filesystem events are coalesced.
- Define monitor lifecycle and a safe fallback when watching cannot start or
  stops. Do not add section-specific parsing or daemon/UI dependencies here.

### Step 3.7 — cached installations section state — complete

- Implement the installations cache in `section_installations.go`, using its
  existing legacy-compatible parser and subscribing to the generic settings
  monitor.
- The cache is keyed by settings directory, synchronized, invalidated on a
  local successful catalog write, and refreshed after an external file-change
  event. It must tolerate unrelated legacy/future settings exactly as the
  uncached installations helpers do.
- Keep cache policy section-specific. Do not add a generic typed value-cache
  abstraction until a second section demonstrates the same lifecycle and
  error semantics.

### Step 3.8 — validated active-installation change event — complete

- Above the raw settings monitor, expose an installations-specific,
  thread-safe subscription API. Publish only after a changed catalog has been
  parsed, validated, normalized, and repaired as required.
- Include the active path and a monotonic catalog revision/generation. Do not
  emit for a remotes-only or other unrelated settings edit that leaves active
  unchanged.

### Step 3.9 — `Util` integration with the installations cache — complete

- Do **not** add a second `Util`-local active-directory cache. The single
  raw settings cache is the installations-section state from Step **3.7**.
- Have each long-lived `Util` retain an `installations` validated active
  service backed by that cache. `SltDir()` becomes a cheap read of the
  service's validated active state; the service still applies catalog path
  normalization, overlap validation, and repair before updating that state.
- `ResolveActiveSltDir()` remains the recoverable fresh/preflight resolver for
  command and daemon request boundaries. The operation-scoped active-directory
  snapshot in step **9** remains required.
- Test cache hits, local and external atomic A→B changes, watcher
  failure/fallback, concurrent callers, malformed-catalog recovery, and
  multiple settings directories used by tests.

### Step 3.10 — final audit cross-check — complete

- Recheck every dependency identified in Step 3.1 against the final
  implementation and tests. This verifies that no global-path initialization,
  legacy INI lookup, or stale active-path cache was unintentionally retained.
  Dependencies owned by later plan steps must be recorded as intentional
  deferrals.

## 4. Make active `local.json` access operation-consistent; MCUDT-39165 — complete

Files:
- [slt_libs/util/metadata.go](slt_libs/util/metadata.go)
- [slt_libs/util/metadata_test.go](slt_libs/util/metadata_test.go)

Work:
- `local.json` belongs to the active installation for all current package flows.
  `ReadLocals` and `SaveLocals` remain the only public APIs; do not add
  `ReadLocalsAt` or `SaveLocalsAt`, and do not change `UtilAPI` or regenerate
  mocks for this step.
- Capture `SltDir()` exactly once at the start of each read or save operation.
  Use that one active-directory snapshot for `local.json`, `local.lock`, and
  `local.json.copy`, including cleanup writeback. An external catalog switch
  must never mix paths from different installations within one operation.
- Pass the captured directory to a package-private unlocked-save helper rather
  than calling `SltDir()` again while a `local.lock` is held.
- Deleting a non-active installation removes only its installation content; it
  must not read its `local.json` or change the single global set of shortcuts
  and menu items. After an active-installation switch,
  `UpdateInstalledShortcuts` reads the newly active installation through the
  existing `ReadLocals` API and replaces that global shortcut/menu set.
- Test missing local file, corrupt JSON, cleanup/writeback, and lock/copy paths,
  plus the captured-directory invariant for both read and save operations.

## 5. Move global consumers to `GlobalSltDir()`; MCUDT-39165 — complete

Files include:
- [slt_core/commands/lock_core.go](slt_core/commands/lock_core.go)
- [slt_core/commands/common.go](slt_core/commands/common.go)
- [slt_core/auth/auth_storage.go](slt_core/auth/auth_storage.go)
- [slt_web_server/daemon/daemon.go](slt_web_server/daemon/daemon.go)
- [slt_cli/cmd/root.go](slt_cli/cmd/root.go)
- [slt_core/commands/sync_tools.go](slt_core/commands/sync_tools.go)
- [slt_core/commands/sync_sdks.go](slt_core/commands/sync_sdks.go)

Work:
- Move `core.lock` to `GlobalSltDir()/core.lock`; retain the existing lock mechanism.
- Make remotes/settings operations in Core use global settings, not active `SltDir()`.
- Make auth initialize `auth.json`/`auth.lock` under global dir; make no login/session changes on installation switch.
- Make daemon folder/lock use `GlobalSltDir()/daemon`; leave logs under `.silabs/logs/slt`.
- Resolve `tools.json` and `sdks.json` from `filepath.Dir(GlobalSltDir())`.
- No separate engine-process handling is required for installation changes:
  every engine operation runs through Core and therefore holds the same global
  `core.lock` before the active installation can change.
- Update focused tests for each path move before implementing installation commands.

### Step 5a — global Core lock — complete

- Move the single cross-process `core.lock` from the active installation to
  `GlobalSltDir()/core.lock`, retaining the current `flock` mechanism and
  process-local mutex.
- This lock serializes all Core mutations independently of the active
  installation. In particular, future installation set/delete operations and
  `SyncSDKs` must wait on the same lock.
- Do not create locks for external `tools.json` or `sdks.json`; those files
  are addressed separately in Step 5e.

### Step 5b — global Core settings and remotes — complete

- Make `getManifestSources` bootstrap and read `settings.toml` remotes at
  `GlobalSltDir()`, never at the active installation directory.
- Keep synchronized manifest assets installation-dependent: only the global
  configuration source moves in this substep; asset download/extraction paths
  continue to be supplied by the assets API.
- Prove the distinction with separate active and global test directories.

### Step 5c — global authentication storage — complete

- Initialize `auth.json` and `auth.lock` at `GlobalSltDir()`. Authentication,
  Salesforce user metadata, and restricted manifest remotes are one
  machine/user session, independent of the selected installation.
- Do not add installation-switch hooks, authentication migration, or new
  session semantics. Existing auth reads/writes and ephemeral-token behavior
  remain unchanged.
- Test initialization with distinct global and active paths, then update the
  auth storage suite to use the global-path expectation.

### Step 5d — global daemon runtime state — complete

- Store daemon runtime state and `daemon.lock` at
  `GlobalSltDir()/daemon`; keep daemon/start/stop logs at the existing global
  `.silabs/logs/slt` location.
- Treat daemon start, stop, and run as global CLI operations: they must not
  preflight or run startup discovery against the active installation. The
  daemon continues to validate active-installation state at package API request
  boundaries.
- Test distinct global, active, and log directories, and update focused daemon
  and CLI-root tests.

### Step 5e — shared discovery-registry locations — complete

- Resolve `tools.json`, `sdks.json`, and their existing SLT copy/coordination
  files from `filepath.Dir(GlobalSltDir())`, never from the parent of the
  active installation.
- Keep the existing SLT-internal lock/copy/atomic-replacement behavior. It is
  not a cross-product lock: SLT does not own either registry and must not
  assume external writers honor `tools.json.lock` or `sdks.json.lock`.
- Do not implement installation-switch projection in this substep. Later
  set/delete work refreshes global registry *content*; this substep fixes only
  their stable shared location.
- Test distinct active/global paths for both registry accessors.

### Step 5g — global-path audit cross-check — complete

- Recheck every Step 5 target: Core lock, manifest remotes/settings, auth,
  daemon runtime state, and the two shared discovery registries. No target may
  derive a global/shared path from `SltDir()`.
- Confirm intentional exceptions: daemon `--local` is explicitly
  executable-local; daemon package API requests validate active state at their
  request boundary; active `local.json`, assets, engines, and package state
  remain owned by their later plan steps.
- Confirm that engine operations are Core-only and thus serialized by the
  global Core lock; no target-engine process substep is required.
- Run complete affected-package tests and record the result below.

## 6. Fix engine-binary and per-install engine-home paths; MCUDT-39164

Files to audit/change:
- `slt_engines/engines_manager/*`
- `slt_engines/slt_engine/slt_engine_install_engine.go`
- `slt_engines/slt_engine/slt_engine_install.go`
- [slt_libs/apack/apack.go](slt_libs/apack/apack.go)
- [slt_libs/apack/registry.go](slt_libs/apack/registry.go)
- Conan engine invocation paths
- [slt_core/commands/common.go](slt_core/commands/common.go)
- [slt_cli/cmd/update.go](slt_cli/cmd/update.go)

Engine binaries (per installation):
- Route install/load/update/registry paths through `<active SltDir()>/engines`.
- Install engines on demand into the active installation only. Do not copy engines on `set`.
- Engine version must match SLT Core (existing `checkAndUpdateEngine` logic).
- `GetConanEngineInstallDir()` stays executable-relative (`os.Executable()`); fallback default path is unchanged. Config zip copies from that engine dir into the active Conan home.
- Do not add `core.lock` inside Engine Manager; Core already holds it for install/uninstall/update.

Conan home (no `conan_engine` internal redesign):
- The Engine Manager `apackEngine.runEngine` dispatch, before every `conan_engine <cmd>`, sets existing env `SLT_CONAN_HOME` to `<current SltDir()>/installs/conan` (full Conan home, not a substitute USER_HOME).
- `GetConanHomeDir()` already returns `SLT_CONAN_HOME` when set; default remains `[USER_HOME]/.silabs/slt/installs/conan`.
- Pass that env on the **child** process, not via daemon `os.Setenv`, so concurrent requests cannot leak homes. `conan_engine` unit tests continue to use `SLT_CONAN_HOME` as they do today.
- Cover install, uninstall, dependency, initialize, editable, remote login/clear-auth, and other Conan entry points through that one Engine Manager dispatch helper.
- Do not add `SLT_INSTALL_HOME` in this phase.
- Remaining Conan helpers that still join `GetUserHomeDir()` + `SLT_CONAN_HOME_DEFAULT_DIR_PATH` instead of `GetConanHomeDir()` are handled in plan step **18** (Q&A **27**), not here.

Assets:
- No assets-package changes. They already use `<SltDir()>/assets` and create the tree on sync. After `SltDir()` is the active catalog path, assets follow automatically. Audit only for hard-coded `~/.silabs/slt/assets`.

Archive/Wing home:
- Before every Archive-engine operation, call existing `SetDownloadCacheDirectory` with `<current SltDir()>/` + `archiveCacheFolder` (normally `installs/archive`). Archive engine already does this in `InstallPackages`; extend the same call to every Archive entry point.
- Capture active path once per engine operation.
- Confirm Wing-Go package flows use `w_pkg.DownloadCacheDirectory()` (settable). The SLT wrapper also sets `w_api.DownloadCacheDirectory()` for the active operation. `w_loc/execute.go` is outside SLT package flows and documents that any future SLT use must configure the active cache first.
- Do not change Wing-Go `SilabsDirectory()` / `~/.silabs` global roots.

Tests:
- Assert engine binaries and Conan/Wing homes follow the active installation.
- Assert two successive engine calls after a catalog switch operate on the new `SltDir()/engines` and new Conan/archive homes.
- Assert daemon-concurrent calls do not cross-contaminate `SLT_CONAN_HOME`.
- Assert an upgraded existing `~/.silabs/slt` remains the default active install with packages and existing engines intact.
- Assert `conan_engine` tests that set `SLT_CONAN_HOME` still isolate Conan home.

### Step 6a — engine operation routing and path inventory - complete

- Map every Engine Manager entry point and its Core callers before changing
  behavior. The shared Engine Manager child-process seam is
  `apackEngine.runEngine`: it captures the active installation path once and
  supplies it to engine setup.
- Classify engine binaries, apack registry, Conan home, Archive/Wing cache,
  and executable-relative Conan engine files. Record deliberately unchanged
  fallback/default paths for the Step 18 hard-coded-path audit.
- Add focused seam tests before changing engine behavior.

### Step 6b — Engine Manager active-installation orchestration — complete

Files:
- [slt_engines/engines_manager/engines_manager.go](slt_engines/engines_manager/engines_manager.go)

- Keep Engine Manager's local-package load/save, on-demand install, and
  Core-version compatibility flow bound to its current `Util` instance, whose
  `ReadLocals`/`SaveLocals` use the active installation.
- Capture `SltDir()` once for each Engine Manager load/update and pass that
  explicit directory in `InstallEngineParams`, so the `slt_engine` step uses
  the same installation without re-resolving active state.
- Review package-level `engines` / `sltEngineInfo`; if they can retain an
  engine from the previous active installation, reset or key them so the next
  operation uses the new active tree. Engine Manager never tracks a list of
  installations.
- Do not add an Engine Manager `core.lock`; Core already owns global operation
  serialization.

### Step 6c — `slt_engine` per-active-installation binaries and registry — complete

Files:
- [slt_engines/slt_engine/slt_engine_install_engine.go](slt_engines/slt_engine/slt_engine_install_engine.go)
- [slt_libs/apack/apack.go](slt_libs/apack/apack.go)
- [slt_libs/apack/registry.go](slt_libs/apack/registry.go)

- Route `InstallEngine` output, apack-engine metadata loading, and the
  installation `apack_registry.json` through `<active SltDir()>/engines` or
  the active installation root as appropriate.
- Install required engines on demand in the active installation only; do not
  copy engines when the user later changes active installation.
- Preserve the executable-relative `GetConanEngineInstallDir()` behavior.

### Step 6d — apack cache review — complete

Files:
- [slt_libs/apack/apack.go](slt_libs/apack/apack.go)
- [slt_libs/apack/registry.go](slt_libs/apack/registry.go)

Work completed:
- Reviewed package-level `apacksMap` and per-instance in-memory
  `apackRegistry`.
- Both caches are keyed to the active installation and discard stale data
  after `installation set`, so the next operation uses the new active tree.
- `apack_registry.json` remains installation-dependent (**55**).

### Step 6e — per-operation Conan home — complete

- At the central `apackEngine.runEngine` child-process dispatch helper, pass
  `SLT_CONAN_HOME=<active SltDir()>/installs/conan` for every `conan_engine`
  operation. Do not mutate the daemon process environment.
- Cover install, uninstall, dependency, initialize, editable, and remote
  login/clear-auth flows through that one helper.
- Preserve direct `conan_engine` unit-test overrides and the existing default
  behavior when the variable is absent.

### Step 6f — per-operation Archive/Wing download cache — complete

- Capture the active directory once for each Archive operation and configure
  its existing download cache as `<active SltDir()>/installs/archive`.
- Extend the configuration to every Archive entry point and audit its Wing-Go
  call path for bypasses of the settable `w_pkg.DownloadCacheDirectory()`.
- Do not alter Wing-Go global Silabs-directory behavior.

### Step 6g — integration audit and regression coverage — complete

#### Step 6g.1 — Core and engine call-path audit — complete

- Recheck all Core callers, Engine Manager paths, apack registry paths, and
  engine-specific commands against the active-installation model.
- Classify any unused or future-callable path that would still write Conan
  data under the legacy global installation. Do not count an unused helper as
  a current package-flow regression.

#### Step 6g.2 — successive active-installation coverage — complete

- Test two successive active installations in one process for apack metadata,
  registry cache, Engine Manager state, and Archive cache setup.

#### Step 6g.3 — concurrent Conan dispatch isolation — complete

- Test concurrent daemon-style Conan dispatches with different active
  installations. Each child receives its own `SLT_CONAN_HOME`; the daemon
  process environment remains unchanged.

#### Step 6g.4 — compatibility and intentional deferrals — complete

- Verify the direct `conan_engine` fallback when `SLT_CONAN_HOME` is absent
  and the executable-relative Conan-engine location behavior.
- Defer only non-SLT caller/default-path audits to Step 18: the direct
  `conan_engine` fallback paths and `w_loc` must be revisited if either is
  later used outside the Engine Manager's installation-aware dispatch.

## 7. Correct `slt.ini` handling; MCUDT-40128 — complete

Files:
- [slt_libs/util/config.go](slt_libs/util/config.go)
- Related util/update tests

Work:
- Keep the existing `loadStagingConfig` search: `slt` executable directory, `sltFolder+"/../.."`, and `sltFolder+"/../../.."`.
- Do not search under `SltDir()` / the installation directory.
- Leave `createTemplateFile` / `slt_template.ini` code in place but stop calling it from config load.
- Test that an `slt.ini` in an installation is ignored and executable-relative search still works.

## 8. Add full discovery projections; MCUDT-40128

Files:
- New `slt_core/commands/sync_tools_installation.go`
- New/extended `slt_core/commands/sync_sdks_installation.go`
- Projection tests

### Step 8a — `SyncTools` installation projection — complete

- Keep existing incremental `SyncTools` unchanged for startup and ordinary
  package changes.
- Add unexported `syncToolsInstallation` for active-install changes. It builds SLT-owned
  rows from the active installation's `local.json` and removes previous
  SLT-owned rows even when their package paths still exist.
- For delete after the catalog commit, pass the deleted installation root to
  the projection as a stale SLT root; this prevents its still-existing rows
  from becoming indistinguishable from foreign rows.
- Preserve rows owned by other Silicon Labs products. Define SLT ownership
  from catalogued install roots and local-package identities; never delete
  every unknown row or replace the whole `tools.json` file.
- Add focused tests for populated A → B, populated → empty, foreign-row
  preservation, old paths that still exist, malformed `tools.json`, write
  failure, and the stable global file location.

### Step 8b — `SyncSDKs` installation projection — complete

- Keep existing incremental `SyncSDKs` unchanged for startup and ordinary
  package changes.
- Add unexported `syncSDKsInstallation` for active-install changes. It rebuilds the SDK
  projection from the active installation and removes SDK rows that belong to
  the previously active installation.
- Retain registered/editable SDK behavior that belongs to active SLT state.
- Add focused tests for populated A → B, populated → empty, stale SDK rows,
  malformed `sdks.json`, write failure, and the stable global file location.

### Step 8c — shared projection contract and command integration boundary — complete

- Do **not** add `SyncToolsInstallation` / `SyncSDKsInstallation` to `CoreAPI`.
  Existing clients keep using `SyncTools`, `SyncSDKs`, and `GetSDKs` with no
  usage change. Installation projections stay unexported Core helpers
  (`syncToolsInstallation`, `syncSDKsInstallation`).
- CoreAPI's later installation surface remains the thin orchestration methods
  `InstallationList`, `InstallationSet`, and `InstallationDelete`. Those
  methods call the helpers internally after catalog commit; CLI/GUI never
  choose a discovery merge strategy.
- Both shared files remain at `<user-home>/.silabs/tools.json` and
  `<user-home>/.silabs/sdks.json`, resolved from `filepath.Dir(GlobalSltDir())`.
  They are not moved into, deleted with, or owned by an installation.
- SLT does not own either shared file and must not introduce or rely on a
  cross-product lock. Keep the existing SLT-internal JSON
  lock/copy/atomic-replacement behavior only; other products may not honor it.
- `InstallationSet` / active `InstallationDelete` invoke the full projections
  only after the catalog commit. If a projection fails, keep the committed
  active installation and return the documented partial-failure error; precise
  interruption/recovery behavior remains open for implementation review.
- Delete must pass the removed install root into `syncToolsInstallation` so
  still-existing paths under that root are dropped. `InstallationList` does
  not mutate discovery files.
- Run the combined projection tests, including stable global locations and
  no regressions to the existing incremental `SyncTools` / `SyncSDKs` paths.
- No installation set/delete command exists yet. That later Core work owns
  catalog mutation, helper invocation, and post-commit partial-failure errors.

## 9. Update the existing install/uninstall/update flow; MCUDT-40129

Files:
- [slt_core/commands/install.go](slt_core/commands/install.go)
- [slt_core/commands/uninstall.go](slt_core/commands/uninstall.go)
- [slt_core/commands/update.go](slt_core/commands/update.go)
- Editable/download/package command flows as found by the path audit

Work:
- Keep existing incremental discovery updates for ordinary package changes.
- Ensure package operations acquire the now-global `core.lock` before reading active state.
- Capture active installation once under that lock and use it consistently through locals, assets, engine homes, and package paths.
- Ensure remotes/auth remain global while engines, package caches, apack registry, and locals remain active-specific.
- Set Conan/Wing homes through the central per-invocation mechanism.
- Update tests to run the same operation against two catalog actives and verify only the selected tree changes.

## 10. Extend running-process support for an explicit installation; MCUDT-40129

Files:
- [slt_core/commands/running.go](slt_core/commands/running.go)
- [slt_cli/cmd/running.go](slt_cli/cmd/running.go)
- [slt_core/commands/api.go](slt_core/commands/api.go)
- Running tests

Work:
- Add an error-aware Core path that checks/stops processes from explicitly supplied target locals or installation path without changing catalog active.
- Reuse current process matching, filtering, terminate/kill retry, interactive, and non-interactive behavior.
- For `set`, check the current active installation before mutation.
- For every `delete`, check the target installation's `local.json`, active or not.
- Interactive CLI asks `[y/n]`; yes stops then continues, no leaves state unchanged. `--json`/non-interactive stops without prompting.
- Keep system packages and the current executable protected. Engine binaries do
  not require separate running-process protection because engine operations run
  through Core under the global `core.lock`.
- Test active set, active delete, non-active delete, user refusal, stop failure, and no-process paths.

## 11. Add Core installation list flow; MCUDT-39161

Files:
- New `slt_core/commands/installation_list.go`
- Shared installation result/format helpers
- [slt_core/commands/api.go](slt_core/commands/api.go)
- Tests

Work:
- Load/migrate/repair catalog through `InstallationsAPI`.
- Return active first, then remaining entries in creation order.
- Include remembered missing-on-disk entries.
- Produce one result model reusable by text and JSON CLI rendering.
- Do not take the mutation lock unless repair must be persisted; repair persistence must use global lock.

## 12. Add Core installation set flow; MCUDT-39161

Files:
- New `slt_core/commands/installation_set.go`
- New shared `installation_reconcile.go`
- Tests

Sequence:
1. Normalize the input enough to identify the operation.
2. Acquire global Core lock.
3. Reload catalog and re-resolve target under lock to avoid time-of-check/time-of-use races.
4. Capture previous active path and locals.
5. Run/verify current-active process handling before filesystem/catalog mutation.
6. Select exact catalog match, recreate a remembered missing path, or validate/create a new appended-`slt` target with empty `local.json`.
7. Read target locals.
8. Atomically persist target as active, appending only for a new entry.
9. Let subsequent `SltDir()` calls resolve the new active value.
10. Run tools/SDK full projections through helpers that do **not** reacquire `core.lock`; this operation already owns the installation-independent global lock. Other Core operations calling the public sync APIs wait on that same lock.
11. Call `ReconcileInstallationShortcuts(previousPkgs, activePkgs)`.
12. Persist changed shortcut metadata to the appropriate local files.
13. Return the post-operation catalog.

Failure rules:
- Before catalog commit: return error and keep previous active.
- If creation of a new installation succeeds but catalog persistence fails, remove the newly created empty installation directory and `local.json`; report both the persistence error and any cleanup error.
- After catalog commit: keep new active and return a clear partial-reconciliation error; do not roll back.
- Recovery/retry behavior for Ctrl+C, crash, or post-commit projection/shortcut failure is an open implementation question; do not add a dirty marker in this phase without a separately agreed design.

## 13. Add Core installation delete flow; MCUDT-39161

Files:
- New `slt_core/commands/installation_delete.go`
- Shared helpers with set flow
- Tests

Sequence:
1. Normalize complete target path and require exact catalog match.
2. CLI obtains destructive confirmation before Core mutation.
3. Acquire global Core lock.
4. Reload catalog and exact-match target under lock.
5. Read target locals and run/verify target-specific process handling.
6. Determine whether active changes and choose oldest remaining successor.
7. Delete filesystem first: entire non-default dir or only default per-install content.
8. Remove catalog entry atomically.
9. If no entries remain, recreate empty default, add it, and make it active.
10. If active changed, project tools/SDKs and reconcile shortcuts; non-active delete does neither.
11. Return post-operation catalog.

Failure rules:
- Filesystem deletion failure leaves catalog unchanged.
- Catalog failure after deletion returns an error and leaves a remembered missing entry; repeating delete removes it.
- Default deletion must use an explicit allowlist of deletable content, never `RemoveAll(GlobalSltDir())`.

## 14. Consume the ShortcutManager extension; MCUDT-39161

**Active status (post-reorganization): out of scope for the installations
feature.** Another developer owns the real
`ReconcileInstallationShortcuts` body. Installations work defines the API,
wires Core call sites, and accepts the stub (`return nil`) as the integration
boundary. Do not implement shortcut create/remove/retarget logic in this
feature. Step 15 is complete. See the active [plan.md](../plan.md#14-consume-shortcut-reconciliation--out-of-scope-for-this-feature).

Files:
- [slt_core/shortcuts/api.go](slt_core/shortcuts/api.go)
- Generated shortcut mock
- Core installation reconciliation tests

Work (API / call-site only for this feature):
- Add only `ReconcileInstallationShortcuts(previousPkgs, activePkgs)`; keep all existing methods unchanged.
- Core calls it only when active changes.
- Empty active packages means remove previous shortcuts only.
- Land Core against the stub/API boundary; real OS shortcut behavior is a
  separate ownership track and does not block Steps 12, 13, or 15.

## 15. Add the Cobra command tree; MCUDT-39159

**Active status (post-reorganization): complete.** See
[plan.md](../plan.md#15-add-cobra-command-tree-mcudt-39159) and
[implementation_log.md](../implementation_log.md).

Files:
- Extend existing `slt_cli/cmd/settings.go`
- New `slt_cli/cmd/settings_installation.go`
- New `slt_cli/cmd/settings_installation_list.go`
- New `slt_cli/cmd/settings_installation_set.go`
- New `slt_cli/cmd/settings_installation_delete.go`
- CLI tests

Work:
- Follow existing nested Cobra patterns such as `lock` and `auth`.
- `list`: no positional args; call Core and render active marker/order.
- `set`: exactly one path; run process interaction through the shared CLI helper, then call Core.
- `delete`: exactly one complete path; support `--force`; confirm unless force/non-interactive/`SLT_CI=true`; use target-specific running interaction.
- Support global `--json` for all three. Successful list/set/delete emit the post-operation `{active, installations}` shape; errors use existing JSON/non-zero-exit conventions.
- Keep path/catalog/filesystem business logic out of Cobra handlers.

## 16. Prevent startup `SyncTools` races; MCUDT-40130

Files:
- [slt_cli/cmd/root.go](slt_cli/cmd/root.go)
- [slt_cli/cmd/root_test.go](slt_cli/cmd/root_test.go)

Work:
- Detect the `settings installation` command family before launching asynchronous startup `SyncTools(nil,nil)`.
- Skip startup sync for list/set/delete and close/satisfy `updateToolsDone` exactly as normal completion would.
- Set/delete perform authoritative projection; list intentionally does not mutate discovery files.
- Test all installation subcommands skip, unrelated commands retain startup sync, and shutdown never blocks on the completion channel.

## 17. Verify daemon compatibility without adding UI work; MCUDT-40130

Files:
- [slt_web_server/service/install/api.go](slt_web_server/service/install/api.go)
- [slt_web_server/webutil/webutil.go](slt_web_server/webutil/webutil.go)
- Daemon/web-service tests

Work:
- Do not create new installation routes or pages.
- Confirm singleton Core operations (list/locate/launch/running) resolve `SltDir()` during each operation rather than storing package paths at service creation.
- Confirm progress-scoped Core instances use the same dynamic resolver.
- Add an integration test: daemon starts on install A, another process atomically changes active to B, next list/locate request reads B without daemon restart.
- Confirm GUI.zip continues through assets and therefore writes under active `SltDir()/assets`.

## 18. Run the explicit hard-coded-path audit; MCUDT-40130

Search all modules for:
- `.silabs/slt`
- `SilabsDirectory()` followed by `slt`
- `SltDir()` used with `settings.toml`, auth, daemon, `tools.json`, or `sdks.json`
- hard-coded Conan/archive/temp/remotes paths
- `GetUserHomeDir()` (or equivalent) joined with `SLT_CONAN_HOME_DEFAULT_DIR_PATH` / `.silabs/slt/installs/conan` instead of `GetConanHomeDir()`
- `SilabsDirectory()/slt/engines` used as a global engine root instead of active `SltDir()/engines`

Classify and fix each hit:
- Global: settings, remotes, auth, Core lock, daemon, `temp/`.
- Active: local.json, local lock, assets, engines, Archive/Conan homes, package state, `apack_registry.json`.
- Shared outside: tools.json, sdks.json, logs.
- Executable-relative: `slt.ini` / `slt_default.ini` search in exe dir, `../..`, `../../..`.

Add regression tests for every corrected path and record intentionally unchanged fallback/error-message constants.

## 19. Integration and acceptance test matrix; MCUDT-40130

Automate with isolated home/global directories where possible:
- Fresh install and upgrade migration preserve existing packages/remotes; previous `<user-home>/.silabs/slt` is listed as default and stays active until the user `set`s another path.
- Create second install, including relative path and always-append-`slt` behavior.
- Select catalogued install and recreate a catalogued missing folder.
- List active first and missing entries in creation order.
- Install/uninstall/archive/Conan operations affect only active tree.
- Switch populated A→B and empty B→A; tools, SDKs, and shortcuts follow active.
- Preserve foreign `tools.json` rows.
- Delete non-active with target running prompt; discovery/shortcuts unchanged.
- Delete active; oldest remaining becomes active.
- Delete default; installation-independent files survive; `engines/` and other installation-dependent content are removed.
- Delete last; empty default is recreated.
- Folder deletion failure, catalog write failure, new-install cleanup after catalog write failure, and post-commit projection/shortcut failure follow documented semantics.
- Two processes attempting package/installations mutations serialize on global Core lock.
- Long-running daemon observes external active switch.
- Malformed catalog repair/failure cases match decisions.
- Text and JSON output/error contracts are stable.

## 20. Verification commands; MCUDT-40130

Run focused tests after each component, then:
- `go test ./...` in `slt_libs`
- `go test ./...` in `slt_core`
- `go test ./...` in `slt_cli`
- `go test ./...` in affected engine modules and `slt_web_server`
- Repository `./run_test_suite.sh`
- `go build -C ./slt_cli`
- `git diff --check`

Manually exercise the CLI with two local installation roots and a running daemon before declaring complete.

## 21. Future UI task — active-installation change notification

This is deferred UI/daemon work. It is required to refresh an already rendered
package page after an external CLI changes the active installation; the
active-directory cache in Step 3 alone does not update a passive UI.

```text
CLI switches A → B
      ↓
settings detects catalog/settings change
      ↓
installations emits validated active-installation change
      ↓
daemon emits “active installation changed” WebSocket event
      ↓
UI invalidates current package list and calls locate again
```

Files:
- [slt_libs/settings/section_installations.go](slt_libs/settings/section_installations.go)
- [slt_libs/installations/api.go](slt_libs/installations/api.go)
- Daemon WebSocket API/service and tests
- UI WebSocket consumer, package-list state, and tests

Work:
- Reuse the settings monitor, installations cache, and validated
  active-installation change subscription built in Step 3. The settings and
  installations layers must not import, call, or otherwise depend on daemon or
  UI packages.
- The daemon subscribes to the installations event and translates the
  notification into a
  WebSocket event for connected clients. Coalesce duplicate filesystem events
  and emit only after the replacement catalog has been parsed and validated.
- The UI subscribes while the installed-packages page is active. On an event,
  invalidate data associated with the previous active path and invoke the
  existing locate/package-list flow for the new active installation.
- On WebSocket reconnect, page activation, or missed-event recovery, the UI
  must fetch current active state rather than relying solely on notifications.
- Test an external CLI atomic A→B change with daemon and UI consumers, event
  delivery/coalescing, reconnect recovery, and no update for an unrelated
  settings-file edit that leaves `active` unchanged.

## Implementation log

Record completed work here as the development-plan steps are implemented. This
log is an implementation status record; it does not replace the design or its
acceptance criteria.

### Step 1 — installations settings schema — complete

Implemented:

- Added typed `[installations]` schema: `active` plus ordered
  `[[installations.entries]]` paths.
- Added runtime bootstrap/migration through `EnsureInstallations(sltDir,
  defaultPath)`. The default installation path is runtime data, so the section
  has no static `EnsureDefaults` template. Existing settings, including
  remotes and comments, are preserved and the new section is appended.
- Added structural validation for a declared catalog: non-empty active and
  entry paths. Catalog normalization, duplicate repair, and enforcing that
  active identifies exactly one normalized entry are deferred to Step 2. An
  absent section remains a valid upgrade input until the explicit migration
  helper runs.
- Added `LoadInstallations` and atomic `SetInstallations`; the latter replaces
  active and entries in one validated commit and preserves bytes outside the
  installations section.
- Extended the settings section registry to support validation-only sections
  whose bootstrap requires runtime data.

Deliberately deferred to later steps:

- Path normalization, duplicate/overlap repair, filesystem operations, and
  catalog orchestration belong to the new `slt_libs/installations` package in
  Step 2.
- Mock generation is deferred until a later step introduces a Core or shortcut
  consumer that requires a new interface mock.

Verification:

- Added focused migration, bootstrap, malformed-catalog, atomic-update, and
  invalid-candidate-no-write tests in `slt_libs/settings`.
- `go test ./settings` and `go test ./...` in `slt_libs` pass.
- `git diff --check` passes.

### Step 2 — `slt_libs/installations` — complete

Step 2 was delivered in logical sub-steps because it is substantially larger
than the surrounding plan items. All Step 2 API, filesystem-seam,
platform-path, and coverage work is complete.

#### Step 2a — catalog/path/filesystem foundation — complete

Implemented:

- Added the independent `slt_libs/installations` API and catalog model. It
  loads or migrates the catalog, normalizes and repairs entries, persists the
  complete catalog atomically through `slt_libs/settings`, and exposes set and
  delete target resolution.
- Path behavior is platform-native: all platforms use `filepath.Abs` and
  `filepath.Clean`; Windows uses case-insensitive comparison and rejects UNC
  paths, while Linux/macOS retain case-sensitive native path comparison. All
  platforms reject symbolic-link path components. No Windows path rule is
  applied on POSIX hosts.
- Added create-empty-installation (`local.json` only) and safe deletion
  primitives. Deleting a non-default installation removes its tree; deleting
  the default removes only installation-dependent files and preserves global
  settings/control files.
- Added catalog repair for normalized paths, duplicates, a missing active
  entry, and overlapping installation roots. Catalog paths must end in `slt`.

#### Step 2b — package-local filesystem seam — complete

- Added a narrow injected filesystem interface for installation lifecycle and
  path-validation operations, with the production `os` implementation kept
  inside `slt_libs/installations`.
- Replaced direct filesystem calls in installation creation, deletion,
  writability checks, and symbolic-link validation with that seam.
- Added deterministic failure tests for directory creation, writability, and
  deletion errors without relying on host permissions or destructive test
  setup.

#### Step 2c — platform path policy — complete

- Moved Windows-specific UNC and reparse-point/junction detection into
  Windows-only source files. POSIX builds retain native path semantics and do
  not apply Windows path rules.
- Kept common symbolic-link rejection for every platform and centralized the
  host-specific case-comparison policy behind platform functions.
- Added tests for relative-path normalization and symbolic-link rejection on
  all platforms, plus Windows-only UNC, reparse-point, and required
  double-`slt` set-path tests.

#### Step 2d — lifecycle and path matrix — complete

- Added overlap tests for both nesting directions and catalogued-missing-
  directory, symbolic-link, and unwritable-parent cases.
- Added non-default complete-tree deletion coverage.
- Added complete default-install preservation coverage: settings, auth, Core
  lock, daemon, and temp data survive while all installation-dependent files
  and directories are removed.
- Corrected parent-writability handling so filesystem `Stat` failures are
  returned instead of being treated as missing directories.

#### Step 2e — coverage gate — complete

- Added targeted tests for catalog validation/repair, lifecycle failures,
  unresolved targets, and path-validation edge cases.
- `Save` now persists the canonical repaired catalog rather than merely
  validating a repaired copy.
- `go test -cover ./installations` reports **90.4%** statement coverage.

Deferred to later plan steps:

- Core locking, command orchestration, process checks, and CLI confirmation.

### Step 3 — global and active directory accessors — complete

#### Step 3.1 — dependency and initialization audit — complete

- Confirmed that the existing package-global `sltDir` conflates the fixed
  global directory with the active installation directory. `Util.SltDir()`
  holds `configMutex`, initializes the legacy INI configuration when needed,
  and then returns that process-lifetime cached global path.
- Confirmed `loadConfig` currently depends on `loadSltDir` for its global
  `slt.ini` location and starts `createTemplateFile`; active-installation
  resolution must not use this initialization path, or it will recurse through
  configuration loading and preserve the stale cached directory.
- Confirmed `slt_libs/installations` is independent of `util`, so `util` may
  use it for active-catalog resolution without introducing the prohibited
  `util -> installations -> util` cycle.
- Identified the implementation boundary: introduce a fixed global-directory
  resolver based only on Wing-Go, keep legacy INI lookup rooted there, and
  initially resolve the active directory with a fresh catalog read. Step 3.9
  later replaces only the repeated `SltDir()` read with the validated,
  invalidating service. The existing focused util tests and generated
  `UtilAPI` mock are the affected test/interface surfaces.

#### Step 3.2 — fixed global directory and legacy INI separation — complete

- Added `UtilAPI.GlobalSltDir()` and renamed the cached fixed directory state
  to `globalSltDir`. Its initialization depends only on Wing-Go directory
  discovery/creation; it does not load legacy INI configuration or inspect the
  installations catalog.
- Re-rooted legacy `slt.ini` lookup and deletion at `GlobalSltDir()`.
  `SltDir()` temporarily delegates to the fixed accessor for compatibility;
  Step 3.3 will replace that behavior with active-catalog resolution.
- Stopped calling `createTemplateFile` from configuration loading. The legacy
  template code remains in the tree but is unused, as required by decision 62.
- Updated focused util tests and the current generated `UtilAPI` mock for the
  new accessor. Future mock generation is performed with the first later
  interface consumer that requires it.

Verification:

- Added a test proving `GlobalSltDir()` does not initialize legacy config.
- `go test ./util` and `git diff --check` pass.

#### Step 3.3 — active catalog resolution — complete

- At this point in the implementation, `Util.SltDir()` resolved the active
  entry through a fresh `slt_libs/installations` catalog read on every call.
  The fixed global directory was used only as the catalog/settings location
  and as the default entry for first-run migration. Step 3.9 supersedes the
  repeated direct read with the validated, invalidating active-catalog service.
- The initial implementation retained no active-directory value in the
  process. The final Step 3 design instead retains only cache state that is
  refreshed for local writes and external settings changes.
- The string-only compatibility method fails explicitly rather than silently
  falling back to the global directory. Step 3.4 will expose the recoverable
  error-returning preflight resolver for CLI and daemon request boundaries.

Verification:

- Added same-process active-switch coverage, including the guarantee that
  active resolution does not initialize legacy INI configuration.
- `go test ./util`, `go test ./...` in `slt_libs`, and `git diff --check`
  pass.

#### Step 3.4 — recoverable active-directory preflight — complete

- Added `UtilAPI.ResolveActiveSltDir() (string, error)`. It performs a fresh
  catalog read and returns malformed-catalog errors to the caller instead of
  requiring the legacy string-only accessor to panic. It remains fresh after
  Step 3.9, while `SltDir()` uses the invalidating validated service.
- `SltDir()` now delegates to this resolver and continues to fail explicitly,
  never silently returning the global directory on a catalog failure.
- Added malformed-catalog coverage for an empty active entry and updated the
  current generated util mock. Any future required mock generation belongs to
  the later step introducing that interface consumer.
- Isolated the synthetic `TestRootCmdError` subprocess from the unrelated
  startup `SyncTools` goroutine. This prevents that error-path test from
  migrating settings in the Jenkins service-account profile while preserving
  production startup behavior.
- Corrected settings compatibility exposed by the Jenkins macOS profile while
  retaining the generic strict-schema contract. Only
  `EnsureInstallations`, `LoadInstallations`, and `SetInstallations` use a
  catalog-specific parse/validation path: they preserve unrelated legacy or
  future sections and validate `[installations]` only. Legacy `[install]` /
  `check_updates` content can no longer make active-directory resolution fail
  or panic; generic settings APIs still reject undeclared keys as documented.

Verification:

- Added generic strict-schema coverage plus installations migration, loading,
  and replacement coverage for legacy `[install]`, arbitrary future sections,
  future multi-line values, and installations-namespace typo rejection.
- `go test ./settings ./installations` passes.

#### Step 3.5 — CLI and daemon active-catalog preflight — complete

- `cmd.Execute()` now resolves the active directory before it starts the
  background `SyncTools` task or prepares apack extension commands. A malformed
  catalog is therefore reported through the normal CLI error path instead of
  reaching the string-only `SltDir()` compatibility accessor and panicking.
- Help, version/changelog, `settings`, and log export do not need active
  installation state, so they skip both the preflight and installation startup
  work. Daemon commands still preflight for now because `setupOutputFiles`
  currently uses `SltDir()`; Step 5 will move daemon state to `GlobalSltDir()`
  and can then make daemon start/stop fully global operations.
- The daemon validates the active catalog before package API requests. On an
  invalid catalog it returns the standard package error envelope with HTTP 503,
  without invoking the package handler. Auth, distraction, log-export, and the
  GET daemon health route remain available for recovery.
- Added focused CLI command classification/startup tests and daemon middleware
  coverage for a malformed catalog. `go test ./cmd` in `slt_cli`,
  `go test ./daemon` in `slt_web_server`, and `git diff --check` pass.

#### Step 3.6 — generic settings-file monitor — complete

- Added `settings.SubscribeFileChanges`, a raw, thread-safe subscription API
  that reports a per-monitor monotonic `settings.toml` revision and returns an
  idempotent unsubscribe function.
- One monitor is shared per normalized settings directory. It watches that
  directory rather than `settings.toml` itself, debounces duplicate filesystem
  events from atomic replacement, invokes callbacks outside its lock, and
  stops when its final subscriber unsubscribes.
- The monitor falls back to a periodic file fingerprint check if `fsnotify`
  cannot start or later reports an error. It intentionally performs no TOML
  parsing and has no installations, daemon, or UI dependency.
- Added atomic-replacement, multiple-subscriber, unsubscribe, unavailable
  watcher, and stopped-watcher fallback coverage. `go test ./settings` in
  `slt_libs` passes.

#### Step 3.7 — cached installations section state — complete

- Added a shared, closeable `settings.InstallationsCache`, keyed by normalized
  settings directory. Multiple long-lived consumers share one synchronized
  cached `[installations]` section and one raw file-change subscription; the
  final `Close` releases both.
- `LoadOrMigrate` performs the existing installation-specific,
  legacy-compatible migration only on cache initialization, then returns
  defensive copies of the cached section. It does not add a generic typed
  settings-value cache.
- Every successful local `EnsureInstallations` or `SetInstallations` refreshes
  an existing cache synchronously. External atomic replacement is refreshed by
  the Step 3.6 monitor; malformed external content invalidates the cached
  section so a subsequent read reports the validation error rather than using
  stale catalog data.
- Added cache initialization/copy isolation, local write refresh, external
  atomic replacement, legacy/future-settings compatibility, sharing, and
  final-close lifecycle coverage. `go test ./...` in `slt_libs` and
  `git diff --check` pass. The Windows race-detector executable terminated
  with `0xc0000139` without reporting a race; normal tests pass.

#### Step 3.8 — validated active-installation change event — complete

- Added `installations.ActiveCatalogService`, above the shared settings
  section cache. It reuses the existing catalog normalization, overlap
  validation, and repair logic before retaining or publishing an active path;
  this keeps `settings` independent of `installations` and avoids an import
  cycle.
- Added thread-safe `SubscribeActiveChanges`. It emits only future A→B active
  changes, with the validated active path and a per-service monotonic
  generation. Initial load, remotes-only edits, and entries-only edits with
  unchanged active do not emit.
- A malformed external catalog marks the active service invalid, so `Active`
  returns the validation error instead of a stale path; no change event is
  emitted. `Close` releases both the event subscription and settings cache.
- Added validated local A→B, remotes-only no-event, and normalization/repair
  event coverage. `go test ./settings ./installations` passes.

#### Step 3.9 — `Util` integration with the installations cache — complete

- `Util` now retains one `installations.ActiveCatalogService` for its current
  fixed global settings directory. `SltDir()` reads the service's validated
  active path, so repeated calls do not reload or revalidate `settings.toml`.
  The service is backed by the single shared cached `[installations]` section;
  `Util` has no independent raw active-directory cache.
- `ResolveActiveSltDir()` is unchanged as the fresh, recoverable resolver for
  CLI and daemon preflight boundaries. `SltDir()` continues to preserve its
  existing string-only contract by panicking with the validation error when
  the long-lived service currently has no valid active catalog.
- If test configuration changes the process-global settings directory, the
  `Util` releases the old service and creates one for the new directory. In
  production the global directory is fixed for the process lifetime.
- Added coverage for cached local A→B updates, external atomic A→B replacement,
  malformed external catalog detection and recovery, and concurrent cached
  readers. Watcher fallback and multiple-settings-directory coverage remain in
  the Step 3.6/3.7 settings tests. `go test ./...` in `slt_libs` passes.

#### Step 3.10 — final audit cross-check — complete

- Rechecked the Step 3.1 boundaries. `GlobalSltDir()` is initialized only from
  Wing-Go under `configMutex`; it neither loads legacy INI configuration nor
  resolves the active catalog. Legacy `slt.ini` lookup/deletion remains rooted
  at that global directory (or the documented executable-relative staging
  search), so there is no `GlobalSltDir` → `SltDir` recursion.
- Rechecked active resolution. `ResolveActiveSltDir()` is still a fresh,
  recoverable catalog preflight. `SltDir()` uses one
  `ActiveCatalogService` per long-lived `Util`, backed by the shared settings
  cache and its local-write/external-change invalidation; it has no stale
  first-active-path or independent raw settings cache. Malformed external
  content is reported rather than exposing the prior active path.
- Rechecked the `UtilAPI` surface and generated mock: both
  `GlobalSltDir` and `ResolveActiveSltDir` are present, and focused util,
  settings, and installations tests cover initialization, migration,
  active switching, atomic replacement, recovery, cache fallback, and
  concurrent reads.
- Intentional later-step caller migrations: target-local snapshotting in
  `ReadLocals`/`SaveLocals` is Step **4**; global `core.lock`, auth, daemon,
  `tools.json`, and `sdks.json` paths are Step **5**; engine/conan/archive
  hard-coded paths and engine caches are Steps **6**, **6a**, and **18**;
  removal of the unused legacy `slt_template.ini` from CLI update flow is
  Step **7**. These are not Step 3 regressions.
- Corrected earlier direct-re-read wording in the plan to describe the final
  invalidating-cache design. Step 3 is complete.
- Follow-up cleanup: consolidated the duplicate cache-hit/first-load path used
  by `InstallationsCache.Load` and `LoadOrMigrate`, preserving its locking,
  defensive-copy, and callback behavior. Also removed a redundant scanner
  state flag; no catalog or cache semantics changed.
- Follow-up catalog cleanup: centralized settings-to-catalog and
  catalog-to-settings conversion, and the shared normalized-final-`slt`
  validation used by active and entry paths. `ActiveCatalogService` now reuses
  that conversion rather than maintaining a second copy.
- Added installations diagnostics for service creation, initial active-directory
  caching, active-directory changes, unchanged catalog refreshes, malformed
  catalog failures, and recovery. The settings monitor now logs watch startup,
  fallback to polling, and each detected `settings.toml` revision. These logs
  make active-installation behavior observable without changing CLI output.
- Generated mocks are created when a later Core or shortcut consumer first
  requires an interface mock; there is no standalone regeneration checkpoint.
- Platform-specific detection of remote mounted filesystems is not added here;
  Windows UNC rejection and cross-platform symbolic-link rejection implement
  the documented path-alias policy without imposing Windows behavior on POSIX.

Verification:

- Added catalog migration/repair, set/delete target, empty-install creation,
  default-content deletion, and filesystem-failure tests in
  `slt_libs/installations`.
- `go test ./installations ./settings`, `go test -cover ./installations`, and
  `go test ./...` in `slt_libs` pass.
- `git diff --check` passes.

### Step 4 — active `local.json` operation snapshot — complete

- Corrected the original target-specific design. `local.json` is active-
  installation state for all current package flows; non-active installation
  deletion must not inspect it or affect shortcuts/menu items. Active-install
  switching uses `UpdateInstalledShortcuts`, whose existing `ReadLocals` call
  reads the newly active installation.
- Kept `ReadLocals` and `SaveLocals` as the only public APIs. No `*At` API,
  `UtilAPI` change, generated-mock update, Core change, or shortcut change is
  required for this step.
- `ReadLocals` and `SaveLocals` now capture `SltDir()` once and use the same
  directory for `local.json`, `local.lock`, cleanup writeback, and
  `local.json.copy`. The package-private unlocked-save helper receives that
  captured directory explicitly, so an external active-installation switch
  cannot mix paths while an operation is in progress.

Verification is performed manually as agreed.

### Step 5a — global Core lock — complete

- `lockCore` now creates and retains `core.lock` at `GlobalSltDir()/core.lock`.
  The `flock` mechanism, process-local mutex, cancellation behavior, and
  wait-progress message are unchanged.
- Focused lock tests verify the lock uses a temporary global directory, does
  not consult the active directory, and preserves the wait/cancellation paths.

### Step 5b — global Core settings and remotes — complete

- `getManifestSources` now bootstraps and reads `settings.toml` remotes from
  `GlobalSltDir()`. It does not consult the active installation directory.
- Manifest assets remain installation-dependent and continue to be resolved by
  the assets API, so only their global configuration source moved.
- Focused manifest-source tests use `GlobalSltDir()`; one test uses distinct
  active/global directories to enforce the boundary.

Verification:

- `go test ./commands -run '^TestGetManifestSources' -count=1` in `slt_core`
  passes.
- `go test ./commands -run '^(TestLockCore|TestLockCoreCase2|TestLockCoreCase3|TestWithCoreLock|TestWithCoreLockResetsCancellation)$' -count=1`
  in `slt_core` passes.

### Step 5c — global authentication storage — complete

- `InitAuthStorage` now creates and uses `auth.json` and `auth.lock` under
  `GlobalSltDir()`, so the persisted login/session and restricted manifest
  remotes are unaffected by an active-installation switch.
- Existing atomic writes, file locking, keyring usage, and ephemeral-token
  behavior are unchanged. No switch hook or auth migration was added.
- Auth storage tests now expect the global directory; initialization explicitly
  verifies that the active directory is not consulted.

Verification:

- `go test ./auth -count=1 -timeout 90s` in `slt_core` passes.

### Step 5d — global daemon runtime state — complete

- `setupOutputFiles` now stores daemon runtime state and `daemon.lock` at
  `GlobalSltDir()/daemon`. The `.silabs/logs/slt` location for daemon, start,
  and stop logs is unchanged.
- Daemon start, stop, and run now skip CLI active-installation preflight and
  startup discovery. Package API requests retain their request-time active
  catalog validation, allowing global daemon management during catalog repair.
- Daemon tests use distinct global, active, and log directories to enforce the
  path boundary; CLI-root tests cover daemon's global-operation classification.

Verification:

- `go test ./daemon -count=1 -timeout 90s` in `slt_web_server` passes.
- `go test ./cmd -run '^TestRequiresActiveInstallation$' -count=1` in
  `slt_cli` passes.

### Step 5e — shared discovery-registry locations — complete

- `SyncTools` resolves `tools.json`, `toolsCopy.json`, and its existing
  SLT-internal coordination file from `filepath.Dir(GlobalSltDir())`.
- `SyncSDKs` resolves `sdks.json`, its copy, and its existing SLT-internal
  coordination file from the same stable shared directory.
- The existing lock/copy/atomic-replacement behavior remains SLT-internal;
  neither registry is treated as SLT-owned or assumed to be cross-product
  locked. Installation set/delete projection remains later work.
- Focused tests verify that neither path uses the active installation.

Scope correction: the previously proposed Step 5f for target-engine process
handling is removed. All engine use goes through Core (decision 60), and Core
operations hold the global `core.lock`; installation changes therefore wait for
any in-progress engine operation without a separate engine-process check.

Verification:

- `go test ./commands -run '^(TestSyncTools|TestSyncSDKs|TestGetSDKs)' -count=1 -timeout 90s`
  in `slt_core` passes.

### Step 5g — global-path audit cross-check — complete

- Audited the Step 5 production targets. `core.lock`, manifest remotes,
  `auth.json`/`auth.lock`, daemon state, `tools.json`, and `sdks.json` now use
  `GlobalSltDir()` or its parent as required; none derives its global/shared
  path from `SltDir()`.
- Intentional exceptions are documented: daemon `--local`, daemon request-time
  active validation, and installation-dependent local metadata/assets/engines
  belong to their owning later steps.
- Confirmed the Core-only engine execution decision; no Step 5f implementation
  is required.

Verification:

- `go test ./commands ./auth -count=1 -timeout 90s` in `slt_core` passes.
- `go test ./daemon -count=1 -timeout 90s` in `slt_web_server` passes.
- `go test ./cmd -count=1 -timeout 90s` in `slt_cli` passes.
- `git diff --check` passes.

### Step 6a — engine operation routing and path inventory — complete

- Mapped Core package flows through `EngineManager.GetEngines`; Engine Manager
  reads active `local.json` through `Util.ReadLocals`, performs version checks,
  and creates archive or apack engine APIs. It does not directly start
  `conan_engine` child processes.
- Identified `Apack.RunEngine` as the generic apack subprocess executor. The
  Engine Manager `apackEngine.runEngine` helper is the engine-specific
  boundary; it captures `SltDir()` once per Conan invocation and supplies
  child-only `SLT_CONAN_HOME` setup.
- Classified the remaining work: `InstallEngine` currently writes engine
  binaries through the Wing global root (Step 6c); `Apack.RunEngine` loads
  engine metadata from `<SltDir()>/engines` and `apack_registry.json` already
  follows `SltDir()`; Engine Manager cache safety is Step 6b and apack cache
  safety is completed in Step 6d. The Archive engine currently configures
  its cache only for `InstallPackages` (Step 6f).
- Preserved deliberately unchanged paths for later audits: the
  executable-relative Conan-engine install directory and the default Conan
  home fallback remain outside this step.

Verification:

- Updated the focused `Apack.RunEngine` test to require exactly one active
  directory lookup for an engine invocation.
- `go test ./apack -run '^TestRunEngine' -count=1 -timeout 60s` in `slt_libs`
  passes.

### Step 6b — Engine Manager active-installation orchestration — complete

- `EngineManager.GetEngines` and `GetInstalledEngines` now associate their
  package-global engine cache with the active installation directory. A
  catalog switch clears cached engine APIs and rebuilds only from the new
  installation's `local.json`; Engine Manager does not retain an installation
  list.
- A pre-existing cache with no recorded installation identity is bound once to
  the current active directory for compatibility. Only a known change from one
  active directory to another resets the cache.
- Both new-engine install and version-update paths create
  `InstallEngineParams` through one helper. It carries the active directory in
  `InstallDir`, captured once for the normal Engine Manager operation. Step 6c
  will use that value as the engine-binary destination.
- The existing local-package save flow, version-compatibility behavior, and
  global Core-lock ownership are unchanged.

Verification:

- Added focused coverage for new-engine and version-update directory capture,
  plus cache reset after an A → B active-installation change.
- `go test ./engines_manager ./slt_engine -count=1 -timeout 150s` in
  `slt_engines` passes.
- `git diff --check` passes.

### Step 6c — `slt_engine` per-active-installation binaries and registry — complete

- `InstallEngine` now writes the downloaded engine under
  `<InstallDir>/engines/<engine>`. `InstallDir` is the active installation
  snapshot passed by Engine Manager in Step 6b; `InstallEngine` no longer
  derives an engine destination from Wing's global Silicon Labs directory.
- An empty `InstallDir` fails explicitly before any existing engine directory
  can be removed or an archive can be unpacked.
- Confirmed no additional production path change was needed here:
  `Apack.RunEngine` already loads engine metadata under
  `<SltDir()>/engines`, and `apack_registry.json` already lives at the active
  installation root. Their cache invalidation is completed in Step 6d.
- `GetConanEngineInstallDir()` remains executable-relative and is unchanged.

Verification:

- Updated the successful `InstallEngine` test to use an explicit active
  installation and verify the engine is unpacked beneath it, without using
  Wing's global directory.
- `go test ./slt_engine ./engines_manager -count=1 -timeout 150s` in
  `slt_engines` passes.
- `git diff --check` passes.

### Step 6d — apack cache review — complete (**57**)

- Package-level `apacksMap` now records its owning active installation.
  `RunEngine` captures `SltDir()` once, clears a cache owned by another
  installation, and reloads the engine apack from the current tree. A
  dedicated mutex protects the package-level map; the existing output-callback
  mutex is unchanged.
- Each `Apack` instance now records the owner of its in-memory
  `apackRegistry`. `LoadApackRegistry` invalidates a registry from another
  installation before reading the current `apack_registry.json`.
  `CreateApackRegistry` records the cache owner only after the registry write
  commits successfully. Registry temporary files and the built-in Conan apack
  lookup use one captured active directory per operation.

Verification:

- Added focused A → B tests proving `RunEngine` reloads B's engine apack and
  `LoadApackRegistry` reloads B's registry rather than returning A's cache.
- `go test ./apack -count=1 -timeout 150s` in `slt_libs` passes.
- `git diff --check` passes.

### Step 6e — per-operation Conan home — complete

- Engine Manager's `apackEngine.runEngine` captures the active installation
  once and, for the `conan` engine only, passes
  `SLT_CONAN_HOME=<active SltDir()>/installs/conan` in the child-process
  parameters sent to generic `Apack.RunEngine`. No daemon or CLI
  process-global environment variable is set.
- The supplied `ApackParams` is copied before the Conan-specific environment
  value is added. An existing caller-supplied `SLT_CONAN_HOME` is replaced for
  the child, while other caller environment values and the original parameter
  object remain unchanged.
- Generic `Apack.RunEngine` remains engine-neutral; all Engine Manager Conan
  operations use `apackEngine.runEngine`, including install,
  uninstall, dependencies, initialize, editable, and remote operations.
  Direct `conan_engine` behavior, its test overrides, and its default fallback
  when `SLT_CONAN_HOME` is absent are unchanged.
- Follow-up audit corrected `conan_engine` remotes merge/restore resolution:
  production `remotes.json` and `slt-remotes.json` now resolve from
  `GetConanHomeDir()` and therefore the active installation's Conan home.

Verification:

- Added focused Engine Manager coverage that verifies the generic executor
  receives the active Conan home and that caller parameters are not mutated.
- `go test ./engines_manager -count=1 -timeout 150s` in `slt_engines` passes.
- `go test ./apack -count=1 -timeout 150s` in `slt_libs` passes.
- `go test ./cmd -count=1 -timeout 180s` in `slt_engines/conan_engine` passes.
- `git diff --check` passes.

### Step 6f — per-operation Archive/Wing download cache — complete

- Centralized Archive cache setup in `SltEngine.configureArchiveCache`.
  Install and uninstall each resolve the active installation once, ensure
  `<active SltDir()>/installs/archive`, and set it through the existing
  `WingGoAPI.SetDownloadCacheDirectory` seam before calling Wing package APIs.
- The Archive list, dependency, and active `local.json` flows do not call
  Wing's download-cache APIs, so they require no cache rebinding.
- Added a settable `w_api.DownloadCacheDirectory()` override in Wing-Go. The
  SLT `WingGoAPI` wrapper now sets both that accessor and the existing
  `w_pkg.DownloadCacheDirectory()` cache, so either Wing cache path resolves
  the active installation during an Archive operation. `w_loc` remains outside
  SLT package flows and now documents its future integration requirement.

Verification:

- `go test ./w_api -count=1 -timeout 90s` in `wing-go` and
  `go test ./util -count=1 -timeout 120s` in `slt_libs` pass.

- Added focused uninstall coverage for the active Archive cache path.
- `go test ./slt_engine -count=1 -timeout 150s` in `slt_engines` passes.
- `git diff --check` passes.

### Step 6g — integration audit and regression coverage — complete

- Rechecked all production Core → Engine Manager paths: package install,
  uninstall, dependency, download, editable, lock, engine-auth, and cancel
  operations reach the active-installation-aware Engine Manager or apack
  registry. No production caller bypasses the active engine/registry path.
- The audit found `postProcessManifestResources` /
  `copyConanRemotesJson`, an unused Core helper with no production caller. Its
  source and dedicated tests are intentionally commented out, so it is not
  treated as a current package-flow regression.
- Added successive A → B Archive-cache coverage, concurrent Conan dispatch
  coverage with distinct child `SLT_CONAN_HOME` values, and confirmation that
  the daemon process environment is not mutated.
- Confirmed the existing apack metadata cache, registry cache, and Engine
  Manager cache-switch tests cover their corresponding A → B transitions.
- Intentional Step 18 deferrals: the direct `conan_engine` default when
  `SLT_CONAN_HOME` is absent and the executable-relative/default
  `GetConanEngineInstallDir()` fallback remain for standalone compatibility;
  `w_loc` remains outside SLT package flows and documents its required setup.

Verification:

- `go test ./commands -count=1 -timeout 300s` in `slt_core` passes.
- `go test ./engines_manager ./slt_engine -count=1 -timeout 180s` in
  `slt_engines` passes.
- `go test ./cmd -count=1 -timeout 180s` in `slt_engines/conan_engine` passes.
- `go test ./apack ./util -count=1 -timeout 180s` in `slt_libs` passes.
- `go test ./w_api -count=1 -timeout 90s` in `wing-go` passes.
- `git diff --check` passes.

### Step 7 — correct `slt.ini` handling — complete

- Confirmed configuration loading keeps the three existing executable-relative
  `slt_default.ini` candidates and uses the fixed global directory only for
  the legacy `slt.ini` fallback. It does not consult `SltDir()` or any active
  installation path.
- `createTemplateFile` and the legacy `slt_template.ini` support remain in
  the tree, but configuration loading does not call them.
- Added regression coverage with an on-disk active-installation `slt.ini` and
  an executable-relative configuration. The executable-relative configuration
  wins, the installation file is never loaded, and no template file is
  created.

Verification:

- `go test ./util -count=1 -timeout 180s` in `slt_libs` passes.
- `git diff --check` passes.

### Shared util coverage — complete

- Added focused coverage for the retained legacy template writer, the native
  current-working-directory accessor, and the `Util.FileExists` forwarding
  method. The template test verifies first creation and a second no-op call
  without reintroducing template creation into normal configuration loading.
- `go test -coverprofile util_coverage.out ./util` reports **90.9%** statement
  coverage for `slt_libs/util`.

### Step 8a — `SyncTools` installation projection — complete

- Added unexported `Core.syncToolsInstallation` in
  `slt_core/commands/sync_tools_installation.go`. It reads the catalog and
  active `local.json`, fully rebuilds SLT-owned rows, and retains foreign
  `tools.json` rows. A row is SLT-owned when it is the current SLT CLI row,
  its path is beneath a catalogued installation, or it matches an active local
  package identity.
- The method accepts stale installation roots for a delete that has already
  removed its target from the catalog. `InstallationDelete` must pass that
  root, so still-existing rows beneath it remain SLT-owned and are removed.
- Current SLT CLI data is appended after only old system CLI rows are removed;
  foreign rows sharing the CLI ID remain intact. Cleanup now removes rows only
  when their paths no longer exist, rather than semver-pruning foreign rows.
- The helper comment records the precondition: catalog commit first, then read
  the newly active `local.json` and project it.
- The existing incremental `SyncTools` implementation was not changed. The
  new full projection uses the same global `tools.json` location and SLT-only
  lock/copy/atomic-replacement pattern. The helper is not on CoreAPI;
  `InstallationSet` / `InstallationDelete` will invoke it.
- Added coverage for populated A → B with A's package path still existing,
  switching to an empty installation, foreign-row preservation, malformed
  shared JSON repair, and shared-file creation failure.
- Added regression coverage for delete-after-catalog-commit, foreign CLI-ID
  preservation, and multiple existing foreign versions at the same path.

Verification:

- Focused `go test ./commands -run '^TestSyncToolsInstallation' -count=1`
  passes in `slt_core`.
- The complete `go test ./commands -count=1 -timeout 300s` suite reached an
  unrelated Windows fixture collision in
  `TestCore_EditableRemove_Conan_ErrEngineEditableRemoveExecFailed` while
  renaming shared `slt_libs/mocks/toolsCopy.json`. The test passes alone.
- `git diff --check` passes.

### Step 8b — `SyncSDKs` installation projection — complete

- Added unexported `Core.syncSDKsInstallation` in
  `slt_core/commands/sync_sdks_installation.go`. After catalog commit, it
  reads the current active `local.json` and delegates to the established SDK
  grouping/consolidation and atomic shared-file write path. The existing
  incremental `SyncSDKs` method is unchanged.
- The full projection retains `UserAdded` registered/editable extensions only
  for SDK groups generated by the current active installation; all generated
  SDK groups from the previous installation disappear. An empty active
  installation writes an empty SDK projection.
- Malformed `sdks.json` remains a recoverable projection error without
  overwriting the corrupt shared file. Shared-file write failures are returned
  unchanged, so `InstallationSet` / `InstallationDelete` can report the
  documented post-commit partial failure.
- The helper is not on CoreAPI; those Core methods will invoke it.

Verification:

- `go test ./commands -run '^TestSyncSDKsInstallation' -count=1` passes in
  `slt_core`.
- `go test ./commands -run '^(TestSyncSDKs|TestGetSDKs|TestConsolidateSiSDKs)'
  -count=1` passes in `slt_core`.
- `git diff --check` passes.

### Step 8c — shared projection contract and command integration boundary — complete

- `CoreAPI` and its generated mock are unchanged: discovery projections are
  not part of the public Core contract. Existing clients continue to use only
  `SyncTools`, `SyncSDKs`, and `GetSDKs`.
- The projections are unexported Core helpers. Future `InstallationSet` /
  `InstallationDelete` will call them after catalog commit; delete passes the
  former root into `syncToolsInstallation`. A projection error reports a
  post-commit partial failure without rolling back the catalog.
- Shared registry locations and SLT-only lock/copy/replace behavior are
  unchanged. The interface does not imply ownership of `tools.json` or
  `sdks.json`, or add a cross-product lock.
- The ordinary CLI startup `SyncTools` path remains incremental. Future
  installation commands skip that asynchronous incremental update and own
  the full projections inside Core.

Verification:

- Focused `TestSyncToolsInstallation` and `TestSyncSDKsInstallation` tests
  cover the two projections through their unexported helpers.

## Suggested review slices

1. Settings schema + installations manager + mocks.
2. `GlobalSltDir`/dynamic `SltDir` + global path migration + INI handling.
3. Engine homes and hard-coded-path audit.
4. Discovery projections + startup sync guard.
5. Running-process explicit-target support + Core list/set/delete.
6. Shortcut integration + CLI commands/output.
7. Daemon and end-to-end acceptance coverage.
