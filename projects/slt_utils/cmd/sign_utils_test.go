/*******************************************************************************
 * @file
 * @brief Tests creation and verification of cryptographic signatures.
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

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestCreateAndVerifySignatureWithDefaultKeys(t *testing.T) {
	payloadPath := filepath.Join(slttestlib.TempDir(t), "payload.bin")
	if err := os.WriteFile(payloadPath, []byte("slt_internal_utils signature test"), 0600); err != nil {
		t.Fatalf("write test payload: %v", err)
	}

	signature, err := createSignature(payloadPath, []byte(defaulPrivateKey))
	if err != nil {
		t.Fatalf("create signature: %v", err)
	}
	if signature == "" {
		t.Fatal("createSignature returned an empty signature")
	}

	if err := VerifySignature(signature, payloadPath, []byte(defaultPublicKey)); err != nil {
		t.Fatalf("verify signature: %v", err)
	}
}

func TestSigningRequiresExplicitKeys(t *testing.T) {
	payloadPath := filepath.Join(slttestlib.TempDir(t), "payload.bin")
	if err := os.WriteFile(payloadPath, []byte("signature test payload"), 0600); err != nil {
		t.Fatalf("write test payload: %v", err)
	}

	t.Run("nil private key", func(t *testing.T) {
		const want = "failed to decode PEM block containing private key"
		signature, err := createSignature(payloadPath, nil)
		if signature != "" || err == nil || err.Error() != want {
			t.Errorf("createSignature with nil key = (%q, %v), want empty signature and %q", signature, err, want)
		}
	})

	t.Run("nil public key", func(t *testing.T) {
		signature, err := createSignature(payloadPath, []byte(defaulPrivateKey))
		if err != nil {
			t.Fatalf("create signature: %v", err)
		}
		const want = "failed to decode PEM block containing public key"
		if err := VerifySignature(signature, payloadPath, nil); err == nil || err.Error() != want {
			t.Errorf("VerifySignature with nil key = %v, want %q", err, want)
		}
	})
}
