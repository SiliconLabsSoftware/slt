/*******************************************************************************
 * @file
 * @brief Tests reading and writing Conan dependency metadata files.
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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

const conanDepsFileSample = `[
	{
		"ref": "gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b"
	},
	{
		"ref": "platform_core/1.1.0@silabs#b18d88b8631ecad8fe431d14a59b2f87"
	},
	{
		"ref": "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
		"child": "python_requires"
	}
]`

type conanDepsTestFile struct {
	writeFunc func([]byte) (int, error)
	closeFunc func() error
}

func (file *conanDepsTestFile) Write(content []byte) (int, error) {
	return file.writeFunc(content)
}

func (file *conanDepsTestFile) Close() error {
	return file.closeFunc()
}

func resetConanDepsFunctions(t *testing.T) {
	originalReadFile := ConanDepsOsReadFileFunc
	originalUnmarshal := ConanDepsJsonUnmarshalFunc
	originalMkdirAll := ConanDepsOsMkdirAllFunc
	originalOpenFile := ConanDepsOsOpenFileFunc
	originalMarshal := ConanDepsJsonMarshalFunc
	originalWrite := ConanDepsFileWriteFunc
	originalClose := ConanDepsFileCloseFunc
	originalUserHomeDir := CoreDependencyOsUserHomeDirFunc
	originalTempMkdirAll := CoreDependencyOsMkdirAllFunc

	t.Cleanup(func() {
		ConanDepsOsReadFileFunc = originalReadFile
		ConanDepsJsonUnmarshalFunc = originalUnmarshal
		ConanDepsOsMkdirAllFunc = originalMkdirAll
		ConanDepsOsOpenFileFunc = originalOpenFile
		ConanDepsJsonMarshalFunc = originalMarshal
		ConanDepsFileWriteFunc = originalWrite
		ConanDepsFileCloseFunc = originalClose
		CoreDependencyOsUserHomeDirFunc = originalUserHomeDir
		CoreDependencyOsMkdirAllFunc = originalTempMkdirAll
	})
}

/*
Test Case: verifies an empty path is rejected.
*/
func TestConanDeps_LoadConanDepsFromFile_EmptyPath(t *testing.T) {
	// Load dependencies with an empty file path.
	deps, err := LoadConanDepsFromFile("")

	// Verify the validation error and nil dependencies.
	assert.Nil(t, deps)
	assert.ErrorContains(t, err, "cannot be empty")
}

/*
Test Case:  verifies read errors are returned.
*/
func TestConanDeps_LoadConanDepsFromFile_ReadError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)

	// Return a read error from the file reader.
	ConanDepsOsReadFileFunc = func(string) ([]byte, error) {
		return nil, errors.New("read error")
	}

	// Load dependencies from the injected failing reader.
	deps, err := LoadConanDepsFromFile("conan_deps.json")

	// Verify the read error and nil dependencies.
	assert.Nil(t, deps)
	assert.ErrorContains(t, err, "read error")
}

/*
Test Case: verifies invalid JSON is rejected.
*/
func TestConanDeps_LoadConanDepsFromFile_MalformedJSON(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)

	// Return malformed JSON from the file reader.
	ConanDepsOsReadFileFunc = func(string) ([]byte, error) {
		return []byte(`[{"ref": "dependency",}]`), nil
	}

	// Load dependencies from malformed JSON content.
	deps, err := LoadConanDepsFromFile("conan_deps.json")

	// Verify the JSON error and nil dependencies.
	assert.Nil(t, deps)
	assert.ErrorContains(t, err, "unmarshal")
}

/*
Test Case:  verifies unmarshal errors are returned.
*/
func TestConanDeps_LoadConanDepsFromFile_UnmarshalError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)

	// Return valid JSON from the file reader.
	ConanDepsOsReadFileFunc = func(string) ([]byte, error) {
		return []byte(conanDepsFileSample), nil
	}

	// Return an unmarshal error from the JSON decoder.
	ConanDepsJsonUnmarshalFunc = func([]byte, any) error {
		return errors.New("unmarshal error")
	}

	// Load dependencies from the injected decoder.
	deps, err := LoadConanDepsFromFile("conan_deps.json")

	// Verify the unmarshal error and nil dependencies.
	assert.Nil(t, deps)
	assert.ErrorContains(t, err, "unmarshal error")
}

