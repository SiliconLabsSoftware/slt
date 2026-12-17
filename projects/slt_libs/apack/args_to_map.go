/*******************************************************************************
 * @file
 * @brief Conversion of apack arguments to named values.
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

//Package apack implementation
// apack engine; see here
package apack

import (
	"slt/slt_core/metadata"
	"strings"
)

// argsToMap
// input:
//
//		 args: []string; the list of input args
//	  slConf, slt - to be used in the rule 3 and 4
//		 cmd: "$(executable) ARGS ARGS_TEMPLATES"
//
//			ARGS: non templated arguments; i.e do not match any ARGS_TEMPLATES rule below, shall NOT be present in the output map
//			ARGS_TEMPLATES rules:
//	         1. token ${value} - if token is present in input args - output map shall contain [value] = <value from args next to token>
//	            token must a single letter prefixed by "-" or a word prefixed by "--"
//	         2. ${token?value1:value2} - if token is present in input args - output map shall contain [token] = "true", otherwise do not add anything to the map.
//	            token will not start with "--" or "-"
//	         3. "slconf" - if cmd contains ${slconf} and slConf is provided as input arg - add slconf to the outputmap: ["slConf"]: <slconf arg value>
//	         4. "slt" - if cmd contains ${slt} and slt is provided as input arg - add slt to the outputmap: ["slt"]: <slt arg value>
//	        final: this rule must always be proceeded the last, after all others rules are parsed.
//	            ${array:arg} or ${...arg} - shall be added as []string to map [arg]:[]string{"value1, value2 ..."}
//
//
//		ARGS and ARGS_TEMPATES section might be mixed
//
// output:
//
//	shall contain map[string]any, any can be string or string[], where key is argument name, value - argument single value or slice of values
//	error if there is no generic way to parse input cmd correctly, see the examples below
func argsToMap(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
	// Created by GitHub Copilot
	result := make(metadata.ApackArgsMap)

	// Remove brackets and parentheses from cmd to simplify parsing
	// We only care about the flag patterns, not whether they're optional/required
	cleanCmd := cmd
	cleanCmd = strings.ReplaceAll(cleanCmd, "[", " ")
	cleanCmd = strings.ReplaceAll(cleanCmd, "]", " ")
	cleanCmd = strings.ReplaceAll(cleanCmd, "(", " ")
	cleanCmd = strings.ReplaceAll(cleanCmd, ")", " ")
	cleanCmd = strings.ReplaceAll(cleanCmd, "|", " ")

	// Tokenize the cleaned command to find template patterns
	cmdTokens := strings.Fields(cleanCmd)

	// Build a map of flag -> template variable name (Rule 1)
	// For example: "--slconf" -> "my-conf" from pattern "--slconf ${my-conf}"
	flagToVar := make(map[string]string)

	// Build a set of boolean tokens (Rule 2)
	// For example: "silent" from pattern "${silent?--silent:}"
	boolTokens := make(map[string]bool)

	// Track non-templated ARGS from cmd (these should not be in output map)
	nonTemplatedArgs := make(map[string]bool)

	// Rules 3 & 4: Track if ${slconf} or ${slt} exist in cmd
	hasSlconfTemplate := false
	hasSltTemplate := false

	// Final rule: array collection (must be processed last)
	var arrayVarName string
	var arrayCollectAll bool // true for ${...arg}, false for ${array:arg}

	for i := 0; i < len(cmdTokens); i++ {
		token := cmdTokens[i]

		// Skip $(executable) pattern
		if len(token) > 3 && token[0] == '$' && token[1] == '(' {
			continue
		}

		// Check if token is a template variable pattern
		isTemplate := len(token) > 3 && token[0] == '$' && token[1] == '{' && token[len(token)-1] == '}'

		// Rule 1: Check if this token is a flag (starts with - or --)
		if len(token) > 1 && token[0] == '-' && i+1 < len(cmdTokens) {
			nextToken := cmdTokens[i+1]

			// Check if next token is a template variable ${varName}
			if len(nextToken) > 3 && nextToken[0] == '$' && nextToken[1] == '{' && nextToken[len(nextToken)-1] == '}' {
				// Extract variable name from ${varName}
				varName := nextToken[2 : len(nextToken)-1]
				flagToVar[token] = varName
			}
		}

		// Rule 2: Check if this token is a boolean template ${token?value1:value2}
		if isTemplate {
			// Extract the content inside ${}
			content := token[2 : len(token)-1]

			// Check if it contains '?' (ternary pattern)
			if strings.Contains(content, "?") {
				parts := strings.Split(content, "?")
				if len(parts) == 2 {
					tokenName := parts[0]
					// Token must not start with - or --
					if len(tokenName) > 0 && tokenName[0] != '-' {
						boolTokens[tokenName] = true
					}
				}
			}
		}

		// Rules 3 & 4: Check for ${slconf} or ${slt} templates
		if isTemplate {
			content := token[2 : len(token)-1]
			if content == "slconf" {
				hasSlconfTemplate = true
			} else if content == "slt" {
				hasSltTemplate = true
			}
		}

		// Final rule: Check for array patterns ${array:arg} or ${...arg}
		if isTemplate {
			content := token[2 : len(token)-1]

			// Check for ${...arg} pattern
			if strings.HasPrefix(content, "...") {
				arrayVarName = content[3:]
				arrayCollectAll = true
			} else if strings.HasPrefix(content, "array:") {
				// Check for ${array:arg} pattern
				arrayVarName = content[6:]
				arrayCollectAll = false
			}
		}

		// Track non-templated ARGS (not templates, not flags that are part of flag-value patterns)
		if !isTemplate && !(len(token) > 1 && token[0] == '-' && i+1 < len(cmdTokens) &&
			len(cmdTokens[i+1]) > 3 && cmdTokens[i+1][0] == '$' && cmdTokens[i+1][1] == '{') {
			// This is a non-templated argument
			nonTemplatedArgs[token] = true
		}
	}

	// Now process the args array to find matching flags and their values
	// Track which args have been consumed by other rules
	consumedArgs := make(map[int]bool)

	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Rule 1: Check if this arg matches a flag in our template
		if varName, found := flagToVar[arg]; found {
			// Next arg should be the value
			if i+1 < len(args) {
				result[varName] = args[i+1]
				consumedArgs[i] = true
				consumedArgs[i+1] = true
				i++ // Skip the value arg
			}
		}

		// Rule 2: Check if this arg matches a boolean token
		if _, found := boolTokens[arg]; found {
			result[arg] = "true"
			consumedArgs[i] = true
		}
	}

	// Rules 3 & 4: Add slconf and slt if they exist in template and are provided
	if hasSlconfTemplate && slConf != "" {
		result["slconf"] = slConf
	}
	if hasSltTemplate && slt != "" {
		result["slt"] = slt
	}

	// Final rule: Collect remaining args into array if pattern exists
	if arrayVarName != "" {
		var collectedArgs []string

		if arrayCollectAll {
			// ${...arg}: collect ALL unmatched args (including before matched patterns)
			for i := 0; i < len(args); i++ {
				// Skip if consumed by other rules or if it's a non-templated ARG
				if !consumedArgs[i] && !nonTemplatedArgs[args[i]] {
					collectedArgs = append(collectedArgs, args[i])
				}
			}
		} else {
			// ${array:arg}: collect unmatched args AFTER the last consumed arg
			lastConsumed := -1
			for i := 0; i < len(args); i++ {
				if consumedArgs[i] {
					lastConsumed = i
				}
			}
			// Collect everything after lastConsumed
			for i := lastConsumed + 1; i < len(args); i++ {
				collectedArgs = append(collectedArgs, args[i])
			}
		}

		if len(collectedArgs) > 0 {
			result[arrayVarName] = collectedArgs
		}
	}

	return result, nil
}
