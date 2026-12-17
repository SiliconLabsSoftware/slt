/*******************************************************************************
 * @file
 * @brief Tests catalog ordering, availability, and installation location confirmation.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

//Package commands unit tests
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	"slt/slt_libs/installations"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/settings"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestInstallationListOrdersActiveFirstAndMarksMissingEntries(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	first := filepath.Join(slttestlib.TempDir(t), "first", "slt")
	active := filepath.Join(slttestlib.TempDir(t), "active", "slt")
	require.NoError(t, os.MkdirAll(global, 0o755))
	require.NoError(t, os.MkdirAll(active, 0o755))

	catalogAPI := installations.NewInstallationsAPI(global)
	_, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, catalogAPI.Save(installations.Catalog{
		Active:  active,
		Entries: []installations.Entry{{Path: global}, {Path: first}, {Path: active}},
	}))

	core, ctrl := newInstallationListCore(t, global)
	defer ctrl.Finish()
	lockCalls := 0
	core.lockCoreFn = func() (func(), error) {
		lockCalls++
		return func() {}, nil
	}

	result, err := core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, metadata.InstallationList{
		Active: active,
		Installations: []metadata.InstallationInfo{
			{Path: active, PackageCount: packageCountPointer(0)},
			{Path: global, PackageCount: packageCountPointer(0)},
			{Path: first, Missing: true},
		},
	}, result)
	assert.Zero(t, lockCalls)
}

func TestInstallationListPersistsMigrationUnderCoreLock(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	core, ctrl := newInstallationListCore(t, global)
	defer ctrl.Finish()

	locked := false
	lockCalls := 0
	core.lockCoreFn = func() (func(), error) {
		lockCalls++
		locked = true
		return func() { locked = false }, nil
	}

	result, err := core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, 1, lockCalls)
	assert.False(t, locked)
	assert.Equal(t, global, result.Active)
	assert.Equal(t, []metadata.InstallationInfo{{Path: global, PackageCount: packageCountPointer(0)}}, result.Installations)

	// The persisted catalog is now valid, so a later list is read-only.
	_, err = core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, 1, lockCalls)
}

func TestInstallationListPersistsRepairUnderCoreLock(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	active := filepath.Join(slttestlib.TempDir(t), "active", "slt")
	catalogAPI := installations.NewInstallationsAPI(global)
	_, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
		Active:  active,
		Entries: []settings.InstallationEntry{{Path: global}, {Path: global}},
	}))

	core, ctrl := newInstallationListCore(t, global)
	defer ctrl.Finish()
	lockCalls := 0
	core.lockCoreFn = func() (func(), error) {
		lockCalls++
		return func() {}, nil
	}

	result, err := core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, 1, lockCalls)
	assert.Equal(t, active, result.Active)
	assert.Equal(t, []metadata.InstallationInfo{
		{Path: active, Missing: true},
		{Path: global, PackageCount: packageCountPointer(0)},
	}, result.Installations)

	// The repaired catalog is persisted, so a later list is read-only.
	_, err = core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, 1, lockCalls)

	persisted, err := settings.LoadInstallations(global)
	require.NoError(t, err)
	assert.Equal(t, active, persisted.Active)
	assert.Equal(t, []settings.InstallationEntry{{Path: global}, {Path: active}}, persisted.Entries)
}

func TestInstallationListMarksCataloguedFileMissing(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	file := filepath.Join(slttestlib.TempDir(t), "file", "slt")
	require.NoError(t, os.MkdirAll(global, 0o755))
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
	require.NoError(t, os.WriteFile(file, []byte("not an installation directory"), 0o600))

	catalogAPI := installations.NewInstallationsAPI(global)
	_, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, catalogAPI.Save(installations.Catalog{
		Active:  global,
		Entries: []installations.Entry{{Path: global}, {Path: file}},
	}))

	core, ctrl := newInstallationListCore(t, global)
	defer ctrl.Finish()
	result, err := core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, []metadata.InstallationInfo{
		{Path: global, PackageCount: packageCountPointer(0)},
		{Path: file, Missing: true},
	}, result.Installations)
}

func TestInstallationListDoesNotDuplicateWindowsCaseOnlyActiveEntry(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows path identity is case-insensitive")
	}

	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	active := strings.ToLower(global)
	entry := strings.ToUpper(global)
	require.NoError(t, os.MkdirAll(global, 0o755))
	catalogAPI := installations.NewInstallationsAPI(global)
	_, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
		Active:  active,
		Entries: []settings.InstallationEntry{{Path: entry}},
	}))

	core, ctrl := newInstallationListCore(t, global)
	defer ctrl.Finish()
	result, err := core.InstallationList()
	require.NoError(t, err)
	assert.Equal(t, metadata.InstallationList{
		Active:        active,
		Installations: []metadata.InstallationInfo{{Path: active, PackageCount: packageCountPointer(0)}},
	}, result)
}

func TestInstallationListCountsTopLevelPackagesPerInstallation(t *testing.T) {
	active := filepath.Join(slttestlib.TempDir(t), "active", "slt")
	other := filepath.Join(slttestlib.TempDir(t), "other", "slt")
	require.NoError(t, os.MkdirAll(active, 0o755))
	require.NoError(t, os.MkdirAll(other, 0o755))
	local := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "tool", PackageType: "tool"}},
		{Package: metadata.Package{Id: "archive", PackageType: "archive"}},
		{Package: metadata.Package{Id: "hidden", Hidden: true}},
		{Package: metadata.Package{Id: "subpkg", SubPackage: true}},
		{Package: metadata.Package{Id: "system", PackageType: "system"}},
	}
	data, err := json.Marshal(local)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(active, "local.json"), data, 0o600))

	catalog := installations.Catalog{
		Active:  active,
		Entries: []installations.Entry{{Path: active}, {Path: other}},
	}
	result, err := installationListFromCatalog(catalog)
	require.NoError(t, err)
	assert.Equal(t, metadata.InstallationList{
		Active: active,
		Installations: []metadata.InstallationInfo{
			{Path: active, PackageCount: packageCountPointer(2)},
			{Path: other, PackageCount: packageCountPointer(0)},
		},
	}, result)
}

func TestInstallationListKeepsEntryWhenLocalPackageCountCannotBeRead(t *testing.T) {
	active := filepath.Join(slttestlib.TempDir(t), "active", "slt")
	require.NoError(t, os.MkdirAll(active, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(active, "local.json"), []byte("{"), 0o600))

	result, err := installationListFromCatalog(installations.Catalog{
		Active:  active,
		Entries: []installations.Entry{{Path: active}},
	})
	require.NoError(t, err)
	assert.Equal(t, active, result.Active)
	assert.Equal(t, []metadata.InstallationInfo{{Path: active}}, result.Installations)
}

func TestInstallationPackageCountWaitsForLocalWriter(t *testing.T) {
	dir := slttestlib.TempDir(t)
	local := filepath.Join(dir, "local.json")
	lock := filepath.Join(dir, "local.lock")
	require.NoError(t, os.WriteFile(local, []byte(`[{"id":"old"}]`), 0o600))

	// Use the same Util mutex entry point as SaveLocals, with an explicit fixture
	// target so this test never resolves the developer's active installation.
	writer := util.NewUtilAPI()
	unlock, err := writer.FileMutexLock(lock)
	require.NoError(t, err)
	var once sync.Once
	release := func() { once.Do(func() { writer.FileMutexUnlock(unlock, lock) }) }
	t.Cleanup(release)
	started := make(chan struct{})
	done := make(chan struct{})
	result := make(chan *int, 1)
	go func() {
		defer close(done)
		close(started)
		result <- installationPackageCount(dir, false)
	}()
	t.Cleanup(func() {
		release()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("count reader did not finish after releasing the writer lock")
		}
	})
	<-started
	select {
	case <-result:
		t.Fatal("count read completed while the package writer held local.lock")
	case <-time.After(100 * time.Millisecond):
	}

	// Simulate SaveLocals' atomic commit while it still owns local.lock. In
	// particular, no count reader may have local.json open during Windows rename.
	updated := []byte(`[{"id":"one"},{"id":"two"}]`)
	copy := filepath.Join(dir, "local.json.copy")
	require.NoError(t, os.WriteFile(copy, updated, 0o600))
	require.NoError(t, os.Rename(copy, local))
	release()
	select {
	case count := <-result:
		require.NotNil(t, count)
		assert.Equal(t, 2, *count, "reader must observe the writer's committed snapshot")
	case <-time.After(3 * time.Second):
		t.Fatal("count reader remained blocked after the writer committed")
	}
	contents, err := os.ReadFile(local)
	require.NoError(t, err)
	assert.Equal(t, updated, contents, "counting must not rewrite local.json")
}

func TestInstallationPackageCountReleasesLocalLock(t *testing.T) {
	tests := []struct {
		name             string
		contents         string
		missingLocal     bool
		localIsDirectory bool
		want             *int
	}{
		{name: "valid JSON", contents: `[{"id":"package"}]`, want: packageCountPointer(1)},
		{name: "invalid JSON", contents: `{`},
		{name: "read failure", localIsDirectory: true},
		{name: "missing local state", missingLocal: true, want: packageCountPointer(0)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := slttestlib.TempDir(t)
			local := filepath.Join(dir, "local.json")
			if test.localIsDirectory {
				require.NoError(t, os.Mkdir(local, 0o755))
			} else if !test.missingLocal {
				require.NoError(t, os.WriteFile(local, []byte(test.contents), 0o600))
			}
			assert.Equal(t, test.want, installationPackageCount(dir, false))
			_, err := os.Stat(filepath.Join(dir, "local.lock"))
			require.NoError(t, err, "do not remove the shared lock file after reading")

			// A later writer must acquire the mutex after every read/decode outcome.
			finished := make(chan error, 1)
			go func() {
				writer := util.NewUtilAPI()
				lock := filepath.Join(dir, "local.lock")
				unlock, err := writer.FileMutexLock(lock)
				if err != nil {
					finished <- err
					return
				}
				if !test.localIsDirectory {
					copy := filepath.Join(dir, "local.json.copy")
					err = os.WriteFile(copy, []byte("[]\n"), 0o600)
					if err == nil {
						err = os.Rename(copy, local)
					}
				}
				writer.FileMutexUnlock(unlock, lock)
				finished <- err
			}()
			select {
			case err := <-finished:
				require.NoError(t, err)
			case <-time.After(3 * time.Second):
				t.Fatal("local.lock was not released after counting")
			}
		})
	}
}

func TestInstallationListKeepsEntryWhenCountLockFails(t *testing.T) {
	dir := slttestlib.TempDir(t)
	local := filepath.Join(dir, "local.json")
	contents := []byte(`[{"id":"package"}]`)
	require.NoError(t, os.WriteFile(local, contents, 0o600))
	// A directory at the mutex path forces a deterministic cross-platform error.
	require.NoError(t, os.Mkdir(filepath.Join(dir, "local.lock"), 0o755))
	result, err := installationListFromCatalog(installations.Catalog{
		Active: dir, Entries: []installations.Entry{{Path: dir}},
	})
	require.NoError(t, err)
	assert.Equal(t, []metadata.InstallationInfo{{Path: dir}}, result.Installations)
	unchanged, err := os.ReadFile(local)
	require.NoError(t, err)
	assert.Equal(t, contents, unchanged)
}

func TestInstallationPackageCountDoesNotCreateMissingDirectory(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(fmt.Sprintf("missing flag %t", missing), func(t *testing.T) {
			dir := filepath.Join(slttestlib.TempDir(t), "absent", "slt")
			assert.Nil(t, installationPackageCount(dir, missing))
			_, err := os.Stat(filepath.Dir(dir))
			assert.True(t, os.IsNotExist(err), "counting must not recreate a disappeared target")
		})
	}
}

func TestInstallationListRejectsInvalidCatalogWithoutLock(t *testing.T) {
	tests := []struct {
		name     string
		contents func(global string) string
		wantErr  string
	}{
		{
			name: "overlapping entries",
			contents: func(global string) string {
				child := filepath.Join(global, "child", "slt")
				return fmt.Sprintf("[installations]\nactive = %q\n\n[[installations.entries]]\npath = %q\n\n[[installations.entries]]\npath = %q\n", global, global, child)
			},
			wantErr: "installation paths overlap",
		},
		{
			name: "empty active",
			contents: func(string) string {
				return "[installations]\nactive = \"\"\n"
			},
			wantErr: "active must be non-empty",
		},
		{
			name: "unknown installations key",
			contents: func(global string) string {
				return fmt.Sprintf("[installations]\nactive = %q\nunknown = true\n", global)
			},
			wantErr: "contains unknown key",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
			require.NoError(t, os.MkdirAll(global, 0o755))
			contents := test.contents(global)
			require.NoError(t, os.WriteFile(settings.Path(global), []byte(contents), 0o600))

			core, ctrl := newInstallationListCore(t, global)
			defer ctrl.Finish()
			lockCalls := 0
			core.lockCoreFn = func() (func(), error) {
				lockCalls++
				return func() {}, nil
			}

			_, err := core.InstallationList()
			require.ErrorContains(t, err, test.wantErr)
			assert.Zero(t, lockCalls)
			persisted, readErr := os.ReadFile(settings.Path(global))
			require.NoError(t, readErr)
			assert.Equal(t, contents, string(persisted))
		})
	}
}

func TestInstallationListReturnsLockFailureWithoutWriting(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	core, ctrl := newInstallationListCore(t, global)
	defer ctrl.Finish()
	core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock busy") }

	_, err := core.InstallationList()
	require.ErrorContains(t, err, "lock busy")
	_, statErr := os.Stat(settings.Path(global))
	assert.True(t, os.IsNotExist(statErr))
}

func TestInstallationDirectoryMissing(t *testing.T) {
	missing, err := installationDirectoryMissing(filepath.Join(slttestlib.TempDir(t), "missing", "slt"))
	require.NoError(t, err)
	assert.True(t, missing)

	file := filepath.Join(slttestlib.TempDir(t), "not-a-directory")
	require.NoError(t, os.WriteFile(file, []byte("not a directory"), 0o600))
	missing, err = installationDirectoryMissing(file)
	require.NoError(t, err)
	assert.True(t, missing)
}

func TestCoreImplementsInstallationListAPI(t *testing.T) {
	var _ CoreAPI = (*Core)(nil)
}

func newInstallationListCore(t *testing.T, globalSltDir string) (*Core, *gomock.Controller) {
	t.Helper()
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(globalSltDir)
	return &Core{util: utilMock}, ctrl
}

func packageCountPointer(count int) *int {
	return &count
}

// Inject only listing inspection failures: catalog validation and mutation still
// use the real filesystem. These tests must not run in parallel.
func stubInstallationStatFailures(t *testing.T, failures map[string]error) {
	t.Helper()
	original := statInstallationDirectory
	statInstallationDirectory = func(path string) (os.FileInfo, error) {
		if err := failures[path]; err != nil {
			return nil, err
		}
		return original(path)
	}
	t.Cleanup(func() { statInstallationDirectory = original })
}

func TestInstallationListRetainsAllRowsOnInspectionFailures(t *testing.T) {
	root := slttestlib.TempDir(t)
	first := filepath.Join(root, "first", "slt")
	active := filepath.Join(root, "active", "slt")
	healthy := filepath.Join(root, "healthy", "slt")
	missing := filepath.Join(root, "missing", "slt")
	require.NoError(t, os.MkdirAll(healthy, 0o755))
	activeErr := errors.New("active inspection denied")
	firstErr := errors.New("first inspection denied")
	stubInstallationStatFailures(t, map[string]error{active: activeErr, first: firstErr})

	result, err := installationListFromCatalog(installations.Catalog{
		Active:  active,
		Entries: []installations.Entry{{Path: first}, {Path: active}, {Path: healthy}, {Path: missing}},
	})
	require.ErrorIs(t, err, activeErr)
	require.ErrorIs(t, err, firstErr)
	assert.Equal(t, metadata.InstallationList{Active: active, Installations: []metadata.InstallationInfo{
		{Path: active}, {Path: first}, {Path: healthy, PackageCount: packageCountPointer(0)}, {Path: missing, Missing: true},
	}}, result)
}

func TestInstallationListReportsLocationConfirmed(t *testing.T) {
	tests := []struct {
		name      string
		confirmed bool
	}{
		{name: "absent flag is false"},
		{name: "stored flag is true", confirmed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
			require.NoError(t, os.MkdirAll(global, 0o755))
			_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
			require.NoError(t, err)
			if tt.confirmed {
				require.NoError(t, settings.SetInstallationsLocationConfirmed(global, true))
			}

			core, ctrl := newInstallationListCore(t, global)
			defer ctrl.Finish()
			result, err := core.InstallationList()
			require.NoError(t, err)
			assert.Equal(t, tt.confirmed, result.LocationConfirmed)
		})
	}
}

func TestInstallationConfirmLocation(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "active path sets the flag without changing the catalog",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
				require.NoError(t, err)
				before, err := settings.LoadInstallations(global)
				require.NoError(t, err)

				core, ctrl := newInstallationListCore(t, global)
				defer ctrl.Finish()
				locked := false
				core.lockCoreFn = func() (func(), error) {
					locked = true
					return func() { locked = false }, nil
				}
				result, err := core.InstallationConfirmLocation(global)
				require.NoError(t, err)
				assert.False(t, locked)
				assert.True(t, result.LocationConfirmed)
				after, err := settings.LoadInstallations(global)
				require.NoError(t, err)
				assert.True(t, after.LocationConfirmed)
				assert.Equal(t, before.Active, after.Active)
				assert.Equal(t, before.Entries, after.Entries)
			},
		},
		{
			name: "parent of the active installation is rejected without writing",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
				require.NoError(t, err)
				core, ctrl := newInstallationListCore(t, global)
				defer ctrl.Finish()
				core.lockCoreFn = func() (func(), error) { return func() {}, nil }

				_, err = core.InstallationConfirmLocation(filepath.Dir(global))
				var validation *InstallationValidationError
				require.ErrorAs(t, err, &validation)
				section, err := settings.LoadInstallations(global)
				require.NoError(t, err)
				assert.False(t, section.LocationConfirmed)
			},
		},
		{
			name: "a different installation is rejected without writing",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				other := filepath.Join(root, "other", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				require.NoError(t, os.MkdirAll(other, 0o755))
				_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
				require.NoError(t, err)
				require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
					Active:  global,
					Entries: []settings.InstallationEntry{{Path: global}, {Path: other}},
				}))
				before, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)

				core, ctrl := newInstallationListCore(t, global)
				defer ctrl.Finish()
				core.lockCoreFn = func() (func(), error) { return func() {}, nil }
				_, err = core.InstallationConfirmLocation(other)
				require.ErrorContains(t, err, "not the active installation")
				after, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)
				assert.Equal(t, before, after)
			},
		},
		{
			name: "a missing active installation is rejected",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				missing := filepath.Join(root, "missing", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
				require.NoError(t, err)
				require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
					Active:  missing,
					Entries: []settings.InstallationEntry{{Path: missing}},
				}))
				before, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)

				core, ctrl := newInstallationListCore(t, global)
				defer ctrl.Finish()
				core.lockCoreFn = func() (func(), error) { return func() {}, nil }
				_, err = core.InstallationConfirmLocation(missing)
				require.ErrorContains(t, err, "not present")
				after, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)
				assert.Equal(t, before, after)
			},
		},
		{
			name: "a lock failure leaves the flag unset",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
				require.NoError(t, err)
				before, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)

				core, ctrl := newInstallationListCore(t, global)
				defer ctrl.Finish()
				core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock failed") }
				_, err = core.InstallationConfirmLocation(global)
				require.ErrorContains(t, err, "lock failed")
				after, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)
				assert.Equal(t, before, after)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
