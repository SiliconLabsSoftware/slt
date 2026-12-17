# Lock Validate SLT Version Support

## Goal
Make `recipeLockValidation` support the same SLT-style version shapes that `SearchManifestPackage` documents, especially around prerelease-aware matching for:
- 4+ numeric segments like `2.5.1.3-alpha.2`
- string-core versions like `1.2.rel1-alpha.2`
- phase-2 prerelease-only deltas that should be judged using SLT version structure, not SemVer-only assumptions

## Current Gap
In [C:/Development/slt/slt/slt_core/commands/lock_validate.go](C:/Development/slt/slt/slt_core/commands/lock_validate.go), the main constraint check already delegates to `SearchManifestPackage`, but several prerelease helpers are narrower than the SLT version contract:
- `convertPlainVersionToPrereleaseRange()` only handles 1-3 numeric segments
- `exactPrereleaseVersionsShareBase()` uses `metadata.PkgSemVer(...)` and compares only major/minor/patch
- these helpers can diverge from the SLT version rules documented in [C:/Development/slt/slt/slt_core/metadata/search__manifest_package.go](C:/Development/slt/slt/slt_core/metadata/search__manifest_package.go)

## Recommended Implementation
Keep the validator flow intact and only refactor the prerelease/version-shape helpers.

Planned change areas:
- [C:/Development/slt/slt/slt_core/commands/lock_validate.go](C:/Development/slt/slt/slt_core/commands/lock_validate.go)
  - replace SemVer-only prerelease-base extraction with SLT-version-aware extraction
  - generalize prerelease-aware exact-version expansion so it works for SLT versions, not just 1-3 numeric segments
  - update the `recipeLockValidation` header to document the supported SLT-version behavior clearly
- [C:/Development/slt/slt/slt_core/metadata/search__manifest_package.go](C:/Development/slt/slt/slt_core/metadata/search__manifest_package.go)
  - reuse existing SLT version parsing/comparison helpers where possible rather than duplicating a second version model in `lock_validate.go`
  - if needed, expose or factor a small helper for "core vs prerelease" splitting using the same rules already described here

## Design Direction
Prefer a single SLT-version interpretation model:
- `SearchManifestPackage` remains the source of truth for version shapes and ordering
- `recipeLockValidation` helpers should reuse that model for prerelease-aware decisions
- avoid adding more SemVer-specific branches unless they are only an optimization on top of equivalent SLT behavior

## Tests To Add Or Update
Update [C:/Development/slt/slt/slt_core/commands/lock_validation_test.go](C:/Development/slt/slt/slt_core/commands/lock_validation_test.go) with focused regression coverage for:
- direct exact version with prerelease allowance on 4-segment numeric versions
- direct exact version with prerelease allowance on string-core SLT versions like `1.2.rel1`
- phase-2 prerelease-only-difference pass cases for `2.5.1.3-alpha.2` vs `2.5.1.3-alpha.9`
- phase-2 prerelease-only-difference pass cases for `1.2.rel1-alpha.2` vs `1.2.rel1-alpha.9`
- negative cases where the stable/core release actually differs and must still fail

If any reusable SLT-version helper is added on the metadata side, add corresponding tests in [C:/Development/slt/slt/slt_core/metadata/search_manifest_package_test.go](C:/Development/slt/slt/slt_core/metadata/search_manifest_package_test.go) or the most relevant nearby test file.

## Guardrails
- Do not change the two-phase validation structure
- Do not weaken normal exact/range/tilde validation semantics outside the intended SLT-version support gap
- Keep phase-1 direct recipe validation and phase-2 lock-rooted dependency validation behavior intact
- Keep the current lock-aware provider wiring untouched unless a helper extraction forces a small signature cleanup
