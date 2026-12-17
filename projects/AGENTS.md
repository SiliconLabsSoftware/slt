# [AGENTS.md](http://AGENTS.md)

Guidance for AI agents and contributors working in **slt** — the Silicon Labs Tool (SLT) package manager.

## What this repo is

SLT installs, manages, and launches Silicon Labs SDKs, tools, and related packages. The user-facing binary is `slt`. The repository's code workspace is rooted at `projects/`; this file and the single [Go workspace](go.work) live there. The repository also contains a Quasar/Vue web UI and an optional Electron desktop shell.

## Critical fixes

Read [fixes.md](slt_cli/docs/dev/fixes.md) before changing install, `local.json`, or manifest refresh handling. Each row is an invariant that must keep holding. The linked note has the repro, the cause, and the required behavior.

## Features

Read [features.md](slt_cli/docs/dev/features.md) before changing a behavior area listed there. Each row links to the entry note for that area.

## Repository layout

| Path              | Purpose                                                                                    |
| ----------------- | ------------------------------------------------------------------------------------------ |
| `slt_cli/`        | **Cobra CLI entry point and command definitions.** Start here for new CLI commands.        |
| `slt_core/`       | Core business logic: package install/list/lock/launch, auth, metadata models.              |
| `slt_libs/`       | Shared libraries used across components (`apack`, `assets`, `settings`, `util`, `logger`). |
| `slt_engines/`    | Installer engines (`slt_engine`, `git_engine`, `conan_engine`) and their manager/API.      |
| `slt_web_server/` | Local HTTP daemon and REST/WebSocket API backing the GUI.                                  |
| `slt_gui/`        | Quasar (Vue) web UI.                                                                       |
| `slt_app/`        | Electron desktop wrapper around the GUI + CLI.                                             |
| `wing/`           | In-repository Go module (`slt/wing`) — reusable Go utilities (`w_*` packages).             |
| `slt_test_lib/`   | Shared test helpers (import only from `*_test.go` files).                                  |

### Layering

```
slt_cli/cmd          →  Cobra flags, parsing, output
slt_core/commands    →  business logic (CoreAPI)
slt_core/metadata    →  recipes, manifests, locks, apacks (no imports from other SLT modules)
slt_engines/*        →  engine-specific install/download behavior
slt_libs/*           →  cross-cutting utilities
slt_web_server/*     →  HTTP layer used by the GUI daemon
```

Keep CLI files thin: parse arguments in `slt_cli/cmd`, implement behavior in `slt_core/commands`.

## Adding a new CLI command

**All Cobra commands live in** `slt_cli/cmd/`**.** Do not add command definitions elsewhere.

### Steps

1. **Create** `slt_cli/cmd/<command>.go` following the existing pattern:
   - Define a `var <name>Cmd = &cobra.Command{...}` with `Use`, `Short`, `Long`, and `Run`.
   - Register flags and attach the command in `init()` via `rootCmd.AddCommand(...)` (or a parent subcommand, e.g. `lockCmd.AddCommand(...)`).
2. **Implement logic in** `slt_core/commands/` — add or extend a method on `CoreAPI` (`slt_core/commands/api.go`) and its implementation. The CLI `Run` function should build a `commands.Args` map and call `coreAPI.<Method>(argsMap)`.
3. **Add tests** in both packages: `slt_cli/cmd/<command>_test.go` for CLI behavior and `slt_core/commands/<feature>_test.go` for core logic.
4. **Update mocks** if you changed an `api.go` interface — run `./regenerate_mocks.sh` from the `projects/` workspace root (requires `mockgen` v1.6.0).

### Example pattern

Existing commands such as `list`, `install`, and `launch` show the convention:

- Flags and `cobra.Command` definition in `slt_cli/cmd/<name>.go`
- `commands.Args` populated in the `Run` handler
- `coreAPI.<Method>(argsMap)` called for the actual work
- Shared flags like `--json` (`argJsonOutput`) and `--file` (`argFileName`) are declared in `root.go` or per-command as needed

### Subcommands and special cases

- **Nested commands**: e.g. `slt lock create` uses `lockCmd` as parent (`lock.go`, `lock_create.go`, `lock_update.go`).
- **Auth subcommands**: `auth.go` registers `auth login`, `auth logout`, `auth status`.
- **Extensible CLI (apack)**: third-party tool commands are loaded dynamically in `extensible_cli.go` from installed apacks — only add built-in commands as new files under `slt_cli/cmd/`.
- **MCP server**: `slt mcp` is defined in `mcp.go`; protocol implementation is in `slt_cli/mcp/`.
- **Daemon / GUI**: `daemon.go` starts the local web server (`slt_web_server/daemon`).

### Existing built-in commands (reference)

`install`, `uninstall`, `list`, `locate`, `launch`, `manifest`, `download`, `update`, `editable` (with `add` / `remove`), `lock` (with `create` / `update`), `auth`, `settings`, `daemon`, `running`, `log`, `log-export`, `apack`, `where`, `mcp`, and installer hooks (`preuninstall`, `postinstall`).

## Other modules — when to touch them

