/*******************************************************************************
 * @file
 * @brief Discovery and execution of tools from development and production installations.
 *******************************************************************************
 * # License
 * <b>Copyright 2023 Silicon Laboratories Inc. www.silabs.com</b>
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
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slt/wing/w_api"
	"slt/wing/w_go"
	"slt/wing/w_pkg"
	"slt/wing/w_rest"
	"strings"
	"time"
)

const exeRoot = "sdm"

// If path is a good candidate for a home directory, return nil.
// Otherwise return error.
func detectDev(dir string) error {
	_, err := os.Stat(filepath.Join(dir, "wing-daemon"))
	if os.IsNotExist(err) {
		return errors.New("Could not locate wing-daemon subdirectory.")
	} else {
		return err
	}
}

// If path is a good candidate for production directory, return nil.
// Otherwise return error.
func detectProd(dir string) error {
	var executableNames = []string{"sdm-service"}
	for _, item := range executableNames {
		var exeName string
		if w_go.IsLocalWindows() {
			exeName = item + ".exe"
		} else {
			exeName = item
		}
		_, err := os.Stat(filepath.Join(dir, exeName))
		if os.IsNotExist(err) {
			continue
		} else {
			return err
		}
	}
	return errors.New("Could not locate sdm service executable.")
}

// This function locates the development environment home in a
// following sequence:
//   - if WING_USE_DEV is NOT set, ignore this whole dev thing.
//   - if WING_HOME directory is present, it uses that.
//   - if current working directory is somewhere under the wing, it  will locate that and use it.
//   - it will try to use $HOME/git/wing/
//
// If everything fails, it will return an error.
func locateDevHome() (string, error) {

	_, isPresent := os.LookupEnv("WING_USE_DEV")
	if !isPresent {
		return "", errors.New("Sdm development environment bypassed since WING_USE_DEV was not set.")
	}

	// Check WING_HOME
	devHome, isPresent := os.LookupEnv("WING_HOME")
	if isPresent {
		return devHome, nil
	}

	// Walk down from the working directory
	wd, err := os.Getwd()
	if err == nil {
		if detectDev(wd) == nil {
			return wd, nil
		}
		wd = filepath.Join(wd, "..")
		if detectDev(wd) == nil {
			return wd, nil
		}
		wd = filepath.Join(wd, "..")
		if detectDev(wd) == nil {
			return wd, nil
		}
		wd = filepath.Join(wd, "..")
		if detectDev(wd) == nil {
			return wd, nil
		}
	}

	// Check some usual suspects
	userHome, err := os.UserHomeDir()
	if err == nil {
		guess := filepath.Join(userHome, "git/wing/")
		if detectDev(guess) == nil {
			return guess, nil
		}
		guess = filepath.Join(userHome, "wing/")
		if detectDev(guess) == nil {
			return guess, nil
		}
	}

	return "", errors.New("Sdm development environment not located.")
}

func locateProdHome() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", errors.New("Could not locate executable")
	}

	// Check if it is in the same directory
	exeDir := filepath.Dir(exePath)
	err = detectProd(exeDir)
	if err == nil {
		return exeDir, nil
	}

	// Check if it's installed
	pkg := w_pkg.FindLocalPackage("sdm-service")
	if pkg != nil {
		err = detectProd(pkg.InstallPath)
		if err == nil {
			return pkg.InstallPath, nil
		}
	}

	// Check known locations in download cache.
	// w_loc is not currently used by SLT package flows. If SLT starts using this
	// lookup, its caller must first configure w_api.SetDownloadCacheDirectory
	// with the active SLT installation's archive cache directory.
	dlCacheSubdirs := []string{"wingd", "full"}
	for _, item := range dlCacheSubdirs {
		itemDir := filepath.Join(w_api.DownloadCacheDirectory(), item)
		if w_go.PathExists(itemDir) {
			entries, err := os.ReadDir(itemDir)
			if err == nil {
				ent := entries[len(entries)-1]
				finalDir := filepath.Join(itemDir, ent.Name())

				err = detectProd(finalDir)
				if err == nil {
					return finalDir, nil
				}
			}
		}

	}

	return "", errors.New("Could not locate production environment")
}

func locateWingDirectory() (dir string, isDev bool, err error) {
	devHome, err := locateDevHome()
	if err == nil {
		dir = devHome
		isDev = true
		return
	}

	prodHome, err := locateProdHome()
	if err == nil {
		dir = prodHome
		isDev = false
		return
	}

	err = errors.New(`Could not locate directory containing sdm executables.

Following logic has been attempted:
  - if WING_USE_DEV environment variable is set, then check for source environment in:
	  - WING_HOME environment variable.
	  - working directory and 4 path levels up.
	- check for device manager executables in the same directory as the CLI executable one.
	- check for device manager executables in the download cache.
`)
	return
}

func ExtcapExecutable() (string, error) {
	return os.Executable()
}

type ResourcesJson struct {
	Resources *string `json:"resources"`
	Service   *string `json:"service"`
}

func CustomDaemonPath() (servicePath string, err error) {
	servicePath = ""
	ex, err := os.Executable()
	if err != nil {
		return
	}

	resourcesJsonPath := filepath.Join(filepath.Dir(ex), "resources.json")
	if _, err = os.Stat(resourcesJsonPath); err != nil {
		return
	}

	resourcesJsonContent, err := os.ReadFile(resourcesJsonPath)
	if err != nil {
		return
	}

	var resourcesMeta ResourcesJson
	err = json.Unmarshal(resourcesJsonContent, &resourcesMeta)
	if err != nil {
		return
	}

	if resourcesMeta.Service != nil {
		servicePath = *resourcesMeta.Service
		if !filepath.IsAbs(*resourcesMeta.Service) {
			servicePath = filepath.Join(filepath.Dir(ex), *resourcesMeta.Service)
		}
		return
	} else {
		err = errors.New("resources.json does not contain service path")
		return
	}
}

func ServerCommand() (workingDirectory string, commands []string, err error) {
	// Check and use resources.json's daemon location when exists
	servicePath, err := CustomDaemonPath()
	if err == nil {
		if _, err := os.Stat(servicePath); err == nil {
			commands = []string{servicePath}
			workingDirectory, _ = os.Getwd()
			return workingDirectory, commands, nil
		}
	}

	wingDirectory, isDev, err := locateWingDirectory()
	if err != nil {
		return
	}

	if isDev {
		commands = []string{"node", "src/main.js"}
		workingDirectory = filepath.Join(wingDirectory, "wing-daemon")
		return
	} else {
		var n = exeRoot + "-service"
		if w_go.IsLocalWindows() {
			n = n + ".exe"
		}
		var exe = filepath.Join(wingDirectory, n)
		if w_go.IsLocalWindows() {
			if strings.HasPrefix(exe, exeRoot+"-service") {
				exe = "./" + exe
			}
		}
		commands = []string{exe}
		workingDirectory, _ = os.Getwd()
	}
	return
}

func UiCommand() (workingDirectory string, commands []string, err error) {
	wingDirectory, isDev, err := locateWingDirectory()
	if err != nil {
		return
	}

	if isDev {
		commands = []string{"npx", "electron", "."}
		workingDirectory = filepath.Join(wingDirectory, "wing-ui")
		return
	} else {
		subdir := filepath.Join(wingDirectory, "simplicity-device-manager")
		exeName := "sdm-gui"
		if w_go.IsLocalWindows() {
			exeName += ".exe"
		} else if w_go.IsLocalMac() {
			subdir = filepath.Join(subdir, "Simplicity Device Manager.app", "Contents", "MacOS")
		}
		commands = []string{filepath.Join(subdir, exeName)}
		workingDirectory, _ = os.Getwd()
	}
	return
}

func ShrikeCommand() (workingDirectory string, commands []string, err error) {
	wingDirectory, isDev, err := locateWingDirectory()
	if err != nil {
		return
	}

	if isDev {
		commands = []string{"go", "run", "."}
		workingDirectory = filepath.Join(wingDirectory, "wing-adapter")
	} else {
		wlp := w_pkg.FindLocalPackage("sdm-shrike")
		if wlp == nil {
			err = errors.New("could not locate sdm-shrike package")
		} else {
			workingDirectory = wlp.InstallPath
			exeName := "shrike"
			if w_go.IsLocalWindows() {
				exeName += ".exe"
			}
			commands = []string{filepath.Join(workingDirectory, exeName)}
		}
	}
	return
}

func ServerStart() error {
	workingDirectory, commands, err := ServerCommand()
	if err != nil {
		return err
	}
	return Run(workingDirectory, commands...)
}

func UiStart() error {
	workingDirectory, commands, err := UiCommand()
	if err != nil {
		return err
	}
	return Run(workingDirectory, commands...)
}

func ShrikeStart() error {
	workingDirectory, commands, err := ShrikeCommand()
	if err != nil {
		return err
	}
	return RunAndWait(workingDirectory, commands...)
}

func RunAndWait(workingDirectory string, args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = workingDirectory

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	cmdIn, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	err = cmd.Start()
	if err != nil {
		return err
	}

	go func() {
		cmdOutput := bufio.NewScanner(stdout)
		for cmdOutput.Scan() {
			fmt.Println(cmdOutput.Text())
		}
	}()

	go func() {
		cmdInput := bufio.NewScanner(os.Stdin)
		for cmdInput.Scan() {
			io.WriteString(cmdIn, cmdInput.Text()+"\n")
		}
	}()

	return cmd.Wait()
}

func Run(workingDirectory string, args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = workingDirectory

	// Set system-specific process attributes (only relevant on Windows)
	setSysProcAttr(cmd)

	return cmd.Start()
}

// This is the api that checks for server and dies if server is not present.
// If autoStart is true, then server will attempt to start if it has not yet
// been started.
// If it is false, then command immediately dies if server is not present.
func ServerCheckOrDie(autoStart bool) {
	_, err := ServerCheck(autoStart)
	if err != nil {
		panic(fmt.Sprint("Server could not be started.", err))
	}
}

// This method is called whenever server is checked for existence.
// If we decide to run it automatically, we do it here.
// If we decide to just print out a message, we do it here.
func ServerCheck(autoStart bool) (*w_api.WingServerStatus, error) {
	status, err := w_rest.ServerStatus()
	if err != nil {
		// Server was not running
		if autoStart {
			// autostart is enabled
			err = ServerStart()
			if err != nil {
				return nil, err
			}
			retryCount := 0
			for {
				status, err := w_rest.ServerStatus()
				if err != nil {
					if retryCount > 100 {
						return nil, errors.New("Server could not start.")
					} else {
						retryCount++
						time.Sleep(50 * time.Millisecond)
					}
				} else {
					return status, nil
				}
			}
		} else {
			// No autostart
			return nil, errors.New("Server is not running.\nUse command 'sdm server start' to start the server first.")
		}
	} else {
		return status, nil
	}
}
