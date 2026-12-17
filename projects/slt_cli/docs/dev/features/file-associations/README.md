# File associations (WT-2270)

`slt install` can register an OS-level file extension (for example `.aoarec`) so that opening such a file launches an executable shipped by an apack package.

## apack.json schema

`association` is a list next to `executable`:

```json
{
  "executable": {
    "aox_analyzer:linux.x86_64": {
      "exe": "AoA_Analyzer"
    },
    "aox_analyzer:linux.aarch64": {
      "exe": "AoA_Analyzer"
    },
    "aox_analyzer:win32.x86_64": {
      "exe": "AoA_Analyzer.exe"
    },
    "aox_analyzer:win32.aarch64": {
      "exe": "AoA_Analyzer.exe"
    },
    "aox_analyzer:macosx.x86_64": {
      "exe": "AoA_Analyzer"
    },
    "aox_analyzer:macosx.aarch64": {
      "exe": "AoA_Analyzer"
    }
  },
  "association": [
    { 
      "executable": "aox_analyzer",
      "extension": ".aoarec",
      "description": "AoA Analyzer record",
      "mime": "application/x-aoarec",
      "uti": "com.silabs.aoarec" }
  ]
}
```

Validation lives in `metadata.Validate` (`slt_core/metadata/apack.go`):

- `extension`: `^\.[A-Za-z0-9_-]{1,32}$`. Upper case letters are accepted and stored as lower case, so `.TXT` and `.txt` are the same extension on every platform.
- `mime` (optional, Linux): `type/subtype`, lowercase. Defaults to `application/x-slt-<pkg>-<ext>`.
- `uti` (optional, macOS): reverse-DNS style identifier. Defaults to `com.silabs.slt.fileassoc.<pkg>-<ext>`.
- `executable` must name a key of `executable` (the part before `:`). The platform variant is resolved with the same `PrepareExe` / `platformMatches` logic used for launching.

Invalid entries are skipped and reported. They do not abort the install.

## Code layout

| Piece | Location |
|-------|----------|
| Manager and lifecycle | `slt_core/fileassoc/manager.go`, `api.go` |
| Pure content builders | `slt_core/fileassoc/content.go` |
| Registrars | `registrar_windows.go`, `linux_registrar.go`, `darwin_registrar.go` |
| Core wiring | `slt_core/commands/file_assoc.go` |
| Persisted record | `LocalPackage.FileAssociations` (`fileAssociations` in `local.json`) |
| Apack scan used at post-install | `ApackAPI.ScanPackageApacks` |

The manager mirrors the shortcuts manager and runs at the same four call sites:

| Event | Core hook |
|-------|-----------|
| install | `doPostInstall` -> `UpdateInstalled` |
| uninstall | `doUninstall` -> `RemoveAndUpdate` |
| installation set | `reconcileInstallationSetShortcuts` -> `Reconcile` |
| installation delete | `reconcileInstallationDeleteShortcuts` -> `Reconcile` |

`apack_registry.json` is built after locals are saved, so post-install reads the package apacks directly with `ScanPackageApacks`.

## Rules

- Archive packages only (`InstallerType == archive` with a non-empty `Path`).
- Only the latest installed version of a package id owns the registration. Installing a newer version re-points it. Installing the same version again leaves the registration as it is. Uninstalling the owner re-points it to the next latest version, or removes the registration.
- `SLT_CI=true` skips all OS integration.
- User level only, never needs admin rights. Nothing is written to system-wide locations.
- Each registration is stored as a `FileAssociationRecord` (extension, exe path, owner, touched paths, whether we claimed the default). Unregistering uses the record, so removal works even if the apack is gone. A failed removal stays in the record and is retried.
- Errors are combined with shortcut errors (`joinFirstOrBoth`) and reported, but do not roll back the install.

## Existing handlers

Every OS follows the same policy:

1. Query whether the extension already has a handler that is not SLT's.
2. Always register SLT as an available handler ("Open with").
3. Take the default only when there is no other handler, or the current one is an earlier SLT registration. `ClaimedDefault` records this, and uninstall only touches the default when it is set.

| OS | Existing handler detected by | When one exists |
|----|------------------------------|-----------------|
| Windows | `HKCU ...\FileExts\.ext\UserChoice` `ProgId`, then the `.ext` default value in HKCU and HKLM | Only `OpenWithProgids` is written |
| Linux | The mime type that `globs2` already assigns to the extension, then `xdg-mime query default` for it | The `.desktop` file joins that mime type; no SLT glob is declared; the default is only set if the mime type has none |
| macOS | `UTType.typeWithFilenameExtension` and `NSWorkspace.URLForApplicationToOpenContentType` via `osascript -l JavaScript` | `LSHandlerRank` is `Alternate`; an already declared UTI is reused instead of exported |

