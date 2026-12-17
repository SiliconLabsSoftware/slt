/*******************************************************************************
 * @file
 * @brief Tests normalization and validation of installation paths.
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
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeResolvesRelativePath(t *testing.T) {
	api := &installations{fs: osFilesystem{}}
	got, err := api.normalize(".")
	require.NoError(t, err)
	want, err := filepath.Abs(".")
	require.NoError(t, err)
	assert.Equal(t, filepath.Clean(want), got)
}

func TestNormalizeRejectsSymbolicLinkComponent(t *testing.T) {
	root := slttestlib.TempDir(t)
	target := filepath.Join(root, "target")
	require.NoError(t, os.Mkdir(target, 0o755))
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symbolic links unavailable in this test environment: %v", err)
	}
	api := &installations{fs: osFilesystem{}}
	_, err := api.normalize(filepath.Join(link, "slt"))
	require.ErrorContains(t, err, "symbolic-link")
}

func TestNormalizeRejectsEmptyAndFilesystemFailure(t *testing.T) {
	api := &installations{fs: osFilesystem{}}
	_, err := api.normalize(" ")
	require.ErrorContains(t, err, "empty")

	failed := &installations{fs: failingFilesystem{lstatErr: assert.AnError}}
	_, err = failed.normalize(filepath.Join(slttestlib.TempDir(t), "slt"))
	require.ErrorIs(t, err, assert.AnError)
}

func TestNormalizeAcceptsMissingLeafUnderExistingDirectory(t *testing.T) {
	root := slttestlib.TempDir(t)
	api := &installations{fs: osFilesystem{}}
	got, err := api.normalize(filepath.Join(root, "not-created", "slt"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, "not-created", "slt"), got)
}

func TestResolveSetCreatesOrSelectsCatalogEntry(t *testing.T) {
	api := NewInstallationsAPI("")
	base := slttestlib.TempDir(t)
	want := filepath.Join(base, "work")
	target, err := api.ResolveSet(Catalog{}, want)
	require.NoError(t, err)
	assert.False(t, target.Existing)
	assert.Equal(t, want, target.Path)

	selected, err := api.ResolveSet(Catalog{Entries: []Entry{{Path: target.Path}}}, target.Path)
	require.NoError(t, err)
	assert.True(t, selected.Existing)
}

func TestResolveSetRejectsEmptyPath(t *testing.T) {
	_, err := NewInstallationsAPI("").ResolveSet(Catalog{}, "")
	require.ErrorContains(t, err, "path is empty")
}

func TestResolveSetPathAsIsAndEmptyDestination(t *testing.T) {
	for _, state := range []string{"absent", "empty", "occupied", "file"} {
		t.Run(state, func(t *testing.T) {
			root := slttestlib.TempDir(t)
			parent := filepath.Join(root, "kits")
			target := filepath.Join(parent, "blah")
			require.NoError(t, os.MkdirAll(parent, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(parent, "unrelated"), []byte("keep"), 0o600))
			if state == "file" {
				require.NoError(t, os.WriteFile(target, []byte("keep"), 0o600))
			} else if state != "absent" {
				require.NoError(t, os.Mkdir(target, 0o755))
				if state == "occupied" {
					require.NoError(t, os.WriteFile(filepath.Join(target, ".hidden"), []byte("keep"), 0o600))
				}
			}
			got, err := NewInstallationsAPI("").ResolveSet(Catalog{}, target)
			if state == "occupied" || state == "file" {
				require.Error(t, err)
				if state == "occupied" {
					require.ErrorContains(t, err, "not empty")
					data, readErr := os.ReadFile(filepath.Join(target, ".hidden"))
					require.NoError(t, readErr)
					assert.Equal(t, "keep", string(data))
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, Target{Path: target}, got)
			_, err = os.Stat(filepath.Join(target, "local.json"))
			assert.True(t, os.IsNotExist(err), "resolution must not create local state")
		})
	}
}

func TestResolveSetRelativeInputUsesPathAsIs(t *testing.T) {
	root := slttestlib.TempDir(t)
	cwd, err := os.Getwd()
	require.NoError(t, err)
	for _, name := range []string{"kit", "slt", "SLT"} {
		absolute := filepath.Join(root, name)
		relative, err := filepath.Rel(cwd, absolute)
		require.NoError(t, err)
		target, err := NewInstallationsAPI("").ResolveSet(Catalog{}, relative)
		require.NoError(t, err)
		assert.Equal(t, absolute, target.Path)
	}
}

func TestResolveSetAcceptsNestedSltPath(t *testing.T) {
	input := filepath.Join(slttestlib.TempDir(t), "slt", "slt")
	got, err := NewInstallationsAPI("").ResolveSet(Catalog{}, input)
	require.NoError(t, err)
	assert.Equal(t, Target{Path: input}, got)
	_, statErr := os.Stat(input)
	assert.True(t, os.IsNotExist(statErr), "resolution must not create the destination")
}

func TestResolveDeleteRequiresExactCataloguedPath(t *testing.T) {
	api := NewInstallationsAPI("")
	path := filepath.Join(slttestlib.TempDir(t), "install", "blah")
	_, err := api.ResolveDelete(Catalog{Entries: []Entry{{Path: path}}}, filepath.Dir(path))
	require.Error(t, err)
	target, err := api.ResolveDelete(Catalog{Entries: []Entry{{Path: path}}}, path)
	require.NoError(t, err)
	assert.Equal(t, path, target.Path)
}

func TestResolveSetReportsUnwritableParentFromFilesystemSeam(t *testing.T) {
	parent := slttestlib.TempDir(t)
	api := newInstallationsAPI("", failingFilesystem{createTempErr: assert.AnError})
	_, err := api.ResolveSet(Catalog{}, filepath.Join(parent, "new"))
	require.ErrorIs(t, err, assert.AnError)
}

func TestResolveSetRejectsOverlapInBothDirections(t *testing.T) {
	root := slttestlib.TempDir(t)
	api := NewInstallationsAPI("")
	existing := filepath.Join(root, "existing", "blah")
	_, err := api.ResolveSet(Catalog{Entries: []Entry{{Path: existing}}}, filepath.Join(existing, "child"))
	require.ErrorContains(t, err, "overlaps")

	nested := filepath.Join(root, "parent", "mid", "child")
	_, err = api.ResolveSet(Catalog{Entries: []Entry{{Path: nested}}}, filepath.Join(root, "parent"))
	require.ErrorContains(t, err, "overlaps")
}

func TestResolveDeleteRejectsMissingCataloguedTarget(t *testing.T) {
	api := NewInstallationsAPI("")
	path := filepath.Join(slttestlib.TempDir(t), "missing", "blah")
	target, err := api.ResolveDelete(Catalog{Entries: []Entry{{Path: path}}}, path)
	require.NoError(t, err)
	assert.Equal(t, path, target.Path)
}

func TestResolveDeleteRejectsUncataloguedPath(t *testing.T) {
	api := NewInstallationsAPI("")
	_, err := api.ResolveDelete(Catalog{}, filepath.Join(slttestlib.TempDir(t), "missing", "blah"))
	require.ErrorContains(t, err, "not in the catalog")
}

func TestResolveDeleteRejectsEmptyPath(t *testing.T) {
	_, err := NewInstallationsAPI("").ResolveDelete(Catalog{}, "")
	require.ErrorContains(t, err, "path is empty")
}

func TestResolveSetPathAsIs(t *testing.T) {
	root := slttestlib.TempDir(t)
	tests := []struct {
		name    string
		setup   func(t *testing.T) (catalog Catalog, input string)
		wantErr string
		want    func(t *testing.T, input string, got Target)
	}{
		{
			name: "uses input path as-is without appending slt",
			setup: func(t *testing.T) (Catalog, string) {
				return Catalog{}, filepath.Join(root, "kits", "blah")
			},
			want: func(t *testing.T, input string, got Target) {
				assert.Equal(t, Target{Path: input}, got)
			},
		},
		{
			name: "rejects non-empty destination that already has unrelated files",
			setup: func(t *testing.T) (Catalog, string) {
				destination := filepath.Join(root, "occupied")
				require.NoError(t, os.MkdirAll(destination, 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(destination, "keep.txt"), []byte("x"), 0o600))
				return Catalog{}, destination
			},
			wantErr: "not empty",
		},
		{
			name: "selects existing catalog entry that does not end in slt",
			setup: func(t *testing.T) (Catalog, string) {
				path := filepath.Join(root, "catalogued", "blah1")
				return Catalog{Entries: []Entry{{Path: path}}}, path
			},
			want: func(t *testing.T, input string, got Target) {
				assert.Equal(t, Target{Path: input, Existing: true}, got)
			},
		},
		{
			name: "rejects ancestor of an existing installation",
			setup: func(t *testing.T) (Catalog, string) {
				existing := filepath.Join(root, "tree", "blah1", "blah2", "blah3")
				return Catalog{Entries: []Entry{{Path: existing}}}, filepath.Join(root, "tree", "blah1")
			},
			wantErr: "overlaps",
		},
		{
			name: "rejects descendant of an existing installation",
			setup: func(t *testing.T) (Catalog, string) {
				existing := filepath.Join(root, "tree2", "blah1", "blah2", "blah3")
				return Catalog{Entries: []Entry{{Path: existing}}}, filepath.Join(existing, "blah4", "blah5")
			},
			wantErr: "overlaps",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalog, input := tt.setup(t)
			got, err := NewInstallationsAPI("").ResolveSet(catalog, input)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			tt.want(t, input, got)
		})
	}
}

func TestPathsHelpers_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "SamePath join has overlaps and contains helpers",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				a := filepath.Join(root, "Install")
				b := filepath.Join(root, "install")
				if pathComparisonIsCaseInsensitive() {
					assert.True(t, SamePath(a, b))
				} else {
					assert.False(t, SamePath(a, b))
					assert.True(t, SamePath(a, a))
				}
				assert.Equal(t, filepath.Join(root, "a", "b"), join(root, "a", "b"))
				assert.True(t, has([]Entry{{Path: a}}, a))
				assert.False(t, has([]Entry{{Path: a}}, filepath.Join(root, "other")))
				assert.True(t, overlaps(a, filepath.Join(a, "child")))
				assert.True(t, contains(a, filepath.Join(a, "child")))
				assert.False(t, contains(filepath.Join(a, "child"), a))
			},
		},
		{
			name: "rejectLinks skips Rel dot segment and rejects symlink FileInfo",
			run: func(t *testing.T) {
				api := &installations{fs: osFilesystem{}}
				root := filepath.VolumeName(slttestlib.TempDir(t)) + string(filepath.Separator)
				require.NoError(t, api.rejectLinks(root))

				target := filepath.Join(slttestlib.TempDir(t), "slt")
				err := (&installations{fs: stubLstatFS{info: modeFileInfo{mode: os.ModeSymlink}}}).rejectLinks(target)
				require.ErrorContains(t, err, "symbolic-link")
			},
		},
		{
			name: "writableParent surfaces non-NotExist stat and missing ancestors",
			run: func(t *testing.T) {
				parent := filepath.Join(slttestlib.TempDir(t), "writable")
				require.NoError(t, os.MkdirAll(parent, 0o755))
				require.NoError(t, (&installations{fs: osFilesystem{}}).writableParent(filepath.Join(parent, "slt")))

				statDenied := errors.New("stat denied")
				err := (&installations{fs: failingFilesystem{statErr: statDenied}}).writableParent(filepath.Join(parent, "slt"))
				require.ErrorIs(t, err, statDenied)
				require.ErrorContains(t, err, "stat installation parent")

				err = (&installations{fs: alwaysMissingStatFS{}}).writableParent(filepath.Join(parent, "deep", "slt"))
				require.ErrorContains(t, err, "no existing parent")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}

type modeFileInfo struct {
	mode fs.FileMode
	sys  any
}

func (m modeFileInfo) Name() string       { return "stub" }
func (m modeFileInfo) Size() int64        { return 0 }
func (m modeFileInfo) Mode() fs.FileMode  { return m.mode }
func (m modeFileInfo) ModTime() time.Time { return time.Time{} }
func (m modeFileInfo) IsDir() bool        { return false }
func (m modeFileInfo) Sys() any           { return m.sys }

type stubLstatFS struct {
	osFilesystem
	info os.FileInfo
	err  error
}

func (s stubLstatFS) Lstat(string) (os.FileInfo, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.info, nil
}

type alwaysMissingStatFS struct{ osFilesystem }

func (alwaysMissingStatFS) Stat(string) (os.FileInfo, error) {
	return nil, os.ErrNotExist
}
