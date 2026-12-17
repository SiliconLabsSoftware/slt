/*******************************************************************************
 * @file
 * @brief Tests ancestor and home directory discovery and development launch wrappers.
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
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
	"slt/wing/w_rest"
)

func buildSecondPassHelper(t *testing.T, names ...string) string {
	t.Helper()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	binDir := filepath.Join(slttestlib.TempDir(t), "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(binDir, "helper.go")
	code := `package main
import ("fmt"; "os")
func main() {
	if os.Getenv("SECOND_PASS_FAIL") != "" { os.Exit(17) }
	fmt.Println("second-pass-helper")
}`
	if err := os.WriteFile(source, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	first := filepath.Join(binDir, names[0]+suffix)
	if output, err := exec.Command(realGo, "build", "-o", first, source).CombinedOutput(); err != nil {
		t.Fatalf("build helper: %v\n%s", err, output)
	}
	for _, name := range names[1:] {
		target := filepath.Join(binDir, name+suffix)
		data, err := os.ReadFile(first)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return binDir
}

func TestSecondPassLocateDevHomeFromAncestor(t *testing.T) {
	root := slttestlib.TempDir(t)
	if err := os.Mkdir(filepath.Join(root, "wing-daemon"), 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "one", "two")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)
	t.Setenv("WING_USE_DEV", "1")
	if err := os.Unsetenv("WING_HOME"); err != nil {
		t.Fatal(err)
	}

	got, err := locateDevHome()
	if err != nil || filepath.Clean(got) != filepath.Clean(root) {
		t.Fatalf("locateDevHome() = %q, %v; want %q", got, err, root)
	}
}

func TestSecondPassLocateDevHomeFromFakeUserHome(t *testing.T) {
	home := slttestlib.FakeHome(t)
	wingHome := filepath.Join(home, "git", "wing")
	if err := os.MkdirAll(filepath.Join(wingHome, "wing-daemon"), 0o755); err != nil {
		t.Fatal(err)
	}
	unrelated := slttestlib.TempDir(t)
	t.Chdir(unrelated)
	t.Setenv("WING_USE_DEV", "1")
	if err := os.Unsetenv("WING_HOME"); err != nil {
		t.Fatal(err)
	}

	got, err := locateDevHome()
	if err != nil || filepath.Clean(got) != filepath.Clean(wingHome) {
		t.Fatalf("locateDevHome() = %q, %v; want %q", got, err, wingHome)
	}
}

func TestSecondPassProductionDiscoveryAndCommands(t *testing.T) {
	home := slttestlib.FakeHome(t)
	if err := os.Unsetenv("WING_USE_DEV"); err != nil {
		t.Fatal(err)
	}
	cache := w_api.DownloadCacheDirectory()
	production := filepath.Join(cache, "wingd", "second-pass-version")
	if err := os.MkdirAll(production, 0o755); err != nil {
		t.Fatal(err)
	}
	serviceName := "sdm-service"
	if runtime.GOOS == "windows" {
		serviceName += ".exe"
	}
	if err := os.WriteFile(filepath.Join(production, serviceName), []byte("fixture"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := locateProdHome()
	if err != nil || filepath.Clean(got) != filepath.Clean(production) {
		t.Fatalf("locateProdHome() = %q, %v; want %q (home %q)", got, err, production, home)
	}
	got, isDev, err := locateWingDirectory()
	if err != nil || isDev || filepath.Clean(got) != filepath.Clean(production) {
		t.Fatalf("locateWingDirectory() = %q, %v, %v", got, isDev, err)
	}

	wd, commands, err := ServerCommand()
	if err != nil || wd == "" || len(commands) != 1 ||
		filepath.Clean(commands[0]) != filepath.Join(production, serviceName) {
		t.Fatalf("ServerCommand() = %q, %#v, %v", wd, commands, err)
	}
	wd, commands, err = UiCommand()
	if err != nil || wd == "" || len(commands) != 1 ||
		!strings.Contains(commands[0], "simplicity-device-manager") {
		t.Fatalf("UiCommand() = %q, %#v, %v", wd, commands, err)
	}
	if _, _, err := ShrikeCommand(); err == nil {
		t.Fatal("ShrikeCommand returned nil without an installed production package")
	}
	if err := ServerStart(); err == nil {
		t.Fatal("ServerStart unexpectedly ran the fixture service")
	}
	if err := UiStart(); err == nil {
		t.Fatal("UiStart unexpectedly ran a missing GUI")
	}
	if err := ShrikeStart(); err == nil {
		t.Fatal("ShrikeStart unexpectedly found a production package")
	}
}

func TestSecondPassDevStartWrappers(t *testing.T) {
	home := slttestlib.TempDir(t)
	for _, dir := range []string{"wing-daemon", "wing-ui", "wing-adapter"} {
		if err := os.Mkdir(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	binDir := buildSecondPassHelper(t, "node", "npx", "go")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("WING_USE_DEV", "1")
	t.Setenv("WING_HOME", home)

	if err := ServerStart(); err != nil {
		t.Fatalf("ServerStart() = %v", err)
	}
	if err := UiStart(); err != nil {
		t.Fatalf("UiStart() = %v", err)
	}
	if err := ShrikeStart(); err != nil {
		t.Fatalf("ShrikeStart() = %v", err)
	}
}

func TestSecondPassRunAndWaitErrorAndDetachedAttributes(t *testing.T) {
	binDir := buildSecondPassHelper(t, "runner")
	runner := filepath.Join(binDir, "runner")
	if runtime.GOOS == "windows" {
		runner += ".exe"
	}
	t.Setenv("SECOND_PASS_FAIL", "1")
	if err := RunAndWait(slttestlib.TempDir(t), runner); err == nil {
		t.Fatal("RunAndWait returned nil for a nonzero process")
	}
	if err := RunAndWait(slttestlib.TempDir(t), filepath.Join(binDir, "missing")); err == nil {
		t.Fatal("RunAndWait returned nil for a missing process")
	}

	cmd := exec.Command(runner)
	setSysProcAttr(cmd)
	if runtime.GOOS == "windows" && cmd.SysProcAttr == nil {
		t.Fatal("setSysProcAttr did not configure the Windows process")
	}
}

func TestSecondPassServerCheckAgainstLocalREST(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != w_api.ServerStatusURI {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"Version":"second-pass","FeatureLevel":9}`)
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, portText, err := net.SplitHostPort(parsed.Host)
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}
	w_rest.SetBaseURL(host, port)
	t.Cleanup(func() { w_rest.SetBaseURL("localhost", w_api.Port) })

	status, err := ServerCheck(false)
	if err != nil || status == nil || status.Version != "second-pass" || status.FeatureLevel != 9 {
		t.Fatalf("ServerCheck(false) = %#v, %v", status, err)
	}
	ServerCheckOrDie(false)
}

func TestSecondPassServerCheckUnavailableWithoutRetry(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	w_rest.SetBaseURL("127.0.0.1", port)
	t.Cleanup(func() { w_rest.SetBaseURL("localhost", w_api.Port) })

	if status, err := ServerCheck(false); err == nil || status != nil ||
		!strings.Contains(err.Error(), "Server is not running") {
		t.Fatalf("ServerCheck(false) = %#v, %v", status, err)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("ServerCheckOrDie did not panic")
		}
	}()
	ServerCheckOrDie(false)
}

func TestSecondPassServerCheckAutoStartsAndBrieflyRetries(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) < 3 {
			_, _ = fmt.Fprint(w, `{not-json`)
			return
		}
		_, _ = fmt.Fprint(w, `{"Version":"started-locally"}`)
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, portText, err := net.SplitHostPort(parsed.Host)
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}
	w_rest.SetBaseURL(host, port)
	t.Cleanup(func() { w_rest.SetBaseURL("localhost", w_api.Port) })

	home := slttestlib.TempDir(t)
	if err := os.Mkdir(filepath.Join(home, "wing-daemon"), 0o755); err != nil {
		t.Fatal(err)
	}
	binDir := buildSecondPassHelper(t, "node")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("WING_USE_DEV", "1")
	t.Setenv("WING_HOME", home)

	status, err := ServerCheck(true)
	if err != nil || status == nil || status.Version != "started-locally" {
		t.Fatalf("ServerCheck(true) = %#v, %v", status, err)
	}
	if requests.Load() != 3 {
		t.Fatalf("status request count = %d; want 3", requests.Load())
	}
}
