/*******************************************************************************
 * @file
 * @brief Tests progress tracking and reporting across packages being installed.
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

//Package metadata unit tests
package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	progressLabelTest string
	progressTest      int
)

func progressInfoTest(p ProgressReport) {
	progressLabelTest = p.Label
	progressTest = p.Progress
}

func TestProgressInfo(t *testing.T) {
	pi := ProgressInfo{ProgressConsumer: progressInfoTest}

	pi.SetInstallPkgs(EnginesDepsMap{
		"engine-1": {Dependency{Id: "pkgA", Version: "1.2.3"}, Dependency{Id: "pkgD", Version: "5.2.3"}},
		"engine-2": {Dependency{Id: "pkgB", Version: "4.2.3"}, Dependency{Id: "pkgC", Version: "1.2.3"},
			Dependency{Id: "pkgPython", Version: "3.10.3", PackageType: "python_requires"}},
	})

	// confirm packages with PackageType=python_requires are not included in the progress
	assert.NotContains(t, pi.installPkgs, progressRef{id: "pkgPython", version: "3.10.3"})
	assert.Equal(t, 4, pi.TotalPkgs)

	progressTest = 55
	pi.UpdateProgress("pkgA", "6.7.8")
	pi.ReportProgess("blah")
	assert.Equal(t, "blah", progressLabelTest)
	assert.Equal(t, 0, progressTest)

	pi.UpdateProgress("pkgA", "")
	assert.Equal(t, "", progressLabelTest)
	assert.Equal(t, 25, progressTest)

	str := "progress report"
	progressTest = 0
	pi.ReportProgess(str)
	assert.Equal(t, str, progressLabelTest)
	assert.Equal(t, 25, progressTest)

	pi.UpdateProgress("pkgB", "4.2.3")
	assert.Equal(t, "", progressLabelTest)
	assert.Equal(t, 50, progressTest)

	pi.UpdateProgress("pkgC", "")
	assert.Equal(t, "", progressLabelTest)
	assert.Equal(t, 75, progressTest)

	pi.UpdateProgress("pkgD", "5.2.3")
	pi.ReportProgess(str)
	assert.Equal(t, str, progressLabelTest)
	assert.Equal(t, 100, progressTest)

	pi.ReportProgess("")
	assert.Equal(t, "", progressLabelTest)
	assert.Equal(t, 100, progressTest)

	pi.TotalPkgs = 0
	assert.Equal(t, 0, pi.getProgressPercentages())

	assert.Nil(t, newProgressRef(""))
}
