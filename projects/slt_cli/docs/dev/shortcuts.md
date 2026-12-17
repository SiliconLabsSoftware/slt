# Use Cases

> **Note:** The below use cases are for Simplicity Studio application.  
> **Similar behavior is applied to any application from this list with one exception: the desktop shortcut is not created.**

Desktop Shortcut is created for Simplicity Studio only.

## Windows

| Name | Preconditions | Base Course of Action |
| --- | --- | --- |
| **1. Fresh Simplicity Studio installation via CLI** | No Simplicity Studio installed | - User types `slt install v6`<br>- Latest Simplicity Studio version installed successfully<br>- "Simplicity Studio" shortcut is created on the user desktop<br>- Group folder "Silicon Labs" is created in Start Menu<br>- "Simplicity Studio" menu item created under "Silicon Labs" group folder<br>- Simplicity Studio is present in "Add or Remove Programs" and in Control Panel<br>- Clicking on shortcut or menu item activates Simplicity Studio<br>- Search for "Simplicity Studio" by Start menu search shall find Simplicity Studio |
| **2. Simplicity Studio update via CLI** | Use-case 1 completed<br>Simplicity Studio previous version is installed<br>Simplicity Studio latest version is available | - User types `slt update v6`<br>- Latest Simplicity Studio is installed<br>- Previous Simplicity Studio is removed<br>- The shortcut and menu item from use-case 1 remain in place<br>- Simplicity Studio, latest version, is present in "Add or Remove Programs" and in Control Panel<br>- Clicking on shortcut or menu item activates latest Simplicity Studio<br>- Search for "Simplicity Studio" by Start menu search shall find latest Simplicity Studio |
| **3. Previous Simplicity Studio version installation via CLI** | Use-case 2 completed<br>Simplicity Studio latest version is installed<br>Simplicity Studio previous version is available | - User installs previous version of Simplicity Studio: `slt install v6/<previous version>`<br>- Simplicity Studio previous is installed successfully<br>- The shortcut and menu item from use-case 2 remain in place<br>- Both Simplicity Studio latest and Simplicity Studio previous are present in "Add or Remove Programs" and in Control Panel<br>- Clicking on shortcut or menu item activates latest Simplicity Studio<br>- Search for "Simplicity Studio" by Start menu search shall find both previous and latest versions |
| **4. Removing one Simplicity Studio version via CLI, another version is present** | Use-case 3 completed<br>Two versions of Simplicity Studio are installed: previous and latest versions | - User types `slt uninstall v6`<br>- Simplicity Studio latest is removed<br>- Simplicity Studio previous is still available<br>- The shortcut and menu item from use-case 3 remain in place<br>- Previous Simplicity Studio is present in "Add or Remove Programs" and in Control Panel<br>- Clicking on shortcut or menu item activates previous Simplicity Studio<br>- Search for "Simplicity Studio" by Start menu search shall find previous Simplicity Studio |
| **5. Removing last Simplicity Studio via CLI, no more versions available** | One Simplicity Studio is installed | - User types `slt uninstall v6`<br>- Simplicity Studio is removed<br>- No more Simplicity Studios available<br>- "Simplicity Studio" shortcut is removed from desktop<br>- "Simplicity Studio" is removed from "Silicon Labs" Group Folder in Start menu<br>- Simplicity Studio v2.3.5 is not present in "Add or Remove Programs" or Control Panel<br>- Search for "Simplicity Studio" by Start menu search shall not find anything |
| **6. Removing one Simplicity Studio version via "Add or Remove Programs" or Control Panel, only one version is available** | One Simplicity Studio is installed | - User goes to "Add or Remove Programs"<br>- User picks Simplicity Studio and selects uninstall<br>- Uninstall is successful<br>- Simplicity Studio is removed from local file system<br>- Simplicity Studio is removed from Start Menu<br>- Simplicity Studio shortcut is removed from Desktop<br>- "Add or Remove Programs" or Control Panel does not have Simplicity Studio |
| **7. Removing one Simplicity Studio version via "Add or Remove Programs" or Control Panel, another version is present** | Two versions of Simplicity Studio are installed: previous and latest | - User goes to "Add or Remove Programs"<br>- User picks latest Simplicity Studio and selects uninstall<br>- Uninstall is successful<br>- "Simplicity Studio" shortcut is still present on the user desktop<br>- Group folder "Silicon Labs" still contains "Simplicity Studio" menu item<br>- Previous Simplicity Studio is present in "Add or Remove Programs" and in Control Panel<br>- Clicking on shortcut or menu item activates Simplicity Studio<br>- Search for "Simplicity Studio" by Start menu search shall find Simplicity Studio |

# Engineering Requirements

## Archive Packages

