# Step 20 — Installation management in Settings UI

Build the Simplicity Home view under Setup in the existing Settings shell, using the
behavior and visual structure in
[`../simplicity-installer.html`](../simplicity-installer.html) and the reference
image [`../assets/settings-installations.png`](../assets/settings-installations.png).
Reuse the completed Core
`InstallationList`, `InstallationSet`, and `InstallationDelete` operations.
Keep filesystem/catalog mutation in Core; the daemon exposes the operations to
the GUI, and the GUI owns presentation and user confirmation.

The team's 2026-10-15 decision updates the original prototype: the sidebar
group is Setup, the navigation entry and page heading are Simplicity Home,
and the add action is Setup new. Browse is available only in Electron, using
its native directory picker; the browser UI uses manual path entry.

The view has a Simplicity Home navigation entry, explanatory text,
one row per catalogued installation, an active selector, package-count or
missing status, a remove control, and a path field with Setup new and an
Electron-only Browse control. Setup new creates an empty installation and makes it
active. Removing an installation is destructive and requires confirmation.

## Ordered substeps

### 20.1 — Confirm UI and operation contracts

- Use the prototype and reference image as the interaction baseline; keep the
  existing Settings header, navigation, splitter, and footer behavior.
- Render the active installation first, followed by the remaining entries in
  catalog creation order. Mark the active row, show a missing marker for a
  catalogued path that is absent or not a directory, and show an installed
  package count where available.
- Show the number of installed top-level packages for each existing
  installation. Count local package records where `Hidden` and `SubPackage`
  are false and `PackageType` is not `system`, matching the existing daemon
  `countResult` display convention. A missing installation has no count; a
  valid empty installation has a count of zero.
- The UI cannot calculate counts for inactive installations: it cannot read
  their `local.json`, and the existing locate endpoint reports only active
  state. Add an optional package-count field to `metadata.InstallationInfo`
  and compute it in Core from each catalogued target's local state without
  changing active installation. This extends the response model but does not
  change the `CoreAPI.InstallationList()` method signature. If local state
  cannot be read or decoded, keep the catalog row available, leave its count
  unset, and show “Package count unavailable”; do not report the installation
  as missing or fail the entire catalog listing.
- Coordinate each count read with the target installation's existing
  `local.lock`, also used by `Util.SaveLocals`. Close `local.json` and release
  the lock before JSON decoding/counting. Lock failures leave the count
  unavailable; counting must not recreate missing directories, remove the
  shared lock file, or perform local-state cleanup writes.
- Keep path normalization, catalog membership, overlap, writability, and
  filesystem validation in Core. The UI trims trailing separators and submits
  the path as entered (path-as-is; Step 21). It displays Core validation errors
  without reproducing catalog rules.
- Preserve Core's post-commit partial-failure semantics. If catalog state has
  committed but a projection/shortcut side effect failed, return enough
  structured information for the UI to refresh and report the partial failure
  without implying that the operation was rolled back.

### 20.2 — Expose installation operations through the daemon

- Add typed request/response contracts and daemon routes for listing,
  selecting/creating, and deleting installations. No installation-management
  routes currently exist in `slt_web_server`; call the Core API directly from
  the service layer.
- Keep mutation routes thin: parse a path and an explicit stop-running
  authorization value, invoke Core, and map success, validation errors,
  process conflicts, and post-commit partial failures into stable HTTP
  responses.
- Review #8 follow-up reuses POST `/api/installations/set`: Setup new sends
  `createOnly: true`, dispatched to `InstallationCreate`, which shares set's
  lock/process/commit flow but rejects registered destinations. Row switching
  omits the flag and calls `InstallationSet`. No preview route or response
  type is required. Library, Core, CLI, handler/service, and UI regression tests
  cover the follow-up; live manual acceptance remains Not run.
- On a process conflict, return target-specific process details without
  mutation. Accept a subsequent explicit retry with stop-running authorized;
  Core reacquires its lock and rechecks, as required by the existing
  Step 10d contract. Do not hold a request or Core lock while the user decides.
- Cover route parsing/status mapping and service-to-Core delegation, including
  ensuring list is read-only and all paths use the existing global Core lock
  behavior.

### 20.3 — Implement the Settings store and transport client

- Extend the empty `slt_gui/src/stores/settings.ts` placeholder with typed
  installation state and actions for list, select/create, and delete. Follow
  the state/action/API/error-handling pattern in
  `C:\Egor\temp\tool_slt\slt_gui\src\stores\settings.ts` for remotes.
