/*******************************************************************************
 * @file
 * @brief Selection of local and remote asset sources and cache destinations.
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

//Package assets implementation
package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slt/slt_libs/logger"
	"strings"
)

// SyncAssetByType func
func (a *Assets) SyncAssetByType(assetType string) (string, error) {
	val, err := a.util.GetConfigVal(assetType)
	if err != nil {
		return "", fmt.Errorf("error GetConfigVal %s: %w", assetType, err)
	}
	parsedURL, err := url.ParseRequestURI(val)
	if err != nil {
		return "", fmt.Errorf("error parsing url %s: %w", val, err)
	}
	switch parsedURL.Scheme {
	case "https", "http":
		target, err := a.prepareAssetPath(parsedURL.String())
		if err != nil {
			return "", err
		}

		if strings.HasSuffix(val, ".zip") {
			return a.syncZipAsset(val, target, "", val)
		}
		if _, err = a.syncAsset(val, target, ""); err != nil {
			return "", err
		}
		return target, nil
	case "file":
		cleanedName := parsedURL.Path
		if runtime.GOOS == "windows" {
			cleanedName = strings.TrimPrefix(cleanedName, "/")
		}
		return a.useLocalFile(cleanedName)
	}
	return a.useLocalFile(val)
}

// SyncAssetByURL syncs one manifest URL. assetURL is used for cache-path identity and zip detection
// (.zip suffix is taken from assetURL). downloadURL overrides the actual fetch URL (empty means use assetURL).
// timestampDownloadURL overrides the timestamp download URL (empty means derive from the download URL).
// When downloadURL is an https URL and assetURL is a non-HTTP logical id (e.g. mnfst:...), the HTTP download
// path is still used; cache paths remain derived from assetURL.
func (a *Assets) SyncAssetByURL(assetURL string, downloadURL string, timestampDownloadURL string) (string, error) {
	parsedAsset, err := url.ParseRequestURI(assetURL)
	if err != nil {
		return "", fmt.Errorf("error parsing url %s: %w", assetURL, err)
	}
	actualDownloadURL := assetURL
	if downloadURL != "" {
		actualDownloadURL = downloadURL
	}
	parsedRoute, err := url.ParseRequestURI(actualDownloadURL)
	if err != nil {
		return "", fmt.Errorf("error parsing download url %s: %w", actualDownloadURL, err)
	}
	switch parsedRoute.Scheme {
	case "https", "http":
		target, err := a.prepareAssetPath(parsedAsset.String())
		if err != nil {
			return "", err
		}
		if strings.HasSuffix(assetURL, ".zip") {
			return a.syncZipAsset(actualDownloadURL, target, timestampDownloadURL, assetURL)
		}
		_, err = a.syncAsset(actualDownloadURL, target, timestampDownloadURL)
		if err != nil {
			return "", err
		}
		return target, nil
	case "file":
		cleanedName := parsedRoute.Path
		if runtime.GOOS == "windows" {
			cleanedName = strings.TrimPrefix(cleanedName, "/")
		}
		return a.useLocalFile(cleanedName)
	}
	return a.useLocalFile(assetURL)
}

func (a *Assets) useLocalFile(filename string) (string, error) {
	fi, err := os.Stat(filename)
	if err != nil {
		return "", err
	}
	switch mode := fi.Mode(); {
	case mode.IsDir():
		return "", fmt.Errorf("%s error: path cannot be folder", filename)
	case mode.IsRegular():
		if strings.HasSuffix(filename, ".zip") {
			targetDir := filepath.Dir(filename)
			if err = a.wing.Unzip(filename, targetDir); err != nil {
				return "", err
			}
			zipFolder, err := a.wing.GetFolderFromZip(filename)
			if err != nil {
				return "", err
			}
			return filepath.Join(targetDir, zipFolder), nil
		} else {
			return filename, nil
		}
	default:
		return "", fmt.Errorf("%s error: wrong file mode - %s", filename, mode)
	}
}

func (a *Assets) prepareAssetPath(url string) (string, error) {
	// Normalize the URL/path to ensure consistent hashing
	//get dir from path
	name := filepath.Base(url)

	// Create the hash
	hash := sha256.Sum256([]byte(url))
	fullHash := hex.EncodeToString(hash[:])

	//take the first 16 chars for the hash
	hashPrefix := fullHash[:16]
	dirName := sanitizeFilename(hashPrefix)

	ret := filepath.Join(a.util.SltDir(), "assets", dirName)
	if a.system.OSIsNotExist(ret) {
		if err := a.system.OSMkdirAll(ret, os.ModePerm); err != nil {
			return "", fmt.Errorf("error creating asset directory %s: %w", ret, err)
		}
	}
	ret = filepath.Join(ret, name)
	logger.Log("prepareAssetPath: url: %s path: %s", url, ret)
	return ret, nil
}

// sanitizeFilename removes characters that are invalid in filenames
func sanitizeFilename(name string) string {
	// Remove invalid characters for file paths
	invalidChars := []string{"<", ">", ":", "\"", "/", "\\", "|", "?", "*"}
	result := name

	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "_")
	}

	// Limit the length to avoid excessively long filenames
	maxLen := 50
	if len(result) > maxLen {
		result = result[:maxLen]
	}

	return result
}
