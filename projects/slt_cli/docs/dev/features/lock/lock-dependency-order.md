# Task

1. `slt install -f pkg.slt` creates `pkg.lock`.
2. Rename `pkg.lock` to `pkg.lock.01`.
3. `slt install -f pkg.slt` creates `pkg.lock` again.

`pkg.lock` must be identical to `pkg.lock.01`. The whole file must match, not only `[dependency]` order.

It does not matter whether the three steps run on a clean environment (no packages installed) or not (some packages already installed). `pkg.lock` must be identical to `pkg.lock.01` in any case.

The same `pkg.slt` is installed both times. Between the two installs, only the packages installed by the first run may change. The recipe, catalog, and remotes stay the same.

## Design

1. Split saving a recipe and saving a lock:
   1. Keep a private shared writer, `writeRecipeContent`, with the common TOML-rendering code (version, packages loop, `[engine]` repos).
   2. `SaveRecipeFile(fileName, recipe)` accepts recipe filenames with any extension except `.lock` (case-independent). It keeps `[settings]` and keeps packages in `recipe.Packages` order as given: no sort, no `ref` filtering.
   3. `SaveLockFile(fileName, recipe)` accepts `.lock` filenames (case-independent). It does the clean-replace, the package sort below, and omits `[settings]`. It skips the `ref` field when the package installer is `archive` (Conan `ref` values stay) — archive packages are already identified by `id` and `version`, and the archive `ref` is not used when a lock is installed. `writeLockRecipe` calls `SaveLockFile` instead of `SaveRecipeFile`. `SaveLockFile` is internal to `Core`; it is not added to the `CoreAPI` interface in `api.go` and needs no mock.
      1. Keep the existing clean-replace behavior: remove an existing lock file before writing its replacement. Do not change this behavior in this work.
2. `SaveLockFile` sorts `recipe.Packages` with a plain string compare, in this order:
   1. `InstallerType` — every installer, alphabetically. No special case that forces `archive` first.
   2. `Id`
   3. `Version`
   4. `Reference`
   The same order applies to the install flow and to `lock create`.
3. Remove the ordering in `flattenLockCreateDependencies`. `SaveLockFile` sorts `resolution.lockPackages` before the lock file is written, so this function only flattens the dependency map.
   1. Remove the non-archive sort (`Id`, `Version`, `InstallerType`, `Reference`).
   2. Remove the archive-first split above it. It only exists to shape that same list.
   3. `enrichLockPackagesPackageTypes` does not use order. The lock-update dry run orders its own keys in `buildLockUpdateDiff`.
   4. Update `TestFlattenLockCreateDependencies`, which asserts the old order.

## Dev plan

All code is in `projects/slt_core/commands`.

1. Extract `writeRecipeContent(fileName, recipe)` from `SaveRecipeFile` in `common.go`. It creates the file and renders the recipe exactly as given: version, release-stream, `[dependency]`, `[engine]`, and any settings sections the recipe has. It does no extension checks, no sort, and no field filtering.
2. Rewrite `SaveRecipeFile` in `common.go`: return an error for a `.lock` filename, otherwise call `writeRecipeContent`.
3. Add `SaveLockFile(fileName, recipe)` as a method on `*Core` in `lock_recipe.go`. It is not added to `CoreAPI` or the mock.
   1. Return an error for a non-`.lock` filename.
   2. Build a copy of the recipe so the caller's recipe is not changed: clone `Packages`, clear `Reference` on archive packages, sort by `InstallerType`, `Id`, `Version`, `Reference`, and clear `Settings` and `EngineSettings`.
   3. Remove an existing file at `fileName`, then call `writeRecipeContent` with the copy.
4. Change `writeLockRecipe` in `lock_recipe.go` to call `SaveLockFile`.
5. Reduce `flattenLockCreateDependencies` in `lock_create.go` to a flatten of the dependency map: remove the archive-first split and the sort.
6. Update tests:
   1. Add `SaveLockFile` tests: sort order across two installers, archive `ref` dropped, Conan `ref` kept, no settings sections, caller's recipe unchanged, `.slt` filename rejected.
   2. Add `SaveRecipeFile` tests: `.lock` filename rejected, package order and archive `ref` kept as given.
   3. Move tests that write a `.lock` through `SaveRecipeFile` to `SaveLockFile`: `common_test.go` (including `TestReadWriteRecipeFile`) and `lock_update_test.go`. Tests that call through the `CoreAPI` variable have to call `*Core` directly.
   4. Update `TestFlattenLockCreateDependencies` and the lock expectations in `install_test.go` that include an archive `ref` or the old order.
7. Run `go test ./slt_core/commands/...`, then the full suite.
8. Manual check: run the Task steps on a clean environment and on an environment with some packages already installed, and compare `pkg.lock` with `pkg.lock.01` byte for byte (`fc /b pkg.lock pkg.lock.01`).

## Implementation log

1. No code changes yet. The task, design, and dev plan are agreed. Coding has not started.
2. Step 1 done. `writeRecipeContent` in `common.go` creates the file and writes the recipe as given, including settings. It does not check the filename, sort packages, or drop fields. `SaveRecipeFile` still removes an existing `.lock` file and clears settings on a copy before calling it, so current lock output is unchanged.
3. Step 2 done. `SaveRecipeFile` returns an error for a `.lock` filename (case-independent) and otherwise calls `writeRecipeContent`. `writeLockRecipe` still calls `SaveRecipeFile`, so lock writing fails until steps 3 and 4.
4. Step 3 done. `SaveLockFile` in `lock_recipe.go` accepts only a `.lock` filename, sorts a copy by `InstallerType`, `Id`, `Version`, `Reference`, clears archive `ref` and settings on that copy, replaces an existing file, and calls `writeRecipeContent`. It is not on `CoreAPI`. `writeLockRecipe` still calls `SaveRecipeFile`, so lock writing still fails until step 4.
5. Step 4 done. `writeLockRecipe` calls `SaveLockFile`. Install and lock create now write locks through the sort, the archive `ref` skip, and the settings omission.
6. Step 5 done. `flattenLockCreateDependencies` only concatenates the dependency map. The archive-first split and the non-archive sort are gone. `TestFlattenLockCreateDependencies` still expects the old order and will fail until step 6.
7. Step 6 done. Added `TestSaveLockFile` and `TestSaveRecipeFileRejectsLockAndPreservesOrder`. Moved `.lock` writers in `common_test.go` and `lock_update_test.go` to `SaveLockFile`. Updated `TestFlattenLockCreateDependencies` to `ElementsMatch`. Asserted archive `ref` is empty after `generateLockAndConf` writes a lock.