- Preserve the remotes state and action shape from that reference when it is
  merged into this repository later. Keep installation state/actions
  additive so future remotes support can be brought in without replacing
  them. `fetchAll` remains the Settings entry point and currently fetches
  installations only; do not invoke unsupported remotes endpoints from it.
  Keep the remotes methods available for their future view and keep remote
  and installation errors separate.
- Add typed installation models for path, missing state, active state, and a
  nullable package count. Keep the server/Core response mapping in one place.
- Track loading and mutation state, prevent duplicate submissions, retain the
  last valid catalog on refresh failures, and surface both ordinary and
  post-commit errors.
- Do not add or depend on remotes HTTP endpoints as part of this step; those
  remain future remotes-support work. Keep `fetchAll`, `commitDraft`, and
  `resetToDefaults` defined and failure-safe; remotes autosave is not wired
  into the current Settings shell. Keep reset/remotes errors separate.

### 20.4 — Build the Installations Settings view — complete

- Review #9/#14 follow-up: the Settings parent route redirects immediately to
  Simplicity Home, while explicit child routes remain usable. Installation
  loading starts on mount without waiting for the optional Electron version.
  Existing child loading/error/Retry states represent request delays, including
  CLI-related waits. Source and regression tests are complete; all 85 tests in
  the six focused UI suites pass. Live manual checks remain Not run.
Completed on 2026-10-15. The implemented view is Settings > Setup > Simplicity
Home; the original prototype/reference image is the layout baseline, with the
team decisions and final text below taking precedence.

- Add the Setup group and Simplicity Home navigation entry and view using the existing Settings
  components and layout conventions.
- Opening Settings selects Simplicity Home by default. Keep Export Logs under
  Diagnostics and use the lower-left Back button to return to the previous
  page (or the start page when Settings has no previous history).
- Use this explanatory text: “Every Simplicity installation on this machine.
  The active one is where packages are installed, updated and removed; add
  another to work somewhere else.” Keep it directly below the page heading.
- Load and render the active-first catalog, package counts, missing status,
  active selector, row removal controls, empty/loading states, and actionable
  errors.
- Selecting another row calls InstallationSet for that path. Refresh the
  catalog from the returned committed state; do not update active state only
  optimistically.
- Before switching, show the target path and this confirmation: “Switching
  makes this installation active in the UI and CLI, updates your shortcuts,
  and directs future package installs and removals here; packages in other
  installations remain unchanged. Do you want to proceed?” Cancel makes no
  mutation request; Switch submits the change.
- Provide a path input and Setup new action. In the browser version, including
  `slt daemon --start --open`, hide Browse completely and let the user paste or
  type a path. Let the input use the available width without a reserved Browse
  column. Do not add a folder-listing API or custom folder-selection popup.
