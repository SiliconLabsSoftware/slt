/*******************************************************************************
 * @file
 * @brief Tests expansion of conditional groups and templates in apack command definitions.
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

// Created by GitHub Copilot
package apack

import (
	"fmt"
	"os"
	"path/filepath"
	"slt/slt_core/metadata"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestParseCliCommandLine tests parseCliCommandLine function with ARGS_TEMPLATES options 1 and 2 examples
func TestParseFunction(t *testing.T) {
	type testCase struct {
		name       string
		cmd        string
		args       metadata.ApackArgsMap
		expected   *outputStruct
		shouldFail bool
	}

	cases := []testCase{
		{
			name: "rule 1, test 1: ${arg}",
			cmd:  "$(myexe) list remote ${id}",
			args: metadata.ApackArgsMap{"id": "123"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "remote", "123"},
			},
			shouldFail: false,
		},
		{
			name: "rule 1, test 2: ${arg}",
			cmd:  "$(myexe) list remote ${id} --non-interactive",
			args: metadata.ApackArgsMap{"id": "123"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "remote", "123", "--non-interactive"},
			},
			shouldFail: false,
		},
		{
			name: "rule 1, test 3: ${arg}",
			cmd:  "list remote $(myexe) ${missing}",
			args: metadata.ApackArgsMap{"id": "123"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "remote"},
			},
			shouldFail: false,
		},
		{
			name: "rule 1, test 4: ${arg}",
			cmd:  "list remote $(myexe) --id ${id}",
			args: metadata.ApackArgsMap{},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "remote", "--id"},
			},
			shouldFail: false,
		},
		{
			name: "rule 1, test 5: ${arg}",
			cmd:  "list remote $(myexe) --id ${id}",
			args: metadata.ApackArgsMap{"data": "123"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "remote", "--id"},
			},
			shouldFail: false,
		},
		{
			name:       "rule 1, test 6: ${arg}",
			cmd:        "list remote $(myexe) ( --id ${id} )",
			args:       metadata.ApackArgsMap{"data": "123"},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 2, test 1: ${array:arg} or ${...arg}",
			cmd:  "$(myexe) list remote ${id} ${...arg}",
			args: metadata.ApackArgsMap{"id": "123", "arg": []string{"--non-interactive", "--json"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "remote", "123", "--non-interactive", "--json"},
			},
			shouldFail: false,
		},
		{
			name: "rule 2, test 2: ${array:arg} or ${...arg}",
			cmd:  "$(myexe) flash ${...arg}",
			args: metadata.ApackArgsMap{"arg": []string{"-h", "--version"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"flash", "-h", "--version"},
			},
			shouldFail: false,
		},
		{
			name: "rule 2, test 3: ${array:arg} or ${...arg}",
			cmd:  "$(myexe) flash test ${array:arg}",
			args: metadata.ApackArgsMap{"arg": []string{"-h", "--verbose"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"flash", "test", "-h", "--verbose"},
			},
			shouldFail: false,
		},
		{
			name: "rule 2, test 4: ${array:arg} or ${...arg}",
			cmd:  "$(myexe) flash ${array:arg}",
			args: metadata.ApackArgsMap{"arg": []string{"-h", "--version"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"flash", "-h", "--version"},
			},
			shouldFail: false,
		},
		{
			name: "rule 3, test 1: [ token1 token2 ... ${arg} ... tokenN ]",
			cmd:  "$(conan_engine) [ --slconf ${slconf}] [ --id ${id} ] [ --myIp ${my-ip} ] --pretty-print",
			args: metadata.ApackArgsMap{"slconf": "my-slconf.slconf", "id": "my-id"},
			expected: &outputStruct{
				executable: "conan_engine",
				args:       []string{"--slconf", "my-slconf.slconf", "--id", "my-id", "--pretty-print"},
			},
			shouldFail: false,
		},
		{
			name: "rule 3, test 2: [ token1 token2 ... ${arg} ... tokenN ]",
			cmd:  "$(commander) device info [ -d ${device} ] [ -d ${part} ] [ --tif ${tif} ] [--port ${port} ]",
			args: metadata.ApackArgsMap{"tif": "my-tif", "device": "my-device", "part": "my-part", "port": "my-port"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"device", "info", "-d", "my-device", "-d", "my-part", "--tif", "my-tif", "--port", "my-port"},
			},
			shouldFail: false,
		},
		{
			name: "rule 3, test 2: [ token1 token2 ... ${arg} ... tokenN ]",
			cmd:  "$(commander) device info [ a b c d ${token} e f g h ]",
			args: metadata.ApackArgsMap{"token": "my-token"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"device", "info", "a", "b", "c", "d", "my-token", "e", "f", "g", "h"},
			},
			shouldFail: false,
		},
		{
			name: "rule 4, test 1: [ token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN ]",
			cmd:  "$(commander) [ --serialno ${sn} | --ip ${addr} ] [ -d ${part} ] ${file}",
			args: metadata.ApackArgsMap{"addr": "my-ip", "part": "mypart", "file": "my-file"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--ip", "my-ip", "-d", "mypart", "my-file"},
			},
			shouldFail: false,
		},
		{
			name: "rule 4, test 2: [ token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN ]",
			cmd:  "$(commander) [ a b ${token1} c d | e f ${token2} g h ]",
			args: metadata.ApackArgsMap{"token1": "my-token-1"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"a", "b", "my-token-1", "c", "d"},
			},
			shouldFail: false,
		},
		{
			name: "rule 4, test 3: [ token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN ]",
			cmd:  "$(commander) [ a b ${token1} c d | e f ${token2} g h ]",
			args: metadata.ApackArgsMap{"token2": "my-token-2"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"e", "f", "my-token-2", "g", "h"},
			},
			shouldFail: false,
		},
		{
			name: "rule 4, test 4: [ token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN ]",
			cmd:  "$(commander) [ --zcl ${zcl.zigbeeZclJsonFile} | --zcl ${sdkRoot}/app/zcl/zcl-zap.json ]",
			args: metadata.ApackArgsMap{"sdkRoot": "my-sdk-root"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--zcl", "my-sdk-root/app/zcl/zcl-zap.json"},
			},
			shouldFail: false,
		},
		{
			name: "rule 5, test 1: ( token ${arg} | token ${arg2} )",
			cmd:  "$(commander) ( --serialno ${sn} | --ip ${addr} ) [ -d ${part} ] ${file}",
			args: metadata.ApackArgsMap{"sn": "my-serial", "part": "mypart", "file": "my-file"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--serialno", "my-serial", "-d", "mypart", "my-file"},
			},
			shouldFail: false,
		},
		{
			name:       "rule 5, test 2: ( token ${arg} | token ${arg2} )",
			cmd:        "$(commander) ( --serialno ${sn} | --ip ${addr} ) [ -d ${part} ] ${file}",
			args:       metadata.ApackArgsMap{"file": "my-file"},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 5, test 3: ( token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN )",
			cmd:  "$(commander) ( a b ${token1} c d | e f ${token2} g h )",
			args: metadata.ApackArgsMap{"token1": "my-token-1"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"a", "b", "my-token-1", "c", "d"},
			},
			shouldFail: false,
		},
		{
			name: "rule 5, test 4: ( token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN )",
			cmd:  "$(commander) ( a b ${token1} c d | e f ${token2} g h )",
			args: metadata.ApackArgsMap{"token2": "my-token-2"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"e", "f", "my-token-2", "g", "h"},
			},
			shouldFail: false,
		},
		{
			name:       "rule 5, test 5: ( token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN )",
			cmd:        "$(commander) ( a b ${token1} c d | e f ${token2} g h )",
			args:       metadata.ApackArgsMap{"token": "my-token"},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 5, test 5: ( token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN )",
			cmd:  "$(test_apack) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ --tif ${tif} ] [ --address ${start}] [ ${run?:--halt} ] [ ${erasemode==full?--masserase:} ] [ --speed ${jlinkspeedkhz} ] [ -d ${part} ] [ --tokengroup znet --tokenfile ${encryptionKey} ] [ --tokenfile ${signingKey} ] ${file} [ ${bootImage} ]",
			args: metadata.ApackArgsMap{
				"serialno": "12323232",
				"address":  "address",
			},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 5, test 6: ( token1 token2 ... ${arg} ... tokenN | token1 token1 ... ${arg2} ... tokenN )",
			cmd:  "$(test_apack) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ --tif ${tif} ] [ --address ${start}] [ ${run?:--halt} ] [ ${erasemode==full?--masserase:} ] [ --speed ${jlinkspeedkhz} ] [ -d ${part} ] [ --tokengroup znet --tokenfile ${encryptionKey} ] [ --tokenfile ${signingKey} ] ${file} [ ${bootImage} ]",
			args: metadata.ApackArgsMap{
				"serialno": "12323232",
				"addr":     "address",
			},
			expected: &outputStruct{
				executable: "test_apack",
				args:       []string{"--apack", "flash", "--ip", "address", "--halt"},
			},
			shouldFail: false,
		},
		// Rule 6 tests - conditional expressions
		{
			name: "rule 6, test 1: ${ arg ? value1 : value2 }",
			cmd:  "$(commander) adapter reset ( --serialno ${sn} | --ip ${addr} ) ${json?--json:--apack}",
			args: metadata.ApackArgsMap{"sn": "my-serial", "json": "true"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"adapter", "reset", "--serialno", "my-serial", "--json"},
			},
			shouldFail: false,
		},
		{
			name: "rule 6, test 2: ${ arg ? value1 : value2 }",
			cmd:  "$(commander) adapter reset ( --serialno ${sn} | --ip ${addr} ) ${json?--json:--apack}",
			args: metadata.ApackArgsMap{"sn": "my-serial"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"adapter", "reset", "--serialno", "my-serial", "--apack"},
			},
			shouldFail: false,
		},
		{
			name: "rule 6, test 3: ${ arg ? value1 : value2 }",
			cmd:  "$(commander) adapter reset ( --serialno ${sn} | --ip ${addr} ) [ ${json?--json:--apack} ]",
			args: metadata.ApackArgsMap{"sn": "my-serial", "json": "true"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"adapter", "reset", "--serialno", "my-serial", "--json"},
			},
			shouldFail: false,
		},
		{
			name: "rule 6, test 4: ${ arg ? value1 : value2 }",
			cmd:  "$(commander) adapter reset ( --serialno ${sn} | --ip ${addr} ) [ ${json?--json:--apack} ]",
			args: metadata.ApackArgsMap{"sn": "my-serial"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"adapter", "reset", "--serialno", "my-serial", "--apack"},
			},
			shouldFail: false,
		},
		{
			name: "rule 6, test 5: ${ arg ? value1 : value2 }",
			cmd:  "$(commander) manufacturing info [ -d ${part} ] ( --serialno ${sn} | --ip ${addr} ) [ ${json?--json:} ]",
			args: metadata.ApackArgsMap{"sn": "my-serial", "part": "my-part", "json": "true"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"manufacturing", "info", "-d", "my-part", "--serialno", "my-serial", "--json"},
			},
			shouldFail: false,
		},
		{
			name: "rule 6, test 6: ${ arg ? value1 : value2 }",
			cmd:  "$(commander) manufacturing info [ -d ${part} ] [ --serialno ${sn} | --ip ${addr} ] [ ${json?--json:} ]",
			args: metadata.ApackArgsMap{"part": "my-part"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"manufacturing", "info", "-d", "my-part"},
			},
			shouldFail: false,
		},
		{
			name:       "rule 6, test 7: ${ arg ? value1 : value2 }",
			cmd:        "$(commander) manufacturing info [ -d ${part} ] [ --serialno ${sn} | --ip ${addr} ] ( ${json?--json:} )",
			args:       metadata.ApackArgsMap{"part": "my-part"},
			expected:   nil,
			shouldFail: true,
		},
		// Rule 7 tests - equality conditional expressions
		{
			name: "rule 7, test 1: ${ arg == value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:--noerase} ]",
			args: metadata.ApackArgsMap{"external": "true", "addr": "my-ip", "erasemode": "full"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "extflash", "write", "--ip", "my-ip", "--masserase"},
			},
			shouldFail: false,
		},
		{
			name: "rule 7, test 2: ${ arg == value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:--noerase} ]",
			args: metadata.ApackArgsMap{"addr": "my-ip", "erasemode": "none"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "flash", "--ip", "my-ip", "--noerase"},
			},
			shouldFail: false,
		},
		{
			name:       "rule 7, test 3: ${ arg == value ? value1 : value2 }",
			cmd:        "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) ( ${erasemode==full?--masserase:} )",
			args:       metadata.ApackArgsMap{"addr": "my-ip"},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 7, test 4: ${ arg == value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:} ]",
			args: metadata.ApackArgsMap{"addr": "my-ip", "erasemode": "full"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "flash", "--ip", "my-ip", "--masserase"},
			},
			shouldFail: false,
		},
		{
			name: "rule 7, test 5: ${ arg == value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:} ]",
			args: metadata.ApackArgsMap{"addr": "my-ip", "erasemode": "partial"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "flash", "--ip", "my-ip"},
			},
			shouldFail: false,
		},
		{
			name: "rule 7, test 6: ${ arg == value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode==full?--masserase:} ]",
			args: metadata.ApackArgsMap{"addr": "my-ip", "erasemode": "partial", "external": "true"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "extflash", "write", "--ip", "my-ip"},
			},
			shouldFail: false,
		},
		{
			name: "rule 7, test 7: spaced ${ arg == value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external ? extflash : flash} ${ external ? write : } ( --serialno ${sn} | --ip ${addr} ) [ ${ erasemode == full ? --masserase : } ]",
			args: metadata.ApackArgsMap{"external": "true", "addr": "my-ip"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "extflash", "write", "--ip", "my-ip"},
			},
			shouldFail: false,
		},
		// Rule 8 tests - inequality conditional expressions
		{
			name: "rule 8, test 1: ${ arg != value ? value1 : value2 }",
			cmd:  "$(commander) [ ${erasemode!=full?--masserase:--noerase} ]",
			args: metadata.ApackArgsMap{"erasemode": "default"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--masserase"},
			},
			shouldFail: false,
		},
		{
			name: "rule 8, test 2: ${ arg != value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) [ ${erasemode!=full?--masserase:--noerase} ]",
			args: metadata.ApackArgsMap{"addr": "my-ip", "erasemode": "full"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--apack", "flash", "--ip", "my-ip", "--noerase"},
			},
			shouldFail: false,
		},
		{
			name: "rule 8, test 3: ${ arg != value ? value1 : value2 }",
			cmd:  "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) ( ${erasemode!=full?--masserase:--noerase} )",
			args: metadata.ApackArgsMap{"addr": "my-ip"},
			expected: &outputStruct{
				executable: "commander",
				args:       nil,
			},
			shouldFail: true,
		},
		{
			name:       "rule 8, test 4: ${ arg != value ? value1 : value2 }",
			cmd:        "$(commander) --apack ${external?extflash:flash} ${external?write:} ( --serialno ${sn} | --ip ${addr} ) ( ${erasemode!=full?--masserase:} )",
			args:       metadata.ApackArgsMap{"addr": "my-ip"},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 8, test 5: ${ arg != value ? value1 : value2 }",
			cmd:  "$(commander) [ ${erasemode!=full?--masserase:} ]",
			args: metadata.ApackArgsMap{"erasemode": "full"},
			expected: &outputStruct{
				executable: "commander",
				args:       nil,
			},
			shouldFail: false,
		},
		{
			name: "rule 8, test 6: ${ arg != value ? value1 : value2 }",
			cmd:  "$(commander) [ ${erasemode!=full?--masserase:} ]",
			args: metadata.ApackArgsMap{"erasemode": "none"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--masserase"},
			},
			shouldFail: false,
		},
		{
			name: "rule 8, test 7: spaced ${ arg != value ? value1 : value2 }",
			cmd:  "$(commander) [ ${ erasemode != full ? --masserase : } ]",
			args: metadata.ApackArgsMap{"erasemode": "none"},
			expected: &outputStruct{
				executable: "commander",
				args:       []string{"--masserase"},
			},
			shouldFail: false,
		},
		{
			name: "rule 9, test 1: ${token array:arg}  or ${token ...arg}",
			cmd:  "$(myexe) list ${--id array:arg}",
			args: metadata.ApackArgsMap{"arg": []string{"id1", "id2", "id3"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "--id", "id1", "--id", "id2", "--id", "id3"},
			},
			shouldFail: false,
		},
		{
			name: "rule 9, test 2: ${token array:arg}  or ${token ...arg}",
			cmd:  "$(myexe) list ${--id ...arg}",
			args: metadata.ApackArgsMap{"arg": []string{"id1", "id2", "id3"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "--id", "id1", "--id", "id2", "--id", "id3"},
			},
			shouldFail: false,
		},
		{
			name: "rule 9, test 3: ${token array:arg}  or ${token ...arg}",
			cmd:  "$(myexe) list ${--id ...arg}",
			args: metadata.ApackArgsMap{"arg": []string{"id1"}},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"list", "--id", "id1"},
			},
			shouldFail: false,
		},
		{
			name: "rule 10, test 1: $(executable)",
			cmd:  "some text $(conan_engine) more text [ --slconf ${slconf} ] [ --id ${id} ] [ --myIp ${my-ip} ] --pretty-print",
			args: metadata.ApackArgsMap{"slconf": "my-slconf.slconf", "id": "my-id"},
			expected: &outputStruct{
				executable: "conan_engine",
				args:       []string{"some", "text", "more", "text", "--slconf", "my-slconf.slconf", "--id", "my-id", "--pretty-print"},
			},
			shouldFail: false,
		},
		{
			name:       "rule 10, test 2: $(executable)",
			cmd:        "some text more text [ --slconf ${slconf} ] [ --id ${id} ] [ --myIp ${my-ip} ] --pretty-print",
			args:       metadata.ApackArgsMap{"slconf": "my-slconf.slconf", "id": "my-id"},
			expected:   nil,
			shouldFail: true,
		},
		{
			name: "rule 10, test 3: $(executable)",
			cmd:  "$(python) build.py [ --slconf ${slconf} ] ${...arg}",
			args: nil,
			expected: &outputStruct{
				executable: "python",
				args:       []string{"build.py"},
			},
			shouldFail: false,
		},
		// Verify bracket-substituted value containing spaces is preserved as a single arg
		{
			name: "space in bracket value: [ --path ${path} ]",
			cmd:  `$(myexe) [ --path ${path} ]`,
			args: metadata.ApackArgsMap{"path": `C:\Program Files\My App`},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"--path", `C:\Program Files\My App`},
			},
			shouldFail: false,
		},
		// Verify required-parentheses substituted value containing spaces is preserved
		{
			name: "space in required parentheses value: ( --name ${name} | --alias ${alias} )",
			cmd:  "$(myexe) ( --name ${name} | --alias ${alias} )",
			args: metadata.ApackArgsMap{"name": "John Doe"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"--name", "John Doe"},
			},
			shouldFail: false,
		},
		// Verify multiple brackets each containing space values are all preserved
		{
			name: "multiple brackets with space values: [ --src ${src} ] [ --dst ${dst} ]",
			cmd:  "$(myexe) [ --src ${src} ] [ --dst ${dst} ]",
			args: metadata.ApackArgsMap{"src": "path one", "dst": "path two"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"--src", "path one", "--dst", "path two"},
			},
			shouldFail: false,
		},
		// Verify mix of plain and space-containing values across brackets
		{
			name: "mix of space and non-space bracket values: [ --id ${id} ] [ --path ${path} ]",
			cmd:  "$(myexe) [ --id ${id} ] [ --path ${path} ]",
			args: metadata.ApackArgsMap{"id": "123", "path": "my folder"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"--id", "123", "--path", "my folder"},
			},
			shouldFail: false,
		},
		// Verify pipe-separated bracket with space value selects the correct section
		{
			name: "pipe bracket with space value: [ --dir ${dir} | --file ${file} ]",
			cmd:  "$(myexe) [ --dir ${dir} | --file ${file} ]",
			args: metadata.ApackArgsMap{"dir": "some directory"},
			expected: &outputStruct{
				executable: "myexe",
				args:       []string{"--dir", "some directory"},
			},
			shouldFail: false,
		},
	}

	for _, theCase := range cases {
		t.Run(theCase.name, func(t *testing.T) {
			result, err := parseFunction(theCase.cmd, theCase.args)

			if theCase.shouldFail {
				assert.Error(t, err)
			} else {
				errorLbl := theCase.name + " - " + theCase.cmd
				assert.NoError(t, err, errorLbl)
				assert.NotNil(t, result, errorLbl)
				assert.Equal(t, theCase.expected.executable, result.executable, errorLbl)
				assert.Equal(t, theCase.expected.args, result.args, errorLbl)
			}
		})
	}
}

// Created by GitHub Copilot
// TestFlagNameSubstitution tests lines 546-552: when template variable doesn't match by name
// but matches by flag name (without dashes)
func TestFlagNameSubstitution(t *testing.T) {
	// Test case where argsMap has "id" (flag name) but template is ${value}
	// The code should find it by the preceding flag "--id"
	cmd := "$(myexe) [ --id ${value} ]"
	args := metadata.ApackArgsMap{"id": "123"}

	result, err := parseFunction(cmd, args)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "myexe", result.executable)
	assert.Equal(t, []string{"--id", "123"}, result.args)
}

// Created by GitHub Copilot
// TestTemplateNotFoundKeepOriginal tests lines 555-557: when neither template name
// nor flag name is found, keep the original token
func TestTemplateNotFoundKeepOriginal(t *testing.T) {
	// Call substituteBracketTemplates directly (package-private function)
	// to test the case where a template doesn't exist
	content := "${missing}"
	args := metadata.ApackArgsMap{"existing": "value"}

	result := substituteBracketTemplates(content, args)

	// Line 557 should keep the original token
	assert.Equal(t, "${missing}", result)
}

// Created by GitHub Copilot
// TestParseFunction_EmptyCommand tests line 215: when command is empty string
func TestParseFunction_EmptyCommand(t *testing.T) {
	cmd := ""
	args := metadata.ApackArgsMap{"id": "123"}

	result, err := parseFunction(cmd, args)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "", result.executable)
	assert.Empty(t, result.args)
}

// Created by GitHub Copilot
// TestParseFunction_EmptyTokens tests line 230: when tokens array is empty after processing
func TestParseFunction_EmptyTokens(t *testing.T) {
	// Use only optional brackets with missing args - all content will be removed
	cmd := "[ ${missing1} ] [ ${missing2} ]"
	args := metadata.ApackArgsMap{}

	result, err := parseFunction(cmd, args)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "", result.executable)
	assert.Empty(t, result.args)
}

// TestSplitCommandByWhitespacePreservingControlledSequenceTokens verifies the quote-aware
// tokenizer splits by whitespace and keeps double-quoted regions as single tokens
// with the surrounding quotes stripped.
func TestSplitCommandByWhitespacePreservingControlledSequenceTokens(t *testing.T) {
	type testCase struct {
		name     string
		input    string
		expected []string
	}

	cases := []testCase{
		// Verify empty input returns nil
		{
			name:     "empty string",
			input:    "",
			expected: nil,
		},
		// Verify a single unquoted token is returned as-is
		{
			name:     "no quotes, single token",
			input:    "hello",
			expected: []string{"hello"},
		},
		// Verify multiple unquoted tokens split by whitespace
		{
			name:     "no quotes, multiple tokens",
			input:    "hello world foo",
			expected: []string{"hello", "world", "foo"},
		},
		// Verify a fully quoted value becomes one token with quotes stripped
		{
			name:     "single quoted value",
			input:    `"hello world"`,
			expected: []string{"hello world"},
		},
		// Verify a quoted value surrounded by plain tokens is preserved as one token
		{
			name:     "quoted value among plain tokens",
			input:    `--flag "my value" --other`,
			expected: []string{"--flag", "my value", "--other"},
		},
		// Verify multiple quoted values are each kept as single tokens
		{
			name:     "multiple quoted values",
			input:    `"first val" middle "second val"`,
			expected: []string{"first val", "middle", "second val"},
		},
		// Verify consecutive spaces are collapsed like strings.Fields
		{
			name:     "consecutive spaces",
			input:    "  hello   world  ",
			expected: []string{"hello", "world"},
		},
		// Verify a quoted value containing multiple spaces and backslashes is kept intact
		{
			name:     "quoted value with multiple spaces",
			input:    `--path "C:\Program Files\My App"`,
			expected: []string{"--path", `C:\Program Files\My App`},
		},
		// Verify a quoted value containing multiple spaces and backslashes is kept intact
		{
			name:     "quoted value with control characters spaces",
			input:    `${ --path "C:\Program Files\My App" }`,
			expected: []string{`${ --path "C:\Program Files\My App" }`},
		},
		// Verify a quoted value containing multiple spaces and backslashes is kept intact
		{
			name:     "quoted value with control characters spaces",
			input:    `" boomslang ${ --path "C:\Program Files\My App" } "`,
			expected: []string{` boomslang ${ --path C:\Program`, `Files\My`, `App } `},
		},
	}

	for _, theCase := range cases {
		t.Run(theCase.name, func(t *testing.T) {
			result := splitCommandByWhitespacePreservingControlledSequenceTokens(theCase.input)
			assert.Equal(t, theCase.expected, result)
		})
	}
}

func TestApackEngine(t *testing.T) {
	type testCase struct {
		name         string
		cmd          string
		args         []string
		expectedExec string
		expectedArgs []string
		shouldFail   bool
		errorMsg     string
		slconf       string
		slt          string
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	slConfTest := filepath.Join(wd, "file.slconf")
	sltTest := filepath.Join(wd, "slt.exe")

	cases := []testCase{
		{
			name:         "test 1",
			cmd:          "$(python) build.py [ --slconf ${my-conf} ]",
			args:         []string{"build.py", "--slconf", "my-slconf.slconf"},
			expectedExec: "python",
			expectedArgs: []string{"build.py", "--slconf", "my-slconf.slconf"},
			shouldFail:   false,
		},
		{
			name:         "test 2",
			cmd:          "$(python) build.py ( --slconf ${my-conf} )",
			args:         []string{"build.py", "--my-conf", "my-slconf.slconf"},
			expectedExec: "",
			expectedArgs: []string{""},
			shouldFail:   true,
		},
		{
			name:         "test 3",
			cmd:          "$(conan_engine) initialize [ --source ${source} ] [ ${silent?--silent:} ]",
			args:         []string{"initialize", "silent", "--source", "my-source"},
			expectedExec: "conan_engine",
			expectedArgs: []string{"initialize", "--source", "my-source", "--silent"},
			shouldFail:   false,
		},
		{
			name:         "test 4",
			cmd:          "$(conan_engine) initialize ( --source ${source} ) ( ${silent?--silent:} )",
			args:         []string{"initialize", "--source", "my-source"},
			expectedExec: "",
			expectedArgs: []string{""},
			shouldFail:   true,
		},
		{
			name:         "test 5",
			cmd:          "$(conan_engine) initialize [ --source ${source} ] ( ${silent?--silent:} )",
			args:         []string{"initialize", "--source", "my-source"},
			expectedExec: "",
			expectedArgs: []string{""},
			shouldFail:   true,
		},
		{
			name:         "test 6",
			cmd:          "$(conan_engine) initialize [ --source ${source} ] ( ${silent?--silent:--loud} )",
			args:         []string{"initialize"},
			expectedExec: "conan_engine",
			expectedArgs: []string{"initialize", "--loud"},
			shouldFail:   true,
		},
		{
			name:         "test 7",
			cmd:          "$(python) build.py --slt-location ${slt}  [ --my-slconf ${slconf} ] ${...arg}",
			args:         []string{"build.py", "--special-build-param", "boom"},
			expectedExec: "python",
			expectedArgs: []string{"build.py", "--slt-location", sltTest, "--my-slconf", slConfTest, "--special-build-param", "boom"},
			shouldFail:   false,
			slconf:       slConfTest,
			slt:          sltTest,
		},
	}

	for _, theCase := range cases {
		t.Run(theCase.name, func(t *testing.T) {
			// Step 1: Convert args to map using argsToMap
			argsMap, err := argsToMap(theCase.cmd, theCase.args, theCase.slconf, theCase.slt)
			assert.NoError(t, err)
			assert.NotNil(t, argsMap)

			// Step 2: Use the result to parse the command line
			result, err := parseFunction(theCase.cmd, argsMap)
			if theCase.shouldFail {
				assert.Error(t, err)
				if theCase.errorMsg != "" {
					assert.Contains(t, err.Error(), theCase.errorMsg)
				}
			} else {
				assert.Equal(t, theCase.expectedExec, result.executable)
				assert.Equal(t, theCase.expectedArgs, result.args)
			}
		})
	}
}
