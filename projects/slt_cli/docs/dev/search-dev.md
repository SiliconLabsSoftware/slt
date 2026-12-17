# SearchManifestPackage Development Plan

## brief

Create `SearchManifestPackage` function which takes: `manifest []Package`, `id string`, `version string` and 
searches for the latest pkg in manifest which matches the version.

## requirements

### Function contract

- `SearchManifestPackage(manifest []Package, id string, version string, allowPrerelease bool) (Package, error)`
  searches the manifest for packages with the given `id` and returns the **latest** package whose version satisfies the `version` constraint.
  The function has no knowledge of recipe structs. Callers that hold a `RecipePackage` pass
  `recipePkg.ManifestSearchVersion()` as `version` and `recipePkg.ManifestSearchAllowPrerelease()` as
  `allowPrerelease`; with `prerelease = true` that applies the Conan floors and admission rules below.
- Input `version` is assumed to be already sanitized: `ValidateVersionAgainstSltSpec` in
  `slt_libs/util/version_validate.go` is always called before V2 search (for this use case).
- "Latest" means greatest according to [Version sorting](#version-sorting) below.
- When every candidate version is strict SemVer, the SemVer fast path may be used (same result, faster).
- If no package matches `id`, or no candidate version satisfies the constraint, return an error.
- Leading and trailing whitespace in `version` is trimmed before interpretation, but internal whitespace is ok;
  i.e. ">=1.0.0 <1.0.1" - is valid one
- Duplicate manifest entries (same `id` and `Version`): return the **first** match; emit `log.info` when
  duplicates are detected during search.
- Error strings match V1 `SearchManifestClosestPackage` (same `fmt.Errorf` messages for equivalent cases).

### Version constraint matching

#### Exact version

- When `version` is a plain version string with no leading range operator and no `~` prefix
  (e.g. `1.2.3`, `1.2.rel1`, `6.0.1-beta.13`), return the manifest package whose `Version` equals the
  request exactly (string equality after trim).
- Example: `1.2.3` matches only `1.2.3`.
- Exact match is **not** normalized: `1.2.3` does not match `1.2.3.0` or `1.2.3.4`, even though SLT
  ordering treats padded forms as related when picking the latest.
- **Bare major.minor fallback:** when exact match fails and the request is a plain numeric
  `MAJOR.MINOR` with no range operator, tilde, or prerelease/build suffix (e.g. `3.0`, not `3.0.1`
  or `3.0-beta`), retry as `~MAJOR.MINOR` and return the latest manifest version in that
  compatibility band.
  Example: among manifest versions `3.0.0`, `3.0.2`, and `3.1.0`, request `3.0` → `3.0.2`
  (same as `~3.0`). Three-or-more-segment requests (e.g. `3.0.1`) stay exact-only.

#### Latest (empty or bare tilde)

- When `version` is empty (`""`) or exactly `~`, return the **latest** version available in the
  manifest for that `id`.
- Example: `~` or `""` among `1.0.0`, `1.2.3`, `2.0.0` → `2.0.0`.

#### Comparison-operator ranges

- When `version` is a single comparison expression, return the **latest** manifest version that
  satisfies it:
  - `>X` — strictly greater than `X`
  - `>=X` — greater than or equal to `X`
  - `<X` — strictly less than `X`
  - `<=X` — less than or equal to `X`
- Examples: `>=6.0.20`, `>6.0.20`, `<=7.0.20`.
- When `version` is two comparison expressions separated by exactly one space, return the **latest**
  manifest version that satisfies **both** constraints (intersection).
- Example: `>=1.0.0 <1.0.1` → latest version in `[1.0.0, 1.0.1)`.
- At most two range expressions are allowed; `~` cannot be combined with `>`, `>=`, `<`, or `<=` in
  the same compound expression.
- Range satisfaction and "pick latest" both use the same version compare function from
  [Version sorting](#version-sorting) (including the SemVer fast path when applicable).
- **Prerelease exclusion (Conan default):** for tilde and comparison-operator range matching, manifest
  versions with a prerelease suffix (from the first `-`) are **excluded** unless the constraint itself
  specifies a prerelease (e.g. `>=1.0.0-beta`, `~2.5.2-beta.2`). V2 shall resolve the same package
  Conan would for an equivalent constraint.
- **Recipe `prerelease = true`:** this is Conan's `include_prerelease`, passed separately from the
  version string. Callers pass both:
  - `recipePkg.ManifestSearchVersion()` — rewrites floors where a string rewrite is safe
  - `recipePkg.ManifestSearchAllowPrerelease()` — admits prerelease candidates (required for `>` / `<=`,
    which cannot encode allowance without changing range semantics)
  The authored `recipePkg.Version` is left unchanged:
  - `~11.2` → `>=11.2.0-0 <11.3.0-0` (so `11.3.0-1` stays outside the band)
  - `>=11.2.0 <11.3.0` → `>=11.2.0-0 <11.3.0-0`
  - plain `11.2.0` → `>=11.2.0-0 <11.2.1-0`
  - `>1.0.0` / `<=1.0.0` stay as authored; allowance comes from the search flag
  - authored `~1.2-0` stays as tilde (release upper bound `<1.3.0`); not treated as a synthetic floor
  - `""` and `~` stay as they are (latest already includes prereleases)
  With the flag off, the exclusion rule above still applies. Example: manifest `11.2.0-12345` matches
  `~11.2` only when `prerelease = true`.

#### Tilde (compatibility) ranges

Tilde rules follow the Conan specification (see `tilda.png`):

- **`~1.2.3`** — major and minor locked
  - Range: `>= 1.2.3.0` and `< 1.3.0.0`
  - Examples: `1.2.3`, `1.2.3.0`, `1.2.99.99` (manifest `1.2.3` counts as in-range via SLT padding)

- **`~1.2`** — major and minor locked
  - Range: `>= 1.2.0` and `< 1.3.0`
  - Examples: `1.2.0`, `1.2.99`

- **`~1`** — major locked
  - Range: `>= 1.0.0` and `< 2.0.0`
  - Examples: `1.0.0`, `1.99.99`

- **`~`** — any version
  - Range: unrestricted; return the greatest compatible version
  - Examples: `0.0.0.1`, `99.99.99.99`

- **Extended Conan rule (4+ numeric core segments):** same pattern as above — minimum is the specified
  version; exclusive maximum increments the **minor** (second) component, zero-padding remaining
  positions.
  - Conan 2 example: `~2.5.1.3` → `>=2.5.1.3 <2.6.0.0`
  - Further example: `~1.2.3.4.5` → `>=1.2.3.4.5 <1.3.0.0.0.0`

- **Tilde with prerelease in the constraint (Conan behavior):** tilde band expansion applies only to
  the numeric dot-separated core before the first `-`; the prerelease suffix does not participate in
  band expansion. Example: `~2.5.2-beta.2` → `>=2.5.2-beta.2` and `<2.6.0` (core band from `~2.5.2`).

- For `~major.minor.patch…` forms, return the **latest** manifest version inside the computed
  tilde band.
- **Prerelease exclusion (Conan default):** same rule as [comparison-operator ranges](#comparison-operator-ranges) — manifest prerelease versions are excluded from tilde band matching unless the tilde constraint includes a prerelease.
- Tilde band membership for manifest candidates uses the same [Version sorting](#version-sorting)
  compare (SLT-style versions such as `1.2.rel1` are included or excluded by that ordering, not by
  numeric parsing alone).
- Tilde core segments (before `-` prerelease, if any) are dot-separated numeric segments only
  (e.g. `~1.2.3`, `~1.2.3.4.5`, `~2.5.2-beta.2`).
- `~` may appear at most once and only as the first character of a range expression.

### SLT version format

SLT versions are **not** strict SemVer. Format rules (see `slt-version.png`):

1. **Allowed characters:** `~`, `_`, `-`, `.`, and alphanumeric characters only (plus `>` and `<`
   when used as range operators at the start of a range expression).
2. **Separators:** dot-separated components: `MAJOR.MINOR.PATCH.MICRO.SUBMICRO…` — any number of
   levels is allowed.
3. **Major version:** the first dot-separated segment must be numeric.
4. **Other components:** minor, patch, micro, and subsequent dot-separated segments may be numeric
   **or** non-empty strings built from allowed characters.
5. **Prerelease:** a prerelease suffix starts at the first `-`; the remainder is one label (may
   contain `.` and `-`).
6. **Whitespace:** leading and trailing whitespace on version strings is trimmed.
7. **Wildcards:** `*` is not allowed.
8. **Caret:** `^` is not allowed.

Examples of valid SLT versions:

- `1.2.3`, `1.2.3.4`
- `1.2.3-full_qualifier`, `6.0.1-beta.13`
- `1.2.3.full_qualifier`, `1.my_string.2`
- `~1`, `~1.2`, `~1.2.3`, `~2.5.2-beta.2`

### Version sorting

When choosing the "latest" among multiple candidates, use SLT ordering
(see `slt-version-sorting.png`).

#### Comparison strategy (performance)

- Before comparing candidates, check whether **every** candidate version is strict SemVer (parses with
  standard SemVer rules, e.g. `1.2.3`, `1.2.3-alpha`; not `1.2.rel1` or `1.2.3.4` with four numeric
  core segments unless SemVer accepts them).
- If yes (the common case — most packages are SemVer-only): compare with standard SemVer
  (faster path). Result is the same as SLT ordering for that subset.
- If **any** candidate is SLT-style (string segments such as `rel1`, dot-separated qualifiers,
  etc.): use the full SLT ordering rules below for the entire candidate set.
- **Test coverage:** add cases for multi-segment numeric versions such as `1.2.3.4` — whether they
  take the SemVer fast path depends on whether `semver.NewVersion` accepts them; tests must lock in
  the chosen behavior.

#### 1. Increase in version fidelity (implicit zero padding)

- Shorter versions are padded with implicit `.0` segments for comparison.
- A missing numeric segment equals `0`, so `1.2` and `1.2.0` are the same version for range checks (`>=`, `<`, tilde bands). The same padding applies to prerelease identifiers, so `rc` and `rc.0` compare equal.
- A non-zero extra segment is greater: `1.2.3.4 > 1.2.3`.
- List order and latest selection break a padded tie by explicit length. The longer form is newer, so `1.2` sorts before `1.2.0` and `1.0.0-rc` sorts before `1.0.0-rc.0`.
- Prerelease does **not** come from adding an extra numeric section.

Examples (greater → lesser):

- `1.2.3.4 > 1.2.3 > 1.2.3-alpha`
- `1.2.0` sorts after `1.2` when both are listed

#### 2. String segments at the same fidelity

- When both versions have string segments at the same level, compare those strings.

Examples:

- `1.2.rel1.3 > 1.2.rel1 > 1.2.rel1-alpha`

#### 3. String vs numeric segment comparison

- Compare core segments left to right, one position at a time.
- If **both** segments at a position are numeric, compare as integers (larger wins).
- If **one** segment is numeric and the other is not, the **string segment is greater** (e.g. `rel1`
  beats `33`).
- If **both** segments are non-numeric strings, compare lexicographically.

Examples:

- `1.2.rel1 > 1.2.33 > 1.2.9`

#### 4. Prerelease vs release at the same base version

- A release is greater than its own prerelease at the same padded base version.
- Apply fidelity padding before prerelease comparison.
- A prerelease of a higher base version can be greater than a release of a lower base version.

Examples:

- `1.2.3.4 > 1.2.3.4-beta1 > 1.2.3 > 1.2.3-beta1`

#### 5. Mixed fidelity and string segments across versions

Examples:

- `1.rel > 1.2.rel2.3 > 1.2.rel1.3 > 1.2.3.alpha > 1.2.3.4`

### Errors (match V1)

Use the same error strings as V1 `SearchManifestClosestPackage` for equivalent failures:

- No packages for `id`: `package: %q; version: %q not found in the manifest`
- Exact version not found: `package: %q; version %q not found in the manifest`
- Invalid version (e.g. `~` not at start): `package %q: invalid version %q`
- Tilde parse failure: `package %q: %w` (wrap underlying error)
- No version in tilde band: `package %q: no version in compatibility range %q`

### Out of scope for V2 (initial pass)

- `seacrhClosest` / "closest not exceeding" fallback for exact-version misses (present in V1) — not
  part of the V2 signature unless added later.

## implementation steps

## implementation log

- **Bare major.minor manifest fallback:** `SearchManifestPackage` retries failed exact lookups for
  plain numeric `MAJOR.MINOR` (e.g. `3.0`) as `~MAJOR.MINOR`, so recipe pins like `aim = "3.0"`
  resolve to the latest patch in the `3.0.x` band when the manifest lists `3.0.0`, not a literal
  `3.0` row. Three-segment and longer exact requests are unchanged.

## Design note: recipe `prerelease = true`

Saved from the manifest-search design discussion. This is the behavior `SearchManifestPackage` must follow so a recipe matches Conan's `include_prerelease`.

### Reported case

Manifest package `bluetooth_le` `11.2.0-12345`, recipe `bluetooth_le = { version = "~11.2", prerelease = true }`. `SearchManifestEngine` did not find it. Conan does: with `include_prerelease`, `~11.2` is the band `>=11.2.0- <11.3.0-`, and the highest match wins. A prerelease is less than its own release, so `11.2.0-12345 < 11.2.0` and a plain `>=11.2.0` lower bound misses it.

### Decision

`SearchManifestPackage` stays free of `*RecipePackage`. Callers that hold a recipe pass two values:

- `ManifestSearchVersion()` — `PrereleaseAwareRequirementVersion(version, prerelease)`. This is the search key only. `recipePkg.Version` stays as authored, so the lock file and the Conan ref are unchanged.
- `ManifestSearchAllowPrerelease()` — the `allowPrerelease` argument. `SearchManifestEngine` forwards the same argument.

When `prerelease` is set, the helper rewrites the requirement before search:

| Authored | Search key |
|---|---|
| `~11.2` | `>=11.2.0-0 <11.3.0-0` |
| `>=11.2.0 <11.3.0` | `>=11.2.0-0 <11.3.0-0` |
| `11.2.0` | `>=11.2.0-0 <11.2.1-0` |
| `>1.0.0`, `<=1.0.0` | unchanged; the flag admits prereleases |
| `~1.2-0` | unchanged; an authored prerelease is not a synthetic floor |
| `""`, `~` | unchanged; latest already includes prereleases |

`11.2.0-0` is a synthetic floor. It sits under every real prerelease of `11.2.0`. The release `11.2.0` stays above it. The same ordering is:

```text
0.9.0 < 1.0.0-0 < 1.0.0-rc.1 < 1.0.0 < 1.0.1-alpha.1 < 1.0.1 < 1.1.0-rc.1 < 1.1.0
```

The search is still a lower bound and an upper bound. The flag does not replace that range. Putting the floor inside the matcher, and passing the original `~11.2` plus the flag, produces the same matches: the lower bound includes prereleases of `11.2.0` (`11.2.0-12345`), and the upper bound excludes prereleases of `11.3.0` (`11.3.0-1`).

Release-stream resolution is separate and id-based. It does not consult `prerelease`.

### Why `allowPrerelease` is still passed

`>=` and `<` can carry the allowance in the string. `>` and `<=` cannot. Lowering those two bounds to `-0` flips whether the release itself matches.

- **`>=1.0.0` → `>=1.0.0-0`.** `>=1.0.0` already keeps `1.0.0`, `1.0.1`, and `1.1.0`, and it misses `1.0.0-rc.1` because that prerelease is below the release. The floor pulls `1.0.0-rc.1` in. `1.0.0` stays above the new bound, and `0.9.0` stays below it.
- **`<1.1.0` → `<1.1.0-0`.** `<1.1.0` already excludes the release `1.1.0` and includes `1.1.0-rc.1`. Conan treats a prerelease of `1.1.0` as part of `1.1.0`, so the floor drops `1.1.0-rc.1`. `1.0.1` stays in.
- **`>1.0.0` stays `>1.0.0`.** The wanted prerelease is `1.0.1-alpha.1`, which is already greater than `1.0.0`. Rewriting to `>1.0.0-0` makes `1.0.0` and `1.0.0-rc.1` match. The flag only stops the prerelease filter from discarding `1.0.1-alpha.1`.
- **`<=1.0.0` stays `<=1.0.0`.** `1.0.0-rc.1 <= 1.0.0` is already true. Rewriting to `<=1.0.0-0` drops both `1.0.0` and `1.0.0-rc.1`, because both sort above `1.0.0-0`.

On `~`, `>=`, `<`, and a plain version the rewritten string already contains `-`, so the flag is redundant there. It exists so `>` and `<=` can admit prereleases without moving the bound.

### Why the version rewrite is still required

`allowPrerelease` only turns off the filter that drops prerelease candidates. The comparison still uses the original bounds.

- **`~11.2` with the flag set still misses `11.2.0-12345`.** The band is `>=11.2.0 <11.3.0`, and `11.2.0-12345 >= 11.2.0` is false. The rewrite `>=11.2.0-0 <11.3.0-0` is what lets it in.
- **The same flag lets `11.3.0-1` into that band.** `11.3.0-1 < 11.3.0` is true, so the search can return a `11.3` prerelease for `~11.2`. The upper floor `<11.3.0-0` keeps it out.
- **Plain `11.2.0` never reaches the flag.** That path is string equality, and `11.2.0-12345` is not `11.2.0`. The rewrite widens it to `>=11.2.0-0 <11.2.1-0`.

### Approaches that were set aside

Passing `*RecipePackage` into `SearchManifestPackage` left three gaps: `~11.2` still missed `11.2.0-12345`; a tilde could return `11.3.0-1`, outside the `11.2` band; a comparison range was ignored. Dropping the rewrite and trusting the flag alone has those same three gaps, for the reasons in the previous section.
