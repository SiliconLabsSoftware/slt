# Source-file license headers

Use the General Source notice below for Silicon Labs–authored source published in this repository unless another license has been explicitly approved. This repository applies the same notice to hand-maintained source, including tests and build scripts.

## Which files need a header?

Decide by authorship and purpose, not by directory name. For example, `projects/slt_cli/docs/sanity/test_slt.sh` is a test program even though it lives under `docs/`.

| File purpose | Header rule |
| --- | --- |
| Product, example, and test source | Include C sources and headers, Go (including `*_test.go`), JavaScript and TypeScript (including `.cjs`, `.mts`, hand-maintained `.d.ts`, and specs), Vue components, application HTML, and Sass. The C files under `projects/slt-conan-config/.internal/test_app/` are included. |
| Build, test, and packaging logic | Include first-party scripts such as `build.py`, `test_build.py`, shell scripts, Conan Python extensions and recipes, and installer scripts. A script that implements build steps counts even if its name contains `config`. |
| Generated source | Leave generated files unchanged. Do not add a license header to generated output or change a generator, template, or invocation to emit one. Identify outputs by their generation marker or known generator, not just a filename like `*_mock.go`. |
| Documentation and declarative configuration | No inline header for Markdown, changelogs, legal texts, ignore files, `CODEOWNERS`, editor settings, or declarative CI workflows and tool configuration. |
| Manifests, data, and assets | No inline header for dependency manifests and locks (`go.mod`, `go.sum`, `go.work`, `package*.json`), SLT metadata, fixture data, certificates, icons, archives, or binaries. Do not insert comments into JSON or change byte-sensitive test inputs. |
| Third-party material | Preserve upstream copyright and license notices. Do not replace them with a Silicon Labs notice. If authorship is unclear, establish the file's origin before changing its header. |

“No inline header” does not mean “unlicensed.” See the [repository license notice](../../../../LICENSE.md). When distributing an SDK, include the MSLA itself alongside it; source headers do not replace the agreement.

For a header-only change, preserve all content outside the license notice. A hand-maintained generator such as `projects/regenerate_mocks.sh` may receive its own comment header; leave its commands and output untouched.

## General Source template

```c
/*******************************************************************************
 * @file
 * @brief A generic template header.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: LicenseRef-MSLA
 *
 * The licensor of this software is Silicon Laboratories Inc. Your use of this
 * software is governed by the terms of the Silicon Labs Master Software License
 * Agreement (MSLA) available at
 * www.silabs.com/about-us/legal/master-software-license-agreement
 * By installing, copying or otherwise using this software, you agree to the
 * terms of the MSLA.
 *
 ******************************************************************************/
```

Replace the generic `@brief` with the file's purpose. When updating an existing Silicon Labs header, preserve its copyright year and update the notice in place rather than adding a second one. Keep the SPDX identifier and license wording intact; adapt the comment syntax to the language. For scripts with a shebang, keep it on the first line and put the notice immediately after it.
