/*******************************************************************************
 * @file
 * @brief Progress tracking and reporting across packages being installed.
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

//Package metadata implementation
package metadata

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// ProgressConsumerFn callback function to receive progress info notification
type ProgressConsumerFn func(ProgressReport)

type progressRef struct {
	id      string
	version string
}

func newProgressRef(s string) *progressRef {
	if s != "" {
		data := strings.Split(s, "/")
		if len(data) == 2 {
			return &progressRef{id: data[0], version: data[1]}
		}
		return &progressRef{id: data[0]}
	}
	return nil
}

// ProgressInfo struct
// this is internal struct to be used inside core only
type ProgressInfo struct {
	//list of pkgs to be installed, will be reduced by updateProgress func
	installPkgs []progressRef
	//original number to be installed - to be used to calculate actual progress
	TotalPkgs int
	//ProgressConsumerFn     call back fn
	ProgressConsumer ProgressConsumerFn
}

// calculates progress in %
func (context *ProgressInfo) getProgressPercentages() int {
	if context != nil {
		if context.TotalPkgs > 0 {
			result := float64(context.TotalPkgs-len(context.installPkgs)) / float64(context.TotalPkgs) * 100
			return int(math.Round(result))
		}
	}
	return 0
}

// UpdateProgress func: to be called by engines - after each pkg is installed
func (context *ProgressInfo) UpdateProgress(id string, version string) {
	if context != nil {
		idx := -1
		if version != "" {
			idx = slices.IndexFunc(context.installPkgs, func(p progressRef) bool { return p.id == id && version == p.version })
		} else {
			idx = slices.IndexFunc(context.installPkgs, func(p progressRef) bool { return p.id == id })
		}
		if idx != -1 {
			context.installPkgs = append(context.installPkgs[:idx], context.installPkgs[idx+1:]...)
			context.ReportProgess("")
		}
	}
}

// SetInstallPkgs func: set initialof pkgs to be installed
func (context *ProgressInfo) SetInstallPkgs(depsByEngine EnginesDepsMap) {
	if context != nil {
		context.installPkgs = []progressRef{}
		for _, deps := range depsByEngine {
			for _, dep := range deps {
				if dep.PackageType == "python_requires" {
					continue
				}
				ref := newProgressRef(dep.MakeRef())
				if ref != nil {
					context.installPkgs = append(context.installPkgs, *ref)
				}
			}
		}
		context.TotalPkgs = len(context.installPkgs)
	}
}

// ProgressReport struct - delivered to the consumer via ProgressConsumer call-back fn
type ProgressReport struct {
	Progress int
	Label    string
}

// ReportProgess func
func (context *ProgressInfo) ReportProgess(s string) {
	if context != nil {
		if context.ProgressConsumer != nil {
			context.ProgressConsumer(ProgressReport{
				Progress: context.getProgressPercentages(),
				Label:    s,
			})
		} else if strings.HasSuffix(s, "\n") {
			fmt.Print(s)
		} else {
			fmt.Println(s)
		}
	}
}
