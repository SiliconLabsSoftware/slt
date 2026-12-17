# Installations — known issues

## KI-08 — Missing Electron window is treated as cancelled folder selection

**Status:** deferred by user decision on 2026-10-16.
**Priority:** low; defensive hardening with little practical user impact.
Corresponds to finding #19 in the Step 20 review.

### Use case and impact

1. In Electron, the user clicks Browse.
2. The window closes before the main process handles the directory-picker request.
3. `BrowserWindow.fromWebContents` returns no parent, or the parent is destroyed.
4. The handler returns null, which the UI interprets as cancellation rather than
   a picker failure. No directory is selected and no installation is created.

Usually the window that would display an error is already closed, so no normal
user-visible failure has been demonstrated. Retain the current behavior; no
source changes or new tests are included in this deferral.

### Proposed fix if revisited

Reject the directory-picker request when no usable parent window exists instead
of returning null. Keep null for genuine cancellation. The UI already handles
rejected picker requests with an error message; the existing Electron tests for
missing/destroyed windows would need their expectations updated.

## KI-07 — Event generations above JavaScript's safe integer limit are ignored

**Status:** deferred by user decision on 2026-10-16.
**Priority:** very low; theoretical limit with no practical reproduction through
normal usage. Corresponds to finding #18 in the Step 20 review.

### Use case and impact

The active-catalog service increments a `uint64` generation for each emitted
catalog change. If a single service lifetime exceeds 9,007,199,254,740,991
changes, the JSON numeric generation is no longer a safe JavaScript integer.
The UI's `Number.isSafeInteger` check rejects these notifications, leaving its
catalog and package views without event-driven refresh.

Even at 1,000 changes per second, reaching the limit takes roughly 285,000 years.
The counter is not persisted across daemon restarts. Retain the current behavior;
no source changes or new tests are included in this deferral.

### Workaround and proposed fix if revisited

Restart the daemon to create a fresh service and reset the counter. If supporting
the full counter range becomes necessary, encode generations as decimal strings
and update client validation and comparisons to preserve integer precision.

## KI-06 — Package counts can include stale package records

**Status:** deferred by user decision on 2026-10-16; considered an edge case.
Corresponds to finding #13 in the Step 20 review.

### Use case

1. Installation A contains three visible packages.
2. Someone manually deletes one package's directory, leaving its record in
   A's `local.json`. A missing required content directory has the same effect.
3. Open Settings. A still shows three installed packages because counting
   filters saved records without checking their directories.
4. Open the package manager. Its `ReadLocals` cleanup removes the stale record
   and writes the cleaned list back, so it displays two packages.
5. Reopen Settings. Its count now also shows two packages.

### Decision and workaround

Accept the discrepancy for this edge case and defer the change. Prefer normal
package removal through SLT. If package files were removed externally, opening
the package manager for the affected active installation performs the existing
cleanup; reopen Settings afterward to reload its count.

### Proposed fix if revisited

Skip count records whose package path or required content path is missing,
matching the existing package-list cleanup checks without modifying `local.json`.
Keep counts read-only and retain coordination with writers through `local.lock`.
Use the existing package-type constant instead of the literal `"system"`.
Do not call `ReadLocals` for counting: it follows the active installation and
can write cleanup changes, while Settings counts every registered installation.

No source changes or new unit tests are included in this deferral.

## KI-05 — Missing installations remain disabled until Settings is reopened

**Status:** deferred by user decision on 2026-10-16.
Corresponds to finding #7 in the Step 20 review.

### Use case

1. Installation A is active; B is registered on an external drive.
2. Disconnect the drive and open Settings. B is listed as missing and cannot
   be selected.
3. Reconnect the drive while Settings stays open. B remains marked missing
   because restoring the directory does not change the catalog and the page
   has no always-available Refresh action.
4. Leave Settings and reopen it. The catalog is fetched again; if B is accessible,
   it becomes selectable.

### Decision and workaround

Accept reopening Settings as the workaround and defer the change. If B's
directory was actually deleted, Core's existing set operation can recreate an
empty registered installation, but the UI's disabled selection prevents using
that repair path. Setup new rejects registered destinations; it is not a repair
action. CLI `slt settings installation set "<complete B path>"` can be used for
intentional recreation after checking that the destination is correct and the
drive is mounted. Recreation does not restore deleted packages.

