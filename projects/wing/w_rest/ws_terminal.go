/*******************************************************************************
 * @file
 * @brief Forwarding of terminal input and output over WebSocket.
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
	"bufio"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"slt/wing/w_api"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var terminalInput = bufio.NewReader(os.Stdin)

func readInput(input chan string) {
	for {
		text, err := terminalInput.ReadString('\n')
		text = strings.TrimRight(text, "\r\n") // Remove trailing newline characters // Outgoing framing is handled by the server
		if err != nil {
			close(input)
			return
		}
		input <- text
	}
}

func RunTerminal(adapterId string, connectionId string, commandsToSend []string, quitAfterCommands bool, quitAfterDuration time.Duration) error {
	fmt.Printf("Connecting to adapter %v, connection %v...\n", adapterId, connectionId)

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	m := make(map[string]string)
	m[w_api.TerminalInput_adapterId] = adapterId
	m[w_api.TerminalInput_connectionId] = connectionId
	path := ReplaceArgumentsInUri(w_api.TerminalURI, m)
	u := url.URL{Scheme: "ws", Host: HostAndPort(), Path: path}

	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}
	if len(commandsToSend) > 0 {
		for _, cmd := range commandsToSend {
			c.WriteMessage(websocket.TextMessage, []byte(cmd))
		}
	}
	defer c.Close()

	done := make(chan struct{})

	if quitAfterCommands {
		time.AfterFunc(quitAfterDuration, func() {
			interrupt <- os.Interrupt
		})
	}

	go func() {
		defer close(done)
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				fmt.Println(err)
				return
			}
			// Print the message to terminal
			fmt.Printf("%s", message)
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
			err := c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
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
