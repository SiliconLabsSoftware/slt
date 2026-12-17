/*******************************************************************************
 * @file
 * @brief Normalization and validation of installation paths.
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
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// normalize resolves a user path to a clean absolute path using host OS rules.
func (i *installations) normalize(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("path is empty")
	}
	p, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	if isNetworkPath(p) {
		return "", fmt.Errorf("UNC/network paths are not supported: %q", path)
	}
	if err := i.rejectLinks(p); err != nil {
		return "", err
	}
	return p, nil
}

// rejectLinks rejects an existing symbolic-link component without resolving it.
func (i *installations) rejectLinks(path string) error {
	cur := filepath.VolumeName(path) + string(filepath.Separator)
	rel, err := filepath.Rel(cur, path)
	if err != nil {
		return err
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "." || part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := i.fs.Lstat(cur)
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if isSystemSymlinkAlias(cur) {
				continue
			}
			return fmt.Errorf("symbolic-link path is not supported: %q", path)
		}
		if isPlatformAlias(info) {
			return fmt.Errorf("non-local path alias is not supported: %q", path)
		}
	}
	return nil
}

// SamePath compares paths using the host OS's documented case semantics.
// Catalog consumers use it whenever they need to identify one installation.
func SamePath(a, b string) bool {
	if pathComparisonIsCaseInsensitive() {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// samePath keeps the package-internal callers concise while sharing the
// public catalog identity rule with Core.
func samePath(a, b string) bool { return SamePath(a, b) }

// has reports whether entries contain p under samePath comparison.
func has(es []Entry, p string) bool {
	for _, e := range es {
		if samePath(e.Path, p) {
			return true
		}
	}
	return false
}

// overlaps reports whether either installation root contains the other.
func overlaps(a, b string) bool { return contains(a, b) || contains(b, a) }

// contains reports whether child is parent itself or lies beneath parent.
func contains(parent, child string) bool {
	r, err := filepath.Rel(parent, child)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator)) && !filepath.IsAbs(r)
}

// join is the package-local path join helper.
func join(parts ...string) string { return filepath.Join(parts...) }

// writableParent verifies that the nearest existing ancestor permits file creation.
func (i *installations) writableParent(path string) error {
	p := filepath.Dir(path)
	for {
		if _, err := i.fs.Stat(p); err == nil {
			f, err := i.fs.CreateTemp(p, ".slt-write-test-*")
			if err != nil {
				return fmt.Errorf("installation parent %q is not writable: %w", p, err)
			}
			n := f.Name()
			f.Close()
			i.fs.Remove(n)
			return nil
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat installation parent %q: %w", p, err)
		}
		next := filepath.Dir(p)
		if next == p {
			return fmt.Errorf("no existing parent for %q", path)
		}
		p = next
	}
}
