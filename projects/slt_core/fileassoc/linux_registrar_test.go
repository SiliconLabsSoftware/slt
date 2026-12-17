/*******************************************************************************
 * @file
 * @brief Tests creation of Linux desktop handlers and MIME type registrations.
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

// fakeRunner records commands and answers from a table keyed by the command line.
type fakeRunner struct {
	calls   []string
	outputs map[string]string
	errs    map[string]error
	onRun   func(name string, args []string)
}

func (f *fakeRunner) run(name string, args ...string) (string, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, line)
	if f.onRun != nil {
		f.onRun(name, args)
	}
	for prefix, err := range f.errs {
		if strings.HasPrefix(line, prefix) {
			return "", err
		}
	}
	for prefix, out := range f.outputs {
		if strings.HasPrefix(line, prefix) {
			return out, nil
		}
	}
	return "", nil
}

func newTestLinuxRegistrar(t *testing.T, runner *fakeRunner) (*linuxRegistrar, string) {
	home := slttestlib.TempDir(t)
	config := filepath.Join(home, ".config")
	dataDirs := []string{filepath.Join(home, ".local", "share"), filepath.Join(home, "usr", "share")}
	return &linuxRegistrar{
		homeDir:   func() (string, error) { return home, nil },
		configDir: func() (string, error) { return config, nil },
		dataDirs:  func() []string { return dataDirs },
		run:       runner.run,
	}, home
}

// writeSystemGlobs2 creates the system globs2 file of the test registrar.
func writeSystemGlobs2(t *testing.T, home, content string) {
	t.Helper()
	dir := filepath.Join(home, "usr", "share", "mime")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "globs2"), []byte(content), 0o644))
}

func linuxRequest() registration {
	return registration{
		PackageId: "radioconf",
		Label:     "Radio Config",
		ExePath:   "/opt/radioconf/bin/radioconf",
		Spec:      metadata.ApackAssociation{Executable: "radioconf", Extension: ".radioconf", Description: "Radio configuration", Mime: "application/x-silabs-radioconf"},
	}
}

func TestLinuxRegisterWritesFilesAndClaimsDefault(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)

	mimeFile := filepath.Join(home, ".local", "share", "mime", "packages", "slt-radioconf-radioconf.xml")
	desktopFile := filepath.Join(home, ".local", "share", "applications", "slt-radioconf-radioconf.desktop")
	assert.Equal(t, []string{mimeFile, desktopFile}, rec.Paths)
	assert.Equal(t, "slt-radioconf-radioconf.desktop", rec.OwnerId)
	assert.Equal(t, "application/x-silabs-radioconf", rec.Mime)
	assert.True(t, rec.ClaimedDefault)

	mimeData, err := os.ReadFile(mimeFile)
	require.NoError(t, err)
	assert.Contains(t, string(mimeData), `<glob pattern="*.radioconf"/>`)
	desktopData, err := os.ReadFile(desktopFile)
	require.NoError(t, err)
	assert.Contains(t, string(desktopData), `Exec="/opt/radioconf/bin/radioconf" %f`)

	assert.Contains(t, runner.calls, "update-mime-database "+filepath.Join(home, ".local", "share", "mime"))
	assert.Contains(t, runner.calls, "update-desktop-database "+filepath.Join(home, ".local", "share", "applications"))
	assert.Contains(t, runner.calls, "xdg-mime default slt-radioconf-radioconf.desktop application/x-silabs-radioconf")
}

func TestLinuxRegisterUsesXdgDataHome(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	dataHome := filepath.Join(home, "custom-data")
	reg.dataDirs = func() []string { return []string{dataHome, filepath.Join(home, "system-share")} }

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)

	assert.Equal(t, []string{
		filepath.Join(dataHome, "mime", "packages", "slt-radioconf-radioconf.xml"),
		filepath.Join(dataHome, "applications", "slt-radioconf-radioconf.desktop"),
	}, rec.Paths)
	assert.Contains(t, runner.calls, "update-mime-database "+filepath.Join(dataHome, "mime"))
	assert.Contains(t, runner.calls, "update-desktop-database "+filepath.Join(dataHome, "applications"))
}

func TestDefaultLinuxDataDirsUsesXdgDataHome(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/custom/data")
	t.Setenv("XDG_DATA_DIRS", "/system/one:/system/two")

	assert.Equal(t, []string{"/custom/data", "/system/one", "/system/two"}, defaultLinuxDataDirs())
}

func TestLinuxRegisterLeavesForeignDefault(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"xdg-mime query default": "other-editor.desktop\n"}}
	reg, _ := newTestLinuxRegistrar(t, runner)

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	assert.False(t, rec.ClaimedDefault)
	for _, call := range runner.calls {
		assert.False(t, strings.HasPrefix(call, "xdg-mime default"), "must not override another default: %s", call)
	}
}

func TestLinuxRegisterKeepsOwnDefault(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"xdg-mime query default": "slt-radioconf-radioconf.desktop\n"}}
	reg, _ := newTestLinuxRegistrar(t, runner)

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	assert.True(t, rec.ClaimedDefault)
}

func TestLinuxRegisterJoinsExistingMimeType(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	writeSystemGlobs2(t, home, "# comment\n50:text/x-radioconf:*.radioconf\n")

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)

	desktopFile := filepath.Join(home, ".local", "share", "applications", "slt-radioconf-radioconf.desktop")
	assert.Equal(t, []string{desktopFile}, rec.Paths)
	assert.Equal(t, "text/x-radioconf", rec.Mime)
	assert.True(t, rec.ClaimedDefault)
	_, statErr := os.Stat(filepath.Join(home, ".local", "share", "mime", "packages", "slt-radioconf-radioconf.xml"))
	assert.True(t, os.IsNotExist(statErr), "must not declare a competing glob")
	desktopData, err := os.ReadFile(desktopFile)
	require.NoError(t, err)
	assert.Contains(t, string(desktopData), "MimeType=text/x-radioconf;")
	assert.Contains(t, runner.calls, "xdg-mime default slt-radioconf-radioconf.desktop text/x-radioconf")
}

func TestLinuxRegisterJoinsExistingMimeTypeWithoutTakingDefault(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"xdg-mime query default text/x-radioconf": "other-editor.desktop\n"}}
	reg, home := newTestLinuxRegistrar(t, runner)
	writeSystemGlobs2(t, home, "50:text/x-radioconf:*.RADIOCONF\n")

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	assert.Equal(t, "text/x-radioconf", rec.Mime)
	assert.False(t, rec.ClaimedDefault)
	for _, call := range runner.calls {
		assert.False(t, strings.HasPrefix(call, "xdg-mime default"), "must not override another default: %s", call)
	}
}

func TestLinuxRegisterIgnoresCaseSensitiveMismatchAndOwnTypes(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	writeSystemGlobs2(t, home, "50:text/x-other:*.RADIOCONF:cs\n50:application/x-silabs-radioconf:*.radioconf\n")

	// An earlier SLT mime package declaring another type for the extension is not foreign.
	packages := filepath.Join(home, ".local", "share", "mime", "packages")
	require.NoError(t, os.MkdirAll(packages, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(packages, "slt-old-radioconf.xml"),
		[]byte(buildLinuxMimeXML("application/x-slt-old-radioconf", "old", ".radioconf")), 0o644))
	userMime := filepath.Join(home, ".local", "share", "mime")
	require.NoError(t, os.WriteFile(filepath.Join(userMime, "globs2"), []byte("50:application/x-slt-old-radioconf:*.radioconf\n"), 0o644))

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	assert.Equal(t, "application/x-silabs-radioconf", rec.Mime)
	assert.Len(t, rec.Paths, 2)
}

func TestMatchGlobs2PicksHighestWeight(t *testing.T) {
	content := "40:text/low:*.cfg\n80:text/high:*.cfg\nbad line\nbad:text/invalid-weight:*.cfg\n60:text/other:*.conf\n"
	mime, weight := matchGlobs2(content, ".cfg", map[string]bool{})
	assert.Equal(t, "text/high", mime)
	assert.Equal(t, 80, weight)
	mime, _ = matchGlobs2(content, ".cfg", map[string]bool{"text/high": true})
	assert.Equal(t, "text/low", mime)
	mime, weight = matchGlobs2(content, ".none", map[string]bool{})
	assert.Empty(t, mime)
	assert.Equal(t, -1, weight)
}

func TestLinuxRegisterToleratesMissingHelperTools(t *testing.T) {
	runner := &fakeRunner{errs: map[string]error{
		"update-mime-database":    errors.New("not found"),
		"update-desktop-database": errors.New("not found"),
		"xdg-mime":                errors.New("not found"),
	}}
	reg, home := newTestLinuxRegistrar(t, runner)

	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	assert.False(t, rec.ClaimedDefault)
	_, statErr := os.Stat(filepath.Join(home, ".local", "share", "applications", "slt-radioconf-radioconf.desktop"))
	assert.NoError(t, statErr)
}

func TestLinuxRegisterDerivesMimeAndDescription(t *testing.T) {
	runner := &fakeRunner{}
	reg, _ := newTestLinuxRegistrar(t, runner)
	req := linuxRequest()
	req.Spec.Mime = ""
	req.Spec.Description = ""

	rec, err := reg.Register(req)
	require.NoError(t, err)
	assert.Equal(t, "application/x-slt-radioconf-radioconf", rec.Mime)
	data, err := os.ReadFile(rec.Paths[0])
	require.NoError(t, err)
	assert.Contains(t, string(data), "<comment>Radio Config file</comment>")
}

func TestLinuxRegisterHomeError(t *testing.T) {
	reg := &linuxRegistrar{homeDir: func() (string, error) { return "", errors.New("no home") }, run: (&fakeRunner{}).run}
	_, err := reg.Register(linuxRequest())
	assert.ErrorContains(t, err, "no home")
}

func TestLinuxUnregisterRemovesFiles(t *testing.T) {
	runner := &fakeRunner{}
	reg, _ := newTestLinuxRegistrar(t, runner)
	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)

	runner.calls = nil
	require.NoError(t, reg.Unregister(rec))
	for _, p := range rec.Paths {
		_, statErr := os.Stat(p)
		assert.True(t, os.IsNotExist(statErr), p)
	}
	assert.Len(t, runner.calls, 2)

	// Removing again is not an error.
	assert.NoError(t, reg.Unregister(rec))
}

// writeMimeApps creates ~/.config/mimeapps.list under the test home with the given content.
func writeMimeApps(t *testing.T, home, content string) string {
	t.Helper()
	dir := filepath.Join(home, ".config")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, "mimeapps.list")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestLinuxUnregisterReleasesClaimedDefault(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	require.True(t, rec.ClaimedDefault)

	path := writeMimeApps(t, home, "[Default Applications]\n"+
		"application/x-silabs-radioconf=slt-radioconf-radioconf.desktop;\n"+
		"text/plain=other-editor.desktop;\n")

	require.NoError(t, reg.Unregister(rec))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "application/x-silabs-radioconf")
	assert.Contains(t, string(data), "text/plain=other-editor.desktop;")
}

func TestLinuxUnregisterKeepsOtherHandlersForMime(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)

	path := writeMimeApps(t, home, "[Default Applications]\n"+
		"application/x-silabs-radioconf=other.desktop;slt-radioconf-radioconf.desktop;\n"+
		"[Added Associations]\n"+
		"application/x-silabs-radioconf=slt-radioconf-radioconf.desktop;\n")

	require.NoError(t, reg.Unregister(rec))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "[Default Applications]\n"+
		"application/x-silabs-radioconf=other.desktop;\n"+
		"[Added Associations]\n"+
		"application/x-silabs-radioconf=slt-radioconf-radioconf.desktop;\n", string(data))
}

func TestLinuxUnregisterLeavesDefaultWhenNotClaimed(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{"xdg-mime query default": "other-editor.desktop\n"}}
	reg, home := newTestLinuxRegistrar(t, runner)
	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)
	require.False(t, rec.ClaimedDefault)

	content := "[Default Applications]\napplication/x-silabs-radioconf=slt-radioconf-radioconf.desktop;\n"
	path := writeMimeApps(t, home, content)

	require.NoError(t, reg.Unregister(rec))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, content, string(data))
}

func TestLinuxUnregisterWithoutMimeAppsFile(t *testing.T) {
	runner := &fakeRunner{}
	reg, _ := newTestLinuxRegistrar(t, runner)
	rec, err := reg.Register(linuxRequest())
	require.NoError(t, err)

	assert.NoError(t, reg.Unregister(rec))
}

func TestRemoveMimeDefault(t *testing.T) {
	const mime = "application/x-silabs-radioconf"
	const owner = "slt-radioconf-radioconf.desktop"
	tests := []struct {
		name    string
		content string
		want    string
		changed bool
	}{
		{"no entry", "[Default Applications]\ntext/plain=a.desktop;\n", "[Default Applications]\ntext/plain=a.desktop;\n", false},
		{"only owner removes line", "[Default Applications]\n" + mime + "=" + owner + ";\n", "[Default Applications]\n", true},
		{"other handler kept", "[Default Applications]\n" + mime + "=a.desktop;" + owner + ";\n", "[Default Applications]\n" + mime + "=a.desktop;\n", true},
		{"prefix mime not matched", "[Default Applications]\napplication/x-silabs-radioconf-extra=" + owner + ";\n", "[Default Applications]\napplication/x-silabs-radioconf-extra=" + owner + ";\n", false},
		{"other section untouched", "[Added Associations]\n" + mime + "=" + owner + ";\n", "[Added Associations]\n" + mime + "=" + owner + ";\n", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, changed := removeMimeDefault(tc.content, mime, owner)
			assert.Equal(t, tc.changed, changed)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLinuxUnregisterReportsRemovalFailure(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	// A non-empty directory cannot be removed with os.Remove.
	blocked := filepath.Join(home, "blocked")
	require.NoError(t, os.MkdirAll(filepath.Join(blocked, "child"), 0o755))

	err := reg.Unregister(metadata.FileAssociationRecord{Extension: ".x", Paths: []string{blocked}})
	assert.Error(t, err)
}

func TestLinuxRegisterReportsDirectoryCreationError(t *testing.T) {
	runner := &fakeRunner{}
	reg, home := newTestLinuxRegistrar(t, runner)
	mimeRoot := filepath.Join(home, ".local", "share", "mime")
	mimePackages := filepath.Join(mimeRoot, "packages")
	require.NoError(t, os.MkdirAll(mimeRoot, 0o755))
	require.NoError(t, os.WriteFile(mimePackages, []byte("not a directory"), 0o644))

	_, err := reg.Register(linuxRequest())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "create "+mimePackages)
}
