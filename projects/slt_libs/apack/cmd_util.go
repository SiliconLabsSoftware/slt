/*******************************************************************************
 * @file
 * @brief Construction and execution of subprocess commands for apacks.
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

//Package apack implementation

package apack

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slt/slt_libs/logger"
	"strings"
	"syscall"
)

// CmdUtilAPI interface
type CmdUtilAPI interface {
	PrepareCmd(name string, arg ...string) interface{}
}

// CmdUtil struct
type CmdUtil struct{}

// PrepareCmd func
func (i *CmdUtil) PrepareCmd(name string, arg ...string) interface{} {
	execCmd := exec.Command(name, arg...)
	return NewCmdAPI(execCmd)
}

// NewCmdUtilAPI func
func NewCmdUtilAPI() CmdUtilAPI {
	return &CmdUtil{}
}

// CmdAPI interface
type CmdAPI interface {
	SetDir(dir string)
	StdoutPipe() (io.ReadCloser, error)
	StderrPipe() (io.ReadCloser, error)
	SetEnv(env []string)
	SetStdio(stdin io.Reader, stdout, stderr io.Writer)
	Start() error
	Wait() error
	GetPID() int
	Cancel() error
	GetPath() string
	GetArgs() string
	Cleanup() error
}

// MyCmd struct
type MyCmd struct {
	sysCmd     *exec.Cmd
	cancelFile string
}

// GetPath func
func (context *MyCmd) GetPath() string {
	return context.sysCmd.Path
}

// GetArgs func
func (context *MyCmd) GetArgs() string {
	if len(context.sysCmd.Args) == 1 {
		return ""
	}
	return strings.Join(context.sysCmd.Args[1:], " ")
}

// SetDir func
func (context *MyCmd) SetDir(dir string) {
	context.sysCmd.Dir = dir
}

// SetEnv func
func (context *MyCmd) SetEnv(env []string) {
	context.sysCmd.Env = env
}

// SetStdio attaches the parent process standard streams. Do not call
// StdoutPipe or StderrPipe on the same command.
func (context *MyCmd) SetStdio(stdin io.Reader, stdout, stderr io.Writer) {
	context.sysCmd.Stdin = stdin
	context.sysCmd.Stdout = stdout
	context.sysCmd.Stderr = stderr
}

// StdoutPipe func
func (context *MyCmd) StdoutPipe() (io.ReadCloser, error) {
	return context.sysCmd.StdoutPipe()
}

// StderrPipe func
func (context *MyCmd) StderrPipe() (io.ReadCloser, error) {
	return context.sysCmd.StderrPipe()
}

// Start func
func (context *MyCmd) Start() error {
	return context.sysCmd.Start()
}

// Wait func
func (context *MyCmd) Wait() error {
	return context.sysCmd.Wait()
}

// GetPID func
func (context *MyCmd) GetPID() int {
	if context.sysCmd.Process != nil {
		return context.sysCmd.Process.Pid
	}
	return -1
}

// Cancel func
func (context *MyCmd) Cancel() error {
	var err error
	if context.sysCmd.Process != nil {
		if runtime.GOOS == "windows" {
			if err = sendInterrupt(context.sysCmd.Process.Pid); err != nil {
				logger.LogError("Error sending interrupt: %v", err)
			}
			childFolder := context.sysCmd.Dir
			context.cancelFile = filepath.Join(childFolder, fmt.Sprintf("%d.cancel", context.sysCmd.Process.Pid))
			logger.Log("sending signal via %s", context.cancelFile)
			f, err := os.Create(context.cancelFile)
			if err != nil {
				return fmt.Errorf("error creating cancel file %s: %w", context.cancelFile, err)
			}
			f.Close()
		} else {
			err = context.sysCmd.Process.Signal(syscall.SIGINT)
		}
	} else {
		err = errors.New("cancel process not found")
	}
	return err
}

// Cleanup func
func (context *MyCmd) Cleanup() error {
	if context.cancelFile != "" {
		err := os.Remove(context.cancelFile)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("error removing cancel file %s: %w", context.cancelFile, err)
		}
	}
	return nil
}

// NewCmdAPI func
func NewCmdAPI(e *exec.Cmd) CmdAPI {
	return &MyCmd{sysCmd: e}
}
