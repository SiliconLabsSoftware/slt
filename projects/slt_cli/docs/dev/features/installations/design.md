# Installations design

## Installation model

An installation is the local directory the user supplied, used as-is. The
catalog is stored in global settings and records ordered entries plus the
active entry. The initial `<user-home>/.silabs/slt` directory is the default
catalog entry and remains active during migration from a single-installation
setup. That default path is the only installation required to end in `slt`.
Step 21 replaces the earlier append-if-missing-`slt` rule; see
[steps/21-path-as-is-dev.md](steps/21-path-as-is-dev.md).

`GlobalSltDir()` is always `<user-home>/.silabs/slt`. `SltDir()` resolves the
catalog's active installation. Global and active paths must never be used
interchangeably.

The Electron **Choose Installation Directory** prompt stores its decision as
`location_confirmed` in the `[installations]` section of
`GlobalSltDir()/settings.toml`. The persisted Boolean is authoritative after
initialization: false shows the prompt and true hides it. A missing key is a
one-time unclassified state, not another spelling of false. Catalog writes
preserve both explicit values and preserve missing until the Electron startup
flow or a successful installation set/create initializes it.

## Choose Installation Directory startup classification

The 26Q4 (1.3.1) installer shows **Choose Installation Directory** only for a
completely new Electron installation. Updating an already registered
Simplicity Installer must not show it. Initialization follows these rules:

1. If `location_confirmed` is present, use its value without consulting
   `tools.json`. Explicit false continues to show the prompt, including when a
   user manually set it.
2. If the key is missing and a valid, non-empty `simplicity-installer` entry
   exists in `<user-home>/.silabs/tools.json`, persist
   `location_confirmed = true`.
3. If the key is missing and `tools.json` is missing, unreadable, malformed,
   empty, or lacks a non-empty `simplicity-installer` entry, persist
   `location_confirmed = false`.

The tools entry is migration evidence only. Classification is read-only and
does not require the recorded executable path to exist; an update can replace
that path. Once either Boolean is persisted, later starts never reclassify it
from `tools.json`.

### UI-only execution and CLI performance

Electron starts SLT with the hidden, internal option:

```text
slt daemon --start --json --initialize-installation-location
```

Only that option invokes the dedicated location initializer. It runs and
persists the result before the daemon-start command returns the daemon URL,
including when the daemon was already running. Ordinary `slt daemon --start`
and browser `--open` flows do not initialize the flag.

Generic catalog paths must not perform this work. In particular,
`PrepareLoadOrMigrate`, `LoadOrMigrate`, CLI active-installation preflight,
daemon catalog bootstrap, package commands such as `slt install`, and ordinary
`slt settings installation list` must not read or unmarshal `tools.json` for
this feature. Starting the daemon without the internal option also leaves a
missing key unclassified. Detecting TOML key presence may reuse metadata from
the settings parse already being performed, but must not add shared-file I/O
to those hot paths.

A fully successful `InstallationSet` or `InstallationCreate` initializes the
flag to true, including a healthy active-path set no-op. This covers a user who
selects an installation from the CLI before ever starting the UI. Validation
failures, process conflicts, and committed partial failures do not confirm the
location. Delete does not initialize the flag. Existing explicit values remain
preserved by catalog operations except where a successful confirm, set, or
create intentionally records true.

### Ordering, locking, and response behavior

The daemon-start command establishes the required order:

1. classify and persist missing `location_confirmed`;
2. return the daemon URL to Electron;
3. load the UI and return `locationConfirmed` through the unchanged
   `GET /api/installations` response;
4. run the existing post-load `fetchLocate`/`fetchSync` flow.

Because an explicit value exists before Electron can self-register,
`fetchLocate`/`fetchSync` cannot change the classification evidence. No extra
installation-list request, state-changing GET behavior, cache bypass, or
renderer/main IPC handshake is required. `/api/installations` remains the
source used by the renderer to show the prompt for false and hide it for true.

Initialization and persistence use `GlobalSltDir()/core.lock`. Repeated
Electron starts are idempotent because an explicit value returns before
`tools.json` is read. Tools-file absence, unreadable content, or malformed
content is classification false, not an initialization failure.

A lock or settings read/write failure makes the Electron-specific daemon-start
command fail before returning its URL. Electron retains its existing daemon
startup error handling rather than loading the page and showing the
installation-list Retry dialog. This startup-error difference is an accepted
trade-off for eliminating the classification race and IPC coordination.

The internal option is invocation context, not a security boundary; another
local client can pass it. No additional authentication is introduced.
Browser-only GUI sessions do not use the option, and no new browser support is
part of the 26Q4 change.

