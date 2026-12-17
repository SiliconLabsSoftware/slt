/*******************************************************************************
 * @file
 * @brief Logout and cleanup of SLT-managed Conan remote credentials.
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
	"strings"

	"github.com/spf13/cobra"
)

// remoteClearAuthCmd represents the [remote clear-auth] subcommand.
//
// It is the inverse of [remote login]: for every name recorded in the
// slt-managed remotes sidecar (see SLT_MANAGED_REMOTES_FILENAME), it invokes
// `conan remote logout <name>` to drop the cached credential from
// CONAN_HOME/credentials.json. The sidecar is then deleted so a subsequent
// `slt install` starts from a clean slate. Names whose logout fails are
// reported but do not block clearing the rest.
var remoteClearAuthCmd = &cobra.Command{
	Use:   "clear-auth",
	Short: "Log out from all remotes that SLT has authenticated with.",
	Long: `Iterate the slt-managed remotes sidecar and run 'conan remote logout' for each
remote name. The sidecar is deleted on completion. Used by SLT during 'slt
auth logout' and at the end of an ephemeral session.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE CLEAR-AUTH COMMAND ==========================")
		// Auth-only flow: do not require InitializeConanHomeDir(), which depends
		// on engine-bundled config ZIP artifacts being present.
		isInitialize := false
		isSuppressOutput := false
		return ExecuteRemoteClearAuthCmd(isInitialize, isSuppressOutput, remoteClearAuthRemoteFilesArg)
	},
}

var remoteClearAuthRemoteFilesArg []string

// UNIT TEST - global vars to capture data during test execution.
var TestRemoteClearAuth_LoggedOutRemotes string
var TestRemoteClearAuth_FirstError string
var TestRemoteClearAuth_SidecarPath string

func init() {
	remoteClearAuthCmd.Flags().StringArrayVar(&remoteClearAuthRemoteFilesArg, "remote-files", nil,
		"Remote JSON file paths containing Conan remotes to make available during logout.")
}

/*
ExecuteRemoteClearAuthCmd loads the slt-managed remotes sidecar and logs out
of every remote it lists. Best-effort: per-remote logout failures are logged
and surfaced as the function's first error but do not stop the iteration.

The sidecar is deleted on completion so SLT can rely on its absence to mean
"no slt-managed credentials cached". Deleting the sidecar even on partial
failure is intentional: the next `remote login` call will re-populate it,
and we don't want a stale sidecar to cause clear-auth to keep trying remotes
the user already removed.
*/
func ExecuteRemoteClearAuthCmd(isInitialize bool, isSuppressOutput bool, remoteFilesArg ...[]string) error {
	if isInitialize {
		InitializeConanHomeDir()
	}

	sidecarPath := getManagedRemotesPath()
	if len(TestRemoteClearAuth_SidecarPath) > 0 {
		TestRemoteClearAuth_SidecarPath = sidecarPath
	}

	managed, err := readManagedRemotes()
	if err != nil {
		return fmt.Errorf("failed to read managed remotes sidecar: %w", err)
	}
	remoteFiles := firstRemoteFilesArg(remoteFilesArg)
	currentRemotes, err := loadAndMergeRemoteFiles(remoteFiles)
	if err != nil {
		return fmt.Errorf("failed to read remote files for clear-auth: %w", err)
	}
	logoutRemotes, err := mergeManagedAndCurrentRemotes(managed, currentRemotes)
	if err != nil {
		return err
	}

	if len(logoutRemotes) == 0 {
		ConanLog("remote clear-auth: no managed remotes; nothing to do\n")
		// Still try to remove the sidecar in case it exists but was empty.
		if rmErr := removeManagedRemotesFn(); rmErr != nil {
			ConanLogError("remote clear-auth: failed to remove empty sidecar: %v\n", rmErr)
		}
		return nil
	}

	logoutConanRemotes := conanRemotesFromLoginEntries(logoutRemotes)
	mergedJson, mergeErr := mergeRemotesJsonWithSltRemotes(&logoutConanRemotes)
	if mergeErr != nil {
		return fmt.Errorf("failed to merge remotes for clear-auth: %w", mergeErr)
	}
	defer func() {
		if err := restoreRemotesJsonFileContent(); err != nil {
			ConanLogError("remote clear-auth: failed to restore remotes.json: %v\n", err)
		}
	}()
	ConanLog("remote clear-auth: merged remotes content:\n%s\n", mergedJson)

	loggedOut := make([]string, 0, len(logoutRemotes))
	var firstErr error
	for _, remote := range logoutRemotes {
		if err := runConanRemoteLogout(remote.Name); err != nil {
			ConanLogError("remote clear-auth: logout failed for %s: %v\n", remote.Name, err)
			if firstErr == nil {
				firstErr = fmt.Errorf("logout failed for %s: %w", remote.Name, err)
			}
			continue
		}
		loggedOut = append(loggedOut, remote.Name)
		ConanLog("remote clear-auth: logged out %s\n", remote.Name)
	}

	// Always remove the sidecar after attempting logout (see func comment).
	if rmErr := removeManagedRemotesFn(); rmErr != nil {
		ConanLogError("remote clear-auth: failed to remove sidecar %s: %v\n", sidecarPath, rmErr)
		if firstErr == nil {
			firstErr = rmErr
		}
	}

	if len(TestRemoteClearAuth_LoggedOutRemotes) > 0 {
		TestRemoteClearAuth_LoggedOutRemotes = strings.Join(loggedOut, ",")
	}
	if firstErr != nil && len(TestRemoteClearAuth_FirstError) > 0 {
		TestRemoteClearAuth_FirstError = firstErr.Error()
	}

	if !isSuppressOutput {
		fmt.Printf("Cleared Conan auth for %d remote(s): %s\n", len(loggedOut), strings.Join(loggedOut, ", "))
	}
	return firstErr
}

