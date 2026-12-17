# Installation Core API steps

This document owns the shared Core API design and detailed implementation work
for Steps 11–13. The public Core surface remains intentionally small:
`InstallationList`, `InstallationSet`, and `InstallationDelete`.

The CLI and UI do not manipulate the catalog directly. They parse input,
handle confirmation and presentation, then invoke these Core methods.

## Step 11 — `InstallationList`; MCUDT-39161

### 11a — result model and catalog-read contract

- Define a reusable Core result model containing the active installation first,
  remaining entries in creation order, and whether each remembered entry is
  missing from disk.
- Decide and implement how Core determines whether catalog migration/repair
  will persist a write. Current `InstallationsAPI.LoadOrMigrate` may write
  internally but does not report that fact; Core cannot selectively acquire the
  global Core lock until that contract is explicit.
- A valid, already-persisted catalog list remains read-only.

**Status: complete.** `InstallationsAPI.PrepareLoadOrMigrate` now provides a
non-mutating normalized/repairing preflight and reports `needsPersistence`.
Step 11b will list directly when false; when true, it will acquire the global
Core lock and invoke the existing mutating `LoadOrMigrate` under that lock.
Reusable `metadata.InstallationList` and `metadata.InstallationInfo` define the
active-first response shape and missing-on-disk state.

### 11b — Core implementation

- Add `Core.InstallationList` using `InstallationsAPI` migration/load/repair.
- Use the global SLT directory as the default installation path.
- Return active first, then remaining entries in creation order; preserve a
  catalogued entry even when its directory no longer exists.
- Acquire the global Core lock only for a catalog write, according to the 11a
  contract.

**Status: complete.** `Core.InstallationList` uses the global directory and
the non-mutating preflight. A valid catalog is listed without `core.lock`; a
pending migration or repair acquires the lock before the existing
`LoadOrMigrate` persists it. Its result moves active first, preserves the
remaining creation order, and retains missing or non-directory entries as
`Missing`.

### 11c — public contract and verification

- Add `InstallationList` to `CoreAPI` and regenerate its mock.
- Test initial migration, repaired catalog persistence, active-first ordering,
  missing-on-disk entries, invalid catalog errors, and lock behavior.

**Status: complete.** `InstallationList() (metadata.InstallationList, error)`
is now part of `CoreAPI`; `MockCoreAPI` was regenerated. The concrete
implementation and focused tests cover migration and repair persistence,
active-first order under host OS path identity rules, missing directory and
non-directory entries, invalid catalog errors, lock acquisition failure, and
selective lock use. The catalog-write lock is released before filesystem
inspection. The Core interface conformance test prevents future drift between
`Core` and `CoreAPI`.

## Step 12 — `InstallationSet`; MCUDT-39161

Add `InstallationSet` to `CoreAPI`. The eight items below are the sole,
ordered implementation sequence for Step 12; do not create or follow another
Step 12 subdivision. The Core operation owns this sequence:

**Shortcut scope:** Item 7 must call
`ReconcileInstallationShortcuts(previousPkgs, activePkgs)` after catalog
commit. The real shortcut body is owned outside this feature (Step 14 out of
scope). Calling the API against the existing stub is enough to complete Step
12; do not implement shortcut create/remove/retarget logic here.

**Status: complete.**

1. Normalize enough input to identify the requested operation.
2. Acquire the global Core lock and reload/re-resolve the catalog under it.
3. Resolve the target without filesystem mutation. If it is the already-active
   healthy directory, return the current list as a no-op without applying the
   target-process contract.
4. Otherwise, capture previous active path and locals; apply the Step 10
   target-process contract to the current active installation before mutation.
5. Recreate a remembered missing entry, or validate/create a new absent/empty
   destination with empty `local.json`. Use the normalized input as-is; do not
   append `slt`. `InstallationCreate` shares this flow but rejects registered
   destinations rather than switching or repairing them (review #8; path shape
   updated by Step 21).
6. Persist the new active entry atomically. If persistence of a newly created
   target fails, remove only the empty filesystem content created by this
   operation and report both persistence and cleanup errors when applicable.
7. Run `syncToolsInstallation` and `syncSDKsInstallation` without reacquiring
   the lock, then call
   `ReconcileInstallationShortcuts(previousPkgs, activePkgs)`. Do not
   substitute an alternate shortcut flow; leave the real implementation to the
   separate shortcuts owner.
8. Return the committed active state and a post-commit partial failure if a
   projection or shortcut side effect fails.

## Step 13 — `InstallationDelete`; MCUDT-39161

Add `InstallationDelete` to `CoreAPI`. The Core operation owns this sequence:

**Shortcut scope:** Item 6 must call
`ReconcileInstallationShortcuts` when active changes (or the last/default
install contents are replaced). The real shortcut body is owned outside this
feature (Step 14 out of scope). Calling the API against the existing stub is
enough to complete Step 13; do not implement shortcut create/remove/retarget
logic here.

**Status: complete.**

1. Normalize the complete input path and require an exact catalog match.
2. Acquire the global lock, reload the catalog, read target locals, and apply
   the Step 10 target-process contract to the explicit delete target.
3. Select the oldest remaining successor if active changes.
4. Delete filesystem content first: full non-default directory or only default
   installation-dependent data.
5. Remove the catalog entry atomically; if the last entry was removed,
   recreate and activate an empty default installation.
6. If deletion changes the active selection **or replaces the contents of the
   retained active default installation after the last entry is removed**,
   refresh discovery: call `syncToolsInstallation` with the deleted root to
   update `tools.json`, then call `syncSDKsInstallation`. Call
   `ReconcileInstallationShortcuts` as well. The last/default case requires
   these projections even when the active path string remains unchanged. A
   non-active delete does none of these side effects.

Test filesystem, catalog-write, new-install cleanup, projection, and shortcut
API failure semantics explicitly. Real OS shortcut behavior is covered by the
separate shortcuts work, not this feature.
