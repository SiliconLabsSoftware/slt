/*******************************************************************************
 * @file
 * @brief Tracking of active and completed jobs on WebSocket connections.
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

package w_rest

import (
	"fmt"
	"os"

	"github.com/gorilla/websocket"
)

type WebsocketListenContext struct {
	Connection           *websocket.Conn
	DoneChannel          chan bool
	InterruptChannel     chan os.Signal
	jobs                 map[int]*string  // Map between jobIds and results. A "nil" value means the job is not completed yet.
	completedJobs        map[int]string   // Cache of completed jobs before tracking started
	untrackedJobMessages map[int][]string // Messages for jobs not being tracked
	NoEmoji              bool
	allJobsAdded         bool // Flag to indicate if all jobs to track have been added
}

func (wlc *WebsocketListenContext) Close() {
	wlc.Connection.Close()
	close(wlc.DoneChannel)
	close(wlc.InterruptChannel)
}

func (wlc *WebsocketListenContext) JobStart(jobId int) {
	// Print any existing untracked messages for this job
	if messages, exists := wlc.untrackedJobMessages[jobId]; exists {
		for _, message := range messages {
			fmt.Printf("%s\n", message)
		}
		// Clear the messages since we're now tracking this job
		delete(wlc.untrackedJobMessages, jobId)
	}

	// Check if this job already completed before we started tracking it
	if result, wasCompleted := wlc.completedJobs[jobId]; wasCompleted {
		// Job already completed, mark it as finished immediately
		resultPtr := &result
		wlc.jobs[jobId] = resultPtr
		return
	}

	// Job hasn't completed yet, start tracking it normally
	wlc.jobs[jobId] = nil
}

func (wlc *WebsocketListenContext) JobFinish(jobId int, result string) {
	wlc.jobs[jobId] = &result
}

func (wlc *WebsocketListenContext) AreAllJobsFinished() bool {
	for _, v := range wlc.jobs {
		if v == nil {
			return false
		}
	}
	return true
}

func (wlc *WebsocketListenContext) IsJobFinished(jobId int) bool {
	return wlc.jobs[jobId] != nil
}

func (wlc *WebsocketListenContext) JobResult(jobId int) string {
	if wlc.jobs[jobId] == nil {
		return ""
	} else {
		return *wlc.jobs[jobId]
	}
}

func (wlc *WebsocketListenContext) JobIsKnown(jobId int) bool {
	_, ok := wlc.jobs[jobId]
	return ok
}
