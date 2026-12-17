/*******************************************************************************
 * @file
 * @brief HTTP response models for package listings, launch items, updates, and processes.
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

package presenter

import (
	"slt/slt_core/metadata"

	"github.com/gofiber/fiber/v2"
)

// PkgSubpackage carries the minimal subpackage identity needed to resolve launch items
// from subpackages back to their parent package during enrichment.
type PkgSubpackage struct {
	Id      string `json:"id"`
	Version string `json:"version"`
}

type Pkg struct {
	Id               string                    `json:"id"`
	Version          string                    `json:"version"`
	Label            string                    `json:"label"`
	Description      string                    `json:"description"`
	Icon             string                    `json:"icon"`
	PackageType      string                    `json:"packageType"`
	SltPropertyMap   map[string]string         `json:"sltPropertyMap"`
	InstallerType    string                    `json:"installerType"`
	Installations    []string                  `json:"installations"`
	Dependencies     []Pkg                     `json:"dependencies"`
	Path             string                    `json:"path"`
	SubPackage       bool                      `json:"subPackage"`
	Hidden           bool                      `json:"hidden"`
	UserAdded        bool                      `json:"userAdded"`
	IsRunning        bool                      `json:"isRunning"`
	Virtual          bool                      `json:"virtual,omitempty"`
	Subpackages      []PkgSubpackage           `json:"subpackages,omitempty"`
	LaunchItems      []metadata.LaunchListItem `json:"launchItems,omitempty"`
	Installed        bool                      `json:"installed"`
	RestrictedType   string                    `json:"restrictedType,omitempty"`
	ContactUrl       string                    `json:"contactUrl,omitempty"`
	RestrictedAction string                    `json:"restrictedAction,omitempty"`
}

type Progress struct {
	OperationId  string   `json:"operationId"`
	Status       string   `json:"status"`
	Progress     int      `json:"progress"`
	Result       []Pkg    `json:"result"`
	Error        string   `json:"error"`
	ErrorSummary string   `json:"errorSummary,omitempty"`
	ErrorDetails []string `json:"errorDetails,omitempty"`
	Label        string   `json:"label"`
	SubLabel     string   `json:"subLabel"`
	TimeStarted  int64    `json:"timeStarted"`
	TimeEnded    int64    `json:"timeEnded"`
}

// SiSDK is the web response shape for a Simplicity SDK and its extensions.
type SiSDK struct {
	Id          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Extensions  []Pkg  `json:"extensions"`
}

type Launchable struct {
	LaunchId  string `json:"launchId"`
	PackageId string `json:"packageId"`
}

func ListSuccessResponse(data *[]Pkg) *fiber.Map {
	if *data == nil {
		data = &[]Pkg{}
	}
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func LaunchItemsSuccessResponse(data []metadata.LaunchListItem) *fiber.Map {
	if data == nil {
		data = []metadata.LaunchListItem{}
	}
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func ListSiSDKSuccessResponse(data *[]SiSDK) *fiber.Map {
	if *data == nil {
		data = &[]SiSDK{}
	}
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func UpdateSuccessResponse(data *[]metadata.UpdatePkg) *fiber.Map {
	if *data == nil {
		data = &[]metadata.UpdatePkg{}
	}
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func RunningResponse(data *[]metadata.RunningPackage, err error) *fiber.Map {
	if data == nil || *data == nil {
		data = &[]metadata.RunningPackage{}
	}
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  err,
	}
}

func StopRunningSuccessResponse() *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   "Processes stopped",
		"error":  nil,
	}
}

func PkgErrorResponse(err error) *fiber.Map {
	return &fiber.Map{
		"status": false,
		"data":   nil,
		"error":  err.Error(),
	}
}

func InstallSuccessResponse() *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   "Installation started",
		"error":  nil,
	}
}

func CancelSuccessResponse() *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   "Operation cancelled",
		"error":  nil,
	}
}

func LaunchSuccessResponse() *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   "Application launched",
		"error":  nil,
	}
}

func SyncSuccessResponse() *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   "Tool has been synced to tools.json",
		"error":  nil,
	}
}
