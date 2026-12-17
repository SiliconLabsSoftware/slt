# Step 21 — Update logic for the installation path (path-as-is)

Planning and decision log for replacing the append-if-missing-`slt` rule with
path-as-is installation roots. Roadmap entry:
[plan.md §21](../plan.md#21-update-logic-for-the-installation-path).
The path contract this step implements is
[design.md — Catalog and path invariants](../design.md#catalog-and-path-invariants).

This feature is not released. Only the author uses it. Do not add migration
or shrink-match behavior for catalogs created under the old append-`slt` rule.

## Requirements

1. Do **not** append `slt` to a user-supplied installation path.
2. If the user specifies `c:\temp\blah`, that path is used **as-is**.
3. If `blah` is not present, SLT creates it.
4. If `blah` is present, it must be empty; otherwise reject (e.g. “folder is not empty”).
5. Same behavior for **CLI and UI** (Setup new, Choose Simplicity Home, `settings installation set` / create).
6. **Exception — default path only:** `<user-home>/.silabs/slt` remains the default and still ends in `slt` (`GlobalSltDir()`).
7. **Overlap:** a new installation must not be the same as (for create), a parent/ancestor of, or a child/descendant of any catalogued installation.
   1. Existing `c:\temp\blah1\blah2\blah3` → `c:\temp\blah1\blah2` — not allowed (parent).
   2. Existing → `c:\temp\blah1\` — not allowed (ancestor).
   3. Existing → `c:\temp` — not allowed (ancestor).
   4. Existing → `c:\` — not allowed (ancestor / no drive root).
   5. Existing → `c:\temp\blah1\blah2\blah3\blah4` — not allowed (child).
   6. Existing → `c:\temp\blah1\blah2\blah3\blah4\blah5` — not allowed (descendant).
8. **Remove** the dedicated nested-`slt` / `slt/slt` rejection special case; rely on the general overlap and empty rules.
9. **List / display:** show the real catalog path. Do not hide a trailing `slt` that exists on disk. Displayed path must match the install root.
10. **Rejected alternative:** keep appending `slt` on disk but hide it in list/UI — rejected.
11. **Delete (non-default):**
    1. User adds installation at `c:\temp\blah1` when `blah1` was missing; SLT created `blah1`.
    2. User deletes that installation.
    3. SLT deletes `c:\temp\blah1` entirely (directory + content), not “empty the folder and leave it.”
    4. Delete accepts that exact catalog path. Drop the current `ResolveDelete` check that the path must end in `slt`. No further product rule.
12. Default-installation delete behavior is unchanged (remove installation-dependent content; preserve global control state under `GlobalSltDir()`).
13. **UI copy:** never use the word `SLT` in UI text. Use **Simplicity Installer**, or omit the product name. Do not add an extra “this folder is managed exclusively” confirmation sentence.

## Cons and decisions

Context: path-as-is for user-supplied paths; default remains `<user-home>/.silabs/slt`.

| # | Con | Decision |
|---|-----|----------|
| 1 | Loses the visual “this is an SLT root” marker (`...\slt`) for user-created installs. | **Accept.** Path clarity outweighs the basename marker. Default path still ends in `slt`. |
| 2 | Other code may still assume basename `slt` as identity (not only validation). | **Decided in design.md.** `repair()` on every load and save no longer requires a final `slt` component. Other `normalize()` checks stay. Implementation still must find and update any remaining basename checks. |
| 3 | Nested-`slt` rejection (`...\slt\slt`) must be kept, changed, or removed deliberately. | **Remove special case.** Rely on the general overlap rule (requirements §7). No dedicated nested-`slt` rule. |
| 4 | Overlap / empty checks matter more with arbitrary folder names. | **Split.** Overlap: decided in §7 / con #3. Empty: **keep** — non-empty chosen folder → reject. Example: browse to `C:\Egor\temp\Installations\04` with unrelated files → reject. |
| 5 | Docs must be updated (`design.md`, CLI help, step 20.8, review #8 append-`slt` text). | **Do in the same change.** |
| 6 | UI `destinationFor()` append helpers become wrong; confirmation preview is just the typed path. | **Delete append helpers** in Setup new and Choose Simplicity Home; show/submit the path as entered. |
| 7 | Default path stays a special case (`<user-home>/.silabs/slt`). | **Keep.** `GlobalSltDir()` remains the default; user-supplied paths do not go through append-`slt`. |
| 8 | `ResolveDelete()` today requires path to end in `slt`. | **Drop that check.** Delete uses the exact catalog path (requirement 11). |

## Dev plan

Do 21.1–21.7 in order. Finish the tests for a substep before starting the
next one.

#### 21.1 — Core path rules (`slt_libs/installations`) — complete

Completed on 2026-10-22. `normalizeCatalogPath` no longer requires a final
`slt` component. `ResolveSet` uses the normalized input as-is (no append, no
nested-`slt` rejection). `ResolveDelete` accepts any exact catalog path.
`isSltDir` was removed. Package tests cover path-as-is create/select, empty
vs non-empty destinations, relative input, nested `slt/slt` acceptance,
overlap in both directions, and catalog load/save of non-`slt` paths.

- `catalog.go` `normalizeCatalogPath`: drop the `isSltDir` check from
  `repair()` (used by `LoadOrMigrate`, `PrepareLoadOrMigrate`, and `Save`).
  Keep the other `normalize()` checks (absolute, local, no symlink/alias, no
  UNC/network path).
- `ResolveSet`: remove the append-if-missing-`slt` block and the nested-`slt`
  rejection block. The normalized input becomes the destination directly.
  Keep the existing-entry match, overlap check, stat/empty-dir check, and
  `writableParent` check unchanged — they already operate on the resolved
  path, not on the append step.
- `ResolveDelete`: remove the `isSltDir` requirement. Keep the exact
  catalog-membership check (`has(c.Entries, p)`).
- Update the doc comments on `ResolveSet`, `ResolveDelete`, and the
  `InstallationsAPI` interface in `api.go` that describe the old append rule.

Tests (`paths_test.go`, `catalog_test.go`, `filesystem_test.go`):
rewrite the cases built around append-if-missing and nested-`slt` rejection
(`TestResolveSetAppendIfMissingAndEmptyDestination`,
`TestResolveSetRelativeInputAndHostCaseRules`,
`TestResolveSetRejectsNestedDestination`,
`TestResolveDeleteRequiresCompleteCataloguedPath`, and the `repair()` /
`normalizeCatalogPath` cases in `catalog_test.go`) to assert path-as-is
behavior: input used verbatim, create-if-missing, reject-if-non-empty, and the
overlap rule from requirement 7. Add a case confirming an explicit
`...\slt\slt` input is now accepted like any other empty, non-overlapping
destination.

#### 21.2 — CLI help text (`slt_cli/cmd`) — complete

Completed on 2026-10-22. `settings_installation_set.go` and
`settings_installation_delete.go` `Long` help text describe path-as-is. No
other CLI output strings described the append rule. Help-text-only; no
runtime logic change.

#### 21.3 — Core-layer verification (`slt_core/commands`) — complete

Completed on 2026-10-22. Repo check found no load-bearing basename-`slt`
assumption outside `slt_libs/installations`. Set/create/delete already treat
the path opaquely. Updated `InstallationCreate` interface comment and the
relative-path validation error string only. Unit-test updates for non-`slt`
paths remain for when Core tests are refreshed.

#### 21.4 — GUI: Installation Directory settings page — complete

Completed on 2026-10-22. `requestAdd()` submits the trimmed path and no longer
appends `slt`. Trailing separators are still removed using the daemon path
style. The Browse tooltip no longer says "parent folder".

`InstallationsPage.vue`: remove the append-if-missing-`slt` computation in
`requestAdd()`. `pendingAddPath` becomes the trimmed `installationPath` input
directly. Keep `isWindowsInstallation` (used by the path-length note) and all
other logic unchanged.

Tests (`InstallationsPage.spec.ts`): replace the `it.each` table that asserts
append-if-missing destinations with path-as-is expectations (destination
equals the trimmed input, using host separators only for trimming trailing
slashes, not for appending `slt`).

#### 21.5 — GUI: Choose Installation Directory startup dialog — complete

Completed on 2026-10-22. `destinationFor()` returns the trimmed path and no
longer appends `slt`. Trailing separators are still removed using the daemon
path style. `sameInstallation()` and `isKnownInstallation()` are unchanged.

Tests (`ChooseInstallationLocationDialog.spec.ts`): Setup new create and
error-popup paths assert the entered destination; a table covers trim and
path-as-is for Unix and Windows inputs.

#### 21.6 — Docs cleanup — complete

Completed on 2026-10-22.

- `design.md` review #8 rewritten for path-as-is; registered-destination and
  Setup-new-never-switches rules kept.
- `steps/core_api.md`, `steps/20-ui-install-settings.md`,
  `steps/step20-review.md`, and `tests/20-ui-settings-manual.md` updated;
  nested-`slt\slt` manual case replaced with overlap checks.
- `implementation_log.md` has a Step 21 follow-up on the 2026-10-16 append-rule
  entry.

#### 21.7 — Full verification — not started

Run `go test ./slt_libs/installations/... ./slt_core/commands/... ./slt_cli/cmd/...`
while iterating, then `./run_test_suite.sh` from the repo root before calling
Step 21 complete. Run the GUI Vitest suite for the touched files
(`InstallationsPage.spec.ts`, `ChooseInstallationLocationDialog.spec.ts`).
Update `plan.md §21`'s status once all substeps are complete.
