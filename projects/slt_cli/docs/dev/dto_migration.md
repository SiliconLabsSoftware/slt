# Engine request DTO — design notes

General rule: update this document as design decisions are made and implementation phases land.

## Status

**Design / discussion baseline** — not an implementation plan with committed milestones yet.

Use this document as the starting point for future work on:

- Decoupling SLT Core and `apack_engine` from Conan-specific CLI details
- Adding **Git engine** (and other engines) without growing the SLT `--ref` string format indefinitely
- Moving Core ↔ engine subprocess communication toward a **structured JSON request file**

Related in-flight work (separate doc): [release-stream-dev.md](release-stream-dev.md).

---

## 1. Motivation

### Why revisit engine IPC now?

1. **Git engine is coming** — `slt_engines/git_engine/` already exists as a minimal stub (`install --url --path`). It does not share the same dependency-resolution path as Conan today.
2. **SLT ref strings are accumulating flags** — e.g. `aiml/>=3.0.1|prerelease|force|escape|tool-requires`. Each new cross-cutting option pressures the pipe-delimited ref format and every parser (`MakeRef`, `MakeReсipeFromRef`, `ParseConanRefs`, apack templates).
3. **Conan coupling in the middle layer** — `apack_engine` and `conan_engine.json` encode Conan concepts (`ref`, `relstream`, remotes, compiler settings) even when Core already has generic in-memory types (`EngineParams`, `RecipePackage`).
4. **`dependencies` CLI surface is large** — see `conan_engine/cmd/dependencies.go` `init()` and the `dependencies` entry in `conan_engine.json`: many placeholders map to many cobra flags.

### Idea under consideration

On the Core / `apack_engine` side: **serialize all inputs for one engine invocation into one JSON file**.

On the engine side: **deserialize from `--request-file`** instead of (or in addition to) many CLI flags.

This is viable and aligns with patterns already in the repo — but it should be done as a **hybrid migration**, not a big-bang replacement of every flag and every engine command at once.

---

## 2. Terminology

### DTO (Data Transfer Object)

A **DTO** is a plain struct or JSON object whose job is to **carry data across a boundary**, not to implement business logic.

In this context, the boundary is:

```text
Core / EngineManager  →  engine subprocess (conan_engine, git_engine, …)
```

### Shared request DTO

A **shared request DTO** is one agreed-on structure that **every engine can use** for a given operation (e.g. `dependencies`, `install`), even though each engine only reads the fields it understands.

| | User `Recipe` (`pkg.slt`) | Shared request DTO |
|--|---------------------------|-------------------|
| Purpose | User-authored config on disk | Inputs for **one** engine invocation |
| Format | TOML | JSON (over subprocess boundary) |
| Audience | Humans, SLT Core persistence | Engine executables |
| Conan-specific fields | Mixed with generic package rows | Conan engine reads them; Git ignores them |

**Do not** put request serialization on `metadata.Recipe` — recipe persistence and engine IPC are different layers.

---

## 3. Current architecture (three layers)

```text
┌─────────────────────────────────────────────────────────────┐
│ Layer 1: Core ↔ EngineManager (in-process)                  │
│   engines_api.EngineParams { RecipePkgs, Manifest, … }      │
│   Already fairly generic                                    │
└──────────────────────────────┬──────────────────────────────┘
                               │
┌──────────────────────────────▼──────────────────────────────┐
│ Layer 2: EngineManager ↔ engine exe (subprocess)            │
│   metadata.ApackArgsMap → apack.json templates → CLI flags  │
│   Conan-heavy today (ref, remotes, relstream, …)            │
└──────────────────────────────┬──────────────────────────────┘
                               │
┌──────────────────────────────▼──────────────────────────────┐
│ Layer 3: Engine exe internals                               │
│   cobra flags → ParseConanRefs / git clone / archive logic  │
└─────────────────────────────────────────────────────────────┘
```

### Where Conan coupling lives today

| Location | Examples |
|----------|----------|
| `slt_engines/engines_manager/apack_engine.go` | `CreateEngineReference`, `removeReleaseStream`, `ref` vs `id` branching by `metadata.ConanEngine` |
| `slt_engines/conan_engine/conan_engine.json` | Long `dependencies` / `install` cmd templates with many `${…}` placeholders |
| `slt_engines/conan_engine/cmd/dependencies.go` | Many cobra flags in `init()` |
| `slt_libs/engine_data/reference_manager.go` | SLT ref → Conan ref conversion |