### Proposed fix if revisited

- Add a Refresh action to recheck directory availability without leaving Settings.
- Decide separately whether to expose explicit recreation of a missing registered
  installation, with confirmation that it creates an empty installation through
  the existing Core set operation.
- Do not treat a disconnected drive as implicit authorization to recreate its
  installation.

No source changes or new tests are included in this deferral.

## KI-04 — Invalid configuration blocks installation routes at preflight

**Status:** deferred by user decision on 2026-10-16.
Corresponds to finding #6 in the Step 20 review.

### Use case

1. Installation A is active and the daemon is running.
2. An external edit leaves invalid installation configuration in `settings.toml`.
3. The user opens Settings > Setup > Simplicity Home.
4. The daemon's active-installation preflight cannot resolve the active path.
5. It returns HTTP 503 using the generic package-error response before the
   installation list handler reaches Core. Set and delete requests are also
   blocked by the same preflight.

### Decision and workaround

Keep the current behavior and defer the change. Correct the invalid settings
externally, then retry loading Settings. No source changes or tests are included.

### Proposed fix if revisited

Exempt the installation list/set/delete endpoints from active-installation
preflight and let Core return the installation API's normal error responses.
Keep preflight for package operations that require a valid active installation.

This would improve error handling, but would not itself enable UI recovery from
arbitrary malformed configuration: Core's installation methods also load and
validate the catalog and may reject it. Automatic configuration recovery needs
separate requirements; bypassing preflight must not bypass Core validation.

## KI-03 — An inaccessible installation can prevent the catalog from loading

**Status:** deferred by user decision on 2026-10-16; considered an unusual
scenario for current usage. Corresponds to finding #11 in the Step 20 review.

### Use case

1. Installation A is active; B is another registered installation on an external
   hard drive.
2. The drive is disconnected.
3. The user opens Settings > Setup > Simplicity Home.
4. Inspecting B returns a filesystem error other than not-found, such as a
   device-not-ready or I/O error.
5. The catalog request fails, so Settings displays an error instead of listing
   the accessible A and the remembered B.

A disconnected drive does not always trigger this issue: if the OS reports
not-found, B is already listed as missing and the other rows remain available.
Permission errors while inspecting a registered directory can also trigger it.

### Observed behavior and cause

Core retains all catalog rows in its result but also returns directory inspection
errors. The daemon's list handler responds with HTTP 500 and no catalog when
an error is returned, so the UI cannot display those rows on initial loading.
If rows were previously loaded, the UI retains that older catalog with an error.

### Decision and workaround

Defer this unusual scenario and keep runtime behavior unchanged. Reconnect the
drive or restore access to the affected directory, then use Retry refresh.
No source changes or new unit tests are included in this deferral.

### Proposed fix if revisited

- Treat inspection of individual installation directories as best effort:
  retain the affected row with an unavailable package count and continue listing
  accessible installations.
- Do not mark an inaccessible directory missing unless it is actually absent.
- Continue reporting failures to read the catalog itself as errors.
- Preserve mutation validation: switching, creation, and deletion must still
  report access errors for their targets.

Regression coverage would simulate a non-not-found inspection error on B and
verify that listing succeeds with both rows, A remains usable, and B's count is
unavailable. Keep separate coverage for genuinely missing directories and
catalog-read failures.

## KI-01 — Confirmation can be discarded during a catalog refresh

**Status:** accepted edge case; fix deferred by user decision on 2026-10-15.
Corresponds to finding #1 in the Step 20 review.

### Use case

Prerequisites: installation A is active; B and C are also registered.

1. Open Settings > Setup > Simplicity Home and select B.
2. Leave the Change active installation confirmation open.
3. In another terminal, run
   `slt settings installation set "<complete C path>"`.
4. The daemon notifies the UI, which starts fetching the updated catalog.
5. Before that GET finishes, click Switch in the confirmation for B.

Network throttling makes the timing easier to reproduce. The same overlap can
affect Setup new and Remove confirmations.

### Observed behavior and cause

During the GET, `installationLoading` makes `installationBusy` true. The
confirmation button remains available because its loading state follows only
the mutation state. `runOperation` returns without starting a request, but the
confirm handler still closes the dialog and clears the pending path.

C remains active; the requested switch to B is silently discarded. For this
failure, no mutation request for the confirmed action is sent. The UI should
instead preserve the confirmation until the action can be submitted.

