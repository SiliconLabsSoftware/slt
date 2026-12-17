/*******************************************************************************
 * @file
 * @brief Tests updating archive hashes in package manifests.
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
	"archive/zip"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"slt/slt_core/metadata"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
	"software.sslmate.com/src/go-pkcs12"
)

type manifestWingAPI struct {
	util.WingGoAPI
	unzip func(string, string) error
}

func (api manifestWingAPI) Unzip(src, dst string) error {
	return api.unzip(src, dst)
}

func TestGetPackages(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		pkgs, err := getPackages([]byte(`[{"id":"example","installerType":"archive"}]`))
		if err != nil {
			t.Fatalf("getPackages() error = %v", err)
		}
		if len(pkgs) != 1 || pkgs[0].Id != "example" {
			t.Fatalf("getPackages() = %#v", pkgs)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		_, err := getPackages([]byte(`{`))
		assertManifestErrorContains(t, err, "failed to unmarshal JSON data")
	})
}

func TestGetArchiveManifestFromZip(t *testing.T) {
	t.Run("valid nested manifest", func(t *testing.T) {
		zipPath := filepath.Join(slttestlib.TempDir(t), "manifest.zip")
		writeManifestZip(t, zipPath, map[string][]byte{
			"manifest/archive-manifest.json": []byte(`[{"id":"zipped","installerType":"archive"}]`),
		})

		pkgs, err := getArchiveManifestFromZip(zipPath)
		if err != nil {
			t.Fatalf("getArchiveManifestFromZip() error = %v", err)
		}
		if len(pkgs) != 1 || pkgs[0].Id != "zipped" {
			t.Fatalf("getArchiveManifestFromZip() = %#v", pkgs)
		}
	})

	t.Run("manifest absent", func(t *testing.T) {
		zipPath := filepath.Join(slttestlib.TempDir(t), "manifest.zip")
		writeManifestZip(t, zipPath, map[string][]byte{"other.json": []byte(`[]`)})

		pkgs, err := getArchiveManifestFromZip(zipPath)
		if err != nil || pkgs != nil {
			t.Fatalf("getArchiveManifestFromZip() = %#v, %v; want nil, nil", pkgs, err)
		}
	})

	t.Run("invalid manifest JSON", func(t *testing.T) {
		zipPath := filepath.Join(slttestlib.TempDir(t), "manifest.zip")
		writeManifestZip(t, zipPath, map[string][]byte{
			"archive-manifest.json": []byte(`not-json`),
		})

		_, err := getArchiveManifestFromZip(zipPath)
		assertManifestErrorContains(t, err, "failed to unmarshal JSON data")
	})

	t.Run("invalid zip", func(t *testing.T) {
		zipPath := filepath.Join(slttestlib.TempDir(t), "invalid.zip")
		writeManifestFile(t, zipPath, "not a zip")

		_, err := getArchiveManifestFromZip(zipPath)
		assertManifestErrorContains(t, err, "failed to open zip file")
	})
}

func TestGetArchiveManifest(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		zipPath := filepath.Join(root, "bundle.zip")
		withManifestWingAPI(t, func(_ string, dst string) error {
			writeManifestFile(t, filepath.Join(dst, "manifest", "archive-manifest.json"), `[]`)
			return nil
		})

		got, err := getArchiveManifest(zipPath)
		if err != nil {
			t.Fatalf("getArchiveManifest() error = %v", err)
		}
		want := filepath.Join(root, "manifest", "archive-manifest.json")
		if got != want {
			t.Errorf("getArchiveManifest() = %q, want %q", got, want)
		}
	})

	t.Run("unzip error", func(t *testing.T) {
		withManifestWingAPI(t, func(string, string) error {
			return errors.New("simulated unzip failure")
		})

		_, err := getArchiveManifest(filepath.Join(slttestlib.TempDir(t), "bundle.zip"))
		assertManifestErrorContains(t, err, "failed to unzip manifest file")
	})

	t.Run("archive manifest missing", func(t *testing.T) {
		withManifestWingAPI(t, func(string, string) error { return nil })

		_, err := getArchiveManifest(filepath.Join(slttestlib.TempDir(t), "bundle.zip"))
		assertManifestErrorContains(t, err, "archive-manifest.json file not found in zip")
	})
}

func TestCopyFile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		src := filepath.Join(root, "source.bin")
		dst := filepath.Join(root, "destination.bin")
		writeManifestFile(t, src, "payload")

		if err := copyFile(src, dst); err != nil {
			t.Fatalf("copyFile() error = %v", err)
		}
		data, err := os.ReadFile(dst)
		if err != nil {
			t.Fatalf("read copied file: %v", err)
		}
		if string(data) != "payload" {
			t.Errorf("copied data = %q, want payload", data)
		}
	})

	t.Run("source missing", func(t *testing.T) {
		err := copyFile(filepath.Join(slttestlib.TempDir(t), "missing"), filepath.Join(slttestlib.TempDir(t), "out"))
		if err == nil {
			t.Fatal("copyFile() error = nil, want source-open error")
		}
	})

	t.Run("destination parent missing", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		src := filepath.Join(root, "source.bin")
		writeManifestFile(t, src, "payload")

		err := copyFile(src, filepath.Join(root, "missing", "out.bin"))
		if err == nil {
			t.Fatal("copyFile() error = nil, want destination-create error")
		}
	})
}

func TestSignManifestPlainFile(t *testing.T) {
	root := slttestlib.TempDir(t)
	manifestPath := filepath.Join(root, "archive-manifest.json")
	payloadPath := filepath.Join(root, "payload.bin")
	writeManifestFile(t, payloadPath, "signed payload")
	writeManifestJSON(t, manifestPath, []metadata.Package{
		{
			Id:            "local",
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{URL: "payload.bin"},
				{URL: "missing.bin"},
				{URL: "https://example.com/remote.zip"},
				{},
			},
		},
		{Id: "without-archives", InstallerType: "archive"},
	})

	output := captureManifestStdout(t, func() {
		if err := signManifest(manifestPath, []byte(defaulPrivateKey), []byte(defaultPublicKey)); err != nil {
			t.Fatalf("signManifest() error = %v", err)
		}
	})
	if !strings.Contains(output, "Manifest signed: "+manifestPath) ||
		!strings.Contains(output, "Public Key: "+defaultPublicKey) {
		t.Errorf("signManifest() output = %q", output)
	}

	pkgs := readManifestPackages(t, manifestPath)
	signature := strings.TrimPrefix(pkgs[0].Archives[0].Signature, silabsSignature+"-")
	if signature == pkgs[0].Archives[0].Signature || signature == "" {
		t.Fatalf("local archive signature = %q", pkgs[0].Archives[0].Signature)
	}
	if err := VerifySignature(signature, payloadPath, []byte(defaultPublicKey)); err != nil {
		t.Errorf("generated signature did not verify: %v", err)
	}
	for i, archive := range pkgs[0].Archives[1:] {
		if archive.Signature != "" {
			t.Errorf("skipped archive %d signature = %q, want empty", i+1, archive.Signature)
		}
	}
}

func TestSignManifestCommand(t *testing.T) {
	root := slttestlib.TempDir(t)
	manifestPath := filepath.Join(root, "archive-manifest.json")
	writeManifestJSON(t, manifestPath, []metadata.Package{})
	const password = "manifest-test-password"
	certificatePath := writeManifestCertificate(t, root, password)

	oldManifest, oldCertificate, oldPassword := manifestFile, pkcs12Cert, certPw
	t.Cleanup(func() {
		manifestFile, pkcs12Cert, certPw = oldManifest, oldCertificate, oldPassword
	})
	manifestFile = manifestPath
	pkcs12Cert = certificatePath
	certPw = password

	output := captureManifestStdout(t, func() {
		signManifestCmd.Run(signManifestCmd, nil)
	})
	if !strings.Contains(output, "Manifest signed: "+manifestPath) ||
		!strings.Contains(output, "Public Key: -----BEGIN PUBLIC KEY-----") {
		t.Errorf("sign-manifest command output = %q", output)
	}
}

func TestSignManifestErrors(t *testing.T) {
	t.Run("missing manifest", func(t *testing.T) {
		err := signManifest(filepath.Join(slttestlib.TempDir(t), "missing.json"), nil, nil)
		assertManifestErrorContains(t, err, "read binary data")
	})

	t.Run("invalid manifest JSON", func(t *testing.T) {
		path := filepath.Join(slttestlib.TempDir(t), "manifest.json")
		writeManifestFile(t, path, "not-json")

		err := signManifest(path, nil, nil)
		assertManifestErrorContains(t, err, "failed to unmarshal JSON data")
	})

	t.Run("invalid private key", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		path := filepath.Join(root, "manifest.json")
		writeManifestFile(t, filepath.Join(root, "payload.bin"), "payload")
		writeManifestJSON(t, path, []metadata.Package{{
			Id:            "local",
			InstallerType: "archive",
			Archives:      []metadata.Archive{{URL: "payload.bin"}},
		}})

		err := signManifest(path, []byte("invalid key"), nil)
		assertManifestErrorContains(t, err, "failed to create signature")
	})

	t.Run("zip extraction fails", func(t *testing.T) {
		withManifestWingAPI(t, func(string, string) error {
			return errors.New("simulated unzip failure")
		})

		err := signManifest(filepath.Join(slttestlib.TempDir(t), "manifest.zip"), nil, nil)
		assertManifestErrorContains(t, err, "failed to get manifest file from zip")
	})
}

func TestSignManifestZip(t *testing.T) {
	root := slttestlib.TempDir(t)
	zipPath := filepath.Join(root, "input.zip")
	payloadPath := filepath.Join(root, "payload.bin")
	writeManifestFile(t, payloadPath, "zip workflow payload")

	withManifestWingAPI(t, func(_ string, dst string) error {
		writeManifestJSON(t, filepath.Join(dst, "manifest", "archive-manifest.json"), []metadata.Package{{
			Id:            "local",
			InstallerType: "archive",
			Archives:      []metadata.Archive{{URL: "payload.bin"}},
		}})
		writeManifestFile(t, filepath.Join(dst, "manifest", "conan-manifest.json"), `{}`)
		return nil
	})

	if err := signManifest(zipPath, []byte(defaulPrivateKey), []byte(defaultPublicKey)); err != nil {
		t.Fatalf("signManifest(zip) error = %v", err)
	}
	outputZip := filepath.Join(root, "manifest.zip")
	if _, err := os.Stat(outputZip); err != nil {
		t.Fatalf("output manifest zip was not created: %v", err)
	}
	pkgs, err := getArchiveManifestFromZip(outputZip)
	if err != nil {
		t.Fatalf("read output manifest zip: %v", err)
	}
	if len(pkgs) != 1 || !strings.HasPrefix(pkgs[0].Archives[0].Signature, silabsSignature+"-") {
		t.Fatalf("zipped packages = %#v", pkgs)
	}
	if _, err := os.Stat(filepath.Join(root, "manifest")); !os.IsNotExist(err) {
		t.Errorf("extracted manifest directory was not cleaned up: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "manifesttemp")); !os.IsNotExist(err) {
		t.Errorf("temporary manifest directory was not cleaned up: %v", err)
	}
}

func TestSignManifestZipTemporaryDirectoryError(t *testing.T) {
	root := slttestlib.TempDir(t)
	zipPath := filepath.Join(root, "input.zip")
	writeManifestFile(t, filepath.Join(root, "manifesttemp"), "blocks directory creation")

	withManifestWingAPI(t, func(_ string, dst string) error {
		writeManifestJSON(t, filepath.Join(dst, "manifest", "archive-manifest.json"), []metadata.Package{})
		writeManifestFile(t, filepath.Join(dst, "manifest", "conan-manifest.json"), `{}`)
		return nil
	})

	err := signManifest(zipPath, nil, nil)
	assertManifestErrorContains(t, err, "failed to create temporary directory")
}

func TestSignManifest2PlainFile(t *testing.T) {
	root := slttestlib.TempDir(t)
	manifestPath := filepath.Join(root, "archive-manifest.json")
	payloadPath := filepath.Join(root, "payload.bin")
	writeManifestFile(t, payloadPath, "second signing workflow")
	writeManifestJSON(t, manifestPath, []metadata.Package{{
		Id:            "mixed",
		InstallerType: "archive",
		Archives: []metadata.Archive{
			{URL: "payload.bin"},
			{URL: "missing.bin"},
			{URL: "http://example.com/remote.zip"},
			{},
		},
	}})

	output := captureManifestStdout(t, func() {
		if err := signManifest2(manifestPath, []byte(defaulPrivateKey)); err != nil {
			t.Fatalf("signManifest2() error = %v", err)
		}
	})
	if !strings.Contains(output, "Updated manifest file: "+manifestPath) {
		t.Errorf("signManifest2() output = %q", output)
	}

	pkgs := readManifestPackages(t, manifestPath+".signed")
	signature := strings.TrimPrefix(pkgs[0].Archives[0].Signature, silabsSignature+"-")
	if err := VerifySignature(signature, payloadPath, []byte(defaultPublicKey)); err != nil {
		t.Errorf("generated signature did not verify: %v", err)
	}
	for i, archive := range pkgs[0].Archives[1:] {
		if archive.Signature != "" {
			t.Errorf("skipped archive %d signature = %q, want empty", i+1, archive.Signature)
		}
	}
}

func TestSignManifest2Zip(t *testing.T) {
	root := slttestlib.TempDir(t)
	zipPath := filepath.Join(root, "manifest.zip")
	writeManifestFile(t, filepath.Join(root, "payload.bin"), "zip payload")
	manifestData := marshalManifestPackages(t, []metadata.Package{{
		Id:            "zipped",
		InstallerType: "archive",
		Archives:      []metadata.Archive{{URL: "payload.bin"}},
	}})
	writeManifestZip(t, zipPath, map[string][]byte{
		"manifest/archive-manifest.json": manifestData,
	})

	if err := signManifest2(zipPath, []byte(defaulPrivateKey)); err != nil {
		t.Fatalf("signManifest2(zip) error = %v", err)
	}
	pkgs := readManifestPackages(t, zipPath+".signed")
	if len(pkgs) != 1 || !strings.HasPrefix(pkgs[0].Archives[0].Signature, silabsSignature+"-") {
		t.Fatalf("signed zipped packages = %#v", pkgs)
	}
}

func TestSignManifest2Errors(t *testing.T) {
	t.Run("invalid zip", func(t *testing.T) {
		path := filepath.Join(slttestlib.TempDir(t), "invalid.zip")
		writeManifestFile(t, path, "not a zip")

		err := signManifest2(path, nil)
		assertManifestErrorContains(t, err, "failed to get manifest from zip file")
	})

	t.Run("missing manifest", func(t *testing.T) {
		err := signManifest2(filepath.Join(slttestlib.TempDir(t), "missing.json"), nil)
		assertManifestErrorContains(t, err, "read binary data")
	})

	t.Run("invalid manifest JSON", func(t *testing.T) {
		path := filepath.Join(slttestlib.TempDir(t), "manifest.json")
		writeManifestFile(t, path, "not-json")

		err := signManifest2(path, nil)
		assertManifestErrorContains(t, err, "failed to unmarshal JSON data")
	})

	t.Run("invalid private key", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		path := filepath.Join(root, "manifest.json")
		writeManifestFile(t, filepath.Join(root, "payload.bin"), "payload")
		writeManifestJSON(t, path, []metadata.Package{{
			Id:            "local",
			InstallerType: "archive",
			Archives:      []metadata.Archive{{URL: "payload.bin"}},
		}})

		err := signManifest2(path, []byte("invalid key"))
		assertManifestErrorContains(t, err, "failed to create signature")
	})

	t.Run("signed output cannot be created", func(t *testing.T) {
		path := filepath.Join(slttestlib.TempDir(t), "manifest.json")
		writeManifestJSON(t, path, []metadata.Package{})
		if err := os.Mkdir(path+".signed", 0700); err != nil {
			t.Fatalf("create blocking output directory: %v", err)
		}

		err := signManifest2(path, nil)
		assertManifestErrorContains(t, err, "failed to write updated manifest file")
	})
}

func withManifestWingAPI(t *testing.T, unzip func(string, string) error) {
	t.Helper()
	oldWingAPI := wingAPI
	t.Cleanup(func() {
		wingAPI = oldWingAPI
	})
	wingAPI = manifestWingAPI{WingGoAPI: oldWingAPI, unzip: unzip}
}

func writeManifestJSON(t *testing.T, path string, pkgs []metadata.Package) {
	t.Helper()
	data := marshalManifestPackages(t, pkgs)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatalf("create parent directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write manifest %s: %v", path, err)
	}
}

func marshalManifestPackages(t *testing.T, pkgs []metadata.Package) []byte {
	t.Helper()
	data, err := json.Marshal(pkgs)
	if err != nil {
		t.Fatalf("marshal manifest packages: %v", err)
	}
	return data
}

func writeManifestCertificate(t *testing.T, root, password string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(defaulPrivateKey))
	if block == nil {
		t.Fatal("decode default test private key")
	}
	keyValue, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("parse default test private key: %v", err)
	}
	privateKey, ok := keyValue.(*rsa.PrivateKey)
	if !ok {
		t.Fatalf("default test key type = %T, want *rsa.PrivateKey", keyValue)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "sign-manifest-test"},
		NotBefore:    time.Unix(0, 0),
		NotAfter:     time.Unix(4102444800, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	certificateDER, err := x509.CreateCertificate(
		rand.Reader,
		template,
		template,
		&privateKey.PublicKey,
		privateKey,
	)
	if err != nil {
		t.Fatalf("create test certificate: %v", err)
	}
	certificate, err := x509.ParseCertificate(certificateDER)
	if err != nil {
		t.Fatalf("parse test certificate: %v", err)
	}
	pkcs12Data, err := pkcs12.Encode(rand.Reader, privateKey, certificate, nil, password)
	if err != nil {
		t.Fatalf("encode test PKCS12 certificate: %v", err)
	}
	path := filepath.Join(root, "certificate.p12")
	if err := os.WriteFile(path, pkcs12Data, 0600); err != nil {
		t.Fatalf("write test PKCS12 certificate: %v", err)
	}
	return path
}

func writeManifestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatalf("create parent directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeManifestZip(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	zipFile, err := os.Create(path)
	if err != nil {
		t.Fatalf("create zip %s: %v", path, err)
	}
	writer := zip.NewWriter(zipFile)
	for name, contents := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := entry.Write(contents); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	if err := zipFile.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}
}

func readManifestPackages(t *testing.T, path string) []metadata.Package {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read manifest %s: %v", path, err)
	}
	pkgs, err := getPackages(data)
	if err != nil {
		t.Fatalf("decode manifest %s: %v", path, err)
	}
	return pkgs
}

func captureManifestStdout(t *testing.T, fn func()) string {
	t.Helper()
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

	fn()
	if err := writePipe.Close(); err != nil {
		t.Fatalf("close stdout writer: %v", err)
	}
	output, err := io.ReadAll(readPipe)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	return string(output)
}

func assertManifestErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want text %q", err, want)
	}
}
