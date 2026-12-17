# Settings UI manual test plan — Steps 20.1–20.7

Implementation reference: [Step 20](../steps/20-ui-install-settings.md).
Run this plan against the implemented UI; the prototype predates the team's
Setup/Simplicity Home naming and Electron-only Browse decision.

## Scope and execution record

This plan covers catalog presentation and counts (20.1), daemon contracts
(20.2), Settings store loading/errors (20.3), navigation/add/Browse (20.4), and
delete/process confirmation and retry (20.5), and external-change refresh (20.6).
Automated real-store coverage and its manual acceptance boundary are in 20.7.
Actual desktop shortcut creation/retargeting is outside this feature's scope;
the current reconciliation stub is an accepted boundary.

Record one result per case and environment. A case is not passed until it has
been executed. Use Pass, Fail, Blocked, or Not run; explain Blocked/Fail results.
Use N/A only for an intrinsically inapplicable case, such as a packaged Electron
check in browser mode; an unavailable OS or fixture is Blocked/Not run.

| Field | Value |
|---|---|
| Date / tester | |
| Commit / local changes | |
| OS / version / architecture | |
| Browser / version, or Electron build/version | |
| Daemon binary path / URL | |
| Test account / test root | |
| Original active installation | |
| Managed test application ID / version / executable / PID | |