## Per-OS mechanism

### Windows

- HKCU `Software\Classes`.
- ProgID `SiliconLabs.slt.<pkg>.<ext>` with `shell\open\command` = `"<exe>" "%1"` and a `DefaultIcon`.
- The ProgID is always added to `.ext\OpenWithProgids`, so it appears in "Open with".
- The `.ext` default value is set only if it is empty or already ours. The user's `UserChoice` is checked first, then HKCU and HKLM.
- `SHChangeNotify(SHCNE_ASSOCCHANGED)` is sent afterwards.
- Limit: Windows protects `...\FileExts\.ext\UserChoice` with a hash, so it cannot be written. If the user already chose another program, we only appear in "Open with" and do not take over.

### Linux

- Before writing anything, the `mime/globs2` files of the XDG data directories (`$XDG_DATA_HOME`, then `$XDG_DATA_DIRS`, default `/usr/local/share:/usr/share`) are searched for a `*.<ext>` glob. Globs match case-insensitively unless flagged `cs`. Types declared by SLT's own `slt-*.xml` packages and the declared mime are ignored.
- If another mime type already owns the extension, SLT uses it and does not write its own mime package. Otherwise it writes `~/.local/share/mime/packages/slt-<id>-<ext>.xml` (glob and mime type).
- Hidden `~/.local/share/applications/slt-<id>-<ext>.desktop` (`NoDisplay=true`, `MimeType=...`, `Exec="<exe>" %f`).
- Tools: `update-mime-database`, `update-desktop-database`, and `xdg-mime query default` / `xdg-mime default`. The default is claimed only if none is set.
- To verify manually: whether the `NoDisplay=true` handler is listed in "Open with" under GNOME and KDE.
- On uninstall, if SLT claimed the default, its desktop id is removed from the `[Default Applications]` entry of `mimeapps.list` (under `$XDG_CONFIG_HOME`, or `~/.config`). Other handlers listed for the same mime type are kept, so no dangling default is left behind.
- `gsettings` is deliberately not used. It crashed Gnome shells in other tools.
- Missing helper tools are non-fatal.

### macOS

- Finder delivers opened files to apps as Apple Events, not as argv, so a plain script or symlink would not receive the path.
- `osacompile` builds a small AppleScript applet under `~/Library/Application Support/SiliconLabs/slt/file-handlers/`. The script runs the executable with the file path.
- Before the applet is built, an `osascript -l JavaScript` probe prints the UTI of the extension and the bundle id of its default application.
  - A default application outside `com.silabs.slt.fileassoc.` makes the applet an `Alternate` handler, so it is listed in "Open With" but never becomes the default. Otherwise the rank is `Default` and `ClaimedDefault` is set.
  - A UTI that is neither dynamic (`dyn.*`) nor SLT's is reused in `LSItemContentTypes`, and no `UTExportedTypeDeclarations` is written.
  - If the probe fails, the applet is registered as `Alternate`.
- `Info.plist` is patched with `plutil -replace` (`CFBundleDocumentTypes`, `UTExportedTypeDeclarations`), then `codesign --force --sign -` and `lsregister -f`.
- Uninstall runs `lsregister -u` and removes the applet. Launch Services falls back to the remaining handlers on its own.
- To verify manually: an extension that another app already handles stays with that app, and the applet appears under "Open With".

## Tests

- `slt_core/fileassoc`: builders, manager lifecycle with a fake registrar, Linux and macOS registrars with injected `homeDir` and `commandRunner` (run on any OS), Windows registrar against a throwaway HKCU subtree `Software\SLTTest\fileassoc-<nanos>` (`Classes` and `FileExts`). Linux tests inject `dataDirs` with fake `globs2` files; macOS tests answer the `osascript` probe through the fake runner.
- `slt_core/commands/file_assoc_test.go`: wiring at the four call sites, error reporting, nil-manager no-op.
- `slt_core/metadata/apack_association_test.go` and `slt_libs/apack/registry_test.go`: schema and scanning.
- Mocks: `slt_libs/mocks/core/fileassoc` (listed in `projects/regenerate_mocks.sh`).
