# CLI JSON errors preserve the original message

## Repro

Run `slt install --json` against a package that fails to install with a multiline error, or `slt auth status --json` when the auth backend returns an error containing quotes. Decode the stderr JSON and inspect its `error` field.

## Cause

The shared CLI error path replaced newlines with spaces and stripped quotes before writing JSON. `slt auth login`, `logout`, and `status` inserted the raw error into JSON without escaping it. Core also flattened metadata download engine errors before the CLI received them.

## Required behavior

- The shared CLI and auth error paths write one `{"error": "..."}` object on stderr and exit with status 1. Its decoded `error` string keeps the original line breaks, quotes, and indentation. The raw JSON uses escapes such as `\n`, so the object still occupies one line.
- If a command already returned a complete JSON error payload, `printResult` does not emit a second error object.
- `slt download` preserves line breaks in engine errors in both text and JSON modes.

## Tests

`TestPrintResultJSONPreservesMultilineError` and `TestAuthJSONPreservesMultilineError` check that the decoded error equals the original text. `TestDownloadMetadata_EngineDownloadError` checks that core preserves the engine message in both output modes.
