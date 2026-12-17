/*******************************************************************************
 * @file
 * @brief Delivery of active installation changes to WebSocket clients.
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

package daemon

import (
	"context"
	"log"
	"strconv"
	"sync"
	"time"

	"slt/slt_libs/installations"
	"slt/slt_web_server/api/presenter"
)

// The daemon owns this subscription. Settings and installations remain unaware
// of HTTP/WebSocket transports. Startup retries allow malformed settings to be
// repaired while global recovery endpoints remain available.
// The existing event carries both active switches and ordered catalog-path
// changes, including deletion of an inactive installation.
func startInstallationEvents(global string, send func(string, presenter.WebSocketMessage)) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	ready := make(chan struct{})
	var readyOnce sync.Once
	instance := strconv.FormatInt(time.Now().UnixNano(), 10)
	go func() {
		defer close(done)
		for {
			if ctx.Err() != nil {
				return
			}
			source, err := installations.NewActiveCatalogService(global, global)
			if err == nil {
				unsubscribe, subscribeErr := source.SubscribeActiveChanges(func(change installations.ActiveInstallationChange) {
					if ctx.Err() != nil {
						return
					}
					send("", presenter.WebSocketMessage{
						Type: presenter.MessageTypeActiveInstallationChanged,
						Data: presenter.ActiveInstallationChanged{
							Active: change.Active, Paths: change.Paths,
							Generation: change.Generation, Instance: instance,
						},
						Timestamp: time.Now().UnixMilli(),
					})
				})
				if subscribeErr == nil {
					readyOnce.Do(func() { close(ready) })
					<-ctx.Done()
					unsubscribe()
					source.Close()
					return
				}
				source.Close()
				err = subscribeErr
			}
			log.Printf("Unable to subscribe to installation changes; retrying: %v", err)
			readyOnce.Do(func() { close(ready) })
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}()
	<-ready
	var once sync.Once
	return func() { once.Do(func() { cancel(); <-done }) }
}