/*
Test Case:  verifies valid dependencies are loaded.
*/
func TestConanDeps_LoadConanDepsFromFile_Success(t *testing.T) {
	// Create a temporary dependencies JSON file.
	depsFilePath := filepath.Join(slttestlib.TempDir(t), "conan_deps.json")
	err := os.WriteFile(depsFilePath, []byte(conanDepsFileSample), 0644)
	assert.NoError(t, err)

	// Load dependencies from the temporary JSON file.
	deps, err := LoadConanDepsFromFile(depsFilePath)

	// Verify all dependency values were decoded.
	if assert.NoError(t, err) && assert.Len(t, deps, 3) {
		assert.Equal(t, "gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b", deps[0].Ref)
		assert.Empty(t, deps[0].Child)
		assert.Equal(t, "python_requires", deps[2].Child)
	}
}

/*
Test Case:  verifies empty content is rejected.
*/
func TestConanDeps_WriteConanDepsToFile_EmptyContent(t *testing.T) {
	// Write an empty dependency slice.
	depsFilePath, err := WriteConanDepsToFile([]ConanDeps{})

	// Verify the validation error.
	assert.Empty(t, depsFilePath)
	assert.ErrorContains(t, err, "content cannot be empty")
}

/*
Test Case:  verifies directory errors are returned.
*/
func TestConanDeps_WriteConanDepsToFile_MkdirError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)
	CoreDependencyOsUserHomeDirFunc = func() (string, error) {
		return slttestlib.TempDir(t), nil
	}

	// Return a directory creation error.
	ConanDepsOsMkdirAllFunc = func(string, os.FileMode) error {
		return errors.New("mkdir error")
	}

	// Write dependencies with the injected directory failure.
	depsFilePath, err := WriteConanDepsToFile([]ConanDeps{{Ref: "dependency"}})

	// Verify the directory creation error.
	assert.Empty(t, depsFilePath)
	assert.ErrorContains(t, err, "mkdir error")
}

/*
Test Case:  verifies marshal errors are returned.
*/
func TestConanDeps_WriteConanDepsToFile_MarshalError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)
	CoreDependencyOsUserHomeDirFunc = func() (string, error) {
		return slttestlib.TempDir(t), nil
	}

	// Return a marshal error from the JSON encoder.
	ConanDepsJsonMarshalFunc = func(any) ([]byte, error) {
		return nil, errors.New("marshal error")
	}

	// Write dependencies with the injected marshal failure.
	depsFilePath, err := WriteConanDepsToFile([]ConanDeps{{Ref: "dependency"}})

	// Verify the marshal error.
	assert.Empty(t, depsFilePath)
	assert.ErrorContains(t, err, "marshal error")
}

/*
Test Case:  verifies open errors are returned.
*/
func TestConanDeps_WriteConanDepsToFile_OpenError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)
	CoreDependencyOsUserHomeDirFunc = func() (string, error) {
		return slttestlib.TempDir(t), nil
	}

	// Return an open error from the file opener.
	ConanDepsOsOpenFileFunc = func(string, int, os.FileMode) (ConanDepsFile, error) {
		return nil, errors.New("open error")
	}

	// Write dependencies with the injected open failure.
	depsFilePath, err := WriteConanDepsToFile([]ConanDeps{{Ref: "dependency"}})

	// Verify the open error.
	assert.Empty(t, depsFilePath)
	assert.ErrorContains(t, err, "open error")
}

/*
Test Case: verifies write errors are returned.
*/
func TestConanDeps_WriteConanDepsToFile_WriteError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)
	CoreDependencyOsUserHomeDirFunc = func() (string, error) {
		return slttestlib.TempDir(t), nil
	}

	// Return an in-memory file from the file opener.
	ConanDepsOsOpenFileFunc = func(string, int, os.FileMode) (ConanDepsFile, error) {
		return &conanDepsTestFile{
			writeFunc: func(content []byte) (int, error) {
				return len(content), nil
			},
			closeFunc: func() error {
				return nil
			},
		}, nil
	}

	// Return a write error from the file writer.
	ConanDepsFileWriteFunc = func(ConanDepsFile, []byte) (int, error) {
		return 0, errors.New("write error")
	}

	// Write dependencies with the injected write failure.
	depsFilePath, err := WriteConanDepsToFile([]ConanDeps{{Ref: "dependency"}})

	// Verify the write error.
	assert.Empty(t, depsFilePath)
	assert.ErrorContains(t, err, "write error")
}

