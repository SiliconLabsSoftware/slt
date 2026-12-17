# Installations implementation log

This is the concise active log. The full chronological record, including
commands and detailed test notes, remains in the
[pre-reorganization archive](archive/slt_installations_full_history.md).

## Completed milestones

| Steps | Outcome |
|---|---|
| 1–2 | Added installation settings/catalog model, host-aware path validation, atomic catalog persistence, and default/non-default filesystem behavior. |
| 3 | Added global versus active directory accessors, cached installations state, settings monitoring, active-change callbacks, and active catalog validation. |
| 4 | Made `local.json` reads/writes use one active-directory snapshot per operation. |
| 5 | Moved Core lock, settings/remotes, auth, daemon state, and shared discovery paths to their correct global locations. |
| 6 | Made engines, apack registry/cache, Conan home, and Wing archive cache active-installation dependent. |
| 7 | Corrected `slt.ini` handling so an installation never supplies executable configuration. |
| 8a | Added internal `syncToolsInstallation`, preserving foreign `tools.json` rows and handling stale roots after active delete. |
| 8b | Added internal `syncSDKsInstallation`, rebuilding active SDK output while preserving active applicable user-added extensions. |
| 8c | Kept discovery projections internal: `CoreAPI` and its mock remain unchanged until high-level installation methods are added. |

## Step 9.0 — common package-operation groundwork — complete

- Audited package-operation entry points and established the common rule:
  acquire the global Core lock before active-installation work, then capture
  and propagate one active target for that operation.
- Did not add a generic lock/snapshot helper. Core, Util, and Engine Manager
  use independent instances, so a wrapper could not safely enforce one target
  across all installation-dependent paths.
- Identified two operation-specific corrections for later Step 9 substeps:
  `Uninstall` checks running processes before locking, and `DownloadMetadata`
  acquires the lock after manifest/local/install work has begun.

## Step 9.1 — install — complete

- Audited direct and recipe install flows. Their target-dependent manifest,
  package, engine, Conan, and Wing work begins after global Core-lock
  acquisition and uses existing active-aware paths.
- No installation-specific code change was required. The separate daemon
  cancellation-reset concurrency concern remains outside this feature step.

## Step 9.2 — uninstall — complete

- Moved the active-installation running-package check under the global Core
  lock, before protected-engine and uninstall work.
- Added a focused lock-order regression test.

## Step 9.3 — update and editable operations — complete

- Audited update (including recipe and dry-run) plus editable add/remove.
  Their target-dependent work already begins after global Core-lock
  acquisition and uses active-aware paths.
- No installation-specific code change was required.

## Step 9.4 — download and remaining package/archive operations — complete

- Moved `DownloadMetadata` lock acquisition to its public operation boundary,
  before active manifest/local/engine work.
- Added `installUnlocked` so a metadata-package install reuses the held lock
  instead of attempting a nested global lock.
- Audited package add/remove/upgrade and archive behavior; no additional
  installation-specific changes were needed.

## Step 10a — target-aware running-process discovery — complete

- Extracted package-private `Core.runningForTarget`, which receives explicit
  target `local.json` packages and the target installation directory.
- `Running()` retains its active-installation API and delegates to that helper;
  the helper does not resolve or change catalog active state.
- Protected-engine filtering now uses the supplied target's `engines/` path.
  Focused tests cover active/inactive target behavior, protected filtering, no
  matching processes, and a system process-query failure.

## Step 10b — target-aware process stopping — complete

- Extracted package-private `Core.stopRunningForTarget`, accepting explicit
  target packages and target installation directory.
- `StopRunning()` retains its active-installation API and delegates after its
  existing locate/unmarshal work.
- The helper uses target-specific protected-engine filtering while preserving
  existing terminate, kill, retry, progress, and error handling. Focused tests
  cover protected filtering, successful stopping, already-exited processes,
  retries, and final failure.

## Step 10c — Core target-process contract — complete

- Added package-private `targetProcessState`, carrying the explicit target
  directory, input local packages, and discovered running packages.
- Added `inspectTargetProcesses` and `stopTargetProcesses`. They do not prompt,
  mutate the catalog, or resolve another active installation; stopping from a
  non-empty state rereads system processes to include processes started after
  inspection.
- Kept `CoreAPI` and mocks unchanged because no current external caller needs
  arbitrary target-process access. Future `InstallationSet` and
  `InstallationDelete` will use the internal contract.

## Step 10d — future installation-command integration contract — complete

