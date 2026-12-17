/*******************************************************************************
 * @file
 * @brief Parsing, version ordering, and presentation of SLT changelog entries.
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

package commands

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed change_log.txt
var changeLog string

var (
	changeLogExecutableFunc = os.Executable
	changeLogWriteFileFunc  = os.WriteFile
	changeLogVersionPattern = regexp.MustCompile(`^\d+(?:\.\d+)+$`)
)

const changeLogOutputFileName = "changelog"

type changeLogEntry struct {
	Version string   `json:"version"`
	Changes []string `json:"changes"`
}

// ChangeLog returns the changelog as JSON or as the latest summary plus a generated file path.
func (c *Core) ChangeLog(isJSON bool) string {
	entries, err := parseChangeLog(changeLog)
	if err != nil {
		return err.Error()
	}
	sortChangeLogEntries(entries)
	if isJSON {
		data, err := json.MarshalIndent(entries, "", "  ")
		if err != nil {
			return fmt.Sprintf("json.MarshalIndent changelog error: %v", err)
		}
		return string(data)
	}

	fullText := renderChangeLog(entries)
	summaryCount := min(2, len(entries))
	summary := renderChangeLog(entries[:summaryCount])
	outPath, err := writeChangeLogFile(fullText)
	if err != nil {
		if summary == "" {
			return err.Error()
		}
		return summary + "\n" + err.Error()
	}
	if summary == "" {
		return outPath
	}
	return summary + "\n" + outPath
}

func parseChangeLog(text string) ([]changeLogEntry, error) {
	lines := strings.Split(text, "\n")
	entries := make([]changeLogEntry, 0)
	var current *changeLogEntry

	for idx, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if changeLogVersionPattern.MatchString(line) {
			if current != nil {
				entries = append(entries, *current)
			}
			current = &changeLogEntry{Version: line}
			continue
		}
		if current == nil {
			return nil, fmt.Errorf("change log line %d: change entry without version", idx+1)
		}
		if line == rawLine {
			return nil, fmt.Errorf("change log line %d: invalid version line %q", idx+1, rawLine)
		}
		current.Changes = append(current.Changes, line)
	}

	if current != nil {
		entries = append(entries, *current)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("change log is empty")
	}
	return entries, nil
}

func sortChangeLogEntries(entries []changeLogEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		return compareChangeLogVersions(entries[i].Version, entries[j].Version) > 0
	})
}

func compareChangeLogVersions(left string, right string) int {
	leftParts := parseChangeLogVersionParts(left)
	rightParts := parseChangeLogVersionParts(right)
	limit := max(len(leftParts), len(rightParts))
	for idx := range limit {
		leftVal := 0
		if idx < len(leftParts) {
			leftVal = leftParts[idx]
		}
		rightVal := 0
		if idx < len(rightParts) {
			rightVal = rightParts[idx]
		}
		switch {
		case leftVal > rightVal:
			return 1
		case leftVal < rightVal:
			return -1
		}
	}
	return 0
}

func parseChangeLogVersionParts(version string) []int {
	parts := strings.Split(version, ".")
	ret := make([]int, 0, len(parts))
	for _, part := range parts {
		val, err := strconv.Atoi(part)
		if err != nil {
			return []int{0}
		}
		ret = append(ret, val)
	}
	return ret
}

func renderChangeLog(entries []changeLogEntry) string {
	var builder strings.Builder
	for idx, entry := range entries {
		if idx > 0 {
			builder.WriteString("\n\n")
		}
		builder.WriteString(entry.Version)
		for _, change := range entry.Changes {
			builder.WriteString("\n\t")
			builder.WriteString(change)
		}
	}
	return builder.String()
}

func writeChangeLogFile(text string) (string, error) {
	exePath, err := changeLogExecutableFunc()
	if err != nil {
		return "", fmt.Errorf("os.Executable error: %w", err)
	}
	outPath := filepath.Join(filepath.Dir(exePath), changeLogOutputFileName)
	if err := changeLogWriteFileFunc(outPath, []byte(text), 0o644); err != nil {
		return "", fmt.Errorf("write changelog file %s: %w", outPath, err)
	}
	return outPath, nil
}