/*
Test Case:  verifies close errors are returned.
*/
func TestConanDeps_WriteConanDepsToFile_CloseError(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)
	CoreDependencyOsUserHomeDirFunc = func() (string, error) {
		return slttestlib.TempDir(t), nil
	}

	// Return a file that closes with an error.
	ConanDepsOsOpenFileFunc = func(string, int, os.FileMode) (ConanDepsFile, error) {
		return &conanDepsTestFile{
			writeFunc: func(content []byte) (int, error) {
				return len(content), nil
			},
			closeFunc: func() error {
				return errors.New("close error")
			},
		}, nil
	}

	// Write dependencies to the injected file.
	depsFilePath, err := WriteConanDepsToFile([]ConanDeps{{Ref: "dependency"}})

	// Verify the close error.
	assert.Empty(t, depsFilePath)
	assert.ErrorContains(t, err, "close error")
}

/*
Test Case:  verifies dependencies are persisted as JSON.
*/
func TestConanDeps_WriteConanDepsToFile_Success(t *testing.T) {
	// Restore injected functions after the test.
	resetConanDepsFunctions(t)

	// Define the dependencies to write.
	deps := []ConanDeps{
		{Ref: "gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b"},
		{Ref: "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", Child: "python_requires"},
	}

	// Configure the temporary home used to derive the output path.
	homeDir := slttestlib.TempDir(t)
	CoreDependencyOsUserHomeDirFunc = func() (string, error) {
		return homeDir, nil
	}

	// Write dependencies to the JSON file.
	depsFilePath, err := WriteConanDepsToFile(deps)

	// Read the JSON content written to the file.
	depsFileData, readErr := os.ReadFile(depsFilePath)
	// Decode the written JSON content.
	var writtenDeps []ConanDeps
	unmarshalErr := json.Unmarshal(depsFileData, &writtenDeps)

	// Verify the file was written and its content round-trips.
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(homeDir, ".silabs", "slt", "temp", "deps.json"), depsFilePath)
	assert.NoError(t, readErr)
	assert.NoError(t, unmarshalErr)
	assert.Equal(t, deps, writtenDeps)
}

/*
Test Case: verifies temporary dependency path creation and error handling.
*/
func TestGetTempDepsFilePath(t *testing.T) {
	homeDirErr := errors.New("user home directory error")
	mkdirErr := errors.New("mkdir error")

	tests := []struct {
		name            string
		userHomeDirFunc func() (string, error)
		mkdirAllFunc    func(string, os.FileMode) error
		wantPath        string
		wantErr         error
		wantMkdirCalled bool
		wantCreatedDir  string
		wantCreatedMode os.FileMode
	}{
		{
			name: "success",
			userHomeDirFunc: func() (string, error) {
				return "test-home", nil
			},
			wantPath:        filepath.Join("test-home", ".silabs", "slt", "temp", "deps.json"),
			wantMkdirCalled: true,
			wantCreatedDir:  filepath.Join("test-home", ".silabs", "slt", "temp"),
			wantCreatedMode: 0755,
		},
		{
			name: "user home directory error",
			userHomeDirFunc: func() (string, error) {
				return "", homeDirErr
			},
			wantErr: homeDirErr,
		},
		{
			name: "temporary directory creation error",
			userHomeDirFunc: func() (string, error) {
				return "test-home", nil
			},
			mkdirAllFunc: func(string, os.FileMode) error {
				return mkdirErr
			},
			wantErr:         mkdirErr,
			wantMkdirCalled: true,
			wantCreatedDir:  filepath.Join("test-home", ".silabs", "slt", "temp"),
			wantCreatedMode: 0755,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConanDepsFunctions(t)

			var createdDir string
			var createdMode os.FileMode
			mkdirCalled := false
			CoreDependencyOsUserHomeDirFunc = tt.userHomeDirFunc
			CoreDependencyOsMkdirAllFunc = func(path string, mode os.FileMode) error {
				mkdirCalled = true
				createdDir = path
				createdMode = mode
				if tt.mkdirAllFunc != nil {
					return tt.mkdirAllFunc(path, mode)
				}
				return nil
			}

			depsFilePath, err := getTempDepsFilePath()

			assert.Equal(t, tt.wantPath, depsFilePath)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantMkdirCalled, mkdirCalled)
			assert.Equal(t, tt.wantCreatedDir, createdDir)
			assert.Equal(t, tt.wantCreatedMode, createdMode)
		})
	}
}
