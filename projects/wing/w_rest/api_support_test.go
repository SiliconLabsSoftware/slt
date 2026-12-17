/*******************************************************************************
 * @file
 * @brief Tests construction of REST endpoint URLs and substitution of URI arguments.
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

package w_rest

import (
	"strconv"
	"testing"

	"slt/wing/w_api"
)

func TestURLConstruction(t *testing.T) {
	original := baseUrl
	t.Cleanup(func() { baseUrl = original })
	SetBaseURL("127.0.0.1", 4321)

	if got, want := HostAndPort(), "127.0.0.1:4321"; got != want {
		t.Errorf("HostAndPort() = %q, want %q", got, want)
	}
	if got, want := GetBaseURL(), "http://127.0.0.1:4321"; got != want {
		t.Errorf("GetBaseURL() = %q, want %q", got, want)
	}
	if got, want := CreateSimpleURL("/api/status"), "http://127.0.0.1:4321/api/status"; got != want {
		t.Errorf("CreateSimpleURL() = %q, want %q", got, want)
	}
}

func TestReplaceArgumentsInUri(t *testing.T) {
	tests := []struct {
		name string
		uri  string
		args map[string]string
		want string
	}{
		{name: "empty arguments", uri: "/api/status", want: "/api/status"},
		{
			name: "multiple and repeated arguments",
			uri:  "/api/:adapterId/connect/:connectionId/:adapterId",
			args: map[string]string{
				"adapterId":    "440000001",
				"connectionId": "debug",
			},
			want: "/api/440000001/connect/debug/440000001",
		},
		{name: "unknown placeholder remains", uri: "/api/:known/:unknown", args: map[string]string{"known": "value"}, want: "/api/value/:unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReplaceArgumentsInUri(tt.uri, tt.args); got != tt.want {
				t.Errorf("ReplaceArgumentsInUri() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCreateURLWithArguments(t *testing.T) {
	original := baseUrl
	t.Cleanup(func() { baseUrl = original })
	SetBaseURL("localhost", w_api.Port)

	got := CreateURLWithArguments("/api/adapter/:id", map[string]string{"id": "adapter-1"})
	want := "http://localhost:" + strconv.Itoa(w_api.Port) + "/api/adapter/adapter-1"
	if got != want {
		t.Errorf("CreateURLWithArguments() = %q, want %q", got, want)
	}
}