| Case | Browser result | Electron result | Evidence / notes |
|---|---|---|---|
| UI-01 Navigation and text | Not run | Not run | |
| UI-02 Catalog and counts | Not run | Not run | |
| UI-03 Setup new | Not run | Not run | |
| UI-04 Switch and cancel | Not run | Not run | |
| UI-05 Path validation | Not run | Not run | |
| UI-06 Folder selection | Not run | Not run | |
| UI-07 Loading, errors, recovery | Not run | Not run | |
| UI-08 Delete confirmation and inactive delete | Not run | Not run | |
| UI-09 Active delete and final default | Not run | Not run | |
| UI-10 Running application: switch | Not run | Not run | |
| UI-11 Running application: Setup new | Not run | Not run | |
| UI-12 Running application: inactive delete | Not run | Not run | |
| UI-13 Running application: active delete | Not run | Not run | |
| UI-14 Controlled conflict/failure responses | Not run | Not run | |
| UI-15 External CLI switch and view refresh | Not run | Not run | |
| UI-16 Daemon request/response contracts | Not run | Not run | |
| UI-17 Packaged Electron picker | N/A — Electron only | Not run | |
| UI-18 Package counts during CLI writes (review #2) | Not run | Not run | |
| UI-19 External inactive catalog changes (review #4) | Not run | Not run | |

## Coverage map and execution matrix

Every substep has verification below. Some implementation properties require
automated checks or code review; a UI observation alone cannot establish lock
ownership, module layering, or future remotes merge compatibility. Record those
results separately rather than marking a manual case passed by inference.

| Substep / requirement | Manual cases | Additional evidence |
|---|---|---|
| 20.1 Layout, active-first order, remaining creation order | UI-01, UI-02 | Installation-list Core tests |
| 20.1 Empty/populated/missing/unavailable counts; filter rules; read-only inactive state | UI-02, UI-16 | Core count tests for hidden/subpackage/system records and unreadable local state |
| Review #2 Count reads coordinated with CLI local-state writes | UI-18 | Core writer-wait and lock-release tests; repeated live overlap alone cannot prove locking |
| Review #4 Inactive deletion/addition/reorder, unchanged suppression, and retained active selection | UI-19 | Catalog-service, daemon WebSocket, and mounted Settings/event tests |
| Review #3 Refresh banner, completion, successive switches and failure/Retry | UI-15 | GUI event and package-manager banner tests |
| Review #8 Append-if-missing destination, creation-only Setup new, empty-folder checks, and CLI activation distinction | UI-03, UI-05, UI-06, UI-11, UI-16 | Library/Core/CLI/handler/service/UI regression checks pass on Windows; manual cases Not run |
| 20.1 Core path validation and committed partial failure | UI-03, UI-05, UI-14 | Core validation and store response tests |
| 20.2 List/set/delete envelopes, parsing and status mapping | UI-03–UI-05, UI-08–UI-14, UI-16 | Handler/route tests and service-to-Core delegation tests |
| 20.2 Explicit stop authorization, target details, fresh retry and released lock while deciding | UI-10–UI-14 | Core lock/process tests establish reinspection and lock ownership |
| 20.3 fetchAll, count mapping, loading, duplicate submissions and retained catalog | UI-02–UI-04, UI-07, UI-14 | Real Pinia store tests |
| 20.3 Remotes/reset error isolation and retained API/action shape | UI-07, UI-14 | Store tests and review against the remotes reference; no remotes backend implementation is required |
| 20.4 Navigation, wording, Back, keyboard/focus and narrow layout | UI-01, UI-03, UI-04 | Production route/component tests |
| 20.4 Browser manual entry; native selection, cancellation, errors and packaging | UI-03, UI-06, UI-14, UI-17 | Native bridge/preload tests; source review confirms removal of custom browsing API |
| 20.5 Inactive/active/final-default deletion and cancellation | UI-08, UI-09, UI-12, UI-13 | Component and Core delete tests |
| 20.5 Conflict cancel/retry/repeated conflict, ordinary/committed failure and successor state | UI-10–UI-14 | Real-store conflict/failure tests |
| 20.6 External change, visible/hidden package view, coalescing and stale responses | UI-15, UI-14 | Live file-monitor/WebSocket test and GUI event tests |
| 20.6 Generations/restarts, malformed-settings recovery, subscription cleanup and transport independence | UI-14 | Go event/callback tests, GUI event tests, and layering review |
| 20.7 Actual store/HTTP boundary, production navigation and native IPC contracts | All relevant cases above | Automated verification record below; manual success does not replace automated results |

Copy the results table for **each Windows, macOS, and Linux environment**. Record
browser/version for browser runs and development versus packaged Electron for
desktop runs. A mocked Windows/macOS/Linux path is not a test on that OS. Mark
unavailable environments or controlled fixtures Blocked/Not run, not Pass.

## Prerequisites and disposable data

1. Use a disposable OS account or VM for destructive cases, especially deletion
   of the final default installation. These tests change active installation,
   shared discovery state, and may terminate applications. Do not use a working
   installation or an application with unsaved work.
2. Build the current GUI, then CLI, and restart the daemon using that CLI.
   Quasar development alone does not rebuild the daemon. Browser mode may use
   `slt daemon --start --open` or `quasar dev` against the current daemon.
   Electron may run via `npm start` from `slt_app` after building the GUI/CLI.
   Run browser and Electron sessions separately: closing Electron stops its
   daemon. Use the same freshly built CLI for all commands below; `slt` denotes
   that binary, not an older executable on PATH.
3. Record `slt settings installation list --json` and the original active path.
   Open browser developer tools, Network, and preserve requests. For Electron,
   attach development tools if available; request-level evidence may instead
   be collected in browser mode. Record the actual daemon URL rather than
   assuming a particular port.
4. Under a local, writable test root outside any existing installation, create
   three disposable installations using Setup new, in order A, B, C. Example
   paths: `C:\slt-ui-test\A`, `C:\slt-ui-test\B`, `C:\slt-ui-test\C`, or
   `$HOME/slt-ui-test/A`, B, C on macOS/Linux. Use actual absolute paths when
   typing into the UI. The path is used as entered (path-as-is; Step 21);
   record the complete paths returned by the server. Later references to A/B/C
   mean these complete catalogued installation paths.
5. Use a real SLT-managed, launchable application in A and B for process tests.
   Activate each installation and install it through the normal package workflow, run
   `slt launch --list`, and launch its ID with `slt launch <launch-id>`. Verify
   `slt running --list --json` reports its package and PID before proceeding.
   A shell, script, or application merely opened with A as its working directory
   is insufficient: process matching uses the installed executable/package path.
   Do not use a protected engine, system package, or the SLT executable itself.
6. Recreate disposable installations as needed between cases. Select A/B through
   the UI for setup. Keep the page open without reloading for external-change
   checks in UI-15; those explicitly verify automatic notification from 20.6.

Recommended order: UI-01–UI-07, UI-10–UI-15, then destructive UI-08/UI-09/UI-16
and the packaged check UI-17 as applicable. Recreate and reinstall the disposable
A/B fixtures after any deletion before proceeding to a case that needs them.
Run final-default deletion last in its disposable account/VM. UI-14 is a
controlled-fixture exercise and may be recorded separately from live checks.

For every mutation case, compare the UI, returned response, and
`slt settings installation list --json`. Successful requests return the committed
catalog; the UI must not merely change its selected radio button locally.

## UI-01 — Navigation, wording, layout (20.4)

1. Open Settings from a normal application page.
2. Verify Setup is the first sidebar group; Simplicity Home is selected and is
   also the page heading. Export Logs remains under Diagnostics.
3. Verify the description directly below the heading reads:

   > Every Simplicity installation on this machine. The active one is where packages are installed, updated and removed; add another to work somewhere else.

4. Open Export Logs, return to Simplicity Home, then use the lower-left Back
   button. Expect to return to the page from which Settings was opened.
5. Open Settings directly in a fresh navigation session with no previous app
   history; Back should fall back to the application's start page.
6. Narrow the window and navigate controls with the keyboard. Confirm paths,
   status/count text, action buttons, and confirmation dialogs remain usable.
   Open each confirmation using the keyboard, verify focus stays inside the
   dialog, activate Cancel, and verify focus returns to a usable initiating
   control. Ensure a missing/active row cannot be activated and long paths remain
   identifiable in confirmation dialogs. Check sidebar filtering and splitter
   resizing still work, including after returning from Export Logs.

## UI-02 — Catalog ordering, missing state, counts (20.1–20.3)

1. With B active, reload Settings. Expect B first, followed by the other entries
   in catalog creation order, with exactly one active selector and `(Active)`.
2. Compare counts with each installation's `local.json`. Count records with
   `Hidden` and `SubPackage` false and `PackageType` other than `system`.
   Empty installations display zero. Listing inactive counts must not change
   active installation or rewrite those installations' local state.
3. With C inactive and empty, stop the daemon, rename C's directory to a sibling
   backup, restart, and reload. Expect C retained as `(missing)` with “Not found
   on disk.”, no package count, and a disabled active selector. Restore the
   directory before continuing, then reload and verify its normal state.
4. With C inactive, stop the daemon, back up its `local.json` if present, and
   replace that file with invalid JSON. Restart and reload. Expect “Package
   count unavailable.” for C, not a missing marker or failure of the whole list.
   Do not switch to C in this state. Stop the daemon and restore the original
   file (or remove only the fixture file if none existed), then restart/reload.
5. Repeat the missing-path check with the complete inactive C path occupied by
   a regular file instead of a directory: preserve C as a sibling backup first,
   stop the daemon before replacing it, and restore it afterwards. Expect the
   same missing status, absent count, and disabled selector as for an absent
   directory. Do not attempt activation/deletion of the replacement fixture.

Record any count-filter variants unavailable in real package data as not run;
controlled fixtures/automated tests cover hidden/subpackage/system combinations.

Writer-coordination check (review finding #2): with a disposable installation
active, start a normal CLI package install/update and open Settings or trigger
a catalog refresh while it runs. Expect no sharing-violation failure when the
CLI saves `local.json`; after completion, refresh and compare the count with the
committed records. The count reader may briefly wait for `local.lock` and may
create that lock file, but must not rewrite `local.json`. The deterministic
waiting/replacement/failure checks are in `installation_list_test.go`; this
manual overlap is a smoke check, not proof that every timing was exercised.

## UI-03 — Setup new and confirmation (20.2–20.4)

1. Blank or whitespace-only input must disable Setup new.
2. Enter a new disposable absolute path containing a space. Choose Setup new.
   For example, enter `C:\slt-ui-test\New Kit`. Expect that same path in this
   confirmation (path-as-is; Step 21):

   > A new, empty installation will be created at `C:\slt-ui-test\New Kit` and made active. Do you want to proceed?

   Buttons are **Cancel** and **Setup new**. No POST or directory creation
   occurs yet; no preview request should be sent. On Windows, also expect the
   path-length warning note.
3. Cancel. Expect no POST, no catalog change, and the input preserved.
4. Repeat and confirm Setup new. Expect one POST `/api/installations/set` with
   the **displayed destination** in `path`, `createOnly: true`, and
   `stopRunning: false`. The returned normalized destination becomes active,
   appears first, and has zero packages; the input clears.
5. Compare the CLI list and filesystem. Packages in other installations remain.
6. Repeat with a fresh absolute path including a trailing separator. Expect the
   trimmed path (no trailing separator) in the confirmation, request, catalog,
   and filesystem. Repeat with an existing **empty** unregistered directory:
   it is initialized as-is.
7. With A active, enter registered B through Setup new and confirm. Expect a
   validation error directing the user to B's row; A stays active, B's packages
   remain intact, and the input is retained. Repeat using A's already-active
   destination and a missing registered C: creation is rejected rather than
   silently switching, no-oping, or repairing. Restore C afterwards.
8. Activate existing B through its row (UI-04); expect the ordinary switch flow
   without `createOnly: true`.

### CLI comparison — review #8 / Step 21

Use fresh disposable destinations, with no managed applications running.
Run `slt settings installation set "<absolute path>"`: expect that path used
as entered, with no appended `slt`. CLI also accepts relative paths resolved
from its working directory.

For CLI `set`, a registered destination is **selected**, preserving its
packages, and a healthy already-active destination is a no-op. This differs
intentionally from UI Setup new's creation-only behavior. The absent/empty and
overlap rejection checks in UI-05 must also apply through CLI. Record CLI
output/catalog/filesystem evidence separately; automated coverage does not
replace live CLI acceptance.

## UI-04 — Switching and cancellation (20.2–20.5)

1. With no managed applications running, select an inactive existing row.
2. Expect the target path and this confirmation:

   > Switching makes this installation active in the UI and CLI, updates your shortcuts, and directs future package installs and removals here; packages in other installations remain unchanged. Do you want to proceed?

3. Cancel. Expect no POST and the original active selection/catalog unchanged.
4. Repeat and choose Switch. Expect one POST `/api/installations/set` with the
   selected row's complete path and `stopRunning: false`. The returned active
   row moves first. Compare with CLI list; other installations keep their files.
5. While a mutation is pending, controls must prevent a second mutation. A
   controlled delayed response in UI-14 makes this easier to inspect.

## UI-05 — Core validation errors (20.2–20.4)

1. Enter a child path inside an existing installation and confirm Setup new.
   Expect a Core validation error, HTTP 400 and
   `error.code: installation_validation_failed`; no new catalog entry or active
   selection change. The path remains available for correction.
2. Repeat using a disposable regular file as the proposed installation path,
   then an unwritable test location if available without elevated privileges.
   Expect actionable errors without optimistic changes or an endless spinner.
3. Correct the input to a valid disposable path and confirm. Expect recovery
   without restarting the app. Do not use OS/system directories as fixtures.
4. Enter an ancestor of an existing installation (for example A's parent) and
   confirm Setup new. Expect an overlap validation error, no catalog change,
   and input retained. Repeat with a descendant under an existing installation.
5. Use an unregistered destination that already contains a disposable file,
   including a hidden file if supported. Expect a not-empty error and no
   adoption, overwrite, or deletion of the contents. Remove the fixture file
   manually only after recording the failure, then repeat to verify empty-
   folder creation succeeds.

## UI-06 — Browser versus Electron folder selection (20.4)

- Browser: Browse is completely absent, including under `quasar dev`. No empty
  Browse column or custom folder popup appears. Pasting a path works via UI-03.
- Electron on Windows, macOS, and Linux: Browse opens the OS-native directory
  picker associated with the app window. Selecting a folder fills its absolute
  path without submitting an installation request or changing the catalog.
  Use a path with spaces/non-ASCII characters when available.
- Type a path, reopen Browse, and cancel: the previous input remains unchanged.
  Repeated clicking must not open multiple pickers. Manual entry still works.
- Confirm Setup new separately after selection. A parent selection gets one
  `slt` suffix in the confirmation and request; selection already ending in
  `slt` gets none. The resulting installation folder must be absent or empty.
  Selecting a folder alone creates nothing. No preview or
  `/api/installations/directories` request should occur in either mode.

## UI-07 — Loading, refresh failure, remotes isolation (20.2–20.3)

1. From another application page, click Settings with GET `/api/installations`
   delayed by throttling or a controlled harness. Simplicity Home must be
   selected immediately and show its heading and “Loading installations…”
   spinner while the first request is pending, rather than a blank content
   area. Release it and expect rows/counts. With existing rows, a refresh keeps
   them visible with progress. Repeat while a CLI package install is running;
   any count-lock or catalog-repair wait must be represented by loading UI.
2. In developer tools, temporarily block only GET `/api/installations` and
   reload: expect one installation-load error banner with Retry refresh, not a
   blank/crashed page. Do not show “No installations were returned” or a second
   Retry button when this initial request fails (review #20).
   Unblock and retry; expect the catalog to load.
3. After a successful load, with no managed applications running, block GET
   `/api/installations` and switch to another installation using the CLI while
   leaving Settings open (UI-15). The WebSocket signal triggers a catalog fetch.
   Expect an error with the last known catalog still visible, not an empty list
   or an optimistic new selection. Unblock and choose Retry refresh; expect the
   CLI's actual active catalog. Do not reload the page during this retention test.
4. Inspect requests on entry, Retry, and tab navigation: no GET or PUT
   `/api/settings/remotes` should be issued by the current Settings shell.
   Its absence/failure must not delay installation loading. Remotes editing is
   future work; store methods remain available but are not wired to this page.
5. In a controlled Electron harness, delay `getAppVersion`, then repeat with
   rejection. Installation loading must start and finish without waiting for
   the version; rejection must leave the page usable without a version label.
   While the catalog is pending, open Export Logs and verify it is not redirected
   back to Simplicity Home when the catalog finishes. Verify Back via UI-01.
   Mark the version-delay check Blocked if the harness is unavailable.

Review #9/#14 source and regression tests are complete. All 85 tests in the six
focused UI suites pass; the live manual cases below remain Not run.
A controlled reset failure is covered in UI-14; do not reset real settings to
provoke it. These manual results remain Not run until evidence is recorded.

## UI-08 — Inactive delete and cancellation (20.5)

1. With A active and B inactive, click B's remove control. Expect a destructive
   confirmation showing B and explaining that A stays active. No POST yet.
2. Cancel: no request, no deleted files, unchanged active/catalog state.
3. Repeat and confirm Remove. Expect POST `/api/installations/delete` with B's
   complete path and `stopRunning: false`. B disappears from the returned catalog
   and UI; A remains active. For a non-default B its complete directory is gone.
4. Compare CLI list, filesystem, and UI. Recreate B for subsequent cases.

## UI-09 — Active delete and final-default recreation (20.5)

1. With at least two disposable entries and no running test application, remove
   the active entry. Confirmation must explain deletion and switching to another
   available installation. Confirm, then compare the returned catalog/CLI list:
   the removed entry disappears, its server-selected successor becomes active
   and first. Do not assume the UI chooses a successor independently.
2. **Disposable account/VM only:** reduce the catalog to its default installation.
   Put a disposable package in it, with its applications closed. Remove it.
   Expect a confirmation explaining recreation of an empty default.
3. Confirm. Expect an active, existing default installation with zero packages,
   not an empty catalog. Installation-dependent content is cleared; global
   settings, credentials, lock/daemon control state are preserved. The daemon
   remains usable. Do not assert that the whole default directory was deleted.

## UI-10 — Running application while switching (20.5)

1. Activate A, launch the managed test application, and record its PID using
   `slt running --list --json`. Close/save all work in this application.
2. Select B, then confirm Switch. Expect the first request with
   `stopRunning: false` to finish with HTTP 409 and
   `error.code: installation_processes_running`. No mutation occurs.
3. Expect a persistent “Packages are running” dialog with requested path B,
   process target A, package ID/version/path, process name/PID, Cancel, and
   Stop and retry. The two paths must not be confused. No duplicate error
   banner or Retry refresh action should appear behind the dialog.
4. Cancel. Expect no second POST, application still running, A still active,
   both installations/files unchanged. The dialog closes with no process-conflict
   error banner or Retry refresh action left behind.
5. Repeat the switch/confirmation, then choose Stop and retry. Expect one new
   POST to the same endpoint with **path B** and `stopRunning: true`.
6. Expect the listed application processes to terminate, B to become active
   from the returned catalog, and the dialog to close. A's packages remain on
   disk. Verify PID exit with the OS process viewer; `slt running` now examines
   B, so an empty list alone does not prove A's old process terminated.

## UI-11 — Running application while setting up a new installation (20.5)

1. Activate A and launch its test application again. Enter a new disposable
   parent path N and confirm Setup new.
2. Expect a conflict reporting process target A; the retained requested
   destination is `N/slt` (using host separators), as shown in the creation
   confirmation. Before authorization it has not been created/catalogued and
   A remains active. The request includes `createOnly: true`. The process
   conflict appears only in the dialog, without a duplicate error banner.
3. Cancel: no retry/creation, application still running, typed path preserved.
4. Repeat and choose Stop and retry. Expect the same displayed destination
   submitted with `createOnly: true` and `stopRunning: true`, application exit,
   and a new empty active installation at the returned path. Input clears;
   A's packages remain intact. No second `slt` is appended on retry.

## UI-12 — Running application in an inactive delete target (20.5)

1. Activate B and launch its managed test application. Close it temporarily,
   switch to A, then start the recorded executable directly from B without
   changing the active installation. Record its PID in the OS process viewer.
   This avoids switching away from B while its application is already running.
2. Remove B and confirm Remove. Expect a 409, with requested path B and process
   target B, while A stays active. A running application in another installation
   must not be substituted for B's process details. No duplicate process-conflict
   banner or Retry refresh action should appear.
3. Cancel: B's application, files, and catalog row remain; no retry is sent.
4. Repeat and choose Stop and retry. Expect DELETE-operation POST path B with
   `stopRunning: true`, B's processes stopped, B removed, and A still active.
   Verify PID exit, returned catalog, CLI list, and filesystem.

## UI-13 — Running application in the active delete target (20.5)

1. With a successor available, activate A and launch its test application.
   Remove A and confirm. Expect a conflict for target A with no deletion yet.
2. Cancel and verify its process/files remain. Repeat, then Stop and retry.
3. Expect A's process to exit and its non-default directory/catalog entry to be
   removed; the server-returned successor becomes active. The UI must show that
   state without requiring a page reload or daemon restart.

## UI-14 — Controlled repeated conflicts and failures (20.2–20.7)

These cases require an isolated HTTP mock/response-override harness, or a
controlled daemon fault fixture. Record the fixture used. Do not provoke them
by corrupting a real catalog, denying access to global settings, or racing
unrelated processes. If no fixture is available, mark Blocked and cite automated
coverage; do not claim the live failure scenario passed.

Run against set, Setup new, and delete as applicable:

| Controlled response / action | Expected result |
|---|---|
| First request and authorized retry both return 409 `installation_processes_running`, with a different PID on retry | Dialog updates to latest details; catalog unchanged; no third request until another explicit Stop and retry. Cancel sends nothing. |
| Delay the authorized retry response | Retry and Cancel disabled while pending; repeated activation sends no duplicate request. |
| Retry returns an ordinary uncommitted error | Dialog closes, actionable error shown, prior catalog remains, controls become usable again. |
| Return `installation_post_commit_failure` with `committed: true` and the committed catalog in `data` | UI applies that catalog, displays “The change was committed” and the server error; never offers process retry or implies rollback. |
| Same committed failure for active delete, with removed target absent and successor active | Removed row disappears and successor is selected even though response is a failure. |
| Native picker rejects (Electron harness) | Error suggests manual entry; input remains usable and no mutation request occurs. |
| Successful GET returns an empty catalog (presentation fixture only) | Empty state and Retry render without crashing; a later valid response restores rows. A real initialized catalog should retain/recreate a default. |
| Delay a catalog refresh with existing rows | Rows remain visible with refresh progress; repeated actions cannot submit duplicate mutations. |
| Return ordinary validation/network errors for initial set, Setup new, and delete | No optimistic catalog change; error visible and controls recover. Failed Setup new preserves the typed input. |
| Committed set or Setup new failure followed by its matching change event | New active catalog and committed-error banner remain visible; no duplicate catalog GET or automatic mutation retry. |
| Reset endpoint fails while installations have loaded (store/harness only) | Settings/reset error remains separate; valid installation catalog is retained. No remotes endpoint is added as a prerequisite. |
| Older/duplicate event generation, new daemon instance with a lower generation, or older catalog/package responses finishing late | No regression to stale state; a new instance's change is accepted. See the event suite for deterministic timing. |
| Malformed initial settings repaired, or a loaded catalog becoming malformed then recovering to another valid active path (isolated Go fixture) | Subscription resumes/recovers and broadcasts the validated change; no invalid active path is published. |

Mutation response envelopes use `{ status, data, error }`. A process conflict
has `status: false`, `data: null`, and an error containing `code`, `message`,
`targetSltDir`, and `running` (package `id`, `version`, `path`, and `processes`
with `pid`/`name`). A committed failure must include the **new** catalog in
`data`, not the pre-operation snapshot.

Existing deterministic component coverage:
[`InstallationsPage.spec.ts`](../../../../../../slt_gui/test/vitest/__tests__/pages/InstallationsPage.spec.ts).
It uses real Pinia actions and mocked HTTP for repeated conflicts, cancellation,
duplicate retry guards, ordinary failure, and committed delete failure. These
tests do not prove real OS process termination or desktop picker appearance.
The [Settings store suite](../../../../../../slt_gui/test/vitest/__tests__/stores/settings.spec.ts)
also checks response/error mapping and retained versus committed catalogs;
[Settings navigation tests](../../../../../../slt_gui/test/vitest/__tests__/pages/SettingsPage.spec.ts)
exercise production child routes and real store loading/retry actions.

## UI-15 — External CLI change while the UI stays open (20.6–20.7)

Prerequisites: A and B exist, no applications from them are running, and their
package sets are distinguishable (record at least one ID/version unique to each).
Use a CLI built from the same checkout and the same OS account/global settings
as the daemon. Keep the daemon running for this entire case. Run separately in
browser and Electron.

1. Activate A through the UI. Open Settings > Setup > Simplicity Home and keep
   the page visible. In a separate terminal, run:

   ```sh
   slt settings installation set "<complete B path>"
   slt settings installation list --json
   ```

2. Without reloading/navigating or restarting the daemon, expect B to become
   the first/active row with its package count, and A to remain catalogued but
   inactive. Inspect the WebSocket event `active_installation_changed`; it
   contains `active`, `paths`, `generation`, and `instance`. Compare the rendered
   state with the CLI result. File monitoring may introduce a short delay.
3. Open the installed-package manager with B active. In the terminal, select A
   with the same CLI command using A's complete path. Expect old B entries to
   clear and A's packages/SDKs/launch actions to appear automatically. If viewing
   Updates, its results must also reflect A. Confirm GET `/api/locate`,
   `/api/locatesisdk`, and `/api/launch-items`; Updates additionally uses
   `/api/update`. No daemon restart or page reload is required.
4. While Settings is open, switch through the UI and inspect requests: the
   mutation response supplies the committed catalog. Its matching WebSocket
   event must not cause an extra GET `/api/installations`. Repeat with network
   throttling so the event can arrive before the response; the final state must
   still match the committed catalog, with no lost change or repeated mutation.
5. Switch A → B → A rapidly from the terminal, then stop switching. Expect the
   final catalog and visible packages to match the final CLI list. An older
   request must not restore the previous installation's package results.
6. In the package manager, temporarily block only GET `/api/locate`, then switch
   externally to the other installation. Old package rows must not remain
   presented as current; a refresh error should offer Retry. Unblock and Retry;
   expect the active installation's packages. A catalog-load failure instead
   appears in Settings with Retry refresh and preserves its last valid rows.
7. Switch externally while another page is open, then enter the package manager.
   Expect its initial load to use the newly active installation, with no cached
   packages/updates from the old one. Return to Settings and compare its catalog.
8. Repeat step 3 on a package detail route as well as Updates, and with an empty
   installation as the destination. Expect empty package/SDK/launch/update data
   where appropriate, not leftovers from the previous installation. During the
   transition verify old launch actions and update selections cannot remain
   actionable as if they belonged to the new installation.

### Refresh banner acceptance — review #3

Run these checks in both browser and Electron, with A initially active and
Updates showing A's known available updates. B must have distinguishable update
results. Use network throttling to make the transition observable; for precise
catalog-versus-package delays use the controlled harness described in UI-14.
Record Blocked for timing checks that cannot be observed or controlled.

1. With Updates still open, run in a separate terminal:

   ```sh
   slt settings installation set "<complete B path>"
   ```

2. When the change event arrives, expect A's cached package/update data to
   clear and a visible banner with a spinner and this exact text:

   > SLT configuration has been changed from cli, refreshing...

3. Hold/delay GET `/api/installations`: the banner must already be visible
   before B's package requests begin. Release the catalog response, then
   hold/delay a package response (for example `/api/update`). The banner must
   remain visible until all requests in the package refresh finish, even if
   locate/SDK/launch requests have already completed.
4. Release the remaining response. Expect the spinner/banner to disappear
   and Updates to display B's actual update results. If B has no updates,
   “All up to date” is the final expected result. Temporary empty/success/not-found
   states underneath the refresh banner are accepted during the transition.
5. While the refresh is pending, switch B → A → B in the terminal. Ensure the
   corresponding events are received (file monitoring can coalesce very fast
   writes). Keep the final refresh pending after an older response completes.
   Expect the banner to stay visible through the successive refreshes; stale
   responses must not dismiss it or restore A's data. After completion, B's
   results appear and the banner disappears.
6. Block only GET `/api/locate`, then switch to A. Expect the refresh banner
   during the requests; once they finish with the failure, it disappears and
   the existing package-refresh error banner provides **Retry**. Unblock the
   request and click Retry. Expect A's packages and the error to clear, without
   restarting the daemon or reloading the page. Retry itself need not show the
   CLI-change banner because it is not a new change event.
7. During both progress and error states, check that the banner, package area,
   and bottom navigation fit without clipping at normal and narrow window sizes.
   No duplicate banner should accumulate after successive switches.

The event does not identify its caller. The same wording can therefore appear
for a UI-initiated change; it is not evidence that a second CLI operation ran.

For inactive deletions and other path changes that leave active unchanged,
run [UI-19](#ui-19--external-inactive-catalog-changes-review-4).

Duplicate/out-of-order generations, daemon-instance changes, committed-failure
coalescing, and stale-response timing are deterministic automated scenarios in
[`installation-changes.spec.ts`](../../../../../../slt_gui/test/vitest/__tests__/services/installation-changes.spec.ts).
The Go event test uses an external filesystem write and a real WebSocket; it
does not replace this live CLI/browser/Electron acceptance case. All manual
results above remain Not run until a tester records evidence.

## UI-16 — Daemon request/response contracts (20.1–20.3)

Use the actual daemon origin from the UI Network panel, for example by opening
that origin in the browser. For `quasar dev`, use its configured daemon proxy or
the daemon page rather than an unrelated origin. Keep the catalog valid and use
only disposable fixtures; no request in steps 1–3 should mutate it.

1. Record the CLI catalog and hashes/contents of inactive installations'
   `local.json` files, then GET `/api/installations` twice. Expect HTTP 200,
   `{ status: true, data: { active, installations }, error: null }`, correct
   active-first paths, `missing` flags, and optional `packageCount`. Counts must
   match UI-02; omitted/unavailable count is different from zero. The catalog,
   active path, and inactive local files must stay unchanged for a valid,
   already migrated catalog. First-run migration/repair is not this read-only
   fixture and may legitimately persist settings.
2. For **both** POST `/api/installations/set` and
   `/api/installations/delete`, send JSON with each of the following bodies:

   | Body | Expected |
   |---|---|
   | `{` (malformed JSON) | HTTP 400, `error.code: invalid_request` |
   | `{ "stopRunning": false }` | HTTP 400, `invalid_request` (missing path) |
   | `{ "path": "   ", "stopRunning": false }` | HTTP 400, `invalid_request` (blank path) |
   | `{ "path": "<complete A path>" }` | HTTP 400, `invalid_request` (missing authorization) |
   | `{ "path": "<complete A path>", "stopRunning": "yes" }` | HTTP 400, `invalid_request` (wrong authorization type) |

   Use `Content-Type: application/json`. A browser-console example, deliberately
   omitting the required authorization so no mutation should occur:

   ```js
   const result = await fetch('/api/installations/set', {
     method: 'POST',
     headers: { 'Content-Type': 'application/json' },
     body: JSON.stringify({ path: '<complete A path>' })
   });
   console.log(result.status, await result.json());
   ```

3. After each rejection, compare the CLI list and fixture files with the
   baseline. Expect no change, process termination, or directory creation/removal.
4. For valid confirmed UI requests, reuse UI-03/UI-08 for success, UI-05 for
   validation HTTP 400, UI-10–UI-13 for process-conflict HTTP 409, and UI-14 for
   ordinary HTTP 500 and committed HTTP 500 fixtures. Verify envelope fields,
   target details and `committed` semantics; a committed error includes the new
   catalog in `data`. Unexpected statuses must not be treated as success.

For review #8, inspect a confirmed Setup new request: it uses the existing
set endpoint and response envelope with `createOnly: true`. Registered
destinations and invalid/non-empty new destinations return HTTP 400 with
`installation_validation_failed` and no committed catalog. A row switch omits
the creation-only flag. No preview endpoint is required. Existing lock/process
rules apply to creation, including preservation of `createOnly: true` on an
authorized process retry. Handler/service and real-store UI tests cover this
extension; retain separate evidence for the live checks.

Service delegation, shared Core-lock serialization, and reinspection after an
authorized retry are established by the linked Go suites below. While a real
process-conflict dialog is waiting for a decision, a separate read-only CLI list
should complete without waiting for the dialog to close. This is a useful live
check but does not alone prove mutation-lock correctness.

## UI-17 — Packaged Electron native picker (20.4, 20.7)

1. Build the current GUI and CLI, then package Electron for the test OS using
   the repository's desktop packaging flow. Record artifact path/version and
   run that artifact. Exit any development Electron instance first so the
   single-instance lock cannot redirect you to the wrong build. Stop the old
   daemon before launching the artifact so the packaged CLI starts the daemon
   used for this test; do not stop it during the subsequent UI-15 check.
2. Repeat UI-01 and UI-06 in the packaged application. Browse must be visible,
   open the native directory picker, preserve the absolute selected path, and
   leave typed input unchanged on cancellation. No missing-module or preload/IPC
   error should occur; development-only success does not pass this case.
3. Confirm Setup new separately, verify the returned normalized catalog, and
   repeat UI-15's external CLI switch against the packaged app's running daemon
   and the same test account. Record Windows/macOS/Linux results separately.

## UI-18 — Package counts during CLI local-state writes (review #2)

Purpose: Settings count reads must coordinate with package writers using each
installation's `local.lock`, close `local.json` before unlocking, and avoid
causing Windows replacement/sharing errors. Run on Windows for the reported
regression, then macOS/Linux for cross-platform regression coverage. Use only
the disposable installations from this plan and keep their catalog valid and
already migrated. No installation switching or removal is part of this case.

1. Activate A. Choose a small, removable test package supported by the test
   environment; record its ID/version, valid install/uninstall commands, and
   baseline visible package count. Do not use the SLT executable, a protected
   package, or a package with applications still running. Record the hashes of
   B/C's `local.json` files to check that count reads do not change inactive state.
2. Open Settings > Setup > Simplicity Home. In the UI's developer console,
   start sequential catalog reads against the same daemon, using its actual
   origin/proxy. For example:

   ```js
   const countReadResults = [];
   for (let i = 0; i < 100; i++) {
     const response = await fetch('/api/installations');
     const body = await response.json();
     countReadResults.push({ http: response.status, body });
     await new Promise((resolve) => setTimeout(resolve, 100));
   }
   console.log(countReadResults);
   ```

   Leave this running while performing the next step in another terminal.
   These GETs exercise the same count path as opening Settings; they do not
   automatically redraw the displayed rows.
3. Using the same CLI/account as the daemon, repeatedly install and uninstall
   the recorded package in A through normal supported commands. Repeat at
   least five cycles and keep/restart the read loop during these operations
   so reads overlap `local.json` saves. Capture CLI exit codes/output and the
   catalog responses. Do not manually edit, rename, copy over, or hold open
   the real `local.json` to manufacture a race.
4. Expect each package operation to succeed without `local.json.copy` rename,
   sharing-violation, or access-denied errors caused by count reads. With these
   healthy fixtures, catalog reads succeed and retain A/B/C rows; they may
   wait briefly for a writer holding `local.lock`. Each count reflects a
   complete persisted snapshot, which may precede or follow a package change.
5. Stop the read loop and wait for the final CLI operation. Reopen Settings
   and compare A's count with its persisted visible top-level package records,
   excluding hidden, subpackage, and system records (UI-02). Verify B/C's
   `local.json` hashes are unchanged. Complete another install/uninstall after
   count reads finish: it must not hang behind a lock left by a count reader.
6. Record how many reads/cycles completed and any observed overlap. A live pass
   demonstrates coexistence but cannot reliably reproduce the short Windows
   rename race or prove locking. Pair it with the existing deterministic Core
   tests from `slt_core`:

   ```sh
   go test ./commands -run '^TestInstallationPackageCount(WaitsForLocalWriter|ReleasesLocalLock)$' -count=1
   ```

   `WaitsForLocalWriter` holds the actual installation lock, verifies the count
   reader waits, commits a replacement, and checks the committed count.
   `ReleasesLocalLock` checks that a later writer can obtain the lock after
   successful, missing-file, and malformed-file count reads. Record automated
   evidence separately; unavailable live/package fixtures remain Blocked/Not run.

## UI-19 — External inactive catalog changes (review #4)

1. Use disposable A/B/C, with A active and no running applications in B. Keep
   Settings > Setup > Simplicity Home open, record the CLI list, and preserve
   WebSocket messages in developer tools. Record A's selected state.
2. In a separate terminal, run
   `slt settings installation delete "<complete B path>"` and explicitly confirm
   the deletion. Run `slt settings installation list --json` to confirm A is
   still active and B is no longer catalogued.
3. Without navigating, reloading, or restarting the daemon, expect an
   `active_installation_changed` event with `active` still A and `paths` excluding
   B. The generation increases within the same daemon instance. Settings must
   fetch the changed catalog and remove B's row, keeping A selected and C listed.
4. Repeat with the package manager open instead of Settings, using another
   disposable inactive target. Its existing configuration-refresh banner and
   package refresh may run even though A stays active. After completion, A's
   packages remain correct. Return to Settings and confirm the deleted row is gone.
5. With A still active, run `slt settings installation set "<complete A path>"`
   and repeat the read-only CLI list. No catalog change occurred: expect no new
   change event, generation increment, or event-triggered catalog/package reload.
6. Using an isolated validated-catalog fixture from UI-14, add an inactive
   entry, then reorder two inactive entries while preserving the active path.
   Expect each changed snapshot to emit and Settings to fetch/display the
   updated membership/order, active first. Rewrite the identical snapshot:
   expect no additional event. A normal Setup new also changes active and
   cannot substitute for an inactive-addition fixture. If the fixture is
   unavailable, mark this controlled check Blocked, not passed by inference.

These notifications cover catalog paths and active selection. Package changes
or missing-folder changes without a catalog change do not independently emit
this event. Library tests cover ordered-path events, unchanged suppression,
subscriber snapshot isolation, and recovery from malformed settings. The daemon
suite checks actual WebSocket forwarding; GUI tests cover an open Settings page
and active-first coalescing. Automated passes do not replace this live CLI case;
record manual results separately.

## Automated verification record for 20.7

Record command, OS/Node/Go version, date, commit and result/log location for each
row. Use the exact focused commands in the [substep plan](../steps/20-ui-install-settings.md#207--test-the-ui-against-real-store-behavior--complete).
Do not copy a historical pass from the implementation log as a new test run.

| Verification | Source / purpose | Run result / evidence |
|---|---|---|
| Focused Settings GUI suite | Real Pinia actions and mocked HTTP; production routes; catalog, confirmations, retries and event behavior | Not run |
| Native bridge suite (`npm test` in `slt_app`) | OS path preservation, window ownership, cancel/empty/error and preload channel | Not run |
| Focused daemon handlers/routes/service tests | Parsing/status envelopes and Core delegation | Not run |
| Active-catalog and Core installation tests | Counts, path/lock/process rules; callback validation and recovery | Not run |
| Daemon event and WebSocket tests | External file monitor to real WebSocket, recovery and lifecycle | Not run |
| ESLint and Quasar production build | Changed UI files/test checks and embedded UI build | Not run |
| TypeScript / broader regression suites | Record full outcome and any known baseline failures separately | Not run |

Primary sources:

- [Installation handler tests](../../../../../../slt_web_server/api/handlers/installations_handler_test.go)
  and [service delegation tests](../../../../../../slt_web_server/service/install/installations_test.go).
- [Core installation-list tests](../../../../../../slt_core/commands/installation_list_test.go),
  [set tests](../../../../../../slt_core/commands/installation_set_test.go), and
  [delete tests](../../../../../../slt_core/commands/installation_delete_test.go).
- [Active-catalog callback tests](../../../../../../slt_libs/installations/active_catalog_test.go),
  [daemon event tests](../../../../../../slt_web_server/daemon/installation_events_test.go),
  and [WebSocket tests](../../../../../../slt_web_server/service/websocket/service_test.go).
- [GUI event tests](../../../../../../slt_gui/test/vitest/__tests__/services/installation-changes.spec.ts),
  [Settings page tests](../../../../../../slt_gui/test/vitest/__tests__/pages/SettingsPage.spec.ts),
  [Settings store tests](../../../../../../slt_gui/test/vitest/__tests__/stores/settings.spec.ts), and
  [native bridge tests](../../../../../../slt_app/test/native-directory-dialog.test.js).

## Cleanup and completion

1. Close all disposable applications. Remove only the recorded disposable
   installations through the UI; restore renamed directories/local-state backups.
2. In a non-disposable environment, restore the original active installation
   through the UI and verify with the CLI. Never remove the original/default
   installation as cleanup. In a disposable VM/account, preserve test evidence
   before discarding the environment.
3. Stop the test daemon/Electron session and remove any request blocking,
   throttling, or response overrides. Record failures with screenshots, request
   payloads/responses, and relevant PIDs/paths; omit credentials from evidence.
4. Report browser and Electron results separately by OS. UI-10–UI-13 need real
   process checks; UI-14 needs controlled fixtures or a clearly recorded Blocked
   result. UI-15 requires live CLI and view checks; full integration acceptance
   remains separate from the automated 20.7 completion record. UI-16 records HTTP
   contract checks, UI-17 records packaged Electron coverage, and UI-18 records
   count-read/CLI-write coexistence for review #2. UI-19 records catalog-only CLI
   changes for review #4. A coverage-map
   row is only satisfied when its required manual results and automated/review
   evidence are recorded, or an explicit Blocked/Not run gap is retained.