Diagnostic logs record every intentional confirmation decision: the effective
`location_confirmed` value, whether the directory popup will be shown or
hidden, and the reason. Initialization distinguishes an explicit setting, an
existing `simplicity-installer` entry, an absent entry, an unreadable tools
registry, and malformed JSON. Successful confirm/set/create operations log
that they persisted true. Logs may include file paths and parse/read errors but
must not include `tools.json` contents.

## File ownership

| Scope | Files and directories |
|---|---|
| Global SLT control state | `settings.toml`, remotes, auth, `core.lock`, daemon state, and temporary control data under `GlobalSltDir()` |
| Active installation | `local.json`, assets, `engines`, engine homes under `installs`, and `apack_registry.json` |
| Shared external discovery | `<user-home>/.silabs/tools.json` and `sdks.json` |
| Logging | `<user-home>/.silabs/logs/slt` |

Deleting the default installation removes only its installation-dependent
content. It preserves global settings, credentials, lock, daemon, and temp
state. Deleting a non-default installation removes its complete catalogued
directory.

## Catalog and path invariants

- Catalog entry order is creation order; list renders active first then the
  remaining entries in that order.
- All catalog paths are normalized local absolute paths. They are not required
  to end in `slt`. `repair()` applies this on every catalog load and save:
  drop the old final-component check, and keep the other `normalize()` checks
  (absolute, local, no symlink/alias, no UNC/network path).
- Relative set input is resolved from the current working directory and cleaned
  with host-OS semantics. Windows comparison is case-insensitive; Linux and
  macOS comparison is case-sensitive.
- `set` uses the normalized input as-is. It does not append `slt`. It then
  selects a registered destination or validates and creates an absent or empty
  one. CLI and UI share that rule.
- A new destination must not be the same as, a parent/ancestor of, or a
  child/descendant of any catalogued installation. There is no separate
  nested-`slt` rejection. Emptiness is checked on that exact folder: missing →
  create it; present and non-empty → reject.
- `delete` requires that same complete catalog path. It does not append `slt`
  and does not require the path to end in `slt`. Deleting a non-default
  installation removes that directory completely. Example: create
  `c:\temp\blah1` (it did not exist), then delete it → remove `c:\temp\blah1`.
- Symlinks and aliases are rejected on every platform. Windows also rejects
  UNC/network paths and junctions. macOS root compatibility aliases used by
  `os.TempDir()` are allowed.
- Invalid hand-edited entries, empty active state, and overlaps fail
  validation. Duplicate entries repair by retaining the first; a valid active
  path absent from entries is appended. Successful repairs persist atomically.

User-facing installation copy must not use the word `SLT`. Use **Simplicity
Installer**, or omit the product name. This applies to Setup new, Choose
Installation Directory, and other installation UI text.

### Setup new destination and confirmation — review #8

**Status:** path shape updated by Step 21 (path-as-is). See
[steps/21-path-as-is-dev.md](steps/21-path-as-is-dev.md). Earlier append-if-
missing-`slt` use cases are obsolete; do not implement new work from them.
Registered-destination handling and “Setup new never switches” remain.

Windows examples below have equivalent macOS/Linux behavior with host
separators and case rules. Setup new accepts an absolute installation path.
CLI `set` also accepts relative input, resolved from its working directory.
Neither appends `slt`.

#### Use case 1 — Enter a new folder

1. Enter `D:\Kits\blah` in Settings > Setup > Installation Directory and click
   **Setup new**.
2. Show the confirmation with that path as entered:

   > A new, empty installation will be created at `D:\Kits\blah` and made active. Do you want to proceed?

3. Offer **Cancel** and **Setup new**. Cancel preserves the input and makes no
   mutation request. Confirmation submits that same path through the existing
   set endpoint with `createOnly: true` and `stopRunning: false`.
4. Core creates and activates it only if it is unregistered and absent or an
   empty directory. Emptiness is checked on `D:\Kits\blah` itself. Existing
   process-confirmation rules still apply when leaving the active installation.
5. On Windows, the confirmation also shows: “Warning: Note that on Windows,
   tools may have path length limitations.”

#### Use case 2 — Enter a registered destination

1. A is active; B is registered at `D:\Kits\B`.
2. Enter `D:\Kits\B` through Setup new.
3. On confirmation, Core rejects the creation request and reports that the
   installation is already registered and should be activated from its row.
   A remains active and B's packages are preserved. This also applies to a
   destination already active or registered but missing on disk.
4. Activate an existing healthy installation through its row's normal switch
   confirmation. Setup new never doubles as switching or missing-entry repair.

