/*******************************************************************************
 * @file
 * @brief Tests creation and registration of macOS file handler bundles.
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
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDarwinRegistrar(t *testing.T, runner *fakeRunner) (*darwinRegistrar, string) {
	home := slttestlib.TempDir(t)
	// Behave like osacompile: create the applet bundle with an Info.plist.
	runner.onRun = func(name string, args []string) {
		if name == "osacompile" {
			bundle := args[1]
			_ = os.MkdirAll(filepath.Join(bundle, "Contents"), 0o755)
			_ = os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte("<plist/>"), 0o644)
		}
	}
	return &darwinRegistrar{homeDir: func() (string, error) { return home, nil }, run: runner.run}, home
}

func darwinRequest() registration {
	return registration{
		PackageId: "radioconf",
		Label:     "Radio Config",
		ExePath:   "/Applications/Radio.app/Contents/MacOS/radioconf",
		Spec: metadata.ApackAssociation{Executable: "radioconf", Extension: ".radioconf", Description: "Radio configuration",
			Mime: "application/x-silabs-radioconf", Uti: "com.silabs.radioconf"},
	}
}

func TestDarwinRegisterBuildsAppletAndRegistersIt(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestDarwinRegistrar(t, runner)

	rec, err := reg.Register(darwinRequest())
	require.NoError(t, err)

	bundle := filepath.Join(home, "Library", "Application Support", "SiliconLabs", "slt", "file-handlers", "radioconf-radioconf.app")
	assert.Equal(t, []string{bundle}, rec.Paths)
	assert.Equal(t, "com.silabs.slt.fileassoc.radioconf-radioconf", rec.OwnerId)
	assert.True(t, rec.ClaimedDefault)

	plist := filepath.Join(bundle, "Contents", "Info.plist")
	joined := strings.Join(runner.calls, "\n")
	assert.True(t, strings.HasPrefix(runner.calls[0], "osascript -l JavaScript -e "), runner.calls[0])
	assert.Contains(t, joined, "<key>LSHandlerRank</key><string>Default</string>")
	assert.Contains(t, joined, "osacompile -o "+bundle+" ")
	assert.Contains(t, joined, "plutil -replace CFBundleIdentifier -string com.silabs.slt.fileassoc.radioconf-radioconf "+plist)
	assert.Contains(t, joined, "plutil -replace CFBundleDocumentTypes -xml <array><dict>")
	assert.Contains(t, joined, "plutil -replace UTExportedTypeDeclarations -xml <array><dict>")
	assert.Contains(t, joined, "codesign --force --sign - "+bundle)
	assert.Contains(t, joined, macLsregister+" -f "+bundle)

	// The temporary script is removed after compilation.
	_, statErr := os.Stat(filepath.Join(filepath.Dir(bundle), "radioconf-radioconf.applescript"))
	assert.True(t, os.IsNotExist(statErr))
}

func TestDarwinRegisterSkipsExportedTypesWithoutUti(t *testing.T) {
	runner := &fakeRunner{}
	reg, _ := newTestDarwinRegistrar(t, runner)
	req := darwinRequest()
	req.Spec.Uti = ""

	_, err := reg.Register(req)
	require.NoError(t, err)
	assert.NotContains(t, strings.Join(runner.calls, "\n"), "UTExportedTypeDeclarations")
}

func TestDarwinRegisterCleansUpWhenCompileFails(t *testing.T) {
	runner := &fakeRunner{errs: map[string]error{"osacompile": errors.New("boom")}}
	reg, home := newTestDarwinRegistrar(t, runner)

	_, err := reg.Register(darwinRequest())
	assert.ErrorContains(t, err, "boom")
	entries, readErr := os.ReadDir(filepath.Join(home, "Library", "Application Support", "SiliconLabs", "slt", "file-handlers"))
	require.NoError(t, readErr)
	assert.Empty(t, entries)
}

func TestDarwinRegisterReportsHandlerDirectoryCreationError(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestDarwinRegistrar(t, runner)
	dir := filepath.Join(home, "Library", "Application Support", "SiliconLabs", "slt", "file-handlers")
	require.NoError(t, os.MkdirAll(filepath.Dir(dir), 0o755))
	require.NoError(t, os.WriteFile(dir, []byte("not a directory"), 0o644))

	_, err := reg.Register(darwinRequest())

	require.Error(t, err)
	assert.ErrorContains(t, err, "create "+dir)
}

func TestDarwinRegisterReportsScriptWriteError(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestDarwinRegistrar(t, runner)
	req := darwinRequest()
	dir := filepath.Join(home, "Library", "Application Support", "SiliconLabs", "slt", "file-handlers")
	scriptFile := filepath.Join(dir, macName(req.PackageId, req.Spec.Extension)+".applescript")
	require.NoError(t, os.MkdirAll(scriptFile, 0o755))

	_, err := reg.Register(req)

	require.Error(t, err)
	assert.ErrorContains(t, err, "write "+scriptFile)
}

func TestDarwinRegisterCleansUpWhenPlistPatchFails(t *testing.T) {
	runner := &fakeRunner{errs: map[string]error{"plutil": errors.New("bad plist")}}
	reg, home := newTestDarwinRegistrar(t, runner)

	_, err := reg.Register(darwinRequest())
	assert.ErrorContains(t, err, "bad plist")
	entries, readErr := os.ReadDir(filepath.Join(home, "Library", "Application Support", "SiliconLabs", "slt", "file-handlers"))
	require.NoError(t, readErr)
	assert.Empty(t, entries)
}

func TestDarwinRegisterToleratesCodesignAndLsregisterFailure(t *testing.T) {
	runner := &fakeRunner{errs: map[string]error{"codesign": errors.New("x"), macLsregister: errors.New("y")}}
	reg, _ := newTestDarwinRegistrar(t, runner)

	_, err := reg.Register(darwinRequest())
	assert.NoError(t, err)
}

func TestDarwinRegisterReplacesExistingBundle(t *testing.T) {
	runner := &fakeRunner{}
	reg, _ := newTestDarwinRegistrar(t, runner)
	_, err := reg.Register(darwinRequest())
	require.NoError(t, err)

	runner.calls = nil
	_, err = reg.Register(darwinRequest())
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(runner.calls[1], macLsregister+" -u "), runner.calls[1])
}

func TestDarwinRegisterIsAlternateWhenAnotherAppHandlesTheExtension(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"osascript": "com.silabs.radioconf\tcom.apple.TextEdit\n"}}
	reg, _ := newTestDarwinRegistrar(t, runner)

	rec, err := reg.Register(darwinRequest())
	require.NoError(t, err)
	assert.False(t, rec.ClaimedDefault)
	joined := strings.Join(runner.calls, "\n")
	assert.Contains(t, joined, "<key>LSHandlerRank</key><string>Alternate</string>")
	assert.Contains(t, joined, "UTExportedTypeDeclarations")
}

func TestDarwinRegisterClaimsWhenOwnAppletIsTheDefault(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"osascript": "com.silabs.radioconf\tcom.silabs.slt.fileassoc.radioconf-radioconf\n"}}
	reg, _ := newTestDarwinRegistrar(t, runner)

	rec, err := reg.Register(darwinRequest())
	require.NoError(t, err)
	assert.True(t, rec.ClaimedDefault)
	assert.Contains(t, strings.Join(runner.calls, "\n"), "<key>LSHandlerRank</key><string>Default</string>")
}

func TestDarwinRegisterReusesTypeDeclaredByAnotherApp(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"osascript": "com.vendor.radio\t\n"}}
	reg, _ := newTestDarwinRegistrar(t, runner)

	rec, err := reg.Register(darwinRequest())
	require.NoError(t, err)
	assert.True(t, rec.ClaimedDefault)
	joined := strings.Join(runner.calls, "\n")
	assert.Contains(t, joined, "<key>LSItemContentTypes</key><array><string>com.vendor.radio</string></array>")
	assert.NotContains(t, joined, "UTExportedTypeDeclarations")
}

func TestDarwinRegisterExportsOverDynamicType(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"osascript": "dyn.ah62d4rv4ge80\t\n"}}
	reg, _ := newTestDarwinRegistrar(t, runner)

	_, err := reg.Register(darwinRequest())
	require.NoError(t, err)
	assert.Contains(t, strings.Join(runner.calls, "\n"), "UTExportedTypeDeclarations")
}

func TestDarwinRegisterIsAlternateWhenProbeFails(t *testing.T) {
	runner := &fakeRunner{errs: map[string]error{"osascript": errors.New("no automation")}}
	reg, _ := newTestDarwinRegistrar(t, runner)

	rec, err := reg.Register(darwinRequest())
	require.NoError(t, err)
	assert.False(t, rec.ClaimedDefault)
	assert.Contains(t, strings.Join(runner.calls, "\n"), "<key>LSHandlerRank</key><string>Alternate</string>")
}

func TestDarwinUnregisterRemovesBundle(t *testing.T) {
	runner := &fakeRunner{}
	reg, _ := newTestDarwinRegistrar(t, runner)
	rec, err := reg.Register(darwinRequest())
	require.NoError(t, err)

	runner.calls = nil
	require.NoError(t, reg.Unregister(rec))
	_, statErr := os.Stat(rec.Paths[0])
	assert.True(t, os.IsNotExist(statErr))
	assert.Equal(t, []string{macLsregister + " -u " + rec.Paths[0]}, runner.calls)
	assert.NoError(t, reg.Unregister(rec))
}

func TestDarwinRegisterHomeError(t *testing.T) {
	reg := &darwinRegistrar{homeDir: func() (string, error) { return "", errors.New("no home") }, run: (&fakeRunner{}).run}
	_, err := reg.Register(darwinRequest())
	assert.ErrorContains(t, err, "no home")
}
