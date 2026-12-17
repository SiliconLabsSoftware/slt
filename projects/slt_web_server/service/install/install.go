/*******************************************************************************
 * @file
 * @brief Orchestration of package installations requested by web clients.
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

func (s *service) Install(clientId string, operationId string, pkgs *[]entities.Pkg) error {
	if len(*pkgs) == 0 {
		err := errors.New("package list cannot be empty when installing")
		log.Println(err)
		return err
	}

	go s.DoInstall(clientId, operationId, pkgs)

	return nil
}

func doInstall(coreApiInstance commands.CoreAPI, pkgs *[]entities.Pkg) ([]presenter.Pkg, error) {
	argsMap := commands.Args{
		"json":                   true,
		"noLock":                 true,
		metadata.ArgCheckUpdates: true,
	}
	var err error
	resultSet := make(map[string]presenter.Pkg)
	for _, pkg := range *pkgs {
		argsMap["refs"] = []string{pkg.Id + "/" + pkg.Version}
		log.Println("coreAPI.Install with args", argsMap)
		ret, curErr := coreApiInstance.Install(argsMap)
		log.Println("successfully installed ret", ret)
		if curErr != nil {
			err = errors.Join(err, curErr)
		}
		if ret == "" {
			continue
		}
		var curResult []presenter.Pkg
		if curErr = json.Unmarshal([]byte(ret), &curResult); curErr != nil {
			err = errors.Join(err, curErr)
			continue
		}
		finalizeInstalled(curResult)
		for _, pkg := range curResult {
			key := pkg.Id + "/" + pkg.Version
			resultSet[key] = pkg
		}
	}
	result := make([]presenter.Pkg, 0, len(resultSet))
	for _, pkg := range resultSet {
		result = append(result, pkg)
	}
	return result, err
}

func (s *service) DoInstall(clientId string, operationId string, pkgs *[]entities.Pkg) ([]presenter.Pkg, error) {
	// DOTO: clone fixes a random bug that occurs where the first 4 characters of the id is overwritten by 'ions'. I'm not sure how this can happen when this is alrady a value copy
	clientId = strings.Clone(clientId)
	operationId = strings.Clone(operationId)
	var result []presenter.Pkg

	var progress presenter.Progress = presenter.Progress{
		OperationId: operationId,
		Status:      "inProgress",
		Progress:    0,
		Label:       "Installing",
		SubLabel:    "Starting install",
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

	var err error
	coreApiInstance, err := webUtilAPI.GetCoreInstance(clientId, progress)

	if err == nil {
		coreApiInstances[operationId] = coreApiInstance
		result, err = doInstall(coreApiInstance, pkgs)
	} else {
		err = fmt.Errorf("could not set progress info for install with error: %v", err)
		log.Println(err)
	}
	progress.TimeEnded = time.Now().UnixMilli()
	progress.Result = result
	progress.SubLabel = strconv.Itoa(countResult(result)) + " package(s) installed"
	if err != nil {
		progress.Status = "error"
		progress.Label = "Error Installing"
		setProgressError(&progress, "Installation failed", err)
		err = fmt.Errorf("installation failed with error: %v", err)
	} else {
		progress.Status = "success"
		progress.Label = "Successful Installation"
		log.Println("successfully installed the following", result)
	}

	progress.Progress = 100
	wsMessage.Data = progress
	wsMessage.Timestamp = time.Now().UnixMilli()
	websocket.SendMessageToClient(clientId, wsMessage)

	delete(coreApiInstances, operationId)
	return result, err
}
