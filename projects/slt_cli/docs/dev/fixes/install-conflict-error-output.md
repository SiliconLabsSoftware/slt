# A failed `conan_engine install` prints the Conan error once, without usage text

## Repro

Install packages whose dependencies need incompatible versions of the same package, for example `conan_engine install --id sidewalk/2.4.0@silabs`. Conan exits with `ERROR: Version conflict: ...` and a `Conflict originates ...` line.

## Cause

- `getInstallStatusFromOutput` returned only the line with `exit status`, so the Conan error text was lost and `TranslateErrorMessage` could not translate it. It now keeps the multi-line error from the first `ERROR:` line through the `exit status` line.
- `HandleVersionConflict` expected the message to start with `details: ERROR: Version conflict:`. It now reads the conflict line and the following `Conflict originates` line, with or without `details: `.
- `installCmd.RunE` returns the error to cobra. Cobra printed `Error: <msg>` followed by the usage text. The translated messages already start with `Error:`, so the output was also `Error: Error: ...`.
- SLT adds `details: ` to the first line of the engine stderr. Some handlers only matched the line with the prefix and some only without it.

## Required behavior

- A failed install reports the Conan error itself (for a version conflict, the conflict line and the `Conflict originates` line) as one `Error: <msg>` line on stderr. The exit code is 1.
- Usage text is printed only for flag and argument errors, which cobra reports before `RunE` runs. `RunE` sets `SilenceUsage` once flags are parsed.
- `stripErrorPrefix` removes a leading `Error:` from the error returned by `RunE`, so cobra's own prefix is the only one. `ExecuteInstallCmd` and the stored error output keep the full translated text.
- Every error handler in `errorHandler.go` accepts a Conan line with or without a leading `details:`. Use `stripDetailsPrefix` on each line before matching a prefix or regex; do not slice by a constant's length.

## Tests

- `TestInstall_SystemTest_Error_VersionConflict_NoUsage` and `TestInstall_SystemTest_Error_NoErrorPrefix_NoUsage` check the printed output.
- `TestErrorHandler_Handlers_WithAndWithoutDetailsPrefix` checks every handler with the bare, wrapped and every-line forms.
- `TestErrorHandler_HandleVersionConflict_Forms` and the `getInstallStatusFromOutput` tests check the conflict text.
