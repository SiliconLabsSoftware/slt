/*******************************************************************************
 * @file
 * @brief Monitoring of capture interface events over WebSocket.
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

package w_rest

import (
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"slt/wing/w_api"
	"time"

	"github.com/gorilla/websocket"
)

func MonitorCaptureInterface(captureToken CiToken) error {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	m := make(map[string]string)
	m[w_api.CaptureInterfaceControlInput_captureToken] = string(captureToken)
	path := ReplaceArgumentsInUri(w_api.CaptureInterfaceControlURI, m)
	u := url.URL{Scheme: "ws", Host: HostAndPort(), Path: path}

	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}

	defer c.Close()

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				fmt.Println("close: ", err)
				return
			}
			// Print the message to terminal
			fmt.Printf(">> %s\n", message)
		}
	}()
	input := make(chan string, 1)
	go readInput(input)

	for {
		select {
		case <-done:
			return nil
		case line := <-input:
			err := c.WriteMessage(websocket.TextMessage, []byte(line))
			if err != nil {
				fmt.Println("error:", err)
				return err
			}

		case <-interrupt:

			// Cleanly close the connection by sending a close message and then
			// waiting (with timeout) for the server to close the connection.
			err := c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			if err != nil {
				fmt.Println("error:", err)
				return err
			}
			select {
			case <-done:
			case <-time.After(time.Second):
			}
			return nil
		}
	}

}
