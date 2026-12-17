/*******************************************************************************
 * @file
 * @brief Isolation of package test data and fake home directories under the repository.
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

package slttestlib

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var (
	sandboxMu      sync.Mutex
	cachedRepoRoot string
	packageDir     string
)

// RepoRoot walks up from the current working directory (and, if needed, from
// this source file) until it finds a directory containing go.work or .git.
func RepoRoot() string {
	sandboxMu.Lock()
	defer sandboxMu.Unlock()
	if cachedRepoRoot != "" {
		return cachedRepoRoot
	}

	candidates := make([]string, 0, 2)
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Dir(file))
	}

	for _, start := range candidates {
		dir := start
		for {
			if fileExists(filepath.Join(dir, "go.work")) || fileExists(filepath.Join(dir, ".git")) {
				cachedRepoRoot = dir
				return cachedRepoRoot
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	if wd, err := os.Getwd(); err == nil {
		cachedRepoRoot = wd
		return cachedRepoRoot
	}
	cachedRepoRoot = "."
	return cachedRepoRoot
}

// TestDataRoot returns <repo>/target/test_data.
func TestDataRoot() string {
	return filepath.Join(RepoRoot(), "target", "test_data")
}

// PackageTestDir returns the stable per-package fixture root under
// target/test_data/packages/<rel-path-from-repo>/. Relative path is derived
// from the process working directory (the package dir during go test).
func PackageTestDir() string {
	sandboxMu.Lock()
	if packageDir != "" {
		dir := packageDir
		sandboxMu.Unlock()
		return dir
	}
	sandboxMu.Unlock()

	root := RepoRoot()
	wd, err := os.Getwd()
	rel := "unknown"
	if err == nil {
		if r, relErr := filepath.Rel(root, wd); relErr == nil && r != "." && !strings.HasPrefix(r, "..") {
			rel = r
		} else {
			rel = filepath.Base(wd)
		}
	}
	dir := filepath.Join(root, "target", "test_data", "packages", filepath.FromSlash(rel))

	sandboxMu.Lock()
	packageDir = dir
	sandboxMu.Unlock()
	return dir
}

const sandboxReadyEnv = "SLT_TEST_DATA_SANDBOX"

func pathUnderDir(path, dir string) bool {
	if path == "" || dir == "" {
		return false
	}
	cleanPath := filepath.Clean(path)
	cleanDir := filepath.Clean(dir)
	if cleanPath == cleanDir {
		return true
	}
	prefix := cleanDir + string(os.PathSeparator)
	return strings.HasPrefix(cleanPath, prefix)
}

func ensurePackageDirs() (pkgDir, tmpDir, homeDir string) {
	pkgDir = PackageTestDir()
	tmpDir = filepath.Join(pkgDir, "tmp")
	homeDir = filepath.Join(pkgDir, "home")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		panic("slttestlib.EnsureSandbox: mkdir tmp: " + err.Error())
	}
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		panic("slttestlib.EnsureSandbox: mkdir home: " + err.Error())
	}
	return pkgDir, tmpDir, homeDir
}

func applySandboxEnv(tmpDir, homeDir string, force bool) {
	if force || !pathUnderDir(os.Getenv("HOME"), PackageTestDir()) {
		_ = os.Setenv("HOME", homeDir)
	}
	if force || !pathUnderDir(os.Getenv("USERPROFILE"), PackageTestDir()) {
		_ = os.Setenv("USERPROFILE", homeDir)
	}
	if force || !pathUnderDir(os.Getenv("TMPDIR"), PackageTestDir()) {
		_ = os.Setenv("TMPDIR", tmpDir)
	}
	if force || !pathUnderDir(os.Getenv("TEMP"), PackageTestDir()) {
		_ = os.Setenv("TEMP", tmpDir)
	}
	if force || !pathUnderDir(os.Getenv("TMP"), PackageTestDir()) {
		_ = os.Setenv("TMP", tmpDir)
	}
}

// EnsureSandbox creates the package test directory layout and points HOME /
// USERPROFILE (and TMPDIR as a straggler safety net) at subdirs under it when
// those env vars are not already under the package test dir. It does not wipe
// the package directory; use RunTests for a clean-at-start flow.
//
// TempDir / FakeHome call this for layout only — they must not clobber a
// per-test HOME already set under the package sandbox (e.g. FakeHome).
func EnsureSandbox() string {
	pkgDir, tmpDir, homeDir := ensurePackageDirs()
	applySandboxEnv(tmpDir, homeDir, false)
	return pkgDir
}

// BeginPackageTests clears the package test directory and ensures the sandbox
// env. Call this at the start of a custom TestMain before other setup:
//
//	func TestMain(m *testing.M) {
//		slttestlib.BeginPackageTests()
//		// ... package-specific setup ...
//		os.Exit(m.Run())
//	}
//
// Prefer RunTests when no custom TestMain setup is needed.
//
// If this process (or its parent) already initialized the sandbox — including
// helper subprocesses that re-enter TestMain — the package dir is not wiped
// again so parent fixtures remain intact.
func BeginPackageTests() string {
	if os.Getenv(sandboxReadyEnv) == "1" {
		return EnsureSandbox()
	}

	sandboxMu.Lock()
	packageDir = ""
	sandboxMu.Unlock()

	pkgDir := PackageTestDir()
	if err := os.RemoveAll(pkgDir); err != nil {
		panic("slttestlib.BeginPackageTests: remove package test dir: " + err.Error())
	}
	_, tmpDir, homeDir := ensurePackageDirs()
	applySandboxEnv(tmpDir, homeDir, true)
	_ = os.Setenv(sandboxReadyEnv, "1")
	return pkgDir
}

// RunTests cleans the package test directory, ensures the sandbox env, then
// runs the package tests. Intended use:
//
//	func TestMain(m *testing.M) {
//		os.Exit(slttestlib.RunTests(m))
//	}
func RunTests(m *testing.M) int {
	BeginPackageTests()
	return m.Run()
}

// TempDir creates a fresh empty directory under the package test dir for this
// test and registers cleanup. Prefer this over t.TempDir() / os.TempDir().
func TempDir(t *testing.T) string {
	t.Helper()
	EnsureSandbox()
	parent := filepath.Join(PackageTestDir(), "tmp", sanitizeName(t.Name()))
	if err := os.MkdirAll(parent, 0o755); err != nil {
		t.Fatalf("slttestlib.TempDir: mkdir parent: %v", err)
	}
	dir, err := os.MkdirTemp(parent, "test-*")
	if err != nil {
		t.Fatalf("slttestlib.TempDir: MkdirTemp: %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})
	return dir
}

// SharedDir returns a named directory under the package test tmp root that is
// not cleaned when an individual test ends. Use for suite-level Setup_Tests
// fixtures that must outlive the setup test (caller or package wipe removes it).
// Each call recreates an empty directory at that name.
func SharedDir(name string) string {
	EnsureSandbox()
	dir := filepath.Join(PackageTestDir(), "tmp", "shared", sanitizeName(name))
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic("slttestlib.SharedDir: mkdir: " + err.Error())
	}
	return dir
}

// FakeHome creates a fresh empty home directory under the package test dir for
// this test, sets HOME/USERPROFILE to it for the duration of the test (restored
// via t.Cleanup), and returns the path.
func FakeHome(t *testing.T) string {
	t.Helper()
	EnsureSandbox()
	parent := filepath.Join(PackageTestDir(), "homes", sanitizeName(t.Name()))
	_ = os.RemoveAll(parent)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		t.Fatalf("slttestlib.FakeHome: mkdir: %v", err)
	}

	prevHome := os.Getenv("HOME")
	prevProfile := os.Getenv("USERPROFILE")
	_ = os.Setenv("HOME", parent)
	_ = os.Setenv("USERPROFILE", parent)
	t.Cleanup(func() {
		_ = os.Setenv("HOME", prevHome)
		_ = os.Setenv("USERPROFILE", prevProfile)
		_ = os.RemoveAll(parent)
	})
	return parent
}

// SeedSilabsLayout creates common ~/.silabs subdirs under home for tests that
// expect an SLT install/log layout.
func SeedSilabsLayout(t *testing.T, home string) {
	t.Helper()
	paths := []string{
		filepath.Join(home, ".silabs", "logs", "slt"),
		filepath.Join(home, ".silabs", "slt"),
		filepath.Join(home, ".silabs", "slt", "installs", "conan", "temp"),
		filepath.Join(home, "Desktop"),
	}
	for _, p := range paths {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatalf("slttestlib.SeedSilabsLayout: mkdir %s: %v", p, err)
		}
	}
}

func sanitizeName(name string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		" ", "_",
		"(", "_",
		")", "_",
		"=", "_",
		">", "_",
		"<", "_",
	)
	s := replacer.Replace(name)
	if len(s) > 120 {
		s = s[:120]
	}
	if s == "" {
		return "test"
	}
	return s
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