func mergeManagedAndCurrentRemotes(managed *SltManagedRemotesData, current *ConanRemoteJson) ([]RemoteLoginEntry, error) {
	out := make([]RemoteLoginEntry, 0)
	seenURLs := map[string]struct{}{}
	namesToURL := map[string]string{}
	add := func(name, rawURL string) error {
		if name == "" {
			return nil
		}
		normalizedURL := normalizeRemoteURL(rawURL)
		if previousURL, ok := namesToURL[name]; ok && previousURL != normalizedURL {
			return fmt.Errorf("remote name %q maps to multiple URLs during clear-auth: %s and %s", name, previousURL, normalizedURL)
		}
		namesToURL[name] = normalizedURL
		if normalizedURL != "" {
			if _, ok := seenURLs[normalizedURL]; ok {
				return nil
			}
			seenURLs[normalizedURL] = struct{}{}
		}
		out = append(out, RemoteLoginEntry{Name: name, URL: rawURL})
		return nil
	}
	if managed != nil {
		for _, remote := range managed.Remotes {
			if err := add(remote.Name, remote.URL); err != nil {
				return nil, err
			}
		}
	}
	if current != nil {
		for _, remote := range *current {
			if err := add(remote.Name, remote.Url); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func conanRemotesFromLoginEntries(entries []RemoteLoginEntry) ConanRemoteJson {
	out := make(ConanRemoteJson, 0, len(entries))
	for _, entry := range entries {
		out = append(out, struct {
			Name      string `json:"name"`
			Url       string `json:"url"`
			VerifySsl bool   `json:"verify_ssl"`
			Enabled   *bool  `json:"enabled,omitempty"`
			Disabled  *bool  `json:"disabled,omitempty"`
		}{
			Name:      entry.Name,
			Url:       entry.URL,
			VerifySsl: true,
		})
	}
	return out
}

// runConanRemoteLogout invokes `conan remote logout <name>`. Conan tolerates
// running logout against a name with no cached credential (it's a no-op), so
// callers don't need to filter the input list further.
func runConanRemoteLogout(remoteName string) error {
	args := []string{"remote", "logout", remoteName}
	out, err := ExecuteConanCmdWithProgress(nil, &args, nil, nil)
	if err != nil {
		return fmt.Errorf("conan remote logout failed: %w; output: %s", err, out)
	}
	if errFromOut := GetErrorFromOutput(out); errFromOut != nil {
		return errFromOut
	}
	return nil
}
