/*******************************************************************************
 * @file
 * @brief Root command setup, shared flags, and installation preflight.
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

//Package cmd implementation
package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/minio/selfupdate"
	"github.com/spf13/cobra"

	"slt/slt_core/auth"
	"slt/slt_core/commands"

	enginesapi "slt/slt_engines/engines_api"
	enginesManager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
	"slt/slt_web_server/daemon"
	"slt/wing/w_go"
)

var (
	sltVersion        = "0.0.1"
	showVersion       = false
	showChangelog     = false
	apackApi          apack.ApackAPI
	enginesManagerAPI enginesapi.EngineManagerAPI
	utilSystemAPI     util.SystemAPI
	utilAPI           util.UtilAPI
	coreAPI           commands.CoreAPI
	wingAPI           util.WingGoAPI
	assetsAPI         assets.AssetsAPI
	daemonAPI         daemon.DaemonAPI
	authAPI           auth.AuthAPI
	applyUpdateFn     = selfupdate.Apply
	// Mocks will wish to override the exit function, likely with a closure that fails
	// the test. This should always be followed with a 'return' because a mock cannot
	// 'jump' out of the function.
	exitFn                   = os.Exit
	argEngine                string
	argFileName              string
	argJsonOutput            = false
	argSkipRunningCheck      = false
	nonInteractive           = false
	argTokenFile             string
	shutdownSignal           chan os.Signal
	once                     sync.Once
	argUncOutput             = false
	updateToolsDone          chan struct{}
	updateToolsAsyncFn       = updateToolsAsync
	resolveActiveSltDirFn    = func() (string, error) { return utilAPI.ResolveActiveSltDir() }
	origHelp                 func(cmd *cobra.Command, args []string)
	ambigiousHelp            strings.Builder
	addCliHelp               bool
	prepareApackCommandsFunc = prepareApackCommands
	benchmarkTime            = false
)

const ambigiousInfoSuffix = "Define your preferred package in the <slt.tool-path> key in an *.slconf file and use <slt flash --slconf cmd.slconf>"

func isUncOutput() bool {
	return runtime.GOOS == "windows" && argUncOutput
}

// requiresActiveInstallation reports whether the requested CLI operation uses
// installation-dependent state. Keep help and global-management operations
// usable when a hand-edited catalog needs to be repaired.
func requiresActiveInstallation(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "-h", "--help", "--version", "--changelog", "help":
			return false
		}
	}

	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			continue
		}

		switch arg {
		case "", "settings", "log":
			// settings (including settings installation list/set/delete) manages
			// global catalog/settings state and skips active-installation
			// preflight and startup SyncTools.
			return false
		case "daemon":
			// Daemon runtime state is global. Package API requests validate the
			// active installation at request time, so starting or stopping the
			// daemon does not require a valid active installation.
			return false
		default:
			// An extension command is not known until its apack registry is read;
			// it therefore requires the same validation as built-in package commands.
			return true
		}
	}

	return false
}

func preflightActiveInstallation() error {
	if _, err := resolveActiveSltDirFn(); err != nil {
		return fmt.Errorf("resolve active SLT installation: %w", err)
	}
	return nil
}

var rootCmd = &cobra.Command{
	Use:              "slt",
	Short:            "Silicon Labs Package Manager",
	Long:             `CLI interface to Silicon Labs Package Manager.`,
	TraverseChildren: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return bootstrapEphemeralAuth(cmd)
	},
	Run: func(cmd *cobra.Command, args []string) {
		args = slices.DeleteFunc(args, func(s string) bool { return s == "" })

		if showChangelog {
			printResult(coreAPI.ChangeLog(argJsonOutput), nil)
		} else if showVersion {
			fmt.Fprintf(cmd.OutOrStdout(), "SLT version: %s\n", sltVersion)
		} else if len(args) == 0 {
			cmd.Help()
		} else {
			cmd.Usage()
			checkErrWithWriter(cmd.ErrOrStderr(),
				fmt.Errorf("Unknown command '%s'", strings.Join(args, " ")))
		}
	},
}

// Indicates if we are running without user interaction, based on the passed arguments list.
func isNonInteractiveMode(args []string) bool {
	// MCUDT-37188 --json is an implied non-interactive
	if slices.Contains(args, "--non-interactive") || slices.Contains(args, "--json") ||
		os.Getenv("SLT_CI") == "true" {

		return true
	}
	if len(args) == 1 {
		return false
	}
	silentCommands, err := utilAPI.GetConfigVal("silentCommands")
	if err == nil {
		return strings.Contains(silentCommands, args[1])
	} else {
		logger.LogError("ERROR: get silentCommands: %s", err)
	}
	return true
}

func updateToolsAsync(done chan struct{}) {
	defer close(done)

	if argJsonOutput {
		w_go.SetLineConsumer(func(s string) {
			logger.Log(s)
		})
	}

	if _, err := coreAPI.SyncTools(nil, nil); err != nil {
		logger.LogError("ERROR: tools.json update error; SyncTools: %s", err)
	}
}

// Execute function
func Execute() {
	benchmarkTimeStart := time.Now()

	logger.Log("========== SLT started version: %s; PID: %d; args: %v ==========", sltVersion, os.Getpid(), os.Args)
	requiresActive := requiresActiveInstallation(os.Args[1:])
	if requiresActive {
		if err := preflightActiveInstallation(); err != nil {
			checkErr(err)
			return
		}
	}

	updateToolsDone = make(chan struct{})
	if requiresActive {
		go updateToolsAsyncFn(updateToolsDone)
	} else {
		close(updateToolsDone)
	}
	var err error

	defer func() {
		if shutdownSignal != nil {
			signal.Stop(shutdownSignal)
			close(shutdownSignal)
		}
	}()

	if addApackCommands() {
		if err := prepareApackCommandsFunc(); err != nil {
			logger.LogError("ERROR: prepare apack commands: %s", err)
		}
		rootCmd.SetHelpFunc(rootCmdHelpFunc)
	}

	if runtime.GOOS == "windows" {
		defer os.Remove(".slt.exe.old")
	}

	err = rootCmd.Execute()
	if benchmarkTime {
		elapsed := time.Since(benchmarkTimeStart)
		totalSec := int(elapsed.Seconds())
		fmt.Printf("Execution time: %02d:%02d.%03d\n", totalSec/60, totalSec%60, elapsed.Milliseconds()%1000)
	}

	// Wait for updateToolsAsync to complete
	<-updateToolsDone

	// Ephemeral end-of-process cleanup: when the SLT session was bootstrapped
	// from --token-file or $SLT_SECURE_TOKEN, the access token and any cached
	// engine credentials must not outlive the process. Engine ClearAuth
	// failures are logged-only because by the time we reach here the user's
	// command has already completed and a noisy warning would mask its
	// result.
	if auth.HasEphemeralSession() && coreAPI != nil {
		if cleanupErr := coreAPI.ClearAllEngineAuth(); cleanupErr != nil {
			logger.LogError("ephemeral cleanup: ClearAllEngineAuth failed: %v", cleanupErr)
		}
	}

	if err != nil {
		// Flush logs before exit (exitFn is os.Exit which bypasses defer)
		logger.FlushLog()
		os.Exit(1)
	}
}

// Initialises all persistent flags for the given root command object.
func initRootCmdFlags(todaysRootCmd *cobra.Command) {
	todaysRootCmd.PersistentFlags().BoolVar(&argJsonOutput, "json", false, "If specified - output will be in JSON format")
	todaysRootCmd.PersistentFlags().BoolVar(&showVersion, "version", false, "print version info")
	todaysRootCmd.PersistentFlags().BoolVar(&showChangelog, "changelog", false, "print embedded changelog")
	todaysRootCmd.PersistentFlags().BoolVar(&nonInteractive, "non-interactive", false, "no user interaction, false by default")
	todaysRootCmd.PersistentFlags().StringVar(&argTokenFile, "token-file", "", "path to a file containing an OAuth refresh token; loaded into memory for this run only (no persistent login). Overrides $SLT_SECURE_TOKEN")
	todaysRootCmd.PersistentFlags().BoolVar(&benchmarkTime, "benchmark", false, "measure execution time of the command")
	todaysRootCmd.PersistentFlags().BoolVar(&argUncOutput, "use-unc", false, "use Universal Naming Convention (UNC) for path")
	todaysRootCmd.PersistentFlags().StringVar(&argSlconfFile, "slconf", "", "path to .slconf")
	todaysRootCmd.PersistentFlags().MarkHidden("slconf")
	if runtime.GOOS != "windows" {
		_ = todaysRootCmd.PersistentFlags().MarkHidden("use-unc")
	}
	todaysRootCmd.PersistentFlags().MarkHidden("benchmark")

	cliGroups = newCobraGroups()
	_ = cliGroups.groupId(todaysRootCmd, "package") // always present
}

func init() {
	initRootCmdFlags(rootCmd)
	apackApi = apack.NewApackAPI()
	utilSystemAPI = util.NewSystemAPI()
	enginesManagerAPI = enginesManager.NewEngineManagerAPI()
	utilAPI = util.NewUtilAPI()
	coreAPI = commands.NewCoreAPI()
	coreAPI.SetSltVersion(sltVersion)
	wingAPI = util.NewWingGoAPI()
	assetsAPI = assets.NewAssetsAPI()
	daemonAPI = daemon.NewDaemonAPI()
	authAPI = auth.NewAuthAPI()
	coreAPI.SetUserConsole(true)

	// Set custom help function ONLY for the root command
	origHelp = rootCmd.HelpFunc()
}

// rootCmdHelpFunc provides custom help output ONLY for the root command
func rootCmdHelpFunc(cmd *cobra.Command, args []string) {
	origHelp(cmd, args)

	// Add your extra section, but only for the root command
	if cmd == rootCmd {
		if addCliHelp {
			fmt.Println()
			fmt.Println("SLT extensions flags:")
			fmt.Println("  --slt-verbose     prints SLT diagnostics (which apack is used) when launching an extensible command; tool output is always forwarded.")
			fmt.Println("  --slconf          defines which slconf file that SLT should use when determining the CLI search space.")
			fmt.Println("  --ignore-slconf   turns off auto-detection of .slconf files in current directory, forcing the command to use the global state.")
		}

		if len(ambigiousHelp.String()) > 0 {
			fmt.Println()
			fmt.Println("Ambiguous Commands:")
			helpText := ambigiousHelp.String()
			if !strings.HasSuffix(helpText, ambigiousInfoSuffix+"\n") {
				fmt.Print(helpText)
				fmt.Println("  " + ambigiousInfoSuffix)
			} else {
				fmt.Print(helpText)
			}
		}
	}
}

func printResult(msg string, err error) {
	if msg != "" {
		fmt.Fprintln(os.Stdout, msg)
	}
	if err != nil && argJsonOutput && strings.TrimSpace(msg) != "" {
		// Core already returned a complete JSON payload (e.g. pkg lint / update lint
		// failure). Do not emit a second {"error":...} object — CI must parse one JSON doc.
		logger.FlushLog()
		exitFn(1)
		return
	}
	checkErr(err)
}

// if error is non nil, print it out either in standard or 'json' form before exiting.
// This can also be called directly with a new error as a way of ensuring consistent reporting
// of error cases that may occur in command line procesisng outside of the generic 'error comes from
// core apis and we print result'
func checkErr(err error) {
	if argJsonOutput {
		checkErrWithWriter(os.Stderr, err)
	} else {
		checkErrWithWriter(color.Error, err)
	}

}
func checkErrWithWriter(w io.Writer, err error) {
	if err != nil {
		if argJsonOutput {
			writeJSONError(w, err)
		} else {
			red := color.New(color.FgRed, color.Bold)
			red.Fprintln(w, "\nError:")
			red.Fprintln(w, err)
		}
		// Flush logs before exit (exitFn is os.Exit which bypasses defer)
		logger.FlushLog()
		exitFn(1)
	}
}

func writeJSONError(w io.Writer, err error) {
	var message bytes.Buffer
	encoder := json.NewEncoder(&message)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(err.Error()) // Encoding a string into a bytes.Buffer cannot fail.
	fmt.Fprintf(w, `{"error": %s}`+"\n", bytes.TrimSuffix(message.Bytes(), []byte("\n")))
}

func createCancelChannel() {
	if shutdownSignal == nil {
		shutdownSignal = make(chan os.Signal, 1)
		signal.Notify(shutdownSignal, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
		go func() {
			sig := <-shutdownSignal
			once.Do(func() {
				if sig != nil {
					logger.Log("createCancelChannel - cancel received on CLI %s", sig.String())
					fmt.Println("Cancelling...", sig)
					var err error
					if coreAPI != nil {
						err = coreAPI.Cancel()
					}
					// Flush logs before exit (checkErr calls exitFn which is os.Exit)
					logger.FlushLog()
					checkErr(err)
				} else {
					logger.Log("createCancelChannel - cancel received no signal")
					logger.FlushLog()
				}
			})
		}()
	}
}
