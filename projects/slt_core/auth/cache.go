/*******************************************************************************
 * @file
 * @brief In-memory caching and invalidation of persisted login state.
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

import "sync"

// Process-scoped cache for the persisted-session path of GetAuth. The
// ephemeral path has its own in-memory store and does not use this cache.
//
// A populated cache holding a nil *Auth is a valid "no session" hit: the
// cost of confirming that is the same as loading a real session.
var (
	authCacheMu    sync.RWMutex
	authCacheValue *Auth
	authCacheValid bool
)

func getCachedAuth() (*Auth, bool) {
	authCacheMu.RLock()
	defer authCacheMu.RUnlock()
	return authCacheValue, authCacheValid
}

func setCachedAuth(a *Auth) {
	authCacheMu.Lock()
	defer authCacheMu.Unlock()
	authCacheValue = a
	authCacheValid = true
}

// ClearAuthCache forces the next GetAuth call to re-read from disk and the
// OS keyring. Called automatically by SaveAuth and DeleteAuth.
func ClearAuthCache() {
	authCacheMu.Lock()
	defer authCacheMu.Unlock()
	authCacheValue = nil
	authCacheValid = false
}
