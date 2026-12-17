/*******************************************************************************
 * @file
 * @brief Tests decoding of OAuth token responses with variable timestamp formats.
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
	"encoding/json"
	"testing"
	"time"
)

func TestTokenResponse_UnmarshalJSON_IssuedAtFormats(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
		wantInt int64
	}{
		{
			name:    "integer issued_at",
			body:    `{"access_token":"a","issued_at":1700000000000}`,
			wantInt: 1700000000000,
		},
		{
			name:    "string issued_at",
			body:    `{"access_token":"a","issued_at":"1700000000000"}`,
			wantInt: 1700000000000,
		},
		{
			name:    "float issued_at truncates",
			body:    `{"access_token":"a","issued_at":1.7e12}`,
			wantInt: 1700000000000,
		},
		{
			name: "null issued_at",
			body: `{"access_token":"a","issued_at":null}`,
		},
		{
			name: "missing issued_at",
			body: `{"access_token":"a"}`,
		},
		{
			name: "empty string issued_at",
			body: `{"access_token":"a","issued_at":""}`,
		},
		{
			name:    "non-numeric string issued_at",
			body:    `{"access_token":"a","issued_at":"nope"}`,
			wantErr: true,
		},
		{
			name:    "bogus JSON",
			body:    `not json`,
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r TokenResponse
			err := json.Unmarshal([]byte(tc.body), &r)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.wantErr && r.IssuedAt != tc.wantInt {
				t.Errorf("IssuedAt = %d, want %d", r.IssuedAt, tc.wantInt)
			}
		})
	}
}

func TestTokenResponse_ToToken_DefaultsIssuedAt(t *testing.T) {
	start := time.Now().UnixMilli()
	r := &TokenResponse{AccessToken: "x"}
	tok := r.ToToken()
	if tok.AccessToken != "x" {
		t.Errorf("AccessToken = %q, want x", tok.AccessToken)
	}
	if tok.IssuedAt < start {
		t.Errorf("IssuedAt should default to >= now, got %d (< %d)", tok.IssuedAt, start)
	}
	if tok.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}
}

func TestTokenResponse_ToToken_PreservesIssuedAt(t *testing.T) {
	r := &TokenResponse{
		AccessToken:      "a",
		RefreshToken:     "r",
		TokenType:        "Bearer",
		Scope:            "api refresh_token",
		ID:               "id",
		InstanceURL:      "https://x",
		IssuedAt:         12345,
		SfdcCommunityID:  "c-id",
		SfdcCommunityURL: "https://c",
		Signature:        "sig",
	}
	tok := r.ToToken()
	if tok.IssuedAt != 12345 {
		t.Errorf("IssuedAt = %d, want 12345", tok.IssuedAt)
	}
	if tok.RefreshToken != "r" || tok.Scope != "api refresh_token" || tok.Signature != "sig" {
		t.Errorf("fields not preserved: %+v", tok)
	}
}

func TestParseFlexibleInt64_BadInput(t *testing.T) {
	_, err := parseFlexibleInt64(json.RawMessage(`{}`))
	if err == nil {
		t.Error("object input should error")
	}
	n, err := parseFlexibleInt64(nil)
	if err != nil || n != 0 {
		t.Fatalf("nil raw = (%d,%v), want (0,nil)", n, err)
	}
}
