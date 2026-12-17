/*******************************************************************************
 * @file
 * @brief Synchronized retrieval and refresh of cached assets.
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
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"slt/slt_libs/logger"
)

const timestamp = ".timestamp"

// syncAsset func
// timestampDownloadURL overrides the remote timestamp URL; when empty, it is derived as assetURL + ".timestamp".
func (a *Assets) syncAsset(assetURL string, assetFilename string, timestampDownloadURL string) (bool, error) {
	var timestampURL = assetURL + timestamp
	if timestampDownloadURL != "" {
		timestampURL = timestampDownloadURL
	}
	var timestampFilename = assetFilename + timestamp
	var timestampLocal int64
	var timestampRemote int64
	var lockFilename = assetFilename + ".lock"

	unlockFunc, err := a.fileMutex.Lock(lockFilename)
	if err != nil {
		return false, err
	}
	defer a.cleanupLock(unlockFunc, lockFilename)

	if a.wing.PathExists(timestampFilename) && a.wing.PathExists(assetFilename) {
		buffer, err := a.system.OSReadFile(timestampFilename)
		if err != nil {
			return false, fmt.Errorf("error reading timestamp %s: %w", timestampFilename, err)
		}
		readLine := strings.TrimSpace(string(buffer))
		timestampLocal, err = strconv.ParseInt(readLine, 10, 64)
		if err != nil {
			return false, fmt.Errorf("error parsing timestamp %s, line: %s, error: %w", timestampFilename, readLine, err)
		}
	}
	if timestampLocal == 0 {
		err = a.wing.DownloadFileFromURL(timestampURL, timestampFilename, "")
		if err != nil {
			return false, fmt.Errorf("error downloading timestamp %s: %w", timestampURL, err)
		}
	} else {
		//now get the timestamp from remote (asset server metadata)
		resp, err := http.Get(timestampURL)
		if err != nil {
			return false, fmt.Errorf("error downloading timestamp %s: %w", timestampURL, err)
		}
		defer resp.Body.Close()
		body, err := a.system.IOReadAll(resp.Body)
		if err != nil {
			return false, fmt.Errorf("error reading timestamp %s: %w", timestampURL, err)
		}
		readLine := strings.TrimSuffix(string(body), "\n")
		timestampRemote, err = strconv.ParseInt(readLine, 10, 64)
		if err != nil {
			return false, fmt.Errorf("error parsing timestamp %s, line: %s, error: %w", timestampURL, readLine, err)
		}
	}
	if timestampLocal == 0 || timestampRemote > timestampLocal {
		if timestampLocal > 0 {
			timeStampFile, err := a.system.OSCreate(timestampFilename)
			if err != nil {
				return false, fmt.Errorf("error creating timestamp %s: %w", timestampFilename, err)
			}
			defer timeStampFile.Close()
			_, err = a.system.FileWriteString(timeStampFile, strconv.FormatInt(timestampRemote, 10))
			if err != nil {
				return false, fmt.Errorf("error writing timestamp %s: %w", timestampFilename, err)
			}
		}

		if a.wing.PathExists(assetFilename) {
			if err = a.system.OSRemove(assetFilename); err != nil {
				return false, err
			}
		}
		if err = a.wing.DownloadFileFromURL(assetURL, assetFilename, ""); err != nil {
			a.cleanupAssets(assetFilename)
			return false, fmt.Errorf("error downloading asset %s: %w", assetURL, err)
		}
		return true, nil
	}

	return false, nil
}

func (a *Assets) cleanupLock(unlock func(), lockFilename string) error {
	unlock()
	return a.system.OSRemove(lockFilename)
}

// manifestRefreshError distinguishes a failed connection from a payload that
// downloaded but could not be used (bad timestamp text, or a zip that will
// not extract).
type manifestRefreshError struct {
	connect bool
	err     error
}

func (e *manifestRefreshError) Error() string {
	return e.err.Error()
}

func (e *manifestRefreshError) Unwrap() error { return e.err }

func refreshFailureIsConnect(err error) bool {
	var refresh *manifestRefreshError
	if errors.As(err, &refresh) {
		return refresh.connect
	}
	return true
}

// syncZipAsset refreshes one manifest zip. assetURL is the URL to fetch.
// siteURL is the configured site shown to the user; it can differ from
// assetURL when a presigned download URL is used.
// A failed refresh leaves an existing extract in place and tells the user.
// The live zip, timestamp, and extract are replaced only after the new zip
// has been downloaded and extracted.
func (a *Assets) syncZipAsset(assetURL string, assetFilename string, timestampDownloadURL string, siteURL string) (string, error) {
	if siteURL == "" {
		siteURL = assetURL
	}
	targetDir := strings.TrimSuffix(assetFilename, filepath.Ext(assetFilename))

	unlockFunc, err := a.fileMutex.Lock(assetFilename + ".lock")
	if err != nil {
		return "", err
	}
	defer a.cleanupLock(unlockFunc, assetFilename+".lock")

	haveCache := a.wing.PathExists(targetDir)

	localTS, localErr := a.readLocalTimestamp(assetFilename)
	if localErr != nil {
		return a.finishRefreshFailure(siteURL, targetDir, haveCache, false, localErr)
	}

	remoteTS, remoteErr := a.fetchRemoteTimestamp(assetFilename, assetURL, timestampDownloadURL)
	if remoteErr != nil {
		return a.finishRefreshFailure(siteURL, targetDir, haveCache, refreshFailureIsConnect(remoteErr), remoteErr)
	}

	if localTS != 0 && remoteTS <= localTS {
		if haveCache {
			return targetDir, nil
		}
		if a.wing.PathExists(assetFilename) {
			if err = a.commitFetchedZip(assetFilename, targetDir); err != nil {
				return a.finishRefreshFailure(siteURL, targetDir, false, false, err)
			}
			return targetDir, nil
		}
	}

	partialZip := assetFilename + ".partial"
	if err = a.wing.DownloadFileFromURL(assetURL, partialZip, ""); err != nil {
		_ = a.system.OSRemove(partialZip)
		return a.finishRefreshFailure(siteURL, targetDir, haveCache, true, fmt.Errorf("error downloading asset %s: %w", assetURL, err))
	}

	if err = a.commitFetchedZip(partialZip, targetDir); err != nil {
		_ = a.system.OSRemove(partialZip)
		return a.finishRefreshFailure(siteURL, targetDir, haveCache, false, err)
	}
	if err = a.writeTimestamp(assetFilename+timestamp, remoteTS); err != nil {
		// The new manifest is already in place and usable. Only the record of
		// the refresh is missing, so the next run downloads it again.
		logger.LogError("manifest timestamp not saved for %s: %v", siteURL, err)
		fmt.Fprintf(os.Stderr, "Error connecting to remote at %s. Some packages may be stale.\n", siteURL)
	}
	return targetDir, nil
}

func (a *Assets) readLocalTimestamp(assetFilename string) (int64, error) {
	tsPath := assetFilename + timestamp
	if !a.wing.PathExists(tsPath) {
		return 0, nil
	}
	buffer, err := a.system.OSReadFile(tsPath)
	if err != nil {
		return 0, fmt.Errorf("error reading timestamp %s: %w", tsPath, err)
	}
	line := strings.TrimSpace(string(buffer))
	if line == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing timestamp %s, line: %s, error: %w", tsPath, line, err)
	}
	return value, nil
}

func (a *Assets) fetchRemoteTimestamp(assetFilename string, assetURL string, timestampDownloadURL string) (int64, error) {
	timestampURL := assetURL + timestamp
	if timestampDownloadURL != "" {
		timestampURL = timestampDownloadURL
	}
	tmpPath := assetFilename + timestamp + ".partial"
	if err := a.wing.DownloadFileFromURL(timestampURL, tmpPath, ""); err != nil {
		_ = a.system.OSRemove(tmpPath)
		return 0, &manifestRefreshError{
			connect: true,
			err:     fmt.Errorf("error downloading timestamp %s: %w", timestampURL, err),
		}
	}
	defer a.system.OSRemove(tmpPath)

	buffer, err := a.system.OSReadFile(tmpPath)
	if err != nil {
		return 0, &manifestRefreshError{
			connect: false,
			err:     fmt.Errorf("error reading timestamp %s: %w", timestampURL, err),
		}
	}
	line := strings.TrimSpace(string(buffer))
	value, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return 0, &manifestRefreshError{
			connect: false,
			err:     fmt.Errorf("error parsing timestamp %s, line: %s, error: %w", timestampURL, line, err),
		}
	}
	return value, nil
}

// commitFetchedZip extracts zipPath into a side directory and swaps every
// top-level directory in the archive into the cache only after unzip succeeds.
// targetDir's filename-derived directory must be present because callers use
// it as the asset's entry point.
func (a *Assets) commitFetchedZip(zipPath string, targetDir string) error {
	stageParent := targetDir + ".stage"
	_ = a.system.OSRemoveAll(stageParent)
	if err := a.wing.EnsureDirectory(stageParent); err != nil {
		return err
	}
	if err := a.wing.Unzip(zipPath, stageParent); err != nil {
		_ = a.system.OSRemoveAll(stageParent)
		return err
	}
	entries, err := a.system.OSReadDir(stageParent)
	if err != nil {
		_ = a.system.OSRemoveAll(stageParent)
		return err
	}

	type stagedEntry struct {
		staged string
		live   string
		backup string
	}
	parentDir := filepath.Dir(targetDir)
	primaryName := filepath.Base(targetDir)
	var primary *stagedEntry
	siblings := make([]stagedEntry, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		live := filepath.Join(parentDir, entry.Name())
		staged := stagedEntry{
			staged: filepath.Join(stageParent, entry.Name()),
			live:   live,
			backup: live + ".bak",
		}
		if entry.Name() == primaryName {
			primary = &staged
			continue
		}
		siblings = append(siblings, staged)
	}
	if primary == nil {
		_ = a.system.OSRemoveAll(stageParent)
		return fmt.Errorf("unzip: expected folder %q missing in %s", primaryName, zipPath)
	}
	entriesToCommit := make([]stagedEntry, 0, 1+len(siblings))
	entriesToCommit = append(entriesToCommit, *primary)
	entriesToCommit = append(entriesToCommit, siblings...)

	backedUp := make([]stagedEntry, 0, len(entriesToCommit))
	for _, entry := range entriesToCommit {
		if !a.wing.PathExists(entry.live) {
			continue
		}
		_ = a.system.OSRemoveAll(entry.backup)
		if err := a.system.OSRename(entry.live, entry.backup); err != nil {
			for i := len(backedUp) - 1; i >= 0; i-- {
				_ = a.system.OSRename(backedUp[i].backup, backedUp[i].live)
			}
			_ = a.system.OSRemoveAll(stageParent)
			return err
		}
		backedUp = append(backedUp, entry)
	}

	promoted := make([]stagedEntry, 0, len(entriesToCommit))
	for _, entry := range entriesToCommit {
		if err := a.system.OSRename(entry.staged, entry.live); err != nil {
			for i := len(promoted) - 1; i >= 0; i-- {
				_ = a.system.OSRemoveAll(promoted[i].live)
			}
			for i := len(backedUp) - 1; i >= 0; i-- {
				_ = a.system.OSRename(backedUp[i].backup, backedUp[i].live)
			}
			_ = a.system.OSRemoveAll(stageParent)
			return err
		}
		promoted = append(promoted, entry)
	}
	_ = a.system.OSRemoveAll(stageParent)
	for _, entry := range backedUp {
		_ = a.system.OSRemoveAll(entry.backup)
	}

	liveZip := strings.TrimSuffix(zipPath, ".partial")
	if liveZip == zipPath {
		return nil
	}
	backupZip := liveZip + ".bak"
	if a.wing.PathExists(liveZip) {
		_ = a.system.OSRemove(backupZip)
		if err := a.system.OSRename(liveZip, backupZip); err != nil {
			return err
		}
		if err := a.system.OSRename(zipPath, liveZip); err != nil {
			_ = a.system.OSRename(backupZip, liveZip)
			return err
		}
		_ = a.system.OSRemove(backupZip)
		return nil
	}
	return a.system.OSRename(zipPath, liveZip)
}

func (a *Assets) writeTimestamp(path string, value int64) error {
	file, err := a.system.OSCreate(path)
	if err != nil {
		return fmt.Errorf("error creating timestamp %s: %w", path, err)
	}
	defer file.Close()
	_, err = a.system.FileWriteString(file, strconv.FormatInt(value, 10))
	if err != nil {
		return fmt.Errorf("error writing timestamp %s: %w", path, err)
	}
	return nil
}

func (a *Assets) finishRefreshFailure(siteURL string, targetDir string, haveCache bool, connect bool, cause error) (string, error) {
	logger.LogError("manifest refresh failed for %s: %v", siteURL, cause)
	line := fmt.Sprintf("Unable to load packages from remote at %s", siteURL)
	if connect {
		line = fmt.Sprintf("Unable to connect to remote at %s", siteURL)
	}
	if haveCache {
		line += ". Showing packages from previously loaded data"
		fmt.Fprintln(os.Stderr, line)
		return targetDir, nil
	}
	fmt.Fprintln(os.Stderr, line)
	return "", cause
}

func (a *Assets) cleanupAssets(assetFilename string) error {
	folder := strings.TrimSuffix(assetFilename, filepath.Ext(assetFilename))
	err := a.system.OSRemove(assetFilename)
	if err != nil {
		logger.LogError("cleanupAssets error removing asset file: %s; %v", assetFilename, err)
		return err
	}
	err = a.system.OSRemove(folder)
	if err != nil {
		logger.LogError("cleanupAssets error removing asset folder: %s; %v", folder, err)
		return err
	}
	err = a.system.OSRemove(assetFilename + timestamp)
	if err != nil {
		logger.LogError("cleanupAssets error removing asset timestamp: %s; %v", assetFilename+timestamp, err)
		return err
	}
	return nil
}
