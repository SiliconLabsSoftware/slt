/*******************************************************************************
 * @file
 * @brief Cancellation of active core operations and reset of cancellation state.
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
	"errors"
	"fmt"
	"strings"

	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
)

// Cancel func
func (context *Core) Cancel() error {
	context.cancelMutex.Lock()
	defer context.cancelMutex.Unlock()

	logger.Log("Core Cancel recieved")
	context.progressInfo.ReportProgess("Cancel signal recieved, processing it...")
	context.isCancelled.Store(true)
	var engines []enginesapi.EngineInfo
	var err error
	if engines, err = context.engineManager.GetInstalledEngines(); err != nil {
		context.progressInfo.ReportProgess(fmt.Sprintf("Error getting engine info, just shutting down core: %v", err))
		return err
	}
	sb := strings.Builder{}
	for _, engine := range engines {
		context.progressInfo.ReportProgess(fmt.Sprintf("Stopping engine %s", engine.Name))
		logger.Log("Stopping engine %s", engine.Name)
		if err := engine.API.Cancel(context.userConsole); err != nil {
			errStr := fmt.Sprintf("Error stopping engine %s: %v", engine.Name, err)
			context.progressInfo.ReportProgess(errStr)
			sb.WriteString(errStr + "\n")
		}
	}

	if err := context.lockCleanUp(); err != nil {
		sb.WriteString(err.Error())
	}

	if sb.Len() > 0 {
		logger.LogError("Core Cancel error: %s", sb.String())
		return errors.New(sb.String())
	}

	logger.Log("Core Cancel: no errors")
	return nil
}

func (context *Core) resetCancel() {
	context.cancelMutex.Lock()
	context.isCancelled.Store(false)
	engines, _ := context.engineManager.GetInstalledEngines()
	for _, engine := range engines {
		engine.API.ResetCancel()
	}
	context.cancelMutex.Unlock()
}

// SetUserConsole sets the user console flag
// This flag indicates whether the user console is being used for output
func (context *Core) SetUserConsole(userConsole bool) {
	context.userConsole = userConsole
}
