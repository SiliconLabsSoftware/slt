/*******************************************************************************
 * @file
 * @brief Adapters for listener and process operations used by daemon lifecycle code.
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

/*
 Function wrappers to enable testing
*/

import (
	"net"
	"os"

	"github.com/gofiber/fiber/v2"
)

func listenPortWrapper(network string, address string) (net.Listener, error) {
	return net.Listen(network, address)
}

var listenPort = listenPortWrapper

func closePortWrapper(ln net.Listener) error {
	return ln.Close()
}

var closePort = closePortWrapper

func listenAppWrapper(app *fiber.App, addr string) error {
	return app.Listen(addr)
}

var listenApp = listenAppWrapper

func signalProcessWrapper(process *os.Process, sig os.Signal) error {
	return process.Signal(sig)
}

var signalProcess = signalProcessWrapper

func killProcessWrapper(process *os.Process) error {
	return process.Kill()
}
