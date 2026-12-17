| # | Invariant | Note |
|---|-----------|------|
| 1 | A repeat install must not drop `subpackages` from an archive package in `local.json`. | [local-json-subpackages.md](fixes/local-json-subpackages.md) |
| 2 | A failed manifest refresh must keep an already downloaded manifest and print the matching stderr line; a successful refresh must retain its sibling remote definitions. | [manifest-refresh-cache.md](fixes/manifest-refresh-cache.md) |
| 3 | Conan pkg, same version has different channels | [duplicated_versions.md](fixes/duplicated_versions.md) |
| 4 | Vulnerabilities fixes | [vulnerabilities.md](fixes/vulnerabilities.md) |
| 5 | A group package such as `slc-cli` installs into the versioned folder when its subpackages are already installed, as it does when they are installed in the same run. | [composite-pkg-versioned-install.md](fixes/composite-pkg-versioned-install.md) |
| 6 | `slt list <id>` and `slt list <id> --versions` sort versions with `CompareVersionStrings`, oldest first. `1.0.0-rc.2` comes before `1.0.0-rc.10`. A shorter form of the same padded version comes first (`1.2` before `1.2.0`). | [list-version-order.md](fixes/list-version-order.md) |
| 7 | A Conan install removes stale `*.cancel` files next to the executable and keeps only `<current-pid>.cancel`. | [cancel-file-cleanup.md](fixes/cancel-file-cleanup.md) |
| 8 | Text `slt launch --list` prints launchId, packageId, packageVersion, label, and packagePath as aligned columns with no tabs. `--json` and `--min` are unchanged. | [launch-list-columns.md](fixes/launch-list-columns.md) |
| 9 | An existing Conan home derived from the running `conan_engine` installation directory is returned as its native path or with a Windows UNC prefix. | [conan-derived-home-native-path.md](fixes/conan-derived-home-native-path.md) |
| 10 | Fork validation creates a nonempty filtered coverage artifact in JUnit mode without applying local coverage thresholds; Sonar continues to consume raw coverage. | [fork-filtered-coverage.md](fixes/fork-filtered-coverage.md) |
| 11 | A failed `conan_engine install` reports the Conan error itself (for a version conflict, the conflict line and the `Conflict originates` line) as one `Error: <msg>` line on stderr, with no usage text and no doubled `Error:` prefix, and exits 1. Error translation accepts a Conan line with or without a leading `details: `. | [install-conflict-error-output.md](fixes/install-conflict-error-output.md) |
| 12 | CLI `--json` errors preserve line breaks and quotes in the decoded `error` field. `slt download` preserves engine error lines in both output modes. | [json-error-newlines.md](fixes/json-error-newlines.md) |
| 13 | Windows local coverage decodes `go tool cover` output as UTF-8 and fails cleanly when the command produces no output. | [windows-coverage-utf8.md](fixes/windows-coverage-utf8.md) |
| 14 | A v2+ lock pinning `zap/3.4.5` must replay for a direct `zap/1.2.3` requirement when both versions exist in the generic manifest and ZAP is a single-version Archive package. Only the version disagreement is ignored. | [Single-version Archive roots](features/lock/lock-install-flow.md#single-version-archive-roots) |