### Decision and scope

The tool runs on localhost. The reported reproduction deliberately coordinates
a CLI change with a UI confirmation during a short refresh interval. The user
considers this an unusual, contrived way to break the workflow, rather than a
scenario worth adding coordination logic for at this stage. The proposed extra
logic is considered overkill for the current usage, so leave runtime behavior
unchanged and retain this issue for reference.

Deliberate coordination is a reliable reproduction method, not a technical
requirement: an incidental overlapping refresh could also produce the same
timing. No occurrence frequency has been measured.

**Workaround:** wait for the refresh to finish, check the active installation,
then reopen and confirm the intended action.

### Proposed fix if revisited

- Disable Switch, Setup new, and Remove confirmation buttons for the entire
  `installationBusy` interval, preserving the open dialog and pending path.
- Have the operation helper report whether a request actually started. Close
  and clear the confirmation only after a started request has finished; a busy
  early return must not be treated as completion. This also covers rapid clicks.
- Keep Cancel available during a catalog refresh and disabled during an actual
  mutation. Do not submit a pending action automatically after a refresh.

Verification would cover a refresh beginning after each confirmation opens,
confirmation during that refresh, and a successful explicit confirmation once
the refresh completes. No fix or new regression test is part of this deferral.

## KI-02 — Package views show empty/success states during a switch refresh

**Status:** resolved by the agreed refresh banner; user accepted the remaining
transient presentation states on 2026-10-15. Retained here for decision history.
Corresponds to finding #3 in the Step 20 review.

### Use case

Prerequisites: installation A is active and the UI's Updates page is open.

1. The Updates page displays A's available updates.
2. In a terminal, run
   `slt settings installation set "<complete B path>"`.
3. The UI receives the active-change event and clears A's package/update caches.
4. While the Settings catalog refresh is pending, B's package/update requests
   have not started yet. The update list is empty and `loadingUpdates` is false.
5. Updates displays “All up to date” before B's updates have been checked.
   Once the requests finish, B's actual results appear.

The package sidebar can similarly appear empty, and an open package detail
page can show “Not found” during the transition. Slow disk access or request
throttling makes the interval more noticeable.

### Observed behavior and cause

`invalidateInstallationPackages` immediately clears package, SDK, launch, and
update caches and sets `loadingUpdates` to false. Event handling waits for
Settings catalog coalescing before calling `refreshInstalledPackages`.
The package sidebar's loading flag is set only on page mount, so it does not
represent this later refresh either.

This is a temporary presentation problem, not package removal or corruption.
An empty result is displayed before the new installation's data is known.

### Decision and scope

The refresh banner resolves the practical concern in finding #3. Temporary
empty, “All up to date”, or “Not found” states underneath are accepted while
that banner indicates that the new installation's data is still loading.
No further skeleton or request-scheduling change is required for closure.

The package manager now shows a spinner and the banner
“SLT configuration has been changed from cli, refreshing...” from receipt of
an accepted active-installation event until the coalesced catalog/package
refresh finishes, including successive switches. The banner is removed on
completion or failure; the existing package-refresh error and Retry remain
available for failed package requests. The event does not identify the caller,
so the same banner also appears for changes initiated by another UI client or
this UI. Loading skeletons and request scheduling remain unchanged.

**Expected usage:** wait for the refresh banner to disappear before interpreting empty,
“All up to date”, or “Not found” messages. If the refresh fails, use Retry in
the package view's error banner.

### Optional improvements if revisited

These are optional follow-ups, not remaining acceptance gaps for #3.

- Mark package data as refreshing before clearing the old caches, and retain
  that state through completion of the new installation's package requests.
- Start package, SDK, launch, and applicable update requests immediately,
  independently of the Settings catalog refresh.
- Show loading skeletons while pending, rather than empty/success/not-found
  states. On failure, show the refresh error and Retry.
- Preserve generation checks so older responses cannot restore stale data or
  clear a newer refresh's loading state.

Verification is described in [UI-15](tests/20-ui-settings-manual.md#ui-15--external-cli-change-while-the-ui-stays-open-206207),
including delayed responses, failure/Retry, and successive switches. Unit tests
cover the banner text/spinner, its lifecycle, coalescing, and failure cleanup;
manual results must be recorded separately.
