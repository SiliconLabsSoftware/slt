/*******************************************************************************
 * @file
 * @brief SLT login, logout, token export, and authentication status commands.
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
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"slt/slt_core/auth"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// sltSecureTokenEnv is the env var checked when --token-file is not provided.
// Its value is the raw refresh token string (not a path).
const sltSecureTokenEnv = "SLT_SECURE_TOKEN"

var (
	argNoOpenBrowser      bool
	authLoginExportToken  bool
	authLoginExportOutput string
	authLoginExportForce  bool
)

// fetchRestrictedManifestRemotes is called after successful login; tests may replace it.
var fetchRestrictedManifestRemotes = auth.FetchAndSaveUserContentAccess

// loadEphemeralFromRefreshToken is indirected for tests; production delegates to
// the core auth package via authAPI.
var loadEphemeralFromRefreshToken = func(token string) error {
	return authAPI.LoadEphemeralFromRefreshToken(token)
}

// tokenFileReader reads the refresh token from --token-file; indirected for tests.
var tokenFileReader = os.ReadFile

// ephemeralTokenEnv lets tests override the SLT_SECURE_TOKEN env var lookup
// without polluting the real environment.
var ephemeralTokenEnv = func() string { return os.Getenv(sltSecureTokenEnv) }

var authCmd = &cobra.Command{
	Use:     "auth",
	Short:   "Authentication commands",
	Long:    `Manage authentication for SLT. Login, logout, and check authentication status.`,
	GroupID: "package",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to SLT",
	Long: `Login to SLT using device code flow. You will be prompted to visit a URL
and enter a code.

CI/CD: pass --export-token to run the login purely for the purpose of capturing
a refresh token (printed to stdout, or written to -o <path>) that can later be
supplied to build machines via --token-file or $` + sltSecureTokenEnv + `.
Export-token mode does not touch your local session and does not persist
anything.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := login(cmd); err != nil {
			if argJsonOutput {
				writeJSONError(cmd.ErrOrStderr(), err)
			} else {
				red := color.New(color.FgRed, color.Bold)
				red.Fprint(cmd.ErrOrStderr(), "\nError:\n")
				red.Fprint(cmd.ErrOrStderr(), err.Error()+"\n")
			}
			exitFn(1)
		}
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout from SLT",
	Long:  `Logout from SLT by removing stored authentication tokens.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := logout(cmd); err != nil {
			if argJsonOutput {
				writeJSONError(cmd.ErrOrStderr(), err)
			} else {
				red := color.New(color.FgRed, color.Bold)
				red.Fprint(cmd.ErrOrStderr(), "\nError:\n")
				red.Fprint(cmd.ErrOrStderr(), err.Error()+"\n")
			}
			exitFn(1)
		}
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check authentication status",
	Long:  `Check if you are currently authenticated and display user information.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := status(cmd); err != nil {
			if argJsonOutput {
				writeJSONError(cmd.ErrOrStderr(), err)
			} else {
				red := color.New(color.FgRed, color.Bold)
				red.Fprint(cmd.ErrOrStderr(), "\nError:\n")
				red.Fprint(cmd.ErrOrStderr(), err.Error()+"\n")
			}
			exitFn(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authStatusCmd)

	authLoginCmd.Flags().BoolVar(&argNoOpenBrowser, "no-open-browser", false, "Do not automatically open the verification URL in the default browser")
	authLoginCmd.Flags().BoolVar(&authLoginExportToken, "export-token", false,
		"Run a device-code login for the sole purpose of capturing a refresh token for CI/CD. Does not modify local session.")
	authLoginCmd.Flags().StringVarP(&authLoginExportOutput, "output", "o", "",
		"With --export-token, write the refresh token to this file (mode 0600) instead of stdout")
	authLoginCmd.Flags().BoolVar(&authLoginExportForce, "force", false,
		"With --export-token, skip the interactive security confirmation and overwrite --output if it exists")
}

// bootstrapEphemeralAuth is the PersistentPreRunE hook on rootCmd. When
// --token-file or $SLT_SECURE_TOKEN is set, it exchanges the contained refresh
// token for an access token and installs an in-memory session for the process.
// No data is written to disk.
//
// Precedence:
//
//	--token-file wins over $SLT_SECURE_TOKEN.
//
// When neither is set, this is a no-op.
func bootstrapEphemeralAuth(cmd *cobra.Command) error {
	var token string
	var source string
	if argTokenFile != "" {
		data, err := tokenFileReader(argTokenFile)
		if err != nil {
			return fmt.Errorf("failed to read --token-file %q: %w", argTokenFile, err)
		}
		token = strings.TrimSpace(string(data))
		if token == "" {
			return fmt.Errorf("--token-file %q is empty", argTokenFile)
		}
		source = "--token-file"
	} else if v := strings.TrimSpace(ephemeralTokenEnv()); v != "" {
		token = v
		source = "$" + sltSecureTokenEnv
	} else {
		return nil
	}

	if err := loadEphemeralFromRefreshToken(token); err != nil {
		return fmt.Errorf("failed to load ephemeral session from %s: %w", source, err)
	}
	return nil
}

func login(cmd *cobra.Command) error {
	if authLoginExportToken {
		return loginExportToken(cmd)
	}

	if auth.HasEphemeralSession() {
		return fmt.Errorf("cannot run interactive login while --token-file / $" + sltSecureTokenEnv + " is active")
	}

	// Get device code first to output JSON instructions if needed
	deviceCodeResp, err := authAPI.FetchDeviceCode()
	if err != nil {
		return fmt.Errorf("failed to fetch device code: %w", err)
	}

	// Get verification URL with user code
	verificationURL := authAPI.GetVerificationURLWithUserCode(deviceCodeResp.VerificationUri, deviceCodeResp.UserCode)

	// Auto-open browser unless disabled
	if !argNoOpenBrowser {
		if err := openBrowser(verificationURL); err != nil {
			// Don't fail the login if browser opening fails, just log it
			if !argJsonOutput {
				yellow := color.New(color.FgYellow)
				yellow.Fprintf(cmd.OutOrStdout(), "Warning: Could not open browser automatically: %v\n", err)
				yellow.Fprint(cmd.OutOrStdout(), "Please open the verification URL manually.\n")
			}
		} else if !argJsonOutput {
			fmt.Fprintf(cmd.OutOrStdout(), "Opening verification URL in your default browser...\n")
		}
	}

	// Output JSON instructions if --json is passed (before polling starts)
	if argJsonOutput {
		instructions := map[string]interface{}{
			"status":           "instructions",
			"verification_uri": verificationURL,
			"user_code":        deviceCodeResp.UserCode,
			"message":          "Visit the verification URI and enter the user code to complete authentication",
		}
		jsonOutput, _ := json.Marshal(instructions)
		fmt.Fprintf(cmd.OutOrStdout(), "%s\n", string(jsonOutput))
	}

	// Status callback to print messages to user (only for non-JSON mode)
	callback := func(message string) {
		if !argJsonOutput {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\n", message)
		}
	}

	if !argJsonOutput {
		fmt.Fprintf(cmd.OutOrStdout(), "Starting login process...\n")
	}

	// CompleteDeviceCodeLogin returns token + userinfo without persisting,
	// letting the CLI sequence save / remotes-fetch with user-facing output.
	result, err := authAPI.CompleteDeviceCodeLogin(deviceCodeResp, callback)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if err := authAPI.SaveAuth(result.Token, result.UserInfo); err != nil {
		return fmt.Errorf("failed to save auth data: %w", err)
	}

	// TODO: re-enable post-login auth.IsValidUser / auth.IsValidated checks.

	if !argJsonOutput {
		fmt.Fprintf(cmd.OutOrStdout(), "Fetching restricted manifest remotes...\n")
	}
	if err := fetchRestrictedManifestRemotes(); err != nil {
		if !argJsonOutput {
			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Warning: failed to fetch restricted manifest remotes: %v\n",
				err,
			)
		}
	}

	// Output JSON success message if --json is passed
	if argJsonOutput {
		success := map[string]interface{}{
			"status":  "success",
			"message": "Logged in successfully",
			"user_info": map[string]string{
				"user_id":    result.UserInfo.UserID,
				"email":      result.UserInfo.Email,
				"first_name": result.UserInfo.FirstName,
				"last_name":  result.UserInfo.LastName,
			},
		}
		jsonOutput, _ := json.Marshal(success)
		fmt.Fprintf(cmd.OutOrStdout(), "%s\n", string(jsonOutput))
	} else {
		green := color.New(color.FgGreen, color.Bold)
		green.Fprint(cmd.OutOrStdout(), "Login successful!\n")
	}

	return nil
}

// confirmReader is overridable in tests to feed confirmation input.
var confirmReader io.Reader = os.Stdin

// exportTokenWarningHeader is the security warning shown before a CI token
// capture completes. It's printed to stderr so a caller piping stdout to a
// file / secrets manager still sees it.
const exportTokenWarningHeader = `WARNING: 'slt login --export-token' produces a refresh token that grants CI/CD
access to your account (installing packages, accessing restricted content, etc.)
until it's revoked or expires (expires after 30 days of inactivity). It is not a temporary password.

Recommended handling:
  - Write to a file with -o and verify mode 0600.
  - Store the token only in a secrets manager (e.g. CI encrypted secrets).
  - Never paste into chat, tickets, screen shares, or commit to a repo.

Using the token on a build machine (either option):
  - Set env var:   export SLT_SECURE_TOKEN=<refresh-token>
  - Or use a file: slt --token-file /path/to/token <command>
`

// exportTokenDestinationNotice describes where the token will land so the user
// can confirm with full awareness of the destination.
func exportTokenDestinationNotice() string {
	if authLoginExportOutput != "" {
		return fmt.Sprintf("Destination: file %q (will be written with mode 0600).", authLoginExportOutput)
	}
	return "Destination: standard output. Ensure your shell/CI does not log, echo, or persist it."
}

// exportTokenUsageHint returns a short "how to use this token" printed
// after a successful export.
func exportTokenUsageHint() string {
	return fmt.Sprintf(`
Next steps — use this refresh token on a build machine, either:
  - Set it as an environment variable:
      export %s=<refresh-token>
  - Or save it to a file and pass the file path to slt:
      slt --token-file /path/to/token <command>
`, sltSecureTokenEnv)
}

// loginExportToken runs a device-code login that returns the refresh token
// without persisting anything. Intended for CI/CD seed flows.
//
// Stdout discipline: when writing to stdout (no -o), ONLY the refresh token is
// printed there so callers can safely do `slt login --export-token > token.txt`.
// All user-facing messages (warnings, prompts, device-code instructions, success
// notices) go to stderr.
func loginExportToken(cmd *cobra.Command) error {
	stderr := cmd.ErrOrStderr()
	stdout := cmd.OutOrStdout()

	if !argJsonOutput {
		fmt.Fprint(stderr, exportTokenWarningHeader)
		fmt.Fprintln(stderr, exportTokenDestinationNotice())
	}

	if !authLoginExportForce {
		if nonInteractive || argJsonOutput {
			return fmt.Errorf("refusing to export a token in non-interactive / JSON mode without --force (read the security warning first)")
		}
		fmt.Fprint(stderr, "\nType 'yes' to continue: ")
		reader := bufio.NewReader(confirmReader)
		line, _ := reader.ReadString('\n')
		if strings.TrimSpace(line) != "yes" {
			return fmt.Errorf("export cancelled")
		}
	}

	if authLoginExportOutput != "" && !authLoginExportForce {
		if _, err := os.Stat(authLoginExportOutput); err == nil {
			return fmt.Errorf("output file %q already exists; pass --force to overwrite", authLoginExportOutput)
		}
	}

	deviceCodeResp, err := authAPI.FetchDeviceCode()
	if err != nil {
		return fmt.Errorf("failed to fetch device code: %w", err)
	}

	verificationURL := authAPI.GetVerificationURLWithUserCode(
		deviceCodeResp.VerificationUri, deviceCodeResp.UserCode,
	)

	if !argNoOpenBrowser {
		if berr := openBrowser(verificationURL); berr != nil {
			if !argJsonOutput {
				yellow := color.New(color.FgYellow)
				yellow.Fprintf(stderr, "Warning: could not open browser automatically: %v\n", berr)
				yellow.Fprint(stderr, "Please open the verification URL manually.\n")
			}
		} else if !argJsonOutput {
			fmt.Fprintf(stderr, "Opening verification URL in your default browser...\n")
		}
	}

	// In JSON mode emit machine-readable instructions on stderr (stdout is
	// reserved for the refresh token payload). Plain-text instructions come
	// from LoginAndReturnRefreshToken via the callback below, so we don't
	// duplicate them here.
	if argJsonOutput {
		instructions := map[string]interface{}{
			"status":           "instructions",
			"verification_uri": verificationURL,
			"user_code":        deviceCodeResp.UserCode,
			"message":          "Visit the verification URI and enter the user code to capture the refresh token",
		}
		payload, _ := json.Marshal(instructions)
		fmt.Fprintf(stderr, "%s\n", string(payload))
	}

	callback := func(message string) {
		if !argJsonOutput {
			fmt.Fprintln(stderr, message)
		}
	}

	refreshToken, err := authAPI.LoginAndReturnRefreshToken(deviceCodeResp, callback)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if authLoginExportOutput != "" {
		f, oerr := os.OpenFile(authLoginExportOutput, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if oerr != nil {
			return fmt.Errorf("failed to open output file: %w", oerr)
		}
		defer f.Close()
		if _, werr := f.WriteString(refreshToken + "\n"); werr != nil {
			return fmt.Errorf("failed to write output file: %w", werr)
		}
		if argJsonOutput {
			fmt.Fprintf(stdout, `{"status": "success", "path": "%s"}`+"\n", authLoginExportOutput)
		} else {
			green := color.New(color.FgGreen, color.Bold)
			green.Fprintf(stderr, "Refresh token written to %s (mode 0600)\n", authLoginExportOutput)
			fmt.Fprint(stderr, exportTokenUsageHint())
		}
		return nil
	}

	if argJsonOutput {
		payload, _ := json.Marshal(map[string]string{
			"status":        "success",
			"refresh_token": refreshToken,
		})
		fmt.Fprintf(stdout, "%s\n", string(payload))
	} else {
		// Plain refresh token to stdout so callers can do:
		// slt login --export-token > token.txt
		fmt.Fprintln(stdout, refreshToken)
		green := color.New(color.FgGreen, color.Bold)
		green.Fprintln(stderr, "Refresh token printed to stdout.")
		fmt.Fprint(stderr, exportTokenUsageHint())
	}
	return nil
}

func logout(cmd *cobra.Command) error {
	// Logout always operates on on-disk state. An active ephemeral session is
	// ignored (it can't be "logged out" since nothing is persisted); if disk
	// state also exists, it's cleared as normal.
	//
	// Clear cached engine credentials BEFORE removing the SLT token: engines
	// like Conan may reach the IDP during logout (e.g. to invalidate a
	// session). Failures here are surfaced as warnings rather than
	// hard-stopping the SLT-side logout—stale engine credentials are a
	// quality-of-life issue, not a security one (they're scoped to the
	// engine's own cache and become unusable once the IDP rotates).
	if coreAPI != nil {
		if err := coreAPI.ClearAllEngineAuth(); err != nil {
			if !argJsonOutput {
				yellow := color.New(color.FgYellow)
				yellow.Fprintf(cmd.ErrOrStderr(), "Warning: failed to clear engine auth state: %v\n", err)
			}
		}
	}

	if err := authAPI.DeleteAuth(); err != nil {
		return fmt.Errorf("logout failed: %w", err)
	}

	if argJsonOutput {
		fmt.Fprintf(cmd.OutOrStdout(), `{"status": "success", "message": "Logged out successfully"}`+"\n")
	} else {
		green := color.New(color.FgGreen, color.Bold)
		green.Fprint(cmd.OutOrStdout(), "Logged out successfully!\n")
	}

	return nil
}

func status(cmd *cobra.Command) error {
	authStatus, err := authAPI.CheckAuthStatus()
	if err != nil {
		return fmt.Errorf("failed to check auth status: %w", err)
	}

	if argJsonOutput {
		output := map[string]interface{}{
			"authenticated": authStatus.Authenticated,
		}
		if authStatus.Ephemeral {
			output["ephemeral"] = true
		}
		if authStatus.UserInfo != nil {
			output["user_info"] = map[string]string{
				"user_id":    authStatus.UserInfo.UserID,
				"email":      authStatus.UserInfo.Email,
				"first_name": authStatus.UserInfo.FirstName,
				"last_name":  authStatus.UserInfo.LastName,
			}
		}
		jsonOutput, _ := json.Marshal(output)
		fmt.Fprintf(cmd.OutOrStdout(), "%s\n", string(jsonOutput))
	} else {
		if authStatus.Authenticated && authStatus.Ephemeral {
			// Ephemeral sessions have no user info; make clear this state is
			// not persisted so users aren't surprised when a subsequent shell
			// without the token flag reports "not authenticated".
			green := color.New(color.FgGreen, color.Bold)
			green.Fprint(cmd.OutOrStdout(), "Authenticated (ephemeral, not persisted)\n")
			fmt.Fprintf(cmd.OutOrStdout(), "Source: --token-file or $%s\n", sltSecureTokenEnv)
		} else if authStatus.Authenticated && authStatus.UserInfo != nil {
			green := color.New(color.FgGreen, color.Bold)
			green.Fprint(cmd.OutOrStdout(), "Authenticated\n")
			fmt.Fprintf(cmd.OutOrStdout(), "User ID: %s\n", authStatus.UserInfo.UserID)
			fmt.Fprintf(cmd.OutOrStdout(), "Email: %s\n", authStatus.UserInfo.Email)
			fmt.Fprintf(cmd.OutOrStdout(), "Name: %s %s\n", authStatus.UserInfo.FirstName, authStatus.UserInfo.LastName)
		} else {
			yellow := color.New(color.FgYellow, color.Bold)
			yellow.Fprint(cmd.OutOrStdout(), "Not authenticated\n")
			fmt.Fprintf(cmd.OutOrStdout(), "Run 'slt auth login' to authenticate\n")
		}
	}

	return nil
}

// openBrowser opens the specified URL in the default browser
// Supports macOS, Linux, and Windows
func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
	return cmd.Run()
}
