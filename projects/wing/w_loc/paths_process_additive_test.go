/*******************************************************************************
 * @file
 * @brief Tests detection of development and production layouts and executable paths.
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

package w_loc

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestMain(m *testing.M) {
	os.Exit(slttestlib.RunTests(m))
}

func TestDevelopmentAndProductionDetection(t *testing.T) {
	root := slttestlib.TempDir(t)
	if err := detectDev(root); err == nil {
		t.Fatal("directory without wing-daemon passed development detection")
	}
	if err := os.Mkdir(filepath.Join(root, "wing-daemon"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := detectDev(root); err != nil {
		t.Fatalf("development detection failed: %v", err)
	}

	if err := detectProd(root); err == nil {
		t.Fatal("directory without service passed production detection")
	}
	service := "sdm-service"
	if runtime.GOOS == "windows" {
		service += ".exe"
	}
	if err := os.WriteFile(filepath.Join(root, service), []byte("fixture"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := detectProd(root); err != nil {
		t.Fatalf("production detection failed: %v", err)
	}
}

func TestLocateDevelopmentHomeAndCommands(t *testing.T) {
	home := slttestlib.FakeHome(t)
	t.Setenv("WING_USE_DEV", "")
	t.Setenv("WING_HOME", home)

	got, err := locateDevHome()
	if err != nil || got != home {
		t.Fatalf("locateDevHome() = %q, %v", got, err)
	}
	dir, isDev, err := locateWingDirectory()
	if err != nil || !isDev || dir != home {
		t.Fatalf("locateWingDirectory() = %q, %v, %v", dir, isDev, err)
	}

	wd, commands, err := ServerCommand()
	if err != nil || wd != filepath.Join(home, "wing-daemon") ||
		len(commands) != 2 || commands[0] != "node" || commands[1] != "src/main.js" {
		t.Fatalf("ServerCommand() = %q, %v, %v", wd, commands, err)
	}
	wd, commands, err = UiCommand()
	if err != nil || wd != filepath.Join(home, "wing-ui") ||
		len(commands) != 3 || commands[0] != "npx" {
		t.Fatalf("UiCommand() = %q, %v, %v", wd, commands, err)
	}
	wd, commands, err = ShrikeCommand()
	if err != nil || wd != filepath.Join(home, "wing-adapter") ||
		len(commands) != 3 || commands[0] != "go" {
		t.Fatalf("ShrikeCommand() = %q, %v, %v", wd, commands, err)
	}
}

func TestLocateDevelopmentHomeRequiresOptIn(t *testing.T) {
	_ = slttestlib.FakeHome(t)
	t.Setenv("WING_HOME", "")
	if err := os.Unsetenv("WING_USE_DEV"); err != nil {
		t.Fatal(err)
	}
	if _, err := locateDevHome(); err == nil {
		t.Fatal("development home was located without WING_USE_DEV")
	}
}

func TestExecutableAndProcessHelpers(t *testing.T) {
	exe, err := ExtcapExecutable()
	if err != nil || exe == "" {
		t.Fatalf("ExtcapExecutable() = %q, %v", exe, err)
	}
	service, err := CustomDaemonPath()
	if err == nil || service != "" {
		t.Fatalf("expected no adjacent resources.json, got %q, %v", service, err)
	}

	goExe, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(slttestlib.TempDir(t), goExe, "version"); err != nil {
		t.Fatalf("Run() failed to start local executable: %v", err)
	}
	if err := Run(slttestlib.TempDir(t), filepath.Join("missing", "executable")); err == nil {
		t.Fatal("Run() unexpectedly started a missing executable")
	}
	if err := RunAndWait(slttestlib.TempDir(t), goExe, "version"); err != nil {
		t.Fatalf("RunAndWait() failed: %v", err)
	}
}
