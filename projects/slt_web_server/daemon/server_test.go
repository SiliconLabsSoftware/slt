/*******************************************************************************
 * @file
 * @brief Tests port selection, installation preflight, and HTTP application setup.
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
	"bytes"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	golangWebSocket "golang.org/x/net/websocket"
	mock_util "slt/slt_libs/mocks/util"
)

func TestGetOpenPort(t *testing.T) {
	port := 57200
	ret, err := getOpenPort(localhost, port)
	assert.Nil(t, err)
	assert.Equal(t, port, ret)
}

func TestGetOpenPortIncrement(t *testing.T) {
	port := 48200
	ln, err := net.Listen("tcp", localhost+":"+strconv.Itoa(port))
	assert.Nil(t, err)
	ret, err := getOpenPort(localhost, port)
	ln.Close()
	assert.Nil(t, err)
	assert.Equal(t, port+50, ret)
}

func TestGetOpenPortOutOfRange(t *testing.T) {
	port := 70000
	ret, err := getOpenPort(localhost, port)
	assert.Nil(t, err)
	assert.Equal(t, 1049, ret)
}

func TestListenCouldNotStopError(t *testing.T) {
	port := 50200
	closePort = func(ln net.Listener) error {
		return errors.New("some close listen error")
	}
	t.Cleanup(cleanupTest)

	ret, err := getOpenPort(localhost, port)
	assert.Equal(t, "could not stop listening on port :"+strconv.Itoa(port)+" with error: some close listen error", err.Error())
	assert.Equal(t, 0, ret)
}

func TestListenNoOpenPortError(t *testing.T) {
	// All 1,000 probes fail deliberately; capture their expected diagnostics.
	var output bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(originalOutput) })

	port := 55200
	listenPort = func(network string, address string) (net.Listener, error) {
		return nil, errors.New("some listen error")
	}
	t.Cleanup(cleanupTest)

	ret, err := getOpenPort(localhost, port)
	assert.Equal(t, "could not find an open port to listen to", err.Error())
	assert.Equal(t, 0, ret)
	assert.Contains(t, output.String(), "could not find an open port to listen to")
}

func TestCreateAppListen(t *testing.T) {
	wg := sync.WaitGroup{}
	wg.Add(1)

	url := localhost + ":54200"
	app := createApp()
	assert.Equal(t, "SLT Web Server", app.Config().AppName)
	app.Get("/api/running", func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})
	app.Hooks().OnListen(func(listenData fiber.ListenData) error {
		defer wg.Done()
		return nil
	})

	go func() {
		listenApp(app, url)
	}()
	wg.Wait()
	resp, err := http.Get("http://" + url + "/api/running")
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	id := "123"
	ws, err := golangWebSocket.Dial(fmt.Sprintf("ws://%s/ws/%s", url, id), "", fmt.Sprintf("http://%s/%s", url, id))
	assert.Nil(t, err)
	err = ws.Close()
	assert.Nil(t, err)

	app.Shutdown()
}

func TestActiveInstallationPreflightRejectsMalformedCatalog(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ResolveActiveSltDir().Return("", errors.New("active must be non-empty"))

	originalUtilAPI := utilAPI
	utilAPI = utilMock
	t.Cleanup(func() { utilAPI = originalUtilAPI })

	app := fiber.New()
	app.Get("/api/locate", activeInstallationPreflight, func(c *fiber.Ctx) error {
		t.Fatal("request handler must not run after failed preflight")
		return nil
	})

	request := httptest.NewRequest(http.MethodGet, "/api/locate", nil)
	response, err := app.Test(request)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, response.StatusCode)
}
