/*******************************************************************************
 * @file
 * @brief Tests core operation locking and lock resolution errors.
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

//Package commands unit tests
package commands

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesmanager "slt/slt_engines/engines_manager"
	mock_util "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

func TestLockCore(t *testing.T) {
	globalSltDir := slttestlib.TempDir(t)
	mockUtilAPI := mock_util.NewMockUtilAPI(gomock.NewController(t))
	mockUtilAPI.EXPECT().GlobalSltDir().Return(globalSltDir)
	core := NewCoreExt(nil, nil, nil, mockUtilAPI, nil)

	unlockFunc, err := core.lockCore()

	assert.Nil(t, err)
	assert.NotNil(t, core.fileLock)
	lockFile := core.lockFileName
	_, statErr := os.Stat(lockFile)
	assert.Nil(t, statErr)

	unlockFunc()

	assert.Nil(t, core.fileLock)
	_, statErr = os.Stat(lockFile)
	assert.Nil(t, statErr)
}

func TestLockCoreCase2(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	globalSltDir := slttestlib.TempDir(t)
	lockFile := filepath.Join(globalSltDir, "core.lock")
	pi := metadata.ProgressInfo{ProgressConsumer: progressInfoTest}
	mockUtilAPI := mock_util.NewMockUtilAPI(gomock.NewController(t))
	mockUtilAPI.EXPECT().GlobalSltDir().Times(2).Return(globalSltDir)
	core := NewCoreExt(nil, nil, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, nil)
	progressLabelTest = ""
	core.SetProgressInfo(&pi)
	firstLocked := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstLockErr := make(chan error, 1)
	go func() {
		unlockFunc, err := core.lockCore()
		if err != nil {
			firstLockErr <- err
			return
		}
		close(firstLocked)
		<-releaseFirst
		unlockFunc()
	}()

	select {
	case <-firstLocked:
	case err := <-firstLockErr:
		t.Fatalf("first lockCore failed: %v", err)
	case <-time.After(time.Second):
		t.Fatal("first lockCore did not acquire the lock")
	}

	secondLockErr := make(chan error, 1)
	go func() {
		unlockFunc, err := core.lockCore()
		if err == nil {
			unlockFunc()
		}
		secondLockErr <- err
	}()

	assert.Eventually(t, func() bool {
		return progressLabelTest == "another SLT action is in progress, please wait..."
	}, time.Second, 10*time.Millisecond)
	close(releaseFirst)
	assert.NoError(t, <-secondLockErr)

	assert.Nil(t, core.fileLock)
	_, statErr := os.Stat(lockFile)
	assert.Nil(t, statErr)
}

func TestLockCoreCase3(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	globalSltDir := slttestlib.TempDir(t)
	mockUtilAPI := mock_util.NewMockUtilAPI(gomock.NewController(t))
	mockUtilAPI.EXPECT().GlobalSltDir().Return(globalSltDir)
	core := NewCoreExt(nil, nil, nil, mockUtilAPI, nil)
	core.isCancelled.Store(true)

	unlockFn, err := core.lockCore()

	assert.Nil(t, unlockFn)
	assert.EqualError(t, err, "cancelled")
}

func TestWithCoreLock(t *testing.T) {
	tests := []struct {
		name           string
		lockErr        error
		action         func(*bool) error
		wantErr        string
		wantActionCall bool
		wantUnlockCall bool
	}{
		{
			name:           "success",
			action:         func(called *bool) error { *called = true; return nil },
			wantErr:        "",
			wantActionCall: true,
			wantUnlockCall: true,
		},
		{
			name:           "nil action",
			action:         nil,
			wantErr:        "",
			wantActionCall: false,
			wantUnlockCall: true,
		},
		{
			name:           "lock error",
			lockErr:        errors.New("lock error"),
			action:         func(called *bool) error { *called = true; return nil },
			wantErr:        "lock error",
			wantActionCall: false,
			wantUnlockCall: false,
		},
		{
			name:           "action error",
			action:         func(called *bool) error { *called = true; return errors.New("boom") },
			wantErr:        "boom",
			wantActionCall: true,
			wantUnlockCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core := NewCoreExt(nil, nil, enginesmanager.NewEngineManagerAPI(), nil, nil)
			actionCalled := false
			unlockCalled := false

			core.lockCoreFn = func() (func(), error) {
				if tt.lockErr != nil {
					return nil, tt.lockErr
				}
				return func() {
					unlockCalled = true
				}, nil
			}

			var action func() error
			if tt.action != nil {
				action = func() error {
					return tt.action(&actionCalled)
				}
			}

			err := core.WithCoreLock(action)

			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
			assert.Equal(t, tt.wantActionCall, actionCalled)
			assert.Equal(t, tt.wantUnlockCall, unlockCalled)
		})
	}
}

func TestWithCoreLockResetsCancellation(t *testing.T) {
	core := NewCoreExt(nil, nil, enginesmanager.NewEngineManagerAPI(), nil, nil)
	core.isCancelled.Store(true)

	actionCalled := false
	unlockCalled := false
	core.lockCoreFn = func() (func(), error) {
		assert.False(t, core.isCancelled.Load())
		return func() {
			unlockCalled = true
		}, nil
	}

	err := core.WithCoreLock(func() error {
		actionCalled = true
		return nil
	})

	assert.NoError(t, err)
	assert.True(t, actionCalled)
	assert.True(t, unlockCalled)
	assert.False(t, core.isCancelled.Load())
}

func TestLockedResolutionFailure(t *testing.T) {
	const archive = metadata.ArchiveEngine
	const conan = metadata.ConanEngine
	const missing = "sltEngine: package zap/2.0.0 not found"
	const details = "conan engine dependencies\ndetails: "
	const conanMiss = "Requirement 'aiml/[>=2 <3,include_prerelease]@silabs' not in lockfile 'requires'"
	roots := []metadata.RecipePackage{{Id: "zap", Version: "2.0.0"}}
	available := []metadata.Package{{Id: "zap", Version: "2.0.0", InstallerType: archive}}
	older := []metadata.Package{{Id: "zap", Version: "1.0.0", InstallerType: archive}}
	transitive := []metadata.Package{{Id: "parent", Dependencies: []metadata.DependencyManifest{{Id: "zap", Version: "2.0.0"}}}}
	for _, tt := range []struct {
		name, engine, message string
		pins, catalog         []metadata.Package
		want                  bool
	}{
		{"new archive root", archive, missing, nil, available, true},
		{"changed archive version", archive, missing, older, available, true},
		{"already pinned", archive, missing, available, available, false},
		{"unknown package", archive, missing, nil, nil, false},
		{"unavailable version", archive, missing, nil, older, false},
		{"wrong catalog installer", archive, missing, nil, []metadata.Package{{Id: "zap", Version: "2.0.0", InstallerType: conan}}, false},
		{"ambiguous transitive miss", archive, missing, transitive, available, false},
		{"unrelated archive failure", archive, "sltEngine: package other/2.0.0 not found", nil, available, false},
		{"Conan requirement", conan, details + "ERROR: " + conanMiss, nil, nil, true},
		{"Conan offline with CRLF", conan, details + "Error: failed to resolve dependencies in local cache. Cause: " + conanMiss + "\r\nexit status 1\r\n", nil, nil, true},
		{"Conan build requirement", conan, details + "Requirement 'cmake/3.0' not in lockfile 'build_requires'", nil, nil, true},
		{"Conan python requirement", conan, details + "Requirement 'helper/1.0' not in lockfile 'python_requires'", nil, nil, true},
		{"Conan authentication", conan, details + "ERROR: authentication failed", nil, nil, false},
		{"not the complete diagnostic", conan, details + conanMiss + "\nnetwork error", nil, nil, false},
		{"no engine details", conan, conanMiss, nil, nil, false},
		{"unsupported engine", "git", details + conanMiss, nil, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cause := errors.New(tt.message)
			failure := &lockedResolutionFailure{cause, tt.engine}
			assert.ErrorIs(t, failure, cause)
			assert.Equal(t, tt.want, failure.lockMismatch(roots, tt.pins, tt.catalog))
		})
	}
}

func TestLockOutOfSyncError(t *testing.T) {
	err := lockOutOfSyncError(filepath.Join("recipes", "aiml.slt"), filepath.Join("recipes", "aiml.lock"))
	assert.EqualError(t, err, "aiml.lock is out of sync with aiml.slt.\nRun 'slt lock update' to update the lock file.")
}
