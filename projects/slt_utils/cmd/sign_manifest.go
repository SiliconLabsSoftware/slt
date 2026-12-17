/*******************************************************************************
 * @file
 * @brief Updating archive hashes in package manifests.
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
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/util"
	"slt/wing/w_go"

	"github.com/spf13/cobra"
)

const silabsSignature string = "silabs"

var (
	manifestFile string
	wingAPI      util.WingGoAPI
)

var signManifestCmd = &cobra.Command{
	Use:   "sign-manifest",
	Short: "Update archive hashes in manifest file",
	Long: `Update archive hashes in manifest file. This command will add a 
signed hash for each archive in the manifest where the url is relative and 
the archive binary is found relative to the manifest file.`,
	Run: func(cmd *cobra.Command, args []string) {
		privateKeyBytes, publicKeyBytes, err := keysFromPkcsCert(pkcs12Cert, certPw)
		if err != nil {
			cobra.CheckErr(err)
		}
		err = signManifest(manifestFile, privateKeyBytes, publicKeyBytes)
		if err != nil {
			cobra.CheckErr(err)
		}
	},
}

func init() {
	wingAPI = util.NewWingGoAPI()
	rootCmd.AddCommand(signManifestCmd)
	signManifestCmd.Flags().StringVarP(&manifestFile, "manifest", "m", "", "manifest file (required).")
	signManifestCmd.Flags().StringVarP(&pkcs12Cert, "cert", "c", "", "PKCS12 certificate file (optional).")
	signManifestCmd.Flags().StringVarP(&certPw, "password", "p", "", "PKCS12 certificate password (optional).")
	signManifestCmd.MarkFlagRequired("manifest")
}

func getPackages(data []byte) ([]metadata.Package, error) {
	var pkgs []metadata.Package
	if err := json.Unmarshal(data, &pkgs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON data: %w", err)
	}
	return pkgs, nil
}

func getArchiveManifestFromZip(zipFile string) ([]metadata.Package, error) {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open zip file: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		if strings.HasSuffix(f.Name, "archive-manifest.json") {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("failed to open file in zip: %w", err)
			}
			defer rc.Close()

			data, err := io.ReadAll(rc)
			if err != nil {
				return nil, fmt.Errorf("failed to read file content: %w", err)
			}
			return getPackages(data)
		}
	}

	return nil, nil
}

func getArchiveManifest(manifestZip string) (string, error) {
	manifestPath, err := filepath.Abs(manifestZip)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path of manifest file: %w", err)
	}
	manifestDir := filepath.Dir(manifestPath)

	err = wingAPI.Unzip(manifestZip, manifestDir)
	if err != nil {
		return "", fmt.Errorf("failed to unzip manifest file: %w", err)
	}
	archiveManifestFile := filepath.Join(manifestDir, "manifest/archive-manifest.json")
	if _, err := os.Stat(archiveManifestFile); os.IsNotExist(err) {
		return "", fmt.Errorf("archive-manifest.json file not found in zip: %w", err)
	}
	return archiveManifestFile, nil
}

func copyFile(src string, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.Chmod(dst, srcInfo.Mode())
}

func signManifest(manifestFile string, privateKeyBytes []byte, publicKeyBytes []byte) error {
	var originalZipFile string
	var pkgsRaw []metadata.Package
	var err error

	manifestPath, err := filepath.Abs(manifestFile)
	if err != nil {
		return fmt.Errorf("failed to get absolute path of manifest file: %w", err)
	}
	manifestDir := filepath.Dir(manifestPath)

	if strings.HasSuffix(manifestFile, ".zip") {
		originalZipFile = manifestFile
		manifestFile, err = getArchiveManifest(manifestFile)
		if err != nil {
			return fmt.Errorf("failed to get manifest file from zip: %w", err)
		}
		defer os.RemoveAll(filepath.Join(manifestDir, "manifest"))
	}
	manifestData, err := os.ReadFile(manifestFile)
	if err != nil {
		return fmt.Errorf("read binary data: %w", err)
	}
	pkgsRaw, err = getPackages(manifestData)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON data: %w", err)
	}
	for i, pkgRaw := range pkgsRaw {
		if pkgRaw.Archives != nil {
			for j, archive := range pkgRaw.Archives {
				if archive.URL != "" && !strings.HasPrefix(archive.URL, "http") {
					archivePath := filepath.Join(manifestDir, archive.URL)
					if _, err := os.Stat(archivePath); os.IsNotExist(err) {
						continue
					}
					signature, err := createSignature(filepath.Join(manifestDir, archive.URL), privateKeyBytes)
					if err != nil {
						return fmt.Errorf("failed to create signature: %w", err)
					}
					pkgsRaw[i].Archives[j].Signature = silabsSignature + "-" + signature
				}
			}
		}
	}
	updatedManifestData, err := json.MarshalIndent(pkgsRaw, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated manifest data: %w", err)
	}
	if err := os.WriteFile(manifestFile, updatedManifestData, 0644); err != nil {
		return fmt.Errorf("failed to write updated manifest file: %w", err)
	}
	if originalZipFile != "" {
		tempDir := filepath.Join(manifestDir, "manifesttemp/manifest")
		if err := os.MkdirAll(tempDir, 0755); err != nil {
			return fmt.Errorf("failed to create temporary directory: %w", err)
		}
		defer os.RemoveAll(filepath.Dir(tempDir))

		copyFile(filepath.Join(manifestDir, "manifest/archive-manifest.json"), filepath.Join(tempDir, "archive-manifest.json"))
		copyFile(filepath.Join(manifestDir, "manifest/conan-manifest.json"), filepath.Join(tempDir, "conan-manifest.json"))

		err = w_go.Zip(filepath.Dir(tempDir), filepath.Join(manifestDir, "manifest.zip"))
		if err != nil {
			return fmt.Errorf("failed to zip manifest file: %w", err)
		}
	}
	fmt.Printf("Manifest signed: %s\n", manifestFile)
	fmt.Printf("Public Key: %s\n", string(publicKeyBytes))
	return nil
}

func signManifest2(manifestFile string, privateKeyBytes []byte) error {
	var pkgsRaw []metadata.Package
	var err error

	if strings.HasSuffix(manifestFile, ".zip") {
		pkgsRaw, err = getArchiveManifestFromZip(manifestFile)
		if err != nil {
			return fmt.Errorf("failed to get manifest from zip file: %w", err)
		}
	} else {
		manifestData, err := os.ReadFile(manifestFile)
		if err != nil {
			return fmt.Errorf("read binary data: %w", err)
		}
		pkgsRaw, err = getPackages(manifestData)
		if err != nil {
			return fmt.Errorf("failed to unmarshal JSON data: %w", err)
		}
	}

	manifestPath, err := filepath.Abs(manifestFile)
	if err != nil {
		return fmt.Errorf("failed to get absolute path of manifest file: %w", err)
	}
	manifestDir := filepath.Dir(manifestPath)

	for i, pkgRaw := range pkgsRaw {
		if pkgRaw.Archives != nil {
			for j, archive := range pkgRaw.Archives {
				if archive.URL != "" && !strings.HasPrefix(archive.URL, "http") {
					archivePath := filepath.Join(manifestDir, archive.URL)
					if _, err := os.Stat(archivePath); os.IsNotExist(err) {
						continue
					}
					signature, err := createSignature(filepath.Join(manifestDir, archive.URL), privateKeyBytes)
					if err != nil {
						return fmt.Errorf("failed to create signature: %w", err)
					}
					pkgsRaw[i].Archives[j].Signature = "silabs-" + signature
				}
			}
		}
	}
	updatedManifestData, err := json.MarshalIndent(pkgsRaw, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated manifest data: %w", err)
	}
	if err := os.WriteFile(manifestFile+".signed", updatedManifestData, 0644); err != nil {
		return fmt.Errorf("failed to write updated manifest file: %w", err)
	}
	fmt.Printf("Updated manifest file: %s\n", manifestFile)
	return nil
}