Layer 1 (`EngineParams`) is the right **semantic** home for generic data. Layers 2–3 are where a **request DTO + JSON file** helps most.

### Existing precedent: file-based JSON IPC

Lock-install already passes structured Conan refs via a file:

- **Type:** `engine_data.ConanDeps` (`ref`, optional `child`) in `slt_libs/engine_data/conan_data.go`
- **File name:** `deps.json` (`DEPS_JSON_FILENAME`)
- **CLI:** `--deps ${deps}` in `conan_engine.json` `dependencies` template

That proves the subprocess pattern: **Core writes JSON → path passed through apack → engine reads file**.

---

## 4. What a shared request DTO solves — and what it does not

### Fixes well

- Stops growing `|flag|flag|…` on SLT ref strings for every cross-cutting option
- One versioned schema for packages + options (`escape`, release-stream, remotes, settings, …)
- Git (and future engines) can share the **envelope** with engine-specific fields
- Easier to evolve than adding a new cobra flag + apack placeholder for every feature

### Does not fix by itself

- **`apack_engine` still needs engine-specific adapters** — turning `RecipePackage` into Conan refs vs Git URL/ref/commit is not automatic
- **Conan still needs Conan concepts internally** — JSON replaces CLI sprawl, not `ConanPkgRef` / recipe generation
- **Operational details** — temp file lifecycle, cleanup, logging path for support/debug
- **Migration cost** — apack templates, tests, backward compatibility for manual `conan_engine` CLI use

**JSON is a boundary improvement; generic EngineManager logic is a separate refactor.**

---

## 5. Recommendation: hybrid, not “replace everything”

### Principle

Introduce a **structured request file** for the **payload** (packages, options, recipe-level context). Keep **thin CLI flags** for UX, debugging, and gradual migration where they still add value (progress, pretty-print, output path).

Do **not** attempt to replace every engine command and every flag in one change.

### 5.1 Define a dedicated request type (not `Recipe`)

Preferred location (TBD in implementation):

- **`slt_engines/engines_api/`** — if this is the cross-engine contract next to `EngineParams` and `EngineAPI`
- **`slt_libs/engine_data/`** — if shared helpers and file I/O live alongside `ConanDeps`

Conceptual shape (names illustrative):

```go
type DependenciesRequest struct {
    SchemaVersion       int
    RecipeReleaseStream string
    Packages            []metadata.RecipePackage // or slimmer PackageInput DTO
    Options             enginesapi.EngineOptions
    EngineExtras        map[string]any           // optional per-engine extension
}
```

Core / `apack_engine` **builds** this from `EngineParams` + recipe context → **writes JSON** → passes **`--request-file ${path}`** through apack.

### 5.2 Dual-path in conan_engine (transition)

Same pattern as `--deps`:

1. If **`--request-file`** is set → deserialize JSON (new path)
2. Else → existing flags (`--ref`, `--id`, `--remotes`, …) (legacy path)

Benefits:

- Existing tests and manual debugging keep working
- Apack and Core can migrate command-by-command
- No forced big-bang

### 5.3 Simplify apack templates over time

**Today** (`conan_engine.json`):

```json
"dependencies": {
  "cmd": "$(conan_engine) dependencies [ … --ref ${ref} … --remotes ${remotes} … --deps ${deps} ]"
}
```

**Target** (illustrative):

```json
"dependencies": {
  "cmd": "$(conan_engine) dependencies --request-file ${requestfile} [ ${showprogress?--show-progress:} ] [ --output-file ${outputfile} ]"
}
```

Keep on CLI what is truly about **process I/O** (progress, output file, pretty-print). Move **domain payload** into JSON.

### 5.4 Make EngineManager generic in parallel (high value, smaller scope)

Before or alongside JSON IPC, reduce Conan branches in the common apack path:

| Today | Direction |
|-------|-----------|
| `CreateEngineReference` called from shared apack logic | **Engine adapter**: `conanAdapter.BuildDependencyInput`, `gitAdapter.Build…` |
| `if context.name == metadata.ConanEngine` for ref vs id | Same adapters |
| `EngineOptionsToCmdMapping` → many CLI keys | Optional single `requestfile` key in apack |

Git can ship without copying Conan ref rules into shared code.

### 5.5 Keep `--ref` for Conan during transition

