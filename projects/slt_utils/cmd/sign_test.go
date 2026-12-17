/*******************************************************************************
 * @file
 * @brief Tests signing a file with a private key.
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
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	slttestlib "slt/slt_test_lib"
	"software.sslmate.com/src/go-pkcs12"
)

func TestSignCommand(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	payloadPath := filepath.Join(tempDir, "payload.bin")
	if err := os.WriteFile(payloadPath, []byte("sign command test payload"), 0600); err != nil {
		t.Fatalf("write payload: %v", err)
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate private key: %v", err)
	}
	certificateTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "sign-command-test"},
		NotBefore:    time.Unix(0, 0),
		NotAfter:     time.Unix(4102444800, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	certificateDER, err := x509.CreateCertificate(
		rand.Reader,
		certificateTemplate,
		certificateTemplate,
		&privateKey.PublicKey,
		privateKey,
	)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	certificate, err := x509.ParseCertificate(certificateDER)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}

	const password = "test-password"
	pkcs12Data, err := pkcs12.Encode(rand.Reader, privateKey, certificate, nil, password)
	if err != nil {
		t.Fatalf("encode PKCS12 certificate: %v", err)
	}
	certificatePath := filepath.Join(tempDir, "certificate.p12")
	if err := os.WriteFile(certificatePath, pkcs12Data, 0600); err != nil {
		t.Fatalf("write PKCS12 certificate: %v", err)
	}

	oldTargetFile, oldCertificate, oldPassword, oldVerify := signTargetFile, pkcs12Cert, certPw, verify
	t.Cleanup(func() {
		signTargetFile, pkcs12Cert, certPw, verify = oldTargetFile, oldCertificate, oldPassword, oldVerify
	})
	signTargetFile = payloadPath
	pkcs12Cert = certificatePath
	certPw = password
	verify = true

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	oldStdout := os.Stdout
	os.Stdout = writePipe
	t.Cleanup(func() {
		os.Stdout = oldStdout
		_ = readPipe.Close()
		_ = writePipe.Close()
	})

	signCmd.Run(signCmd, nil)

	if err := writePipe.Close(); err != nil {
		t.Fatalf("close stdout pipe: %v", err)
	}
	output, err := io.ReadAll(readPipe)
	if err != nil {
		t.Fatalf("read command output: %v", err)
	}

	got := string(output)
	if !strings.Contains(got, "The resulted signature:\n") {
		t.Errorf("missing signature output: %q", got)
	}
	if !strings.Contains(got, "Signature verified ok") {
		t.Errorf("missing verification output: %q", got)
	}
}
