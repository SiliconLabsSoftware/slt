/*******************************************************************************
 * @file
 * @brief Tests job tracking, progress detection, and rendering of WebSocket events.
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

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"slt/wing/w_api"
	"slt/wing/w_pcapng"
)

func TestAdditiveListenContextUntrackedAndUnknownJobs(t *testing.T) {
	context := newTestListenContext()
	context.untrackedJobMessages[7] = []string{"earlier"}
	context.JobStart(7)
	if _, ok := context.untrackedJobMessages[7]; ok {
		t.Fatal("JobStart did not clear buffered messages")
	}
	if context.IsJobFinished(999) {
		t.Error("unknown job reported as finished")
	}
	if got := context.JobResult(999); got != "" {
		t.Errorf("unknown job result = %q", got)
	}
	if context.JobIsKnown(999) {
		t.Error("unknown job reported as known")
	}
}

func TestAdditiveRenderJobMessageBranches(t *testing.T) {
	context := newTestListenContext()
	context.NoEmoji = true
	tests := []struct {
		name     string
		subtype  int
		job      w_api.WingJobMessage
		contains string
		terminal bool
	}{
		{"start", w_api.MessageSubtype_System_Job_JobStart, w_api.WingJobMessage{}, "Start.", false},
		{"ordinary message", w_api.MessageSubtype_System_Job_JobMessage, w_api.WingJobMessage{Message: "working"}, "working", false},
		{"progress-like message", w_api.MessageSubtype_System_Job_JobMessage, w_api.WingJobMessage{Message: "[1] 2 out of 3"}, "[1] 2 out of 3", false},
		{"progress", w_api.MessageSubtype_System_Job_JobProgress, w_api.WingJobMessage{Completed: 2, Total: 3}, "2 out of 3", false},
		{"end", w_api.MessageSubtype_System_Job_JobEnd, w_api.WingJobMessage{}, "Done.", true},
		{"abort", w_api.MessageSubtype_System_Job_JobAbort, w_api.WingJobMessage{}, "Aborted.", true},
		{"error", w_api.MessageSubtype_System_Job_JobError, w_api.WingJobMessage{Message: "bad"}, "Error: bad", true},
		{"unknown", -1, w_api.WingJobMessage{}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			text, terminal := renderJobMessage(context, tc.job, tc.subtype)
			if !strings.Contains(text, tc.contains) || terminal != tc.terminal {
				t.Errorf("renderJobMessage() = %q, %v", text, terminal)
			}
		})
	}
}

func TestAdditiveLooksLikeProgress(t *testing.T) {
	tests := []struct {
		message string
		want    bool
	}{
		{"[job] 1 out of 2", true},
		{"1 out of 2 [job]", false},
		{"[job] complete", false},
		{"plain message", false},
	}
	for _, tc := range tests {
		if got := looksLikeProgress(tc.message); got != tc.want {
			t.Errorf("looksLikeProgress(%q) = %v, want %v", tc.message, got, tc.want)
		}
	}
}

func TestAdditiveJobProgressListenerBranches(t *testing.T) {
	context := newTestListenContext()
	if done, err := JobProgressListener(context, nil, 0); err != nil || !done {
		t.Fatalf("empty completion check = %v, %v", done, err)
	}
	context.JobStart(1)
	if done, err := JobProgressListener(context, nil, 0); err != nil || done {
		t.Fatalf("pending completion check = %v, %v", done, err)
	}
	if done, err := JobProgressListener(context, &w_api.WingSystemMessage{Type: w_api.MessageType_System_Server}, 0); err != nil || done {
		t.Fatalf("non-job message = %v, %v", done, err)
	}
	if _, err := JobProgressListener(context, &w_api.WingSystemMessage{Type: w_api.MessageType_System_Job, Data: `{`}, 0); err == nil {
		t.Fatal("malformed job message unexpectedly succeeded")
	}

	untracked := w_api.WingJobMessage{JobId: 2, Message: "failed", ResultJson: `{"ok":false}`}
	data, _ := json.Marshal(untracked)
	done, err := JobProgressListener(context, &w_api.WingSystemMessage{
		Type: w_api.MessageType_System_Job, Subtype: w_api.MessageSubtype_System_Job_JobError, Data: string(data),
	}, 0)
	if err != nil || done {
		t.Fatalf("untracked terminal message = %v, %v", done, err)
	}
	context.JobStart(2)
	if !context.IsJobFinished(2) || context.JobResult(2) != untracked.ResultJson {
		t.Fatal("completion received before tracking was not retained")
	}

	finished := w_api.WingJobMessage{JobId: 1, ResultJson: `{"ok":true}`}
	data, _ = json.Marshal(finished)
	done, err = JobProgressListener(context, &w_api.WingSystemMessage{
		Type: w_api.MessageType_System_Job, Subtype: w_api.MessageSubtype_System_Job_JobEnd, Data: string(data),
	}, 0)
	if err != nil || !done || context.JobResult(1) != finished.ResultJson {
		t.Fatalf("tracked terminal message = %v, %v, %q", done, err, context.JobResult(1))
	}
}

func TestAdditiveSystemMessagePrinterBranches(t *testing.T) {
	context := newTestListenContext()
	if done, err := SystemMessagePrinter(context, nil, 0); done || err != nil {
		t.Fatalf("nil message = %v, %v", done, err)
	}
	tests := []w_api.WingSystemMessage{
		{Type: w_api.MessageType_System_AdapterConnection, Data: `{}`},
		{Type: w_api.MessageType_System_AdapterList, Data: `{}`},
		{Type: w_api.MessageType_System_Capture, Data: `{}`},
		{Type: w_api.MessageType_System_Job, Data: `{}`},
		{Type: w_api.MessageType_System_Lock, Data: `{}`},
		{Type: w_api.MessageType_System_Config, Data: `{}`},
		{Type: w_api.MessageType_System_Server, Data: `ready`},
	}
	for _, message := range tests {
		if done, err := SystemMessagePrinter(context, &message, 1); done || err != nil {
			t.Errorf("type %d = %v, %v", message.Type, done, err)
		}
	}
	bad := w_api.WingSystemMessage{Type: w_api.MessageType_System_Job, Data: `{`}
	if _, err := SystemMessagePrinter(context, &bad, 1); err == nil {
		t.Fatal("malformed nested message unexpectedly succeeded")
	}
}

func TestAdditiveCaptureModeLinkType(t *testing.T) {
	original := w_pcapng.LT_SilabsDebugChannel
	if got := linkTypeForCaptureMode(original, ""); got != original {
		t.Errorf("default link type = %v", got)
	}
	if got := linkTypeForCaptureMode(original, "other"); got != original {
		t.Errorf("unknown capture mode link type = %v", got)
	}
	if got := linkTypeForCaptureMode(original, "wisun"); got != w_pcapng.LT_FifteenFourNoFCS {
		t.Errorf("wisun link type = %v", got)
	}
}

func TestAdditiveReadInputLineAndEOF(t *testing.T) {
	original := terminalInput
	terminalInput = bufio.NewReader(strings.NewReader("first\r\nsecond\n"))
	t.Cleanup(func() { terminalInput = original })

	input := make(chan string, 3)
	readInput(input)
	var got []string
	for line := range input {
		got = append(got, line)
	}
	if strings.Join(got, ",") != "first,second" {
		t.Errorf("readInput() = %#v", got)
	}
}

func TestAdditiveSetupSystemListenerWithLocalWebsocket(t *testing.T) {
	send := make(chan struct{})
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer connection.Close()
		<-send
		message := w_api.WingSystemMessage{Type: w_api.MessageType_System_Server, Data: "ready"}
		_ = connection.WriteJSON(message)
	}))
	defer server.Close()

	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmtSscanfPort(portText, &port); err != nil {
		t.Fatal(err)
	}
	original := baseUrl
	SetBaseURL(host, port)
	defer func() { baseUrl = original }()

	seen := make(chan w_api.WingSystemMessage, 1)
	context, err := SetupSystemListener(func(context *WebsocketListenContext, message *w_api.WingSystemMessage, _ int) (bool, error) {
		if message != nil {
			context.allJobsAdded = true
			seen <- *message
			return true, nil
		}
		return false, nil
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	close(send)

	select {
	case message := <-seen:
		if message.Data != "ready" {
			t.Errorf("message = %#v", message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("listener did not process local websocket message")
	}
	select {
	case <-context.DoneChannel:
	case <-time.After(2 * time.Second):
		t.Fatal("listener did not finish")
	}
	_ = context.Connection.Close()
}

func TestAdditiveSetupSystemListenerRejectsNonWebsocket(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no websocket", http.StatusBadRequest)
	}))
	defer server.Close()
	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmtSscanfPort(portText, &port); err != nil {
		t.Fatal(err)
	}
	original := baseUrl
	SetBaseURL(host, port)
	defer func() { baseUrl = original }()
	if _, err := SetupSystemListener(SystemMessagePrinter, true); err == nil {
		t.Fatal("non-websocket endpoint unexpectedly connected")
	}
}

func fmtSscanfPort(text string, port *int) (int, error) {
	return fmt.Sscanf(text, "%d", port)
}
