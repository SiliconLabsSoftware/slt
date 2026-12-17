/*******************************************************************************
 * @file
 * @brief Creation of Linux desktop handlers and MIME type registrations.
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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// linuxRegistrar writes a shared-mime-info package and a hidden .desktop file
// under ~/.local/share. It has no OS build tag so it can be tested on any host
// with a fake home directory and command runner. It never touches gsettings.
type linuxRegistrar struct {
	homeDir func() (string, error)
	// configDir returns the XDG config directory where xdg-mime keeps mimeapps.list.
	configDir func() (string, error)
	// dataDirs returns the XDG data directories searched for mime/globs2, most important first.
	dataDirs func() []string
	run      commandRunner
}

func newLinuxRegistrar() registrar {
	return &linuxRegistrar{
		homeDir:  os.UserHomeDir,
		dataDirs: defaultLinuxDataDirs,
		configDir: func() (string, error) {
			if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
				return dir, nil
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			return filepath.Join(home, ".config"), nil
		},
		run: defaultCommandRunner,
	}
}

// defaultLinuxDataDirs follows the XDG base directory spec.
func defaultLinuxDataDirs() []string {
	var dirs []string
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		dirs = append(dirs, dir)
	} else if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share"))
	}
	system := os.Getenv("XDG_DATA_DIRS")
	if system == "" {
		system = "/usr/local/share:/usr/share"
	}
	for _, dir := range strings.Split(system, ":") {
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

func (r *linuxRegistrar) dirs() (mimeRoot, mimePackages, apps string, err error) {
	home, err := r.homeDir()
	if err != nil {
		return "", "", "", fmt.Errorf("resolve home directory: %w", err)
	}
	share := filepath.Join(home, ".local", "share")
	if r.dataDirs != nil {
		if dataDirs := r.dataDirs(); len(dataDirs) > 0 && dataDirs[0] != "" {
			share = dataDirs[0]
		}
	}
	return filepath.Join(share, "mime"), filepath.Join(share, "mime", "packages"), filepath.Join(share, "applications"), nil
}

// runOptional runs a helper tool whose failure must not fail the registration.
func (r *linuxRegistrar) runOptional(name string, args ...string) string {
	out, err := r.run(name, args...)
	if err != nil {
		logger.Log("WARNING: fileassoc: %s failed: %v", name, err)
		return ""
	}
	return out
}

const linuxWriteFileError = "write %s: %w"

func (r *linuxRegistrar) Register(req registration) (metadata.FileAssociationRecord, error) {
	mimeRoot, mimePackages, apps, err := r.dirs()
	if err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	id := linuxId(req.PackageId, req.Spec.Extension)
	mime := linuxMime(req.PackageId, req.Spec)
	desktopId := id + ".desktop"
	description := req.Spec.Description
	if description == "" {
		description = req.Label + " file"
	}
	mime, paths, err := r.writeHandlerFiles(req, id, mime, description, mimePackages, apps)
	if err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	r.runOptional("update-mime-database", mimeRoot)
	r.runOptional("update-desktop-database", apps)

	claimed := r.claimMimeDefault(mime, desktopId)
	return metadata.FileAssociationRecord{
		Extension:      req.Spec.Extension,
		ExePath:        req.ExePath,
		OwnerId:        desktopId,
		Paths:          paths,
		ClaimedDefault: claimed,
		Mime:           mime,
	}, nil
}

func (r *linuxRegistrar) writeHandlerFiles(req registration, id, mime, description, mimePackages, apps string) (string, []string, error) {
	desktopId := id + ".desktop"
	mimeFile := filepath.Join(mimePackages, id+".xml")
	desktopFile := filepath.Join(apps, desktopId)
	paths := []string{mimeFile, desktopFile}
	if existing := r.existingMime(req.Spec.Extension, mime, mimePackages); existing != "" {
		logger.Log("INFO: fileassoc: %s is already typed as %s; %s joins it instead of declaring %s", req.Spec.Extension, existing, desktopId, mime)
		mime = existing
		paths = []string{desktopFile}
	}
	for _, dir := range []string{mimePackages, apps} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", nil, fmt.Errorf("create %s: %w", dir, err)
		}
	}
	if len(paths) == 2 {
		if err := os.WriteFile(mimeFile, []byte(buildLinuxMimeXML(mime, description, req.Spec.Extension)), 0o644); err != nil {
			return "", nil, fmt.Errorf(linuxWriteFileError, mimeFile, err)
		}
	} else if err := os.Remove(mimeFile); err != nil && !os.IsNotExist(err) {
		logger.Log("WARNING: fileassoc: remove stale %s: %v", mimeFile, err)
	}
	if err := os.WriteFile(desktopFile, []byte(buildLinuxDesktopEntry(req.Label, req.ExePath, mime)), 0o644); err != nil {
		if len(paths) == 2 {
			_ = os.Remove(mimeFile)
		}
		return "", nil, fmt.Errorf(linuxWriteFileError, desktopFile, err)
	}
	return mime, paths, nil
}

func (r *linuxRegistrar) claimMimeDefault(mime, desktopId string) bool {
	current := strings.TrimSpace(r.runOptional("xdg-mime", "query", "default", mime))
	if current != "" && current != desktopId {
		logger.Log("WARNING: fileassoc: %s is already handled by %s; %s is registered but not the default", mime, current, desktopId)
		return false
	}
	if _, err := r.run("xdg-mime", "default", desktopId, mime); err != nil {
		logger.Log("WARNING: fileassoc: xdg-mime default failed: %v", err)
		return false
	}
	return true
}

func (r *linuxRegistrar) Unregister(rec metadata.FileAssociationRecord) error {
	var errs []error
	for _, path := range rec.Paths {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("remove %s: %w", path, err))
		}
	}
	if err := r.releaseDefault(rec); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if mimeRoot, _, apps, err := r.dirs(); err == nil {
		r.runOptional("update-mime-database", mimeRoot)
		r.runOptional("update-desktop-database", apps)
	}
	return nil
}

// existingMime returns the mime type the shared-mime-info database already
// assigns to extension, or "" when it has none. Types declared by SLT's own
// mime packages and the type SLT is about to declare (own) do not count.
func (r *linuxRegistrar) existingMime(extension, own, mimePackages string) string {
	if r.dataDirs == nil {
		return ""
	}
	owned := ownedMimeTypes(mimePackages)
	owned[own] = true
	best, bestWeight := "", -1
	for _, dir := range r.dataDirs() {
		data, err := os.ReadFile(filepath.Join(dir, "mime", "globs2"))
		if err != nil {
			continue
		}
		mime, weight := matchGlobs2(string(data), extension, owned)
		if weight > bestWeight {
			best, bestWeight = mime, weight
		}
	}
	return best
}

// ownedMimeTypes lists the mime types declared by SLT mime packages (slt-*.xml).
func ownedMimeTypes(mimePackages string) map[string]bool {
	owned := make(map[string]bool)
	files, _ := filepath.Glob(filepath.Join(mimePackages, "slt-*.xml"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var pkg struct {
			Types []struct {
				Type string `xml:"type,attr"`
			} `xml:"mime-type"`
		}
		if xml.Unmarshal(data, &pkg) != nil {
			continue
		}
		for _, t := range pkg.Types {
			owned[t.Type] = true
		}
	}
	return owned
}

// matchGlobs2 returns the highest weighted mime type of a globs2 file whose
// "*.ext" glob matches extension, skipping types in ignore. Lines have the form
// weight:mime:glob[:flags]; globs match case-insensitively unless flags has "cs".
func matchGlobs2(content, extension string, ignore map[string]bool) (string, int) {
	best, bestWeight := "", -1
	for _, line := range strings.Split(content, "\n") {
		mime, weight := matchingGlob(line, extension, ignore)
		if weight > bestWeight {
			best, bestWeight = mime, weight
		}
	}
	return best, bestWeight
}

func matchingGlob(line, extension string, ignore map[string]bool) (string, int) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", -1
	}
	fields := strings.Split(line, ":")
	if len(fields) < 3 || ignore[fields[1]] {
		return "", -1
	}
	weight, err := strconv.Atoi(fields[0])
	if err != nil {
		return "", -1
	}
	want := "*" + extension
	caseSensitive := len(fields) > 3 && slices.Contains(strings.Split(fields[3], ","), "cs")
	if fields[2] != want && (caseSensitive || !strings.EqualFold(fields[2], want)) {
		return "", -1
	}
	return fields[1], weight
}

// releaseDefault removes this package's desktop id from the mimeapps.list entry
// that Register wrote with xdg-mime default. Other handlers listed for the same
// mime type are kept. Nothing is touched unless SLT claimed the default.
func (r *linuxRegistrar) releaseDefault(rec metadata.FileAssociationRecord) error {
	if !rec.ClaimedDefault || rec.Mime == "" || rec.OwnerId == "" {
		return nil
	}
	configDir, err := r.configDir()
	if err != nil {
		return fmt.Errorf("resolve config directory: %w", err)
	}
	path := filepath.Join(configDir, "mimeapps.list")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	updated, changed := removeMimeDefault(string(data), rec.Mime, rec.OwnerId)
	if !changed {
		return nil
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// removeMimeDefault drops ownerId from the [Default Applications] entry for mime.
// The line is removed when no handler remains. Lines that do not mention ownerId
// are returned unchanged.
func removeMimeDefault(content, mime, ownerId string) (string, bool) {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	inDefaults := false
	changed := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			inDefaults = trimmed == "[Default Applications]"
		}
		if !inDefaults {
			out = append(out, line)
			continue
		}
		updated, found, keep := removeMimeDefaultEntry(line, trimmed, mime, ownerId)
		if !found {
			out = append(out, line)
			continue
		}
		changed = true
		if keep {
			out = append(out, updated)
		}
	}
	if !changed {
		return content, false
	}
	return strings.Join(out, "\n"), true
}

func removeMimeDefaultEntry(line, trimmed, mime, ownerId string) (string, bool, bool) {
	prefix := mime + "="
	if !strings.HasPrefix(trimmed, prefix) {
		return line, false, true
	}
	var kept []string
	found := false
	for _, id := range strings.Split(strings.TrimPrefix(trimmed, prefix), ";") {
		id = strings.TrimSpace(id)
		switch {
		case id == "":
		case id == ownerId:
			found = true
		default:
			kept = append(kept, id)
		}
	}
	if !found {
		return line, false, true
	}
	if len(kept) == 0 {
		return "", true, false
	}
	return prefix + strings.Join(kept, ";") + ";", true, true
}
