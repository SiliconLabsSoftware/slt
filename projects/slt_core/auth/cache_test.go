/*******************************************************************************
 * @file
 * @brief Tests in-memory caching and invalidation of persisted login state.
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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
)

func TestIsLoggedIn_Predicate(t *testing.T) {
	tests := []struct {
		name string
		a    *Auth
		want bool
	}{
		{"nil auth", nil, false},
		{"nil token", &Auth{}, false},
		{"empty access token", &Auth{Token: &Token{}}, false},
		{"populated access token", &Auth{Token: &Token{AccessToken: "t"}}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsLoggedIn(tc.a))
		})
	}
}

func TestCurrentSessionIsLoggedIn_FollowsEphemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	assert.False(t, CurrentSessionIsLoggedIn(), "no session -> false")

	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "ephem"}})
	assert.True(t, CurrentSessionIsLoggedIn(), "ephemeral with token -> true")

	setEphemeralAuth(&Auth{Token: &Token{}})
	assert.False(t, CurrentSessionIsLoggedIn(), "ephemeral with empty token -> false")
}

// TestGetAuth_CachesPersistedResult proves cache short-circuits readAuthData:
// a bypass would fall through to the empty temp auth.json and return nil.
func TestGetAuth_CachesPersistedResult(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	sentinel := &Auth{Token: &Token{AccessToken: "cached"}}
	setCachedAuth(sentinel)

	got, err := GetAuth()
	assert.NoError(t, err)
	assert.Same(t, sentinel, got, "GetAuth should return the cached *Auth identity-equal")
}

// TestGetAuth_CachesNilAlsoCounts pins that a cached nil *Auth still
// short-circuits, so a logged-out process doesn't keep hitting disk.
func TestGetAuth_CachesNilAlsoCounts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	// Bogus path so an accidental cache bypass fails loudly.
	mock := mockUtil.NewMockUtilAPI(ctrl)
	mock.EXPECT().GlobalSltDir().Return("/does/not/exist/for/this/test").AnyTimes()
	origUtil := utilAPI
	origPath := authJSONPath
	t.Cleanup(func() {
		utilAPI = origUtil
		authJSONPath = origPath
		ClearAuthCache()
	})
	utilAPI = mock
	authJSONPath = "/does/not/exist/for/this/test/auth.json"

	setCachedAuth(nil) // cached "no session"

	got, err := GetAuth()
	assert.NoError(t, err)
	assert.Nil(t, got)
}

func TestClearAuthCache_ForcesReload(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	setCachedAuth(&Auth{Token: &Token{AccessToken: "stale"}})
	ClearAuthCache()

	// Temp auth.json is empty -> a fresh read returns (nil, nil).
	got, err := GetAuth()
	assert.NoError(t, err)
	assert.Nil(t, got)
}

func TestSaveAuth_InvalidatesCache(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	setupMockKeyring(t)

	setCachedAuth(&Auth{Token: &Token{AccessToken: "pre-save"}})

	err := SaveAuth(tokenFromMap(map[string]interface{}{
		"access_token":  "post-save",
		"refresh_token": "r",
		"token_type":    "Bearer",
		"issued_at":     float64(1640000000000),
	}), nil)
	assert.NoError(t, err)

	got, err := GetAuth()
	assert.NoError(t, err)
	if assert.NotNil(t, got) && assert.NotNil(t, got.Token) {
		assert.Equal(t, "post-save", got.Token.AccessToken,
			"SaveAuth should have invalidated the stale cache entry")
	}
}

func TestDeleteAuth_InvalidatesCache(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	setupMockKeyring(t)

	setCachedAuth(&Auth{Token: &Token{AccessToken: "stale-after-delete"}})
	err := DeleteAuth()
	assert.NoError(t, err)

	_, ok := getCachedAuth()
	assert.False(t, ok, "DeleteAuth should have cleared the auth cache")
}

// TestSetupTestAuthStorage_ResetsCache protects the test harness: a stale
// cache entry carried over from a previous test would poison the next call
// to GetAuth in an unrelated file.
func TestSetupTestAuthStorage_ResetsCache(t *testing.T) {
	setCachedAuth(&Auth{Token: &Token{AccessToken: "leftover"}})
	_, _ = setupTestAuthStorage(t)
	_, ok := getCachedAuth()
	assert.False(t, ok, "setupTestAuthStorage should clear the cache")

	assert.NotEmpty(t, authJSONPath)
	assert.Equal(t, "auth.json", filepath.Base(authJSONPath))
}
