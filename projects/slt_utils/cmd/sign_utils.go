/*******************************************************************************
 * @file
 * @brief Creation and verification of cryptographic signatures.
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
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"reflect"
)

func createSignature(targetFileName string, privateKeyBytes []byte) (string, error) {
	payload, err := os.ReadFile(targetFileName)
	if err != nil {
		return "", fmt.Errorf("read binary data: %w", err)
	}

	hash := sha256.Sum256(payload)

	privateBlock, _ := pem.Decode(privateKeyBytes)
	if privateBlock == nil || privateBlock.Type != "PRIVATE KEY" {
		return "", fmt.Errorf("failed to decode PEM block containing private key")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(privateBlock.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key type: %w", err)
	}

	if _, ok := privateKey.(*rsa.PrivateKey); !ok {
		return "", fmt.Errorf("invalid key type: %s", reflect.TypeOf(privateKey))
	}

	signatureRaw, err := rsa.SignPSS(rand.Reader, privateKey.(*rsa.PrivateKey), crypto.SHA256, hash[:], nil)
	if err != nil {
		return "", fmt.Errorf("signing error: %w", err)
	}

	signature := base64.StdEncoding.EncodeToString(signatureRaw)
	return signature, nil
}

func VerifySignature(signature string, targetFileName string, publicKeyBytes []byte) error {
	payload, err := os.ReadFile(targetFileName)
	if err != nil {
		return err
	}

	hash := sha256.Sum256(payload)

	publicBlock, _ := pem.Decode(publicKeyBytes)
	if publicBlock == nil || publicBlock.Type != "PUBLIC KEY" {
		return fmt.Errorf("failed to decode PEM block containing public key")
	}

	publicKey, err := x509.ParsePKIXPublicKey(publicBlock.Bytes)
	if err != nil {
		return fmt.Errorf("parse cert: %s", err)
	}

	if _, ok := publicKey.(*rsa.PublicKey); !ok {
		return fmt.Errorf("invalid key type: %s", reflect.TypeOf(publicKey))
	}

	signatureDecoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}

	err = rsa.VerifyPSS(publicKey.(*rsa.PublicKey), crypto.SHA256, hash[:], signatureDecoded, nil)
	if err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}

	return nil
}
