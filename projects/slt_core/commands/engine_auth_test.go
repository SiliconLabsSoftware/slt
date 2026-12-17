/*******************************************************************************
 * @file
 * @brief Tests authentication of installer engines against restricted remotes.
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

package commands

import (
	"errors"
	"sync/atomic"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/auth"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockAuth "slt/slt_libs/mocks/core/auth"
	mockEnginesapi "slt/slt_libs/mocks/engine"
)

// withFakeAuthAPI temporarily replaces the package-level authAPIFn with one
// returning the supplied mock. Returns a restore function.
func withFakeAuthAPI(api auth.AuthAPI) func() {
	prev := authAPIFn
	authAPIFn = func() auth.AuthAPI { return api }
	return func() { authAPIFn = prev }
}

func TestEnsureRemoteAuth_NoRestrictedRemotesNoOps(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	engineMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	// No RemoteLogin expectations -> the helper must skip auth entirely.

	core := &Core{}
	err := core.ensureRemoteAuth(engineMock, metadata.ConanEngine, nil)
	assert.NoError(t, err)
}

// TestEnsureRemoteAuth_AnonymousWithRestrictedReturnsSentinel pins the
// "anonymous-but-needed" contract: when restricted remote files are supplied
// and the user has no access token, we return an
// error wrapping ErrAnonymousRemoteAuthRequired so callers (today: just
// doInstall) can log it and so engine.RemoteLogin is never invoked with
// an empty password. The error message must include the engine name and
// the restricted remote file count to give the log line useful context.
func TestEnsureRemoteAuth_AnonymousWithRestrictedReturnsSentinel(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	authMock := mockAuth.NewMockAuthAPI(ctrl)
	authMock.EXPECT().GetAccessToken().Return("", nil)
	defer withFakeAuthAPI(authMock)()

	engineMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	// No RemoteLogin call expected: we must short-circuit before that.

	core := &Core{}
	err := core.ensureRemoteAuth(engineMock, metadata.ConanEngine, []string{"/assets/remotes/conan-remotes.json"})
	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrAnonymousRemoteAuthRequired),
		"expected sentinel ErrAnonymousRemoteAuthRequired, got: %v", err)
	assert.Contains(t, err.Error(), metadata.ConanEngine)
}

// TestEnsureRemoteAuth_AnonymousNoRestrictedIsNoop confirms that an anonymous
// session with no restricted remote files is silent and does not touch auth.
func TestEnsureRemoteAuth_AnonymousNoRestrictedIsNoop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// authAPIFn must NOT be touched in this case; empty remote files
	// short-circuits before we reach GetAccessToken.

	engineMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	// No RemoteLogin call expected.

	core := &Core{}
	err := core.ensureRemoteAuth(engineMock, metadata.ConanEngine, nil)
	assert.NoError(t, err)
}

func TestEnsureRemoteAuth_LoggedInForwardsTokenAndUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	authMock := mockAuth.NewMockAuthAPI(ctrl)
	authMock.EXPECT().GetAccessToken().Return("the-access-token", nil)
	defer withFakeAuthAPI(authMock)()

	engineMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineMock.EXPECT().
		RemoteLogin(
			[]string{"/assets/remotes/conan-remotes.json"},
			engineAuthUser,
			"the-access-token",
		).
		Return(nil)

	core := &Core{}
	err := core.ensureRemoteAuth(engineMock, metadata.ConanEngine, []string{"/assets/remotes/conan-remotes.json"})
	assert.NoError(t, err)
}

func TestEnsureRemoteAuth_TokenLookupErrorPropagates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	authMock := mockAuth.NewMockAuthAPI(ctrl)
	authMock.EXPECT().GetAccessToken().Return("", errors.New("keyring boom"))
	defer withFakeAuthAPI(authMock)()

	engineMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	// No RemoteLogin expected on error.

	core := &Core{}
	err := core.ensureRemoteAuth(engineMock, metadata.ConanEngine, []string{"/assets/remotes/conan-remotes.json"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "keyring boom")
}

func TestClearAllEngineAuth_IteratesAndAccumulates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	engineA := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineA.EXPECT().ClearAuth([]string(nil)).Return(nil)

	engineB := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineB.EXPECT().ClearAuth([]string(nil)).Return(errors.New("conan boom"))

	engineC := mockEnginesapi.NewMockEngineAPI(ctrl)
	// Even after engineB fails, iteration should continue.
	engineC.EXPECT().ClearAuth([]string(nil)).Return(nil)

	mgrMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	mgrMock.EXPECT().GetInstalledEngines().Return([]enginesapi.EngineInfo{
		{API: engineA, Name: "archive"},
		{API: engineB, Name: "conan"},
		{API: engineC, Name: "p2"},
	}, nil)

	core := &Core{
		engineManager: mgrMock,
		isCancelled:   atomic.Bool{},
	}
	err := core.ClearAllEngineAuth()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "conan boom")
}

func TestClearAllEngineAuth_NoInstalledEngines(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mgrMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	mgrMock.EXPECT().GetInstalledEngines().Return(nil, nil)

	core := &Core{engineManager: mgrMock}
	assert.NoError(t, core.ClearAllEngineAuth())
}

func TestClearAllEngineAuth_GetInstalledEnginesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mgrMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	mgrMock.EXPECT().GetInstalledEngines().Return(nil, errors.New("disk gone"))

	core := &Core{engineManager: mgrMock}
	err := core.ClearAllEngineAuth()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "disk gone")
}

func TestEnsureRemoteAuthForEngines(t *testing.T) {
	restricted := []string{"/assets/remotes/conan-remotes.json"}
	pkgsConan := pkgsByEngineMap{metadata.ConanEngine: {{}}}
	pkgsMixed := pkgsByEngineMap{
		metadata.ArchiveEngine: {{}},
		metadata.ConanEngine:   {{}},
	}

	tests := []struct {
		name       string
		pkgs       pkgsByEngineMap
		restricted map[string][]string
		setup      func(t *testing.T, ctrl *gomock.Controller) *Core
		wantErr    string
	}{
		{
			name:       "empty pkgsByEngine is a no-op",
			pkgs:       pkgsByEngineMap{},
			restricted: map[string][]string{metadata.ConanEngine: restricted},
			setup: func(_ *testing.T, ctrl *gomock.Controller) *Core {
				return &Core{engineManager: mockEnginesapi.NewMockEngineManagerAPI(ctrl)}
			},
		},
		{
			name:       "engine without restricted files is skipped",
			pkgs:       pkgsConan,
			restricted: map[string][]string{},
			setup: func(_ *testing.T, ctrl *gomock.Controller) *Core {
				return &Core{engineManager: mockEnginesapi.NewMockEngineManagerAPI(ctrl)}
			},
		},
		{
			name:       "GetEngines error is returned",
			pkgs:       pkgsConan,
			restricted: map[string][]string{metadata.ConanEngine: restricted},
			setup: func(_ *testing.T, ctrl *gomock.Controller) *Core {
				mgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
					Return(nil, errors.New("engine missing"))
				return &Core{engineManager: mgr}
			},
			wantErr: "engine missing",
		},
		{
			name:       "RemoteLogin success authenticates engines with restricted files",
			pkgs:       pkgsConan,
			restricted: map[string][]string{metadata.ConanEngine: restricted},
			setup: func(t *testing.T, ctrl *gomock.Controller) *Core {
				authMock := mockAuth.NewMockAuthAPI(ctrl)
				authMock.EXPECT().GetAccessToken().Return("the-access-token", nil)
				t.Cleanup(withFakeAuthAPI(authMock))

				engine := mockEnginesapi.NewMockEngineAPI(ctrl)
				engine.EXPECT().RemoteLogin(restricted, engineAuthUser, "the-access-token").Return(nil)

				mgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
					Return([]enginesapi.EngineInfo{{API: engine, Name: metadata.ConanEngine}}, nil)
				return &Core{engineManager: mgr}
			},
		},
		{
			name:       "RemoteLogin error is returned",
			pkgs:       pkgsConan,
			restricted: map[string][]string{metadata.ConanEngine: restricted},
			setup: func(t *testing.T, ctrl *gomock.Controller) *Core {
				authMock := mockAuth.NewMockAuthAPI(ctrl)
				authMock.EXPECT().GetAccessToken().Return("the-access-token", nil)
				t.Cleanup(withFakeAuthAPI(authMock))

				engine := mockEnginesapi.NewMockEngineAPI(ctrl)
				engine.EXPECT().RemoteLogin(restricted, engineAuthUser, "the-access-token").
					Return(errors.New("login refused"))

				mgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
					Return([]enginesapi.EngineInfo{{API: engine, Name: metadata.ConanEngine}}, nil)
				return &Core{engineManager: mgr}
			},
			wantErr: "login refused",
		},
		{
			name:       "skips engines without restricted files and authenticates the rest",
			pkgs:       pkgsMixed,
			restricted: map[string][]string{metadata.ConanEngine: restricted},
			setup: func(t *testing.T, ctrl *gomock.Controller) *Core {
				authMock := mockAuth.NewMockAuthAPI(ctrl)
				authMock.EXPECT().GetAccessToken().Return("the-access-token", nil)
				t.Cleanup(withFakeAuthAPI(authMock))

				engine := mockEnginesapi.NewMockEngineAPI(ctrl)
				engine.EXPECT().RemoteLogin(restricted, engineAuthUser, "the-access-token").Return(nil)

				mgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
					Return([]enginesapi.EngineInfo{{API: engine, Name: metadata.ConanEngine}}, nil)
				return &Core{engineManager: mgr}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			core := tt.setup(t, ctrl)
			err := core.ensureRemoteAuthForEngines(tt.pkgs, nil, tt.restricted)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestClearAllEngineAuth_NilAPIAndSuccess(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctrl *gomock.Controller) *Core
	}{
		{
			name: "nil API entries are skipped",
			setup: func(ctrl *gomock.Controller) *Core {
				engine := mockEnginesapi.NewMockEngineAPI(ctrl)
				engine.EXPECT().ClearAuth([]string(nil)).Return(nil)

				mgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				mgr.EXPECT().GetInstalledEngines().Return([]enginesapi.EngineInfo{
					{API: nil, Name: "ghost"},
					{API: engine, Name: metadata.ConanEngine},
				}, nil)
				return &Core{engineManager: mgr}
			},
		},
		{
			name: "all engines succeeding returns nil",
			setup: func(ctrl *gomock.Controller) *Core {
				engineA := mockEnginesapi.NewMockEngineAPI(ctrl)
				engineA.EXPECT().ClearAuth([]string(nil)).Return(nil)
				engineB := mockEnginesapi.NewMockEngineAPI(ctrl)
				engineB.EXPECT().ClearAuth([]string(nil)).Return(nil)

				mgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				mgr.EXPECT().GetInstalledEngines().Return([]enginesapi.EngineInfo{
					{API: engineA, Name: metadata.ArchiveEngine},
					{API: engineB, Name: metadata.ConanEngine},
				}, nil)
				return &Core{engineManager: mgr}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			assert.NoError(t, tt.setup(ctrl).ClearAllEngineAuth())
		})
	}
}
