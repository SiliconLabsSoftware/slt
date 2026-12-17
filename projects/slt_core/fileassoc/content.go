/*******************************************************************************
 * @file
 * @brief Platform-specific identifiers and handler content for file associations.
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
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"

	"slt/slt_core/metadata"
)

// This file holds the pure content builders for every OS. They have no OS
// build tag so the output can be tested on any host.

// token reduces a package id or extension to [A-Za-z0-9_-]; other characters
// become '_'. A leading '.' of an extension is dropped.
func token(value string) string {
	value = strings.TrimPrefix(value, ".")
	var sb strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			sb.WriteRune(r)
		default:
			sb.WriteRune('_')
		}
	}
	return sb.String()
}

// windowsProgID returns the ProgID SLT owns for a package extension pair.
func windowsProgID(packageId, extension string) string {
	return "SiliconLabs.slt." + token(packageId) + "." + token(extension)
}

// buildWindowsOpenCommand returns the shell\open\command value.
func buildWindowsOpenCommand(exePath string) string {
	return `"` + exePath + `" "%1"`
}

// buildWindowsIcon returns the DefaultIcon value.
func buildWindowsIcon(exePath string) string {
	return `"` + exePath + `",0`
}

// linuxId returns the file name stem used for the mime package and .desktop file.
func linuxId(packageId, extension string) string {
	return "slt-" + strings.ToLower(token(packageId)) + "-" + strings.ToLower(token(extension))
}

// linuxMime returns the declared mime type, or a private one derived from the package.
func linuxMime(packageId string, spec metadata.ApackAssociation) string {
	if spec.Mime != "" {
		return spec.Mime
	}
	return "application/x-slt-" + strings.ToLower(token(packageId)) + "-" + strings.ToLower(token(spec.Extension))
}

func xmlEscape(value string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(value))
	return buf.String()
}

// buildLinuxMimeXML returns a shared-mime-info package for one extension.
func buildLinuxMimeXML(mime, description, extension string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="%s">
    <comment>%s</comment>
    <glob pattern="*%s"/>
  </mime-type>
</mime-info>
`, xmlEscape(mime), xmlEscape(description), xmlEscape(extension))
}

// escapeDesktopString escapes a .desktop string value.
func escapeDesktopString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	value = strings.ReplaceAll(value, "\t", `\t`)
	return value
}

// escapeDesktopExec quotes an executable path for the Exec key.
func escapeDesktopExec(exePath string) string {
	escaped := escapeDesktopString(exePath)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, "`", "\\`")
	escaped = strings.ReplaceAll(escaped, "$", `\$`)
	escaped = strings.ReplaceAll(escaped, "%", "%%")
	return `"` + escaped + `"`
}

// buildLinuxDesktopEntry returns a hidden launcher that only exists to own a mime type.
func buildLinuxDesktopEntry(name, exePath, mime string) string {
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Exec=%s %%f
MimeType=%s;
NoDisplay=true
Terminal=false
`, escapeDesktopString(name), escapeDesktopExec(exePath), escapeDesktopString(mime))
}

// macName returns the bundle file stem for a package extension pair.
func macName(packageId, extension string) string {
	return token(packageId) + "-" + token(extension)
}

// macBundleIdPrefix starts the bundle id of every SLT handler applet.
const macBundleIdPrefix = "com.silabs.slt.fileassoc."

// macBundleId returns the CFBundleIdentifier of the handler applet.
func macBundleId(packageId, extension string) string {
	return macBundleIdPrefix + strings.ReplaceAll(macName(packageId, extension), "_", "-")
}

func escapeAppleScriptString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return value
}

// buildMacAppleScript returns the applet source. Finder delivers the opened
// files as an Apple Event, which the "open" handler turns into arguments.
func buildMacAppleScript(exePath string) string {
	return fmt.Sprintf(`on open theFiles
	set cmd to quoted form of "%s"
	repeat with aFile in theFiles
		set cmd to cmd & " " & quoted form of (POSIX path of aFile)
	end repeat
	do shell script cmd & " >/dev/null 2>&1 &"
end open

on run
end run
`, escapeAppleScriptString(exePath))
}

const plistArrayClose = "</array>"

func plistString(value string) string { return "<string>" + xmlEscape(value) + "</string>" }

// Launch Services handler ranks. Alternate lists the applet in "Open With"
// without ever making it the default.
const (
	macRankDefault   = "Default"
	macRankAlternate = "Alternate"
)

// buildMacProbeScript returns a JavaScript for Automation script that prints
// "<uti>\t<bundle id>": the type Launch Services assigns to extension and the
// bundle id of its current default application. Either part may be empty.
func buildMacProbeScript(extension string) string {
	ext, _ := json.Marshal(strings.TrimPrefix(extension, "."))
	return fmt.Sprintf(`ObjC.import('AppKit');
ObjC.import('UniformTypeIdentifiers');
function run() {
	const type = $.UTType.typeWithFilenameExtension(%s);
	if (!type || type.isNil()) { return "\t"; }
	let id = "";
	const app = $.NSWorkspace.sharedWorkspace.URLForApplicationToOpenContentType(type);
	if (app && !app.isNil()) {
		const bundle = $.NSBundle.bundleWithURL(app);
		if (bundle && !bundle.isNil() && !bundle.bundleIdentifier.isNil()) { id = bundle.bundleIdentifier.js; }
	}
	return type.identifier.js + "\t" + id;
}
`, ext)
}

// buildMacDocumentTypesXML returns the CFBundleDocumentTypes array fragment.
func buildMacDocumentTypesXML(spec metadata.ApackAssociation, name, rank string) string {
	var sb strings.Builder
	sb.WriteString("<array><dict>")
	sb.WriteString("<key>CFBundleTypeName</key>" + plistString(name))
	sb.WriteString("<key>CFBundleTypeExtensions</key><array>" + plistString(strings.TrimPrefix(spec.Extension, ".")) + plistArrayClose)
	sb.WriteString("<key>CFBundleTypeRole</key>" + plistString("Editor"))
	sb.WriteString("<key>LSHandlerRank</key>" + plistString(rank))
	if spec.Uti != "" {
		sb.WriteString("<key>LSItemContentTypes</key><array>" + plistString(spec.Uti) + plistArrayClose)
	}
	sb.WriteString("</dict>" + plistArrayClose)
	return sb.String()
}

// buildMacExportedTypesXML returns the UTExportedTypeDeclarations array
// fragment, or "" when the association declares no UTI.
func buildMacExportedTypesXML(spec metadata.ApackAssociation, name string) string {
	if spec.Uti == "" {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("<array><dict>")
	sb.WriteString("<key>UTTypeIdentifier</key>" + plistString(spec.Uti))
	sb.WriteString("<key>UTTypeDescription</key>" + plistString(name))
	sb.WriteString("<key>UTTypeConformsTo</key><array>" + plistString("public.data") + plistArrayClose)
	sb.WriteString("<key>UTTypeTagSpecification</key><dict>")
	sb.WriteString("<key>public.filename-extension</key><array>" + plistString(strings.TrimPrefix(spec.Extension, ".")) + plistArrayClose)
	if spec.Mime != "" {
		sb.WriteString("<key>public.mime-type</key>" + plistString(spec.Mime))
	}
	sb.WriteString("</dict></dict>" + plistArrayClose)
	return sb.String()
}