| Change | Where |
|--------|-------|
| Recipe/manifest/lock data models | `slt_core/metadata/` (must not import other SLT modules) |
| Install engine behavior | `slt_engines/<engine>/` |
| Shared helpers, settings, apack parsing | `slt_libs/` |
| GUI-facing HTTP API | `slt_web_server/api/`, `slt_web_server/service/` |
| Frontend pages and stores | `slt_gui/src/` |
| Desktop packaging | `slt_app/` |
| Low-level OS/network/pcap utilities | `wing/w_*` (coordinate with `@@SltDevs`) |

## Build and run

Prerequisites: Go 1.25+ (see `go.work`).

```bash
go build -C ./slt_cli          # produces slt_cli binary
go install ./slt_cli           # installs as ~/go/bin/slt
```

GUI development: see `slt_gui/README.md` (`quasar dev`). Full desktop flow: build GUI, build CLI, run `slt daemon --start --open`.

## Testing

Run all Go tests from the repository root (the directory that contains `build.py`):

```bash
python3 build.py --test
```
For Go-only iteration without GUI or desktop-app installation:
```bash
python3 build.py --test-go-only
```

When the work is based on a branch or commit other than the default branch, including a feature branch or `production/rel`, pass that ref. Use the pull-request base when there is one; otherwise the branch this work was cut from. Do not pass `master`.

```bash
python3 build.py --test --coverage-base production/rel
```



A local run fails when filtered statement coverage is not over 90%. It also fails when coverage of the changed non-excluded Go lines is not over 90%, unless fewer than 10 such lines changed. The diff is the working tree, including uncommitted changes, compared with the merge-base of `HEAD` and `--coverage-base`. When that flag is omitted, the remote is the one configured for the local `main` branch (`branch.main.remote`), then that remote's `HEAD`, then `<remote>/main`. That is the real upstream when `origin` is a fork. `*_test.go`, `*_mock.go`, vendor, and other `sonar.exclusions` do not count. `--go-junit-bin` applies neither check.

For one directory under `projects/` while iterating, run:
```bash
python3 build.py --test --location slt_core/commands
```

That tests the directory and its subpackages, writes a coverage profile, and does not apply the coverage gates. Do not run `go test` directly. A localized run does not replace `python3 build.py --test` before a Go change is done. Keep `build.py --test` updated when adding new Go modules to the workspace.



Or run `go test ./...` per module inside `slt_libs`, `slt_cli`, `slt_core`, and
each `slt_engines/*` module. Keep both build.py test modes updated when adding
new Go modules to the workspace. Localized tests do not replace
`python3 build.py --test` before a Go change is done.



For one directory under `projects/` while iterating, run:

```
python3 build.py --test --location slt_core/commands
```

That tests the directory and its subpackages, writes a coverage profile, and does not apply the coverage gates. Do not run `go test` directly. A localized run does not replace `python3 build.py --test` before a Go change is done. Keep `build.py --test` updated when adding new Go modules to the workspace.


### Test fixtures

- All Go test fixtures live under `<repo>/target/test_data/` (gitignored via `/target/`).
- Packages that create files or resolve user-home paths must use `TestMain` → `slttestlib.RunTests` (or `slttestlib.BeginPackageTests` at the start of a custom `TestMain`). That cleans `target/test_data/packages/<pkg>/` at the beginning of the package test run.
- Prefer `slttestlib.TempDir(t)`, `slttestlib.FakeHome(t)`, and `slttestlib.CreateTestFile` for disk fixtures.
- For suite-level setup fixtures that must outlive the setup test, use `slttestlib.SharedDir(name)` instead of `TempDir`.
- **Do not** write test data to: the real user home (`os.UserHomeDir`, `~/.silabs`, `~/slt-test`), OS temp as the fixture root (`t.TempDir`, `os.TempDir`, `os.MkdirTemp("", ...)`), process CWD (`os.Create("foo")`), or in-repo trees such as `slt_libs/mocks/` as writable scratch.
- **Do not** use live network for unit tests when a local/`httptest` fixture works.
- Run Go tests with `python3 build.py --test`. Use `--location <dir>` for one directory under `projects/`. Do not run `go test` directly. Package `RunTests` still cleans that package's fixture directory at the start of the package.
- Run python build.py --test` or build.py --test-go-only' as needed



GUI unit tests live under `slt_gui/test/vitest/`.

Sanity CLI scenarios and sample metadata are documented in [README.md](README.md) and under `slt_cli/docs/`.

## Conventions

- **Go modules**: import paths use the `slt/...` prefix (e.g. `slt/slt_core/commands`).
- **Interfaces**: packages expose an `api.go` with interfaces; mocks are generated into `slt_libs/mocks/`.
- **Copyright header**: `//Package <name> implementation` with Silicon Labs copyright on new Go files in `slt_cli`.
- **CODEOWNERS**: `slt_cli`, `slt_core`, `slt_libs`, and `slt_engines` → `@@CoreDevs`; UI paths → `@@UIDevs`. See [CODEOWNERS](CODEOWNERS).

## Key files

| File | Role |
|------|------|
| `slt_cli/main.go` | Binary entry point; sets up logging, calls `cmd.Execute()` |
| `slt_cli/cmd/root.go` | Root `slt` command, shared globals, API initialization |
| `slt_core/commands/api.go` | `CoreAPI` interface — contract between CLI and core |
| `go.work` | Workspace module list |
| `regenerate_mocks.sh` | Regenerate all `mockgen` mocks |
| `Jenkinsfile` | CI pipeline |
