/*******************************************************************************
 * @file
 * @brief Storage of authentication data and restricted manifest remotes.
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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"slt/slt_core/metadata"
	"slt/slt_libs/util"
)

const (
	keyringService          = "slt-oauth"
	keyringUserAccessToken  = "access_token"
	keyringUserRefreshToken = "refresh_token"
)

var (
	utilAPI      util.UtilAPI
	authJSONPath string
	lockFilePath string
	removeFile   = os.Remove
	writeFile    = os.WriteFile
)

// AuthData represents the structure stored in auth.json
// Since there's always 1 user with 1:1 token mapping, we use a single flattened structure
type AuthData struct {
	// Token metadata (non-sensitive)
	TokenType            string    `json:"token_type,omitempty"`
	Scope                string    `json:"scope,omitempty"`
	ID                   string    `json:"id,omitempty"`
	InstanceURL          string    `json:"instance_url,omitempty"`
	IssuedAt             int64     `json:"issued_at,omitempty"`
	SfdcCommunityID      string    `json:"sfdc_community_id,omitempty"`
	SfdcCommunityURL     string    `json:"sfdc_community_url,omitempty"`
	Signature            string    `json:"signature,omitempty"`
	TokenUpdatedAt       time.Time `json:"token_updated_at,omitempty"`
	RefreshTokenLastUsed time.Time `json:"refresh_token_last_used,omitempty"`

	// User info
	UserID        string    `json:"user_id,omitempty"`
	Email         string    `json:"email,omitempty"`
	FirstName     string    `json:"first_name,omitempty"`
	LastName      string    `json:"last_name,omitempty"`
	UserUpdatedAt time.Time `json:"user_updated_at,omitempty"`

	// Restricted manifest remotes (from Salesforce or stored in auth.json). Resolved to presigned S3 URLs at sync time.
	ManifestRemotes []metadata.ManifestRemote `json:"manifest_remotes,omitempty"`
}

// InitAuthStorage initializes the auth storage system
func InitAuthStorage() error {
	// Initialize utilAPI if not already initialized
	if utilAPI == nil {
		utilAPI = util.NewUtilAPI()
	}

	// Authentication is one machine/user session shared by every installation.
	globalSltDir := utilAPI.GlobalSltDir()

	// Create the global SLT directory if it doesn't exist.
	if err := os.MkdirAll(globalSltDir, 0755); err != nil {
		return fmt.Errorf("failed to create .slt directory: %w", err)
	}

	// Set file paths
	authJSONPath = filepath.Join(globalSltDir, "auth.json")
	lockFilePath = filepath.Join(globalSltDir, "auth.lock")

	return nil
}

// readAuthData reads auth data from JSON file with file locking
func readAuthData() (*AuthData, error) {
	if authJSONPath == "" {
		if err := InitAuthStorage(); err != nil {
			return nil, err
		}
	}

	// Acquire lock
	unlockFunc, err := utilAPI.FileMutexLock(lockFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire lock: %w", err)
	}
	defer utilAPI.FileMutexUnlock(unlockFunc, lockFilePath)

	// Check if file exists
	if _, err := os.Stat(authJSONPath); os.IsNotExist(err) {
		return &AuthData{}, nil
	}

	// Read file
	data, err := os.ReadFile(authJSONPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read auth.json: %w", err)
	}

	// Unmarshal JSON
	var authData AuthData
	if len(data) > 0 {
		if err := json.Unmarshal(data, &authData); err != nil {
			return nil, fmt.Errorf("failed to parse auth.json: %w", err)
		}
	}

	return &authData, nil
}

// writeAuthData writes auth data to JSON file with file locking and atomic write
func writeAuthData(data *AuthData) error {
	if authJSONPath == "" {
		if err := InitAuthStorage(); err != nil {
			return err
		}
	}

	// Acquire lock
	unlockFunc, err := utilAPI.FileMutexLock(lockFilePath)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	defer utilAPI.FileMutexUnlock(unlockFunc, lockFilePath)

	// Marshal JSON
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal auth data: %w", err)
	}

	// Write to temporary file first (atomic write)
	tempPath := authJSONPath + ".tmp"
	if err := writeFile(tempPath, jsonData, 0600); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Set permissions on temp file (os.WriteFile should set them, but ensure they're correct)
	if err := os.Chmod(tempPath, 0600); err != nil {
		os.Remove(tempPath) // Clean up on error
		// On Windows, chmod might not work the same way, but we still try
		// Only fail on non-Windows where permissions are critical
		if runtime.GOOS != "windows" {
			return fmt.Errorf("failed to set temp file permissions: %w", err)
		}
	}

	// Atomic rename
	if err := os.Rename(tempPath, authJSONPath); err != nil {
		os.Remove(tempPath) // Clean up temp file on error
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	// Explicitly set permissions after rename (Windows may not preserve permissions)
	// This ensures permissions are correct even if rename changed them
	if err := os.Chmod(authJSONPath, 0600); err != nil {
		// On Windows, chmod might not work the same way, but we still try
		// Only fail on non-Windows where permissions are critical
		if runtime.GOOS != "windows" {
			return fmt.Errorf("failed to set file permissions: %w", err)
		}
	}

	return nil
}

// GetRestrictedManifestRemotes returns manifest remotes stored in auth.json (restricted sources).
// These are populated from the Salesforce userContentAccess API after login.
// When an ephemeral session is active the in-memory list is returned instead
// (fetched once at --token-file bootstrap time) and auth.json is not read.
func GetRestrictedManifestRemotes() ([]metadata.ManifestRemote, error) {
	if HasEphemeralSession() {
		return getEphemeralRemotes(), nil
	}
	data, err := readAuthData()
	if err != nil {
		return nil, err
	}
	if data == nil || len(data.ManifestRemotes) == 0 {
		return nil, nil
	}
	return data.ManifestRemotes, nil
}

// SaveRestrictedManifestRemotes persists restricted manifest remotes to auth.json.
// Returns an error in ephemeral mode: writing disk state would defeat the purpose.
func SaveRestrictedManifestRemotes(remotes []metadata.ManifestRemote) error {
	if HasEphemeralSession() {
		return fmt.Errorf("refusing to persist restricted manifest remotes while an ephemeral session is active")
	}
	data, err := readAuthData()
	if err != nil {
		return fmt.Errorf("failed to read auth data: %w", err)
	}
	data.ManifestRemotes = remotes
	return writeAuthData(data)
}

// FetchAndSaveUserContentAccess calls the Salesforce userContentAccess API and
// persists the returned restricted manifest remotes to auth.json.
// This is a no-op in ephemeral mode; the bootstrap already populated the
// in-memory list.
func FetchAndSaveUserContentAccess() error {
	if HasEphemeralSession() {
		return nil
	}
	remotes, err := GetUserContentAccess()
	if err != nil {
		return fmt.Errorf("failed to fetch user content access: %w", err)
	}
	if len(remotes) == 0 {
		return nil
	}
	if err := SaveRestrictedManifestRemotes(remotes); err != nil {
		return fmt.Errorf("failed to save restricted manifest remotes: %w", err)
	}
	return nil
}

// deleteAuthData deletes the auth.json file
func deleteAuthData() error {
	if authJSONPath == "" {
		if err := InitAuthStorage(); err != nil {
			return err
		}
	}

	// Acquire lock
	unlockFunc, err := utilAPI.FileMutexLock(lockFilePath)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	defer utilAPI.FileMutexUnlock(unlockFunc, lockFilePath)

	// Remove file if it exists
	if _, err := os.Stat(authJSONPath); err == nil {
		if err := removeFile(authJSONPath); err != nil {
			return fmt.Errorf("failed to delete auth.json: %w", err)
		}
	}

	return nil
}
