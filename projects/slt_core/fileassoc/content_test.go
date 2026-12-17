/*******************************************************************************
 * @file
 * @brief Tests platform-specific identifiers and handler content for file associations.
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
	"encoding/xml"
	"strings"
	"testing"

	"slt/slt_core/metadata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToken(t *testing.T) {
	assert.Equal(t, "radioconf", token("radioconf"))
	assert.Equal(t, "radioconf", token(".radioconf"))
	assert.Equal(t, "a_b_c-d_1", token("a b/c-d.1"))
	assert.Equal(t, "____", token("../.."))
}

func TestWindowsContent(t *testing.T) {
	assert.Equal(t, "SiliconLabs.slt.radio_tool.radioconf", windowsProgID("radio tool", ".radioconf"))
	assert.Equal(t, `"C:\Tools\radio conf.exe" "%1"`, buildWindowsOpenCommand(`C:\Tools\radio conf.exe`))
	assert.Equal(t, `"C:\Tools\radio.exe",0`, buildWindowsIcon(`C:\Tools\radio.exe`))
}

func TestLinuxContent(t *testing.T) {
	assert.Equal(t, "slt-radioconf-radioconf", linuxId("RadioConf", ".RadioConf"))
	assert.Equal(t, "application/x-slt-radioconf-abc", linuxMime("radioconf", metadata.ApackAssociation{Extension: ".abc"}))
	assert.Equal(t, "application/x-custom", linuxMime("radioconf", metadata.ApackAssociation{Extension: ".abc", Mime: "application/x-custom"}))

	mimeXML := buildLinuxMimeXML("application/x-a", `Radio <conf> & "more"`, ".radioconf")
	var parsed struct {
		Types []struct {
			Type    string `xml:"type,attr"`
			Comment string `xml:"comment"`
			Glob    struct {
				Pattern string `xml:"pattern,attr"`
			} `xml:"glob"`
		} `xml:"mime-type"`
	}
	require.NoError(t, xml.Unmarshal([]byte(mimeXML), &parsed))
	require.Len(t, parsed.Types, 1)
	assert.Equal(t, "application/x-a", parsed.Types[0].Type)
	assert.Equal(t, `Radio <conf> & "more"`, parsed.Types[0].Comment)
	assert.Equal(t, "*.radioconf", parsed.Types[0].Glob.Pattern)

	desktop := buildLinuxDesktopEntry("Radio\nTool", `/opt/my "tool"/$bin%x`, "application/x-a")
	assert.Contains(t, desktop, "[Desktop Entry]\n")
	assert.Contains(t, desktop, "Name=Radio\\nTool\n")
	assert.Contains(t, desktop, `Exec="/opt/my \"tool\"/\$bin%%x" %f`+"\n")
	assert.Contains(t, desktop, "MimeType=application/x-a;\n")
	assert.Contains(t, desktop, "NoDisplay=true\n")
	assert.Equal(t, 1, strings.Count(desktop, "\nExec="), "newline in the name must not inject keys")
}

func TestMacContent(t *testing.T) {
	assert.Equal(t, "radio_tool-radioconf", macName("radio tool", ".radioconf"))
	assert.Equal(t, "com.silabs.slt.fileassoc.radio-tool-radioconf", macBundleId("radio tool", ".radioconf"))

	script := buildMacAppleScript(`/Users/a b/"x"\y`)
	assert.Contains(t, script, `quoted form of "/Users/a b/\"x\"\\y"`)
	assert.Contains(t, script, "on open theFiles")
	assert.Contains(t, script, "POSIX path of aFile")

	spec := metadata.ApackAssociation{Extension: ".radioconf", Mime: "application/x-silabs-radioconf", Uti: "com.silabs.radioconf"}
	docTypes := buildMacDocumentTypesXML(spec, "Radio <conf>", macRankDefault)
	assert.Contains(t, docTypes, "<key>LSHandlerRank</key><string>Default</string>")
	assert.Contains(t, buildMacDocumentTypesXML(spec, "Radio", macRankAlternate), "<key>LSHandlerRank</key><string>Alternate</string>")
	assert.Contains(t, docTypes, "<key>CFBundleTypeExtensions</key><array><string>radioconf</string></array>")
	assert.Contains(t, docTypes, "<string>Radio &lt;conf&gt;</string>")
	assert.Contains(t, docTypes, "<key>LSItemContentTypes</key><array><string>com.silabs.radioconf</string></array>")
	require.NoError(t, xml.Unmarshal([]byte(docTypes), new(struct{})))

	exported := buildMacExportedTypesXML(spec, "Radio")
	assert.Contains(t, exported, "<key>UTTypeIdentifier</key><string>com.silabs.radioconf</string>")
	assert.Contains(t, exported, "<key>public.mime-type</key><string>application/x-silabs-radioconf</string>")
	require.NoError(t, xml.Unmarshal([]byte(exported), new(struct{})))

	noUti := metadata.ApackAssociation{Extension: ".radioconf"}
	assert.Empty(t, buildMacExportedTypesXML(noUti, "Radio"))
	assert.NotContains(t, buildMacDocumentTypesXML(noUti, "Radio", macRankDefault), "LSItemContentTypes")

	probe := buildMacProbeScript(".radioconf")
	assert.Contains(t, probe, `typeWithFilenameExtension("radioconf")`)
	assert.Contains(t, probe, "URLForApplicationToOpenContentType")
}
