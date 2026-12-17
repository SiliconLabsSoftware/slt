/*******************************************************************************
 * @file
 * @brief Authentication of Conan remotes described by remote files.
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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// SLT_CONAN_AUTH_TOKEN_ENV_VAR is the environment variable that carries the
// password to use when authenticating against Conan remotes via this command.
// SLT passes the variable to the engine subprocess so the secret never appears
// on the command line.
const SLT_CONAN_AUTH_TOKEN_ENV_VAR string = "SLT_CONAN_AUTH_TOKEN"

// SLT_MANAGED_REMOTES_FILENAME is the sidecar JSON file (located in
// CONAN_HOME) that tracks the remote names this engine has logged in with on
// SLT's behalf. clearAuth.go consumes the same file.
const SLT_MANAGED_REMOTES_FILENAME string = "slt_managed_remotes.json"

// Validation/error messages
const REMOTE_LOGIN_MSG_MISSING_REMOTE_FILES_ERR string = "'remote login' cmd is missing required argument 'remote-files'"
const REMOTE_LOGIN_MSG_MISSING_USER_ERR string = "'remote login' cmd is missing required argument 'user': --user=<user>"
const REMOTE_LOGIN_MSG_MISSING_TOKEN_ERR string = "'remote login' cmd requires environment variable " + SLT_CONAN_AUTH_TOKEN_ENV_VAR + " to carry the auth token"

// remoteLoginCmd represents the [remote login] subcommand
var remoteLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate against Conan remotes from remote files.",
	Long: `Authenticate against Conan remotes described by engine-owned remote files.
The password is read from the environment variable ` + SLT_CONAN_AUTH_TOKEN_ENV_VAR + `.
Logged-in remote names are recorded in <CONAN_HOME>/` + SLT_MANAGED_REMOTES_FILENAME + ` so the
companion 'remote clear-auth' command can later log them out.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE LOGIN COMMAND ==========================")
		// Auth-only flow: do not require InitializeConanHomeDir(), which depends
		// on engine-bundled config ZIP artifacts being present.
		isInitialize := false
		isSuppressOutput := false
		return ExecuteRemoteLoginCmd(remoteLoginRemoteFilesArg, remoteLoginUserArg, isInitialize, isSuppressOutput)
	},
}

// args - required - input
var remoteLoginRemoteFilesArg []string
var remoteLoginUserArg string

// UNIT TEST - global vars to capture/inject data during test execution.
// Following the pattern used by remoteAdd.go: when the value is non-empty
// before the call, it gets overwritten with the runtime value, allowing
// assertions to read it back.
var TestRemoteLogin_CmdArgs string
var TestRemoteLogin_BuildArgsError string
var TestRemoteLogin_CmdOutputError string
var TestRemoteLogin_LoggedInRemotes string
var TestRemoteLogin_ManagedSidecarPath string

func init() {
	remoteLoginCmd.Flags().StringArrayVar(&remoteLoginRemoteFilesArg, "remote-files", nil,
		"Remote JSON file paths containing Conan remotes to authenticate against.")
	remoteLoginCmd.Flags().StringVar(&remoteLoginUserArg, "user", "",
		"User to authenticate as. Password is read from "+SLT_CONAN_AUTH_TOKEN_ENV_VAR+".")
	remoteLoginCmd.MarkFlagRequired("remote-files")
	remoteLoginCmd.MarkFlagRequired("user")
}

/*
ExecuteRemoteLoginCmd authenticates the engine against Conan remotes described
by the supplied remote files.

Steps:
 1. Validate inputs and read the auth token from SLT_CONAN_AUTH_TOKEN.
 2. Load and merge remote files, then skip any remote already recorded in the
    sidecar with the current token fingerprint.
 3. Temporarily merge remaining SLT-managed remotes into remotes.json, invoke
    `conan remote login <name> <user> -p <password>`, then restore remotes.json.
 4. Persist the successful {name, url, tokenFingerprint} entries into the
    sidecar so repeated auth calls are cheap and clear-auth can undo them later.

Failures during a per-remote login are surfaced as the function's error;
remotes that succeeded before the failure are still recorded in the sidecar
so they can be cleaned up later.
*/
func ExecuteRemoteLoginCmd(remoteFiles []string, user string, isInitialize bool, isSuppressOutput bool) error {
	ConanLog("Begin executing 'remote login' command. remoteFiles=%d user=%q\n", len(remoteFiles), user)

	if len(remoteFiles) == 0 {
		return errors.New(REMOTE_LOGIN_MSG_MISSING_REMOTE_FILES_ERR)
	}
	if strings.TrimSpace(user) == "" {
		return errors.New(REMOTE_LOGIN_MSG_MISSING_USER_ERR)
	}

	password, ok := os.LookupEnv(SLT_CONAN_AUTH_TOKEN_ENV_VAR)
	if !ok || password == "" {
		return errors.New(REMOTE_LOGIN_MSG_MISSING_TOKEN_ERR)
	}
	// Drop the secret from this process's environment as soon as we've read
	// it so child processes we spawn (and any later code that walks
	// os.Environ()) don't see it. Conan receives the password via stdin /
	// argv on a per-call basis below.
	_ = os.Unsetenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR)

	if isInitialize {
		InitializeConanHomeDir()
	}

	sltRemotes, err := loadAndMergeRemoteFiles(remoteFiles)
	if err != nil {
		return fmt.Errorf("failed to read remote files for login: %w", err)
	}
	if sltRemotes == nil || len(*sltRemotes) == 0 {
		return nil
	}

	tokenFingerprint := fingerprintToken(password)
	managed, err := readManagedRemotes()
	if err != nil {
		return fmt.Errorf("failed to read managed remotes sidecar: %w", err)
	}
	remotesToLogin := make(ConanRemoteJson, 0, len(*sltRemotes))
	for _, remote := range *sltRemotes {
		if managedRemoteMatches(managed, remote.Name, remote.Url, tokenFingerprint) {
			ConanLog("remote login: skipping already authenticated remote name=%s url=%s\n", remote.Name, remote.Url)
			continue
		}
		remotesToLogin = append(remotesToLogin, remote)
	}
	if len(remotesToLogin) == 0 {
		ConanLog("remote login: all %d remote(s) already authenticated for current token\n", len(*sltRemotes))
		return nil
	}

	mergedJson, mergeErr := mergeRemotesJsonWithSltRemotes(&remotesToLogin)
	if mergeErr != nil {
		return fmt.Errorf("failed to merge remotes for login: %w", mergeErr)
	}
	defer func() {
		if err := restoreRemotesJsonFileContent(); err != nil {
			ConanLogError("remote login: failed to restore remotes.json: %v\n", err)
		}
	}()
	ConanLog("remote login: merged remotes content:\n%s\n", mergedJson)

	loggedIn := make([]RemoteLoginEntry, 0, len(remotesToLogin))
	var firstErr error
	for _, remote := range remotesToLogin {
		if err := runConanRemoteLogin(remote.Name, user, password); err != nil {
			ConanLogError("remote login failed for %s (%s): %v\n", remote.Name, remote.Url, err)
			if firstErr == nil {
				firstErr = fmt.Errorf("remote login failed for %s: %w", remote.Name, err)
			}
			continue
		}
		loggedIn = append(loggedIn, RemoteLoginEntry{Name: remote.Name, URL: remote.Url, TokenFingerprint: tokenFingerprint})
		ConanLog("remote login: succeeded for name=%s url=%s\n", remote.Name, remote.Url)
	}

	// Persist managed remotes (additive) regardless of partial failures so
	// clear-auth can clean up what did succeed.
	if len(loggedIn) > 0 {
		sidecarPath, mergeErr := mergeManagedRemotes(loggedIn)
		if len(TestRemoteLogin_ManagedSidecarPath) > 0 {
			TestRemoteLogin_ManagedSidecarPath = sidecarPath
		}
		if mergeErr != nil {
			ConanLogError("remote login: failed to update managed-remotes sidecar %s: %v\n", sidecarPath, mergeErr)
			if firstErr == nil {
				firstErr = mergeErr
			}
		}
	}

	if len(TestRemoteLogin_LoggedInRemotes) > 0 {
		TestRemoteLogin_LoggedInRemotes = strings.Join(remoteNamesFromEntries(loggedIn), ",")
	}

	if !isSuppressOutput && len(loggedIn) > 0 {
		fmt.Printf("Authenticated %d Conan remote(s): %s\n", len(loggedIn), strings.Join(remoteNamesFromEntries(loggedIn), ", "))
	}
	return firstErr
}