For release-stream / escape work **near term**, extending `--ref` remains acceptable.

The request DTO is the **long-term** direction when Git and multi-engine parity matter more than minimizing short-term diff size.

---

## 6. Example request JSON (illustrative)

Shared envelope; engines ignore unknown fields:

```json
{
  "schemaVersion": 1,
  "recipeReleaseStream": "2026-12",
  "packages": [
    {
      "id": "aiml",
      "version": ">=3.0.1 <3.0.2",
      "installer": "conan",
      "prerelease": true,
      "escape": true
    },
    {
      "id": "my-fork",
      "installer": "git",
      "url": "https://github.com/example/sdk.git",
      "version": "main"
    }
  ],
  "options": {
    "offline": false,
    "checkupdates": true
  }
}
```

- **Conan engine** maps packages to refs/channels, applies stream rules, reads `options`.
- **Git engine** uses `url`, `version` as branch/tag; ignores Conan channel semantics.

---

## 7. Phased migration (suggested)

| Phase | Scope | Notes |
|-------|--------|-------|
| **0 — Now** | Document + adapters sketch | This doc; identify Conan-only call sites in `apack_engine` |
| **1** | `DependenciesRequest` + write/read + dual-path | Start with `dependencies` only; `--request-file` + legacy flags |
| **2** | `apack_engine` uses request file for Conan `dependencies` | Shrink `conan_engine.json` template |
| **3** | Engine adapters in `apack_engine` | Git install / future Git deps without Conan ref helpers |
| **4** | Extend to `install` (and others as needed) | Same envelope pattern |
| **5** | Deprecate redundant CLI payload flags | Only after callers migrated; keep debug-friendly subset |

**Avoid:** replacing all engine commands with JSON in a single PR.

---

## 8. Effort and risk (rough)

| Approach | Effort | Risk |
|----------|--------|------|
| Keep extending `--ref` for Conan only | Low | Git stays awkward; ref format keeps breaking |
| Generic adapters in `apack_engine` only | Medium | Unblocks Git; many CLI flags remain |
| **`--request-file` for `dependencies` (+ later `install`)** | Medium–high | Best long-term; needs schema versioning + dual-path |
| Replace **all** engine commands with JSON at once | High | Not recommended |

---

## 9. Open questions (for future design meetings)

1. **Schema home:** `engines_api` (contract) vs `engine_data` (I/O helpers) vs both?
2. **Package row shape:** reuse full `metadata.RecipePackage` in JSON or define a slimmer `PackageInput`?
3. **Git first slice:** install-only vs dependency graph from day one?
4. **Lock-install:** how does stream-aware manifest indexing interact with request DTO when manifest source differs (generic manifest vs lock-manifest)? See [lock-install-flow.md](features/lock/lock-install-flow.md).
5. **Manual CLI:** which flags remain forever for `conan_engine dependencies` debugging?
6. **Temp file policy:** directory (`.silabs/slt/temp` like `deps.json`), retention, and logging.
7. **Versioning:** `schemaVersion` bump rules and backward-compatible reads.

---

## 10. Related files

| Path | Role |
|------|------|
| `slt_engines/engines_api/api.go` | `EngineParams`, `EngineOptions`, `EngineAPI` |
| `slt_engines/engines_manager/apack_engine.go` | ArgsMap assembly, Conan-specific branches |
| `slt_engines/conan_engine/conan_engine.json` | CLI templates for Conan engine |
| `slt_engines/conan_engine/cmd/dependencies.go` | Cobra flags (candidate for `--request-file`) |
| `slt_libs/engine_data/conan_data.go` | Existing `deps.json` / `ConanDeps` pattern |
| `slt_libs/engine_data/reference_manager.go` | SLT ref building (Conan adapter concern) |
| `slt_engines/git_engine/gitengine.json` | Minimal Git engine apack today |
| `slt_core/metadata/recipe.go` | User recipe model — **not** the request DTO |

---

## 11. Summary

- **DTO** = Data Transfer Object; **shared request DTO** = common JSON/struct for one engine operation across Conan, Git, Archive.
- **Hybrid migration:** payload in `--request-file`, dual-path with legacy flags, apack templates simplified incrementally.
- **Do not** attach IPC serialization to `Recipe`.
- **Do** add engine adapters in `apack_engine` so Git does not inherit Conan ref plumbing.
- **Precedent:** `deps.json` + `--deps` already validates file-based IPC for Conan.
