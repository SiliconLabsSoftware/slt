/*******************************************************************************
 * @file
 * @brief Execution and evaluation of SLT sanity checks.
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

//Package cmd implementation
package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

var (
	sanitySltPath string
	sanityFolder  string
	cleanLogs     bool
)

var sanityCmd = &cobra.Command{
	Use:   "sanity",
	Short: "Check sanity of SLT",
	Long:  `Check sanity of SLT.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := sanityCheck(sanitySltPath, sanityFolder)
		if err != nil {
			cobra.CheckErr(err)
		}
		fmt.Println("SLT sanity check passed")
	},
}

func init() {
	rootCmd.AddCommand(sanityCmd)
	sanityCmd.Flags().StringVarP(&sanitySltPath, "slt-path", "s", "", "path to SLT (required).")
	sanityCmd.Flags().StringVarP(&sanityFolder, "folder", "f", "", "sanity recipes folder (required).")
	sanityCmd.Flags().BoolVarP(&cleanLogs, "clean-logs", "c", false, "clean logs directory before running sanity check (optional).")
	sanityCmd.MarkFlagRequired("slt-path")
	sanityCmd.MarkFlagRequired("folder")
}

// sanityCheck:
// scans sanityFolder folder for .slt files
// removes all .lock files from sanityFolder
// .slt files are found:
// for each .slt file:
// - remove ~/.silabs/logs/slt directory
// - run `slt install <pkg>`
// - check if output contains error of non zero code is returned
// - fails immidiatelly if any errros found
func sanityCheck(sltPath string, folder string) error {
	fmt.Printf("=== SLT sanity check ===\n")
	fmt.Printf("SLT executable : %s\n", sltPath)
	fmt.Printf("Recipes folder : %s\n", folder)

	if _, err := os.Stat(sltPath); err != nil {
		return fmt.Errorf("slt executable not found: %w", err)
	}

	info, err := os.Stat(folder)
	if err != nil {
		return fmt.Errorf("sanity folder not accessible: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("sanity folder is not a directory: %s", folder)
	}

	entries, err := os.ReadDir(folder)
	if err != nil {
		return fmt.Errorf("failed to read sanity folder: %w", err)
	}

	var sltFiles []string
	var lockFiles []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		switch strings.ToLower(filepath.Ext(name)) {
		case ".slt":
			sltFiles = append(sltFiles, filepath.Join(folder, name))
		case ".lock":
			lockFiles = append(lockFiles, filepath.Join(folder, name))
		}
	}

	fmt.Printf("\n--- Removing %d .lock file(s) ---\n", len(lockFiles))
	for _, lf := range lockFiles {
		fmt.Printf("  removing %s\n", lf)
		if err := os.Remove(lf); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove lock file %s: %w", lf, err)
		}
	}

	if len(sltFiles) == 0 {
		return fmt.Errorf("no .slt files found in %s", folder)
	}

	fmt.Printf("\n--- Found %d .slt recipe(s) ---\n", len(sltFiles))
	for _, sf := range sltFiles {
		fmt.Printf("  %s\n", sf)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to determine user home directory: %w", err)
	}
	logsDir := filepath.Join(homeDir, ".silabs", "logs", "slt")

	installScenarios := []struct {
		label string
		args  []string
	}{
		{"install", []string{"-f"}},
		{"no-check-updates", []string{"--check-updates=false", "-f"}},
	}

	for i, sf := range sltFiles {
		fmt.Printf("\n=== [%d/%d] %s ===\n", i+1, len(sltFiles), filepath.Base(sf))

		if cleanLogs {
			fmt.Printf("  cleaning logs dir: %s\n", logsDir)
			if err := os.RemoveAll(logsDir); err != nil {
				return fmt.Errorf("failed to remove logs dir %s: %w", logsDir, err)
			}
			fmt.Printf("  logs dir cleaned\n")
		}

		for _, s := range installScenarios {
			fmt.Printf("  running [%s]: %s install %s %s\n", s.label, sltPath, strings.Join(s.args, " "), sf)
			if err := runSltInstall(sltPath, sf, s.args); err != nil {
				return fmt.Errorf("sanity failed for %s (%s): %w", sf, s.label, err)
			}
			fmt.Printf("  OK [%s]: %s\n", s.label, filepath.Base(sf))
			time.Sleep(100 * time.Millisecond)
		}
	}

	return nil
}

// runSltInstall runs `slt install <recipe>` streaming combined output to stdout
// and fails if the process exits with a non-zero code or if the output contains
// an error indicator.
func runSltInstall(sltPath string, recipe string, args []string) error {
	cmdArgs := append([]string{"install"}, args...)
	cmdArgs = append(cmdArgs, recipe)
	cmd := exec.Command(sltPath, cmdArgs...)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start slt: %w", err)
	}

	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		errorLines []string
		scanStream = func(r io.Reader, prefix string) {
			defer wg.Done()
			scanner := bufio.NewScanner(r)
			scanner.Buffer(make([]byte, 64*1024), 1024*1024)
			for scanner.Scan() {
				line := scanner.Text()
				fmt.Printf("    [%s] %s\n", prefix, line)
				if containsErrorIndicator(line) {
					mu.Lock()
					errorLines = append(errorLines, line)
					mu.Unlock()
				}
			}
		}
	)

	wg.Add(2)
	go scanStream(stdoutPipe, "out")
	go scanStream(stderrPipe, "err")
	wg.Wait()

	waitErr := cmd.Wait()

	if waitErr != nil {
		return fmt.Errorf("slt install exited with error: %w", waitErr)
	}
	if len(errorLines) > 0 {
		return fmt.Errorf("slt install output contains %d error line(s); first: %q",
			len(errorLines), errorLines[0])
	}
	return nil
}

// containsErrorIndicator detects error markers in a single output line in a
// case-insensitive manner. We look for whole-word "error"/"errors"/"failed"
// to reduce false positives (e.g. words like "errorless" won't match).
func containsErrorIndicator(line string) bool {
	lower := strings.ToLower(line)
	for _, marker := range []string{"error", "errors", "failed", "fatal", "panic"} {
		if hasWord(lower, marker) {
			return true
		}
	}
	return false
}

// hasWord reports whether s contains word as a whole token (delimited by
// non-letter/digit characters or string boundaries).
func hasWord(s, word string) bool {
	idx := 0
	for {
		i := strings.Index(s[idx:], word)
		if i < 0 {
			return false
		}
		start := idx + i
		end := start + len(word)
		leftOk := start == 0 || !isWordChar(rune(s[start-1]))
		rightOk := end == len(s) || !isWordChar(rune(s[end]))
		if leftOk && rightOk {
			return true
		}
		idx = end
	}
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_'
}