// runConanRemoteLogin invokes `conan remote login <name> <user> -p <password>`
// via the standard ExecuteConanCmdWithProgress path. The password is passed
// via argv to conan (which is unavoidable for `conan remote login -p`); we
// rely on the calling SLT process having dropped the secret from its own
// environment via the SLT_CONAN_AUTH_TOKEN unset above so it is not exposed
// to other children.
func runConanRemoteLogin(remoteName, user, password string) error {
	args := []string{"remote", "login", remoteName, user, "-p", password}
	if len(TestRemoteLogin_CmdArgs) > 0 {
		// Mask the password in the captured args to avoid leaking secrets in
		// test logs; tests compare structure only.
		masked := append([]string{}, args...)
		for i, a := range masked {
			if a == password {
				masked[i] = "***"
			}
		}
		TestRemoteLogin_CmdArgs = strings.Join(masked, " ")
	}
	out, err := ExecuteConanCmdWithProgress(nil, &args, nil, nil)
	if err != nil {
		if len(TestRemoteLogin_CmdOutputError) > 0 {
			TestRemoteLogin_CmdOutputError = err.Error()
		}
		return fmt.Errorf("conan remote login failed: %w; output: %s", err, out)
	}
	if strings.Contains(strings.ToLower(out), strings.ToLower(ERROR_KEYWORD)) {
		extracted := GetErrorFromOutput(out)
		if extracted != nil {
			return extracted
		}
	}
	return nil
}

