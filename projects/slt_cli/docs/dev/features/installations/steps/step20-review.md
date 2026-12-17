# Step 20 code review — Settings installation UI

Reviewed the step 20 source delta of `C:\Development\slt\tool_slt` against `C:\Development\slt\tool_slt.master`. Tests, test plans, and feature docs were used only as behavior context and are not reviewed. Generated GUI bundles, binaries, and unrelated line-ending noise are excluded.

Step 20 adds package counts on `InstallationList`, daemon list/set/delete routes, the Simplicity Home settings view, the Electron directory bridge, and WebSocket refresh when the active installation changes.

## Processing status

The findings below retain their original descriptions and proposed fixes as
review history. Status notes record the decisions and implementation since that
review; unmarked findings have not yet been processed.

| Comment | Status | Outcome |
|---|---|---|
| #1 | Added to known issues file; deferred | [KI-01](../known_issues.md#ki-01--confirmation-can-be-discarded-during-a-catalog-refresh); accepted timing edge case. |
| #2 | Fixed | Counts use the installation's `local.lock`, closing `local.json` before unlocking; Core regression tests cover writer coordination and lock release. Manual acceptance: UI-18. |
| #3 | Fixed | The agreed refresh banner and spinner explain the transition until catalog/package refresh finishes. Temporary empty states underneath are accepted. Manual acceptance: UI-15. |
| #4 | Fixed | Catalog service, daemon WebSocket, and mounted Settings/event regression tests cover catalog-only changes. Manual acceptance: UI-19 (Not run). |
| #5 | Fixed | Core retains all committed catalog rows on inspection errors and still performs discovery/shortcut follow-ups. A failed no-op selection returns no committed result. Core tests added; extra UI guards were reverted by decision. |
| #6 | Added to known issues file; deferred | [KI-04](../known_issues.md#ki-04--invalid-configuration-blocks-installation-routes-at-preflight); exemption would improve error handling but does not guarantee configuration recovery. |
| #7 | Added to known issues file; deferred | [KI-05](../known_issues.md#ki-05--missing-installations-remain-disabled-until-settings-is-reopened); reopen Settings after reconnecting the drive to recheck availability. |
| #8 | Fixed with regression coverage; path-as-is in Step 21 | Use the path as entered, show/submit that destination, and restrict Setup new to unregistered absent/empty destinations. No preview API. See design contract, Step 21, and UI-03/UI-05/UI-06/UI-11/UI-16; live manual acceptance remains Not run. |
| #9 | Fixed; unit tests passed | Settings redirects to Simplicity Home before data loading; installation loading starts independently of Electron version retrieval. See UI-01/UI-07. |
| #10 | Partially fixed | Duplicate process-conflict banner removed and tested. Additional refresh error lifetime/actions concerns remain undecided; see the finding's status notes. |
| #11 | Added to known issues file; deferred | [KI-03](../known_issues.md#ki-03--an-inaccessible-installation-can-prevent-the-catalog-from-loading); unusual directory inspection failure, including some disconnected-drive errors. |
| #12 | Deferred | User considers the delayed-notification overlap theoretical for current usage; retain the existing queues. See the finding's decision notes. |
| #13 | Added to known issues file; deferred | [KI-06](../known_issues.md#ki-06--package-counts-can-include-stale-package-records); accepted edge case involving externally removed package files and stale records. |
| #14 | Fixed; unit tests passed | Current Settings loading fetches installations only; remotes transport is retained but loading/autosave are unwired from the shell. See UI-07. |
| #15 | Fixed as part of #3 | Package manager uses a column layout with a flexible splitter so refresh/error banners fit above the content. |
| #16 | Fixed | Validation error methods guard nil receivers and nil inner errors; existing wrapped messages and error chains are preserved. |
| #17 | Not an issue | Accepted separate service ownership for current scope; no demonstrated normal user-visible failure. No refactoring planned. |
| #18 | Added to known issues file; deferred, very low priority | [KI-07](../known_issues.md#ki-07--event-generations-above-javascripts-safe-integer-limit-are-ignored); theoretical counter limit outside practical usage. |
| #19 | Added to known issues file; deferred, low priority | [KI-08](../known_issues.md#ki-08--missing-electron-window-is-treated-as-cancelled-folder-selection); missing/destroyed parent is treated as cancel, usually after the UI window has closed. |
| #20 | Fixed; unit tests passed | Initial catalog failure shows only the error banner and Retry refresh. Successful empty results retain the empty-state Retry. Manual acceptance: UI-07 (Not run). |

