/*******************************************************************************
 * @file
 * @brief Tests selectable release-stream and dependency checks for recipes.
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

package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"slt/slt_core/metadata"
	"slt/slt_libs/apack"
	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func newPkgLintTestCore(t *testing.T) *Core {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
		_, err := os.Stat(path)
		return os.IsNotExist(err)
	}).AnyTimes()
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()

	core := NewCoreExt(nil, systemMock, nil, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return []metadata.Package{}, nil
	}
	return core
}

func writePkgLintRecipe(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "pkg.slt")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestPkgLint(t *testing.T) {
	tests := []struct {
		name          string
		recipe        string
		force         bool
		json          bool
		wantOK        bool
		wantSubstr    []string
		wantErrSubstr string
		wantWarnings  bool
	}{
		{
			name: "version 0 skips lint human",
			recipe: `version = 0

[dependency]
matter = "~"
`,
			wantOK:     true,
			wantSubstr: []string{lintSkippedVersion0Msg},
		},
		{
			name: "version 0 with release-stream fails at parse",
			recipe: `version = 0
release-stream = "2026-12"

[dependency]
matter = "~"
`,
			wantOK:        false,
			wantErrSubstr: "to support release-stream the recipe version shall be >= 1",
		},
		{
			name: "version 0 skips lint json has no skipped fields",
			recipe: `version = 0

[dependency]
matter = "~"
`,
			json:       true,
			wantOK:     true,
			wantSubstr: []string{`"status": "ok"`, `"errors": []`, `"warnings": []`},
		},
		{
			name: "ok with stream tilde and no explicit channel",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
matter = "~"
zap = { version = "~1.2", installer = "conan" }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "missing release-stream is error",
			recipe: `version = 1

[dependency]
matter = "~"
`,
			wantOK:     false,
			wantSubstr: []string{"Lint errors:", "[release-stream]", "release-stream is not set"},
		},
		{
			name: "force turns findings into warnings",
			recipe: `version = 1

[dependency]
matter = "~"
`,
			force:        true,
			wantOK:       true,
			wantWarnings: true,
			wantSubstr:   []string{"Lint warnings:", "[release-stream]", "release-stream is not set"},
		},
		{
			name: "exact without patch ok; patch pinned fails",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
zigbee = { version = "1.2", installer = "conan" }
rail = { version = "1.0.1", installer = "conan" }
`,
			wantOK:     false,
			wantSubstr: []string{"[version]", "rail", "1.0.1", "pinned to a patch version"},
		},
		{
			name: "archive patch pin is skipped",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
slc-cli = { version = "6.0.24", installer = "archive" }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "prerelease and four-part patch pins fail",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
zigbee = { version = "1.2.3-rc1", installer = "conan" }
rail = { version = "1.2.3.4", installer = "conan" }
`,
			wantOK:     false,
			wantSubstr: []string{"[version]", "zigbee", "1.2.3-rc1", "rail", "1.2.3.4"},
		},
		{
			name: "channel duplicate from recipe channel fails",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
aiml = { version = "~", installer = "conan", channel = "2026-12" }
`,
			wantOK:     false,
			wantSubstr: []string{"[channel]", "aiml", "duplicates release-stream"},
		},
		{
			name: "different channel ok",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
aiml = { version = "~", installer = "conan", channel = "2025-12" }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "channel duplicate from ref fails",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
rail = { version = "~", ref = "rail/1.0.1@silabs/2026-12" }
`,
			wantOK:     false,
			wantSubstr: []string{"[channel]", "rail", "duplicates release-stream"},
		},
		{
			name: "ref channel different from stream ok",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
rail = { version = "~", ref = "rail/1.0.1@silabs/2027-06" }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "ref without channel ok",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
rail = { version = "~", ref = "rail/1.0.1@silabs" }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "escape skips channel duplicate check",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
rail = { version = "~", ref = "rail/1.0.1@silabs/2026-12", escape = true }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "escape skips patch version check",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
simplicity-sdk = { version = "2026.6.1", escape = true, installer = "conan" }
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "assumed conan patch pin fails version check",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
sdm = "1.0.0"
`,
			wantOK:     false,
			wantSubstr: []string{"[version]", "sdm", "1.0.0"},
		},
		{
			name: "manifest channel alone does not trigger duplicate",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
matter = "~"
`,
			wantOK:     true,
			wantSubstr: []string{"lint - OK"},
		},
		{
			name: "json error payload",
			recipe: `version = 1

[dependency]
zigbee = { version = "1.2.3", installer = "conan" }
`,
			json:       true,
			wantOK:     false,
			wantSubstr: []string{`"status": "error"`, `"check": "release-stream"`, `"check": "version"`, `"package": "zigbee"`, `"warnings": []`},
		},
		{
			name: "json force warnings payload",
			recipe: `version = 1

[dependency]
matter = "~"
`,
			force:        true,
			json:         true,
			wantOK:       true,
			wantWarnings: true,
			wantSubstr:   []string{`"status": "ok"`, `"errors": []`, `"check": "release-stream"`},
		},
		{
			name: "json ok payload",
			recipe: `version = 1
release-stream = "2026-12"

[dependency]
matter = "~"
`,
			json:       true,
			wantOK:     true,
			wantSubstr: []string{`"status": "ok"`, `"errors": []`, `"warnings": []`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core := newPkgLintTestCore(t)
			recipePath := writePkgLintRecipe(t, slttestlib.TempDir(t), tt.recipe)

			got, err := core.PkgLint(Args{
				metadata.ArgFileName:   recipePath,
				metadata.ArgForce:      tt.force,
				metadata.ArgJsonOutput: tt.json,
			})
			if tt.wantOK {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				if tt.wantErrSubstr != "" {
					assert.ErrorContains(t, err, tt.wantErrSubstr)
				}
			}
			for _, s := range tt.wantSubstr {
				assert.Contains(t, got, s)
			}
			if tt.json && tt.wantErrSubstr == "" {
				var payload pkgLintResult
				require.NoError(t, json.Unmarshal([]byte(got), &payload))
				assert.NotContains(t, got, `"skipped"`)
				if tt.wantOK {
					assert.Equal(t, "ok", payload.Status)
					assert.Empty(t, payload.Errors)
					if tt.wantWarnings {
						assert.NotEmpty(t, payload.Warnings)
					} else {
						assert.Empty(t, payload.Warnings)
					}
				} else {
					assert.Equal(t, "error", payload.Status)
					assert.NotEmpty(t, payload.Errors)
					assert.Empty(t, payload.Warnings)
				}
			}
		})
	}
}

func TestVersionHasPatchComponent(t *testing.T) {
	tests := []struct {
		version string
		want    bool
	}{
		{"1.2.3", true},
		{"1.2.3-rc1", true},
		{"1.2.3-beta", true},
		{"1.2.3.4", true},
		{"2026.6.1", true},
		{"1.2", false},
		{"1", false},
		{"", false},
		{"1.2.x", false},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			assert.Equal(t, tt.want, versionHasPatchComponent(tt.version))
		})
	}
}

func TestChannelFromRef(t *testing.T) {
	tests := []struct {
		ref       string
		want      string
		wantFound bool
	}{
		{"rail/1.0.1@silabs/2026-12", "2026-12", true},
		{"rail/1.0.1@silabs/2026-12#rev", "2026-12", true},
		{"rail/1.0.1@silabs", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			got, found := channelFromRef(tt.ref)
			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestResolvePkgLintInstaller(t *testing.T) {
	tests := []struct {
		name     string
		pkg      metadata.RecipePackage
		manifest []metadata.Package
		want     string
	}{
		{
			name: "manifest exact installer",
			pkg:  metadata.RecipePackage{Id: "matter", Version: "1.0.0"},
			manifest: []metadata.Package{
				{Id: "matter", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
			},
			want: metadata.ArchiveEngine,
		},
		{
			name: "manifest latest for tilde",
			pkg:  metadata.RecipePackage{Id: "matter", Version: "~"},
			manifest: []metadata.Package{
				{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine},
				{Id: "matter", Version: "2.0.0", InstallerType: metadata.ArchiveEngine},
			},
			want: metadata.ArchiveEngine,
		},
		{
			name: "manifest hit without installerType assumes conan",
			pkg:  metadata.RecipePackage{Id: "matter", Version: "1.0.0"},
			manifest: []metadata.Package{
				{Id: "matter", Version: "1.0.0"},
			},
			want: metadata.ConanEngine,
		},
		{
			name: "unknown assumes conan",
			pkg:  metadata.RecipePackage{Id: "unknown", Version: "~"},
			want: metadata.ConanEngine,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolvePkgLintInstaller(tt.pkg, tt.manifest))
		})
	}
}

func TestPkgLintInstallerResolutionLazy(t *testing.T) {
	t.Run("explicit archive with channel skip channel check", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1
release-stream = "2026-12"

[dependency]
tools = { version = "~", installer = "archive", channel = "2026-12" }
`)
		res, err := core.PkgLint(Args{metadata.ArgFileName: path})
		require.NoError(t, err)
		assert.Equal(t, "lint - OK", res)
	})

	t.Run("unset installer resolved archive from manifest skips channel", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			return []metadata.Package{
				{Id: "tools", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
			}, nil
		}
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1
release-stream = "2026-12"

[dependency]
tools = { version = "~", channel = "2026-12" }
`)
		res, err := core.PkgLint(Args{metadata.ArgFileName: path})
		require.NoError(t, err)
		assert.Equal(t, "lint - OK", res)
	})

	t.Run("unset installer resolved archive skips patch version check", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			return []metadata.Package{
				{Id: "slc-cli", Version: "6.0.24", InstallerType: metadata.ArchiveEngine},
			}, nil
		}
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1
release-stream = "2026-12"

[dependency]
slc-cli = "6.0.24"
`)
		res, err := core.PkgLint(Args{metadata.ArgFileName: path})
		require.NoError(t, err)
		assert.Equal(t, "lint - OK", res)
	})

	t.Run("unset installer assumed conan applies channel check", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1
release-stream = "2026-12"

[dependency]
matter = { version = "~", channel = "2026-12" }
`)
		res, err := core.PkgLint(Args{metadata.ArgFileName: path})
		require.Error(t, err)
		assert.Contains(t, res, "[channel]")
		assert.Contains(t, res, "matter")
	})

	t.Run("all installers set does not call manifest", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		called := false
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			called = true
			return nil, fmt.Errorf("manifest should not be loaded")
		}
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1
release-stream = "2026-12"

[dependency]
matter = { version = "~", installer = "conan" }
`)
		res, err := core.PkgLint(Args{metadata.ArgFileName: path})
		require.NoError(t, err)
		assert.Equal(t, "lint - OK", res)
		assert.False(t, called)
	})
}

func TestParsePkgLintChecks(t *testing.T) {
	tests := []struct {
		name    string
		raw     []string
		want    []string
		wantErr string
	}{
		{name: "nil means all", raw: nil, want: pkgLintKnownChecks},
		{name: "all token", raw: []string{"all"}, want: pkgLintKnownChecks},
		{name: "none token", raw: []string{"none"}, want: nil},
		{name: "single version", raw: []string{"version"}, want: []string{"version"}},
		{name: "comma pair", raw: []string{"version,channel"}, want: []string{"version", "channel"}},
		{name: "two tokens", raw: []string{"channel", "release-stream"}, want: []string{"channel", "release-stream"}},
		{name: "empty slice", raw: []string{}, wantErr: "at least one check is required"},
		{name: "blank only", raw: []string{"  ", ","}, wantErr: "at least one check is required"},
		{name: "unknown", raw: []string{"foo"}, wantErr: `invalid lint check "foo"`},
		{name: "all and none conflict", raw: []string{"all", "none"}, wantErr: "cannot combine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePkgLintChecks(tt.raw)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			if tt.want == nil {
				assert.Empty(t, got)
				return
			}
			for _, id := range tt.want {
				assert.True(t, got.has(id), "expected %q enabled", id)
			}
			assert.Equal(t, len(tt.want), len(got))
		})
	}
}

func TestPkgLintChecksSelection(t *testing.T) {
	multiIssueRecipe := `version = 1

[dependency]
zap = { version = "1.2.3", installer = "conan" }
aiml = { version = "~", installer = "conan", channel = "2026-12" }
`

	t.Run("default runs all checks", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		got, err := core.PkgLint(Args{metadata.ArgFileName: path})
		require.Error(t, err)
		assert.Contains(t, got, "[release-stream]")
		assert.Contains(t, got, "[version]")
		// channel check skipped when release-stream is empty
		assert.NotContains(t, got, "[channel]")
	})

	t.Run("version only", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"version"},
		})
		require.Error(t, err)
		assert.Contains(t, got, "[version]")
		assert.Contains(t, got, "zap")
		assert.NotContains(t, got, "[release-stream]")
		assert.NotContains(t, got, "[channel]")
	})

	t.Run("release-stream only", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"release-stream"},
		})
		require.Error(t, err)
		assert.Contains(t, got, "[release-stream]")
		assert.NotContains(t, got, "[version]")
		assert.NotContains(t, got, "[channel]")
	})

	t.Run("version and channel with stream set", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1
release-stream = "2026-12"

[dependency]
zap = { version = "1.2.3", installer = "conan" }
aiml = { version = "~", installer = "conan", channel = "2026-12" }
`)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"version", "channel"},
		})
		require.Error(t, err)
		assert.Contains(t, got, "[version]")
		assert.Contains(t, got, "[channel]")
		assert.NotContains(t, got, "[release-stream]")
	})

	t.Run("checks all equivalent to default", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"all"},
		})
		require.Error(t, err)
		assert.Contains(t, got, "[release-stream]")
		assert.Contains(t, got, "[version]")
	})

	t.Run("checks none skips all rules", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		called := false
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			called = true
			return nil, fmt.Errorf("manifest should not be loaded")
		}
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"none"},
		})
		require.NoError(t, err)
		assert.Equal(t, "lint - OK", got)
		assert.False(t, called)
	})

	t.Run("checks none json has empty findings", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"none"},
			metadata.ArgJsonOutput:    true,
		})
		require.NoError(t, err)
		assert.Contains(t, got, `"status": "ok"`)
		assert.Contains(t, got, `"errors": []`)
		assert.Contains(t, got, `"warnings": []`)
	})

	t.Run("unknown checks error before lint", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		_, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"nope"},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `invalid lint check "nope"`)
	})

	t.Run("empty checks error", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), multiIssueRecipe)
		_, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "at least one check is required")
	})

	t.Run("release-stream only does not load manifest", func(t *testing.T) {
		core := newPkgLintTestCore(t)
		called := false
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			called = true
			return nil, fmt.Errorf("manifest should not be loaded")
		}
		path := writePkgLintRecipe(t, slttestlib.TempDir(t), `version = 1

[dependency]
matter = { version = "1.2.3" }
`)
		got, err := core.PkgLint(Args{
			metadata.ArgFileName:      path,
			metadata.ArgPkgLintChecks: []string{"release-stream"},
		})
		require.Error(t, err)
		assert.Contains(t, got, "[release-stream]")
		assert.NotContains(t, got, "[version]")
		assert.False(t, called)
	})
}
