/*******************************************************************************
 * @file
 * @brief Reconciliation of desired file associations with recorded package state.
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
	"slices"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// skipInCI reports whether OS integration is disabled, matching shortcuts.
func skipInCI() bool {
	return os.Getenv("SLT_CI") == "true"
}

// isArchive reports whether the package can own file associations.
func isArchive(pkg *metadata.LocalPackage) bool {
	return pkg.InstallerType == metadata.ArchiveEngine && pkg.Path != ""
}

// desired scans the package apacks and returns the associations to register
// for the current platform. Invalid declarations and executables that are not
// available on this platform are skipped and logged, never fatal.
func (m *FileAssocManager) desired(pkg *metadata.LocalPackage) []registration {
	if !isArchive(pkg) {
		return nil
	}
	apacks, err := m.apack.ScanPackageApacks(*pkg)
	if err != nil {
		logger.Log("INFO: fileassoc: no apacks scanned for %s: %v", pkg.IdVersion(), err)
		return nil
	}
	var regs []registration
	seen := make(map[string]string)
	for i := range apacks {
		regs = append(regs, m.desiredForApack(pkg, &apacks[i], seen)...)
	}
	return regs
}

func (m *FileAssocManager) desiredForApack(pkg *metadata.LocalPackage, apackStruct *metadata.ApackStruct, seen map[string]string) []registration {
	var regs []registration
	for _, assoc := range apackStruct.Association {
		reg, ok := m.desiredAssociation(pkg, apackStruct, assoc, seen)
		if ok {
			regs = append(regs, reg)
		}
	}
	return regs
}

func (m *FileAssocManager) desiredAssociation(pkg *metadata.LocalPackage, apackStruct *metadata.ApackStruct, assoc metadata.ApackAssociation, seen map[string]string) (registration, bool) {
	if err := assoc.Validate(apackStruct); err != nil {
		logger.LogError("ERROR: fileassoc: %s: %v", pkg.IdVersion(), err)
		return registration{}, false
	}
	exe, err := m.apack.PrepareExe(assoc.Executable, apackStruct)
	if err != nil || exe == nil || exe.Path == "" {
		logger.Log("INFO: fileassoc: %s: executable %q is not available on this platform: %v", pkg.IdVersion(), assoc.Executable, err)
		return registration{}, false
	}
	if previous, dup := seen[assoc.Extension]; dup {
		logger.Log("WARNING: fileassoc: %s: extension %s is already declared for %s; ignoring %s",
			pkg.IdVersion(), assoc.Extension, previous, assoc.Executable)
		return registration{}, false
	}
	seen[assoc.Extension] = assoc.Executable
	label := apackStruct.Label
	if label == "" {
		label = pkg.Id
	}
	return registration{PackageId: pkg.Id, Label: label, ExePath: exe.Path, Spec: assoc}, true
}

// apply registers regs and stores the resulting records on pkg.
func (m *FileAssocManager) apply(pkg *metadata.LocalPackage, regs []registration) error {
	var errs []error
	var records []metadata.FileAssociationRecord
	for _, reg := range regs {
		rec, err := m.reg.Register(reg)
		if err != nil {
			errs = append(errs, fmt.Errorf("register file association %s for %s: %w", reg.Spec.Extension, pkg.IdVersion(), err))
			continue
		}
		logger.Log("INFO: fileassoc: registered %s for %s (default claimed: %v)", rec.Extension, pkg.IdVersion(), rec.ClaimedDefault)
		records = append(records, rec)
	}
	pkg.FileAssociations = records
	return errors.Join(errs...)
}

// removeRecords unregisters every recorded association of pkg. Records that
// could not be removed are retained so a later run can retry.
func (m *FileAssocManager) removeRecords(pkg *metadata.LocalPackage) error {
	if len(pkg.FileAssociations) == 0 {
		return nil
	}
	var errs []error
	var retained []metadata.FileAssociationRecord
	for _, rec := range pkg.FileAssociations {
		if err := m.reg.Unregister(rec); err != nil {
			errs = append(errs, fmt.Errorf("remove file association %s for %s: %w", rec.Extension, pkg.IdVersion(), err))
			retained = append(retained, rec)
			continue
		}
		logger.Log("INFO: fileassoc: removed %s for %s", rec.Extension, pkg.IdVersion())
	}
	pkg.FileAssociations = retained
	return errors.Join(errs...)
}

// removeFromLocals unregisters the records of the entry of localPkgs that
// matches target, updating that entry in place.
func (m *FileAssocManager) removeFromLocals(target *metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.PartialEqual(*target) })
	if idx == -1 {
		return nil
	}
	return m.removeRecords(&localPkgs[idx])
}

// UpdateInstalled registers file associations for newly installed packages.
func (m *FileAssocManager) UpdateInstalled(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	if skipInCI() {
		return nil
	}
	var errs []error
	for i := range installedPkgs {
		pkg := &installedPkgs[i]
		if !isArchive(pkg) {
			continue
		}
		latest, err := metadata.SearchLocalPackage(localPkgs, pkg.Id, "")
		if err == nil && latest != nil && latest.CompareVersions(pkg) >= 0 && latest.Version == pkg.Version {
			// Same version is already recorded. Re-applying would rewrite the OS
			// registration, and the install merge replaces this local.json row, so
			// keep the records that describe it.
			logger.Log("INFO: fileassoc: %s %s is already installed, not re-applying file associations", pkg.Id, pkg.Version)
			pkg.FileAssociations = append([]metadata.FileAssociationRecord(nil), latest.FileAssociations...)
			continue
		}
		if err == nil && latest != nil && latest.CompareVersions(pkg) > 0 {
			logger.Log("INFO: fileassoc: newer version %s of %s is installed, skipping %s", latest.Version, latest.Id, pkg.Version)
			continue
		}
		// This version becomes the owner: release what the previous owner registered.
		if err == nil && latest != nil {
			errs = append(errs, m.removeFromLocals(latest, localPkgs))
		}
		// The incoming version has no records of its own; start clean.
		pkg.FileAssociations = nil
		if regs := m.desired(pkg); len(regs) > 0 {
			errs = append(errs, m.apply(pkg, regs))
		}
	}
	return errors.Join(errs...)
}

// RemoveAndUpdate removes associations of uninstalled packages and retargets
// them to the newest remaining version.
func (m *FileAssocManager) RemoveAndUpdate(refs []string, localPkgs []metadata.LocalPackage) error {
	if skipInCI() {
		return nil
	}
	removing := make(map[string]bool, len(refs))
	for _, ref := range refs {
		removing[metadata.NormalizeInstallRef(ref)] = true
	}
	var errs []error
	saveLocals := false
	for _, ref := range refs {
		save, err := m.removeAndUpdateOne(ref, localPkgs, removing)
		saveLocals = saveLocals || save
		errs = append(errs, err)
	}
	if saveLocals {
		errs = append(errs, m.util.SaveLocals(localPkgs))
	}
	return errors.Join(errs...)
}

func (m *FileAssocManager) removeAndUpdateOne(ref string, localPkgs []metadata.LocalPackage, removing map[string]bool) (bool, error) {
	normalized := metadata.NormalizeInstallRef(ref)
	idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool {
		return p.InstallIdentity() == normalized
	})
	if idx == -1 {
		logger.Log("WARNING: fileassoc: local package not found for ref %s", ref)
		return false, nil
	}
	removed := &localPkgs[idx]
	if !isArchive(removed) {
		return false, nil
	}
	removeErr := m.removeRecords(removed)
	latest, err := metadata.SearchLocalPackage(localPkgs, removed.Id, "")
	if err != nil || latest == nil || latest.Version != removed.Version {
		return false, removeErr
	}
	prevIdx := m.findPreviousIndex(localPkgs, latest, removing)
	if prevIdx == -1 {
		return false, removeErr
	}
	prev := &localPkgs[prevIdx]
	regs := m.desired(prev)
	if len(regs) == 0 {
		return false, removeErr
	}
	return true, errors.Join(removeErr, m.apply(prev, regs))
}

// findPreviousIndex returns the index of the newest archive version of the
// same id that is older than latest and is not being removed, or -1.
func (m *FileAssocManager) findPreviousIndex(localPkgs []metadata.LocalPackage, latest *metadata.LocalPackage, removing map[string]bool) int {
	prev := -1
	for j := range localPkgs {
		candidate := &localPkgs[j]
		if candidate.Id != latest.Id || candidate.Version == latest.Version || !isArchive(candidate) {
			continue
		}
		if removing[candidate.InstallIdentity()] {
			continue
		}
		if candidate.CompareVersions(latest) >= 0 {
			continue
		}
		if prev == -1 || candidate.CompareVersions(&localPkgs[prev]) > 0 {
			prev = j
		}
	}
	return prev
}

// Reconcile moves OS file associations from the deactivated installation to
// the one becoming active.
func (m *FileAssocManager) Reconcile(previousPkgs []metadata.LocalPackage, activePkgs []metadata.LocalPackage) error {
	if skipInCI() {
		return nil
	}
	var errs []error
	for i := range previousPkgs {
		errs = append(errs, m.removeRecords(&previousPkgs[i]))
	}

	changed := false
	for i := range activePkgs {
		pkg := &activePkgs[i]
		if !isArchive(pkg) {
			continue
		}
		// Records left from when this installation was last active describe
		// registrations that were removed with the previous installation, or
		// that the registration below overwrites under the same identifiers.
		if len(pkg.FileAssociations) > 0 {
			pkg.FileAssociations = nil
			changed = true
		}
		latest, err := metadata.SearchLocalPackage(activePkgs, pkg.Id, "")
		if err == nil && latest != nil && latest.CompareVersions(pkg) > 0 {
			continue
		}
		if regs := m.desired(pkg); len(regs) > 0 {
			errs = append(errs, m.apply(pkg, regs))
			changed = true
		}
	}
	if changed {
		if err := m.util.SaveLocals(activePkgs); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
