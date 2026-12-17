# SLT Extensible Command Line

Created by Will Collins, last updated by Egor Baykov on Aug 11, 2026

SLT supports an interface for installed or slconf-referenced tools to provide their own functionality to the SLT CLI entry point. This is based on the adapter pack definition.

**Implementation (code):** `slt_cli/cmd/extensible_cli.go`, `slt_cli/cmd/root.go`, `slt_libs/apack/cli_function.go`  
**Design reference:** [SLT Extensible Command Line (Confluence)](https://confluence.silabs.com/spaces/SS/pages/715577936/SLT+Extensible+Command+Line)

## Usage

SLT exposes each `cli_contribution` as a **top-level** command and defers execution to the referenced apack function.

A flash command is used like:

```text
slt flash <user_specific_commands>
```

Examples:

```text
slt -h                 # lists built-ins and extensions (e.g. "flash  SLT Extension: ...")
slt flash -h           # forwards -h to the underlying tool (via the pass-through function)
slt flash --slt-verbose -h   # same, plus SLT diagnostics on stderr (which apack is used)
slt flash --slconf path/to/cmd.slconf ...
slt flash --ignore-slconf ...
```

This calls the flash-defined apack function with the user-specific commands and any SLT-provided options that the launch function template requests (e.g. `${slt}`, `${slconf}`, `$(python)`).

## Pass-through function is required (by design)

`cli_contribution` only **names** a function and a short description for `slt -h`. The referenced function’s `cmd` is what actually runs.

For a user-facing CLI extension (`slt <cmd> <arbitrary args…>`), the function **must** be a **pass-through** that forwards remaining user arguments with `${...arg}` (or `${array:arg}`):

```json
"cli_flash": {
  "cmd": "$(commander) flash ${...arg}"
},
"cli_contribution": {
  "flash": {
    "function": "cli_flash",
    "description": "Flash a device using Commander"
  }
}
```

### Why this matters

Extension commands use `DisableFlagParsing: true`. SLT does **not** interpret `-h` / `--help` for the extension itself; those tokens are passed through as normal args to the apack function, then into the tool via `${...arg}`.

### Anti-pattern: wiring an API-style function

Do **not** point `cli_contribution` at an internal/API function whose template has **required** named groups, for example:

```json
"flash-bytes": {
  "cmd": "$(commander) --apack flash ( --patch ${start}:${bytes}:${length} ) ( --serialno ${sn} | --ip ${addr} ) ..."
}
```

That pattern fails for `slt flash`, `slt flash -h`, and any call that does not supply those template parameters — `parseFunction` returns `required parameter is missing`. Such functions are fine for Studio/API use; they are **not** suitable as CLI extension entry points.

**Rule of thumb:** if users should type `slt <cmd> …` like the underlying tool’s CLI, the contribution function must use `${...arg}` (see examples below).

## Restricted SLT CLI Commands

SLT has a set of restricted commands that cannot be overridden. These are generally the commands that ship in SLT itself:

- completion
- daemon
- download
- help
- install
- launch
- list
- locate
- settings
- uninstall
- update
- where
- run

Known extension commands should be added here for tracking purposes.

| Command | Tool | Description |
|---|---|---|
| generate | slc_cli | Command for generating SLC projects/workspaces |
| build | sl_build | Command for running a CLI build on a generated project |
| flash | Commander | Calls Commander to flash a binary to some connected hardware |
| debug | sl_debug | Tool to start a debug session on some connected hardware |

## Restricted SLT CLI Options

These SLT options are stripped before args are forwarded to the underlying tool (`prepareSltSpecificArgs`):

| Option | Provided to launch function | Description |
|---|---|---|
| `--slt-verbose` | No | Prints **SLT diagnostics** to stderr (which apack / package is used). **Not** required to see tool output. Cannot be referenced in the launch function. |
| `--slconf <file>` | Yes (`${slconf}` if the cmd template references it) | Defines which `.slconf` file SLT should use when determining the CLI search space. Also available as an optional parameter to apack launch functions. |
| `--ignore-slconf` | No | Disables auto-detection of `.slconf` in the current directory and forces the **global** CLI search space. |

## Output forwarding and `--slt-verbose`

Design intent: seamless pass-through — forward the subtool’s stdout/stderr to the original shell. SLT must not inject its own noise onto stdout by default (tools may emit JSON or other structured output).

| Mode | Behavior |
|---|---|
| Default | Tool stdout/stderr lines are always printed to the console (and logged). |
| `--slt-verbose` | Additionally prints SLT diagnostics to **stderr** (apack path / package id / version). |

`--slt-verbose` is **not** a gate for tool help or tool output. `slt flash -h` must work without it when the contribution uses a pass-through function.

## SLT CLI Search Mechanism

SLT searches for CLI contributions using the same search priority as `slt where`. Note that `slt where` searches packages whereas the SLT CLI searches for CLI contributions; the search-space rules are the same.

In practice:

1. Prefer a `.slconf` in the current directory (or `--slconf <file>`). Contributions come from `tool-path` entries: each path is scanned for an apack definition; any `cli_contribution` entries are registered.
2. Also search globally installed tools marked as "apack" or "tools".
3. `--ignore-slconf` forces the global path only.

*Architecture note: SLT should create a database file for globally installed CLI options as a speed optimization. Today this is backed by `apack_registry.json` under the user’s SLT data directory.*

### Current resolution behavior (as implemented)

| Situation | Behavior |
|---|---|
| Contribution found via `.slconf` | That contribution is used (slconf search space). |
| Multiple packages in **slconf** order contribute the same command name | **First** found wins (order from locate / `tool-path`). |
| Multiple packages in **global** space contribute the same command name | Command is registered as **ambiguous**: running it (or its help) errors and points the user at resolving via `.slconf` (`slt.tool-path`). Ambiguous entries are listed under `slt -h` → “Ambiguous Commands”. |
| Failure while preparing extension commands (registry / locate) | Logged only; `slt` continues without extensions (**soft failure**, by design for now). |

Builtin commands are preferred for dispatch: if `os.Args[1]` is already a registered Cobra builtin, extension loading is skipped (except when `-h` / `--help` is present so `slt -h` can still list extensions).

## Running the SLT CLI Option

SLT calls the CLI function via `RunCliFunc` (standard apack interface) and forwards tool output to the shell.

### Working directory (CWD) rules for extensible CLI

`prepareExecutable` (shared apack launch path) normally sets child `Cwd` to the directory where the executable was found (package/exe dir). That is correct for engines/postinstall, but wrong for many CLI pass-throughs. **`RunCliFunc` overrides CWD** as follows (extensible CLI only; `RunApackFunc` / MCUDT-38382 unchanged):

| Launch executable | Child CWD | Why |
|---|---|---|
| `python` or `java` (`$(python)` / `$(java)`) | **Contributing** apack directory (the package that declared `cli_contribution`, *before* switching to the runtime apack for exe lookup) | Package-relative scripts in the `cmd` template must resolve, e.g. `$(python) hw.py ${...arg}` → `hw.py` lives next to the contributor’s `apack.json` |
| Any other tool (`slc`, `commander`, …) | **Caller / SLT process CWD** (`pe.Cwd = ""` → inherit) | User-relative paths must resolve where `slt` was invoked, e.g. `slt generate blink_kernel_freertos.slcp` |

Important distinctions:

- **`$(python)` / `$(java)` in “SLT CLI Apack Options”** are template tokens that resolve to the managed interpreter/VM path. They are **not** automatically top-level `slt python` / `slt java` commands unless some apack also declares a matching `cli_contribution`.
- Runtime apack switch: for `python`/`java`, SLT still uses the **python/java package** to locate `python.exe` / `java`, but sets CWD to the **contributor** directory (not the python install dir).
- If CWD were always the caller directory, `$(python) hw.py` would look for `hw.py` under the shell CWD and fail when the script only exists in the contributing package.
- If CWD were always the package/exe directory (raw `prepareExecutable`), `slt generate project.slcp` would look for `project.slcp` under the slc-cli install folder and fail.

It is up to the underlying tool/apack to exit correctly or launch/shutdown a daemon as required. SLT does not provide specialized daemon attach logic for extensions.

## SLT CLI Apack Definition

Use `cli_contribution` to declare top-level commands. Each entry needs:

- `function` — name of a function under `function` whose `cmd` is a **pass-through** for CLI use
- `description` — short text shown as `SLT Extension: …` in `slt -h`

### Example of a Commander CLI Definition

```json
{
  "function": {
    "cli_flash": {
      "cmd": "$(commander) flash ${...arg}"
    },
    "cli_postbuild": {
      "cmd": "$(commander) postbuild ${...arg}"
    }
  },
  "cli_contribution": {
    "flash": {
      "function": "cli_flash",
      "description": "Write data to the target hardware flash"
    },
    "post_build": {
      "function": "cli_postbuild",
      "description": "Post Build parser"
    }
  }
}
```

After editing an installed apack JSON, ensure `apack_registry.json` is updated or regenerated so `slt` picks up the change (registry is what extension loading reads).

### Example of a Python CLI Definition

```json
{
  "function": {
    "cli_build": {
      "cmd": "$(python) build.py [ --slconf ${slconf} ] ${...arg}"
    }
  },
  "cli_contribution": {
    "build": {
      "function": "cli_build",
      "description": "Build a project"
    }
  }
}
```

## SLT CLI Apack Options

Launch functions may reference these parameters in the `cmd` template:

| Option | Description |
|---|---|
| `python` | **Template token** `$(python)`: path to the SLT-managed Python **interpreter executable** (not a top-level `slt python` command by itself). Same search priority as CLI search. Used when a contribution runs a script via Python. |
| `java` | **Template token** `$(java)`: path to the SLT-managed Java VM executable. Same search priority. |
| `slt` | Path to the currently running SLT binary (`${slt}` / `--slt` in templates). |
| `slconf` | Path to the `.slconf` SLT used when launching (`${slconf}`). SLT strips `--slconf` from forwarded args, so templates must request it explicitly if the tool needs it. |
| `${...arg}` | Remaining user arguments after SLT-specific options are removed — **required** for pass-through CLI extensions. |

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `slt -h` shows the extension, but `slt <cmd>` / `slt <cmd> -h` fails with `required parameter is missing` | `cli_contribution` points at an API-style function with required template params instead of a `${...arg}` pass-through. |
| Extension missing from `slt -h` | Contribution not in the apack that locate/registry resolves; registry stale; or prepare failed (check SLT log — soft failure). No `cli_contribution` at all (package only provides `executable` / non-CLI `function`s). |
| Ambiguous command error | Multiple global packages contribute the same name — pin preferred package via `slt.tool-path` in an `.slconf` and use `--slconf` / cwd slconf. |
| `can't open file '…\<caller>\script.py'` for `$(python) script.py` | CWD is caller instead of contributing apack dir — regression of python/java contributor-CWD rule. |
| Relative project path resolved under apack install dir (e.g. `…\slc_cli\project.slcp`) | CWD left as package/exe dir for a non-python/java tool — regression of caller-CWD rule for `slc`/`commander`/etc. |

## Open Questions

| # | Topic | Question | Status |
|---|---|---|---|
| 1 | Extensible CLI CWD split | **Option 3 (implemented):** `python`/`java` → contributing apack CWD; other executables → caller CWD. Documented above. | Resolved |
| 2 | Slconf duplicate policy | Older design text said “last `tool-path` entry wins” for duplicate command names under slconf; current code uses **first** found. Confirm which policy is desired and align code/docs. | Open |
| 3 | Global duplicate policy | Older design text said “latest version” for global duplicates; current code registers an **ambiguous** command. Confirm desired UX. | Open |
| 4 | User relative args with python/java | With contributor CWD, user-relative paths in `${...arg}` for `$(python) script.py …` still resolve against the **package** dir, not the shell. If that becomes a real use case, consider resolving script paths to absolute and using caller CWD (hybrid). | Open |