- Defined the two-attempt process flow for future `InstallationSet` and
  `InstallationDelete`: Core returns target-specific process conflict state
  without mutation, CLI/UI owns confirmation, then an authorized retry
  reacquires the lock and rechecks before stopping and mutating.
- `--force`, non-interactive, JSON, and CI modes authorize stopping but do not
  suppress a failure. No lock is held while a user decides.
- No code was added: the contract is consumed when Steps 12, 13, and 15 add
  the installation Core APIs and Cobra commands.

## Step 11a — installation-list model and catalog-read contract — complete

- Added `metadata.InstallationList` and `metadata.InstallationInfo` for the
  active-first list response and remembered missing-on-disk installations.
- Added non-mutating `InstallationsAPI.PrepareLoadOrMigrate`, returning a
  repaired catalog plus `needsPersistence`. It lets Core take the global lock
  before the existing `LoadOrMigrate` performs a migration or repair write.
- Added section-specific `settings.InspectInstallations`, which reads without
  migration and preserves unrelated/unknown user settings.

## Step 11b — Core installation-list implementation — complete

- Added concrete `Core.InstallationList`, still outside `CoreAPI` until Step
  11c, using `GlobalSltDir()` and `PrepareLoadOrMigrate`.
- Valid catalog reads do not acquire `core.lock`; pending migration/repair
  acquires it before the existing mutating load persists the catalog.
- Results place active first, retain creation order for the remaining catalog
  entries, and flag absent/non-directory targets as missing.

## Step 11c — public installation-list contract and verification — complete

- Added `InstallationList() (metadata.InstallationList, error)` to `CoreAPI`
  and regenerated `MockCoreAPI`.
- Added Core-interface conformance coverage; focused tests cover migration,
  repair persistence, active-first order (including Windows case-insensitive
  identity), missing directory/non-directory entries, invalid catalog errors,
  lock failure, and selective locking.
- Release `core.lock` as soon as a migration or repair write finishes, before
  inspecting installation directories for the response.

## Step 12 — installation-set Core flow — complete

- Implemented and tested the Core installation-set flow: exact selection, new
  target creation, missing-target recreation, target-process handling, catalog
  persistence/rollback, tools/SDK discovery projection, and the post-commit
  call to `ReconcileInstallationShortcuts(previousPkgs, activePkgs)`.
- Real shortcut create/remove/retarget logic is **out of scope** for this
  feature (Step 14). Core calls the ShortcutManager API; the stub returning
  `nil` on this branch is the accepted integration boundary until the separate
  shortcuts owner lands the real implementation.

## Step 13 — installation-delete Core flow — complete

- Implemented and tested the Core installation-delete flow, including the
  post-commit call to `ReconcileInstallationShortcuts` when active changes or
  the last/default install contents are replaced.
- Same Step 14 scope boundary as Step 12: API call only; no shortcuts-body
  work in this feature.

## Step 14 — shortcut reconciliation — out of scope

- API extension and Core call sites are in place.
- Real `ReconcileInstallationShortcuts` implementation is owned by another
  developer. Do not spend installations-feature time on shortcut logic.

## Step 15 — Cobra command tree — complete

- Added `slt settings installation list|set|delete` under the existing
  `settings` command (not a separate `config` root).
- Thin handlers call Core `InstallationList` / `InstallationSet` /
  `InstallationDelete`; shared helpers render text/JSON catalog output and
  apply the Step 10d process-conflict retry contract.
- `delete` supports `--force` and interactive `yes` confirmation unless force /
  non-interactive / `--json` / `SLT_CI=true` applies.
- CLI unit tests cover helpers and command wiring in `settings_test.go`.

## Step 16 — startup SyncTools skip — behavior present; tests deferred

- Reviewed `slt_cli/cmd/root.go`: no production change for this step.
- Installation list/set/delete already skip startup `SyncTools` because
  `requiresActiveInstallation` treats all `settings` commands as
  non-active-dependent and `Execute()` closes `updateToolsDone` when sync is
  skipped.
