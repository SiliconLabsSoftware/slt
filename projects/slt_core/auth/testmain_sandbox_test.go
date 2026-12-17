/*******************************************************************************
 * @file
 * @brief Tests authentication test isolation and use of a mock keyring.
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
	"errors"
	"fmt"
	"os"
	"testing"

	slttestlib "slt/slt_test_lib"

	"github.com/zalando/go-keyring"
)

func TestMain(m *testing.M) {
	keyring.MockInit()
	// go-keyring v0.2.6's OS providers reject an empty service without
	// accessing the credential store; the in-memory provider accepts it.
	if err := keyring.DeleteAll(""); err != nil {
		fmt.Fprintf(os.Stderr, "auth tests require an in-memory keyring: %v\n", err)
		os.Exit(1)
	}
	os.Exit(slttestlib.RunTests(m))
}

func TestKeyringIsMocked(t *testing.T) {
	const service, user, secret = "slt-test-keyring", "sentinel", "test-secret"
	t.Cleanup(keyring.MockInit)

	if err := keyring.Set(service, user, secret); err != nil {
		t.Fatalf("keyring.Set() error = %v", err)
	}
	if got, err := keyring.Get(service, user); err != nil || got != secret {
		t.Fatalf("keyring.Get() = %q, %v; want %q, nil", got, err, secret)
	}

	keyring.MockInit()
	if _, err := keyring.Get(service, user); !errors.Is(err, keyring.ErrNotFound) {
		t.Fatalf("sentinel should disappear when the in-memory keyring is reset; got %v", err)
	}
}
