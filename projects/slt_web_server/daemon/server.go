/*******************************************************************************
 * @file
 * @brief Port selection, installation preflight, and HTTP application setup.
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
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slt/slt_web_server/api/handlers"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/api/routes"
	"slt/slt_web_server/service/auth"
	"slt/slt_web_server/service/distraction"
	"slt/slt_web_server/service/install"
	"slt/slt_web_server/service/websocket"
	"strconv"
	"strings"

	fiberWebSocket "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
)

var newInstallService = install.NewService
var newDistractionService = distraction.NewService
var newAuthService = auth.NewService

// activeInstallationPreflight prevents request handlers from reaching the
// string-only Util.SltDir compatibility API with malformed catalog data.
// Global daemon, authentication, distraction, and log-export endpoints do not
// operate on an installation and deliberately remain available for recovery.
func activeInstallationPreflight(c *fiber.Ctx) error {
	path := c.Path()
	if strings.HasPrefix(path, "/api/auth/") || path == "/api/distractions" || path == "/api/logs/export" ||
		(c.Method() == fiber.MethodGet && path == "/api/running") {
		return c.Next()
	}

	if _, err := utilAPI.ResolveActiveSltDir(); err != nil {
		err = fmt.Errorf("resolve active SLT installation: %w", err)
		return c.Status(fiber.StatusServiceUnavailable).JSON(presenter.PkgErrorResponse(err))
	}
	return c.Next()
}

//go:embed public/*
var embedDirPublic embed.FS

func getOpenPort(host string, portNumber int) (int, error) {
	var err error
	for range 1000 {
		if portNumber > 65535 {
			log.Printf("port %v out of range (>65535), starting at 1049 \n", strconv.Itoa(portNumber))
			portNumber = 1049
		}

		port := ":" + strconv.Itoa(portNumber)

		ln, err := listenPort("tcp", host+port)
		if err != nil {
			log.Printf("cannot listen on port %v with error: %v \n", port, err)
			portNumber += 50
			continue
		}

		err = closePort(ln)
		if err != nil {
			err = fmt.Errorf("could not stop listening on port %v with error: %v", port, err)
			return 0, err
		}
		return portNumber, nil
	}

	err = errors.New("could not find an open port to listen to")
	log.Println(err)
	return 0, err
}

func createApp() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "SLT Web Server",
	})
	app.Use(cors.New())

	// WebSocket middleware and route must come before static and SPA handlers
	app.Use("/ws", func(c *fiber.Ctx) error {
		// IsWebSocketUpgrade returns true if the client
		// requested upgrade to the WebSocket protocol.
		if fiberWebSocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	websocketService := websocket.NewService()
	app.Get("/ws/:id", handlers.Socket(websocketService))

	app.Use("/", filesystem.New(filesystem.Config{
		Root:       http.FS(embedDirPublic),
		PathPrefix: "/public",
		Browse:     false,
		Index:      "index.html",
	}))
	// SPA history mode: serve index.html for all non-API, non-static routes
	app.Use(func(c *fiber.Ctx) error {
		// Skip API and static file routes
		if c.Path() == "/" ||
			c.Path() == "/index.html" ||
			c.Path() == "/favicon.ico" ||
			c.Path() == "/robots.txt" ||
			c.Path() == "/ws" ||
			c.Path() == "/ws/:id" ||
			c.Path() == "/api" ||
			(len(c.Path()) >= 5 && c.Path()[:5] == "/api/") {
			return c.Next()
		}
		// Serve embedded index.html for SPA routes
		file, err := embedDirPublic.Open("public/index.html")
		if err != nil {
			return fiber.ErrNotFound
		}
		defer file.Close()
		stat, _ := file.Stat()
		c.Response().Header.Set("Content-Type", "text/html")
		c.Response().Header.Set("Content-Length", fmt.Sprintf("%d", stat.Size()))
		_, err = io.Copy(c.Response().BodyWriter(), file)
		return err
	})
	app.Static("/", "public/")

	installService := newInstallService()
	distractionService := newDistractionService()
	authService := newAuthService()

	api := app.Group("/api")
	api.Use(activeInstallationPreflight)

	routes.InstallRouter(api, installService)
	routes.DistractionRouter(api, distractionService)
	authapi := api.Group("/auth")
	routes.AuthRouter(authapi, authService)
	return app
}