- Each application which will require icon or menu item creation shall define this via metadata in `site.json` file.
- Legacy shortcut info is stored in the `tags` field. 
  - The `tags` must be defined within the first package definition in the `"packages"` in order for the `tags` to be copied into the merged package definition within the `*-manifest.json` files.
- Here is the example of the `tags` for package Simplicity Studio:

```json
"tags": [
  "shortcut:windows=SimplicityStudio-6/studio.exe:Simplicity Studio",
  "shortcut:darwin=SimplicityStudio-6.app:Simplicity Studio",
  "shortcut:linux=SimplicityStudio-6/studio-wayland.sh:Simplicity Studio"
]
```

- The format is the following: `shortcut:<os>=<relative path to executable or .app file>:<shortcut name>`
  - Path to executable shall use forward slash, even on Windows.
- Every application which requires shortcut will have to update metadata to provide the shortcuts info.
- Archive sites can also supply typed `shortcutConfigs` metadata. `slt manifest` copies the first non-empty
  `shortcutConfigs` block for a package/version while combining its platform rows. Publishers should keep
  repeated blocks generic (i.e. no specific app versions in values) and equivalent across platforms.

```json
"shortcutConfigs": {
  "configs": [
    {
      "os": "windows",
      "targetPath": "SimplicityStudio-6/studio.exe",
      "locations": ["startMenu", "desktop"]
    }
  ]
}
```

## Conan Packages

- Not supported as of now. No plans to support shortcuts for Conan.

## CLI Shortcut Management

- **`slt manifest`** command will take `tags` and `shortcutConfigs` from `site.json` and place them into manifest.
- **`slt install`** command will use `tags` (legacy format) or `shortcutConfigs` (latest format; take higher precedence over t`ags`) info from manifest to create shortcut and OS-native info.
- **`slt install`** will store the info about shortcut into `local.json` (local file stored on the user's host).

```json
{
  "id": "v6-base",
  "shortcuts": [
    "C:\\Users\\egbaykov\\Desktop\\Simplicity Studio.lnk"
  ]
}
```

- **`slt uninstall`** command will use this `local.json` info to remove shortcuts and OS-native items from the local system.

## OS-native Info, Windows

- Add to Start menu:
  - `%APPDATA%\Microsoft\Windows\Start Menu\Programs`
  - Example (simplest: PowerShell from Go):

```go
exec.Command("powershell", "-Command", `
$WshShell = New-Object -comObject WScript.Shell
$Shortcut = $WshShell.CreateShortcut("$env:APPDATA\Microsoft\Windows\Start Menu\Programs\SimplicityStudio.lnk")
$Shortcut.TargetPath = "C:\Users\user\SimplicityStudio\SimplicityStudio.exe"
$Shortcut.Save()
`).Run()
```

- Show in "Add or Remove Programs" and Control Panel (same code drives both):
  - Registry: `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\<YourAppName>`
  - Go code example:

```go
import "golang.org/x/sys/windows/registry"

k, _, _ := registry.CreateKey(
    registry.CURRENT_USER,
    `Software\Microsoft\Windows\CurrentVersion\Uninstall\SimplicityStudio`,
    registry.SET_VALUE,
)

k.SetStringValue("DisplayName", "Simplicity Studio")
k.SetStringValue("DisplayVersion", "1.0.0")
k.SetStringValue("Publisher", "Your Company")
k.SetStringValue("InstallLocation", installPath)
k.SetStringValue("UninstallString", installPath+`\uninstall.exe`)
k.Close()
```

- Uninstall:
  - TBD.
  - One idea:
    - Put `slt.exe` into system path.
    - Make `UninstallString` be like: `slt.exe uninstall v6/<pkgversion> -f`.

## OS-native Info, Mac

- Create app-launcher in `~/Application/SiliconLabs/` folder:
  - A fake app is created with this structure:

```text
Contents/
├── Info.plist
├── MacOS/
│   └── run.sh
└── Resources/
```

  - Grabs icon from the real application.
  - Contains `.sh` script to run the real application.

```bash
#!/bin/bash
open /Users/egbaykov/.silabs/slt/installs/archive/v6-base-v6.2.0-2113/SimplicityStudio-6.app
```

- Create desktop icon:
  - Create a symlink on the desktop:

```bash
# MacOS alias
osascript -e 'tell application "Finder" to make alias file to POSIX file "/Applications/Silicon Labs/Simplicity Studio.app" at POSIX file (POSIX path of (path to desktop folder))'

# Symlink
ln -s "/Applications/Silicon Labs/Simplicity Studio.app" ~/Desktop/
```

- Remove desktop icon—will be removed only if user will use **`slt uninstall`** command.
- Uninstall by dragging app icon to Trash—not supported by the current design; to be discussed.
- Uninstall by dragging shortcut icon to Trash—will just remove shortcut from desktop; this is how Mac OS works.

## OS-native Info, Linux

- TBD.
