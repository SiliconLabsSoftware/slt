# Installations implementation plan

Steps 1–8 are complete. Their outcomes are summarized in
[implementation_log.md](implementation_log.md); detailed original planning is
preserved in the [archive](archive/slt_installations_full_history.md).

## 9. Update package operations; MCUDT-39129

Update install, uninstall, update, editable, download, archive, and related
package flows found by the path audit. Detailed substeps, audit results, and
operation-specific decisions are in
[steps/09-package-operations.md](steps/09-package-operations.md).

Status: 9.0–9.4 are complete. Step 9.5 is unblocked (Step 15 CLI exists) and
remains open until the A/B package-operation cross-check is run.

## 10. Extend running-process support; MCUDT-39129

Add target-aware running-process support without changing catalog active.
Detailed substeps and the future installation-command integration contract are
in [steps/10-target-running-processes.md](steps/10-target-running-processes.md).

Status: Step 10 is complete (10a–10d).

## 11. Add Core installation list; MCUDT-39161

Detailed Core API work for Steps 11–13 is in
[steps/core_api.md](steps/core_api.md#step-11--installationlist-mcudt-39161).

Status: complete (11a–11c).

## 12. Add Core installation set; MCUDT-39161

The sole ordered implementation plan is the eight numbered items in
[Step 12 of `steps/core_api.md`](steps/core_api.md#step-12--installationset-mcudt-39161).
Do not add an alternate Step 12 subdivision in this roadmap or another
document. Item 7 calls
`ReconcileInstallationShortcuts(previousPkgs, activePkgs)` after catalog
commit; the real shortcut body is owned outside this feature (Step 14).

Status: complete. The Core set flow and its tests are implemented and call
the ShortcutManager extension. Shortcut create/remove/retarget logic itself
is out of scope here.

## 13. Add Core installation delete; MCUDT-39161

Detailed Core API work is in
[steps/core_api.md](steps/core_api.md#step-13--installationdelete-mcudt-39161).

Status: complete. The Core delete flow is implemented and calls
`ReconcileInstallationShortcuts` when active changes (or the last/default
install contents are replaced). Shortcut create/remove/retarget logic itself
is out of scope here.

## 14. Consume shortcut reconciliation — out of scope for this feature

**Out of scope.** Another developer owns the real
`ReconcileInstallationShortcuts(previousPkgs, activePkgs)` implementation.
This feature only defines and calls the ShortcutManager API extension:

- Call it when an active selection changes, or when deleting the final
  default installation recreates its contents at the same active path.
- An empty active package list removes previous shortcuts only.
- Do not call it when deleting a non-active installation.

The stub on this branch (`ShortcutsManager.ReconcileInstallationShortcuts`
returning `nil`) is sufficient for installations Core/CLI work. Do not
implement or extend shortcut create/remove/retarget logic as part of this
feature; land against the stub/API boundary. Step 15 is complete.

## 15. Add Cobra command tree; MCUDT-39159

Add `slt settings installation list`, `set <path>`, and `delete <path>`.

- Keep handlers thin and delegate all catalog/filesystem behavior to Core.
- `list` has no positional arguments and renders active marker/order.
- `set` accepts exactly one path.
- `delete` requires one complete path, supports `--force`, and confirms unless
  force/non-interactive/`SLT_CI=true` applies.
- Support global `--json`; success returns the post-operation active and
  installations shape, while errors follow existing JSON/nonzero conventions.

Status: complete. Nested under existing `slt settings`:
`settings_installation.go`, `settings_installation_list.go`,
`settings_installation_set.go`, and `settings_installation_delete.go`, with
CLI unit tests in `settings_test.go`. Shared helpers cover text/JSON catalog
output and the Step 10d process-conflict retry contract.

## 16. Prevent startup SyncTools races; MCUDT-40130

Detect the `settings installation` command family before root startup launches
asynchronous `SyncTools(nil, nil)`. Skip it for list/set/delete while still
satisfying the normal completion channel. Set/delete own the authoritative
full projection; list does not mutate discovery files. Test both the skip and
ordinary-command behavior.

Status: **behavior already satisfied; dedicated tests still required.**

Review (no production change): `Execute()` only starts async
`SyncTools(nil, nil)` when `requiresActiveInstallation` is true. That helper
returns false for every `settings …` command, including
`settings installation list|set|delete`, and then closes `updateToolsDone`
immediately so shutdown still drains the channel. Set/delete already run
authoritative Core projections; list does not mutate discovery files. The
plan’s narrower “installation family” wording is covered by the broader
existing `settings` exemption (which also skipped SyncTools for
`settings reset` before this feature). Do **not** add a separate SyncTools
path unless a later decision wants `settings reset` to sync again.

Deferred tests (prefer `slt_cli/cmd/root_test.go`):

- `settings installation list|set|delete` do not invoke `updateToolsAsyncFn`
  and still satisfy `<-updateToolsDone` without hanging.
- An ordinary package command (for example `locate`) still starts startup
  SyncTools when active-installation preflight succeeds.
- Existing failed-preflight coverage continues to block SyncTools.

## 17. Verify daemon compatibility; MCUDT-40130

Do not add UI routes/pages yet. Verify daemon Core operations resolve active
state per operation rather than retaining package paths created at service
startup. Add an integration case: daemon starts on A, another process switches
to B, and the next list/locate request resolves B without daemon restart.

## 18. Repeat hard-coded-path audit; MCUDT-40130

Search all modules for `.silabs/slt`, `engines`, `assets`, `installs`,
`apack_registry`, `local.json`, `tools.json`, `sdks.json`, `auth.json`,
`core.lock`, `daemon`, `temp/deps.json`, `SltDir()`, and `GlobalSltDir()`.
Classify every remaining occurrence as global, active-installation, shared, or
executable-relative. Fix or explicitly document every classification.

## 19. Verification; MCUDT-40130

Run module tests, focused platform-specific path tests, the hard-coded-path
audit, formatted diff checks, and manual CLI scenarios against multiple active
installations. Meet the repository's 90% unit-test coverage requirement for
new/changed packages before final delivery.

## 20. Add installation management to the Settings UI

Implement Settings > Setup > Simplicity Home using the behavior shown in
[`simplicity-installer.html`](simplicity-installer.html) and
[`assets/settings-installations.png`](assets/settings-installations.png) using
the existing Core installation operations and the team's 2026-10-15 naming
and Electron-only Browse decision. The ordered substeps,
including the daemon API and UI test work, are in
[`steps/20-ui-install-settings.md`](steps/20-ui-install-settings.md).
Manual verification for 20.1–20.7 is in
[`tests/20-ui-settings-manual.md`](tests/20-ui-settings-manual.md).

Status: 20.1–20.7 are implemented. Manual acceptance for those remains to be
executed. The daemon API, Settings store, and Simplicity Home view are
implemented, including the final labels/confirmation text, default Settings
selection, lower-left Back button, browser manual path entry, and Electron
native Browse. The custom folder picker and its daemon API have been removed.
Running-process confirmation and explicit stop-and-retry are implemented for
selection, Setup new, and deletion. External active-installation notifications
now refresh the catalog and open package view without restarting the daemon.
Event/response coalescing and stale response guards are covered alongside real
store/HTTP behavior, production Settings navigation, catalog states, mutation
errors, and native picker contracts. Known broader-suite failures are recorded
in the substep verification notes.

**20.8 — Choose installation location on first UI start** is the completed
baseline. Its implementation history is in
[`steps/20-ui-install-settings.md`](steps/20-ui-install-settings.md); the 26Q4
startup-classification revision is Step 25 below.

1. 20.8.1 Persist the prompt flag — complete (`location_confirmed` in
   `GlobalSltDir()/settings.toml` `[installations]`)
2. 20.8.2 Return the flag and record acceptance in Core — complete
3. 20.8.3 Expose acceptance through the daemon — complete
4. 20.8.4 Extend the Settings store — complete
5. 20.8.5 Add the startup dialog — complete
6. 20.8.6 Cover the startup dialog — complete

## 21. Update logic for the installation path

Stop appending `slt` to user-supplied installation paths. Use the entered path
as-is for create/set/list/UI. Create the folder if missing; if present, it must
be empty. Same behavior for CLI and UI. The only exception is the default
installation, which remains `<user-home>/.silabs/slt`. Non-default delete
removes the catalogued directory itself. Full requirements, cons/decisions, and
the implementation breakdown are in
[steps/21-path-as-is-dev.md](steps/21-path-as-is-dev.md).

## 22. Integration and acceptance matrix; MCUDT-40130

Cover migration, second installation creation, path-as-is create/set behavior,
selection/recreation, list ordering, active-only package operations, populated
and empty switches, discovery/shortcut behavior, all delete variants, failure
semantics, global-lock serialization, daemon active switching, malformed
catalogs, and stable text/JSON contracts.

## 23. Future Core cancellation context

Make `Cancel()` independent of a fresh active-installation lookup while an
operation is running. A package operation that holds the global Core lock must
record the engine instances it resolved for that operation, together with its
active-installation target. `Cancel()` then cancels that recorded set instead
of calling `GetInstalledEngines()` again.

- Do not make `Cancel()` acquire the global Core lock: it may be cancelling the
  operation that already holds that lock.
- Define lifetime, synchronization, cleanup, and no-active-operation behavior
  for the recorded context.
- Cover cancellation while an active-installation switch is waiting, and the
  future case where external settings change detection is present.

## 24. Final Core installation-flow helper review

After the functional implementation and tests are complete, review
`installation_list.go`, `installation_set.go`, and `installation_delete.go`
for small, behavior-preserving shared helpers. In particular, assess whether
the locked catalog setup in `beginInstallationSet` and
`beginInstallationDelete` can be shared without weakening their distinct input,
locking, or mutation contracts. Do not perform this refactor during the
feature steps; it is final polishing only.

## 25. Show Choose Installation Directory only for a new Electron installation

Implement the 26Q4 (1.3.1) behavior in
[design.md](design.md#choose-installation-directory-startup-classification).
An update of an already registered Simplicity Installer must not show the
prompt. Keep classification out of generic catalog loading and CLI hot paths.
Do the production steps first; add or change test coverage only in the final
test step.

### 25.1 Preserve missing separately from explicit false — complete

Completed on 2026-12-04. `InstallationsSection` now exposes read-only presence
and explicit-value helpers while retaining the ambiguous explicit-false state
as unexported migration metadata. Loading records TOML key presence, rendering
writes an explicitly initialized false, and cache clone/comparison and catalog
save preserve that state. Generic catalog load decisions are unchanged and no
tools-file I/O was added. Existing focused settings and installations tests
pass; new coverage remains deferred to Step 25.6.

Retain whether the TOML key `installations.location_confirmed` was present,
using unexported settings migration metadata rather than another user-editable
setting. Rendering must preserve a genuinely missing key and must write an
explicitly initialized false as `location_confirmed = false`.

Carry the presence state through settings cache cloning/comparison and catalog
save. Existing explicit false and true values must survive all ordinary
catalog operations. This step must not read `tools.json` or change the generic
catalog load decision.

### 25.2 Add the dedicated location initializer — complete

Completed on 2026-12-04. Core now exposes a dedicated initializer that runs
under `GlobalSltDir()/core.lock`, returns before reading shared discovery state
for an explicit setting, and otherwise classifies the read-only `tools.json`
snapshot. The settings helper creates a missing installations section and
persists the explicit classification in one section replacement. Missing,
unreadable, malformed, empty, and entry-absent tools state initializes false;
a non-empty `simplicity-installer` entry initializes true without checking its
path. Generic catalog loading remains unchanged. Existing focused settings,
installations, and Core tests pass; new coverage remains deferred to Step
25.6.

Add a Core operation used only by the Electron-specific daemon-start option.
Under `GlobalSltDir()/core.lock`, it must:

1. ensure the installation settings section exists;
2. return without other I/O when `location_confirmed` is already present;
3. when missing, inspect `<user-home>/.silabs/tools.json` without modifying it;
4. initialize true only for a valid non-empty `simplicity-installer` entry;
5. initialize false for missing, unreadable, malformed, empty, or entry-absent
   tools state;
6. persist the explicit result once.

Do not validate that the recorded installer executable still exists.
`PrepareLoadOrMigrate`, `LoadOrMigrate`, active-installation resolution, daemon
bootstrap, and ordinary CLI commands must not call this initializer or read
and unmarshal `tools.json` for this feature.

### 25.3 Add the internal Electron daemon-start option — complete

Completed on 2026-12-04. The hidden daemon flag
`--initialize-installation-location` invokes
`InstallationInitializeLocationConfirmation` before `daemonAPI.Start`, so the
classification completes before any new or already-running daemon URL is
returned. Initialization failure prevents daemon start and uses the existing
command error path. The flag is rejected without `--start`; ordinary daemon
start and browser-open behavior are unchanged. Existing CLI tests pass; new
flag-specific coverage remains deferred to Step 25.6.

Add the hidden internal option `--initialize-installation-location` to
`slt daemon --start`. Electron starts SLT with:

```text
slt daemon --start --json --initialize-installation-location
```

Run the dedicated initializer before returning the daemon URL, including when
the daemon is already running. A failure must use the existing daemon-start
error result and must not return a successful URL. Starting without the option,
including browser `--open`, leaves a missing key unclassified. Treat the option
as invocation context rather than authentication; do not add a new security
mechanism.

Keep `GET /api/installations` unchanged. It continues to return
`locationConfirmed` for popup presentation but does not initialize the value.
Do not add another HTTP endpoint, a state-changing GET branch, or cache-control
behavior for this feature.

### 25.4 Confirm successful set and create operations — complete

Completed on 2026-12-04. The shared set/create flow now persists
`location_confirmed = true` only after the complete operation succeeds.
Successful `InstallationSet` is included, including its healthy active-path
no-op; create retains the same full-success rule. Validation failures, process
conflicts, and committed partial failures return without confirmation, and
delete remains unchanged. Production code compiles. Two existing Core test
expectations still describe the superseded “set leaves false” behavior and are
intentionally deferred with all test changes to Step 25.6.

After a fully successful `InstallationSet` or `InstallationCreate`, persist
`location_confirmed = true`. Include a healthy already-active set no-op so a
user who selected the installation through the CLI does not later receive the
UI prompt. Do not confirm after validation failures, process conflicts, or
committed partial failures. Delete does not initialize the flag.

Preserve the existing explicit value through all catalog writes except a
successful confirm, set, or create that intentionally records true.

### 25.5 Order UI classification before installer registration — complete

Completed on 2026-12-04. Electron now passes the hidden
`--initialize-installation-location` option in its existing daemon-start spawn.
The existing success sequence remains unchanged: the daemon URL is received,
the UI loads, and only then does the post-load callback run
`fetchLocate`/`fetchSync`. Initialization therefore completes before installer
self-registration without another installation-list request or an IPC
handshake. Electron syntax validation and the existing app tests pass; new
ordering coverage remains deferred to Step 25.6.

Update Electron's daemon spawn to pass the internal option. Preserve the
existing sequence after a successful daemon-start response: load the UI, then
run `fetchLocate`/`fetchSync` through the current post-load callback. Because
the daemon URL is returned only after initialization, a fresh UI cannot create
its own `simplicity-installer` entry before classification.

Do not add a second installation-list request or a renderer/main IPC
handshake. Lock or settings read/write failures now use Electron's existing
daemon-start error handling rather than the in-page installation-list Retry
dialog; this is the accepted trade-off. No additional browser fallback is
required.

### 25.6 Add tests and run verification — pending

Add all unit and UI coverage for Steps 25.1–25.5 here, rather than during the
production-code steps. Cover:

1. missing versus explicit false/true round trips and catalog preservation;
2. all tools-file classifications, including a non-empty entry whose path no
   longer exists;
3. explicit values bypassing tools-file reads;
4. Core-lock and settings-write failures producing daemon-start failure;
5. the internal option initializing before URL return, including when the
   daemon already runs, while daemon start without it does no classification;
6. successful set/create/no-op confirmation and all non-confirming failures;
7. Electron passing the option and retaining the post-load
   `fetchLocate`/`fetchSync` sequence;
8. no extra installation-list request, HTTP initialization branch, or IPC
   handshake during startup;
9. focused CLI performance coverage proving ordinary active-resolution and
   package-command paths do not read or unmarshal `tools.json` for this
   feature;
10. diagnostic logs identifying the effective value, popup visibility, and
    explicit/tools-registry/set/create/confirm reason without logging registry
    contents.

Run focused Go, GUI, and Electron tests while iterating, then run the required
full repository suite from the repository root before completion.
