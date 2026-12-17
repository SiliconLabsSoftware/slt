# SLT installations

This directory is the entry point for the multi-installation feature. It is
shared architecture: the work spans settings, `slt_libs`, Core, engines, CLI,
daemon, and later UI behavior.

## Read the smallest useful document

| If you are changing… | Read first |
|---|---|
| Data ownership, catalog rules, path identity, locks, or failure behavior | [design.md](design.md) |
| The next implementation task or its dependencies | [plan.md](plan.md) |
| Detailed work within a large planned step (including 20.8.1–20.8.6) | its linked file under [steps/](steps/) — for Step 20 see [20-ui-install-settings.md](steps/20-ui-install-settings.md) |
| What has already landed and how it was verified | [implementation_log.md](implementation_log.md) |
| Manual Settings UI checks for Steps 20.1–20.7 | [tests/20-ui-settings-manual.md](tests/20-ui-settings-manual.md) |
| A decision that remains intentionally unresolved | [open_questions.md](open_questions.md) |
| Accepted limitations and deferred fixes | [known_issues.md](known_issues.md) |
| Historical rationale, detailed closed discussions, or pre-split text | [archive/slt_installations_full_history.md](archive/slt_installations_full_history.md) |

The documents in this directory are the active working reference. The archive
preserves the complete pre-reorganization document so no decision history or
detailed implementation record is lost; do not use it as the first document
for a new change.

## Scope boundaries

- `slt_libs/installations` owns catalog/path/filesystem primitives.
- `slt_core` owns installation-operation orchestration and package behavior.
- `slt_cli` owns argument parsing, confirmation, and output only.
- `tools.json` and `sdks.json` are shared external discovery files, not
  installation-owned files.
- Real desktop / Start Menu shortcut create/remove/retarget logic is **out of
  scope** for this feature (plan Step 14). Installations work defines and
  calls `ReconcileInstallationShortcuts`; another developer owns the real
  ShortcutManager body. The stub on this branch is an accepted boundary.
