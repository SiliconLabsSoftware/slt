/*******************************************************************************
 * @file
 * @brief Temporary redirection and restoration of CLI output streams.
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

// Utilities for handling I/O operations on the OS and other packages, primarily intended to avoid
// accidental leakage of random logs to standard output in any form unless someone is not using --json
// (in other words, avoid non-json output in json situations)
package cmd

import (
	"io"
	"os"
	"slt/slt_libs/logger"

	"github.com/fatih/color"
)

// The function that all output captured by a valve is printed with at the end of the command (when the valve is closed).
// By default, this is logger.Log. Tests may wish to override this if they want to see what output would had been captured.
// This function has the same semantics as a format print function -- string is a format string, and argument list count should
// match format specifiers.
var handleValvePrintFn func(string, ...any) = logger.Log

type outErrRestorePoint[T any] struct {
	out T
	err T
}

type safetyValve struct {
	osRestorePoint     *outErrRestorePoint[*os.File]
	colourRestorePoint *outErrRestorePoint[io.Writer]
	logAllPipeR        *os.File
	logAllPipeW        *os.File
}

// Helper function that only returns a valid safety valve (shutting off standard output/error) if the 'argJsonOutput' global
// is set to true. In most cases, this is how commands will already function (by the time the 'Run' section of a cobra command
// is reached, it is expected these command line argument values have already been set). Returns nil if the valve was not created.
// as a reminder, it is safe to call 'closeOutputSafetyValve' on nil.
func activateOutputSafetyValveIfJson() *safetyValve {
	if !argJsonOutput {
		return nil
	}
	return activateOutputSafetyValve()
}

// NOT CONCURRENT SAFE - should only be called in single threaded contexts!
// Creates a restore object for the globally configured stdout and colour outputs/err.
// This is intended to be called in the 'Run' function of a cobra.Command, after any error
// processing has completed IF AND ONLY IF the --json flag was specified.
// The intention is to safely 'steal' any stray outputs that core apis may have whenever a user requests json. if we are
// returning a zero exit code, it is expected that only json output will be sent to the standard out. Failure to do this can
// cause programs that depend on SLT in an automated way to unexpectedly fail when enountering unexpected non-json littered in with
// json.
// This call must ALWAYS be paired with a call to 'closeOutputSafetyValve' before printing the json results.
// This may return 'nil' if there was an error setting up the safety valve, however it is safe to call 'closeOutputSafetyValve' on nil.
func activateOutputSafetyValve() *safetyValve {
	var valve safetyValve
	// standard os
	valve.osRestorePoint = &outErrRestorePoint[*os.File]{
		out: os.Stdout,
		err: os.Stderr,
	}

	// colour package
	valve.colourRestorePoint = &outErrRestorePoint[io.Writer]{
		out: color.Output,
		err: color.Error,
	}

	// Capture with pipes. All output is sent to log function.
	var err error
	valve.logAllPipeR, valve.logAllPipeW, err = os.Pipe()
	if err != nil {
		// Early end, but don't treat this as fatal, at least try to run the command.
		handleValvePrintFn("Error creating safety valve for stdout/stderr -- this may cause non-json output in --json situations: %v", err)
		return nil
	}

	os.Stdout = valve.logAllPipeW
	os.Stderr = valve.logAllPipeW
	color.Output = valve.logAllPipeW
	color.Error = valve.logAllPipeW

	return &valve
}

// Restores stdout/sterr and colour outputs if previously set to log files by activateOutputSafetyValve. This does nothing if the
// stdout/err haven't been stolen, so it is safe to call multiple times. The command should call this directly when it reaches
// the point where
// it has json output it needs to actually, genuinely print-to-output, as opposed to deferring it for later.
// If the valve is 'nil', this does nothing (no errors)
func (valve *safetyValve) closeOutputSafetyValve() {
	if valve == nil {
		return
	}

	if valve.osRestorePoint != nil {
		os.Stdout = valve.osRestorePoint.out
		os.Stderr = valve.osRestorePoint.err
	}
	if valve.colourRestorePoint != nil {
		color.Output = valve.colourRestorePoint.out
		color.Error = valve.colourRestorePoint.err
	}

	if valve.logAllPipeW != nil {
		valve.logAllPipeW.Close()

		// in normal operation, NOTHING should had been sent to the stdout/err pipes. Our deferred restore is for safety only,
		// but generally the command execution should restore stdout when it is finally time to print (either at the end of a
		// command for 'json' output, or immediately upon realising --json was not requested.) Therefore, it's okay we are
		// printing it all in one go instead of letting standard out/err print during
		// operation of the command as-it-happens.
		defer valve.logAllPipeR.Close()
		totalOutput, err := io.ReadAll(valve.logAllPipeR)
		if err != nil {
			handleValvePrintFn("Could not read from safety valve -- incorrectly defined output may have been lost instead of captured: %v", err)
		} else {
			logThis := string(totalOutput)
			if len(logThis) > 0 {
				handleValvePrintFn("slt wrote to stdout/stderr directly during 'json' handling: %s", logThis)
			}
		}

		// finally, nil out the valve settings  so subsequent calls don't do anything.
		valve.osRestorePoint = nil
		valve.colourRestorePoint = nil
		valve.logAllPipeR = nil
		valve.logAllPipeW = nil
	}
	// else this was called again on a valve that was already closed. Do nothing.
}
