/*******************************************************************************
 * @file
 * @brief Extraction of signing keys from PKCS certificates.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

//Package cmd implementation
package cmd

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"reflect"
	"strings"

	"software.sslmate.com/src/go-pkcs12"
)

func keysFromPkcsCert(certFile string, certPw string) ([]byte, []byte, error) {
	if certFile == "" || certPw == "" {
		return nil, nil, fmt.Errorf("PKCS12 certificate file and password are required")
	}
	pkcs12Data, err := os.ReadFile(certFile)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load PKCS12 certificate: %w", err)
	}
	if strings.HasPrefix(string(pkcs12Data), "-----BEGIN") {
		base64Enc := strings.ReplaceAll(string(pkcs12Data), "-----BEGIN CERTIFICATE-----", "")
		base64Enc = strings.ReplaceAll(base64Enc, "-----END CERTIFICATE-----", "")
		pkcs12Data, err = base64.StdEncoding.DecodeString(base64Enc)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode base64 encoded PKCS12 certificate: %w", err)
		}
	}
	key, cert, _, err := pkcs12.DecodeChain(pkcs12Data, certPw)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decode PKCS12 certificate: %w", err)
	}
	if cert == nil {
		return nil, nil, fmt.Errorf("failed to parse certificate from PKCS12 data")
	}
	if key == nil {
		return nil, nil, fmt.Errorf("failed to parse private key from PKCS12 data")
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, nil, fmt.Errorf("invalid private key type: %s", reflect.TypeOf(key))
	}
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(rsaKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	})
	if privateKeyPEM == nil {
		return nil, nil, fmt.Errorf("failed to encode private key to PEM format")
	}

	publicKeyBytes, err := x509.MarshalPKIXPublicKey(cert.PublicKey)
	if publicKeyBytes == nil {
		return nil, nil, fmt.Errorf("failed to parse public key from certificate")
	}
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return privateKeyPEM, publicKeyPEM, nil
}
