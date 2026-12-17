/*******************************************************************************
 * @file
 * @brief Retrieval of Conan package metadata into a requested output file.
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

// Package cmd provides commands for interacting with Conan, including downloading package metadata.
// Conan commands examples:
//
//	conan slt download-metadata --metadata-path "demos/brd2601b/ml_blink.s37" --package-file pkglist.json -vquiet
//	conan list aiml/2.1.1@silabs -r="*" --format json -vquiet
//	conan cache path meta_data_test/1.0.0@metadata --folder metadata

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// args - Required - Input
var (
	downloadRef                        string
	downloadReleaseStream              string
	downloadMetadataFilename           string
	downloadRemoteFiles                []string
	downloadShowProgress               bool
	downloadCheckUpdates               bool
	conanDownloadStdErr                strings.Builder
	executeConanCmdWithProgressFn      = ExecuteConanCmdWithProgress
	downloadInitializeHomeDirFn        = InitializeConanHomeDir
	checkAndRestoreRemotesFromBackupFn = checkAndRestoreRemotesFromBackup
	mergeRemotesJsonFn                 = mergeRemotesJson
	restoreRemotesJsonFileContentFn    = restoreRemotesJsonFileContent
)

func init() {
	rootCmd.AddCommand(downloadMetadataCmd)

	// Required - Input
	downloadMetadataCmd.Flags().StringVar(&downloadRef, "ref", "", "Conan reference to a package which metadata to be downloaded, can be the full reference or a package name")
	downloadMetadataCmd.MarkFlagRequired("ref")
	downloadMetadataCmd.Flags().StringVar(&downloadReleaseStream, "release-stream", "", "Release stream of packages to target. Set as channel in package IDs provided in arguments --id or --ref when package IDs have no Channel defined.")
	downloadMetadataCmd.Flags().StringVar(&downloadMetadataFilename, "metadata", "", "remote metadata file name; e.g: demos/brd2601b/ml_blink.s37")
	downloadMetadataCmd.MarkFlagRequired("metadata")
	downloadMetadataCmd.Flags().StringArrayVar(&downloadRemoteFiles, "remote-files", nil, "Remote JSON file paths to temporarily merge before executing Conan.")
	downloadMetadataCmd.Flags().BoolVar(&downloadShowProgress, "show-progress", false, "Show progress during the download")
	downloadMetadataCmd.Flags().BoolVar(&downloadCheckUpdates, "check-updates", false, "Search every remote for the highest package version. Without it, the highest version on the first remote that hosts the package is used.")
}

// downloadMetadataCmd represents the download command
var downloadMetadataCmd = &cobra.Command{
	Use:   "download",
	Short: "Download package metadata to a file.",
	Long:  `Download package metadata to a file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== DOWNLOAD COMMAND ==========================")
		// Each ref is passed through as-is: `conan slt download-metadata`
		// resolves it (including any version range or missing revision) and
		// reports its own resolved <pkgId>/<version> as the result key.
		return executeDownloadCmd(splitRefPieces(downloadRef), downloadMetadataFilename, downloadRemoteFiles)
	},
}

// splitRefPieces splits a ';'-separated ref list the same way ParseConanRefs does.
func splitRefPieces(refsList string) []string {
	if strings.HasPrefix(refsList, "\"") && strings.HasSuffix(refsList, "\"") && len(refsList) >= 2 {
		refsList = refsList[1 : len(refsList)-1]
	}
	var pieces []string
	for _, piece := range strings.Split(refsList, ";") {
		piece = strings.TrimSpace(piece)
		if piece == "" {
			continue
		}
		pieces = append(pieces, piece)
	}
	return pieces
}

func printDownloadProgress(line string) {
	//we send progress only if downloadShowProgress flag is set
	if downloadShowProgress {
		output := fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, line)
		fmt.Fprint(os.Stdout, output)
	}
}

func executeDownloadCmd(refs []string, metadataFilename string, remoteFiles ...[]string) error {

	// Verbose trace of the invocation parameters (refs + metadata filename) for diagnostics.
	ConanLog("executeDownloadCmd for refs %s and metadataFileName %s\n", strings.Join(refs, ";"), metadataFilename)

	// Ensure the Conan home directory (cache/config) is prepared before running any Conan CLI commands.
	downloadInitializeHomeDirFn()

	if err := checkAndRestoreRemotesFromBackupFn(); err != nil {
		ReportExecuteCmdError(fmt.Errorf("failed to restore remotes from backup: %w", err), false)
		return nil
	}
	// merge remotes.json files before executing command
	ConanLog("Temporarily merge remotes.json files.\n")
	var mergeErr error
	if files := firstRemoteFilesArg(remoteFiles); len(files) > 0 {
		_, mergeErr = mergeRemotesJsonFromFiles(files)
	} else {
		_, mergeErr = mergeRemotesJsonFn()
	}
	if mergeErr != nil {
		ReportExecuteCmdError(
			fmt.Errorf("failed to merge files '%s' and '%s'. Reason: %v", USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, mergeErr),
			false)
		return nil
	}

	res, errCmd := doExecuteDownloadList(refs, metadataFilename)

	// Always restore the original remotes.json content after command execution.
	ConanLog("Restore remotes.json back to original content.\n")
	if err := restoreRemotesJsonFileContentFn(); err != nil {
		ReportExecuteCmdError(fmt.Errorf("failed to restore remotes.json.\nReason: %v", err), false)
		return nil
	}

	printDownloadProgress(PROGRESS_DONE)
	if errCmd == nil {
		fmt.Println(res)
	}

	return nil
}

// doExecuteDownloadList resolves and downloads every ref in a single call to
// `conan slt download-metadata`. The package-file passed to that command is a
// flat JSON array (no remote grouping): the subcommand searches every
// configured remote itself. The result it returns is already keyed by its
// own resolved Conan reference (recipe revision included), which this
// function strips down to SLT's "<pkgId>/<version>" convention via idVersion
// before handing it back.
func doExecuteDownloadList(refs []string, metadataFilename string) (string, error) {
	if len(refs) == 0 {
		err := errors.New("no package references supplied")
		ReportExecuteCmdError(err, false)
		return "", err
	}

	pkglist := make([]string, 0, len(refs))
	for _, ref := range refs {
		pkglist = append(pkglist, metadataListQuery(ref))
	}

	listFile, err := writeDownloadPkgList(pkglist)
	if err != nil {
		ReportExecuteCmdError(err, false)
		return "", err
	}
	defer os.Remove(listFile)

	printDownloadProgress(fmt.Sprintf("downloading metadata for %s...", strings.Join(refs, ", ")))
	cmdArgs := []string{
		"slt",
		"download-metadata",
		"--metadata-path",
		metadataFilename,
		"--package-file",
		listFile,
		"-vquiet",
	}
	if downloadCheckUpdates {
		cmdArgs = append(cmdArgs, "--check-updates")
	}
	output, err := doRunConanCmd(cmdArgs)
	if err != nil {
		ReportExecuteCmdError(err, false)
		return "", err
	}

	resolved, err := parseDownloadMetadataResult(output)
	if err != nil {
		ReportExecuteCmdError(err, false)
		return "", err
	}

	paths := make(map[string]string, len(resolved))
	for conanRef, dir := range resolved {
		paths[idVersion(conanRef)] = dir
	}

	encoded, err := json.Marshal(paths)
	if err != nil {
		ReportExecuteCmdError(err, false)
		return "", err
	}
	return string(encoded), nil
}

// parseDownloadMetadataResult extracts the JSON object `conan slt
// download-metadata` writes after the DEPS_CONTENT_BEGIN_DELIMITER, mirroring
// the delimiter-then-JSON parsing cachePath.go uses for `conan slt
// installedpkgspaths` (parseAllInstalledPkgsPathsContentFromOutput). When the
// delimiter is missing, it falls back to the first "{" in the output.
func parseDownloadMetadataResult(output string) (map[string]string, error) {
	jsonContent := output
	if idx := strings.Index(output, DEPS_CONTENT_BEGIN_DELIMITER); idx >= 0 {
		jsonContent = output[idx+len(DEPS_CONTENT_BEGIN_DELIMITER):]
	} else if jsonStart := strings.Index(output, "{"); jsonStart >= 0 {
		jsonContent = output[jsonStart:]
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		return nil, fmt.Errorf("failed to parse download-metadata result, JSON %s, error: %w", strings.TrimSpace(jsonContent), err)
	}
	return result, nil
}

// idVersion strips the user, channel, and recipe revision from a resolved
// Conan reference, returning "<name>/<version>" to match SLT's id
// convention. The version must come from the resolved reference (not the
// original input ref), since the input can be a range with no concrete
// version (e.g. "aiml2/~").
func idVersion(conanRef string) string {
	parsed := ParseConanRefs(conanRef)
	if len(parsed) == 0 || parsed[0].Name == "" {
		return conanRef
	}
	return parsed[0].Name + "/" + parsed[0].Version
}

// metadataListQuery builds the `conan list` pattern for a ref.
// Version ranges use the same conversion as install (VersionConversion via getPkgId).
// A caller-supplied recipe revision is kept. Otherwise the revision is omitted
// so conan list will not return revisions. We rely on the conan slt command
// to find the latest revision when downloading.
func metadataListQuery(ref string) string {
	parsed := ParseConanRefs(ref)
	if len(parsed) == 0 {
		return ref
	}
	ApplyReleaseStream(parsed, downloadReleaseStream)
	return parsed[0].getPkgId()
}

// writeDownloadPkgList writes pkglist.json under <CONAN_HOME>/temp.
// os.TempDir is avoided because it has failed with permission errors on macOS.
func writeDownloadPkgList(pkglist []string) (string, error) {
	data, err := json.Marshal(pkglist)
	if err != nil {
		return "", fmt.Errorf("failed to encode package list: %w", err)
	}
	conanHomeDir := GetConanHomeDir()
	if len(conanHomeDir) == 0 {
		return "", errors.New("failed to create package list file: conan home directory is not available")
	}
	tempDir := filepath.Join(conanHomeDir, "temp")
	if err := os.MkdirAll(tempDir, 0766); err != nil {
		return "", fmt.Errorf("failed to create package list directory: %w", err)
	}
	listFile, err := os.CreateTemp(tempDir, "sltPkgList*.json")
	if err != nil {
		return "", fmt.Errorf("failed to create package list file: %w", err)
	}
	if _, err := listFile.Write(data); err != nil {
		name := listFile.Name()
		listFile.Close()
		os.Remove(name)
		return "", fmt.Errorf("failed to write package list file: %w", err)
	}
	if err := listFile.Close(); err != nil {
		os.Remove(listFile.Name())
		return "", fmt.Errorf("failed to close package list file: %w", err)
	}
	ConanLog("pkglist.json file created: %s\n%s", listFile.Name(), string(data))
	return listFile.Name(), nil
}

func getError(err error, conanStdErr *strings.Builder) error {
	if err != nil {
		//add err to resulted string builder
		conanStdErr.WriteString(err.Error())
	}
	if conanStdErr.Len() > 0 {
		return fmt.Errorf("conan error: %s", conanStdErr.String())
	}
	return nil
}

func doRunConanCmd(args []string) (string, error) {
	ConanLog("Conan doRunConanCmd: %s", args)
	conanDownloadStdErr = strings.Builder{}
	//we are not taking reading conan stdout - no useful info to present to the user
	ret, err := executeConanCmdWithProgressFn(nil, &args, conanDownloadStdoutListener, conanDownloadStdErrListener)

	conanErr := getError(err, &conanDownloadStdErr)
	if conanErr != nil {
		return "", conanErr
	}
	ConanLog("%s, resulted JSON from Conan: %s", args[0], ret)

	return ret, nil
}

// listener func for Conan stderr
func conanDownloadStdErrListener(line string) bool {
	conanDownloadStdErr.WriteString(line)
	return false
}

// listener func for Conan stdout - just log the output
func conanDownloadStdoutListener(line string) bool {
	ConanLog(line)
	return false
}