Manual case references point to the [manual test plan](../tests/20-ui-settings-manual.md).
Resolved #3 is retained as [KI-02](../known_issues.md#ki-02--package-views-show-emptysuccess-states-during-a-switch-refresh)
for decision history.

## Critical

### 1. A confirmed switch, Setup new, or delete is discarded while a catalog refresh is in progress

**Status: added to known issues file; deferred.** See [KI-01](../known_issues.md#ki-01--confirmation-can-be-discarded-during-a-catalog-refresh). Runtime behavior remains accepted for now.

`installationBusy` is true for both a real mutation and any catalog GET (`installationLoading`). The row actions respect that flag, but the confirmation buttons do not, and the confirm handlers always close the dialog after `runOperation`.

`runOperation` returns immediately when the store is busy, without a request and without an error:

```456:457:slt_gui/src/pages/settings/InstallationsPage.vue
async function runOperation(operation: PendingOperation, stopRunning = false) {
  if (store.installationBusy) return;
```

`confirmSet`, `confirmAdd`, and `confirmDelete` then clear the dialog and the pending path unconditionally (`InstallationsPage.vue` around lines 398–435). `installationBusy` is:

```117:119:slt_gui/src/stores/settings.ts
    installationBusy(state): boolean {
      return state.installationLoading || state.installationMutation !== null;
    },
```

The failure sequence:

1. The user opens Switch, Setup new, or Remove. That is allowed, because the page was not busy when the row or button was clicked.
2. A catalog GET starts. External active-installation events call `fetchInstallations`, which sets `installationLoading` for the whole round trip. The confirmation dialog stays open. Its primary button is not disabled while loading; `:loading` follows only `installationMutation`.
3. The user confirms. `runOperation` returns without calling Core. The dialog closes and the pending path is cleared.
4. Nothing is switched, created, or deleted, and no error is shown.

This is the destructive path. A Remove confirmation can be dropped while a CLI switch refreshes the open Settings page. Stop and retry does not have this bug: that handler returns without closing its dialog, and the button is disabled while `installationBusy` is true.

The same confirm handlers also treat a second click during an in-flight mutation as completion. The first request continues after the dialog has been dismissed, so the user no longer has a visible in-progress confirmation.

Treat “list is refreshing” and “mutation is in progress” as different states. Keep the confirmation open, and leave the pending operation in place, when `runOperation` does not start a request. Disable the confirm action for the whole busy interval, or let the confirm proceed because a list refresh does not hold the Core mutation lock.

### 2. Package counts read `local.json` without the installation lock, and can fail a Windows save

**Status: fixed.** Counts now hold the same `local.lock` as package writers and close the file before unlocking. Writer coordination, lock release, and missing-directory behavior have Core regression coverage. Manual acceptance: UI-18.

`installationPackageCount` opens each catalogued `local.json` with `os.ReadFile` and never takes that installation’s `local.lock`:

```78:90:slt_core/commands/installation_list.go
func installationPackageCount(sltDir string, missing bool) *int {
	if missing {
		return nil
	}

	data, err := os.ReadFile(filepath.Join(sltDir, "local.json"))
	if os.IsNotExist(err) {
		count := 0
		return &count
	}
	if err != nil {
		return nil
	}
```

`SaveLocals` writes `local.json.copy` and then renames it onto `local.json` while holding `local.lock` (`slt_libs/util/metadata.go`). On Windows, `os.Open` shares the file for read and write only. Go does not pass `FILE_SHARE_DELETE` (`syscall.Open` in `src/syscall/syscall_windows.go`). A rename onto a file that another handle still has open fails with a sharing violation.

`InstallationList` is now called whenever Settings opens and whenever an active-installation event refreshes the catalog, and it reads every installation, not only the active one. That overlaps real package installs, updates, and uninstalls, which all save `local.json` under `local.lock`. The list request does not take the Core lock on the fast path, so it is not serialized with those saves. If the rename loses the race, the package operation fails even though the settings page only wanted a count. A sharing violation on the read side is reported as “Package count unavailable”.

Read the count under the same `local.lock` the writer already uses, and close the file before releasing the lock. Do not call `ReadLocals` for this; that follows the active installation and rewrites stale rows. A shared read lock is enough.

## Medium

### 3. The Updates tab reports “all up to date” while a switch refresh is still running

**Status: fixed with the agreed banner solution.** A spinner and “SLT configuration has been changed from cli, refreshing...” remain visible throughout the event-driven refresh. Temporary empty/success/not-found states underneath are accepted; changing skeletons or request scheduling is not required to close this finding. See UI-15 and resolved KI-02.

An active-installation event clears the package, SDK, launch, and update caches immediately, then waits for catalog coalescing before it reloads them (`slt_gui/src/services/installation-changes.ts` lines 40–53). `invalidateInstallationPackages` sets `loadingUpdates` to false and `updatePkgs` to empty (`slt_gui/src/stores/package.ts` lines 561–570).

`UpdatePage` treats that combination as success: the skeleton is shown only while `loadingUpdates` is true, and an empty list renders `allUpToDate` (`slt_gui/src/pages/packagemanager/UpdatePage.vue` lines 1–4 and 42). For the whole catalog GET, the open Updates tab says everything is up to date. The package side panel has the same gap: `loadingLocate` is set only in `PackageManagerPage`’s `onMounted`, so an event that arrives after mount shows an empty installation rather than the locate skeleton. A package detail route renders “Not found” until the later locate returns.

Set a refresh-pending flag before clearing, and keep the skeleton up until `refreshInstalledPackages` finishes. Start the package reload immediately; it does not need to wait for the settings catalog GET. The catalog request can be slow because it stats every installation and reads every `local.json`.

### 4. Catalog notifications are not emitted unless the active path string changes

**Status: fixed with regression coverage.** The service now remembers validated
catalog paths and emits when paths are added, removed, or reordered, even if
active is unchanged. Unchanged snapshots remain suppressed; malformed edits
retain the last valid comparison baseline. The daemon forwards the existing
event and the Settings store compares active-first row order. Library, daemon,
and GUI tests now cover these changes, including unchanged suppression and
malformed recovery. Live acceptance is documented in UI-19 and remains Not run.

`ActiveCatalogService.refresh` notifies subscribers only when the validated active path is different:

```185:196:slt_libs/installations/active_catalog.go
	changed := previousDir != "" && previousDir != catalog.Active
	s.dir = catalog.Active
	s.loaded = true
	s.lastErr = nil
	// ...
	if emit && changed {
		s.generation++
		change = ActiveInstallationChange{Active: s.dir, Generation: s.generation}
		for _, entry := range catalog.Entries {
			change.Paths = append(change.Paths, entry.Path)
		}
```

A CLI add or delete that keeps the same active installation writes the catalog and wakes the settings watcher, then the service treats it as unchanged and the daemon sends nothing. An open Simplicity Home page keeps the removed row, the old package counts, and the old missing flags. Acting on that row fails in Core (the path is no longer catalogued) and the failed response does not replace the list, so the stale row stays until Settings is opened again.

The GUI coalescing already compares path membership so that an active-path-only check cannot hide a deletion. The producer never emits the event that comparison is meant to handle. Emit when the validated entry set changes, not only when `Active` changes. The generation and snapshot fields already present on the event are enough for the client to coalesce it.

### 5. A post-commit listing failure is applied as an empty catalog

**Status: fixed in Core.** Listing inspection errors retain every catalog row with unavailable details for affected paths. Committed mutations still run discovery and shortcut follow-ups and return combined errors with the committed rows. Failed no-op selection returns an empty result. Core tests cover these cases; no additional UI guard is included.

The new handler treats any error whose result has a non-empty `Active` as a committed partial failure (`slt_web_server/api/handlers/installations.go` lines 82–90). After a successful commit, `InstallationSet` and `InstallationDelete` do that when `installationListFromCatalog` itself fails: they return `InstallationList{Active: catalog.Active}` and a nil `Installations` slice.

The store applies that body before surfacing the error:

```282:285:slt_gui/src/stores/settings.ts
        if (parsed.committed && responseData?.data) {
          this.applyInstallationCatalog(responseData.data);
        }
        this.installationError = parsed;
```

`mapCatalog` turns a null `installations` array into `[]`. The page then shows “No installations were returned” plus the committed banner. The on-disk catalog is intact; the previous good list has been replaced. Retry can recover only if a later GET succeeds.

Return the committed rows from Core when the follow-up listing fails, or teach the client to ignore a committed payload that has an active path and no rows. Inferring “committed” from a non-empty `Active` is also brittle: any future pre-commit error that leaves `Active` set will be presented as a committed success.

### 6. Installation routes sit behind the active-installation preflight

**Status: added to known issues file; deferred.** See
[KI-04](../known_issues.md#ki-04--invalid-configuration-blocks-installation-routes-at-preflight).
Core also validates the catalog, so exempting these routes alone would not
guarantee recovery from malformed settings. Runtime behavior remains unchanged.

`createApp` mounts `activeInstallationPreflight` on the whole `/api` group, and the new list, set, and delete routes are in that group (`slt_web_server/daemon/server.go` lines 138–141, `slt_web_server/api/routes/install.go` lines 11–13). When `ResolveActiveSltDir` fails, those routes return 503 with `PkgErrorResponse` (an error string, not the installation error envelope) and never reach Core.

The preflight allowlist is auth, distractions, log export, and `GET /running`. A malformed catalog is exactly when Simplicity Home would need to show the failure and let the user delete or replace an installation. Instead the page can only display a generic load error and retry the same blocked GET. Exempt the installation routes from this preflight, or teach the preflight to return the installation error envelope and still allow list and delete.

### 7. A missing installation cannot be selected, so Core’s repair path is unreachable

**Status: added to known issues file; deferred.** See
[KI-05](../known_issues.md#ki-05--missing-installations-remain-disabled-until-settings-is-reopened).
Reopening Settings refreshes directory availability after reconnecting a drive.
An explicit UI recreation flow remains a separate decision. Runtime behavior
is unchanged.

The active-row radio is disabled when `installation.missing` is true (`InstallationsPage.vue` lines 113–117). `InstallationSet` is the operation that recreates a catalogued directory that is absent or not a directory (`createInstallationSetTarget` in `slt_core/commands/installation_set.go`). The UI never calls it for those rows.

Setup new does not substitute. Core rejects a new path that overlaps the missing catalog entry, and there is no refresh control once a catalog has loaded successfully. “Retry refresh” exists only on the error banner. Restoring the directory on disk, or wanting Core to recreate it, leaves the row disabled and marked missing until Settings is reopened. Delete of a missing row still works.

Allow selection of a missing row through the same confirmation used for a switch, or add an explicit repair action that calls `InstallationSet`. Add a refresh action that is available when the list is already loaded.

### 8. Setup new confirms a different path from the one Core creates

**Status: fixed with regression coverage; path shape updated by Step 21;
live acceptance remains Not run.**
The agreed behavior is documented in
[Setup new destination and confirmation](../design.md#setup-new-destination-and-confirmation--review-8)
and [Step 21](21-path-as-is-dev.md). The path is used as entered; Core does not
append `slt`. Non-empty destinations and overlap are rejected. Setup new uses
the existing set endpoint with `createOnly: true` and rejects registered
destinations with guidance to use their rows; CLI `set` retains
activation/repair behavior. The confirmation shows and submits the destination
directly; the preview API was reverted. Original review text below is retained
as history of the append-era bug.

The add dialog says a new empty installation will be created “at the selected location” and shows `pendingAddPath` unchanged (`InstallationsPage.vue` lines 235–241 and 416–420). `ResolveSet` appends an `slt` segment unless the submitted path is already a catalog entry (`slt_libs/installations/paths.go`, `joinSlt`). Browsing to `D:\Kits` and confirming Setup new creates `D:\Kits\slt`. Browsing to an existing folder that is already named `slt` but is not catalogued creates `...\slt\slt`.

The page is also wrong in the other direction: pasting a path that is already catalogued runs `InstallationSet` as a switch (or a no-op when it is already active) after the user confirmed “create an empty installation”. The input is not trimmed either; the button enables on the trimmed value and submits the raw string.

Show the path Core will actually use, or have the set response’s new active path be the confirmation target before the user commits. If the path is already catalogued, confirm a switch instead of a create. Trim before submit.

### 9. Settings opens onto a blank content area until both requests finish

**Status: fixed; focused unit tests pass. Live manual checks remain Not run.**
The parent route now redirects to Simplicity Home before the Settings shell
mounts. Its installation request starts immediately and uses the existing
loading/error/Retry UI. Electron version retrieval runs independently and its
failure affects only the optional version label. Explicit Export Logs routes
remain unchanged. The original description below records the reviewed behavior.

The cog navigates to the parent `settings` route, which has no default child. `SettingsPage` awaits `fetchAll` and only then replaces the route with Simplicity Home (`slt_gui/src/pages/SettingsPage.vue` lines 250–258). `fetchAll` waits for the installation list and for `GET /api/settings/remotes`, an endpoint this step intentionally does not implement. The installations loading state lives on the child page, so it is not mounted yet. The user sees an empty settings body for the whole list, including every `local.json` read.

Redirect to `settings-installations` immediately, and let that page own the loading spinner. Keep the remotes request off the critical path; its failure is already stored in `remoteError` and is not the installation error.

### 10. Process conflicts are shown as a catalog refresh error

**Status: duplicate process-conflict banner fixed; unit tests pass.**
Uncommitted `installation_processes_running` errors are displayed only in the
Stop and retry dialog, including repeated conflicts. Cancellation leaves no
duplicate banner. Committed failures and other errors retain their banner.
This focused fix does not change refresh error lifetime or the actions shown
for other error types described below. Live manual checks remain Not run.

A 409 sets `installationError`, so the page error banner and the process dialog both open (`InstallationsPage.vue` lines 20–72 and 467–471). The banner’s only action is “Retry refresh”, which calls `fetchInstallations`. That does not send `stopRunning: true`, and it clears `installationError` at the start of the GET (`settings.ts` line 146). The process dialog can stay open with its copied details while the banner disappears. A superseded GET returns without restoring the previous error (`settings.ts` lines 158–162), so a committed partial-failure banner can also vanish if a newer event increments `pending.request` before the GET returns.

Keep process conflicts in the dialog only. Do not clear a committed or conflict error until the replacement response is actually applied. “Retry refresh” should not be the action on a validation or conflict error.

### 11. One unreadable installation fails the entire catalog list

**Status: added to known issues file; deferred.** See
[KI-03](../known_issues.md#ki-03--an-inaccessible-installation-can-prevent-the-catalog-from-loading).
The user considers this unusual for current usage. A disconnected drive only
triggers this issue when inspection returns an error other than not-found;
not-found is already handled as a missing row. Runtime behavior is unchanged.

Count reads are best-effort: a bad `local.json` leaves `packageCount` unset and the row remains. `installationDirectoryMissing` still fails the whole `InstallationList` on any `stat` error other than not-exist (`slt_core/commands/installation_list.go` lines 110–118). The new endpoint turns that into HTTP 500, and the settings page then has no catalog if this was the first load. A permission error or a wedged path on one entry hides every installation, including the ones that could still be selected or removed.

Stat errors for a single path should mark that row missing, or leave it listed with an unavailable count, and continue the rest of the catalog.

### 12. Active-change handling is two queues that do the same work

**Status: deferred by user decision on 2026-10-16.** The user considers the
timing scenario below theoretical rather than a realistic workflow worth
changing at this stage. No source changes or new tests are included.

Concrete overlap: a UI switch from A to B applies its HTTP response before the
corresponding WebSocket notification arrives. The user leaves and reopens
Settings, starting a fresh catalog GET. The previously unseen notification then
arrives with the same active path and paths already displayed. It invalidates
the GET, but the snapshot comparison skips a replacement request. The pending
response is discarded and any newer counts it contained are not applied.
This requires delayed delivery and a specific navigation/request overlap;
already-processed notifications are ignored and a no-op selection does not
produce a new event.

Correction to the original review below: normal HTTP failures are caught by
`fetchInstallations`, which returns null rather than rejecting, so the claim
that a rejected catalog request skips package refresh does not describe normal
transport failures. Duplicate coordination alone is not a user-visible defect.
If revisited, first consider avoiding needless GET invalidation for matching
snapshots; consolidating queues is a separate refactoring decision.

Generation tracking, “latest wins”, and in-flight cancellation are implemented twice: `handleActiveInstallationChanged` in `slt_gui/src/services/installation-changes.ts` and `handleActiveInstallationChange` in the settings store. Both keep `seen`, `latest`, and a task promise. The service submits the event to the store, waits for that promise, then submits the same event again from its `while (work.latest)` loop before it refreshes packages.

The second submission is usually deduped, and a WebSocket message cannot arrive between the loop exit and `finally` on that task, so the happy path does refresh once. The structure is still harder than the behavior. Package invalidation, catalog coalescing, and package reload are ordered so that a rejected catalog promise skips `refreshInstalledPackages` entirely, leaving the caches empty and `installationRefreshError` unset. `pending.request++` inside the store handler also cancels an in-flight list even when the snapshot comparison later decides not to fetch, which drops a response that had newer counts.

One queue is enough: record the latest generation, invalidate package caches, refresh the catalog only when the snapshot differs, then reload packages if `/packagemanager` is open. The store does not need a second copy of the generation cursor.

## Low

### 13. Settings counts do not match the package list

**Status: added to known issues file; deferred.** See
[KI-06](../known_issues.md#ki-06--package-counts-can-include-stale-package-records).
The user considers this an edge case. Existing package-manager cleanup followed
by reopening Settings reconciles the count. Runtime behavior is unchanged.

The count skips `Hidden`, `SubPackage`, and `PackageType == "system"`, which matches `countResult`. It counts raw `local.json` rows. `ReadLocals`, which the package manager uses, drops rows whose install path is gone and writes that cleanup back. Until something runs that cleanup, Simplicity Home can show more packages than the package manager. After the user opens the package manager, the next settings load shows the smaller number. The literal `"system"` is also separate from `metadata.PackageTypeSystem`, so the two filters can drift.

Count the same visible rows the package page shows, still without `ReadLocals`’ active-installation side effects. Share one predicate with `countResult`.

### 14. Opening Settings always requests remotes

**Status: fixed; focused unit tests pass. Live manual checks remain Not run.**
`fetchAll` now fetches installations only. The Settings shell no longer watches
remote drafts for autosave. Remotes state/actions remain available for future
support, which can wire loading/autosave into its own view. No remotes endpoint
was added. Correction to the original review: a successful remotes fetch did
not necessarily issue PUT, because `commitDraft` returns when drafts match.

`fetchAll` always calls `GET /api/settings/remotes` (`settings.ts` lines 123–138 and 216–221). This step documents that the endpoint is not part of the work. Every Settings visit records a failed request. The failure stays in `remoteError` and does not block the catalog, which is right, but the request is unnecessary until a remotes view exists. The `draftRemotes` watcher will also call `PUT /api/settings/remotes` the first time that fetch succeeds and dirties the draft. Leave `fetchRemotes` unwired until the remotes page exists.

### 15. The package-manager splitter ignores the new error banner

**Status: fixed as part of #3.** The package manager now uses a column layout and a flexible splitter that accommodates the refresh and error banners. Check banner, list, and footer visibility in UI-15.

`PackageManagerPage` inserts the installation refresh banner above a splitter whose height is still `calc(100% - 122px)`. That offset was the header and footer only. With the banner visible, the splitter is too tall for the remaining space and the Retry action can sit under the fold or clip the list. Subtract the banner height, or let the page be a column with `flex: 1` on the splitter.

### 16. `InstallationValidationError.Error` dereferences a nil inner error

**Status: fixed.** `Error()` returns `invalid installation` for a nil receiver
or nil inner error; `Unwrap()` returns nil for a nil receiver. Non-nil wrapped
errors retain their message and identity. Regression cases are in the existing
`installation_set_test.go` file.

```19:21:slt_core/commands/installation_processes_error.go
func (err *InstallationValidationError) Error() string { return err.Err.Error() }

func (err *InstallationValidationError) Unwrap() error { return err.Err }
```

Both construction sites set `Err` today. `Error()` is still unsafe if the inner error is nil, and the HTTP handler calls `err.Error()` while building the 400 body. A nil receiver also panics. Guard a nil inner error, and return a fixed message.

### 17. The daemon and `Util` each own an active-catalog service

**Status: not an issue for current scope, by user decision on 2026-10-16.**
The two service instances share the underlying settings cache. Separate
validation can add processing/logging and potentially redundant repair work,
but does not by itself imply duplicate filesystem watchers or WebSocket
notifications. No normal user-visible failure has been demonstrated. Retain
the existing ownership; consolidating services is optional architecture cleanup,
not a required fix. No source changes or new tests are included.

`startInstallationEvents` constructs an `ActiveCatalogService` for the daemon lifetime (`slt_web_server/daemon/installation_events.go`). The first `Util.SltDir()` in the same process constructs another (`slt_libs/util/config.go`, `getActiveCatalogService`). They share the settings cache via the refcount, then both subscribe and both run `refresh`, including repair saves. Duplicate repair writes are extra file events. Subscribe the WebSocket publisher to the service `Util` already keeps, and close that one service from the daemon shutdown path.

### 18. Very large event generations are ignored

**Status: added to known issues file; deferred, very low priority.** See
[KI-07](../known_issues.md#ki-07--event-generations-above-javascripts-safe-integer-limit-are-ignored).
Reaching the safe-integer limit would take roughly 285,000 years even at
1,000 emitted changes per second without restarting the service. Runtime
behavior remains unchanged by user decision on 2026-10-16.

`ActiveInstallationChange.Generation` is a `uint64` and is JSON-encoded as a number. The client accepts it only when `Number.isSafeInteger` is true (`installation-changes.ts` lines 21–24). Past `2^53` the value is no longer an exact integer, the event is dropped, and the open UI keeps the old catalog and packages. A decimal string, or a comparison that does not require a safe integer, avoids that cutoff. It is not a practical problem at one increment per real switch.

### 19. A destroyed Electron window looks like a cancelled browse

**Status: added to known issues file; deferred, low priority.** See
[KI-08](../known_issues.md#ki-08--missing-electron-window-is-treated-as-cancelled-folder-selection).
Usually the window that would display an error has already closed. Retain the
existing behavior by user decision on 2026-10-16; no source changes or new tests.

`registerNativeDirectoryDialog` returns `null` when `BrowserWindow.fromWebContents` has no parent or the parent is already destroyed (`slt_app/native-directory-dialog.js`). The page treats a null result as cancel and leaves the input unchanged, with no error. A dialog failure that rejects the IPC promise is reported; this path is not. Return an error to the renderer when there is no window to attach the dialog to.

### 20. First-load failure shows two empty states

**Status: fixed; unit tests pass.** The empty-state message is shown only when
the list is empty and no installation error is present. Initial failure shows
one error banner with Retry refresh; regression coverage verifies recovery and
preserves the separate successful-empty-result case. Live manual checks remain
Not run.

If the first list fails, `installations` stays empty and `installationError` is set. The page renders both the error banner and “No installations were returned”, each with its own retry. One of those is enough.

## Notes that are not defects

- List, set, and delete delegate straight to the existing Core methods, and set/delete still take the Core lock inside those methods. The explicit `stopRunning` field is required, so an omitted flag cannot be read as “stop everything”.
- Conflict responses are HTTP 409 and do not include a committed catalog. The retry dialog keeps the original requested path rather than Core’s process target.
- Committed partial failures on the success-shaped catalog are applied and the process dialog is not reopened.
- Browser mode does not show Browse. Electron returns the native absolute path only, and cancel leaves the input alone. The bridge module is included in the packaged file list.
- A refresh that fails after a successful load keeps the last catalog. Remotes failures stay in `remoteError` and do not become the installation error.
- WebSocket client map access is now locked, and each connection’s writes are serialized with the per-client mutex. Broadcast does not hold that mutex while waiting for `runConnections` to take the map lock, so the new locking does not deadlock the unregister path.
- Recovery from a malformed catalog to a different validated active path now emits a change. The previous `wasLoaded` condition suppressed that notification.
