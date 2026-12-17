//go:build windows
// +build windows

/*******************************************************************************
 * @file
 * @brief Delivery of console control events to apack processes on Windows.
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
	"fmt"
	"os"
	"syscall"
)

func sendInterrupt(pid int) error {
	kernel, err := syscall.LoadDLL("kernel32.dll")
	if err != nil {
		return fmt.Errorf(`sendInterruptWindows; syscall.LoadDLL("kernel32.dll") error: %v`, err)
	}
	defer kernel.Release()

	//see https://learn.microsoft.com/en-us/windows/console/setconsolectrlhandler
	consoleCtrlHandler, err := kernel.FindProc("SetConsoleCtrlHandler")
	if err != nil {
		syscall.FreeLibrary(kernel.Handle)
		return fmt.Errorf(`disableCtrlHandlerWindows; d.FindProc("SetConsoleCtrlHandler") error: %v`, err)
	}

	if err := disableCtrlHandler(consoleCtrlHandler, true); err != nil {
		return err
	}

	consoleCtrlEventHanlder, err := kernel.FindProc("GenerateConsoleCtrlEvent")
	if err != nil {
		return fmt.Errorf(`sendInterruptWindows; d.FindProc("GenerateConsoleCtrlEvent") error: %v`, err)
	}

	if os.Getenv("SLT_TEST_CANCEL") != "1" {
		r, _, err := consoleCtrlEventHanlder.Call(uintptr(syscall.CTRL_C_EVENT), uintptr(pid))
		if r == 0 {
			return fmt.Errorf("sendInterruptWindows; syscall.CTRL_C_EVENT error: %v", err)
		}
	}
	return nil
}

func disableCtrlHandler(handler *syscall.Proc, disable bool) error {
	var r uintptr
	var err error
	if disable {
		r, _, err = handler.Call(uintptr(0), uintptr(1)) // Disables Ctrl+C handling
	} else {
		r, _, err = handler.Call(uintptr(0), uintptr(0)) // Enables Ctrl+C handling
	}
	if r == 0 {
		return fmt.Errorf("disableCtrlHandler(%t) error: %v", disable, err)
	}
	return nil
}
