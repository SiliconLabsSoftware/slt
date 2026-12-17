/*******************************************************************************
 * @file
 * @brief Tests package operations against remote servers and local distribution files.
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

/*
Author: timotej.ecimovic@silabs.com
*/

package w_pkg

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	slttestlib "slt/slt_test_lib"
	"testing"
)

func TestBasicFunctionality(t *testing.T) {
	li, _ := ReadLocalInfo()
	if li == nil {
		t.Errorf("Local info should not be nil.")
	}
}

func TestRemoteServer(t *testing.T) {
	server := newDistroTestServer(t)
	setTestRootDistroURL(t, server.URL+"/distro.json")

	sites, distroURL, err := ReadRemoteInfo()
	if err != nil {
		t.Fatal(err)
	}
	if distroURL == nil || distroURL.String() != server.URL+"/distro.json" {
		t.Fatalf("unexpected distro URL: %v", distroURL)
	}
	if len(sites) != 1 || sites[0].Id != "test-site" {
		t.Fatalf("unexpected sites: %#v", sites)
	}
}

func TestLocalDistroFile(t *testing.T) {
	server := newDistroTestServer(t)
	distroPath := filepath.Join(slttestlib.TempDir(t), "distro.json")
	distro := fmt.Sprintf(`{"id":"local-test","featureLevel":0,"sites":[{"id":"test-site","featureLevel":0,"url":%q}]}`,
		server.URL+"/site.json")
	err := os.WriteFile(distroPath, []byte(distro), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	absPath, err := filepath.Abs(distroPath)
	if err != nil {
		t.Fatal(err)
	}

	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absPath),
	}
	setTestRootDistroURL(t, fileURL.String())

	sites, distroURL, err := ReadRemoteInfo()
	if err != nil {
		t.Fatal(err)
	}
	if distroURL == nil || distroURL.Scheme != "file" {
		t.Fatalf("expected file distro URL, got %v", distroURL)
	}
	if len(sites) != 1 || sites[0].Id != "test-site" {
		t.Fatalf("unexpected sites: %#v", sites)
	}
}

func newDistroTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/distro.json":
			_, _ = fmt.Fprintf(writer, `{"id":"remote-test","featureLevel":0,"sites":[{"id":"test-site","featureLevel":0,"url":%q}]}`,
				"http://"+request.Host+"/site.json")
		case "/site.json":
			_, _ = writer.Write([]byte(`{"id":"test-site","featureLevel":0,"packages":[]}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func setTestRootDistroURL(t *testing.T, distroURL string) {
	t.Helper()
	previous := GetRootDistroUrl()
	SetRootDistroUrl(distroURL)
	t.Cleanup(func() {
		SetRootDistroUrl(previous)
	})
}
