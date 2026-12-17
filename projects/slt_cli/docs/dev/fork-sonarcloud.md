# Public fork SonarCloud analysis

Fork pull requests use two workflows so untrusted build commands never receive
the SonarCloud token.

`02-Fork-PR-Validation.yml` runs the exact fork head on an ephemeral
GitHub-hosted runner with read-only contents permission and no secrets. It
checks out the base repository's `refs/pull/<number>/head` ref and verifies its
SHA against the pull-request event before running any fork-owned code. It then
builds and tests Go, the GUI, and the desktop app and uploads a fixed report
inventory with hashes and pull-request identity metadata.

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

The trusted scanner attempts both the Go and frontend analyses and waits for
both quality gates. A failed Go analysis or gate does not prevent the frontend
gate from being evaluated. After both attempts finish, the command fails if
either project failed.

Before PR analysis is enabled, manually dispatch the trusted main bootstrap
job once and verify that both SonarCloud projects have a successful `main`
analysis. Frontend dependencies and their lockfile must remain resolvable from
the public npm registry so fork validation never needs private credentials.
