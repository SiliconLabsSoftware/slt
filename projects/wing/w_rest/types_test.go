/*******************************************************************************
 * @file
 * @brief Tests tracking of active and completed jobs on WebSocket connections.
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

package w_rest

import "testing"

func newTestListenContext() *WebsocketListenContext {
	return &WebsocketListenContext{
		jobs:                 make(map[int]*string),
		completedJobs:        make(map[int]string),
		untrackedJobMessages: make(map[int][]string),
	}
}

func TestWebsocketListenContextJobLifecycle(t *testing.T) {
	context := newTestListenContext()
	if !context.AreAllJobsFinished() {
		t.Error("context without jobs should be finished")
	}

	context.JobStart(12)
	if !context.JobIsKnown(12) {
		t.Fatal("started job is not known")
	}
	if context.IsJobFinished(12) || context.AreAllJobsFinished() {
		t.Error("started job should be unfinished")
	}
	if got := context.JobResult(12); got != "" {
		t.Errorf("unfinished job result = %q, want empty", got)
	}

	context.JobFinish(12, "success")
	if !context.IsJobFinished(12) || !context.AreAllJobsFinished() {
		t.Error("finished job was not marked finished")
	}
	if got := context.JobResult(12); got != "success" {
		t.Errorf("finished job result = %q, want success", got)
	}
}

func TestWebsocketListenContextCompletedBeforeTracking(t *testing.T) {
	context := newTestListenContext()
	context.completedJobs[42] = "already done"
	context.JobStart(42)

	if !context.IsJobFinished(42) {
		t.Fatal("previously completed job should finish immediately")
	}
	if got := context.JobResult(42); got != "already done" {
		t.Errorf("job result = %q, want %q", got, "already done")
	}
}

func TestWebsocketListenContextMultipleJobs(t *testing.T) {
	context := newTestListenContext()
	context.JobStart(1)
	context.JobStart(2)
	context.JobFinish(1, "one")
	if context.AreAllJobsFinished() {
		t.Error("context should remain unfinished while one job is pending")
	}
	context.JobFinish(2, "two")
	if !context.AreAllJobsFinished() {
		t.Error("context should be finished after every job completes")
	}
}
