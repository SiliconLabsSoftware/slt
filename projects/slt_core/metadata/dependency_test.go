/*******************************************************************************
 * @file
 * @brief Tests dependency references, equality, lookup, and presentation.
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

//Package metadata implementation
package metadata

import (
	"bytes"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureDependencyColorPrint runs ColorPrint with color output disabled and written to a buffer
// so tests can assert on stable, escape-code-free text.
func captureDependencyColorPrint(dep Dependency) string {
	var buf bytes.Buffer
	prevOut := color.Output
	prevNoColor := color.NoColor
	defer func() {
		color.Output = prevOut
		color.NoColor = prevNoColor
	}()
	color.Output = &buf
	color.NoColor = true
	dep.ColorPrint()
	return buf.String()
}

func TestDependency(t *testing.T) {
	d1 := Dependency{
		Id:            "id",
		Version:       "version",
		InstallerType: "installer",
		Path:          "my-path",
		CrossBoundary: []Dependency{
			{
				Id:      "id1",
				Version: "version1",
			},
			{
				Id:      "id2",
				Version: "version2",
			},
		},
		Force: true,
	}
	d2 := Dependency{
		Id:            "id",
		Force:         true,
		Path:          "my-path",
		Version:       "version",
		InstallerType: "installer",
		CrossBoundary: []Dependency{
			{
				Id:      "id1",
				Version: "version1",
			},
			{
				Id:      "id2",
				Version: "version2",
			},
		},
	}
	d3 := Dependency{
		Id:            "id",
		Version:       "version",
		InstallerType: "installer",
		Path:          "my-path",
		Force:         true,
		CrossBoundary: []Dependency{
			{
				Id:      "id1",
				Version: "version",
			},
			{
				Id:      "id2",
				Version: "version2",
			},
		},
	}
	assert.True(t, d1.Equal(d2))
	assert.False(t, d1.Equal(d3))
}

func TestDependencyMakeRef(t *testing.T) {
	tests := []struct {
		name string
		dep  Dependency
		want string
	}{
		{
			name: "no force uses reference when set",
			dep:  Dependency{Reference: "myref"},
			want: "myref",
		},
		{
			name: "no force id only",
			dep:  Dependency{Id: "myId"},
			want: "myId",
		},
		{
			name: "force id only",
			dep:  Dependency{Id: "myId", Force: true},
			want: "myId|force",
		},
		{
			name: "no force builds id/version when reference empty",
			dep:  Dependency{Id: "myId", Version: "1.2.3"},
			want: "myId/1.2.3",
		},
		{
			name: "no force reference wins over id version",
			dep:  Dependency{Id: "myId", Version: "1.2.3", Reference: "explicit/ref@user/ch"},
			want: "explicit/ref@user/ch",
		},
		{
			name: "force appends pipe force when no hash in ref",
			dep:  Dependency{Id: "a", Version: "1", Reference: "pkg/1.0@user/stable", Force: true},
			want: "pkg/1.0@user/stable|force",
		},
		{
			name: "force appends pipe force to synthesized ref without hash",
			dep:  Dependency{Id: "myId", Version: "1.2.3", Force: true},
			want: "myId/1.2.3|force",
		},
		{
			name: "force inserts pipe force before recipe revision hash",
			dep: Dependency{
				Reference: "pkg/1.0@user/channel#abc123recipe",
				Force:     true,
			},
			want: "pkg/1.0@user/channel|force#abc123recipe",
		},
		{
			name: "force with hash uses first hash only",
			dep: Dependency{
				Reference: "name#part1#part2",
				Force:     true,
			},
			want: "name|force#part1#part2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.dep.MakeRef())
		})
	}
}

func TestDependencyEqual(t *testing.T) {
	d1 := Dependency{
		Id:      "pkgA",
		Version: "1.2.3",
		CrossBoundary: []Dependency{
			{
				Id:      "pkgA-1",
				Version: "1.2.3",
			},
		},
	}
	d2 := Dependency{
		Id:      "pkgA",
		Version: "1.2.3",
		CrossBoundary: []Dependency{
			{
				Id:      "pkgA-2",
				Version: "1.2.3",
			},
		},
	}

	assert.False(t, d1.Equal(d2))

	d1.ColorPrint()
}

func TestDependencyColorPrint(t *testing.T) {
	t.Run("id only", func(t *testing.T) {
		got := captureDependencyColorPrint(Dependency{Id: "solo"})
		assert.Equal(t, "solo\n", got)
	})

	t.Run("all fields and cross-boundary child", func(t *testing.T) {
		dep := Dependency{
			Id:            "pkgId",
			Version:       "2.0.0",
			InstallerType: "conan",
			Reference:     "ref@u/c",
			Path:          "/tmp/p",
			Force:         true,
			CrossBoundary: []Dependency{
				{Id: "sub1", Version: "1.0.0"},
			},
		}
		want := "" +
			"pkgId\n" +
			"  Installer: conan\n" +
			"  Version: 2.0.0\n" +
			"  Reference: ref@u/c\n" +
			"  Path: /tmp/p\n" +
			"  Force: true\n" +
			"  Cross-boundary:\n" +
			"sub1\n" +
			"  Version: 1.0.0\n"
		assert.Equal(t, want, captureDependencyColorPrint(dep))
	})
}

func TestEnginesDepsMapContains(t *testing.T) {
	dep := Dependency{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"}
	m := EnginesDepsMap{
		"conan": []Dependency{dep},
		"wing":  []Dependency{{Id: "w", Version: "2", InstallerType: "wing"}},
	}

	t.Run("true when engine has matching dependency via Equal", func(t *testing.T) {
		assert.True(t, m.Contains("conan", Dependency{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"}))
	})

	t.Run("false when engine key missing", func(t *testing.T) {
		assert.False(t, m.Contains("unknown", dep))
	})

	t.Run("false when no dependency Equal in that engine", func(t *testing.T) {
		assert.False(t, m.Contains("conan", Dependency{Id: "pkgA", Version: "1.0.0", InstallerType: "wing"}))
		assert.False(t, m.Contains("conan", Dependency{Id: "other", Version: "1.0.0", InstallerType: "conan"}))
	})
}

func TestEnginesDepsMapFindDependency(t *testing.T) {
	dep := Dependency{Id: "pkgA", Version: "1.0.0", InstallerType: "conan", Path: "/p"}
	dep2 := Dependency{Id: "pkgC", Version: "11.0.0-alpha.6", InstallerType: "conan", Path: "/p/to/pkgC"}
	m := EnginesDepsMap{
		"conan": []Dependency{
			dep,
			{Id: "pkgB", Version: "2.0.0", InstallerType: "conan"},
			dep2,
		},
	}

	t.Run("returns pointer to entry when id and version match", func(t *testing.T) {
		got := m.FindDependency("pkgA", "1.0.0", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "pkgA", got.Id)
		assert.Equal(t, "1.0.0", got.Version)
		assert.Equal(t, "conan", got.InstallerType)
		assert.Equal(t, "/p", got.Path)
	})

	t.Run("second matching slice element", func(t *testing.T) {
		got := m.FindDependency("pkgB", "2.0.0", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "pkgB", got.Id)
	})

	t.Run("returns pointer to entry when id and version without pre-release qualifer for prefix version match", func(t *testing.T) {
		got := m.FindDependency("pkgC", "11.0.0", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "pkgC", got.Id)
		assert.Equal(t, "11.0.0-alpha.6", got.Version)
		assert.Equal(t, "conan", got.InstallerType)
		assert.Equal(t, "/p/to/pkgC", got.Path)
	})
	t.Run("returns pointer to entry when id and version with pre-release qualifier for full version match", func(t *testing.T) {
		got := m.FindDependency("pkgC", "11.0.0-alpha.6", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "pkgC", got.Id)
		assert.Equal(t, "11.0.0-alpha.6", got.Version)
		assert.Equal(t, "conan", got.InstallerType)
		assert.Equal(t, "/p/to/pkgC", got.Path)
	})
	t.Run("nil when engine missing", func(t *testing.T) {
		assert.Nil(t, m.FindDependency("pkgA", "1.0.0", "wing"))
	})

	//TODO https://jira.silabs.com/browse/MCUDT-39051
	// t.Run("nil when id version not in engine list", func(t *testing.T) {
	// 	assert.Nil(t, m.FindDependency("pkgA", "9.9.9", "conan"))
	// 	assert.Nil(t, m.FindDependency("nope", "1.0.0", "conan"))
	// })
}

func TestEnginesDepsMapFindDependencyVersionRanges(t *testing.T) {
	dep := Dependency{Id: "pkgA", Version: "1.0.0", InstallerType: "conan", Path: "/p"}
	dep2 := Dependency{Id: "pkgA", Version: "11.0.0-alpha.6", InstallerType: "conan", Path: "/p/to/pkgC"}
	m := EnginesDepsMap{
		"conan": []Dependency{
			dep,
			{Id: "pkgA", Version: "4.1.0-alpha.47.12", InstallerType: "conan"},
			dep2,
		},
	}
	res := m.FindDependency("pkgA", "1.0.0", "conan")
	require.NotNil(t, res)
	assert.Equal(t, "pkgA", res.Id)
	assert.Equal(t, "1.0.0", res.Version)

	res = m.FindDependency("pkgA", "~", "conan")
	require.NotNil(t, res)
	assert.Equal(t, "pkgA", res.Id)
	assert.Equal(t, "11.0.0-alpha.6", res.Version)

	res = m.FindDependency("pkgA", ">4.1.0-alpha.124 <4.1.0-alpha.125", "conan")
	require.NotNil(t, res)
	assert.Equal(t, "pkgA", res.Id)
	assert.Equal(t, "11.0.0-alpha.6", res.Version)
}

func TestEnginesDepsMapFindDependencyOppositeCase(t *testing.T) {
	dep := Dependency{Id: "pkgA", Version: "1.1.0", InstallerType: "conan", Path: "/p"}
	dep2 := Dependency{Id: "pkgA", Version: "2.1.0", InstallerType: "conan", Path: "/p/to/pkgC"}
	m := EnginesDepsMap{
		"conan": []Dependency{
			dep,
			{Id: "pkgA", Version: "3.5.0", InstallerType: "conan"},
			dep2,
		},
	}
	res := m.FindDependency("pkgA", "1.1.0-alpha.47.15", "conan")
	require.NotNil(t, res)
	assert.Equal(t, "pkgA", res.Id)
	assert.Equal(t, "1.1.0", res.Version)
}

// TestEnginesDepsMapFindDependencyAliasesMap verifies that FindDependency
// returns a pointer into the slice stored in the map, so mutations through
// the returned pointer are visible in the EnginesDepsMap.
func TestEnginesDepsMapFindDependencyAliasesMap(t *testing.T) {
	t.Run("single match path points into map slice", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan", Path: "/p"},
				{Id: "pkgB", Version: "2.0.0", InstallerType: "conan"},
			},
		}
		got := m.FindDependency("pkgA", "1.0.0", "conan")
		require.NotNil(t, got)

		assert.Same(t, &m["conan"][0], got, "returned pointer must alias the map slice element")

		got.Path = "/new/path"
		got.Force = true
		assert.Equal(t, "/new/path", m["conan"][0].Path)
		assert.True(t, m["conan"][0].Force)
		assert.Equal(t, "pkgB", m["conan"][1].Id, "other entries must be untouched")
	})

	t.Run("multi match path points into map slice", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan", Path: "/p1"},
				{Id: "pkgA", Version: "1.1.0", InstallerType: "conan", Path: "/p11"},
				{Id: "pkgA", Version: "2.0.0", InstallerType: "conan", Path: "/p2"},
			},
		}

		got := m.FindDependency("pkgA", "~1", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "1.1.0", got.Version)
		assert.Same(t, &m["conan"][1], got, "multi-match path must return a pointer into the map slice")

		got.Path = "/mutated"
		got.Force = true
		assert.Equal(t, "/mutated", m["conan"][1].Path)
		assert.True(t, m["conan"][1].Force)
		assert.Equal(t, "/p1", m["conan"][0].Path, "other entries must be untouched")
		assert.Equal(t, "/p2", m["conan"][2].Path, "other entries must be untouched")
	})

	t.Run("latest empty version aliases map slice", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"},
				{Id: "pkgA", Version: "1.2.3", InstallerType: "conan"},
				{Id: "pkgA", Version: "2.0.0", InstallerType: "conan"},
			},
		}
		got := m.FindDependency("pkgA", "", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "2.0.0", got.Version)
		assert.Same(t, &m["conan"][2], got)

		got.Reference = "ref-from-test"
		assert.Equal(t, "ref-from-test", m["conan"][2].Reference)
	})

	t.Run("version range collapses to latest and still aliases map slice", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"},
				{Id: "pkgA", Version: "1.5.0", InstallerType: "conan"},
				{Id: "pkgA", Version: "2.0.0", InstallerType: "conan"},
			},
		}
		got := m.FindDependency("pkgA", ">=1.0.0 <2.0.0", "conan")
		require.NotNil(t, got)
		assert.Equal(t, "2.0.0", got.Version)
		assert.Same(t, &m["conan"][2], got)

		got.Path = "/picked-latest"
		assert.Equal(t, "/picked-latest", m["conan"][2].Path)
	})

	t.Run("cross-boundary mutation via returned pointer persists", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"},
				{Id: "pkgA", Version: "1.1.0", InstallerType: "conan"},
			},
		}
		got := m.FindDependency("pkgA", "1.0.0", "conan")
		require.NotNil(t, got)

		got.CrossBoundary = append(got.CrossBoundary, Dependency{Id: "child", Version: "0.1.0"})
		require.Len(t, m["conan"][0].CrossBoundary, 1)
		assert.Equal(t, "child", m["conan"][0].CrossBoundary[0].Id)
		assert.Empty(t, m["conan"][1].CrossBoundary)
	})

	t.Run("nil when id not found", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"},
			},
		}
		assert.Nil(t, m.FindDependency("unknown", "1.0.0", "conan"))
	})

	t.Run("nil when engine key missing", func(t *testing.T) {
		m := EnginesDepsMap{
			"conan": []Dependency{
				{Id: "pkgA", Version: "1.0.0", InstallerType: "conan"},
			},
		}
		assert.Nil(t, m.FindDependency("pkgA", "1.0.0", "wing"))
	})
}
