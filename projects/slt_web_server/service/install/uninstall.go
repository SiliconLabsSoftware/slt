/*******************************************************************************
 * @file
 * @brief Execution and progress reporting of web-requested package removals.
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

package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/entities"
	"slt/slt_web_server/service/websocket"
	"strconv"
	"strings"
	"time"
)

func (s *service) Uninstall(clientId string, operationId string, pkgs *[]entities.Pkg) error {
	if len(*pkgs) == 0 {
		err := errors.New("package list cannot be empty when uninstalling")
		log.Println(err)
		return err
	}

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["force"] = true
	// for gui we already check if the tool is running so we can skip this check here
	argsMap[metadata.ArgSkipRunningCheck] = true

	var uninstallList []string = []string{}
	for _, pkg := range *pkgs {
		uninstallList = append(uninstallList, pkg.Id+"/"+pkg.Version)
	}
	argsMap["refs"] = uninstallList

	go s.DoUninstall(clientId, operationId, argsMap)

	return nil
}

func (s *service) DoUninstall(clientId string, operationId string, argsMap commands.Args) (string, error) {
	// DOTO: clone fixes a random bug that occurs where the first 4 characters of the id is overwritten by 'ions'. I'm not sure how this can happen when this is alrady a value copy
	clientId = strings.Clone(clientId)
	operationId = strings.Clone(operationId)
	var result []presenter.Pkg
	var progress presenter.Progress = presenter.Progress{
		OperationId: operationId,
		Status:      "inProgress",
		Progress:    0,
		Label:       "Uninstalling",
		SubLabel:    "Starting uninstall",
		Result:      result,
		TimeStarted: time.Now().UnixMilli(),
		TimeEnded:   0,
	}

	var wsMessage = presenter.WebSocketMessage{
		Type:      presenter.MessageTypeInstallProgress,
		Data:      progress,
		Timestamp: time.Now().UnixMilli(),
	}

	websocket.SendMessageToClient(clientId, wsMessage)

	var ret string
	var err error
	var origErr error

	coreApiInstance, err := webUtilAPI.GetCoreInstance(clientId, progress)

	if err == nil {
		coreApiInstances[operationId] = coreApiInstance
		log.Println("coreAPI.Uninstall with args", argsMap)
		ret, origErr = coreApiInstance.Uninstall(argsMap)
		log.Println("uninstall ret", ret)
		if origErr != nil {
			err = fmt.Errorf("uninstall failed with error: %v", origErr)
			log.Println(err)
		}
	} else {
		origErr = err
		err = fmt.Errorf("could not set progress info for uninstall with error: %v", err)
		log.Println(err)
	}
	log.Println("error uninstalling: ", err)
	json.Unmarshal([]byte(ret), &result)
	for idx := range result {
		result[idx].Installed = false
	}
	progress.TimeEnded = time.Now().UnixMilli()
	progress.Result = result
	progress.Result = result
	progress.SubLabel = strconv.Itoa(countResult(result)) + " package(s) uninstalled"
	if err != nil {
		progress.Status = "error"
		progress.Label = "Error Uninstalling"
		setProgressError(&progress, "Uninstall failed", origErr)
		log.Println("error uninstalling: ", err)
	} else {
		progress.Status = "success"
		progress.Label = "Successful Uninstallation"
		log.Println("successfully uninstalled the following", ret)
	}

	progress.Progress = 100
	wsMessage.Data = progress
	wsMessage.Timestamp = time.Now().UnixMilli()
	websocket.SendMessageToClient(clientId, wsMessage)

	delete(coreApiInstances, operationId)
	return ret, err
}
