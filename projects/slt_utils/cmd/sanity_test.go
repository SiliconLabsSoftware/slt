/*******************************************************************************
 * @file
 * @brief Tests execution and evaluation of SLT sanity checks.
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

package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

const (
	sanityHelperModeEnv = "SLT_SANITY_HELPER_MODE"
	sanityHelperArgsEnv = "SLT_SANITY_HELPER_EXPECTED_ARGS"
	sanityHelperLogEnv  = "SLT_SANITY_HELPER_LOG"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv(sanityHelperModeEnv); mode != "" {
		runSanityHelperProcess(mode)
		return
	}
	os.Exit(slttestlib.RunTests(m))
}

func runSanityHelperProcess(mode string) {
	args := os.Args[1:]
	if expected := os.Getenv(sanityHelperArgsEnv); expected != "" &&
		strings.Join(args, "|") != expected {
		fmt.Fprintf(os.Stderr, "unexpected arguments: %q, want %q\n", args, expected)
		os.Exit(2)
	}

	if logPath := os.Getenv(sanityHelperLogEnv); logPath != "" {
		logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open helper log: %v\n", err)
			os.Exit(2)
		}
		_, err = fmt.Fprintln(logFile, strings.Join(args, "|"))
		closeErr := logFile.Close()
		if err != nil || closeErr != nil {
			fmt.Fprintf(os.Stderr, "write helper log: %v, close: %v\n", err, closeErr)
			os.Exit(2)
		}
	}

	switch mode {
	case "success":
		fmt.Println("installation complete")
		fmt.Fprintln(os.Stderr, "warning only")
		os.Exit(0)
	case "error-output":
		fmt.Println("ERROR: simulated install problem")
		os.Exit(0)
	case "exit-error":
		fmt.Fprintln(os.Stderr, "ordinary diagnostic")
		os.Exit(7)
	default:
		fmt.Fprintf(os.Stderr, "unknown helper mode %q\n", mode)
		os.Exit(2)
	}
}

func TestContainsErrorIndicator(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{name: "error", line: "ERROR: install stopped", want: true},
		{name: "errors", line: "two errors occurred", want: true},
		{name: "failed", line: "download failed.", want: true},
		{name: "fatal", line: "fatal condition", want: true},
		{name: "panic", line: "panic: unexpected state", want: true},
		{name: "embedded marker", line: "errorless and failures are not markers", want: false},
		{name: "underscore boundary", line: "prefix_error_suffix", want: false},
		{name: "normal output", line: "installation completed successfully", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsErrorIndicator(tt.line); got != tt.want {
				t.Errorf("containsErrorIndicator(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestHasWord(t *testing.T) {
	tests := []struct {
		name string
		text string
		word string
		want bool
	}{
		{name: "at start", text: "error happened", word: "error", want: true},
		{name: "at end", text: "an error", word: "error", want: true},
		{name: "after embedded occurrence", text: "errorless then error!", word: "error", want: true},
		{name: "digits are word characters", text: "error2 only", word: "error", want: false},
		{name: "absent", text: "all clear", word: "error", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasWord(tt.text, tt.word); got != tt.want {
				t.Errorf("hasWord(%q, %q) = %v, want %v", tt.text, tt.word, got, tt.want)
			}
		})
	}
}

func TestIsWordChar(t *testing.T) {
	for _, r := range []rune{'a', 'z', 'A', 'Z', '0', '9', '_'} {
		if !isWordChar(r) {
			t.Errorf("isWordChar(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{'-', ' ', '.', 'é'} {
		if isWordChar(r) {
			t.Errorf("isWordChar(%q) = true, want false", r)
		}
	}
}

func TestRunSltInstall(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	recipe := filepath.Join(slttestlib.TempDir(t), "recipe.slt")

	t.Run("success streams both outputs", func(t *testing.T) {
		t.Setenv(sanityHelperModeEnv, "success")
		t.Setenv(sanityHelperArgsEnv, strings.Join([]string{
			"install", "--check-updates=false", "-f", recipe,
		}, "|"))

		output := captureSanityStdout(t, func() {
			if err := runSltInstall(executable, recipe, []string{"--check-updates=false", "-f"}); err != nil {
				t.Fatalf("runSltInstall() error = %v", err)
			}
		})
		if !strings.Contains(output, "[out] installation complete") {
			t.Errorf("stdout was not streamed: %q", output)
		}
		if !strings.Contains(output, "[err] warning only") {
			t.Errorf("stderr was not streamed: %q", output)
		}
	})

	t.Run("error marker in output", func(t *testing.T) {
		t.Setenv(sanityHelperModeEnv, "error-output")
		t.Setenv(sanityHelperArgsEnv, "")

		err := runSltInstall(executable, recipe, []string{"-f"})
		if err == nil || !strings.Contains(err.Error(), "output contains 1 error line") {
			t.Fatalf("runSltInstall() error = %v, want detected output error", err)
		}
	})

	t.Run("nonzero exit", func(t *testing.T) {
		t.Setenv(sanityHelperModeEnv, "exit-error")
		t.Setenv(sanityHelperArgsEnv, "")

		err := runSltInstall(executable, recipe, []string{"-f"})
		if err == nil || !strings.Contains(err.Error(), "exited with error") {
			t.Fatalf("runSltInstall() error = %v, want process exit error", err)
		}
	})

	t.Run("start failure", func(t *testing.T) {
		missingExecutable := filepath.Join(slttestlib.TempDir(t), "missing-slt")
		err := runSltInstall(missingExecutable, recipe, nil)
		if err == nil || !strings.Contains(err.Error(), "failed to start slt") {
			t.Fatalf("runSltInstall() error = %v, want start error", err)
		}
	})
}

func TestSanityCheckValidation(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}

	t.Run("missing executable", func(t *testing.T) {
		err := sanityCheck(filepath.Join(slttestlib.TempDir(t), "missing-slt"), slttestlib.TempDir(t))
		assertSanityErrorContains(t, err, "slt executable not found")
	})

	t.Run("missing folder", func(t *testing.T) {
		err := sanityCheck(executable, filepath.Join(slttestlib.TempDir(t), "missing-folder"))
		assertSanityErrorContains(t, err, "sanity folder not accessible")
	})

	t.Run("folder is a file", func(t *testing.T) {
		path := filepath.Join(slttestlib.TempDir(t), "not-a-folder")
		writeSanityFile(t, path, "file")
		err := sanityCheck(executable, path)
		assertSanityErrorContains(t, err, "sanity folder is not a directory")
	})

	t.Run("no recipes", func(t *testing.T) {
		folder := slttestlib.TempDir(t)
		writeSanityFile(t, filepath.Join(folder, "notes.txt"), "ignored")
		err := sanityCheck(executable, folder)
		assertSanityErrorContains(t, err, "no .slt files found")
	})

	t.Run("home directory unavailable", func(t *testing.T) {
		folder := slttestlib.TempDir(t)
		writeSanityFile(t, filepath.Join(folder, "recipe.slt"), "recipe")
		clearSanityHomeEnvironment(t)
		err := sanityCheck(executable, folder)
		assertSanityErrorContains(t, err, "failed to determine user home directory")
	})
}

func TestSanityCheckSuccess(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}

	folder := slttestlib.TempDir(t)
	firstRecipe := filepath.Join(folder, "first.SLT")
	secondRecipe := filepath.Join(folder, "second.slt")
	lockPath := filepath.Join(folder, "stale.LOCK")
	writeSanityFile(t, firstRecipe, "first")
	writeSanityFile(t, secondRecipe, "second")
	writeSanityFile(t, lockPath, "stale")
	writeSanityFile(t, filepath.Join(folder, "notes.txt"), "ignored")
	nested := filepath.Join(folder, "nested")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatalf("create nested directory: %v", err)
	}
	writeSanityFile(t, filepath.Join(nested, "ignored.slt"), "ignored")

	home := slttestlib.TempDir(t)
	setSanityHome(t, home)
	logMarker := filepath.Join(home, ".silabs", "logs", "slt", "old.log")
	if err := os.MkdirAll(filepath.Dir(logMarker), 0700); err != nil {
		t.Fatalf("create logs directory: %v", err)
	}
	writeSanityFile(t, logMarker, "old log")

	helperLog := filepath.Join(slttestlib.TempDir(t), "calls.log")
	t.Setenv(sanityHelperModeEnv, "success")
	t.Setenv(sanityHelperArgsEnv, "")
	t.Setenv(sanityHelperLogEnv, helperLog)
	setCleanLogsForTest(t, true)

	if err := sanityCheck(executable, folder); err != nil {
		t.Fatalf("sanityCheck() error = %v", err)
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Errorf("lock file still exists or stat failed unexpectedly: %v", err)
	}
	if _, err := os.Stat(logMarker); !os.IsNotExist(err) {
		t.Errorf("old log still exists or stat failed unexpectedly: %v", err)
	}

	data, err := os.ReadFile(helperLog)
	if err != nil {
		t.Fatalf("read helper calls: %v", err)
	}
	gotCalls := strings.Split(strings.TrimSpace(string(data)), "\n")
	wantCalls := []string{
		"install|-f|" + firstRecipe,
		"install|--check-updates=false|-f|" + firstRecipe,
		"install|-f|" + secondRecipe,
		"install|--check-updates=false|-f|" + secondRecipe,
	}
	if strings.Join(gotCalls, "\n") != strings.Join(wantCalls, "\n") {
		t.Errorf("helper calls = %q, want %q", gotCalls, wantCalls)
	}
}

func TestSanityCheckPropagatesInstallFailure(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	folder := slttestlib.TempDir(t)
	writeSanityFile(t, filepath.Join(folder, "broken.slt"), "recipe")
	setSanityHome(t, slttestlib.TempDir(t))
	t.Setenv(sanityHelperModeEnv, "error-output")
	setCleanLogsForTest(t, false)

	err = sanityCheck(executable, folder)
	assertSanityErrorContains(t, err, "sanity failed for")
	assertSanityErrorContains(t, err, "(install)")
}

func TestSanityCommandRun(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	folder := slttestlib.TempDir(t)
	writeSanityFile(t, filepath.Join(folder, "command.slt"), "recipe")
	setSanityHome(t, slttestlib.TempDir(t))
	t.Setenv(sanityHelperModeEnv, "success")
	setCleanLogsForTest(t, false)

	oldPath, oldFolder := sanitySltPath, sanityFolder
	t.Cleanup(func() {
		sanitySltPath, sanityFolder = oldPath, oldFolder
	})
	sanitySltPath = executable
	sanityFolder = folder

	output := captureSanityStdout(t, func() {
		sanityCmd.Run(sanityCmd, nil)
	})
	if !strings.Contains(output, "SLT sanity check passed") {
		t.Errorf("command output = %q, want success message", output)
	}
}

func captureSanityStdout(t *testing.T, fn func()) string {
	t.Helper()

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	oldStdout := os.Stdout
	os.Stdout = writePipe
	defer func() {
		os.Stdout = oldStdout
		_ = readPipe.Close()
		_ = writePipe.Close()
	}()

	fn()
	if err := writePipe.Close(); err != nil {
		t.Fatalf("close stdout pipe: %v", err)
	}
	output, err := io.ReadAll(readPipe)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	return string(output)
}

func writeSanityFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func setCleanLogsForTest(t *testing.T, value bool) {
	t.Helper()
	old := cleanLogs
	t.Cleanup(func() {
		cleanLogs = old
	})
	cleanLogs = value
}

func setSanityHome(t *testing.T, home string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
		t.Setenv("HOMEDRIVE", "")
		t.Setenv("HOMEPATH", "")
		return
	}
	t.Setenv("HOME", home)
}

func clearSanityHomeEnvironment(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", "")
		t.Setenv("HOMEDRIVE", "")
		t.Setenv("HOMEPATH", "")
		return
	}
	t.Setenv("HOME", "")
}

func assertSanityErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want text %q", err, want)
	}
}
