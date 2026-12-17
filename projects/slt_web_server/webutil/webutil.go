/*******************************************************************************
 * @file
 * @brief Resolution of GUI assets and initialization of the core API for the server.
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

package webutil

import (
	"fmt"
	"log"
	"time"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/assets"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/websocket"
)

var newCoreAPI = commands.NewCoreAPI

func (s *webUtilAPI) GetGuiDir() (string, error) {
	guiDir, err := assetsAPI.SyncAssetByType(assets.AssetTypeGui)

	if err != nil {
		err = fmt.Errorf("could not sync AssetTypeGui with error: %v", err)
		log.Println(err)
		return "", err
	}
	return guiDir, nil
}

func (s *webUtilAPI) GetCoreInstance(clientId string, progress presenter.Progress) (commands.CoreAPI, error) {
	// we initiate a new CoreAPI instance to get an isolated progress for this operation
	curCoreAPI := newCoreAPI()
	curCoreAPI.SetSltVersion(sltVersion)

	err := curCoreAPI.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: func(report metadata.ProgressReport) {
			progress.SubLabel = report.Label
			progress.Progress = report.Progress
			var wsMessage = presenter.WebSocketMessage{
				Type:      presenter.MessageTypeInstallProgress,
				Data:      progress,
				Timestamp: time.Now().UnixMilli(),
			}
			websocket.SendMessageToClient(clientId, wsMessage)
		},
	})
	return curCoreAPI, err
}
