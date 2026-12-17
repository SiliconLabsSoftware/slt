/*******************************************************************************
 * @file
 * @brief Expansion of conditional groups and templates in apack command definitions.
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
	"fmt"
	"slt/slt_core/metadata"
	"strings"
)

// Template pattern constants for better maintainability
const (
	templatePrefix    = "${"
	templateSuffix    = "}"
	executablePrefix  = "$("
	executableSuffix  = ")"
	passThroughPrefix = "${..."
	arrayPrefix       = "${array:"
	minTemplateLen    = 3 // Minimum length for ${}
	minExecutableLen  = 4 // Minimum length for $()
)

// parseFunction parses the command line template and substitutes arguments
// based on https://confluence.silabs.com/spaces/WirelessToolsTeam/pages/359107710/Adapter+Pack+Specification#AdapterPackSpecification-Commandlinetemplateexpansion
// input:
//
//  cmd: "$(executable) ARGS ARGS_TEMPLATES"
//    ARGS: non templated arguments; i.e do not match any templated arguments from ARGS_TEMPLATES section below
//    ARGS_TEMPLATES section, template conversion rules:
//        1. ${arg} - specifies an argument that is a direct substition of the value of the arg, passed in the argument map from the calling program.
//        2. ${array:arg} or ${...arg} - this specifies the pass-through arguments.
//           i.e. it is necessary to check for others rules first and then
//           if there are still unproceeded arguments and exactly this 'args' is present in a map as a key: pass the remaining args as is
//        3. [ token1 token2 ... ${arg} ... tokenN ] - Any block of space separate arguments enclosed in square brackets (separated by spaces)
//           will be ignored and removed if the specified arg is NOT PRESENT.
//            You can put as many tokens as you want, the parser just checks for at least one token having the ${arg} format.
//        4. [ token1 token2 ... ${arg1} ... tokenN | token1 token1 ... ${arg2} ... tokenN ] - A block enclosed with square brackets,
//           containing the | symbols that separate "sections", will place in the output the FIRST section which argument is present in the argument map.
//           If none of the args is present, the whole block is ignored.
//        5. ( token1 token2 ... ${arg1} ... tokenN | token1 token1 ... ${arg2} ... tokenN ) - Similar to previous, except that AT LEAST ONE ARGUMENT must be present.
//           The driving code will throw an error if neither arg1 or arg2 are present in this specific example.
//        6. ${ arg ? value1 : value2} - Conditional. If argument 'arg' is present, then 'value1' will be retained, otherwise 'value2'
//           Value2 might not be present, in this case nothing shall be added for this rule.
//           Rule 6 can be wrapped by square brackets [ ${ arg ? value1 : value2} ]:
//           in this case if 'arg' is not found and there is no 'value2' - none shall go to the output
//           Rule 6 can be wrapped by round brackets ( ${ arg ? value1 : value2} ):
//           in this case if arg is not found and there is no 'value2'- it shall be the error: required arg is not found %s cmd
//        7. ${ arg == value ? value1 : value2} - Conditional. If argument 'arg' is present and equals to string 'value', then 'value1' will be retained, otherwise 'value2'.
//           'Value2' might not be present - in this case nothing shall be added for this rule.
//           Rule 7 can be wrapped by square brackets [ ${ arg == value ? value1 : value2} ] - in this case if 'arg' is not - none shall go to the output
//           Rule 7 can be wrapped by round brackets ( ${ arg == value ? value1 : value2} ) - in this case if 'arg' is not found - it shall be the error: required arg is not found %s cmd
//        8. ${ arg != value ? value1 : value 2} - Conditional. If argument 'arg' is present and not equal to string 'value', then 'value1' will be retained, otherwise 'value2'.
//           'Value2' might not be present - in this case nothing shall be if 'arg' is equal 'value'.
//           Rule 8 can be wrapped by square brackets [ ${ arg != value ? value1 : value 2} ] - in this case if 'arg' is not found - none shall go to the output
//           Rule 8 can be wrapped by round brackets ( ${ arg != value ? value1 : value 2} ) - in this case if 'arg' is not found - it shall be the error: required arg is not found %s cmd
//        9. ${token array:arg}  or ${token ...arg} - Expands arg into multiple tokenized arguments if array, or a single argument, as rule 2, if not an array. (e.g. -f file1 -f file2 )
//
//     ARGS and ARGS_TEMPLATES might be mixed;
//     $(executable) can be placed anywhere in the cmd, It shall be failre if executable is not found

// args: string map argName: any; any can be string or []string
// output: shall contain the exectable and list of arguments converted from cmd according to the template conversion rules
// Examples:
//
//  1. ARGS_TEMPLATES rule 1
//     cmd: "$(myexe) list remote ${id}"
//     argsMap: {"id": "123"}
//     output: {"executable": "myexe", "args": ["list", "remote", "123"]}
//
//     cmd: "$(myexe) list remote ${id} --non-interactive"
//     argsMap: {"id": "123"}
//     output: executable: "myexe", args: ["list", "remote", "123", "--non-interactive"]
//
//  2. ARGS_TEMPLATES rule 2
//     cmd: "$(myexe) list remote ${id} ${...arg}"
//     argsMap: {"id": "123", "args": ["--non-interactive", "--json"]}
//     output: executable: "myexe", args: ["list", "remote", "123", "--non-interactive", "--json"]
//
//     cmd: "$(myexe) flash ${...arg}"
//     argsMap: {"args": ["-h", "--version"]}
//     output: executable: "myexe", args: ["flash", "-h", "--version"]
//
//     cmd: "$(myexe) flash ${array:arg}"
//     argsMap: {"args": ["-h", "--verbose"] }
//     output: executable:" myexe", "args": ["flash", "-h", "--verbose"]
//
//  3. ARGS_TEMPLATES rule 3
//     "cmd": "$(conan_engine) [ --slconf ${slconf} ] [ --id ${id} ] [ --myIp ${my-ip} ] --pretty-print"
//     argsMap: {"slconf" : "my-slconf.slconf", "id": "my-id"}
//     output: executable: "conan_engine", args: ["--slconf", "my-slconf.slconf", "--id", "my-id", "--pretty-print"]
//
//     cmd: "$(commander) device info [ -d ${device} ] [ -d ${part} ] [ --tif ${tif}] [ --port ${port} ]"
//     argsMap: {"tif": "my-tif", "device": "my-device", "part": "my-part", "port": "my-port"}
//     output: executable: "commander", args: ["device", "info", "-d", "my-device", "-d", "my-part", "--tif", "my-tif", "--port", "my-port"]
//
//     cmd: "$(commander) device info [ a b c d ${token} e f g h ]"
//     argsMap: {"token": "my-token"}
//     output: executable: "commander", args: ["device", "info", "a", "b", "c", "d", "my-token", "e", "f", "g", "h"]
//
//  4. ARGS_TEMPLATES rule 4
//     cmd: "$(commander) [ --serialno ${sn} | --ip ${addr} ] [ -d ${part} ] ${file}"
//     argsMap: { "addr": "my-ip", "part": "mypart", "file" : "my-file"}
//     output: executable: "commander", args: ["--ip", "my-ip", "-d", "mypart", "my-file"]
//
//     cmd: "$(commander) [ a b ${token1} c d | e f ${token2} g h ]
//     argsMap: { "token1": "my-token-1"}
//     output: executable: "commander", args: ["a", "b", "my-token-1", "c", "d" ]
//
//     cmd: "$(commander) [ a b ${token1} c d | e f ${token2} g h ]
//     argsMap: { "token2": "my-token-2"}
//     output: executable: "commander", args: ["e", "f", "my-token-2", "g", "h" ]
//
//  5. ARGS_TEMPLATES rule 5
//     cmd: "$(commander) ( --serialno ${sn} | --ip ${addr} ) [ -d ${part} ] ${file}"
//     argsMap: { "sn": "my-serial", "part": "mypart", "file" : "my-file"}
//     output:  executable: "commander", args: ["--serialno", "my-serial", "-d", "mypart", "my-file"]
//
//     cmd: "$(commander) ( --serialno ${sn} | --ip ${addr} ) [ -d ${part} ] ${file}"
//     argsMap: { "file" : "my-file"}
//     output: error the required parameter is missed %s cmd
//
//     cmd: "$(commander) ( a b ${token1} c d | e f ${token2} g h )
//     argsMap: { "token1": "my-token-1"}
//     output: executable: "commander", args: ["a", "b", "my-token-1", "c", "d" ]
//
//     cmd: "$(commander) ( a b ${token1} c d | e f ${token2} g h )
//     argsMap: { "token2": "my-token-2"}
//     output: executable: "commander", args: ["e", "f", "my-token-2", "g", "h" ]
//
//     cmd: "$(commander) ( a b ${token1} c d | e f ${token2} g h )
//     argsMap: { "token": "my-token"}
//     output: error: the required argument is missed: %s cmd
//
//  6. ARGS_TEMPLATES rule 6
//     cmd: "$(commander) adapter reset ( --serialno ${sn} | --ip ${addr} ) ${json?--json:--apack}"
//     argsMap: { "sn": "my-serial", "json" : "true"}
//     output:  executable: "commander", args: ["adapter", "reset", "--serialno", "my-serial", "--json"]
//
//     cmd: "$(commander) adapter reset ( --serialno ${sn} | --ip ${addr} ) [ ${json?--json:--apack} ]"
//     argsMap: { "sn": "my-serial" }
//     output:  {"executable": "commander", args: ["adapter", "reset", "--serialno", "my-serial", "--apack"]
//
//     cmd: "$(commander) manufacturing info [ -d ${part} ] ( --serialno ${sn} | --ip ${addr} ) [ ${json?--json:} ]"
//     argsMap: { "sn": "my-serial", "part": "my-part", "json" : "true"}
//     output:  executable: "commander", args: ["manufacturing", "info", "-d", "my-part", "--serialno", "my-serial", "--json" ]
//
//     cmd: "$(commander) manufacturing info [ -d ${part} ] [ --serialno ${sn} | --ip ${addr} ] [ ${json?--json:} ]"
//     argsMap: { "part": "my-part"}
//     output:  executable: "commander", args: ["manufacturing", "info", "-d", "my-part" ]
//
//     "cmd": "$(commander) manufacturing info [ -d ${part} ] [ --serialno ${sn} | --ip ${addr} ] ( ${json?--json:} )"
//     argsMap: { "part": "my-part"}
//     output:  error requred arg is missed: %s cmd
//
//  7. ARGS_TEMPLATES rule 7
//     cmd: "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:--noerase} ]"
//     argsMap: { "external": "true", "ip" : "my-ip", "erasemode" : "full"}
//     output:  executable: "commander", args: ["--apack", "extflash", "write", "--ip", "my-ip", "--masserase"]
//
//     cmd: "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:--noerase} ]"
//     argsMap: { "addr" : "my-ip", "erasemode" : "none"}
//     output:  executable: "commander", args: ["--apack", "flash", "--ip", "my-ip", "--noerase"]
//
//     cmd: "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) ( ${erasemode==full?--masserase:--noerase} )"
//     argsMap: { "addr" : "my-ip" }
//     output: error: required argument is not specified: %s
//
//     cmd: "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:} ]"
//     argsMap: { "external": "true", "addr" : "my-ip"}
//     output:  executable: "commander", args: ["--apack", "extflash", "write", "--ip", "my-ip"]
//
//     cmd: "$(commander) --apack ${external ? extflash : flash} ${ external ? write : } ( --serialno ${sn} | --ip ${addr} ) [ ${ erasemode == full ? --masserase : } ]"
//     argsMap: { "external": "true", "addr" : "my-ip"}
//     output:  executable: "commander", args: ["--apack", "extflash", "write", "--ip", "my-ip"]
//
//     cmd: "$(commander) --apack ${external ? extflash : flash} ${ external ? write : } ( --serialno ${sn} | --ip ${addr} ) ( ${ erasemode == full ? --masserase : } )"
//     argsMap: { "external": "true", "addr" : "my-ip", "erasemode" : "full"}
//     output:  executable: "commander", args: ["--apack", "extflash", "write", "--ip", "my-ip", "--masserase"]
//
//  8. ARGS_TEMPLATES rule 8
//     cmd: "$(commander) [ ${erasemode!=full?--masserase:--noerase} ]"
//     argsMap: { "erasemode" : "default"}
//     output:  executable: "commander", args: ["--masserase"]
//
//     cmd: "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode!=full?--masserase:--noerase} ]"
//     argsMap: { "addr" : "my-ip", "erasemode" : "full"}
//     output:  executable: "commander", args: ["--apack", "flash", "--ip", "my-ip", "--noerase"]
//
//     cmd: "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) ( ${erasemode!=full?--masserase:--noerase} )"
//     argsMap: { "addr" : "my-ip" }
//     output: error: required argument is not specified: %s
//
//     cmd: "$(commander) [ ${erasemode!=full?--masserase:} ]"
//     argsMap: { "erasemode": "full"}
//     output:  executable: "commander", args: []
//
//     cmd: "$(commander) [ ${erasemode!=full?--masserase:} ]"
//     argsMap: { "erasemode": "none"}
//     output:  executable: "commander", args: ["--masserase"]
//
//     cmd: "$(commander) [ ${ erasemode != full ? --masserase : } ]"
//     argsMap: { "erasemode": "none"}
//     output:  executable: "commander", args: ["--masserase"]
//
//     cmd: "$(commander) [ ${ erasemode != full ? --masserase : } ]"
//     argsMap: { "erasemode": "full"}
//     output:  executable: "commander", args: []
//
//  9. ARGS_TEMPLATES rule 9
//     cmd: "$(myexe) list ${--id array:arg}"
//     argsMap: { "arg": ["id1", "id2", "id3"]}
//     output: executable: "myexe", args: ["list", "--id", "id1", "--id", "id2", "--id", "id3"]
//
//     cmd: "$(myexe) list ${--id ...arg}"
//     argsMap: { "arg": ["id1", "id2", "id3"]}
//     output: executable: "myexe", args: ["list", "--id", "id1", "--id", "id2", "--id", "id3"]
//
//     cmd: "$(myexe) list ${--id array:arg}"
//     argsMap: { "arg": ["id1"]}
//     output: executable: "myexe", args: ["list", "--id", "id1"]
//
//  10. $(executable) can be placed anywhere in cmd:
//     "cmd": "some text $(conan_engine) more text [ --slconf ${slconf} ] [ --id ${id} ] [ --myIp ${my-ip} ] --pretty-print"
//     argsMap: {"slconf" : "my-slconf.slconf", "id": "my-id"}
//     output: executable: "conan_engine", args: ["some", "text", "more", "text", "--slconf", "my-slconf.slconf", "--id", "my-id", "--pretty-print"]
func parseFunction(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
	if cmd == "" {
		return &outputStruct{}, nil
	}

	// Handle rule 3, 4, and 5: Process brackets first
	processedCmd, err := processBrackets(cmd, argsMap)
	if err != nil {
		return nil, err
	}

	// Handle rule 9 before tokenizing: ${token array:arg} or ${token ...arg}
	processedCmd = processRule9Templates(processedCmd, argsMap)

	// Quote-aware tokenizer - split by spaces, preserve quoted regions as single tokens
	tokens := splitCommandByWhitespacePreservingControlledSequenceTokens(processedCmd)
	if len(tokens) == 0 {
		return &outputStruct{}, nil
	}

	// Find and extract the executable from $(executable) pattern
	executable := ""
	var processedTokens []string

	for _, token := range tokens {
		if executable == "" && len(token) >= minExecutableLen && strings.HasPrefix(token, executablePrefix) && strings.HasSuffix(token, executableSuffix) {
			// Extract executable name from $(executable)
			// Note: $(executable) can be placed anywhere in the cmd
			executable = token[len(executablePrefix) : len(token)-len(executableSuffix)]
			// Don't add the $(executable) token itself to args
		} else if (len(token) >= 6 && strings.HasPrefix(token, passThroughPrefix) && strings.HasSuffix(token, templateSuffix)) ||
			(len(token) >= 9 && strings.HasPrefix(token, arrayPrefix) && strings.HasSuffix(token, templateSuffix)) {
			// Handle rule 2: ${...arg} or ${array:arg} - pass-through arguments
			var argName string
			if strings.HasPrefix(token, passThroughPrefix) {
				argName = token[len(passThroughPrefix) : len(token)-len(templateSuffix)]
			} else {
				argName = token[len(arrayPrefix) : len(token)-len(templateSuffix)]
			}
			if argValue, exists := argsMap[argName]; exists {
				// Handle []string type for pass-through arguments
				if argSlice, ok := argValue.([]string); ok {
					processedTokens = append(processedTokens, argSlice...)
				}
			}
		} else if len(token) >= minTemplateLen && strings.HasPrefix(token, templatePrefix) && strings.HasSuffix(token, templateSuffix) {
			// Check if this is a Rule 6, 7, or 8 conditional expression
			if conditionalResult, isConditional := processConditionalExpression(token, argsMap); isConditional {
				if conditionalResult != "" {
					processedTokens = append(processedTokens, conditionalResult)
				}
				continue
			}

			// Handle rule 1: ${arg} - direct substitution
			argName := token[len(templatePrefix) : len(token)-len(templateSuffix)]
			if argValue, exists := argsMap[argName]; exists {
				// Handle string type for direct substitution
				if argString, ok := argValue.(string); ok {
					processedTokens = append(processedTokens, argString)
				}
			}
		} else {
			// Regular argument
			processedTokens = append(processedTokens, token)
		}
	}

	// Check if executable was found (it shall be failure if executable is not found)
	if executable == "" {
		return nil, fmt.Errorf("executable not found in command: %s", cmd)
	}

	return &outputStruct{
		executable: executable,
		args:       processedTokens,
	}, nil
}

// processRule9Templates processes Rule 9: ${token array:arg} or ${token ...arg}
// Expands template into space-separated tokens before main tokenization
func processRule9Templates(cmd string, argsMap metadata.ApackArgsMap) string {
	result := ""
	i := 0

	for i < len(cmd) {
		if i < len(cmd)-len(templatePrefix) && cmd[i:i+len(templatePrefix)] == templatePrefix {
			// Find the closing }
			closingPos := strings.Index(cmd[i:], templateSuffix)
			if closingPos == -1 {
				result += string(cmd[i])
				i++
				continue
			}

			closingPos += i
			templateContent := cmd[i+len(templatePrefix) : closingPos] // Content between ${ and }

			// Check if this is a Rule 9 template: contains "array:" or "..."
			if strings.Contains(templateContent, "array:") || strings.Contains(templateContent, "...") {
				var tokenPrefix, argName string

				if strings.Contains(templateContent, "array:") {
					// ${token array:arg} format
					arrayPos := strings.Index(templateContent, "array:")
					tokenPrefix = strings.TrimSpace(templateContent[:arrayPos])
					argName = strings.TrimSpace(templateContent[arrayPos+6:])
				} else if strings.Contains(templateContent, "...") {
					// ${token ...arg} format
					dotsPos := strings.Index(templateContent, "...")
					tokenPrefix = strings.TrimSpace(templateContent[:dotsPos])
					argName = strings.TrimSpace(templateContent[dotsPos+3:])
				}

				// Expand the template if arg exists
				if argValue, exists := argsMap[argName]; exists {
					var expanded string
					if tokenPrefix != "" {
						// Rule 9: Expand with token prefix
						if argSlice, ok := argValue.([]string); ok {
							parts := make([]string, 0, len(argSlice)*2)
							for _, item := range argSlice {
								parts = append(parts, tokenPrefix, item)
							}
							expanded = strings.Join(parts, " ")
						} else if argString, ok := argValue.(string); ok {
							expanded = tokenPrefix + " " + argString
						}
					} else {
						// Rule 2: No token prefix, just expand array
						if argSlice, ok := argValue.([]string); ok {
							expanded = strings.Join(argSlice, " ")
						}
					}

					if len(result) > 0 && result[len(result)-1] != ' ' {
						result += " "
					}
					result += expanded
				}

				i = closingPos + 1
			} else {
				// Not a Rule 9 template, keep as is
				result += cmd[i : closingPos+1]
				i = closingPos + 1
			}
		} else {
			result += string(cmd[i])
			i++
		}
	}

	return result
}

// processBrackets handles rule 3, 4, and 5: [ token ${arg} token ${arg} ... ], [ token ${arg} | token ${arg2} ], and ( token ${arg} | token ${arg2} )
// Rule 3: If any ${arg} inside square brackets is missing from argsMap, the entire bracket section is omitted
// Rule 4: If square bracket contains |, use the FIRST section where all args are present. If none present, ignore block.
// Rule 5: If parentheses contain |, use the FIRST section where all args are present. If none present, return error.
func processBrackets(cmd string, argsMap metadata.ApackArgsMap) (string, error) {
	result := ""
	i := 0

	for i < len(cmd) {
		if cmd[i] == '[' || (cmd[i] == '(' && (i == 0 || cmd[i-1] != '$')) {
			isSquareBracket := cmd[i] == '['
			closingChar := ']'
			if !isSquareBracket {
				closingChar = ')'
			}

			// Find the closing bracket/parenthesis
			bracketEnd := strings.Index(cmd[i:], string(closingChar))
			if bracketEnd == -1 {
				// No closing bracket found, treat as regular text
				result += string(cmd[i])
				i++
				continue
			}

			bracketEnd += i // Convert to absolute position
			bracketContent := cmd[i+1 : bracketEnd]

			// Check if this bracket contains | (rule 4 or 5)
			if strings.Contains(bracketContent, "|") {
				// Rule 4 (square brackets) or Rule 5 (parentheses): Process sections separated by |
				sections := strings.Split(bracketContent, "|")
				foundMatch := false
				for _, section := range sections {
					section = strings.TrimSpace(section)
					if shouldIncludeBracketContent(section, argsMap, !isSquareBracket) {
						// Substitute template values in the selected section
						processedSection := substituteBracketTemplates(section, argsMap)
						if len(strings.TrimSpace(result)) > 0 {
							result += " "
						}
						result += processedSection
						foundMatch = true
						break // Use the FIRST matching section
					}
				}

				// Rule 5: If using parentheses and no match found, return error
				if !isSquareBracket && !foundMatch {
					return "", fmt.Errorf("required parameter is missing in command: %s", cmd)
				}
			} else {
				// Rule 3: Check if all ${arg} patterns in this bracket have values (only for square brackets)
				if isSquareBracket {
					if shouldIncludeBracketContent(bracketContent, argsMap, false) {
						// Substitute template values in the bracket content
						processedContent := substituteBracketTemplates(bracketContent, argsMap)
						if len(strings.TrimSpace(result)) > 0 {
							result += " "
						}
						result += processedContent
					}
				} else {
					// Single section in parentheses - must be present (Rule 5)
					if shouldIncludeBracketContent(bracketContent, argsMap, true) {
						processedContent := substituteBracketTemplates(bracketContent, argsMap)
						if len(strings.TrimSpace(result)) > 0 {
							result += " "
						}
						result += processedContent
					} else {
						return "", fmt.Errorf("required parameter is missing in command: %s", cmd)
					}
				}
			}

			i = bracketEnd + 1
		} else {
			result += string(cmd[i])
			i++
		}
	}

	return result, nil
}

// shouldIncludeBracketContent checks if all ${arg} patterns in bracket content have values in argsMap
// For required parentheses, also checks if args in conditional expressions exist
func shouldIncludeBracketContent(content string, argsMap metadata.ApackArgsMap, isRequired bool) bool {
	tokens := strings.Fields(content)
	var currentFlag string

	for _, token := range tokens {
		if strings.HasPrefix(token, "-") {
			currentFlag = token
		} else if len(token) >= minTemplateLen && strings.HasPrefix(token, templatePrefix) && strings.HasSuffix(token, templateSuffix) {
			// Check if this is a Rule 6, 7, or 8 conditional expression first
			if conditionalResult, isConditional := processConditionalExpression(token, argsMap); isConditional {
				// For conditional expressions in required parentheses (Rule 7 & 8),
				// check if the arg exists when it's required
				if isRequired {
					// Extract the arg name from the conditional
					content := token[len(templatePrefix) : len(token)-len(templateSuffix)] // Remove ${ and }
					questionPos := strings.Index(content, "?")
					if questionPos != -1 {
						conditionPart := strings.TrimSpace(content[:questionPos])

						// Extract arg name (handle ==, !=, or simple presence)
						var argName string
						if strings.Contains(conditionPart, "==") {
							equalPos := strings.Index(conditionPart, "==")
							argName = strings.TrimSpace(conditionPart[:equalPos])
						} else if strings.Contains(conditionPart, "!=") {
							notEqualPos := strings.Index(conditionPart, "!=")
							argName = strings.TrimSpace(conditionPart[:notEqualPos])
						} else {
							argName = conditionPart
						}

						// Check if arg exists in argsMap (Rule 7 & 8 requirement for required parentheses)
						if _, exists := argsMap[argName]; !exists {
							return false
						}
					}
				}

				// For conditional expressions, include if result is not empty
				if conditionalResult == "" {
					return false
				}
				continue
			}

			// Handle regular template checking
			argName := token[len(templatePrefix) : len(token)-len(templateSuffix)]

			// For bracket templates, check both the template name and the flag name
			if _, exists := argsMap[argName]; exists {
				continue // Found by template name
			}

			// For optional square brackets, also check by flag name (without dashes) if there's an associated flag
			// For required parentheses, only the exact template variable name matters
			if !isRequired && currentFlag != "" {
				flagName := strings.TrimLeft(currentFlag, "-")
				if _, exists := argsMap[flagName]; exists {
					continue // Found by flag name
				}
			}

			// Neither template name nor flag name found
			return false
		}
	}

	return true
}

// substituteBracketTemplates substitutes template values in bracket content
func substituteBracketTemplates(content string, argsMap metadata.ApackArgsMap) string {
	tokens := strings.Fields(content)
	result := make([]string, 0, len(tokens))
	var currentFlag string

	for _, token := range tokens {
		if strings.HasPrefix(token, "-") {
			currentFlag = token
			result = append(result, token)
		} else if len(token) >= minTemplateLen && strings.HasPrefix(token, templatePrefix) && strings.HasSuffix(token, templateSuffix) {
			// Check if this is a Rule 6 conditional expression first
			if conditionalResult, isConditional := processConditionalExpression(token, argsMap); isConditional {
				if conditionalResult != "" {
					result = append(result, conditionalResult)
				}
				continue
			}

			// Handle regular Rule 1 template substitution
			argName := token[len(templatePrefix) : len(token)-len(templateSuffix)]

			// First check by template name
			if value, exists := argsMap[argName]; exists {
				if str, ok := value.(string); ok {
					if strings.Contains(str, " ") {
						str = "\"" + str + "\""
					}
					result = append(result, str)
				}
				continue
			}

			// Also check by flag name (without dashes) if there's an associated flag
			if currentFlag != "" {
				flagName := strings.TrimLeft(currentFlag, "-")
				if value, exists := argsMap[flagName]; exists {
					if str, ok := value.(string); ok {
						if strings.Contains(str, " ") {
							str = "\"" + str + "\""
						}
						result = append(result, str)
					}
					continue
				}
			}

			// Neither template name nor flag name found, keep original
			result = append(result, token)
		} else if strings.Contains(token, templatePrefix) {
			// Handle inline template substitution (e.g., ${sdkRoot}/app/zcl/zcl-zap.json)
			processedToken := token
			// Find and replace all ${...} patterns within the token
			for {
				startPos := strings.Index(processedToken, templatePrefix)
				if startPos == -1 {
					break
				}
				endPos := strings.Index(processedToken[startPos:], templateSuffix)
				if endPos == -1 {
					break
				}
				endPos += startPos + len(templateSuffix)

				// Extract the template variable name
				templateVar := processedToken[startPos+len(templatePrefix) : endPos-len(templateSuffix)]

				// Try to substitute the template
				if value, exists := argsMap[templateVar]; exists {
					if str, ok := value.(string); ok {
						if strings.Contains(str, " ") {
							str = "\"" + str + "\""
						}
						processedToken = processedToken[:startPos] + str + processedToken[endPos:]
						continue
					}
				}

				// Template not found or not a string, keep original and move past it
				break
			}
			result = append(result, processedToken)
		} else {
			result = append(result, token)
		}
	}

	return strings.Join(result, " ")
}

// processConditionalExpression handles Rule 6: ${arg ? value1 : value2}, Rule 7: ${arg == value ? value1 : value2}, and Rule 8: ${arg != value ? value1 : value2}
// Returns the result and whether the expression was processed
func processConditionalExpression(token string, argsMap metadata.ApackArgsMap) (string, bool) {
	// Check if this is a conditional expression: ${arg ? value1 : value2} or ${arg == value ? value1 : value2}
	if len(token) < minTemplateLen || !strings.HasPrefix(token, templatePrefix) || !strings.HasSuffix(token, templateSuffix) {
		return token, false
	}

	content := token[len(templatePrefix) : len(token)-len(templateSuffix)] // Remove ${ and }

	// Check for conditional syntax: arg ? value1 : value2 or arg == value ? value1 : value2
	questionPos := strings.Index(content, "?")
	if questionPos == -1 {
		return token, false // Not a conditional expression
	}

	conditionPart := strings.TrimSpace(content[:questionPos])
	remainder := content[questionPos+1:]

	// Split by colon to get value1 and value2
	colonPos := strings.Index(remainder, ":")
	var value1, value2 string
	if colonPos == -1 {
		// No colon found, only value1 present
		value1 = strings.TrimSpace(remainder)
		value2 = ""
	} else {
		value1 = strings.TrimSpace(remainder[:colonPos])
		value2 = strings.TrimSpace(remainder[colonPos+1:])
	}

	// Check if this is Rule 7 (equality), Rule 8 (inequality), or Rule 6 (simple presence check)
	if strings.Contains(conditionPart, "==") {
		// Rule 7: ${arg == value ? value1 : value2}
		equalPos := strings.Index(conditionPart, "==")
		argName := strings.TrimSpace(conditionPart[:equalPos])
		expectedValue := strings.TrimSpace(conditionPart[equalPos+2:])

		if argValue, exists := argsMap[argName]; exists {
			if argString, ok := argValue.(string); ok && argString == expectedValue {
				return value1, true
			}
		}
		return value2, true
	} else if strings.Contains(conditionPart, "!=") {
		// Rule 8: ${arg != value ? value1 : value2}
		notEqualPos := strings.Index(conditionPart, "!=")
		argName := strings.TrimSpace(conditionPart[:notEqualPos])
		expectedValue := strings.TrimSpace(conditionPart[notEqualPos+2:])

		if argValue, exists := argsMap[argName]; exists {
			if argString, ok := argValue.(string); ok && argString != expectedValue {
				return value1, true
			}
		}
		return value2, true
	} else {
		// Rule 6: ${arg ? value1 : value2}
		argName := conditionPart
		if _, exists := argsMap[argName]; exists {
			return value1, true
		} else {
			return value2, true
		}
	}
}

/*
Split a command string into tokens by whitespace while preserving
double-quoted and control character ('${blah ? ..}') regions as single tokens.
Argument values that contain spaces are wrapped in double quotes by
substituteBracketTemplates so they survive tokenization as a single unit.
Surrounding double quotes are stripped from the resulting token. Control
characters are not stripped.

@param cmd - the processed command string that may contain
double-quoted argument values with embedded whitespace
@return a slice of tokens where unquoted regions are split by
whitespace and quoted regions are kept as single tokens with the
surrounding double quotes removed; returns nil for empty input
*/
func splitCommandByWhitespacePreservingControlledSequenceTokens(cmd string) []string {
	var tokens []string
	var current []byte
	// We need to handle whether it's inside quotes OR within a control sequence
	// We don't care which one it is for the tokenizing but we do need to track
	// it to know when we leave them.
	inControlSequence := false
	dropExitCharacter := false
	var exitCharacter byte

	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]

		// Check if this is a sequence character - '"' or '${'
		if inControlSequence {
			if ch == exitCharacter {
				inControlSequence = false
				// Make sure to drop the quotes
				if dropExitCharacter {
					continue
				}
			}
		} else if ch == '"' {
			inControlSequence = true
			exitCharacter = '"'
			dropExitCharacter = true
			continue
		} else if ch == '$' && i+1 < len(cmd) && cmd[i+1] == '{' {
			inControlSequence = true
			exitCharacter = '}'
			dropExitCharacter = false
			// Do not continue here - we want to keep the '$'
		}

		// Tokenize on whitespace if not in a control sequence
		if ch == ' ' && !inControlSequence {
			if len(current) > 0 {
				tokens = append(tokens, string(current))
				current = current[:0]
			}
			continue
		}
		current = append(current, ch)
	}
	if len(current) > 0 {
		tokens = append(tokens, string(current))
	}
	return tokens
}
