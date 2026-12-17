# Repeat install keeps archive subpackages

A package SLT already recorded in `local.json` must be reused as that row. A later install must not replace it with a thinner record. `subpackages`, `label`, `downloadFile`, and `subPackage` have to survive.

`slt locate <id>` prints `Subpackages:` only when that list is still on the row. `slt uninstall` of the parent removes those subpackages only when the list is still there.

## Symptom

`slt install slc-cli` on a clean machine writes `slc-cli` with its `java21` subpackage. A later install of the same package, or a later `slt install -f aiml.slt` after `aiml.lock` exists, rewrites the row without `subpackages`. The installed files are still on disk.

The same rewrite strips `label` and `downloadFile` from other archive rows that the install touches, such as `commander`, `python`, and `java21`.

## Cause

`mergeInstalledLocalPackages` replaces the existing `local.json` row with whatever the install returns. Two paths return a row that does not carry `subpackages`.

1. **Path is empty.** `findInstalledPackage` in `slt_core/commands/install.go` loads `tools.json` through `readToolsPackagesForArchiveInstall` and searches it first. A tools row only has id, version, type, and path. `slc-cli` is a tools package, so that thin row wins and is written back over `local.json`. `tools.json` is a projection of `local.json` plus entries SLT did not install. Install must treat only `local.json` as the record of an SLT install.

2. **Path is already set.** `UpdateDependenciesWithLocalPkgs` in `slt_libs/util/metadata.go` matches a dependency reference to a `local.json` reference and copies the install path onto the dependency. `doInstall` then calls `archiveInstalledPkgFromDependency`, which builds a new package from id, version, path, reference, and download file. The full `dep.LocalPackage`, including `subpackages`, is dropped.

The second path shows up one install later than the first. The empty-path reuse fills `ref` on the saved row. The next install matches that `ref`, sets `Path`, and takes the thin-copy path. A repeated `slt install -f aiml.slt` does this on the third run: the second run still has an empty path and keeps `subpackages`; the third run has a path and drops them.

## Required behavior

- `findInstalledPackage` searches `localPkgs` only. Do not read or write `tools.json` from that lookup. `readToolsPackagesForArchiveInstall` goes away. A package that exists only in `tools.json` is not already installed.
- When `dep.LocalPackage` is set, `archiveInstalledPkgFromDependency` starts from that row and only overlays id, version, installer, path, and reference from the dependency.
- `slt locate` still prefers `tools.json`. That command is separate from install reuse.

## Tests

- `TestDoInstall_KeepsLocalSubpackages` in `slt_core/commands/install_test.go`: a second install of `slc-cli` keeps `java21` in the install result and in the saved `local.json` snapshot.
- `TestArchiveInstalledPkgFromDependency_KeepsLocalMetadata`: a dependency that already has a path and a `LocalPackage` keeps `subpackages`.
- Sanity step 2.9 in `slt_cli/docs/sanity/test_slt.sh`: `slt install slc-cli`, install it again, then `slt locate slc-cli` must print `Subpackages:`.

## Recovery

Uninstalling only the parent does not restore the link. The subpackage stays installed, and the next install of the parent sees it as already present and writes the parent again with no `subpackages` list.

If a backup such as `local.json.01` still has the full rows and no later install added packages worth keeping, replace `local.json` with that backup. Otherwise uninstall the parent and each former subpackage, then install the parent once:

```text
slt uninstall slc-cli
slt uninstall java21
slt install slc-cli
```

Do that with a build that follows this note. Another install from the old behavior strips the file again.
