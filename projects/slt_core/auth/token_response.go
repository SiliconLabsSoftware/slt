/*******************************************************************************
 * @file
 * @brief Decoding of OAuth token responses with variable timestamp formats.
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
	"fmt"
	"strconv"
	"time"
)

// TokenResponse is the decoded body of a Salesforce OAuth2 /token response.
// IssuedAt accepts either a JSON number or a JSON string.
type TokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
	Scope            string `json:"scope"`
	ID               string `json:"id"`
	InstanceURL      string `json:"instance_url"`
	IssuedAt         int64  `json:"-"`
	SfdcCommunityID  string `json:"sfdc_community_id"`
	SfdcCommunityURL string `json:"sfdc_community_url"`
	Signature        string `json:"signature"`

	// Error / ErrorDescription are set by the device-code polling endpoint
	// when it returns a non-terminal error like "authorization_pending".
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// tokenResponseWire is the on-the-wire shape used to decode issued_at as raw
// JSON before normalising it to int64 on TokenResponse.
type tokenResponseWire struct {
	AccessToken      string          `json:"access_token"`
	RefreshToken     string          `json:"refresh_token"`
	TokenType        string          `json:"token_type"`
	Scope            string          `json:"scope"`
	ID               string          `json:"id"`
	InstanceURL      string          `json:"instance_url"`
	IssuedAt         json.RawMessage `json:"issued_at"`
	SfdcCommunityID  string          `json:"sfdc_community_id"`
	SfdcCommunityURL string          `json:"sfdc_community_url"`
	Signature        string          `json:"signature"`
	Error            string          `json:"error"`
	ErrorDescription string          `json:"error_description"`
}

// UnmarshalJSON decodes the token response, accepting issued_at as either a
// JSON number or string.
func (t *TokenResponse) UnmarshalJSON(data []byte) error {
	var w tokenResponseWire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}

	t.AccessToken = w.AccessToken
	t.RefreshToken = w.RefreshToken
	t.TokenType = w.TokenType
	t.Scope = w.Scope
	t.ID = w.ID
	t.InstanceURL = w.InstanceURL
	t.SfdcCommunityID = w.SfdcCommunityID
	t.SfdcCommunityURL = w.SfdcCommunityURL
	t.Signature = w.Signature
	t.Error = w.Error
	t.ErrorDescription = w.ErrorDescription

	if len(w.IssuedAt) > 0 && string(w.IssuedAt) != "null" {
		v, err := parseFlexibleInt64(w.IssuedAt)
		if err != nil {
			return fmt.Errorf("parse issued_at %s: %w", string(w.IssuedAt), err)
		}
		t.IssuedAt = v
	}
	return nil
}

// parseFlexibleInt64 decodes raw JSON (number or string) into an int64.
// Floats are truncated.
func parseFlexibleInt64(raw json.RawMessage) (int64, error) {
	if len(raw) == 0 {
		return 0, nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return 0, err
		}
		if s == "" {
			return 0, nil
		}
		return strconv.ParseInt(s, 10, 64)
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, err
	}
	if i, err := n.Int64(); err == nil {
		return i, nil
	}
	f, err := n.Float64()
	if err != nil {
		return 0, err
	}
	return int64(f), nil
}

// ToToken converts the response into a stored *Token. IssuedAt falls back to
// the current time (ms) when the server omits it.
func (t *TokenResponse) ToToken() *Token {
	issued := t.IssuedAt
	if issued == 0 {
		issued = time.Now().UnixMilli()
	}
	return &Token{
		AccessToken:      t.AccessToken,
		RefreshToken:     t.RefreshToken,
		TokenType:        t.TokenType,
		Scope:            t.Scope,
		ID:               t.ID,
		InstanceURL:      t.InstanceURL,
		IssuedAt:         issued,
		SfdcCommunityID:  t.SfdcCommunityID,
		SfdcCommunityURL: t.SfdcCommunityURL,
		Signature:        t.Signature,
		UpdatedAt:        time.Now(),
	}
}
