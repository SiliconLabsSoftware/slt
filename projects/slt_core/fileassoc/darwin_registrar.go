/*******************************************************************************
 * @file
 * @brief Creation and registration of macOS file handler bundles.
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
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

const macLsregister = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

// darwinRegistrar creates a small AppleScript applet per extension. Launch
// Services only accepts app bundles as document handlers, and Finder passes
// opened files as an Apple Event, so a shell script bundle would not receive
// them. It has no OS build tag so it can be tested with a fake home directory
// and command runner.
type darwinRegistrar struct {
	homeDir func() (string, error)
	run     commandRunner
}

type darwinHandler struct {
	request    registration
	dir        string
	bundle     string
	scriptFile string
	name       string
	typeName   string
	bundleId   string
	docSpec    metadata.ApackAssociation
	rank       string
	exportType bool
}

func newDarwinRegistrar() registrar {
	return &darwinRegistrar{homeDir: os.UserHomeDir, run: defaultCommandRunner}
}

func (r *darwinRegistrar) handlersDir() (string, error) {
	home, err := r.homeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, "Library", "Application Support", "SiliconLabs", "slt", "file-handlers"), nil
}

func (r *darwinRegistrar) Register(req registration) (metadata.FileAssociationRecord, error) {
	dir, err := r.handlersDir()
	if err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	name := macName(req.PackageId, req.Spec.Extension)
	bundle := filepath.Join(dir, name+".app")
	scriptFile := filepath.Join(dir, name+".applescript")
	bundleId := macBundleId(req.PackageId, req.Spec.Extension)
	typeName := req.Spec.Description
	if typeName == "" {
		typeName = req.Label + " file"
	}
	// Probe before the previous applet is unregistered, so it still counts as ours.
	rank, docSpec, exportType := r.decide(req.Spec)
	handler := darwinHandler{
		request: req, dir: dir, bundle: bundle, scriptFile: scriptFile, name: name,
		typeName: typeName, bundleId: bundleId, docSpec: docSpec, rank: rank, exportType: exportType,
	}
	if err := r.buildHandlerBundle(handler); err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	return metadata.FileAssociationRecord{
		Extension:      req.Spec.Extension,
		ExePath:        req.ExePath,
		OwnerId:        bundleId,
		Paths:          []string{bundle},
		ClaimedDefault: rank == macRankDefault,
	}, nil
}

func (r *darwinRegistrar) buildHandlerBundle(handler darwinHandler) error {
	if err := os.MkdirAll(handler.dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", handler.dir, err)
	}
	if err := r.removePreviousBundle(handler.bundle); err != nil {
		return err
	}
	if err := os.WriteFile(handler.scriptFile, []byte(buildMacAppleScript(handler.request.ExePath)), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", handler.scriptFile, err)
	}
	defer os.Remove(handler.scriptFile)
	if _, err := r.run("osacompile", "-o", handler.bundle, handler.scriptFile); err != nil {
		return r.removeFailedBundle(handler.bundle, err)
	}
	if err := r.patchHandlerInfo(handler); err != nil {
		return r.removeFailedBundle(handler.bundle, err)
	}
	// Editing Info.plist invalidates the ad-hoc signature osacompile applied.
	if _, err := r.run("codesign", "--force", "--sign", "-", handler.bundle); err != nil {
		logger.Log("WARNING: fileassoc: codesign failed: %v", err)
	}
	if _, err := r.run(macLsregister, "-f", handler.bundle); err != nil {
		logger.Log("WARNING: fileassoc: lsregister failed: %v", err)
	}
	return nil
}

func (r *darwinRegistrar) removePreviousBundle(bundle string) error {
	if _, err := os.Stat(bundle); err != nil {
		return nil
	}
	if _, err := r.run(macLsregister, "-u", bundle); err != nil {
		logger.Log("WARNING: fileassoc: lsregister -u failed: %v", err)
	}
	if err := os.RemoveAll(bundle); err != nil {
		return fmt.Errorf("remove %s: %w", bundle, err)
	}
	return nil
}

func (r *darwinRegistrar) removeFailedBundle(bundle string, err error) error {
	_ = os.RemoveAll(bundle)
	return err
}

func (r *darwinRegistrar) patchHandlerInfo(handler darwinHandler) error {
	plist := filepath.Join(handler.bundle, "Contents", "Info.plist")
	patches := []struct{ key, flag, value string }{
		{"CFBundleIdentifier", "-string", handler.bundleId},
		{"CFBundleName", "-string", handler.name},
		{"LSUIElement", "-bool", "YES"},
		{"CFBundleDocumentTypes", "-xml", buildMacDocumentTypesXML(handler.docSpec, handler.typeName, handler.rank)},
	}
	if exported := buildMacExportedTypesXML(handler.request.Spec, handler.typeName); exported != "" && handler.exportType {
		patches = append(patches, struct{ key, flag, value string }{"UTExportedTypeDeclarations", "-xml", exported})
	}
	for _, patch := range patches {
		if _, err := r.run("plutil", "-replace", patch.key, patch.flag, patch.value, plist); err != nil {
			return fmt.Errorf("patch Info.plist %s: %w", patch.key, err)
		}
	}
	return nil
}

// probe returns the UTI Launch Services assigns to extension and the bundle id
// of its current default application.
func (r *darwinRegistrar) probe(extension string) (uti, bundleId string, err error) {
	out, err := r.run("osascript", "-l", "JavaScript", "-e", buildMacProbeScript(extension))
	if err != nil {
		return "", "", err
	}
	uti, bundleId, _ = strings.Cut(strings.TrimSpace(out), "\t")
	return strings.TrimSpace(uti), strings.TrimSpace(bundleId), nil
}

// decide picks the handler rank and the document type to declare. A foreign
// default application keeps the default: the applet is only an Alternate. A
// type another app already declares for the extension is reused, not exported.
func (r *darwinRegistrar) decide(spec metadata.ApackAssociation) (rank string, docSpec metadata.ApackAssociation, exportType bool) {
	docSpec = spec
	uti, owner, err := r.probe(spec.Extension)
	if err != nil {
		logger.Log("WARNING: fileassoc: cannot query the handler of %s, registering as an alternate handler: %v", spec.Extension, err)
		return macRankAlternate, docSpec, true
	}
	rank = macRankDefault
	if owner != "" && !strings.HasPrefix(owner, macBundleIdPrefix) {
		logger.Log("WARNING: fileassoc: %s is already handled by %s; registered as an alternate handler", spec.Extension, owner)
		rank = macRankAlternate
	}
	if uti != "" && !strings.HasPrefix(uti, "dyn.") && uti != spec.Uti && !strings.HasPrefix(uti, macBundleIdPrefix) {
		logger.Log("INFO: fileassoc: %s is already declared as %s; reusing it", spec.Extension, uti)
		docSpec.Uti = uti
		return rank, docSpec, false
	}
	return rank, docSpec, true
}

func (r *darwinRegistrar) Unregister(rec metadata.FileAssociationRecord) error {
	var errs []error
	for _, path := range rec.Paths {
		if _, err := os.Stat(path); err == nil {
			if _, err := r.run(macLsregister, "-u", path); err != nil {
				logger.Log("WARNING: fileassoc: lsregister -u failed: %v", err)
			}
		}
		if err := os.RemoveAll(path); err != nil {
			errs = append(errs, fmt.Errorf("remove %s: %w", path, err))
		}
	}
	return errors.Join(errs...)
}