The UI trims trailing separators using the daemon path style from the loaded
catalog and submits that same path. It does not append `slt`. Core owns
normalization and authoritative validation under the existing global mutation
lock. No `InstallationSetPreview` method, preview endpoint, or separate
preview loading/error state is used.

CLI `slt settings installation set` shares the path-as-is and new-destination
rules, but keeps its combined select/create behavior: a registered result is
selected, an already-active healthy result is a no-op, and a missing registered
result uses the existing recreation flow. These repair/default-recreation
flows do not receive the new-creation emptiness restriction. The daemon maps
`createOnly: true` to `CoreAPI.InstallationCreate`; ordinary switching still
calls `InstallationSet` through the same HTTP route and response envelope.

## Settings and active-directory resolution

The Settings parent route redirects to Simplicity Home before data fetching.
The shell starts installation loading immediately so the view's existing
progress/error/Retry states represent the wait. Optional Electron version
retrieval is independent. `fetchAll` currently loads installations only;
remotes transport/draft methods are retained for future support without GET,
PUT, or autosave wiring in the current Settings shell.

The generic settings component remains strictly typed. The installations
section reads and replaces only `[installations]`, preserving unrelated user
settings even when they are unknown to `settings.SettingsToml`.

Settings monitoring invalidates cached installations state after an atomic
settings-file replacement. `Util.SltDir()` reads that cache rather than
reloading the catalog on every call. The cache exposes an installations-specific
active-change callback for later daemon/UI notification; settings itself has no
daemon or UI dependency.

`ActiveCatalogService` validates snapshots and compares the active path and
ordered catalog paths with its last valid snapshot. Either change emits the
existing notification, including deletion of an inactive installation. Initial
load and unchanged snapshots emit nothing; invalid snapshots are never
published. The last valid snapshot is retained for comparison after recovery.
The daemon forwards the snapshot through `active_installation_changed`; the
UI compares active-first display order before deciding whether a catalog GET
is needed. Changes to package counts alone are outside this notification.

## Concurrency and operation order

`GlobalSltDir()/core.lock` is the single SLT mutation lock. Package mutations,
installation set/delete, and engine operations serialize on it. There is no
per-installation replacement lock.

Set and active delete commit the catalog before side effects such as discovery
projection and shortcut reconciliation. If a later side effect fails, retain
the committed catalog change and report a post-commit partial failure. The
recovery story for interruption during these side effects remains open.

## Discovery projections

Existing public Core methods `SyncTools`, `SyncSDKs`, and `GetSDKs` remain the
fast incremental paths for ordinary startup and package operations.

Internal Core helpers `syncToolsInstallation` and `syncSDKsInstallation` fully
project discovery state after an active-installation change. They are not on
`CoreAPI`; future `InstallationSet` and active `InstallationDelete` own their
invocation after catalog commit.

`tools.json` is shared with other products. SLT removes and rebuilds only
SLT-owned rows, preserves foreign rows, and coordinates only SLT writers using
the existing lock/copy/atomic-replace behavior. `sdks.json` follows active SLT
state but is also a shared global file. Neither file is moved into or deleted
with an installation.

For a delete, `syncToolsInstallation` receives the former root so rows below a
now-uncatalogued, still-existing directory remain identifiable as SLT-owned.
CLI startup's asynchronous incremental `SyncTools` must be skipped for the
installation command family, otherwise it can re-add rows from the old active
installation.

## Engines, cache, auth, and daemon

- Engines are installed on demand per active installation under `engines/`.
- Conan uses `SLT_CONAN_HOME=<active>/installs/conan` for each child process.
- Archive/Wing download cache is configured per operation beneath the active
  installation; Wing's unrelated global roots remain unchanged.
- `apack_registry.json`, local packages, assets, and engine caches follow the
  active installation.
- Auth remains one login per user under the global directory; switching an
  installation does not change a login/session.
- Daemon runtime state remains global. The daemon must resolve active paths for
  each request and later translate active-installation changes into a UI event.

## CLI ownership

Core owns catalog mutation, filesystem changes, active selection, discovery
projection, and partial-failure results. Cobra handlers own argument parsing,
interactive deletion confirmation, JSON/text output, and exit behavior.

The command family is `slt settings installation {list,set,delete}`.

## Shortcut reconciliation ownership

Set and active delete call
`ReconcileInstallationShortcuts(previousPkgs, activePkgs)` after catalog
commit. Defining that API and invoking it from Core is part of this feature.
Implementing the real desktop / Start Menu create/remove/retarget body is
**not**: it is owned separately, and a no-op stub on this branch is an accepted
integration boundary.

