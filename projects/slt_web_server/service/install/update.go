/*******************************************************************************
 * @file
 * @brief Discovery and execution of package updates requested by web clients.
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

func (s *service) FetchUpdates() (*[]metadata.UpdatePkg, error) {
	var argsMap = commands.Args{}

	argsMap["list"] = true
	log.Println("coreAPI.Update with args", argsMap)
	res, err := coreAPI.Update(argsMap)

	if err != nil {
		err = fmt.Errorf("could not get updates with error: %v", err)
		log.Println(err)
		return nil, err
	}
	return &res, err
}

func (s *service) Update(clientId string, operationId string, pkgs *[]entities.Pkg) error {
	if len(*pkgs) == 0 {
		err := errors.New("package list cannot be empty when updating")
		log.Println(err)
		return err
	}

	var argsMap = commands.Args{}

	var updateList []string = []string{}
	for _, pkg := range *pkgs {
		updateList = append(updateList, pkg.Id)
	}
	argsMap["ids"] = updateList
	// for gui we already check if the tool is running so we can skip this check here
	argsMap[metadata.ArgSkipRunningCheck] = true
	log.Println("argsMap")
	log.Println(argsMap)

	go s.DoUpdate(clientId, operationId, argsMap)

	return nil
}

func (s *service) DoUpdate(clientId string, operationId string, argsMap commands.Args) (*[]metadata.UpdatePkg, error) {
	// clone fixes a random bug that occurs where the first 4 characters of the id is overwritten by 'ions'. I'm not sure how this can happen when this is alrady a value copy
	clientId = strings.Clone(clientId)
	operationId = strings.Clone(operationId)
	var result []presenter.Pkg
	var progress presenter.Progress = presenter.Progress{
		OperationId: operationId,
		Status:      "inProgress",
		Progress:    0,
		Label:       "Updating",
		SubLabel:    "Starting update",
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

	var ret []metadata.UpdatePkg
	var err error
	var origErr error

	coreApiInstance, err := webUtilAPI.GetCoreInstance(clientId, progress)

	if err == nil {
		coreApiInstances[operationId] = coreApiInstance
		log.Println("coreAPI.Update with args", argsMap)
		ret, origErr = coreApiInstance.Update(argsMap)
		if origErr != nil {
			err = fmt.Errorf("update failed with error: %v", origErr)
			log.Println(err)
		}
	} else {
		origErr = err
		err = fmt.Errorf("could not set progress info for update with error: %v", err)
		log.Println(err)
	}
	log.Println("ret", ret)
	for _, updatePkg := range ret {
		log.Println("updatePkg", updatePkg)
		result = append(result, presenter.Pkg{
			Id:        updatePkg.UpdatedPkg.Id,
			Version:   updatePkg.UpdatedPkg.Version,
			Label:     updatePkg.UpdatedPkg.Label,
			Installed: true,
		})
	}
	progress.TimeEnded = time.Now().UnixMilli()
	progress.Result = result
	progress.SubLabel = strconv.Itoa(countResult(result)) + " package(s) updated"
	if err != nil {
		progress.Status = "error"
		progress.Label = "Error Updating"
		setProgressError(&progress, "Update failed", origErr)
		log.Println("error updating: ", err)
	} else {
		progress.Status = "success"
		progress.Label = "Successful Update"
		log.Println("successfully updated the following", ret)
	}

	progress.Progress = 100
	wsMessage.Data = progress
	wsMessage.Timestamp = time.Now().UnixMilli()
	websocket.SendMessageToClient(clientId, wsMessage)

	delete(coreApiInstances, operationId)
	return &ret, err
}

func (s *service) SimplicityInstallerUpdates(resource string) (string, error) {
	updateSite, err := utilAPI.GetConfigVal("simplicityInstallerUpdates")
	if err != nil {
		err = fmt.Errorf("could not get Simplicity Installer update site with error:: %v", err)
		log.Println(err)
		return "", err
	}

	if resource != "" {
		updateSite = strings.TrimRight(updateSite, "/") + "/" + strings.TrimLeft(resource, "/")
	}

	return updateSite, nil
}
