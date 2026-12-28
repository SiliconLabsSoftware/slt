# Release packaging

`build.py --release` builds the SLT CLI and Conan engine for the current host
operating system, bundles the matching standalone Conan runtime, and writes
archives beneath `projects/target/release/`.

Release builds use Node.js `22.12.0` with npm 10 or newer. Before packaging,
`build.py` ensures that the GUI frontend exists and runs its npm install/build
flow when the generated output is absent. The `node20` target in
`slt_gui/quasar.config.js` describes generated Electron code compatibility,
not the runtime used to execute the frontend toolchain.

## Archive contract

The configured release targets are:

| Host | Architectures |
|------|---------------|
| Linux | `amd64`, `arm64` |
| Windows | `amd64` |
| macOS | `amd64`, `arm64` |

Each target produces:

- `slt-cli_<os>_<arch>.zip`, containing the `slt` executable.
- `conan_engine_<os>_<arch>.zip`, containing the Conan engine, its command
  configuration, the SLT Conan configuration, and the pinned Conan runtime.
- `conan_engine_<os>_<arch>.zip.sha256`, containing the Conan engine archive
  digest. The CLI archive does not currently have a companion checksum.

The base version comes from the `build.verison` property in
`projects/build.properties`. `--build-number <number>` appends `-<number>` to
the embedded version. GitHub Actions uses `github.run_number` for this value.

The build downloads Conan installers from the pinned Conan GitHub release and
verifies each download against the digest in `build.py`. Release binaries are
built with `CGO_ENABLED=0`; ZIP entries for Unix executables retain executable
permissions.

## Maintained-branch pipeline

`.github/workflows/04-Main-Release-Validation.yml` runs for every push to
`main` and `release/**`. It:

1. Tests the Python build contract.
2. Builds SLT and runs the full Go, frontend, and Electron helper test flow,
   producing coverage and JUnit reports.
3. Submits those reports to the configured Sonar projects and waits for both
   quality gates.
4. Runs release packaging only after validation and Sonar succeed.

Validation reports and release archives are retained as GitHub Actions
artifacts for 14 days. The branch workflow does not create a GitHub Release.
Its repository permission is read-only, and the Sonar token is available only
to the analysis step.

Only the Linux release matrix row is active. The Windows and macOS rows are
kept next to it as commented entries so they can be enabled without changing
the job structure. Each row must run on its corresponding host because
`build.py --release` selects targets from the host operating system. Enable a
row by uncommenting its complete matrix entry, then verify its runner's Python
command and resulting `slt-release-<platform>` artifact.

## Local invocation

From the repository root:

```text
python3 build.py --release
python3 build.py --release --build-number 42
```

`--release` is a packaging mode and cannot be combined with `--test` or
`--sonar`. Run build, test, and Sonar validation before invoking it when
reproducing the CI sequence.
