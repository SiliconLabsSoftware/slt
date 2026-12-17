/*******************************************************************************
 * @file
 * @brief Tests builds of small Go programs and SLT development context failures.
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

package w_dev

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func buildSecondPassFakeGo(t *testing.T) string {
	t.Helper()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	root := slttestlib.TempDir(t)
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "fake_go.go")
	body := `package main
import ("io"; "os"; "path/filepath"; "strings")
func main() {
	if os.Getenv("SECOND_PASS_GO_FAIL") != "" { os.Exit(18) }
	base := strings.ToLower(filepath.Base(os.Args[0]))
	if !strings.HasPrefix(base, "go") { return }
	executable, err := os.Executable(); if err != nil { panic(err) }
	self, err := os.Open(executable); if err != nil { panic(err) }; defer self.Close()
	out, err := os.Create(filepath.Join(".", "demo")); if err != nil { panic(err) }
	_, err = io.Copy(out, self); if err != nil { panic(err) }
	if err = out.Close(); err != nil { panic(err) }
	_ = os.Chmod("demo", 0755)
}`
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	fakeGo := filepath.Join(binDir, name)
	if output, err := exec.Command(realGo, "build", "-o", fakeGo, source).CombinedOutput(); err != nil {
		t.Fatalf("build fake go: %v\n%s", err, output)
	}
	return binDir
}

func TestSecondPassBuildAndRunRealTinyPrograms(t *testing.T) {
	root := slttestlib.TempDir(t)
	t.Chdir(root)
	binDir := buildSecondPassFakeGo(t)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := os.MkdirAll(filepath.Join(root, "demo", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}

	executable, err := BuildGoProgramInSourceDirectory("demo", "demo", "dist", "", "")
	if err != nil {
		t.Fatalf("BuildGoProgramInSourceDirectory() = %v", err)
	}
	if _, err := os.Stat(executable); err != nil {
		t.Fatalf("built executable missing: %v", err)
	}
	if err := BuildAndRunGoProgramFromSourceDirectory("demo", "demo", "dist", "expected"); err != nil {
		t.Fatalf("BuildAndRunGoProgramFromSourceDirectory() = %v", err)
	}

	runDir := filepath.Join(root, "run-source")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := RunGoProgramFromSourceDirectory("run-source", "argument"); err != nil {
		t.Fatalf("RunGoProgramFromSourceDirectory(args) = %v", err)
	}
	if err := RunGoProgramFromSourceDirectory("run-source"); err != nil {
		t.Fatalf("RunGoProgramFromSourceDirectory() = %v", err)
	}
	t.Setenv("SECOND_PASS_GO_FAIL", "1")
	if err := RunGoProgramFromSourceDirectory("run-source"); err == nil {
		t.Fatal("RunGoProgramFromSourceDirectory() returned nil for a failed command")
	}
}

func TestSecondPassBuildHelpersReturnSetupAndToolErrors(t *testing.T) {
	root := slttestlib.TempDir(t)
	t.Chdir(root)
	if err := os.WriteFile(filepath.Join(root, "blocked-dist"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildGoProgramInSourceDirectory("demo", "source", "blocked-dist", "", ""); err == nil {
		t.Fatal("build returned nil when the distribution path was a file")
	}

	if err := os.MkdirAll(filepath.Join(root, "source", "source"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	files, err := BuildGoProgramInSourceDirectoryForAllPlatforms("demo", "source", "dist")
	if err == nil {
		t.Fatal("all-platform build returned nil without a go executable")
	}
	if len(files) != 1 || files[0] != "" {
		t.Fatalf("partial all-platform result = %#v", files)
	}
	if err := RunShellScript(filepath.Join(root, "missing.sh")); err == nil {
		t.Fatal("RunShellScript returned nil without bash")
	}
}

func TestSecondPassSltContextEnvironmentAndFailures(t *testing.T) {
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	root := slttestlib.TempDir(t)
	source := filepath.Join(root, "context.go")
	program := `package main
import ("fmt"; "os")
func main() {
	if os.Getenv("SLT_CI") != "true" { os.Exit(14) }
	fmt.Print("ci-environment-seen")
}`
	if err := os.WriteFile(source, []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "context-helper"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(root, name)
	if output, err := exec.Command(realGo, "build", "-o", binary, source).CombinedOutput(); err != nil {
		t.Fatalf("build context helper: %v\n%s", err, output)
	}

	ctx := &SltContext{sltBinaryLocation: binary}
	output, err := ctx.Run("ignored")
	if err != nil || strings.TrimSpace(output) != "ci-environment-seen" {
		t.Fatalf("SltContext.Run() = %q, %v", output, err)
	}
	versionOutput, err := ctx.RunAndPrintVersion()
	if err != nil || strings.TrimSpace(versionOutput) != "ci-environment-seen" {
		t.Fatalf("SltContext.RunAndPrintVersion() = %q, %v", versionOutput, err)
	}

	missing := &SltContext{sltBinaryLocation: filepath.Join(root, "missing")}
	if _, err := missing.Run(); err == nil {
		t.Fatal("SltContext.Run returned nil for a missing binary")
	}
}

func TestSecondPassSltInstallStopsAtInvalidFakeHome(t *testing.T) {
	root := slttestlib.TempDir(t)
	fakeHomeFile := filepath.Join(root, "home-is-a-file")
	if err := os.WriteFile(fakeHomeFile, []byte("fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", fakeHomeFile)
	t.Setenv("USERPROFILE", fakeHomeFile)

	ctx, err := SltInstall()
	if err == nil || ctx != nil {
		t.Fatalf("SltInstall() = %#v, %v; want local setup error", ctx, err)
	}
}

func TestSecondPassCurlRejectsInvalidLocalURL(t *testing.T) {
	if err := CurlAndPipeToShell("://invalid-local-url"); err == nil {
		t.Fatal("CurlAndPipeToShell returned nil for an invalid URL")
	}
}

func TestSecondPassCurlUsesLocalServerAndShortLivedShell(t *testing.T) {
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	root := slttestlib.TempDir(t)
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "fake_bash.go")
	if err := os.WriteFile(source, []byte(`package main
import "os"
func main() {
	if len(os.Args) != 2 { os.Exit(19) }
	if _, err := os.Stat(os.Args[1]); err != nil { os.Exit(20) }
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "bash"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bash := filepath.Join(binDir, name)
	if output, err := exec.Command(realGo, "build", "-o", bash, source).CombinedOutput(); err != nil {
		t.Fatalf("build fake bash: %v\n%s", err, output)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("echo local-only"))
	}))
	defer server.Close()
	if err := CurlAndPipeToShell(server.URL); err != nil {
		t.Fatalf("CurlAndPipeToShell(local server) = %v", err)
	}
}
