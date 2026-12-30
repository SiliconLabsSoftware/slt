# Public fork SonarCloud analysis

Fork pull requests use two workflows so untrusted build commands never receive
the SonarCloud token.

`02-Fork-PR-Validation.yml` runs the exact fork head on an ephemeral
GitHub-hosted runner per OS with read-only contents permission and no secrets. It
checks out the base repository's `refs/pull/<number>/head` ref and verifies its
SHA against the pull-request event before running any fork-owned code. Linux
tests Go, the GUI, and the desktop app; Windows and macOS build the embedded GUI
but run only the Go suite. Each runner uploads `slt-fork-validation-<os>`,
using `linux`, `windows`, or `darwin` as the OS identifier.
Run Windows tests in the runner's default shell. Git Bash can select GNU `tar`,
which interprets Windows drive letters in archive paths as remote hosts.
The report-generation steps in workflows 02 and 04 set
`PYTHONIOENCODING=utf-8` so Python can echo Unicode Go test output to the
redirected CI log without aborting report generation on Windows.

The report collection job keeps the Linux reports at the root of
`slt-fork-validation`, including `frontend/` and `app/`. Windows and macOS each
contribute `coverage.out` and `go-test.json` under `windows/` and `darwin/`.
The version 2 manifest hashes that fixed inventory and records the PR identity.
Missing or empty reports from any OS prevent collection. Release packaging
starts only after successful collection and uploads `slt-release-linux`,
`slt-release-windows`, and `slt-release-macos`.

The optional `release-app` matrix takes the matching CLI executable from
those same-run artifacts, without rebuilding Go or the web GUI. It archives
Electron installers for Linux x64 and arm64, Windows x64, and macOS x64 and
arm64 as `slt-app-<os>-<arch>-unsigned`. These fork PR builds are **unsigned**,
are not notarized, and are not published as official releases. A failed
desktop packaging job is visible in Actions but does not invalidate the
original CLI or report artifacts or block the fork Sonar workflow. Sonar
still waits for workflow 02 to finish and requires validation, report
collection, and CLI release packaging to succeed. Its coverage inputs are
unchanged.

`05-Fork-PR-Sonar.yml` runs trusted default-branch control code on a separate
ephemeral runner. It downloads the artifact from the exact originating run,
checks every hash and identity field against the GitHub API, and only then
checks out the base repository's `refs/pull/<number>/head` ref. It verifies
that checkout against the API-validated fork SHA. The checkout requires the
explicit `allow-unsafe-pr-checkout` acknowledgement, but no fork-owned command
or downloaded executable may run in this workflow.

The scanner reads fork source and validated reports using trusted settings.
`SONAR_TOKEN` is exposed only to the analysis step. The workflow maps these
repository settings:

- `SONAR_URL` to `SONAR_HOST_URL`
- `SONAR_ORGANIZATION`
- `SONAR_GO_PROJECT_KEY`
- `SONAR_GUI_PROJECT_KEY`

One `SONAR_TOKEN` may analyze both monorepo projects when its owner has Execute
Analysis permission on both. Project-scoped tokens require separate secrets.

The trusted scanner passes all three OS report roots to one Go analysis and uses
Linux frontend coverage for a separate GUI analysis. SonarCloud shows one
result per project, not one result per OS; the original OS-specific reports
remain downloadable in GitHub Actions. The scanner attempts both analyses and
waits for both quality gates, even if the Go analysis or gate fails.

`04-Main-Release-Validation.yml` follows the same test and scanner split for
maintained branches. It uploads `slt-branch-validation-<os>` for each OS and
attempts diagnostic uploads even when a test fails. Its branch analysis needs
all three validation jobs to succeed. Its three release jobs wait for both
Sonar quality gates.

Before PR analysis is enabled, manually dispatch the trusted main bootstrap
job once and verify that both SonarCloud projects have a successful `main`
analysis. Frontend dependencies and their lockfile must remain resolvable from
the public npm registry so fork validation never needs private credentials.
Because the consumer runs from the default branch, confirm that it has the
version 2 validator before checking the new end-to-end fork flow. Use a new run
from a PR that includes the matrix producer; an older Linux-only artifact is
not accepted by the version 2 validator.
