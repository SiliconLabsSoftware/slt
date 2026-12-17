/*******************************************************************************
 * @file
 * @brief Streaming of direct capture packets into link-specific output.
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
	"net/url"
	"os"
	"os/signal"
	"runtime"
	"slt/wing/w_api"
	"slt/wing/w_capture"
	"slt/wing/w_dch"
	"slt/wing/w_go"
	"slt/wing/w_pcapng"
	"time"

	"github.com/gorilla/websocket"
)

func linkTypeForCaptureMode(linkType w_pcapng.LinkType, captureMode string) w_pcapng.LinkType {
	if captureMode == "wisun" {
		return w_pcapng.LT_FifteenFourNoFCS
	}
	return linkType
}

func writePacketForCaptureMode(pcap *w_pcapng.PcapngOutput, linkType w_pcapng.LinkType, captureMode string, timestamp uint64, dm *w_dch.DebugMessage) {
	linkTypeActual := linkTypeForCaptureMode(linkType, captureMode)
	if captureMode == "" {
		pcap.WriteEnhancedPacketForLinkType(linkTypeActual, 0, timestamp, dm.Length(), dm.Length(), dm.Raw())
	} else {
		switch captureMode {

		case "wisun":
			bytes := dm.Payload()        // This is the raw debug message payload, which is the OTA packet...
			length := uint32(len(bytes)) // ... and the length.

			// Check for the weird encapsulation bytes that WSTK puts in
			if bytes[0] == 0xF8 || bytes[0] == 0xFC {
				bytes = bytes[1:]
				length -= 1
			}

			// 2 bytes length in wisun that we strip out.
			bytes = bytes[2:]
			length -= 2

			pcap.WriteEnhancedPacketForLinkType(linkTypeActual, 0, timestamp, length, length, bytes)

		}
	}
}

// Runs the direct capture from adapter into a file.
// If beQuiet is true, then nothing is printed out.
// Capture mode can currently be "" or "wisun"
func RunDirectCapture(adapterId string,
	outputFile string,
	printStatus bool,
	useRealTime bool,
	linkType w_pcapng.LinkType,
	captureMode string,
	maxEventCount int,
	forceClean bool) error {

	if printStatus {
		cm := ""
		if captureMode != "" {
			cm = fmt.Sprintf(", capture mode '%v'", captureMode)
		}
		fmt.Printf("Connecting to adapter %v for capturing%v...", adapterId, cm)
	}
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	m := make(map[string]string)
	m["adapterId"] = adapterId
	path := ReplaceArgumentsInUri(w_api.DirectCaptureURI, m)
	u := url.URL{Scheme: "ws", Host: HostAndPort(), Path: path}
	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}
	defer c.Close()

	done := make(chan struct{})

	pcap, err := w_pcapng.OutputToPcapNgFile(outputFile, forceClean)
	if err != nil {
		return err
	}
	err = pcap.WriteSectionHeaderBlock(runtime.GOARCH, runtime.GOOS, "wing")
	if err != nil {
		return err
	}

	linkTypeActual := linkTypeForCaptureMode(linkType, captureMode)

	err = pcap.WriteInterfaceDescriptionBlock(linkTypeActual, w_pcapng.SnapLenNoLimit, w_pcapng.TR_Nanoseconds, adapterId, "")
	if err != nil {
		return err
	}
	defer pcap.Close()

	dchBuffer := w_capture.CreateDchBuffer()

	go func() {
		defer close(done)
		cnt := 0
		referenceTime := uint64(time.Now().UnixNano())
		var firstTime uint64 = 0
		fmt.Printf("connection done! Capture started.\n")
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				fmt.Println("error:", err)
				return
			}

			data := dchBuffer.AppendAndFlush(0, message)

			if len(data) > 0 {
				for _, msg := range data {
					dm, err := w_dch.CreateDebugMessageFromRawPayload(msg.Data)
					if err != nil {
						fmt.Println("error:", err)
						return
					}
					timestamp := dm.Timestamp()
					if firstTime == 0 {
						firstTime = timestamp
					}
					if useRealTime {
						wstkDif := timestamp - firstTime
						timestamp = referenceTime + wstkDif
					}
					writePacketForCaptureMode(pcap, linkType, captureMode, timestamp, dm)
					cnt++
					if printStatus {
						fmt.Printf("\r%s totals: %d", w_go.ActivityIndicator(cnt), cnt)
					}
					if maxEventCount > 0 && cnt >= maxEventCount {
						fmt.Printf("\nMax event count %v reached.\n", maxEventCount)
						return
					}

				}

			}

		}
	}()

	for {
		select {
		case <-done:
			return nil

		case <-interrupt:

			// Cleanly close the connection by sending a close message and then
			// waiting (with timeout) for the server to close the connection.
			err := c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			if err != nil {
				fmt.Println("error: ", err)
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
