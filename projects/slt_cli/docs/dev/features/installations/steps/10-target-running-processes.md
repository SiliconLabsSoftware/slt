# Step 10: target-aware running-process support

Parent roadmap item: [Step 10 in the implementation plan](../plan.md#10-extend-running-process-support-mcudt-39129)
(`MCUDT-39129`).

This step adds reusable Core process support for an explicit installation
target. It must not change catalog active. Future installation commands use
this support in Steps 12, 13, and 15.

## 10a — Target-aware running-process discovery

- Refactor current `Running()` internals so the same process matching can use
  explicit target `local.json` packages and an explicit target installation
  directory.
- Preserve the existing active-installation `Running()` API and behavior.
- Apply system-package, current-executable, and protected-engine filtering with
  the supplied target's `engines/` directory rather than dynamic `SltDir()`.
- Test active and inactive targets, no processes, query failure, and protected
  package filtering.

**Status: complete.** `Running()` retains its active-installation API and now
delegates matching to the package-private `Core.runningForTarget` helper. The
helper receives both explicit target `local.json` packages and target directory;
it never resolves or mutates the active installation itself. Focused tests cover
the supplied target's protected-engine filtering, an alternate (inactive)
target, no matching processes, and a system process-query failure.

## 10b — Target-aware process stopping

- Reuse current process matching, terminate, kill, retry, interactive, and
  non-interactive behavior for an explicit target package set.
- Preserve existing active-installation `StopRunning()` behavior.
- Test successful termination, retries, already-exited processes, and failures
  against an explicit target.

**Status: complete.** `StopRunning()` retains its active-installation API and
delegates its post-locate behavior to package-private `Core.stopRunningForTarget`.
The helper uses the explicit target directory for protected-engine filtering,
then retains existing terminate, kill, retry, progress, and error behavior.
Focused tests cover protected-engine exclusion, successful termination for an
alternate target, immediate process exit after termination, retries, and a
final failure.

## 10c — Core target-process contract

- Define the focused error-returning Core path and result model future
  installation operations use to discover or stop processes for a target.
- Add CoreAPI surface and regenerate mocks only when the Core/CLI boundary
  requires it; keep lower-level helpers package-private otherwise.
- The contract must report target state to its caller and must not prompt,
  mutate the catalog, or silently select another installation.

**Status: complete.** The package-private `targetProcessState` contract holds
the explicitly supplied target directory, its `local.json` packages, and the
discovered `RunningPackage` result. `inspectTargetProcesses` returns that
state and any discovery error without prompting or mutating catalog state;
`stopTargetProcesses` consumes a non-empty inspected state and rechecks the
system when stopping, so newly started processes are included. No `CoreAPI` method or mock
was added: no current CLI/daemon caller needs an arbitrary target, and future
`InstallationSet`/`InstallationDelete` can consume this package-private
contract directly.

## 10d — Future installation-command integration contract

Document the consumption rules for later command steps; do not implement
installation set/delete here.

- Step 12 `set` checks the current active installation before mutation.
- Step 13 `delete` checks the explicit delete target, active or inactive.
- Step 15 CLI owns confirmation, `--force`, non-interactive, JSON, and user
  messaging behavior; Core reports the target state.
- No separate engine-process support is needed: engine actions run through
  Core's global lock.

### Required set/delete flow

The future installation Core operations remain the only public Core API:
`InstallationSet` and `InstallationDelete`. Do not add a separate public
running-process API merely for installation commands.

1. Each operation acquires the global Core lock, reloads/re-resolves its
   catalog state, reads the relevant target `local.json`, and calls
   `inspectTargetProcesses` while holding that lock.
2. For `set`, the target is the current active installation being left. For
   `delete`, the target is the explicit delete installation, whether active or
   inactive.
3. If processes are found and the caller has not authorized stopping them,
   Core returns an `InstallationProcessesRunningError` carrying the explicit
   target path and `[]metadata.RunningPackage`. It makes no catalog or
   filesystem mutation.
4. CLI renders that state and owns the interactive yes/no prompt. On approval,
   it repeats the same operation with its internal stop authorization. A
   decline does not repeat the operation.
5. With `--force`, non-interactive mode, JSON mode, or `SLT_CI=true`, CLI
   supplies that authorization on the first call. This authorizes stopping;
   it does not ignore a stop failure.
6. The authorized call reacquires the lock and repeats resolution and process
   inspection. If processes remain, Core calls `stopTargetProcesses`; a stop
   failure leaves catalog and filesystem unchanged. It then continues with the
   set/delete mutation.

No lock is retained while a user decides. Re-resolving on the authorized retry
prevents a stale pre-prompt target or process state from being used. The future
UI follows the same protocol: it presents the returned conflict and retries
only after client-side confirmation.

**Status: complete.** This is a consumption contract only. Steps 12, 13, and 15
now consume it from Core set/delete and the `slt settings installation`
commands.
