# Test Libraries

This package contains functions common to writing unit tests in any package in SLT. These functions have absolutely no dependencies on any other `slt` package, and so can be imported in any test file. However, they may still depend on the dependencies of SLT (especially since they may need to mock functions within them)

Normally, test functions are never 'public' outside of their package. This gets around that by defining functions that aren't considered 'tests' and thus can be used freely. However, **do not use these functions in non-test code**. The whole point of this package is to help with a general testing library. If they are only ever imported in test code, then this package technically won't be compiled with the final `slt` binary.

## Fixture sandbox (`sandbox.go`)

All Go test disk I/O should go under `<repo>/target/test_data/`:

| Helper | Purpose |
|--------|---------|
| `RunTests(m)` | Clean the package test dir, set `HOME`/`TMPDIR` under it, run tests. Use from `TestMain`. |
| `BeginPackageTests()` | Same clean+env setup without running tests — for custom `TestMain` bodies. |
| `TempDir(t)` | Fresh empty dir under the package test dir (prefer over `t.TempDir`). Cleaned when the test ends. |
| `SharedDir(name)` | Named suite-level dir under the package test dir; not cleaned per-test (use for `Setup_Tests` fixtures). |
| `FakeHome(t)` | Fresh empty home dir + sets `HOME`/`USERPROFILE` for the test. |
| `SeedSilabsLayout(t, home)` | Creates `.silabs/logs/slt`, `.silabs/slt/...`, `Desktop` under a fake home. |
| `CreateTestFile(t, path, content)` | Write a UTF-8 file (path should be under the package test dir). |
| `PackageTestDir()` / `TestDataRoot()` / `RepoRoot()` | Path helpers. |

Layout: `target/test_data/packages/<rel-path-from-repo>/` with `tmp/`, `home/`, and per-test subdirs.

# Tests

Yes, the test library has tests that test the test library. It's a testing library and your test depends on our test testing correctly and we have to test the test is testing properly so yes there are tests that test that what we expect the test function to test is tested. That was a fun paragraph to write.

Translating into something less like my cerebellum slobbering, these functions assist other tests throughout SLT, so we need them to be tested themselves so they can be relied upon.
