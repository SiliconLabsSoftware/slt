# `slt list` sorts versions with `CompareVersionStrings`

`slt list <id>` and `slt list <id> --versions` (text and `--json`) print versions oldest first using `metadata.CompareVersionStrings`.

`slt list <id> --versions` used to print manifest order, which is lexical for versions such as `1.10.0`, `1.2.0`, `1.9.0`. It now prints `1.2.0`, `1.9.0`, `1.10.0`.

`slt list <id>` used to sort with `PkgSemVer` and a string fallback. It now uses the same comparator as `--versions`.

Prerelease identifiers follow semver. Dot-separated identifiers compare one at a time, an all-digit identifier compares as an integer, and a numeric identifier is older than a non-numeric one. A longer identifier list is newer when the shared prefix is equal. `1.0.0-rc.2` comes before `1.0.0-rc.10`. A release stays newer than the same core with a prerelease.

A missing segment equals numeric `0` for range checks, so `1.2` and `1.2.0` are the same version there, and `1.0.0-rc` and `1.0.0-rc.0` are the same version there. List order breaks that tie by explicit length: the shorter form sorts older. `1.2` comes before `1.2.0`, and `1.0.0-rc` comes before `1.0.0-rc.0`.

`12.2.rel1` sorts after `12.2.33`, and `5.8.0.1` sorts after `5.8.0`. `PkgSemVer` ordered those the other way.
