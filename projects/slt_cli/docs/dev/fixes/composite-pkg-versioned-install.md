# A group package stays versioned when its subpackages are already installed

`slt install slc-cli` must install into the versioned folder (`archive/slc-cli-v<version>/...`) whether its dependencies are installed in the same run or were already installed.

## Symptom

`slt install slc-cli` sometimes wrote the package into the non-versioned folder `archive/slc-cli/slc_cli`. `local.json` then carried `forceClean: true` for the row. The same command with the dependencies installed in the same run used `archive/slc-cli-v<version>/slc_cli`.

## Cause

`doInstallCompositePkgs` in `slt_engines/slt_engine/slt_engine_install.go` starts with `forceClean := true` for each group package. It sets `forceClean = false` only for a dependency installed in this run that is a subpackage and was not installed with `ForceClean`. A dependency that is already in `local.json` took the `continue` branch and never changed `forceClean`. When every dependency was already installed, `wPkg.ForceClean` was set to `true`, and Wing sent the package through `installPkgSingleVersion`, which uses the non-versioned folder.

## Required behavior

- A dependency that is already in `local.json` follows the same rule as one installed in this run. If the manifest marks it `subPackage` and its `local.json` row is not `ForceClean`, the group package stays versioned.
- `local.json` rows do not record `subPackage`, so the flag comes from the manifest entry for that dependency.
- A dependency that is not a subpackage, is `ForceClean`, or is not found in the manifest leaves `forceClean` at `true`.

## Tests

- `TestDoInstallCompositePkgs_InstalledSubpackageKeepsCompositeVersioned` in `slt_engines/slt_engine/slt_engine_install_test.go` covers the four cases above.
