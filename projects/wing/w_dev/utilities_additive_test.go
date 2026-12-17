/*******************************************************************************
 * @file
 * @brief Tests development paths, platform downloads, and Go tool invocation.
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
	"fmt"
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

func TestMain(m *testing.M) {
	os.Exit(slttestlib.RunTests(m))
}

func TestLocalPathAndCommandHelpers(t *testing.T) {
	got, err := GetLocalPath("child/file")
	if err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(got) != filepath.Join(wd, "child", "file") {
		t.Fatalf("GetLocalPath() = %q", got)
	}

	goExe, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &SltContext{sltBinaryLocation: goExe}
	if ctx.BinaryLocation() != goExe {
		t.Fatalf("BinaryLocation() = %q", ctx.BinaryLocation())
	}
	out, err := ctx.Run("version")
	if err != nil || !strings.Contains(out, "go version") {
		t.Fatalf("go version through context = %q, %v", out, err)
	}
	if _, err := ctx.RunAndPrintVersion(); err == nil {
		t.Fatal("go executable unexpectedly accepted SLT --version flag")
	}
	if err := runCommand(exec.Command(goExe, "version")); err != nil {
		t.Fatalf("runCommand success path failed: %v", err)
	}
	if err := runCommand(exec.Command(goExe, "definitely-not-a-go-command")); err == nil {
		t.Fatal("runCommand failure path returned nil")
	}
}

func TestSltLocationAndPlatformURL(t *testing.T) {
	home := slttestlib.FakeHome(t)
	ctx, err := SltLocate()
	if err != nil || ctx != nil {
		t.Fatalf("missing SltLocate() = %#v, %v", ctx, err)
	}

	name := "slt"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(home, filepath.FromSlash(sltInstallationLocation), name)
	if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte("fixture"), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, err = SltLocate()
	if err != nil || ctx == nil || ctx.BinaryLocation() != binary {
		t.Fatalf("present SltLocate() = %#v, %v", ctx, err)
	}

	url := getSltArtifactoryUrlForLocalPlatform()
	wantSuffix := fmt.Sprintf("slt-cli_%s_%s.zip", runtime.GOOS, runtime.GOARCH)
	if !strings.HasSuffix(url, artifactorySubPath+wantSuffix) {
		t.Fatalf("platform URL = %q", url)
	}
}

func TestGoBuildHelpersWithFakeGoExecutable(t *testing.T) {
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	root := slttestlib.TempDir(t)
	fakeBin := filepath.Join(root, "bin")
	if err := os.MkdirAll(fakeBin, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeName := "go"
	if runtime.GOOS == "windows" {
		fakeName += ".exe"
	}
	fakeGo := filepath.Join(fakeBin, fakeName)
	source := filepath.Join(root, "fake_go.go")
	const fakeSource = `package main
import (
	"io"
	"os"
	"path/filepath"
)
func main() {
	executable, err := os.Executable()
	if err != nil { panic(err) }
	self, err := os.Open(executable)
	if err != nil { panic(err) }
	defer self.Close()
	out, err := os.Create(filepath.Join(".", "demo"))
	if err != nil { panic(err) }
	if _, err = io.Copy(out, self); err != nil { panic(err) }
	if err = out.Close(); err != nil { panic(err) }
	_ = os.Chmod("demo", 0755)
}`
	if err := os.WriteFile(source, []byte(fakeSource), 0o644); err != nil {
		t.Fatal(err)
	}
	build := exec.Command(realGo, "build", "-o", fakeGo, source)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fake go: %v\n%s", err, output)
	}

	// BuildGoProgramInSourceDirectory currently resolves a relative srcDir
	// twice, so supply both directories expected by the production helper.
	if err := os.MkdirAll(filepath.Join(root, "src", "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))

	local, err := BuildGoProgramInSourceDirectory("demo", "src", "dist", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(local); err != nil {
		t.Fatalf("local build output missing: %v", err)
	}
	cross, err := BuildGoProgramInSourceDirectory("demo", "src", "dist", "linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(filepath.Base(cross), "linux-amd64") {
		t.Fatalf("unexpected cross-build name %q", cross)
	}
	all, err := BuildGoProgramInSourceDirectoryForAllPlatforms("demo", "src", "dist")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 6 {
		t.Fatalf("all-platform build count = %d", len(all))
	}

	if err := RunGoProgramFromSourceDirectory("src", "ignored"); err != nil {
		t.Fatalf("RunGoProgramFromSourceDirectory failed: %v", err)
	}
}

func TestCurlAndPipeToLocalShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows bash may be an unconfigured WSL launcher")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	outPath := filepath.Join(slttestlib.TempDir(t), "script-output")
	script := fmt.Sprintf("printf local-script > %q\n", filepath.ToSlash(outPath))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(script))
	}))
	defer server.Close()

	if err := CurlAndPipeToShell(server.URL); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "local-script" {
		t.Fatalf("script output = %q", data)
	}
}
