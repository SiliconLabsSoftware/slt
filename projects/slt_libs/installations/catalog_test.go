/*******************************************************************************
 * @file
 * @brief Tests loading, migration, repair, and persistence of installation catalogs.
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

package installations

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_libs/settings"
	slttestlib "slt/slt_test_lib"
)

func TestLoadOrMigrateAndSave(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	api := NewInstallationsAPI(global)
	c, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	require.Equal(t, global, c.Active)

	second := filepath.Join(slttestlib.TempDir(t), "work", "slt")
	c.Entries = append(c.Entries, Entry{Path: second})
	c.Active = second
	require.NoError(t, api.Save(c))
	loaded, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	assert.Equal(t, c, loaded)
}

func TestPrepareLoadOrMigrateReportsMigrationWithoutWriting(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	api := NewInstallationsAPI(global)

	catalog, needsPersistence, err := api.PrepareLoadOrMigrate(global)
	require.NoError(t, err)
	assert.True(t, needsPersistence)
	assert.Equal(t, Catalog{Active: global, Entries: []Entry{{Path: global}}}, catalog)
	_, err = os.Stat(settings.Path(global))
	assert.True(t, os.IsNotExist(err))
}

func TestPrepareLoadOrMigrateRejectsInvalidDefaultAndSettingsDirectory(t *testing.T) {
	api := NewInstallationsAPI(slttestlib.TempDir(t))
	_, _, err := api.PrepareLoadOrMigrate("")
	require.ErrorContains(t, err, "default installation")

	settingsDir := slttestlib.TempDir(t)
	require.NoError(t, os.Mkdir(settings.Path(settingsDir), 0o755))
	_, _, err = NewInstallationsAPI(settingsDir).PrepareLoadOrMigrate(filepath.Join(slttestlib.TempDir(t), "default", "slt"))
	require.Error(t, err)
}

func TestPrepareLoadOrMigrateReportsRepairWithoutWriting(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	first := filepath.Join(slttestlib.TempDir(t), "first", "slt")
	second := filepath.Join(slttestlib.TempDir(t), "second", "slt")
	api := NewInstallationsAPI(global)
	_, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
		Active:  second,
		Entries: []settings.InstallationEntry{{Path: first}, {Path: first}},
	}))
	before, err := os.ReadFile(settings.Path(global))
	require.NoError(t, err)

	catalog, needsPersistence, err := api.PrepareLoadOrMigrate(global)
	require.NoError(t, err)
	assert.True(t, needsPersistence)
	assert.Equal(t, Catalog{Active: second, Entries: []Entry{{Path: first}, {Path: second}}}, catalog)
	after, err := os.ReadFile(settings.Path(global))
	require.NoError(t, err)
	assert.Equal(t, before, after)

	_, err = api.LoadOrMigrate(global)
	require.NoError(t, err)
	_, needsPersistence, err = api.PrepareLoadOrMigrate(global)
	require.NoError(t, err)
	assert.False(t, needsPersistence)
}

func TestRepairRemovesDuplicatesAndAppendsMissingActive(t *testing.T) {
	root := slttestlib.TempDir(t)
	a := filepath.Join(root, "a", "slt")
	b := filepath.Join(root, "b", "slt")
	api := &installations{fs: osFilesystem{}}
	c, changed, err := api.repair(Catalog{Active: b, Entries: []Entry{{Path: a}, {Path: a}}})
	require.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, []Entry{{Path: a}, {Path: b}}, c.Entries)
}

func TestCatalogRejectsInvalidAndOverlappingEntries(t *testing.T) {
	root := slttestlib.TempDir(t)
	api := &installations{fs: osFilesystem{}}
	notSlt := filepath.Join(root, "not-slt")
	repaired, _, err := api.repair(Catalog{Active: notSlt})
	require.NoError(t, err)
	assert.Equal(t, notSlt, repaired.Active)

	outer := filepath.Join(root, "outer", "blah")
	inner := filepath.Join(outer, "inner", "blah")
	_, _, err = api.repair(Catalog{Active: outer, Entries: []Entry{{Path: outer}, {Path: inner}}})
	require.ErrorContains(t, err, "overlap")
}

func TestNormalizeCatalogPathRejectsEmptyPath(t *testing.T) {
	api := &installations{fs: osFilesystem{}}
	_, err := api.normalizeCatalogPath("", "installation entry")
	require.ErrorContains(t, err, "invalid installation entry")
}

func TestSaveRejectsInvalidCatalog(t *testing.T) {
	root := slttestlib.TempDir(t)
	api := NewInstallationsAPI(filepath.Join(root, "global", "slt"))
	outer := filepath.Join(root, "outer")
	inner := filepath.Join(outer, "inner")
	err := api.Save(Catalog{Active: outer, Entries: []Entry{{Path: outer}, {Path: inner}}})
	require.ErrorContains(t, err, "overlap")
}

func TestSavePersistsRepairedCatalog(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	first := filepath.Join(slttestlib.TempDir(t), "first", "slt")
	active := filepath.Join(slttestlib.TempDir(t), "active", "slt")
	api := NewInstallationsAPI(global)
	_, err := api.LoadOrMigrate(global)
	require.NoError(t, err)

	require.NoError(t, api.Save(Catalog{
		Active:  active,
		Entries: []Entry{{Path: first}, {Path: first}},
	}))

	loaded, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	assert.Equal(t, Catalog{Active: active, Entries: []Entry{{Path: first}, {Path: active}}}, loaded)
}

func TestLoadOrMigrateRepairsPersistedRelativeEntry(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	defaultPath := filepath.Join(slttestlib.TempDir(t), "default", "slt")
	_, err := settings.EnsureInstallations(global, defaultPath)
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
		Active:  defaultPath,
		Entries: []settings.InstallationEntry{{Path: defaultPath}, {Path: filepath.Join("relative", "slt")}},
	}))
	api := NewInstallationsAPI(global)
	catalog, err := api.LoadOrMigrate(defaultPath)
	require.NoError(t, err)
	assert.True(t, filepath.IsAbs(catalog.Entries[1].Path))
}

func TestLoadOrMigratePropagatesSettingsFailure(t *testing.T) {
	file := filepath.Join(slttestlib.TempDir(t), "not-a-directory")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	_, err := NewInstallationsAPI(file).LoadOrMigrate(filepath.Join(slttestlib.TempDir(t), "default", "slt"))
	require.Error(t, err)
}

func TestLoadOrMigrateRejectsEmptyDefaultPath(t *testing.T) {
	_, err := NewInstallationsAPI(slttestlib.TempDir(t)).LoadOrMigrate("")
	require.ErrorContains(t, err, "path is empty")
}

func TestSavePreservesLocationConfirmed(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	second := filepath.Join(slttestlib.TempDir(t), "second", "slt")
	api := NewInstallationsAPI(global)
	_, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallationsLocationConfirmed(global, true))

	require.NoError(t, api.Save(Catalog{
		Active:  second,
		Entries: []Entry{{Path: global}, {Path: second}},
	}))

	section, err := settings.LoadInstallations(global)
	require.NoError(t, err)
	assert.True(t, section.LocationConfirmed)
	assert.Equal(t, second, section.Active)
	assert.Equal(t, []settings.InstallationEntry{{Path: global}, {Path: second}}, section.Entries)
}

func TestRepairAndSaveAcceptPathsThatDoNotEndInSlt(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	second := filepath.Join(root, "kits", "blah1")
	api := NewInstallationsAPI(global)
	_, err := api.LoadOrMigrate(global)
	require.NoError(t, err)

	require.NoError(t, api.Save(Catalog{
		Active:  second,
		Entries: []Entry{{Path: global}, {Path: second}},
	}))

	loaded, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	assert.Equal(t, Catalog{
		Active:  second,
		Entries: []Entry{{Path: global}, {Path: second}},
	}, loaded)
}

func TestSavePreservesMissingAndExplicitFalseLocationConfirmation(t *testing.T) {
	tests := []struct {
		name        string
		setExplicit bool
		wantDefined bool
	}{
		{
			name:        "explicit false remains defined",
			setExplicit: true,
			wantDefined: true,
		},
		{
			name: "missing remains missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
			second := filepath.Join(slttestlib.TempDir(t), "second", "slt")
			api := NewInstallationsAPI(global)
			_, err := api.LoadOrMigrate(global)
			require.NoError(t, err)
			if tt.setExplicit {
				require.NoError(t, settings.SetInstallationsLocationConfirmed(global, false))
			}

			require.NoError(t, api.Save(Catalog{
				Active:  second,
				Entries: []Entry{{Path: global}, {Path: second}},
			}))

			section, defined, err := settings.InspectInstallations(global)
			require.NoError(t, err)
			require.True(t, defined)
			assert.False(t, section.LocationConfirmed)
			assert.Equal(t, tt.wantDefined, section.LocationConfirmedDefined())
			assert.Equal(t, second, section.Active)
		})
	}
}