// =================== MANAGED-REMOTES SIDECAR ===================

// SltManagedRemotesData represents the on-disk shape of the sidecar that
// tracks remotes SLT has authenticated with. Persisted in CONAN_HOME so it
// shares the lifecycle of credentials.json.
type SltManagedRemotesData struct {
	Remotes []RemoteLoginEntry `json:"remotes"`
}

type RemoteLoginEntry struct {
	Name             string `json:"name"`
	URL              string `json:"url"`
	TokenFingerprint string `json:"tokenFingerprint,omitempty"`
}

// getManagedRemotesPath returns the absolute path to the managed-remotes
// sidecar within CONAN_HOME. Empty string when CONAN_HOME cannot be resolved.
func getManagedRemotesPath() string {
	dir := GetConanHomeDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME)
}

// readManagedRemotes loads the sidecar. Returns an empty struct when the file
// does not exist; only IO/JSON failures bubble up as errors.
func readManagedRemotes() (*SltManagedRemotesData, error) {
	path := getManagedRemotesPath()
	if path == "" {
		return &SltManagedRemotesData{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &SltManagedRemotesData{}, nil
		}
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}
	out := &SltManagedRemotesData{}
	if len(data) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}
	return out, nil
}

// writeManagedRemotes overwrites the sidecar with the supplied data. Mode
// 0600 mirrors auth.json's permissions: the file does not store secrets but
// it does name the remotes that hold cached credentials.
func writeManagedRemotes(data *SltManagedRemotesData) error {
	path := getManagedRemotesPath()
	if path == "" {
		return errors.New("cannot resolve CONAN_HOME for managed-remotes sidecar")
	}
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal managed remotes: %w", err)
	}
	if err := os.WriteFile(path, bytes, 0600); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	return nil
}

// removeManagedRemotes deletes the sidecar. Missing file is not an error.
func removeManagedRemotes() error {
	path := getManagedRemotesPath()
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove %s: %w", path, err)
	}
	return nil
}

var removeManagedRemotesFn = removeManagedRemotes

// mergeManagedRemotes adds remotes to the sidecar (deduped), creating the file
// if needed. Returns the sidecar path for diagnostics regardless of outcome.
func mergeManagedRemotes(remotes []RemoteLoginEntry) (string, error) {
	sidecarPath := getManagedRemotesPath()
	current, err := readManagedRemotes()
	if err != nil {
		return sidecarPath, err
	}
	for _, r := range remotes {
		key := managedRemoteKey(r.Name, r.URL)
		found := false
		for i := range current.Remotes {
			if managedRemoteKey(current.Remotes[i].Name, current.Remotes[i].URL) == key {
				current.Remotes[i] = r
				found = true
				break
			}
		}
		if !found {
			current.Remotes = append(current.Remotes, r)
		}
	}
	return sidecarPath, writeManagedRemotes(current)
}

func managedRemoteMatches(data *SltManagedRemotesData, name string, rawURL string, tokenFingerprint string) bool {
	if data == nil || tokenFingerprint == "" {
		return false
	}
	key := managedRemoteKey(name, rawURL)
	for _, remote := range data.Remotes {
		if managedRemoteKey(remote.Name, remote.URL) == key && remote.TokenFingerprint == tokenFingerprint {
			return true
		}
	}
	return false
}

func managedRemoteKey(name string, rawURL string) string {
	return name + "\x00" + normalizeRemoteURL(rawURL)
}

func fingerprintToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func remoteNamesFromEntries(entries []RemoteLoginEntry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Name)
	}
	return out
}
