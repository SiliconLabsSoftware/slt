/*******************************************************************************
 * @file
 * @brief Tests association declaration validation and local record serialization.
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

//Package metadata implementation
package metadata

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApackAssociationUnmarshal(t *testing.T) {
	raw := `{
		"id": "radioconf",
		"executable": {
			"radioconf:win32.x86_64": {"exe": "radioconf.exe"},
			"radioconf:linux.x86_64": {"exe": "radioconf"}
		},
		"association": [
			{"executable": "radioconf", "extension": ".radioconf", "description": "Radio configuration",
			 "mime": "application/x-silabs-radioconf", "uti": "com.silabs.radioconf"}
		]
	}`
	var apack ApackStruct
	require.NoError(t, json.Unmarshal([]byte(raw), &apack))
	require.Len(t, apack.Association, 1)
	assoc := apack.Association[0]
	assert.Equal(t, "radioconf", assoc.Executable)
	assert.Equal(t, ".radioconf", assoc.Extension)
	assert.Equal(t, "application/x-silabs-radioconf", assoc.Mime)
	assert.Equal(t, "com.silabs.radioconf", assoc.Uti)
	assert.NoError(t, assoc.Validate(&apack))
}

func TestApackAssociationValidate(t *testing.T) {
	apack := &ApackStruct{Executable: map[string]ApackExecutable{
		"tool:win32.x86_64": {Exe: "tool.exe"},
		"plain":             {Exe: "plain"},
	}}
	tests := []struct {
		name    string
		assoc   ApackAssociation
		apack   *ApackStruct
		wantErr string
	}{
		{name: "valid", assoc: ApackAssociation{Executable: "tool", Extension: ".abc"}, apack: apack},
		{name: "upper case extension", assoc: ApackAssociation{Executable: "tool", Extension: ".RadioConf"}, apack: apack},
		{name: "valid key without platform", assoc: ApackAssociation{Executable: "plain", Extension: ".a-b_1"}, apack: apack},
		{name: "valid without apack", assoc: ApackAssociation{Executable: "x", Extension: ".abc"}},
		{name: "extension without dot", assoc: ApackAssociation{Executable: "tool", Extension: "abc"}, apack: apack, wantErr: "invalid association extension"},
		{name: "extension with path chars", assoc: ApackAssociation{Executable: "tool", Extension: "./../x"}, apack: apack, wantErr: "invalid association extension"},
		{name: "extension empty", assoc: ApackAssociation{Executable: "tool"}, apack: apack, wantErr: "invalid association extension"},
		{name: "extension too long", assoc: ApackAssociation{Executable: "tool", Extension: ".aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}, apack: apack, wantErr: "invalid association extension"},
		{name: "bad mime", assoc: ApackAssociation{Executable: "tool", Extension: ".abc", Mime: "no slash"}, apack: apack, wantErr: "invalid association mime"},
		{name: "mime with markup", assoc: ApackAssociation{Executable: "tool", Extension: ".abc", Mime: "a/b<c"}, apack: apack, wantErr: "invalid association mime"},
		{name: "bad uti", assoc: ApackAssociation{Executable: "tool", Extension: ".abc", Uti: "bad uti"}, apack: apack, wantErr: "invalid association uti"},
		{name: "missing executable name", assoc: ApackAssociation{Extension: ".abc"}, apack: apack, wantErr: "does not name an executable"},
		{name: "unknown executable", assoc: ApackAssociation{Executable: "other", Extension: ".abc"}, apack: apack, wantErr: "unknown executable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.assoc.Validate(tt.apack)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				assert.Equal(t, strings.ToLower(tt.assoc.Extension), tt.assoc.Extension)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestLocalPackageFileAssociationsRoundTrip(t *testing.T) {
	pkg := LocalPackage{
		Package: Package{Id: "radioconf", Version: "1.0.0"},
		FileAssociations: []FileAssociationRecord{
			{Extension: ".radioconf", ExePath: "/p/radioconf", OwnerId: "SiliconLabs.slt.radioconf.radioconf", Paths: []string{"/a"}, ClaimedDefault: true},
		},
	}
	data, err := json.Marshal(pkg)
	require.NoError(t, err)
	var decoded LocalPackage
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, pkg.FileAssociations, decoded.FileAssociations)

	empty, err := json.Marshal(LocalPackage{Package: Package{Id: "x"}})
	require.NoError(t, err)
	assert.NotContains(t, string(empty), "fileAssociations")
}
