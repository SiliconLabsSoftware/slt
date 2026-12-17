/*******************************************************************************
 * @file
 * @brief Selection and copying of log files for export.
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

//Package commands implementation
package commands

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slt/slt_libs/logger"
	"strings"
	"time"
)

const (
	zipFileName = "slt_logs.zip"
	baseName    = "slt_logs"

	// maxEntireLogDirectoryDepth is the maximum number of path segments (directory or file names)
	// allowed under the global log root when copying; deeper paths are skipped. This includes the
	// file itself (e.g. ~/.silabs/logs/slt/a.log -> slt/a.log -> depth 2).
	maxEntireLogDirectoryDepth = 5
)

var (
	mkdirTempFunc         = os.MkdirTemp
	userHomeDirFunc       = os.UserHomeDir
	writeFileFunc         = os.WriteFile
	ioCopyFunc            = io.Copy
	zipFileInfoHeaderFunc = zip.FileInfoHeader
	osStatFunc            = os.Stat
	filepathGlobFunc      = filepath.Glob
)

// logExportSource pairs a logical folder name in the export archive with a filesystem path (file or directory).
type logExportSource struct {
	name           string
	path           string
	isGlobalLogDir bool
}

// ExportLogs API implementation
// This should generally not hard-fail since the whole point is that the system is in a bad state and
// any results are better than none. We should only explode if there are unrecoverable errors.
func (context *Core) ExportLogs(dir string, overwrite bool) (string, error) {
	if context.system.OSIsNotExist(dir) {
		if err := context.system.OSMkdirAll(dir, os.ModePerm); err != nil {
			return "", fmt.Errorf("failed to create directory %s: %v", dir, err)
		}
	}
	tempDir, err := mkdirTempFunc("", "slt-logs")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	homeDir, err := userHomeDirFunc()
	if err != nil {
		// Fallback to current directory if home cannot be determined
		return "", fmt.Errorf("failed to get user home directory: %v", err)
	}

	// Each entry is (logical name, path): logs are copied under tempDir/<name>/...
	logSources := []logExportSource{
		// The global_logs name does not matter because it will use the folder structure of the .silabs/logs directory.
		{name: "global_logs", path: filepath.Join(homeDir, ".silabs", "logs"), isGlobalLogDir: true},
		// These are folders that cannot be changed because of the way that the tools are configured.
		{name: "network_analyzer", path: filepath.Join(homeDir, ".silabs", "na", ".metadata"), isGlobalLogDir: false},
		{name: "energy_profiler", path: filepath.Join(homeDir, "SimplicityStudio", "mep_workspace", ".metadata"), isGlobalLogDir: false},
		{name: "simplicity_studio", path: filepath.Join(homeDir, "SimplicityStudio", "v6_workspace", ".metadata"), isGlobalLogDir: false},
		// These are legacy log paths that will be removed at some point in the future.
		{name: "slc_legacy", path: filepath.Join(homeDir, ".uc", "uc.core.log"), isGlobalLogDir: false},
	}

	errMsg := strings.Builder{}
	copyLogFilesErr := context.copyLogFiles(logSources, tempDir)
	if copyLogFilesErr != nil {
		errMsg.WriteString(copyLogFilesErr.Error())
	}

	// Collect relative paths of copied files for readme (excluding readme itself)
	copiedRelPaths, err := context.listRelativeFilePaths(tempDir, "readme.txt")
	if err != nil {
		errMsg.WriteString(fmt.Sprintf("failed to walk temp directory %s: %v", tempDir, err))
	}

	// Create readme.txt with list of files and timestamp
	readmePath := filepath.Join(tempDir, "readme.txt")
	readmeContent := ""
	if len(copiedRelPaths) > 0 {
		readmeContent = fmt.Sprintf("SLT Log Export\nDate: %s\n\nIncluded files:\n", time.Now().Format("2006-01-02 15:04:05"))
		for _, rel := range copiedRelPaths {
			readmeContent += fmt.Sprintf("- %s\n", rel)
		}
	} else {
		readmeContent = fmt.Sprintf("SLT Log Export\nDate: %s\n\nNo log files were found.\n", time.Now().Format("2006-01-02 15:04:05"))
	}
	if err := writeFileFunc(readmePath, []byte(readmeContent), 0644); err != nil {
		errMsg.WriteString(fmt.Sprintf("failed to create readme.txt: %v", err))
	}

	// Write out an error file is there were any errors
	if errMsg.Len() > 0 {
		errorPath := filepath.Join(dir, "slt_logs_error.txt")
		if err := writeFileFunc(errorPath, []byte(errMsg.String()), 0644); err != nil {
			logger.LogError("There were errors writing out the error log file! %v\n%s", err, errMsg.String())
		}
	}

	// Find available zip filename
	zipPath := ""
	if overwrite {
		zipPath := filepath.Join(dir, zipFileName)
		if !context.system.OSIsNotExist(zipPath) {
			if err := context.system.OSRemove(zipPath); err != nil {
				return "", fmt.Errorf("failed to remove existing zip file %s: %v", zipPath, err)
			}
		}
	}
	zipPath = context.getAvailableZipPath(dir)

	// Create zip file
	if err := context.createZipFromDir(tempDir, zipPath); err != nil {
		return "", fmt.Errorf("failed to create zip file: %v", err)
	}

	// Clean up temp directory
	if err := os.RemoveAll(tempDir); err != nil {
		logger.LogError("failed to remove temp directory %s: %v", tempDir, err)
	}

	return zipPath, copyLogFilesErr
}

func (context *Core) copyLogFiles(logSources []logExportSource, tempDir string) error {
	sb := strings.Builder{}
	for _, src := range logSources {
		if src.isGlobalLogDir {
			// Copy the entire log directory
			if msg := context.copyEntireLogDirectory(src, tempDir); msg != "" {
				sb.WriteString(msg)
			}
		} else {
			// Only copy the *.log files in this folder
			if msg := context.copyRestrictedLogFiles(src, tempDir); msg != "" {
				sb.WriteString(msg)
			}
		}
	}
	if sb.Len() > 0 {
		return fmt.Errorf("%s", sb.String())
	}
	return nil
}

// relPathDepth returns the number of non-empty path segments in rel (e.g. "a/b/c" -> 3). "." -> 0.
func relPathDepth(rel string) int {
	if rel == "" || rel == "." {
		return 0
	}
	rel = filepath.Clean(rel)
	n := 0
	for _, p := range strings.Split(rel, string(filepath.Separator)) {
		if p != "" && p != "." {
			n++
		}
	}
	return n
}

// copyEntireLogDirectory copies the full tree under src.path into tempDir, preserving paths relative to src.path
// (e.g. ~/.silabs/logs/slt/a.log -> tempDir/slt/a.log). The logical name on the logExportSource is ignored.
func (context *Core) copyEntireLogDirectory(src logExportSource, tempDir string) string {
	sb := strings.Builder{}
	root := src.path
	if context.system.OSIsNotExist(root) {
		// It's definitely weird if this doesn't exist but shouldn't explode.
		return ""
	}
	info, err := osStatFunc(root)
	if err != nil {
		sb.WriteString(fmt.Sprintf("failed to stat %s: %v\n", root, err))
		return sb.String()
	}
	if !info.IsDir() {
		sb.WriteString(fmt.Sprintf("global log path exists but is not a directory: %s\n", root))
		return sb.String()
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		depth := relPathDepth(rel)
		if d.IsDir() {
			if depth >= maxEntireLogDirectoryDepth {
				return fs.SkipDir
			}
			return nil
		}
		if depth > maxEntireLogDirectoryDepth {
			return nil
		}
		destPath := filepath.Join(tempDir, rel)
		if err := context.copyFile(path, destPath); err != nil {
			sb.WriteString(fmt.Sprintf("failed to copy %s: %v\n", path, err))
		}
		return nil
	})
	if err != nil {
		sb.WriteString(fmt.Sprintf("failed to walk global log dir %s: %v\n", root, err))
	}
	return sb.String()
}

func (context *Core) copyRestrictedLogFiles(src logExportSource, tempDir string) string {
	sb := strings.Builder{}
	logFile := src.path
	if context.system.OSIsNotExist(logFile) {
		// This is OK if there's no file/folder
		return ""
	}
	destDir := filepath.Join(tempDir, src.name)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		sb.WriteString(fmt.Sprintf("failed to create export subdir %s: %v\n", destDir, err))
		return sb.String()
	}
	info, err := osStatFunc(logFile)
	if err != nil {
		sb.WriteString(fmt.Sprintf("failed to get file info for %s: %v\n", logFile, err))
		return sb.String()
	}
	if info.IsDir() {
		logPattern := filepath.Join(logFile, "*.log")
		matches, err := filepathGlobFunc(logPattern)
		if err != nil {
			sb.WriteString(fmt.Sprintf("failed to glob log files in %s: %v\n", logFile, err))
			return sb.String()
		}
		for _, match := range matches {
			if err := context.copyFile(match, filepath.Join(destDir, filepath.Base(match))); err != nil {
				sb.WriteString(fmt.Sprintf("failed to copy %s: %v\n", match, err))
			}
		}
	} else {
		if err := context.copyFile(logFile, filepath.Join(destDir, filepath.Base(logFile))); err != nil {
			sb.WriteString(fmt.Sprintf("failed to copy %s: %v\n", logFile, err))
		}
	}
	return sb.String()
}

func (context *Core) listRelativeFilePaths(root, skipBase string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(path) == skipBase {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out, err
}

func (context *Core) copyFile(srcPath, destPath string) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %v", err)
	}
	defer srcFile.Close()

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("failed to create destination parent dirs: %v", err)
	}
	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %v", err)
	}
	defer destFile.Close()

	if _, err := ioCopyFunc(destFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file contents: %v", err)
	}
	return nil
}

func (context *Core) getAvailableZipPath(dir string) string {
	zipPath := filepath.Join(dir, baseName+".zip")

	// Check if base name exists
	if context.system.OSIsNotExist(zipPath) {
		return zipPath
	}

	// Find next available number
	for i := 1; i <= 99; i++ {
		zipPath = filepath.Join(dir, fmt.Sprintf("%s_%02d.zip", baseName, i))
		if context.system.OSIsNotExist(zipPath) {
			return zipPath
		}
	}

	// Fallback with timestamp if all numbered versions exist
	return filepath.Join(dir, fmt.Sprintf("%s_%s.zip", baseName, time.Now().Format("20060102_150405")))
}

func (context *Core) createZipFromDir(srcDir, zipPath string) error {
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %v", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("failed to read source directory: %v", err)
	}

	for _, entry := range entries {
		rootPath := filepath.Join(srcDir, entry.Name())
		if entry.IsDir() {
			err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(srcDir, path)
				if err != nil {
					return err
				}
				return context.addFileToZip(zipWriter, path, filepath.ToSlash(rel))
			})
			if err != nil {
				return fmt.Errorf("failed to add directory %s to zip: %v", entry.Name(), err)
			}
			continue
		}

		if err := context.addFileToZip(zipWriter, rootPath, entry.Name()); err != nil {
			return fmt.Errorf("failed to add %s to zip: %v", entry.Name(), err)
		}
	}

	return nil
}

func (context *Core) addFileToZip(zipWriter *zip.Writer, filePath, fileName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("addFileToZip: failed to open file %s: %v", filePath, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("addFileToZip: failed to get file info for %s: %v", filePath, err)
	}

	header, err := zipFileInfoHeaderFunc(info)
	if err != nil {
		return fmt.Errorf("addFileToZip: failed to create file info header for %s: %v", filePath, err)
	}
	header.Name = fileName
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("addFileToZip: failed to create writer for %s: %v", filePath, err)
	}

	_, err = ioCopyFunc(writer, file)
	if err != nil {
		return fmt.Errorf("addFileToZip: failed to copy file contents to zip: %v", err)
	}
	return nil
}
