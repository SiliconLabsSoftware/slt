//go:build windows

/*******************************************************************************
 * @file
 * @brief Tests registration of Windows ProgIDs while respecting user-selected defaults.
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
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"

	"slt/slt_core/metadata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newSandboxRegistrar points the registrar at a throwaway HKCU subtree, so the
// tests never touch the real file associations of the user.
func newSandboxRegistrar(t *testing.T) (*windowsRegistrar, string, *int) {
	t.Helper()
	base := fmt.Sprintf(`Software\SLTTest\fileassoc-%d`, time.Now().UnixNano())
	notified := 0
	reg := &windowsRegistrar{root: base + `\Classes`, fileExtsRoot: base + `\FileExts`, notify: func() { notified++ }}
	t.Cleanup(func() {
		_ = deleteKeyTree(base)
		// Drop the shared parent when no other test run is using it.
		_ = registry.DeleteKey(registry.CURRENT_USER, `Software\SLTTest`)
	})
	return reg, base, &notified
}

func windowsRequest() registration {
	return registration{
		PackageId: "radioconf",
		Label:     "Radio Config",
		ExePath:   `C:\Tools\radioconf.exe`,
		Spec:      metadata.ApackAssociation{Executable: "radioconf", Extension: ".RadioConf", Description: "Radio configuration"},
	}
}

func TestWindowsRegisterWritesProgIDAndClaimsDefault(t *testing.T) {
	reg, _, notified := newSandboxRegistrar(t)

	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)

	progID := "SiliconLabs.slt.radioconf.RadioConf"
	assert.Equal(t, progID, rec.OwnerId)
	assert.True(t, rec.ClaimedDefault)
	assert.Equal(t, 1, *notified)

	assert.Equal(t, "Radio configuration", readDefault(registry.CURRENT_USER, reg.path(progID)))
	assert.Equal(t, `"C:\Tools\radioconf.exe" "%1"`, readDefault(registry.CURRENT_USER, reg.path(progID, "shell", "open", "command")))
	assert.Equal(t, `"C:\Tools\radioconf.exe",0`, readDefault(registry.CURRENT_USER, reg.path(progID, "DefaultIcon")))
	assert.Equal(t, progID, readDefault(registry.CURRENT_USER, reg.path(".radioconf")))

	k, err := registry.OpenKey(registry.CURRENT_USER, reg.path(".radioconf", "OpenWithProgids"), registry.QUERY_VALUE)
	require.NoError(t, err)
	defer k.Close()
	_, _, err = k.GetValue(progID, nil)
	assert.NoError(t, err)
}

func TestWindowsRegisterKeepsForeignDefault(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	require.NoError(t, setDefaultValue(reg.path(".radioconf"), "OtherApp.File"))

	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)
	assert.False(t, rec.ClaimedDefault)
	assert.Equal(t, "OtherApp.File", readDefault(registry.CURRENT_USER, reg.path(".radioconf")))
	// Still offered in "Open with".
	k, err := registry.OpenKey(registry.CURRENT_USER, reg.path(".radioconf", "OpenWithProgids"), registry.QUERY_VALUE)
	require.NoError(t, err)
	defer k.Close()
	_, _, err = k.GetValue(rec.OwnerId, nil)
	assert.NoError(t, err)
}

func setUserChoice(t *testing.T, reg *windowsRegistrar, ext, progID string) {
	t.Helper()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, reg.fileExtsRoot+`\`+ext+`\UserChoice`, registry.SET_VALUE)
	require.NoError(t, err)
	defer k.Close()
	require.NoError(t, k.SetStringValue("ProgId", progID))
}

func TestWindowsRegisterKeepsForeignUserChoice(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	setUserChoice(t, reg, ".radioconf", "OtherApp.File")

	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)
	assert.False(t, rec.ClaimedDefault)
	assert.Empty(t, readDefault(registry.CURRENT_USER, reg.path(".radioconf")))
	k, err := registry.OpenKey(registry.CURRENT_USER, reg.path(".radioconf", "OpenWithProgids"), registry.QUERY_VALUE)
	require.NoError(t, err)
	defer k.Close()
	_, _, err = k.GetValue(rec.OwnerId, nil)
	assert.NoError(t, err)
}

func TestWindowsRegisterClaimsWhenUserChoiceIsOwn(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	setUserChoice(t, reg, ".radioconf", "SiliconLabs.slt.radioconf.RadioConf")

	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)
	assert.True(t, rec.ClaimedDefault)
}

func TestWindowsRegisterTwiceKeepsDefault(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	_, err := reg.Register(windowsRequest())
	require.NoError(t, err)
	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)
	assert.True(t, rec.ClaimedDefault)
}

func TestWindowsUnregisterRemovesEverythingItCreated(t *testing.T) {
	reg, _, notified := newSandboxRegistrar(t)
	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)

	require.NoError(t, reg.Unregister(rec))
	assert.Equal(t, 2, *notified)

	_, err = registry.OpenKey(registry.CURRENT_USER, reg.path(rec.OwnerId), registry.QUERY_VALUE)
	assert.ErrorIs(t, err, registry.ErrNotExist)
	assert.Empty(t, readDefault(registry.CURRENT_USER, reg.path(".radioconf")))
	k, err := registry.OpenKey(registry.CURRENT_USER, reg.path(".radioconf", "OpenWithProgids"), registry.QUERY_VALUE)
	require.NoError(t, err)
	defer k.Close()
	_, _, err = k.GetValue(rec.OwnerId, nil)
	assert.ErrorIs(t, err, registry.ErrNotExist)

	// Removing again is not an error.
	assert.NoError(t, reg.Unregister(rec))
}

func TestWindowsUnregisterKeepsDefaultChangedByUser(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	rec, err := reg.Register(windowsRequest())
	require.NoError(t, err)
	require.NoError(t, setDefaultValue(reg.path(".radioconf"), "OtherApp.File"))

	require.NoError(t, reg.Unregister(rec))
	assert.Equal(t, "OtherApp.File", readDefault(registry.CURRENT_USER, reg.path(".radioconf")))
}

func TestWindowsUnregisterWithoutOwnerIsNoop(t *testing.T) {
	reg, _, notified := newSandboxRegistrar(t)
	assert.NoError(t, reg.Unregister(metadata.FileAssociationRecord{Extension: ".radioconf"}))
	assert.Equal(t, 0, *notified)
}

func TestWindowsReadUserChoiceRejectsNonString(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	k, _, err := registry.CreateKey(registry.CURRENT_USER, reg.fileExtsRoot+`\.radioconf\UserChoice`, registry.SET_VALUE)
	require.NoError(t, err)
	require.NoError(t, k.SetDWordValue("ProgId", 1))
	require.NoError(t, k.Close())

	assert.Empty(t, reg.readUserChoice(".radioconf"))
}

func TestWindowsSetDefaultValueReportsRegistryErrors(t *testing.T) {
	t.Run("invalid key path", func(t *testing.T) {
		err := setDefaultValue("Software\\SLTTest\\bad\x00path", "value")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "create key HKCU")
	})

	t.Run("invalid value", func(t *testing.T) {
		reg, _, _ := newSandboxRegistrar(t)
		err := setDefaultValue(reg.path("bad-value"), "bad\x00value")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "set default of HKCU")
	})
}

func TestWindowsRegisterReportsInvalidValuesAndPaths(t *testing.T) {
	t.Run("description", func(t *testing.T) {
		reg, _, _ := newSandboxRegistrar(t)
		req := windowsRequest()
		req.Spec.Description = "bad\x00description"
		_, err := reg.Register(req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "set default of HKCU")
	})

	t.Run("open command", func(t *testing.T) {
		reg, _, _ := newSandboxRegistrar(t)
		req := windowsRequest()
		req.ExePath = "bad\x00path"
		_, err := reg.Register(req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "set default of HKCU")
	})

	t.Run("OpenWithProgids path", func(t *testing.T) {
		reg, _, _ := newSandboxRegistrar(t)
		req := windowsRequest()
		req.Spec.Extension = ".bad\x00extension"
		_, err := reg.Register(req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "create OpenWithProgids")
	})
}

func TestWindowsUnregisterAbsentRecord(t *testing.T) {
	reg, _, notified := newSandboxRegistrar(t)
	err := reg.Unregister(metadata.FileAssociationRecord{Extension: ".radioconf", OwnerId: "Missing.Handler"})
	require.NoError(t, err)
	assert.Equal(t, 1, *notified)
}

func TestWindowsUnregisterPreservesUnclaimedDefault(t *testing.T) {
	reg, _, _ := newSandboxRegistrar(t)
	require.NoError(t, setDefaultValue(reg.path(".radioconf"), "OtherApp.File"))
	require.NoError(t, reg.Unregister(metadata.FileAssociationRecord{
		Extension:      ".radioconf",
		OwnerId:        "Missing.Handler",
		ClaimedDefault: false,
	}))
	assert.Equal(t, "OtherApp.File", readDefault(registry.CURRENT_USER, reg.path(".radioconf")))
}

func TestNotifyAssocChanged(t *testing.T) {
	notifyAssocChanged()
}
