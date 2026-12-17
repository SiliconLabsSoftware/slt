/*******************************************************************************
 * @file
 * @brief Tests OAuth token form submission and refresh-token exchange.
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

package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestPostTokenForm_BadURL(t *testing.T) {
	_, _, err := postTokenForm(&OAuthConfig{BaseURL: ":bad-url:"}, url.Values{})
	if err == nil {
		t.Fatal("expected error from bad URL")
	}
}

func TestPostTokenForm_TransportError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	server.Close()

	_, _, err := postTokenForm(&OAuthConfig{BaseURL: server.URL + "/"}, url.Values{})
	if err == nil {
		t.Fatal("expected transport error")
	}
}

func TestPostTokenFormSuccess_GenericErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	_, err := postTokenFormSuccess(&OAuthConfig{BaseURL: server.URL + "/"}, url.Values{})
	if err == nil {
		t.Fatal("expected error on 500 response")
	}
}
