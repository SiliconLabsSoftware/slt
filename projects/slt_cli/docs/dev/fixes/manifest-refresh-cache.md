# A failed manifest refresh keeps the previous manifest

`slt list` and every other command that syncs manifests must keep showing packages from a manifest that is already on disk when a later refresh fails. A bad network must not make that site's packages disappear and reappear between runs.

The user-facing line goes to stderr. stdout stays free for `slt list --json`. The connection error itself goes to the log.

## Symptom

Two configured manifests are already downloaded. Under a bad network, `slt list` sometimes prints packages from only one of them. The next run prints both again. The missing site was skipped because its refresh returned an error, even though the extracted manifest was still on disk.

A refresh that decided the remote timestamp was newer made this worse. It wrote the new timestamp and deleted the zip before the new zip had downloaded. A failed download then deleted the extracted directory as well.

## Cause

`syncManifestDirs` in `slt_core/commands/common.go` logs a sync error and skips that source. The list still succeeds, so the skip looks like the packages were never published.

Zip manifests go through `syncZipAsset` in `slt_libs/assets/download.go`. The old freshness check used `http.Get`, which is a different client from `DownloadFileFromURL` (no status check, different proxy). After the first successful download, a later check could fail on the same URL. The update path then destroyed the cached zip and extract before the replacement was known to be good.

## Remotes extraction regression

The transactional refresh introduced by MCUDT-40427 extracted a manifest archive into a staging directory, but promoted only its `manifest/` child. It then removed the staging directory, which discarded the sibling `remotes/conan-remotes.json` file. Without that file, `conan_engine` receives no configured remote definitions and cannot resolve packages such as `aiml/3.1.0@silabs`.

The refresh now treats every top-level directory in the archive as one transaction. It requires the filename-derived manifest directory, backs up any existing copies, promotes all staged directories, and restores the complete previous payload if any rename fails. This retains the MCUDT-40427 cache guarantee: a failed refresh continues to return the existing manifest and reports the cached-data stderr line.

## Required behavior

`syncZipAsset` fetches the remote timestamp with `DownloadFileFromURL` into a temp file. It does not use `http.Get`, and it does not overwrite the live `.timestamp` until the new zip is committed.

Download the replacement zip to a temp file and unzip it into a side directory. Replace the live zip, timestamp, and extract only after unzip succeeds. A failed fetch, a failed zip download, a zip that will not unzip, or a timestamp that is not a number leaves the existing zip, timestamp, and extract untouched.

The manifest archive's top-level directories are one payload. A successful refresh must promote every top-level directory, including `manifest/` and the `remotes/` directory from which Conan reads `remotes/conan-remotes.json`. Do not delete staged sibling directories after promoting only `manifest/`. If any promotion fails, restore the previous payload, then return the previous manifest with the matching cached-data stderr line.

`<url>` in the lines below is the configured site URL, not a presigned download URL.

Connection failure (timestamp fetch or zip download):

```text
Unable to connect to remote at <url>
Unable to connect to remote at <url>. Showing packages from previously loaded data
```

The second line is used when an extracted manifest is already present and that extract is what gets returned. The first line is used when nothing is cached. The source is then skipped, and one failed site does not fail the whole list when another site succeeded.

A blank or whitespace timestamp is treated as missing. A successful refresh replaces the cache and leaves stderr empty.

A zip that unzips but does not contain the manifest folder is a load failure. The previous zip, timestamp, and extract stay in place.

When the remote timestamp is not newer, the extract directory is missing, and the local zip is still valid, the extract is rebuilt from that zip. The timestamp stays, stderr stays empty, and the remote zip is not downloaded. A local zip that will not unzip in that situation is a load failure with no cache line, because there is no extract to show.

A timestamp that is not a number, a timestamp file that cannot be read, or a zip that will not unzip, uses a different line:

```text
Unable to load packages from remote at <url>
Unable to load packages from remote at <url>. Showing packages from previously loaded data
```

Same cache rule: show the previous extract when it exists, and skip the site only when it does not.

If the new manifest is already in place and only the timestamp file cannot be written, keep that new manifest. Print:

```text
Error connecting to remote at <url>. Some packages may be stale.
```

Do not append "Showing packages from previously loaded data". If creating the timestamp file fails, the old timestamp stays. If the file is created and the write then fails, the file is empty. Either way the next run downloads again. Log the write error.

Restricted presign failures stay log-only. They happen before this download and do not use these lines.

## Tests

`projects/slt_libs/assets/manifest_cache_test.go`:

- `TestSyncAssetByURL_CachedTimestampFetchFailsUsesCache`
- `TestSyncAssetByURL_CachedZipDownloadFailsUsesCache`
- `TestSyncAssetByURL_CachedInvalidZipUsesCache`
- `TestSyncAssetByURL_CachedLocalTimestampNotANumberUsesCache`
- `TestSyncAssetByURL_CachedDownloadedTimestampNotANumberUsesCache`
- `TestSyncAssetByURL_NoCacheTimestampFetchFails`
- `TestSyncAssetByURL_NoCacheInvalidZip`
- `TestSyncAssetByURL_NoCacheDownloadedTimestampNotANumber`
- `TestSyncAssetByURL_NewerValidZipReplacesCache`
- `TestSyncAssetByURL_NewZipExtractsManifestRemotes`
- `TestSyncAssetByURL_NewZipExtractsAllTopLevelDirectories`
- `TestSyncAssetByURL_RefreshReplacesManifestRemotes`
- `TestSyncAssetByURL_RemotePromotionFailureKeepsCachedManifest`
- `TestSyncAssetByURL_CachedTimestampWriteFailsUsesNewManifest`
- `TestSyncAssetByURL_NoCacheTimestampWriteFailsUsesNewManifest`
- `TestSyncAssetByURL_BlankLocalTimestampRefreshes`
- `TestSyncAssetByURL_ZipMissingManifestFolderUsesCache`
- `TestSyncAssetByURL_MissingExtractReextractsLocalZip`
- `TestSyncAssetByURL_MissingExtractCorruptLocalZip`
- `TestSyncAssetByURL_LocalTimestampIsDirectoryUsesCache`
- `TestSyncAssetByURL_TimestampWriteStringFailsUsesNewManifest`
