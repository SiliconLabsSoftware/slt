/*******************************************************************************
 * @file
 * @brief Model Context Protocol metadata and tool argument types.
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

package w_mcp

type RootMeta struct {
	Directory   string          `json:"directory"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Apack       string          `json:"apack"`
	Tool        []*ToolMeta     `json:"tool"`
	Prompt      []*PromptMeta   `json:"prompt"`
	Resource    []*ResourceMeta `json:"resource"`
}

type ToolFunctionArg struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

type ToolFunction struct {
	Name string            `json:"name"`
	Args []ToolFunctionArg `json:"args"`
}
type ToolMeta struct {
	Type        ToolType     `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Function    ToolFunction `json:"function"`
}

type PromptMeta struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

type ResourceMeta struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

type McpContext struct {
	Name        string
	Description string
	Version     string
	Roots       []*RootMeta
}

type ToolType string

const (
	CreateApplication ToolType = "create-application"
	BuildApplication  ToolType = "build-application"
)
