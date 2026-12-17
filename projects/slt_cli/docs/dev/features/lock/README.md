# SLT lockfiles

This directory is the entry point for the lockfile feature. A recipe (`.slt`) drives its sibling lock (`.lock`). The work spans `slt lock create` / `slt lock update`, recipe install when a sibling lock is present, and lock validation.

## Current status

Lock create, lock update, and most use cases in [lock-dev.md](lock-dev.md) are complete. Sibling-lock install (`installRecipeWithSiblingLockV2`) is the active path: a sibling lock of schema version 2 or newer is used for resolve and install and is not rewritten. Step 7 of that rework is deferred. The older skip-re-resolution path is unused.

## Read the smallest useful document

| If you are changing… | Read first |
|---|---|
| Lockfile use cases, recipe-to-lock rules, or `slt lock create` / `slt lock update` | [lock-dev.md](lock-dev.md) |
| `slt install -f` when a sibling `.lock` is present | [lock-install-flow.md](lock-install-flow.md) |
| How lock validation matches SLT version shapes, including prerelease | [lock_validate_slt_version_support.md](lock_validate_slt_version_support.md) |

`lock-dev.md` is the overall plan. Do not start there for a sibling-lock install change; use `lock-install-flow.md`.

## Scope boundaries

- `slt_cli` parses `slt lock` flags and writes output.
- `slt_core/commands` owns lock create, lock update, recipe install routing, and lock validation.
- Archive and Conan engines resolve the packages the lock records. Archive package URLs come from the lock manifest. Conan refs for a sibling-lock install are passed with `--deps`.
