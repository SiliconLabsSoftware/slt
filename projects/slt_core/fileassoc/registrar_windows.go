//go:build windows

/*******************************************************************************
 * @file
 * @brief Registration of Windows ProgIDs while respecting user-selected defaults.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

//Package fileassoc implementation
package fileassoc

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// defaultClassesRoot is the per-user classes hive. It is a field of the
// registrar so tests can point it at a throwaway subtree.
const defaultClassesRoot = `Software\Classes`

// defaultFileExtsRoot holds the per-user Explorer choices, including UserChoice.
const defaultFileExtsRoot = `Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts`

const shcneAssocChanged = 0x08000000

// windowsRegistrar registers a ProgID and the extension under HKCU. It never
// writes the hash protected UserChoice key: when the user already chose
// another program, the ProgID only appears in "Open with".
type windowsRegistrar struct {
	root         string
	fileExtsRoot string
	notify       func()
}

func newWindowsRegistrar() registrar {
	return &windowsRegistrar{root: defaultClassesRoot, fileExtsRoot: defaultFileExtsRoot, notify: notifyAssocChanged}
}

// readUserChoice returns the ProgId the user picked in Explorer, or "".
func (r *windowsRegistrar) readUserChoice(ext string) string {
	k, err := registry.OpenKey(registry.CURRENT_USER, r.fileExtsRoot+`\`+ext+`\UserChoice`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	value, _, err := k.GetStringValue("ProgId")
	if err != nil {
		return ""
	}
	return value
}

// notifyAssocChanged tells Explorer that associations changed.
func notifyAssocChanged() {
	proc := windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify")
	if err := proc.Find(); err != nil {
		logger.Log("WARNING: fileassoc: SHChangeNotify unavailable: %v", err)
		return
	}
	_, _, _ = proc.Call(shcneAssocChanged, 0, 0, 0)
}

func (r *windowsRegistrar) path(parts ...string) string {
	return strings.Join(append([]string{r.root}, parts...), `\`)
}

func setDefaultValue(path, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create key HKCU\\%s: %w", path, err)
	}
	defer k.Close()
	if err := k.SetStringValue("", value); err != nil {
		return fmt.Errorf("set default of HKCU\\%s: %w", path, err)
	}
	return nil
}

// readDefault returns the default value of a key, or "" when the key or value is absent.
func readDefault(hive registry.Key, path string) string {
	k, err := registry.OpenKey(hive, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	value, _, err := k.GetStringValue("")
	if err != nil {
		return ""
	}
	return value
}

func (r *windowsRegistrar) Register(req registration) (metadata.FileAssociationRecord, error) {
	progID := windowsProgID(req.PackageId, req.Spec.Extension)
	ext := strings.ToLower(req.Spec.Extension)
	description := req.Spec.Description
	if description == "" {
		description = req.Label + " file"
	}

	if err := setDefaultValue(r.path(progID), description); err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	if err := setDefaultValue(r.path(progID, "shell", "open", "command"), buildWindowsOpenCommand(req.ExePath)); err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	if err := setDefaultValue(r.path(progID, "DefaultIcon"), buildWindowsIcon(req.ExePath)); err != nil {
		logger.Log("WARNING: fileassoc: %v", err)
	}

	// Always offer the program in "Open with".
	withKey, _, err := registry.CreateKey(registry.CURRENT_USER, r.path(ext, "OpenWithProgids"), registry.SET_VALUE)
	if err != nil {
		return metadata.FileAssociationRecord{}, fmt.Errorf("create OpenWithProgids for %s: %w", ext, err)
	}
	err = withKey.SetStringValue(progID, "")
	withKey.Close()
	if err != nil {
		return metadata.FileAssociationRecord{}, fmt.Errorf("register %s in OpenWithProgids: %w", progID, err)
	}

	claimed, err := r.claimDefault(ext, progID)
	if err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	r.notify()

	return metadata.FileAssociationRecord{
		Extension:      req.Spec.Extension,
		ExePath:        req.ExePath,
		OwnerId:        progID,
		ClaimedDefault: claimed,
	}, nil
}

// claimDefault makes progID the default handler only when no other program
// owns the extension: no foreign UserChoice, and no foreign default in either
// the user or the machine hive.
func (r *windowsRegistrar) claimDefault(ext, progID string) (bool, error) {
	if choice := r.readUserChoice(ext); choice != "" && !strings.EqualFold(choice, progID) {
		logger.Log("WARNING: fileassoc: %s is the user's choice for %s; %s is available in Open with but not the default", choice, ext, progID)
		return false, nil
	}
	for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		current := readDefault(hive, r.path(ext))
		if current != "" && !strings.EqualFold(current, progID) {
			logger.Log("WARNING: fileassoc: %s is already handled by %s; %s is available in Open with but not the default", ext, current, progID)
			return false, nil
		}
	}
	if err := setDefaultValue(r.path(ext), progID); err != nil {
		return false, err
	}
	return true, nil
}

func deleteKeyTree(path string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	names, err := k.ReadSubKeyNames(-1)
	k.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := deleteKeyTree(path + `\` + name); err != nil {
			return err
		}
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, path); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

func (r *windowsRegistrar) Unregister(rec metadata.FileAssociationRecord) error {
	progID := rec.OwnerId
	if progID == "" {
		return nil
	}
	ext := strings.ToLower(rec.Extension)

	if err := deleteKeyTree(r.path(progID)); err != nil {
		return fmt.Errorf("delete ProgID %s: %w", progID, err)
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, r.path(ext, "OpenWithProgids"), registry.SET_VALUE); err == nil {
		if err := k.DeleteValue(progID); err != nil && err != registry.ErrNotExist {
			k.Close()
			return fmt.Errorf("remove %s from OpenWithProgids: %w", progID, err)
		}
		k.Close()
	}
	// Remove the default only if it is still ours.
	if rec.ClaimedDefault && strings.EqualFold(readDefault(registry.CURRENT_USER, r.path(ext)), progID) {
		k, err := registry.OpenKey(registry.CURRENT_USER, r.path(ext), registry.SET_VALUE)
		if err == nil {
			if err := k.DeleteValue(""); err != nil && err != registry.ErrNotExist {
				k.Close()
				return fmt.Errorf("clear default of %s: %w", ext, err)
			}
			k.Close()
		}
	}
	r.notify()
	return nil
}
