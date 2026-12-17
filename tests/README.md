# Conan upgrade smoke tests

These tests run the built `conan_engine` against a candidate Conan executable
and the real `ninja/1.12.1@silabs` package on `silabs-conan-production`. They
check profile and remote setup, remote listing, install, offline dependency
resolution and SLConf generation, local listing, and uninstall. The production
remote is read-only; each run uses a disposable home and Conan cache.

## Run

On a machine with access to the production remote, build the engine and run with
[uv](https://docs.astral.sh/uv/getting-started/installation/) from the repo root:

```sh
(cd projects && mkdir -p target/bin && go build -o target/bin/conan_engine ./slt_engines/conan_engine)
SLT_TEST_CONAN=conan SLT_TEST_CONAN_VERSION=2.35.0 \
  uv run --project tests --locked --with conan==2.35.0 python -m pytest tests/conan
```

To test an unpacked standalone runtime, set `SLT_TEST_CONAN` to its absolute
`conan` path and omit `--with conan==2.35.0`. Without `SLT_TEST_CONAN`, the
suite skips rather than contacting production.

For an upgrade branch, update `CONAN_VERSION` in `build.py`, then manually run
[06-Conan-Compatibility](../.github/workflows/06-Conan-Compatibility.yml) on that
branch. It tests the pinned PyPI version on the Linux x64 `silabs-internal`
runner and uploads JUnit results and available engine logs on test failure.
