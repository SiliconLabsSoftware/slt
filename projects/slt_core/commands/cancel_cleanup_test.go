/*******************************************************************************
 * @file
 * @brief Tests release of held file locks during cleanup and cancellation.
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

//Package commands unit tests
package commands

import (
	"path/filepath"
	"testing"

	"github.com/gofrs/flock"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	slttestlib "slt/slt_test_lib"
)

func acquireTestFileLock(t *testing.T) (*flock.Flock, string) {
	t.Helper()
	lockPath := filepath.Join(slttestlib.TempDir(t), "core.lock")
	fileLock := flock.New(lockPath)
	locked, err := fileLock.TryLock()
	require.NoError(t, err)
	require.True(t, locked)
	t.Cleanup(func() { _ = fileLock.Unlock() })
	return fileLock, lockPath
}

func TestLockCleanUpReleasesFileLock(t *testing.T) {
	fileLock, lockPath := acquireTestFileLock(t)
	core := &Core{
		fileLock:     fileLock,
		lockFileName: lockPath,
		progressInfo: &metadata.ProgressInfo{},
	}

	require.NoError(t, core.lockCleanUp())

	replacement := flock.New(lockPath)
	locked, err := replacement.TryLock()
	require.NoError(t, err)
	require.True(t, locked)
	require.NoError(t, replacement.Unlock())
}

func TestCancelReleasesFileLock(t *testing.T) {
	ctrl := gomock.NewController(t)
	manager := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	manager.EXPECT().GetInstalledEngines().Return([]enginesapi.EngineInfo{}, nil)
	fileLock, lockPath := acquireTestFileLock(t)
	var reports []string
	core := &Core{
		engineManager: manager,
		fileLock:      fileLock,
		lockFileName:  lockPath,
		progressInfo: &metadata.ProgressInfo{ProgressConsumer: func(report metadata.ProgressReport) {
			reports = append(reports, report.Label)
		}},
	}

	require.NoError(t, core.Cancel())
	assert.True(t, core.isCancelled.Load())
	assert.Contains(t, reports, "Cancel signal recieved, processing it...")

	replacement := flock.New(lockPath)
	locked, err := replacement.TryLock()
	require.NoError(t, err)
	require.True(t, locked)
	require.NoError(t, replacement.Unlock())
}
