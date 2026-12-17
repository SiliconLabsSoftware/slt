/*******************************************************************************
 * @file
 * @brief Tests installer engine contracts and mapping of options to command arguments.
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

package enginesapi

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Ensures that key mappings of different types are properly translated to command line options
func TestEngineOptionsToCmdMapping(t *testing.T) {
	tests := []struct {
		name     string
		input    EngineOptions
		expected map[string]string
	}{
		{
			name: "empty options",
			input: EngineOptions{
				Options: map[string]any{},
			},
			expected: map[string]string{},
		},
		{
			name: "bool option true should be anything other than an empty string, as apack translation will otherwise ignore it",
			input: EngineOptions{
				Options: map[string]any{
					"automatonic": true,
				},
			},
			expected: map[string]string{
				"automatonic": "true",
			},
		},
		{
			name: "bool option false should not appear at all",
			input: EngineOptions{
				Options: map[string]any{
					"automatonic": false,
				},
			},
			expected: map[string]string{},
		},
		{
			name: "basic string option just appears as is",
			input: EngineOptions{
				Options: map[string]any{
					"automatonic": "value",
				},
			},
			expected: map[string]string{
				"automatonic": "value",
			},
		},
		{
			name: "integer conversion",
			input: EngineOptions{
				Options: map[string]any{
					"lana-del-rey": 89,
				},
			},
			expected: map[string]string{
				"lana-del-rey": "89",
			},
		},
	}

	for _, tt := range tests {
		actual := tt.input.EngineOptionsToCmdMapping("", "")
		assert.Equal(t, tt.expected, actual)
	}

	// New logic: []string with delimiter
	eo := EngineOptions{
		Options: map[string]any{
			"remotes": []string{"a", "b", "c"},
		},
	}
	out := eo.EngineOptionsToCmdMapping(",", "")
	assert.Equal(t, map[string]string{"remotes": "a,b,c"}, out)

	// []string with default delimiter (space)
	eo2 := EngineOptions{
		Options: map[string]any{
			"remotes": []string{"x", "y"},
		},
	}
	out2 := eo2.EngineOptionsToCmdMapping("", "")
	assert.Equal(t, map[string]string{"remotes": "x y"}, out2)

	// Mixed types: bool true, bool false, string, int, []string with custom delimiter
	eo3 := EngineOptions{
		Options: map[string]any{
			"flag":   true,
			"noflag": false,
			"str":    "val",
			"num":    42,
			"arr":    []string{"one", "two"},
		},
	}
	out3 := eo3.EngineOptionsToCmdMapping("|", "")
	assert.Equal(t, "true", out3["flag"])
	_, noflagPresent := out3["noflag"]
	assert.False(t, noflagPresent)
	assert.Equal(t, "val", out3["str"])
	assert.Equal(t, "42", out3["num"])
	assert.Equal(t, "one|two", out3["arr"])
}

func TestEngineOptionsToCmdMapping_MapStringSlice(t *testing.T) {
	t.Run("matching engine with custom delimiter", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"conan": {"https://repo1.example.com", "https://repo2.example.com"},
			},
		}}
		result := eo.EngineOptionsToCmdMapping(",", "conan")
		assert.Equal(t, "https://repo1.example.com,https://repo2.example.com", result["remotes"])
	})

	t.Run("matching engine with default delimiter", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"archive": {"repoA", "repoB"},
			},
		}}
		result := eo.EngineOptionsToCmdMapping("", "archive")
		assert.Equal(t, "repoA repoB", result["remotes"])
	})

	t.Run("no match when engine differs from map keys", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"conan": {"c1", "c2"},
			},
		}}
		result := eo.EngineOptionsToCmdMapping(",", "archive")
		_, exists := result["remotes"]
		assert.False(t, exists, "remotes key should be absent when engine does not match")
	})

	t.Run("empty engine string matches nothing", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"conan":   {"c1"},
				"archive": {"a1"},
			},
		}}
		result := eo.EngineOptionsToCmdMapping(",", "")
		_, exists := result["remotes"]
		assert.False(t, exists, "remotes key should be absent when engine is empty")
	})

	t.Run("multiple engines in map only matching one is used", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"conan":   {"https://conan.silabs.net/production", "https://conan.silabs.net/dev"},
				"archive": {"https://archive.silabs.net/releases"},
				"p2":      {"https://p2.silabs.net/repo"},
			},
		}}

		conanResult := eo.EngineOptionsToCmdMapping("|", "conan")
		assert.Equal(t, "https://conan.silabs.net/production|https://conan.silabs.net/dev", conanResult["remotes"])

		archiveResult := eo.EngineOptionsToCmdMapping("|", "archive")
		assert.Equal(t, "https://archive.silabs.net/releases", archiveResult["remotes"])

		p2Result := eo.EngineOptionsToCmdMapping("|", "p2")
		assert.Equal(t, "https://p2.silabs.net/repo", p2Result["remotes"])
	})

	t.Run("empty slice for matching engine produces empty string", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"conan": {},
			},
		}}
		result := eo.EngineOptionsToCmdMapping(",", "conan")
		assert.Equal(t, "", result["remotes"])
	})

	t.Run("single entry slice for matching engine", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"remotes": map[string][]string{
				"archive": {"https://only-one.example.com"},
			},
		}}
		result := eo.EngineOptionsToCmdMapping(";", "archive")
		assert.Equal(t, "https://only-one.example.com", result["remotes"])
	})

	t.Run("map[string][]string coexists with other option types", func(t *testing.T) {
		eo := EngineOptions{Options: map[string]any{
			"checkupdates": true,
			"update":       false,
			"timeout":      30,
			"remotes": map[string][]string{
				"conan":   {"c1", "c2"},
				"archive": {"a1"},
			},
		}}
		result := eo.EngineOptionsToCmdMapping(",", "conan")
		assert.Equal(t, "true", result["checkupdates"])
		_, hasUpdate := result["update"]
		assert.False(t, hasUpdate)
		assert.Equal(t, "30", result["timeout"])
		assert.Equal(t, "c1,c2", result["remotes"])
	})
}

func TestRestrictedURLResolver(t *testing.T) {
	t.Run("resolver func returns URL", func(t *testing.T) {
		var resolver RestrictedURLResolver = func(link string) (string, error) {
			return "https://s3.example.com/" + link, nil
		}
		url, err := resolver("my-link")
		assert.Nil(t, err)
		assert.Equal(t, "https://s3.example.com/my-link", url)
	})

	t.Run("resolver func returns error", func(t *testing.T) {
		var resolver RestrictedURLResolver = func(link string) (string, error) {
			return "", fmt.Errorf("auth failed")
		}
		url, err := resolver("my-link")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "auth failed")
		assert.Empty(t, url)
	})

	t.Run("nil resolver in EngineParams", func(t *testing.T) {
		params := EngineParams{
			Refs:                 []string{"pkg/1.0.0"},
			ResolveRestrictedURL: nil,
		}
		assert.Nil(t, params.ResolveRestrictedURL)
	})

	t.Run("resolver set in EngineParams", func(t *testing.T) {
		resolver := RestrictedURLResolver(func(link string) (string, error) {
			return "resolved-" + link, nil
		})
		params := EngineParams{
			Refs:                 []string{"pkg/1.0.0"},
			ResolveRestrictedURL: resolver,
		}
		assert.NotNil(t, params.ResolveRestrictedURL)
		url, err := params.ResolveRestrictedURL("test")
		assert.Nil(t, err)
		assert.Equal(t, "resolved-test", url)
	})
}
