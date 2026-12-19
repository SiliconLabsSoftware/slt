# SLT - Silicon Labs Tool

## Repo structure
- `projects/`: Go workspace, web UI, and Electron application
- `projects/slt_cli`: Command line tool
- `projects/slt_core`: Core business logic
- `projects/slt_libs`: libraries shared across components
- `projects/slt_engines`: installer engines
    - git_engine - git engine
- `projects/wing`: in-repository Go module containing reusable WING utility packages
- `build.py`: repository-level build, test, and release driver

## Developer setup

See [LICENSE.md](LICENSE.md) for the licensing terms and the [source-file header guide](projects/slt_cli/docs/dev/licensing.md) for which files need a notice.

- Install latest go distribution from https://go.dev/dl/
- Clone this repo
- Cd `projects/slt_cli`
- Run `go build` to create an `slt_cli` executable which you can run.
- Alternatively, build from the repository root with `python build.py` or run
  `go build -C ./projects/slt_cli`.
- For VS code make sure the following settings are set:
    - **Files: Auto Save** afterDelay
    - **Editor: Format On Save** on
    - **Go:Format Tool** default

## Testing via `go test`
From the repository root, `python build.py --test` runs the GUI, desktop app,
and every Go module listed in `projects/go.work` and applies the coverage gates. Use
`python build.py --test-go-only` to run only the Go modules and their coverage
gate. To test one directory and its subpackages without those gates, pass --location, 
for example python build.py --test --location slt_core/commands. If a bash-capable shell is available,
`projects/run_test_suite.sh` provides a package-by-package failure summary.
Keep both workspace-based runners up to date when modules are added.
- Go is using per-package testing
- In order to run test manually:
    - for each folder: 
        * slt_libs
        * slt_cli
        * slt_engines\<engine>
        * slt_core
        * wing
    - run the following command in each folder `go test ./...`
    - to get coverage info into your browser - use 2 commands:
        * `go test -coverprofile=c.out`
        * `go tool cover -html="c.out"`
    - run single test, same folder `go test -v -run TestPreparePkgsForRecipe`

## Conan upgrade regression tests

The smoke tests run the built `conan_engine` against a candidate Conan version
and a real package on `silabs-conan-production`. See the [test README](tests/README.md)
for setup and commands.

## Sanity testing via CLI
- setup SLT (manual step for now, test engines are used; contact me (Egor) for details)
- cd "slt_cli" folder
- `go build -o slt.exe` (windows)
- remove `~/.silabs/slt`
- make sure no errors for the following commands:
	- `slt manifest`
    - verify slc_cli packageType is "tools"
    - verify sdm-service packageType is "apack"
	- `slt list`
	- `slt install sdm`
  - copy `slt\slt_cli\docs\metadata\toolchain.slt` to some folder
  - `slt install -f <path to toolchain.slt>` 
  - verify toolchain.lock and toolchain.confl created and their content is similar to `toolchain.slt\toolchain.lock` and `slt\slt_cli\docs\metadata\toolchain.confl`
  - `slt locate`
  - `slt install aox_analyzer`
  - `slt launch aox_analyzer`

## Sanity testing via SLT UI
- remove "~/.silabs/slt"
- cd "projects/slt_gui" folder
- run `npm ci` 
- run `quasar build`
- cd "projects/slt_cli" folder
- run `go build -o slt.exe` (windows)
- run `slt daemon --start --open` - SLT UI will be opened in the system default browser
- complete "Full Installation" option
- installation shall be successful
- to stop daemon run `slt daemon --stop`

## Web Server debug via VS code
- use the following VS code config:
```
    {
      "name": "Web Server",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": ".\\slt_web_server\\main.go",
      "env": {},
      "showLog": true,
      "args": [
        "start",
        "open"
      ],
    },
```
- launch debug in VS code
- open browser to <http://localhost:3000/>

## Installing cli locally

If you want to locally "install" `slt` as it is in your development environment, just run `go install`. This will put `slt` as built from a current source code into the per-user global go executable path, usually `~/go/bin/slt` or something like that.

You can then simply run it from shell whenever you want.

## Unit tests: Mocks generation commands

The version of `mockgen` being used is 1.6.0.

`go install github.com/golang/mock/mockgen@v1.6.0`

Make sure either `GOPATH/bin` (if set) or your `~/go/bin` folder (default when not set) is part of your `PATH`. Use `mockgen -version` to verify after installation. Replace slashies used in these examples with slashes specific to your shell.

These commands should be read as 'for the given package containing the `api.go` file, enter that folder and execute the `mockgen` command with the following arguments'. As a sanity check, make sure that the folder name matches with the destination (for instance, `core` folder's `api.go` applies to `core_api_mock.go`, and not `engines_api_mock.go`). It is suggested you use `git diff` on the mock file and confirm that _only_ the expected changes you made in the api are there. If not, you may be using a different version of `mockgen` or even accidentally overwrote the mock file with a mock for a different api!

- util: cd `slt_libs\util`, run `mockgen -source=api.go -destination=..\mocks\util\util_mock.go`
- assets: cd `slt_libs\assets`, run `mockgen -source=api.go -destination=..\mocks\assets\assets_mock.go`
- apack: cd `slt_libs\apack`, run `mockgen -source=api.go -destination=..\mocks\apack\apack_mock.go`
- CmdAPI: cd `slt_libs\apack`, run `mockgen -source=cmd_util.go -destination=..\mocks\apack\cmd_util_mock.go`
- core: cd `slt_core\commands`, run `mockgen -source=api.go -destination=..\..\slt_libs\mocks\core\core_api_mock.go`
- engines: cd `slt_engines\engines_api`, run `mockgen -source=api.go -destination=..\..\slt_libs\mocks\engine\engines_api_mock.go`
