# Step 9: package operations

Parent roadmap item: [Step 9 in the implementation plan](../plan.md#9-update-package-operations-mcudt-39129)
(`MCUDT-39129`).

This document owns the detailed working plan, audit findings, and decisions
for ordinary package operations. Keep [plan.md](../plan.md) concise and record
only completed milestones in [implementation_log.md](../implementation_log.md).

## 9.0 Common package-operation groundwork — complete

Each mutating operation acquires the global Core lock before its first
active-installation read and keeps it until its installation-dependent work is
complete. It must use one consistent active target for its locals, paths,
engine calls, and per-operation cache setup.

Do not add a generic Core helper solely to wrap `lockCoreFn`: it cannot safely
capture or propagate an active target through the independent Util and Engine
Manager instances. A generic wrapper would hide, rather than prevent, mixed
active-installation paths. Capture and propagation remain explicit in each
operation.

Audit findings:

- `Install`, `Update`, recipe update/dry-run, editable add/remove, and package
  add/remove/upgrade acquire the global lock at their public operation
  boundary before their target-dependent manifest, package, engine, Conan, and
  Wing work. `resetCancel` remains pre-lock operation-lifecycle initialization:
  it does not choose the operation target or persist installation data.
- `Uninstall` performs its running-process check before acquiring the lock;
  correct this in Step 9.2.
- `DownloadMetadata` previously read manifest/local state and could install a
  metadata package before acquiring the lock; Step 9.4 corrects this.
- `ReadLocals`/`SaveLocals` capture one directory per individual read/write,
  but this alone is not an operation-wide active-installation snapshot.

## 9.1 Install — complete

Audit confirms direct and recipe installs acquire the global Core lock before
their target-dependent manifest, package, engine, Conan, and Wing work. Their
existing active-aware paths therefore resolve the selected installation
consistently for supported SLT installation changes, which use the same lock.
`resetCancel` remains pre-lock lifecycle initialization and does not choose an
installation target or persist installation data. No installation-specific code
change was required.

## 9.2 Uninstall — complete

`Uninstall` now takes the global Core lock before its running-package check.
The check and the subsequent locals, protected-engine, and engine-uninstall
work therefore use the same active installation while supported installation
changes are serialized on that lock. A focused test proves that the running
check executes only after lock acquisition.

## 9.3 Update and editable operations — complete

Audited `Update` (list and mutation paths), recipe update, recipe dry-run,
editable add, and editable remove. Each acquires the global Core lock before
its target-dependent manifest, locals, engine, Conan, Wing, and discovery
work. `Update` already performs its running-package check after locking.
Existing active-aware paths therefore keep each supported operation on the
selected installation; no installation-specific code change was required.

## 9.4 Download and remaining package/archive operations — complete

`DownloadMetadata` now acquires the global Core lock before its manifest,
local-package, engine, and metadata-download work. When the metadata package
is absent, it reuses that lock through `installUnlocked`, avoiding a nested
global-lock attempt. Focused tests verify the lock covers locate, engine
resolution, download, and the internal metadata install.

`PkgAdd`, `PkgRemove`, and `PkgUpgrade` were audited and already acquire the
lock before their target-dependent install work. No independently callable
archive package operation exists: archive behavior runs through the audited
install, uninstall, update, editable, or package-recipe flows.

## 9.5 Cross-check

**Open — unblocked.** Step 15 provides `slt settings installation set`. Run the
A/B verification with that command; do not simulate a switch by editing
`settings.toml`, because that bypasses the catalog validation, Core lock, and
command behavior being verified.

Run each changed operation against installations A and B and verify only the
active tree changes.

- Retain incremental `SyncTools`/`SyncSDKs` for ordinary package changes.
- Acquire the global Core lock before reading active state.
- Capture active state once under the lock and use it consistently for locals,
  assets, engine homes, package paths, and temporary dependencies.
- Keep remotes and auth global; keep local packages, engines, assets, package
  cache, and apack registry installation-specific.
- Configure Conan and Wing homes by the central per-invocation mechanism.
- Test the same operation against two active installations and verify only the
  selected tree changes.
