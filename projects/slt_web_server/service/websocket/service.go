/*******************************************************************************
 * @file
 * @brief Registration of WebSocket clients and delivery of service messages.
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

package websocket

import (
	"encoding/json"
	"log"
	"slt/slt_web_server/api/presenter"

	"github.com/gofiber/contrib/websocket"

	"sync"
)

type client struct {
	isClosing bool
	mu        sync.Mutex
}

var clients = make(map[*websocket.Conn]*client)
var clientsMu sync.RWMutex
var connectionsOnce sync.Once
var register = make(chan *websocket.Conn)
var unregister = make(chan *websocket.Conn)

type Service interface {
	RegisterConnection(c *websocket.Conn)
}

type service struct {
}

func NewService() Service {
	connectionsOnce.Do(func() { go runConnections() })
	return &service{}
}

func runConnections() {
	for {
		select {
		case connection := <-register:
			clientsMu.Lock()
			clients[connection] = &client{}
			clientsMu.Unlock()
			log.Println("connection registered", connection.Params("id", ""))

		case connection := <-unregister:
			clientsMu.Lock()
			delete(clients, connection)
			clientsMu.Unlock()
			log.Println("connection unregistered", connection.Params("id", ""))
		}
	}
}

func (s *service) RegisterConnection(c *websocket.Conn) {
	defer func() {
		unregister <- c
		c.Close()
	}()

	register <- c

	var (
		mt  int
		msg []byte
		err error
	)
	for {
		if mt, msg, err = c.ReadMessage(); err != nil {
			log.Println("read:", err)
			break
		}
		log.Printf("recv: %s", msg)

		clientsMu.RLock()
		state := clients[c]
		clientsMu.RUnlock()
		if state == nil {
			continue
		}
		state.mu.Lock()
		err = c.WriteMessage(mt, msg)
		state.mu.Unlock()
		if err != nil {
			log.Println("write:", err)
			break
		}
	}
}

func SendMessageToClient(clientID string, message presenter.WebSocketMessage) {
	data, err := json.MarshalIndent(message, "", " ")
	if err != nil {
		log.Println("Error marshaling websocket message:", err)
		return
	}
	clientsMu.RLock()
	defer clientsMu.RUnlock()
	for connection, c := range clients {
		// If clientID is empty, send to all clients; otherwise only send to matching clientID
		if clientID != "" && connection.Params("id") != clientID {
			continue
		}
		log.Println("sending message to client", connection.Params("id"), string(data))
		go func(connection *websocket.Conn, c *client) { // send to each client in parallel so we don't block on a slow client
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.isClosing {
				return
			}
			if err := connection.WriteMessage(websocket.TextMessage, data); err != nil {
				c.isClosing = true
				log.Println("write error:", err)

				connection.WriteMessage(websocket.CloseMessage, []byte{})
				connection.Close()
				unregister <- connection
			}
		}(connection, c)
	}
}