- Remaining Step 16 work is test coverage only (see deferred-test checklist
  under Step 16 in [plan.md](plan.md#16-prevent-startup-synctools-races-mcudt-40130)).

## Step 17 - Verify daemon compatibility - complete
## Step 18 - Repeat hard-coded-path audit - complete
## Step 19.- erification; MCUDT-40130 - complete

## Step 20 - Settings UI baseline — initial scaffold

- Commit `fe70cb141dc33280137e0210882dc6603159e268` adds the Settings shell in
  `slt_gui`: a settings route/layout, navigation panel, Export Logs page, and a
  Settings cog in the main header. The cog is hidden on Settings routes and the
  distraction, cancel, and summary routes. The Settings page currently shows
  the Diagnostics section with Export Logs; it does not yet expose installation
  management.
- The Settings store (`slt_gui/src/stores/settings.ts`) is an empty Pinia store.
  The page calls `fetchAll`, `commitDraft`, and `resetToDefaults`, so settings
  loading, auto-save, retry, and reset are not implemented yet. The visible
  `/settings/logs` shell has been manually confirmed to render; missing store
  actions should be implemented before relying on the related controls.
- The Settings page tests mock those store methods. As part of this ticket,
  add coverage against the real store so missing actions and their behavior are
  verified rather than hidden by the mock.
- Use this scaffold as the starting point for the installation UI. CLI/Core
  list, set, and delete operations are available; daemon WebSocket notification
  and installed-package refresh on external active-installation changes remain
  future work (see [Step 20](plan.md#20-add-installation-management-to-the-settings-ui)).

## Step 20.1 — installation-list presentation contract — complete

- Extended `metadata.InstallationInfo` with an optional `packageCount` without
  changing the `CoreAPI.InstallationList()` method signature.
- Core counts visible top-level package rows from each catalogued target's
  `local.json`, without using the active-installation-only `ReadLocals()` path.
  A valid installation with no `local.json` reports zero; a missing install
  has no count; malformed or unreadable local state leaves the count unset
  without failing the catalog listing.
- Focused Core tests cover active-first row ordering, package-count filters,
  zero-count entries, missing entries, and malformed local state.

## Step 20.2 — daemon installation API — complete

- Added typed installation list, set, and delete routes under `/api`, with
  service methods delegating directly to the existing Core API.
- Mutations require a path and an explicit `stopRunning` boolean. Core path and
  catalog-selection validation now has a typed error for HTTP 400 mapping;
  running-process conflicts return HTTP 409 with target and process details.
- Post-commit failures return the committed catalog and a `committed` marker so
  clients can refresh without treating the operation as rolled back.
- Added route, handler, and service delegation coverage. Focused installation
  tests for daemon routes, handlers, service, and Core commands pass.

## Step 20.3 — Settings store and transport client — complete

- Added typed installation catalog, row, API error, and running-process models.
- Implemented catalog loading, selection, and deletion through the daemon API,
  with one response-mapping path, separate loading/mutation state, duplicate
  mutation protection, and preservation of the last valid catalog on refresh
  errors.
- Kept remotes state and action names compatible with the reference store.
  `fetchAll` handles installation and remotes requests independently; remotes
  failures stay in `remoteError` and do not block catalog loading or populate
  the installation error.
- Preserved failure-safe `fetchAll`, `commitDraft`, and `resetToDefaults`
  actions. ESLint reports no errors for the changed files; the two warnings in
  `models.ts` are pre-existing explicit-`any` warnings. Full `tsc --noEmit`
  remains blocked by existing missing dependencies and unrelated type errors;
  it reports no errors in the changed store or models.

## Step 20.4 — Simplicity Home Settings view — complete

- Finalized on 2026-10-15 after the team decisions and UI review. Settings opens
  with Simplicity Home selected, retains Export Logs under Diagnostics, and
  provides a lower-left Back button to return to the previous page (or the
  start page when no previous history exists).
- Added the Simplicity Home navigation entry under Setup, with active-first rows,
  package counts, missing/unavailable states, refresh and empty states, and
  separate structured installation errors.
- Added confirmed selection, add, and remove actions. Mutations use the store's
  returned catalog instead of optimistic active-state changes. The detailed
  stop-running retry flow is recorded separately in Step 20.5 below.
- Team decision on 2026-10-15: use Setup for the sidebar group, Simplicity Home
  for the navigation item/page title, and Setup new for the add action.
- Final description starts “Every Simplicity installation on this machine”
  (without “Studio”) and sits directly below the heading. Switching confirmation
  now explicitly covers the UI and CLI, shortcuts, future installs/removals,
  unchanged packages in other installations, and asks whether to proceed. The
  exact agreed text is recorded in the Step 20.4 substep plan.
- The browser UI hides Browse and accepts pasted/typed paths. Electron shows
  Browse and opens its native directory dialog through a narrow preload/IPC
  bridge. Paths are returned unchanged and cancellation preserves the input.
- Removed the temporary custom folder picker, its transport client, daemon
  route/service/presenter, generated mock method, and associated tests. No
  filesystem-browsing API or Go dialog utility dependency remains.
- Native browser pickers hide absolute filesystem paths, including on localhost.
  This is why browser mode uses manual entry. See Step 20.4 of the
  [substep plan](steps/20-ui-install-settings.md) for the decision and references.
- The Quasar SPA build succeeds. Existing unrelated lint warnings remain in
  `MainLayout.vue`, `ExportLogsPanel.vue`, `auth.ts`, `SearchFilter.vue`, and
  pre-existing `any` declarations in `models.ts`. Broader GUI integration
  coverage remains in Step 20.7.
- Native picker and GUI tests cover Windows/macOS/Linux path formats,
  cancellation, requesting-window handling, errors, browser manual entry, and
  selection without installation mutation. All 10 focused GUI tests, 8 native
  bridge/preload tests, focused installation daemon tests, and the Quasar build
  pass on the Windows development host. The native dialog is mocked in unit
  tests; live desktop smoke checks remain part of acceptance verification.

## Step 20.5 — delete and running-process confirmation — complete

- Completed on 2026-10-15. Confirmed switch, Setup new, and delete requests share
  a mutation helper that preserves the original action and path for retries.
- Added a persistent process-conflict dialog showing both the requested path
  and Core's process target, package IDs/versions/paths, and process names/PIDs.
  Cancel sends no retry; Stop and retry authorizes one fresh request with
  `stopRunning: true`. Duplicate submissions and cancellation while a retry is
  in flight are blocked. A repeated conflict updates the details and waits for
  another explicit decision.
- Delete confirmations cover inactive removal, active removal with a successor,
  and recreation of an empty default. The existing store applies committed
  server catalogs on success and partial failure; ordinary errors preserve the
  previous catalog. Committed errors remain visible without a process retry.
- Focused GUI coverage now has 21 passing tests across InstallationsPage and
  SettingsPage. Added cancel, conflict/retry, pending request, ordinary failure,
  successor/committed failure, and final-installation confirmation cases using
  real Pinia actions and mocked HTTP. ESLint on the changed page/test and the
  Quasar production build pass; existing unrelated build lint warnings remain.
  Live process termination remains part of integration/acceptance verification.

## Step 20.6 — external active-installation notifications — complete

- Implemented on 2026-10-15. A daemon-owned active-catalog subscription emits
  typed `active_installation_changed` broadcasts with active path, catalog paths,
  generation, and source-instance identity. Lifecycle cleanup and startup retry
  preserve global recovery endpoints; malformed-catalog recovery emits a change
  when the last validated active path differs. Library/settings code imports no
  daemon or UI types.
- Added Settings event queuing/coalescing around mutation responses, including
  committed failures. Catalog membership comparison avoids skipping external
  deletions when the active path alone matches. Superseded GETs are discarded.
- Package, SDK, launch and update caches are invalidated on accepted events.
  The open package manager fetches new data and exposes failures with Retry;
  late responses from a previous installation cannot refill the caches.
- Synchronized the shared WebSocket client registry and message writes for
  concurrent broadcasts/connections.
- Live local WebSocket tests verify external settings-file changes (the CLI's
  persistence path), repeated switching, and cleanup. Startup/malformed recovery
  tests pass. Real-store GUI event tests and a mounted Settings test cover the
  dependent 20.7 cases. Manual CLI/browser/Electron execution is documented in
  UI-15 and has not been performed by the agent.

## Step 20.7 — real-store UI coverage — complete

- Implemented the coverage available before 20.6 on 2026-10-15. Replaced the
  SettingsPage store mock with real Pinia, production Settings child routes, and
  mocked HTTP. Added initial loading/remotes isolation, retry, Export Logs, and
  Back navigation checks.
- Added a store suite for catalog/count mapping, refresh/error retention,
  explicit authorization payloads, duplicate mutation guards, structured errors,
  malformed mutation responses, reset isolation, and committed set/delete state.
- Expanded installation component coverage for catalog order and missing/count
  states, loading/empty/retry, validation input retention, committed set/add
  failures, and duplicate native picker requests. Added native IPC failure
  coverage. Supplied isolated in-memory browser storage to Settings/Export Logs
  tests for Node environments without configured native Web Storage.
- Verification: 47 focused GUI tests and 9 native bridge tests pass; daemon
  installation/preflight tests pass in handlers, routes, service, and daemon
  packages. Changed-test ESLint has no errors, with one existing Export Logs
  non-null assertion warning. Full TypeScript checking retains unrelated errors
  and reports none in the changed tests/helper. The Quasar production build
  passes with existing unrelated lint warnings.
- Completed the dependent event/catalog/package refresh tests with 20.6: the
  focused GUI suite now passes 60 tests. Focused Go installation, WebSocket,
  callback recovery, and daemon Run lifecycle checks pass; the Quasar production
  build passes. Full TypeScript checking still has unrelated errors (including
  the existing studio-library declaration and postImportRecipe return typing).
- Broader checks: all 287 GUI assertions pass with Node native Web Storage
  disabled for workers, but the run exits with an existing Quasar timer exception
  after PackagePage test teardown. The full daemon suite encounters a Windows
  TestStart process-control failure. Neither broader run is claimed clean.
  Live CLI acceptance, process termination, and native dialog appearance remain
  manual checks.
- Audited the manual plan against every 20.1–20.7 requirement. Added a coverage
  map, direct HTTP contract cases (UI-16), packaged Electron checks (UI-17),
  missing-path-as-file/normalization cases, explicit focus checks, controlled
  empty/loading/reset/event recovery cases, and an automated evidence record.
  UI-15 remains the live 20.6 CLI-switch check. This was a documentation review;
  no manual acceptance results were marked passed.


## Step 20 review finding #2 — package-count read locking — fixed

- Package counts now acquire the target installation's `local.lock` through the
  existing Core lock helper, matching `Util.SaveLocals`' file-mutex mechanism.
  `os.ReadFile` closes the source before unlocking; decoding/counting occurs
  afterwards. This prevents a Windows count-reader handle from interfering
  with the writer's atomic `local.json.copy` replacement.
- Lock/read/decode failures remain best-effort unavailable counts. Missing
  `local.json` in an existing installation still means zero packages. The reader
  neither recreates disappeared installation directories nor removes shared
  lock files or rewrites local package metadata.
- Added real file-mutex coordination tests using Util's writer lock entry point,
  including rename/committed snapshot visibility, release after valid/invalid
  JSON and read failure, lock failure retaining the catalog row, and missing
  directory handling. Fixtures remain under the shared test-data root.
- Verification on Windows: `go test ./commands -run 'Installation' -count=1`
  passes from `slt_core`; the new `TestInstallationPackageCount` cases also pass
  ten consecutive runs. `gofmt` and `git diff --check` are clean. The manual
  CLI/UI overlap check is documented but was not executed.

## Step 20 review finding #4 — catalog-only notifications — implemented

- `ActiveCatalogService` now retains the validated catalog path order as well
  as active. Additions, removals, and reordering emit the existing snapshot with
  an incremented generation, even when active stays unchanged. Initial load and
  unchanged snapshots stay silent; invalid snapshots retain the last valid
  comparison baseline for recovery.
- The daemon's existing forwarding needs no payload or route change. Settings
  now compares the event's active-first order with displayed rows, so both
  membership and order changes trigger a refresh. Existing package invalidation,
  banner, and generation handling apply to these notifications as well.
- Added UI-19 for inactive CLI deletion, unchanged-catalog suppression,
  and controlled inactive-add/reorder checks. Browser/Electron acceptance
  remains Not run.
- After the initial implementation without tests, added library regression
  coverage for catalog-only additions/removals/reordering, initial and unchanged
  snapshot suppression, subscriber snapshot isolation, and malformed-catalog
  recovery with active unchanged. Extended the real daemon WebSocket test with
  catalog-only changes and generation/instance checks. Mounted Settings tests
  verify row changes without remounting; event tests cover active-first order
  coalescing and package refresh with active unchanged.
- Verification on Windows, 2026-10-15: full `go test ./installations -count=1`
  from `slt_libs` and `go test ./daemon -count=1` from `slt_web_server` pass.
  The two new library tests pass five consecutive runs. Focused GUI suites
  (`SettingsPage.spec.ts`, `services/installation-changes.spec.ts`, and
  `stores/settings.spec.ts`) pass all 42 tests with Node native Web Storage
  disabled. ESLint on the changed GUI tests and `git diff --check` pass.

## Step 20 review finding #8 — simpler destination rules — fixed with regression coverage

- **Follow-up (Step 21, 2026-10-22):** path-as-is replaces the append-if-
  missing-`slt` rule. User-supplied paths are used as entered; the dedicated
  nested-`slt` rejection is removed; overlap and empty-folder checks remain.
  See [steps/21-path-as-is-dev.md](steps/21-path-as-is-dev.md). The bullets
  below record the 2026-10-16 append-era agreement as history.
- Agreed on 2026-10-16: every installation ends in `slt`; append that component
  only when the normalized input does not already end in it. CLI and UI share
  Core's destination resolver. New destinations must be absent or empty and
  cannot end in nested `slt/slt`. An entered parent may contain unrelated files
  if its resolved `slt` child is absent or empty.
- Setup new displays and submits the resulting destination with the agreed
  creation/activation confirmation and Cancel/Setup new buttons. It sends
  `createOnly: true` through the existing set endpoint. `InstallationCreate`
  shares the existing locked process/commit flow and rejects registered
  destinations with guidance to activate from their rows. No preview API or
  preview-specific UI state is included; the initial preview implementation
  was backed up and reverted by the user.
- CLI `set` keeps selecting registered destinations, no-oping on the healthy
  active destination, and recreating missing registered destinations. Default
  recreation and repair retain their existing content rules. Delete still
  requires the complete registered installation path.
- Updated the design, Step 20/Core plan, review status, and UI-03/UI-05/UI-06/
  UI-11/UI-16 manual cases. They supersede the earlier always-append,
  exact-input-only, and Setup-new-as-activation proposals. Archived documents
  and original review descriptions retain historical behavior.
- Initial source-only verification passed daemon API/service compilation,
  changed UI source ESLint, and `git diff --check`. Unit tests were initially
  deferred by request and were subsequently added to the existing test files.
- Library tests cover parent/complete paths, trailing separators, relative
  input, host case rules, absent/empty/occupied/file destinations, nested
  rejection, and directory-read failures. Core tests cover creation, rejection
  of active/inactive/missing registered targets without changing the catalog,
  validation before process inspection, relative creation rejection, process
  conflicts, and ordinary set selection through a parent path.
- Added CLI forwarding/error cases, handler dispatch and error-envelope cases,
  service delegation for both authorization values, real-store create-only
  transport tests, and mounted UI destination/text/retry checks. Updated older
  always-append and creation-payload expectations.
- Regression testing found that Windows `ReadDir` on a regular file can be
  classified as not-exist. Destination validation now checks `Stat` and rejects
  non-directories before process handling, with library and Core regression
  cases preserving the existing file/catalog.
- Verification on Windows, 2026-10-16: the full library installations package,
  Core and CLI installation tests, and focused daemon handlers/routes/service
  installation tests pass. The four focused GUI suites pass all 75 tests.
  New Core creation tests also pass three consecutive runs. Changed GUI tests
  pass ESLint; `gofmt` and `git diff --check` pass. Browser/Electron and other
  OS live manual cases remain Not run.

## Step 20 review findings #9/#14 — immediate Settings loading — complete

- The named Settings parent redirects to Simplicity Home in the router, rather
  than waiting for network requests before selecting the child page. Explicit
  Export Logs navigation is preserved. The existing installation loading UI
  shows the request wait and retains error/Retry behavior.
- Settings starts `fetchAll` immediately on mount. Optional Electron version
  retrieval runs independently; rejection only leaves its label empty.
- `fetchAll` now loads installations only. Removed the shell's remotes draft
  autosave watcher while retaining remotes store state/actions for future work.
  The current page sends no remotes GET/PUT and adds no backend endpoints.
- Updated UI-07 for delayed catalog requests, CLI overlap, absence of remotes
  traffic, slow/failed version retrieval, and Export Logs navigation during
  loading. Updated the existing Settings page/store suites for immediate loading,
  failure/Retry recovery, delayed or rejected Electron version retrieval, direct
  Export Logs entry, navigation during loading, and no remotes requests/autosave.
  All 85 tests in the six focused suites (Settings page/store, Installations page,
  installation-change service, Export Logs page/panel) pass. ESLint for the two
  updated test files and `git diff --check` pass. Live manual cases remain Not run.

## Important verification state

- `slt_libs/installations` coverage was brought above the repository target.
- `slt_libs/util` coverage is 90.9%.
- The focused SyncTools/SyncSDKs installation projection tests pass.
- Wing `w_pkg` remote and local distro tests were made hermetic using a local
  HTTP test server and pass without Artifactory access.
