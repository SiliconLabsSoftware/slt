/*******************************************************************************
 * @file
 * @brief Tests byte-slice hash round trips and rejection of malformed hashes.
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

package w_go

import (
	"strings"
	"testing"
)

func TestHashBytesRoundTrip(t *testing.T) {
	data := []byte("wing hash input")
	hash := HashBytes(data)
	if !strings.HasPrefix(hash, supportedHashType+"-") {
		t.Fatalf("HashBytes() = %q, want %q prefix", hash, supportedHashType+"-")
	}
	match, err := HashBytesMatch(data, hash)
	if err != nil {
		t.Fatalf("HashBytesMatch() error = %v", err)
	}
	if !match {
		t.Error("HashBytesMatch() did not match the source data")
	}
	match, err = HashBytesMatch([]byte("different"), hash)
	if err != nil {
		t.Fatalf("HashBytesMatch(different) error = %v", err)
	}
	if match {
		t.Error("HashBytesMatch() matched different data")
	}
}

func TestHashBytesMatchRejectsMalformedHashes(t *testing.T) {
	for _, hash := range []string{"", "sha256", "unknown-00", "sha256-not-hex", "sha256-aa-bb"} {
		t.Run(hash, func(t *testing.T) {
			if _, err := HashBytesMatch([]byte("data"), hash); err == nil {
				t.Errorf("HashBytesMatch() accepted malformed hash %q", hash)
			}
		})
	}
}