- Accept an absolute installation path as entered. Show that path in the
  creation confirmation and submit the same path. A new destination must be
  absent or empty; Core rejects overlap and registered creation targets.
  Direct users to the existing row to activate an installation. See the
  current
  [design contract](../design.md#setup-new-destination-and-confirmation--review-8)
  and [Step 21](21-path-as-is-dev.md).
- In Electron, show Browse and use `dialog.showOpenDialog` with `openDirectory`
  through a narrow preload/IPC bridge on Windows, macOS, and Linux. Associate
  the native dialog with the requesting Electron window. Return the selected
  absolute path unchanged; cancellation leaves the input untouched. Prevent
  duplicate picker requests, report picker failures, and retain manual entry.
  Include the native bridge module in the desktop package. Choosing a folder
  only fills the path input; Setup new submits the existing set route with
  `createOnly: true` after confirmation.

  **Why Browse is Electron-only:** browser security intentionally hides the
  absolute filesystem path from native folder pickers. `showDirectoryPicker`
  returns a directory handle, while `webkitdirectory` supplies relative file
  paths. Neither provides the absolute daemon-host path required by Core.
  This also applies to localhost pages and PWAs. The team chose manual entry
  in the browser and Electron's native picker in the desktop app, with no
  daemon filesystem-browsing API or Go native-dialog dependency.
  See [directory handles](https://developer.mozilla.org/en-US/docs/Web/API/FileSystemDirectoryHandle)
  and [relative paths](https://developer.mozilla.org/en-US/docs/Web/API/File/webkitRelativePath).
- Match prototype enablement and confirmation behavior while keeping keyboard
  access, focus behavior, and narrow-window layout usable.

Confirmed set/add/delete dialogs and structured error display are implemented.
Stop-and-retry handling is completed in 20.5, external-change notifications in
20.6, and automated UI coverage in 20.7. Shortcut wording describes
the reconciliation contract; real shortcut creation/retargeting remains the
separate Step 14 boundary described in [the feature entry](../README.md).

### 20.5 — Implement delete and running-process confirmation flows — complete

Completed on 2026-10-15. The view uses the existing store and daemon contracts;
no Core or HTTP API change is required.

- Confirm removal before invoking Core. Explain that deleting an inactive
  installation removes its files while the active installation stays
  unchanged; deleting the active installation switches to its successor, and
  deleting the final default installation clears its installation-dependent
  content and recreates an empty default.
- When Core reports running processes, show their package/process details and
  offer cancel or stop-and-retry. A confirmed retry sends the explicit
  stop-running authorization; if Core reports a conflict again, keep the
  catalog unchanged and allow the user to retry or cancel.
- Refresh from the server's returned state after success or post-commit
  failure. Handle a deleted target disappearing from the catalog and a
  successor becoming active.
- Test cancel paths to prove no mutation request is made before confirmation.

Implementation notes:

- A persistent process-conflict dialog shows the requested installation, the
  server's process target, package IDs/versions/paths, and process names/PIDs.
  For a switch or Setup new, the process target is the installation being left;
  deletion inspects the installation being removed. Preserve the original
  requested operation/path for retries rather than substituting that process
  target.
- Initial confirmed requests send `stopRunning: false`. Only Stop and retry
  sends `true`, once per explicit decision. Cancel sends no further request.
  Disable retry/cancel during the request and guard against duplicate submissions.
  A repeated conflict updates the dialog details without changing the catalog
  or automatically retrying.
- Successful and committed partial-failure responses apply the returned catalog
  through the store, including removed rows and a newly active successor.
  Ordinary failures retain the catalog. Committed failures retain their error
  banner and never reopen the process-retry dialog.
- Focused coverage uses real Pinia actions with a mocked HTTP boundary. It covers
  cancel before set/add/delete, cancel after conflict, repeated conflicts and
  explicit retries for all three actions, pending-request guards, ordinary retry
  failure, committed delete failure/successor state, and final-installation
  confirmation. Live process termination remains an acceptance check.

### 20.6 — Publish external active-installation changes and refresh views — complete

Implemented on 2026-10-15. Manual acceptance uses UI-15 in the linked test plan.

- Connect the existing installations active-change callback to daemon
  publication of a typed active-installation-changed WebSocket event. Keep
  settings/cache packages independent of daemon and UI imports.
- In the GUI, handle the event by refreshing the installation catalog. When
  the installed-packages view is active, invalidate its package result and
  call locate again so the displayed packages match the newly active
  installation.
- Avoid duplicate refreshes for a change initiated by this UI when the
  mutation response already returns the committed catalog; correlate or
  otherwise coalesce the local response and event safely.
- Test an external CLI switch while the daemon remains running, including
  catalog refresh and active package-list refresh without daemon restart.

Implementation and verification:

- The daemon owns an `ActiveCatalogService` subscription and broadcasts
  `active_installation_changed` with `active`, catalog `paths`, `generation`,
  and an `instance` identifier. Generations reject duplicate/out-of-order events;
  the instance distinguishes daemon restarts. The subscription is closed when
  Run exits. Invalid startup settings are retried without blocking recovery
  endpoints; recovery to a different validated active path also emits a change.
  Catalog path additions, removals, and reordering now emit the same event even
  when the active path stays unchanged (review #4). Unchanged validated
  snapshots do not emit. Regression coverage now includes library events, real
  daemon WebSocket forwarding, and the mounted Settings page; live acceptance
  is UI-19 (Not run).
- The Settings store queues events behind local mutations and compares active
  path plus active-first catalog order with the committed response. Matching snapshots
  need no extra catalog GET, whether the event arrives before or after the
  response, including committed partial failures. Newer signals invalidate
  older in-flight catalog responses.
- Package, SDK, launch, and update caches are invalidated immediately. When
  `/packagemanager` is open, locate/SDK/launch data is fetched again; the update
  route also reloads updates. Otherwise normal page entry loads the new data.
  Package request generations prevent old responses from restoring stale data.
  Refresh failures show a Retry banner in the package view.
- WebSocket client-map access and writes are synchronized so notifications can
  safely broadcast while clients connect/disconnect or send messages.
- Go integration coverage writes settings outside the cache API and verifies
  delivery over a real local WebSocket, a second active switch, and subscription
  cleanup. Separate checks cover invalid-startup recovery and library recovery
  from malformed settings. This exercises the file-monitor path used by CLI
  writes; the interactive CLI/browser/Electron acceptance run remains manual.
- GUI tests cover event routing, the mounted Settings catalog, package refresh,
  coalescing, repeated/older generations, daemon restarts, errors/retry, and stale
  catalog/package/SDK/launch/update responses.

### 20.7 — Test the UI against real store behavior — complete

Implemented coverage for 20.1–20.5 and completed the dependent external-change
coverage with 20.6 on 2026-10-15. Live OS/manual acceptance remains separate.

- Replace mocks of nonexistent store actions in `SettingsPage.spec.ts` with a
  real Pinia store and mocked HTTP boundary. Verify store loading, mutation,
  error, and refresh behavior through actual actions.
- Add component tests for active-first display, missing and package-count
  states, row activation, add/Browse behavior, delete confirmation, process
  conflict retry/cancel, post-commit partial failure, and external-change
  refresh.
- Test Electron picker IPC selection/cancellation with Windows, macOS, and
  Linux paths, including the requesting window, empty selection, and errors.
  Verify that native selection only fills the input, and browser/dev mode
  hides Browse while manual paths still go through the same installation API.
- Add route/navigation coverage for opening Simplicity Home under Setup from
  Settings and returning via Back. Keep existing Export Logs behavior covered.
- Run the focused daemon and GUI suites plus lint/build checks after the
  implementation substeps are complete.

Current verification:

- `SettingsPage.spec.ts` uses real Pinia actions, production child routes, and
  a mocked HTTP boundary. It checks initial installation loading despite remotes
  errors, selected navigation, actual Export Logs rendering, Back navigation
  with/without previous history, and retry after a catalog-load error.
- `InstallationsPage.spec.ts` covers catalog order, count/missing states,
  initial loading, refresh failure/recovery, empty results, validation errors,
  confirmations, retries, committed failures, and browser/Electron selection.
- `stores/settings.spec.ts` verifies transport payloads, response mapping,
  retained catalogs, loading state, remotes/reset error isolation, duplicate
  mutations, structured failures, and set/delete committed catalogs.
- The native picker suite also verifies errors crossing the IPC handler;
  Windows/macOS/Linux path preservation, cancellation, empty selection, sender
  window handling, and preload channel behavior remain covered.
- The focused GUI suite has 60 passing tests; the native bridge suite has 9.
  Focused daemon installation/preflight tests pass. ESLint has no errors in the
  changed tests (one existing Export Logs assertion warning). Node test storage
  is isolated in memory so Export Logs coverage does not depend on Node's native
  Web Storage configuration. Full project TypeScript checking still fails on
  existing unrelated errors; no diagnostics refer to the changed tests/helper.
  The Quasar production build passes with existing unrelated lint warnings.
- The full GUI run passes all 287 assertions, but reports an existing Quasar
  timer exception after `PackagePage.spec.ts` teardown and therefore exits with
  an error. On this Node version, set `NODE_OPTIONS=--no-experimental-webstorage`
  for the whole test command, including workers, to use DOM storage. The broader
  daemon suite also hits an unrelated Windows `TestStart` process-termination
  failure; focused installation, WebSocket, and Run lifecycle tests pass.

To repeat the focused GUI checks from `slt_gui`:

```sh
npx vitest run test/vitest/__tests__/pages/SettingsPage.spec.ts test/vitest/__tests__/pages/InstallationsPage.spec.ts test/vitest/__tests__/stores/settings.spec.ts test/vitest/__tests__/services/installation-changes.spec.ts test/vitest/__tests__/pages/settings/ExportLogsPage.spec.ts test/vitest/__tests__/components/settings/ExportLogsPanel.spec.ts --reporter=default
```

Run `npm test` from `slt_app` for native bridge tests. From `slt_web_server`, run
`go test ./api/handlers ./api/routes ./service/install ./daemon ./service/websocket -run 'Installation|Preflight|^TestRun$|^TestRunPortOutsideRange$|^TestRunOpenBrowser$' -count=1`.
Live OS picker appearance and process termination still require the manual plan;
mocked cross-platform paths do not prove execution on all three operating systems.

### 20.8 — Choose installation location on first UI start — completed baseline

This section records the completed baseline dialog implementation. The 26Q4
(1.3.1) requirement supersedes its original startup classification: show the
blocking dialog only for a completely new Electron installation, not after
updating an already registered Simplicity Installer. The current requirements,
side effects, and ordering contract are in
[`../design.md`](../design.md#choose-installation-directory-startup-classification);
the pending implementation is Step 25 in [`../plan.md`](../plan.md).

The existing dialog interaction remains unchanged. The Simplicity Home
**Setup new** row also stays as it is.

Use the start-page dialog in [`../simplicity-installer.html`](../simplicity-installer.html): title **Choose Simplicity Home**, the explanation that names the default location, a **Location** field, and **Continue**. For this dialog the default location is the active installation, not `<user-home>/.silabs/slt`. Prefill **Location** with the active installation path, using the host separators. The dialog stays open until **Continue** succeeds. It has no Cancel.

- In Electron, show **Browse** and use the existing native directory picker. The selection only fills **Location**. Cancelling the picker leaves the field unchanged.
- In the browser, including `slt daemon --start --open`, show no **Browse** control and no reserved space for one.
- Disable **Continue** when **Location** is empty or whitespace.

**Continue** uses the Location field as entered (path-as-is; Step 21). If that path is the current active installation, **Continue** changes nothing and closes the dialog. A different path shows the existing confirmation: “A new, empty installation will be created at `<path>` and made active. Do you want to proceed?” **Cancel** on that confirmation makes no request and returns to this dialog with the entered location. **Setup new** submits the displayed path with `createOnly: true`.

The create request uses the same Core behavior as Setup new, including running-process checks. This dialog does not use the Settings **Stop and retry** flow. Any error, including a running-process conflict, opens a dedicated error popup whose text is the same error text Setup new shows for that failure. Dismissing it reopens **Choose Simplicity Home** with the active installation path in **Location**. The prompt stays required.

Record completion as `location_confirmed` in the `[installations]` section of
`GlobalSltDir()/settings.toml` (`<user-home>/.silabs/slt/settings.toml`), read
and written through the daemon. Under the 26Q4 design, explicit false means
show the prompt, explicit true means hide it, and a missing key is an
unclassified state initialized only by the Electron installation-list flow or
a successful installation set/create. Do not store it in browser
`localStorage`.

The active path on the installation list is the value prefilled in **Location**. Acknowledging that path sets the flag without a catalog change.

Substeps 20.8.1–20.8.6 below document the completed baseline. Where they
describe missing as false or the old post-update prompt behavior, Step 25 and
the current design take precedence.

#### 20.8.1 — Persist the prompt flag — complete

Completed on 2026-10-21. Keep this settings-backed storage for now; a UI
`localStorage` alternative remains deferred.

Store `location_confirmed` in the `[installations]` section of
`<user-home>/.silabs/slt/settings.toml` (`GlobalSltDir()/settings.toml`). The
Go field is `InstallationsSection.LocationConfirmed`; the list JSON field is
`locationConfirmed`. A missing or false value means the prompt is still
required. Existing catalogs stay valid, and validation does not start
requiring the field. Deleting `settings.toml` clears the flag and shows the
dialog again.

Catalog save rebuilds that section from the catalog alone. Every catalog
write, including set, create, and delete, must keep the current flag value.
`SetInstallationsLocationConfirmed` changes only the flag.

Tests: an existing section without the field reads as not confirmed; a true
value round-trips; a catalog save does not clear a true value; the flag-only
update does not change `active` or `entries`.

#### 20.8.2 — Return the flag and record acceptance in Core — complete

Completed on 2026-10-21. `metadata.InstallationList.LocationConfirmed` is filled from `location_confirmed` in `GlobalSltDir()/settings.toml`. CLI text output does not print the flag. CLI `--json` includes `locationConfirmed` because it marshals that struct.

`CoreAPI.InstallationConfirmLocation(path string)` takes the global Core lock, resolves `path` with the existing set rules, and sets the flag only when that path is the current active installation and the installation is present. Any other path, a missing active installation, or a lock failure returns an error and leaves the flag unset. It does not create, switch, or delete.

`InstallationCreate` sets the flag only when the create returns no error. A validation error, a running-process conflict, or a committed partial failure leaves the flag unset. `InstallationSet` does not set the flag. The Settings **Setup new** request and its **Stop and retry** behavior stay as they are.

Tests: list reports an absent flag as false and a stored flag as true; confirm accepts the active path and its parent, and rejects a different path, a missing active installation, and a lock failure without writing the catalog; create sets the flag only on full success.

#### 20.8.3 — Expose acceptance through the daemon — complete

Completed on 2026-10-21. The list response includes `locationConfirmed` from Core. `POST /api/installations/confirm-location` accepts a path body, calls `InstallationConfirmLocation`, and returns the installation list envelope. Validation and other Core errors use the existing installation error responses. `POST /api/installations/set` is unchanged.

Tests: the new route and service delegate the path and do not call create, set, or delete; the handler maps missing-path, validation, and operation failures; the list handler returns both flag values.

#### 20.8.4 — Extend the Settings store — complete

Completed on 2026-10-21. The Settings store keeps `locationConfirmed` from the installation list response. A missing value stays false. `confirmInstallationLocation` posts `{ path }` to `POST /api/installations/confirm-location`. `createInstallation` still uses the set route with `createOnly: true`. A confirm or create failure stays in the installation error and does not mark the prompt done locally. A successful confirm or create stores the flag from the response.

Tests: response mapping for absent, false, and true; the confirm payload; a failed confirm leaving the flag false; and a successful create storing true.

#### 20.8.5 — Add the startup dialog — complete

Completed on 2026-10-21. `ChooseInstallationLocationDialog` mounts from `MainLayout` after the installation list loads, on every route, while `locationConfirmed` is false. A list failure shows its error and **Retry** and does not show **Continue** as accepted. The Simplicity Home **Setup new** row and its **Stop and retry** dialog stay unchanged.

- Prefill **Location** with the active installation path. **Browse** is Electron-only and reuses the existing directory picker. Picker cancellation leaves the field unchanged. The browser shows no **Browse** control. **Continue** is disabled when the field is empty or whitespace.
- Resolve the field with the same path-as-is rule Installation Directory uses. When that path is the active installation, **Continue** calls confirm and closes the dialog on success. It does not open the Setup new confirmation.
- When that path is another catalogued installation, **Continue** switches to it with `setInstallation`, confirms the location, and closes the dialog. It does not open Setup new.
- An unregistered path opens the existing Setup new confirmation. **Cancel** makes no request and returns to this dialog with the entered location. **Setup new** calls `createInstallation` with `stopRunning: false`.
- Any error, including a running-process conflict and a committed partial failure, opens one error popup. Its text is the same error text Simplicity Home shows for that Setup new failure. The popup has no **Stop and retry** action and sends no further request. Dismissing it reopens **Choose Simplicity Home** with the current active path in **Location**.

#### 20.8.6 — Cover the startup dialog — complete

Completed on 2026-10-21. `ChooseInstallationLocationDialog.spec.ts` covers: hidden when the flag is true; shown for a missing flag on an existing catalog; prefilled with the active path; **Continue** disabled while **Location** is empty; Electron **Browse** and browser manual entry; confirm request and close when the path is already active; Setup new confirmation, cancel, and create; the error popup for a validation error and a running-process conflict, then the location dialog again with the active path; list-load failure and **Retry**; and that this flow never sends `stopRunning: true` while Simplicity Home still offers **Stop and retry**.

## Completion criteria

- The Settings > Setup > Simplicity Home view matches the agreed interaction model
  and all catalog actions use Core through the daemon.
- Active, missing, populated, new, delete, and process-conflict flows show the
  committed catalog state and correct errors.
- An external CLI active-installation change refreshes the catalog, and the
  package view refreshes when it is open.
- Tests exercise the actual Settings store actions and cover the daemon/UI
  contracts above.
- The location dialog appears for a completely new Electron installation, is
  skipped when updating an already registered Simplicity Installer, and stays
  dismissed after a successful **Continue** or successful installation
  set/create.

## Manual verification

Use [Settings UI manual test plan — Steps 20.1–20.7](../tests/20-ui-settings-manual.md)
for setup, browser/Electron checks, expected results, running-process scenarios,
and an execution record. Controlled failure cases are identified separately from
live process checks, including external CLI switches in UI-15.
The plan includes a requirement-to-case coverage map for every substep, direct
daemon contract checks in UI-16, packaged Electron verification in UI-17, and a
separate automated verification record. Manual cases remain Not run until
execution evidence is recorded; a mapped case is not evidence of a passing run.
