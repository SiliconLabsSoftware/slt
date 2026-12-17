/*******************************************************************************
 * @file
 * @brief WebSocket system event subscriptions and job progress reporting.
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
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"slt/wing/w_api"
	"slt/wing/w_go"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// Listens to system messages and runs processFunction.
// processFunction accepts message and message count, and returns
// true if it should quit, and false if not.
func SetupSystemListener(processFunction func(context *WebsocketListenContext, message *w_api.WingSystemMessage, count int) (bool, error), noEmoji bool) (*WebsocketListenContext, error) {

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	m := make(map[string]string)
	path := ReplaceArgumentsInUri(w_api.SystemURI, m)
	u := url.URL{Scheme: "ws", Host: HostAndPort(), Path: path}
	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, err
	}

	done := make(chan bool)
	wlc := WebsocketListenContext{
		Connection:           c,
		DoneChannel:          done,
		InterruptChannel:     interrupt,
		jobs:                 make(map[int]*string),
		completedJobs:        make(map[int]string),
		untrackedJobMessages: make(map[int][]string),
		NoEmoji:              noEmoji,
		allJobsAdded:         false,
	}

	// Start a goroutine to continuously read from the WebSocket and quit based on the processFunction.
	go listenWebSocket(c, &wlc, done, processFunction)

	return &wlc, nil
}

func listenWebSocket(c *websocket.Conn, wlc *WebsocketListenContext, done chan bool, processFunction func(context *WebsocketListenContext, message *w_api.WingSystemMessage, count int) (bool, error)) {
	defer close(done)
	msgChan := make(chan *w_api.WingSystemMessage)
	errChan := make(chan error)

	go func() {
		for {
			_, msgBytes, err := c.ReadMessage()
			if err != nil {
				errChan <- err
				return
			}
			var msg w_api.WingSystemMessage
			if err := json.Unmarshal(msgBytes, &msg); err != nil {
				errChan <- err
				return
			}
			msgChan <- &msg
		}
	}()

	messageCount := 0
	for {
		select {
		case msg := <-msgChan:
			shouldQuit, _ := processFunction(wlc, msg, messageCount)
			if shouldQuit && wlc.allJobsAdded {
				done <- true
				return
			}
		case <-time.After(1 * time.Second):
			shouldQuit, _ := processFunction(wlc, nil, messageCount)
			if shouldQuit && wlc.allJobsAdded {
				done <- true
				return
			}
		case err := <-errChan:
			fmt.Println("read error:", err)
			return
		}
		messageCount++
	}
}

func WaitOnSystemListener(context *WebsocketListenContext) {
	defer context.Connection.Close()

	context.allJobsAdded = true

	for {
		select {
		case <-context.DoneChannel:
			return

		case <-context.InterruptChannel:

			// Cleanly close the connection by sending a close message and then
			// waiting (with timeout) for the server to close the connection.
			err := context.Connection.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			if err != nil {
				fmt.Println("error:", err)
				return
			}
			select {
			case <-context.DoneChannel:
			case <-time.After(time.Second):
			}
			return
		}
	}
}

// Returns true if we're done, or false, if we should continue.
func SystemMessagePrinter(context *WebsocketListenContext, message *w_api.WingSystemMessage, count int) (shouldWeQuit bool, err error) {
	if message == nil {
		// nil message indicates periodic check for completion.
		return
	}
	fmt.Printf("=== #%d:  %d/%d ===\n", count, message.Type, message.Subtype)
	switch message.Type {
	case w_api.MessageType_System_AdapterConnection:
	case w_api.MessageType_System_AdapterList:
		var ad w_api.WingAdapter
		err = json.Unmarshal([]byte(message.Data), &ad)
		if err != nil {
			return
		}
		fmt.Println(ad)
	case w_api.MessageType_System_Capture:
		var ci w_api.WingCaptureMessage
		err = json.Unmarshal([]byte(message.Data), &ci)
		if err != nil {
			return
		}
		fmt.Println(ci)
	case w_api.MessageType_System_Job:
		var jm w_api.WingJobMessage
		err = json.Unmarshal([]byte(message.Data), &jm)
		if err != nil {
			return
		}
		fmt.Println(jm)
	case w_api.MessageType_System_Lock:
		var lm w_api.WingLockMessage
		err = json.Unmarshal([]byte(message.Data), &lm)
		if err != nil {
			return
		}
		fmt.Println(lm)
	case w_api.MessageType_System_Config:
		var lm w_api.WingConfigToken
		err = json.Unmarshal([]byte(message.Data), &lm)
		if err != nil {
			return
		}
		fmt.Println(lm)
	case w_api.MessageType_System_Server:
		fmt.Println(message.Data)
	}

	fmt.Printf("=== EOM %d ===\n", count)
	shouldWeQuit = false
	return
}

func JobProgressListener(context *WebsocketListenContext, message *w_api.WingSystemMessage, count int) (bool, error) {
	if message == nil {
		// nil message indicates periodic check for completion.
		return context.AreAllJobsFinished(), nil
	}
	if message.Type != w_api.MessageType_System_Job {
		return false, nil
	}

	var jobData w_api.WingJobMessage
	if err := json.Unmarshal([]byte(message.Data), &jobData); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return false, err
	}
	jobId := jobData.JobId

	msgText, isTerminal := renderJobMessage(context, jobData, message.Subtype)

	if !context.JobIsKnown(jobId) {
		if context.untrackedJobMessages[jobId] == nil {
			context.untrackedJobMessages[jobId] = []string{}
		}
		if msgText != "" {
			context.untrackedJobMessages[jobId] = append(context.untrackedJobMessages[jobId], msgText)
		}
		if isTerminal {
			context.completedJobs[jobId] = jobData.ResultJson
		}
		return false, nil
	}

	if msgText != "" {
		fmt.Println(msgText)
	}
	if isTerminal {
		context.JobFinish(jobId, jobData.ResultJson)
		return context.AreAllJobsFinished(), nil
	}
	return false, nil
}

func renderJobMessage(context *WebsocketListenContext, jobData w_api.WingJobMessage, subtype int) (string, bool) {
	switch subtype {
	case w_api.MessageSubtype_System_Job_JobStart:
		return fmt.Sprintf("%v Start.", w_go.EmojiWrench.Emoji(context.NoEmoji)), false
	case w_api.MessageSubtype_System_Job_JobMessage:
		msg := jobData.Message
		if looksLikeProgress(msg) {
			return fmt.Sprintf("%v%v", msg, "                                      "), false
		}
		return msg, false
	case w_api.MessageSubtype_System_Job_JobProgress:
		return fmt.Sprintf("%v %d out of %d", w_go.EmojiHourglass.Emoji(context.NoEmoji), jobData.Completed, jobData.Total), false
	case w_api.MessageSubtype_System_Job_JobEnd:
		return fmt.Sprintf("%v Done.", w_go.EmojiThumbsUp.Emoji(context.NoEmoji)), true
	case w_api.MessageSubtype_System_Job_JobAbort:
		return fmt.Sprintf("%v Aborted.", w_go.EmojiFail.Emoji(context.NoEmoji)), true
	case w_api.MessageSubtype_System_Job_JobError:
		return fmt.Sprintf("%v Error: %v", w_go.EmojiFail.Emoji(context.NoEmoji), jobData.Message), true
	default:
		return "", false
	}
}

func looksLikeProgress(msg string) bool {
	i1 := strings.Index(msg, "[")
	i2 := strings.Index(msg, "]")
	i4 := strings.Index(msg, "out of")
	return i1 != -1 && i2 != -1 && i4 != -1 && i4 > i2 && i2 > i1
}
