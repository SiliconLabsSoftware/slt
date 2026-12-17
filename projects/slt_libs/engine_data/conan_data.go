/*******************************************************************************
 * @file
 * @brief Reading and writing Conan dependency metadata files.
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

//Package engine_data implementation
package engine_data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ConanDeps represents a Conan dependency entry.
type ConanDeps struct {
	Ref   string `json:"ref"`
	Child string `json:"child,omitempty"`
}

type ConanDepsFile interface {
	Write([]byte) (int, error)
	Close() error
}

const DEPS_JSON_FILENAME = "deps.json"

var (
	ConanDepsOsReadFileFunc    = os.ReadFile
	ConanDepsJsonUnmarshalFunc = json.Unmarshal
	ConanDepsOsMkdirAllFunc    = os.MkdirAll
	ConanDepsOsOpenFileFunc    = func(name string, flag int, perm os.FileMode) (ConanDepsFile, error) {
		return os.OpenFile(name, flag, perm)
	}
	ConanDepsJsonMarshalFunc = json.Marshal
	ConanDepsFileWriteFunc   = func(file ConanDepsFile, content []byte) (int, error) {
		return file.Write(content)
	}
	ConanDepsFileCloseFunc = func(file ConanDepsFile) error {
		return file.Close()
	}

	SLT_TEMP_DIR_ARR                = []string{".silabs", "slt", "temp"}
	CoreDependencyOsUserHomeDirFunc = os.UserHomeDir
	CoreDependencyOsMkdirAllFunc    = os.MkdirAll
)

const ERR_MSG_CONAN_DEPS_FILE_PATH_EMPTY = "Conan dependencies file path cannot be empty"
const ERR_MSG_CONAN_DEPS_FILE_READ_FAILED = "failed to read Conan dependencies file"
const ERR_MSG_CONAN_DEPS_FILE_UNMARSHAL_FAILED = "failed to unmarshal Conan dependencies file"

/*
LoadConanDepsFromFile loads Conan dependencies from a JSON file.

@param depsFilePath path to the Conan dependencies JSON file.
@return decoded Conan dependencies.
@return an error when validation, reading, or JSON unmarshaling fails.
*/
func LoadConanDepsFromFile(depsFilePath string) ([]ConanDeps, error) {
	// Validate the dependencies file path.
	if depsFilePath == "" {
		return nil, errors.New(ERR_MSG_CONAN_DEPS_FILE_PATH_EMPTY)
	}

	// Read the dependencies JSON file.
	depsFileData, err := ConanDepsOsReadFileFunc(depsFilePath)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_READ_FAILED, depsFilePath, err)
	}

	// Unmarshal the dependencies JSON content.
	var depsFileContent []ConanDeps
	if err := ConanDepsJsonUnmarshalFunc(depsFileData, &depsFileContent); err != nil {
		return nil, fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_UNMARSHAL_FAILED, depsFilePath, err)
	}

	return depsFileContent, nil
}

const ERR_MSG_CONAN_DEPS_CONTENT_EMPTY = "Conan dependencies content cannot be empty"
const ERR_MSG_CONAN_DEPS_FILE_CREATE_FAILED = "failed to create Conan dependencies file"
const ERR_MSG_CONAN_DEPS_FILE_MARSHAL_FAILED = "failed to marshal Conan dependencies file"
const ERR_MSG_CONAN_DEPS_FILE_OPEN_FAILED = "failed to open Conan dependencies file"
const ERR_MSG_CONAN_DEPS_FILE_WRITE_FAILED = "failed to write Conan dependencies file"
const ERR_MSG_CONAN_DEPS_FILE_INVALID_WRITE = "invalid write to Conan dependencies file"
const ERR_MSG_CONAN_DEPS_FILE_CLOSE_FAILED = "failed to close Conan dependencies file"

/*
WriteConanDepsToFile writes Conan dependencies to a JSON file.

When depsFilePath is omitted or empty, the file is written under the SLT
temporary directory (~/.silabs/slt/temp/deps.json). When provided, the first
value is used as the destination file path.

@param depsFileContent Conan dependencies to marshal and write.
@param depsFilePath optional destination path for the Conan dependencies JSON
file. Omitted or empty uses the default temporary path.
@return path of the written Conan dependencies JSON file.
@return an error when validation, directory creation, marshaling, opening,
writing, or closing fails.
*/
func WriteConanDepsToFile(depsFileContent []ConanDeps, depsFilePath ...string) (string, error) {
	// Validate the dependencies content.
	if len(depsFileContent) == 0 {
		return "", fmt.Errorf(ERR_MSG_CONAN_DEPS_CONTENT_EMPTY)
	}

	var (
		path string
		err  error
	)
	if len(depsFilePath) > 0 && depsFilePath[0] != "" {
		path = depsFilePath[0]
	} else {
		path, err = getTempDepsFilePath()
		if err != nil {
			return "", err
		}
	}

	// Create parent directories for the dependencies file.
	if err := ConanDepsOsMkdirAllFunc(filepath.Dir(path), 0755); err != nil {
		return "", fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_CREATE_FAILED, path, err)
	}

	// Marshal the dependencies content to JSON.
	depsFileData, err := ConanDepsJsonMarshalFunc(depsFileContent)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_MARSHAL_FAILED, path, err)
	}

	// Open the dependencies file for writing.
	depsFile, err := ConanDepsOsOpenFileFunc(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_OPEN_FAILED, path, err)
	}

	// Write the dependencies JSON to the file.
	bytesWritten, err := ConanDepsFileWriteFunc(depsFile, depsFileData)
	if err != nil {
		_ = ConanDepsFileCloseFunc(depsFile)
		return "", fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_WRITE_FAILED, path, err)
	}
	if bytesWritten != len(depsFileData) {
		_ = ConanDepsFileCloseFunc(depsFile)
		return "", fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_INVALID_WRITE, path, io.ErrShortWrite)
	}

	// Close the dependencies file.
	if err := ConanDepsFileCloseFunc(depsFile); err != nil {
		return "", fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_DEPS_FILE_CLOSE_FAILED, path, err)
	}

	return path, nil
}

/*
getTempDepsFilePath builds the default temporary Conan dependencies file path
(~/.silabs/slt/temp/deps.json), creating the temporary directory when needed.

@return path to the temporary dependencies JSON file.
@return an error when the home directory cannot be resolved or the temporary
directory cannot be created.
*/
func getTempDepsFilePath() (string, error) {
	// Get user home directory
	homeDir, err := CoreDependencyOsUserHomeDirFunc()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	// create path using user home dir and relative temp dir path
	tempDirComponents := append([]string{homeDir}, SLT_TEMP_DIR_ARR...)
	tempDir := filepath.Join(tempDirComponents...)
	if err := CoreDependencyOsMkdirAllFunc(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temporary dependencies directory %s: %w", tempDir, err)
	}

	return filepath.Join(tempDir, DEPS_JSON_FILENAME), nil
}
