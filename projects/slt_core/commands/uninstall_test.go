/*******************************************************************************
 * @file
 * @brief Tests engine-specific package removal and handling of shared subpackages.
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

package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	"slt/slt_libs/logger"
	mockApack "slt/slt_libs/mocks/apack"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/golang/mock/gomock"
	"github.com/shirou/gopsutil/process"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Executes an uninstall command on the Core API for packages of assorted engine types. Ensures that
// each package is delegated to the correct engine per its package type, and the external calls to that
// engine match the expected inputs. Finally, ensures that, given expected return values from
// those engines, we correctly handle them. All cross-boundary calls to actual uninstallation via individual
// engines is mocked -- this is only the uninstall core api itself up to the individual engine delegation.
func TestUninstall(t *testing.T) {
	// -- Initialise global variables for test and clear from other tests
	prepareObjects()

	// Some of these will be changed on a case by case basis, but each iteration will restore them to default
	// before making case adjustments.
	standardRefs := []string{"commander/1.0.4"}

	// basic uninstall boundary crossing calls. These are calls whose expected inputs we absolutely want to test
	// the conan specific 'tool-requires' piece is not relevant as much as making sure commander itself is the target of the
	// uninstall.

	type uninstallCase struct {
		// Unique description of the case so it can be reporeted in case of failures
		caseDesc string

		// command options for each test. This must be exhaustive and include every possible option or other test options
		// might leak into this one.
		force       bool
		refs        []string
		json        bool
		includeDeps bool

		// the package actually being uninstalled, and will be returned as part of the slice by the mocked uninstall call.
		// if nil, it would indicate nothing is to be uninstalled.
		uninstallThis *metadata.LocalPackage
		// the error encountered uninstalling. If nil, the mock will not return an error. Otherwise, the mock will indicate
		// the given error occurred
		errorThis error

		// list of locals to return on the first locals call -- basically the starting state of an uninstall case. If this is
		// nil, we assume a basic test where the package we are expecting to uninstall is the only local worth considering.
		initialLocals []metadata.LocalPackage
		// error that occurs when requesting locals. In almost all tests this is 'nil'. if it isn't, then the above 'initialLocals'
		// is ignored, and reading locals is mocked as having an error return instead.
		errorLocals error

		// --- Expectations ---
		// a record we expect in the progress reporting
		progressRecord string
		// what we expect the error to look like. If empty string, we expect no error. Otherwise, we expect this text to appear somewhere
		// in the error.
		errorStr string
		// what we expect to exist in the data field of a NON-JSON test. If a test case is using json, it has its own ways of calculating the expected
		// result. Only for test cases that don't use Json is some assistance required from the test case itself. if this is empty, the test case
		// assumes the most basic "Uninstallation complete" message if all other factours point to a successful or partially successful uninstall.
		alternateDataStr string
		// if true, then we expect the uninstallation to abort as part of the locals and partitioning, not as part of the uninstallation logic.
		// In cases like this, certain mock expectations will change (such as the followup call to ReadLocals never being made)
		abortBeforeDoUninstall bool
		// if true, the very integrity of the input is bad and a lot of mock calls aren't even going to function at all.
		abortBeforeAnything bool
	}
	commanderPackage := metadata.Package{
		Id:            "commander",
		InstallerType: "archive",
		Label:         "Commander",
		Version:       "1.0.4",
		PackageType:   "archive",
	}

	lostPaintingsPackage := metadata.Package{
		Id:            "lost_paintings",
		InstallerType: "archive",
		Label:         "Lost Paintings",
		Version:       "1.2.3",
		PackageType:   "archive",
	}

	// ------ individual cases
	commanderWithReference := commanderPackage
	commanderWithReference.Reference = "commander/1.0.4@silabs/latest#0123456789ABCDEF"
	uninstallCases := []uninstallCase{
		// standard forced commander uninstall, where we are told what was uninstalled but not given a full reference
		// as a result, progress reporting will have to fall back to the id/version from the commanderPackage proper.
		{
			caseDesc:    "Forced commander uninstall, no reference in uninstall package",
			refs:        standardRefs,
			force:       true,
			json:        false,
			includeDeps: false,

			uninstallThis: &metadata.LocalPackage{
				Package: commanderPackage,
				Path:    "s.c.out/commander",
			},
			errorThis:      nil,
			progressRecord: "Uninstalled commander/1.0.4",
			errorStr:       "",
		},
		// standard forced commander uninstall, except we have a reference so it should be used over id/version in
		// progress reporting.
		{
			caseDesc:    "Forced commander uninstall, contains proper full reference in uninstall package",
			refs:        standardRefs,
			force:       true,
			json:        false,
			includeDeps: false,

			uninstallThis: &metadata.LocalPackage{
				Package: commanderWithReference,
				Path:    "s.c.out/commander",
			},
			errorThis:      nil,
			progressRecord: "Uninstalled commander/1.0.4@silabs/latest#0123456789ABCDEF",
			errorStr:       "",
		},
		// Json-requested uninstall. We don't have a reference, so we only include the required id/version in the returned json.
		{
			caseDesc:    "Forced commander uninstall, JSON requested, no reference in uninstall package",
			refs:        standardRefs,
			force:       true,
			json:        true,
			includeDeps: false,

			uninstallThis: &metadata.LocalPackage{
				Package: commanderPackage,
				Path:    "s.c.out/commander",
			},
			errorThis:      nil,
			progressRecord: "Uninstalled commander/1.0.4",
			errorStr:       "",
		},
		// Json requested uninstall of multiple packages, of which only one actually is going to get uninstalled. The other will have an error.
		// the json data should still match that which needed to be uninstalled.
		{
			caseDesc:    "Forced commander uninstall and an attempt to uninstall lost_paintings, JSON requested, expecting proper JSON for at least commander and an error for lost_paintings",
			refs:        []string{"commander/1.0.4", "lost_paintings/1.2.3"},
			force:       true,
			json:        true,
			includeDeps: false,

			uninstallThis: &metadata.LocalPackage{
				Package: commanderPackage,
				Path:    "s.c.out/commander",
			},
			initialLocals: []metadata.LocalPackage{
				{
					Package: commanderPackage,
					Path:    "s.c.out/commander",
				},
				{
					Package: lostPaintingsPackage,
					Path:    "castlevania/inverted",
				},
			},
			errorThis:      errors.New("cannot find lost_paintings as the castle is not inverted"),
			progressRecord: "Uninstalled commander/1.0.4",
			errorStr:       "cannot find lost_paintings as the castle is not inverted",
		},
		{
			caseDesc:            "--includeDeps is not currently a supported option",
			refs:                []string{"commander"},
			force:               true,
			json:                false,
			includeDeps:         true,
			errorStr:            "cannot uninstall dependency tree at this time for [commander]",
			abortBeforeAnything: true,
		},
		{
			caseDesc:            "--force is not currently a required option",
			refs:                []string{"commander"},
			force:               false,
			json:                false,
			includeDeps:         false,
			errorStr:            "we can only forcibly remove dependencies without sanity checking for [commander]. Please use the --force",
			abortBeforeAnything: true,
		},
		{
			caseDesc:            "When locals cannot be read, uninstall should error out and explain that",
			refs:                []string{"commander"},
			force:               true,
			json:                false,
			includeDeps:         false,
			errorLocals:         errors.New("locals file is filled with ponies and they ate all the content"),
			errorStr:            "cannot perform uninstall as locals could not be read: locals file is filled with ponies and they ate all the content",
			abortBeforeAnything: true,
		},
		// {
		// 	caseDesc:               "A duplicate ref causes error in paritioning, forcing output to user that the package cannot be uninstalled",
		// 	refs:                   []string{"commander", "commander/1.0.4"},
		// 	force:                  true,
		// 	json:                   false,
		// 	includeDeps:            false,
		// 	alternateDataStr:       "cannot be uninstalled by the user",
		// 	abortBeforeDoUninstall: true,
		// },
	}

	for _, uninstallCase := range uninstallCases {
		if uninstallCase.caseDesc == "A duplicate ref causes error in paritioning, forcing output to user that the package cannot be uninstalled" {
			logger.Log("test")
		}
		// ------ Total Test Setup
		t.Run(uninstallCase.caseDesc, func(t *testing.T) {
			// These are more or less constant between test cases, but must be initialised per case to ensure no test leakage occurs.
			controller := initMocks(t)
			defer controller.Finish()
			// filler calls: mock calls intended to set up the necessary returns for any functions that aren't under the scope of testing
			mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
			mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))

			// make this test commander package depend on other packages. Uninstall is not like install -- we should NOT be uninstalling
			// entire dependency trees.
			depsCommander := []metadata.Dependency{
				{
					Id:            "pkgC",
					Version:       "1.2.3",
					InstallerType: metadata.ArchiveEngine,
				},
			}
			enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsCommander, nil)

			// set up mocks to return necessary engine definitions, and give those engines the mocks we set up above.
			enginesManagerAPIMock.EXPECT().GetEngines("archive", nil).AnyTimes().Return([]enginesapi.EngineInfo{{
				API:  enginesAPIMockArchive,
				Name: "archive",
			}}, nil)
			mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("false", nil)

			// ------ Individual Test Case Setup
			argsMap["refs"] = uninstallCase.refs
			argsMap["force"] = uninstallCase.force
			argsMap["json"] = uninstallCase.json
			argsMap["includeDeps"] = uninstallCase.includeDeps
			argsMap["skipRunningCheck"] = true
			// MCUDT-36750 ensure passthrough works for uninstall
			argsMap["checkUpdates"] = true

			expectedPassthru := enginesapi.EngineOptions{
				Options: map[string]any{
					"checkupdates": true,
					"update":       true,
				},
			}

			// If the case has no error, we expect it to end up calling uninstall packages. Otherwise, expect it
			// to fail. The only exception is JSON return, where it should remain processing in the face of errors.
			if uninstallCase.uninstallThis != nil {
				enginesAPIMockArchive.EXPECT().UninstallPackages(gomock.Any()).
					DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
						// Verify EngineOps matches expectedPassthru
						if params.EngineOps != nil {
							assert.Equal(t, expectedPassthru.Options, params.EngineOps.Options, "EngineOps should match expectedPassthru")
						}
						// Verify Refs matches expected values
						if params.Refs != nil {
							assert.ElementsMatch(t, uninstallCase.refs, params.Refs, "Refs should match expected values")
						}
						// Verify Force matches expected value
						assert.Equal(t, true, params.Force, "Force should be true")
						// Verify IncludeDeps matches expected value
						assert.Equal(t, false, params.IncludeDeps, "IncludeDeps should be false")
						// Other fields in params can have any values
						return []metadata.LocalPackage{*uninstallCase.uninstallThis}, uninstallCase.errorThis
					})
			}

			// Good case -- we actually have locals to use. In most cases the test will do this.
			if uninstallCase.errorLocals == nil {

				// First call -- package exists. Second call will be after uninstall. This occurs regardless of error,
				// as test case's 'uninstallThis' already covers if something was actually uninstalled and what it was,
				// and sync occurs regardless of error state.
				initialLocalsForMock := make([]metadata.LocalPackage, 0)
				if uninstallCase.initialLocals != nil {
					initialLocalsForMock = uninstallCase.initialLocals
				} else if uninstallCase.uninstallThis != nil {
					initialLocalsForMock = []metadata.LocalPackage{*uninstallCase.uninstallThis}
				}

				// Second call -- the locals remain except for what we expect to have been uninstalled. If the length is zero,
				// nothing remains and no reason to iterate over anything. If nothing is listed as being uninstalled, then obviously
				// the locals will remain the exact same.
				remainingLocalsAfterUninstall := initialLocalsForMock
				if len(initialLocalsForMock) > 0 {
					remainingLocalsAfterUninstall = make([]metadata.LocalPackage, len(initialLocalsForMock)-1)
					if len(remainingLocalsAfterUninstall) > 0 {
						for _, thisOldLocal := range initialLocalsForMock {
							if uninstallCase.uninstallThis != nil && !reflect.DeepEqual(thisOldLocal, *uninstallCase.uninstallThis) {
								remainingLocalsAfterUninstall = append(remainingLocalsAfterUninstall, thisOldLocal)
							}
						}
					}
				}

				// Now set the mocks with our computed data finally. We only expect locals reading on non-error playthroughs.
				if uninstallCase.abortBeforeAnything {
					// No expectations set
				} else if uninstallCase.abortBeforeDoUninstall {
					// we get locals and partition, but the test case sees issue before going further. No second read of locals,
					// no sync.
					mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(initialLocalsForMock, nil)
				} else {
					// a full uninstall that was completed. We expect two calls, and we show that the uninstallation has occurred.
					gomock.InOrder(
						mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(initialLocalsForMock, nil),
						mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(remainingLocalsAfterUninstall, nil))
				}

				// Sync should be called towards the end with nothing. We verify this by checking the api boundary sync should be calling.
				mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
				assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
			} else {
				// Error cases when we actually cannot even return locals
				mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(nil, uninstallCase.errorLocals)
			}

			localCore := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())
			// set up a progress consumer that is just checking to see when we hit certain progress reporting strings. A complete
			// uninstall will expect to have 'checked off' each of the expected progress reports.
			expectedProgressMarkers := map[string]bool{
				uninstallCase.progressRecord: false,
			}
			localCore.progressInfo.ProgressConsumer = func(next metadata.ProgressReport) {
				expectedProgressMarkers[next.Label] = true
			}

			// Run the actual Uninstall command.
			data, uninstallErr := localCore.Uninstall(argsMap)

			if uninstallCase.json {
				// 1) make sure this is actually json
				uninstallReturnPackage := make([]metadata.LocalPackage, 0)
				err := json.Unmarshal([]byte(data), &uninstallReturnPackage)
				if assert.Nil(t, err, uninstallCase.caseDesc) && assert.Equal(t, 1, len(uninstallReturnPackage), uninstallCase.caseDesc) {
					// 2) now, it should had demarshalled to the right json. We can figure this out automatically with other
					//    data from the test case.
					singleReturn := uninstallReturnPackage[0]
					if assert.NotNil(t, uninstallCase.uninstallThis, "Bad test setup -- nil expected uninstallation for a valid uninstallation case.") {
						assert.Equal(t, uninstallCase.uninstallThis.Id, singleReturn.Id, fmt.Sprintf("unequal for test case %s", uninstallCase.caseDesc))
						assert.Equal(t, uninstallCase.uninstallThis.Version, singleReturn.Version, fmt.Sprintf("unequal for test case %s", uninstallCase.caseDesc))
					}
				}

				// 3) Did an error occur? Above we test that an error occurring doesn't stop reporting if the engine did still indicate
				//    packages were uninstalled. This part is just a formality -- make sure the error was properly decorated and cascaded to us.
				if uninstallErr != nil {
					assert.Equal(t, "issues uninstalling from archive engine: "+uninstallCase.errorThis.Error()+"\n", uninstallErr.Error(), uninstallCase.caseDesc)
				}
			} else {
				// non json returns will return completely different data during error cases
				if uninstallErr != nil {
					assert.True(t,
						strings.Contains(uninstallErr.Error(), uninstallCase.errorStr),
						"Expected '"+uninstallCase.errorStr+"' in '"+uninstallErr.Error()+"' for case: "+uninstallCase.caseDesc)
				} else {
					var expectedDataResult string
					if uninstallCase.alternateDataStr != "" {
						expectedDataResult = uninstallCase.alternateDataStr
					} else {
						expectedDataResult = "Uninstallation complete"
					}
					if !strings.Contains(data, expectedDataResult) {
						t.Errorf("Unexpected uninstall complete message: '%s' not found in '%s' : for case %s", expectedDataResult, data, uninstallCase.caseDesc)
					}
				}
			}

			// Check progress reporting to ensure uninstalled package listing is correct
			if uninstallCase.progressRecord != "" {
				for progressExpectation, gotIt := range expectedProgressMarkers {
					assert.True(t, gotIt, fmt.Sprintf("Progress issue with case %s: progress was missing '%s': total reported was: %+v", uninstallCase.caseDesc, progressExpectation, expectedProgressMarkers))
				}
			}
		})
	}
}

// findLatestPackage should always returns the latest of a grouping.
func TestFindLatestPackage(t *testing.T) {
	// define the example packages
	lowerEgypt := metadata.LocalPackage{Package: metadata.Package{
		Id: "egypt", Version: "0.9.0", InstallerType: "conan"},
	}
	midEgypt := metadata.LocalPackage{Package: metadata.Package{
		Id: "egypt", Version: "1.2.0", InstallerType: "conan"},
	}
	upperEgypt := metadata.LocalPackage{Package: metadata.Package{
		Id: "egypt", Version: "2.3.0", InstallerType: "conan"},
	}
	noEgypt := metadata.LocalPackage{Package: metadata.Package{
		Id: "egypt", Version: "No", InstallerType: "conan"},
	}
	// structure test cases
	type testInput struct {
		order         []metadata.LocalPackage
		expectedError string
	}

	tests := []testInput{
		{order: []metadata.LocalPackage{lowerEgypt, midEgypt, upperEgypt}, expectedError: ""},
		{order: []metadata.LocalPackage{midEgypt, lowerEgypt, upperEgypt}, expectedError: ""},
		{order: []metadata.LocalPackage{upperEgypt, midEgypt, lowerEgypt}, expectedError: ""},
		{order: []metadata.LocalPackage{midEgypt, upperEgypt, lowerEgypt}, expectedError: ""},
		{order: []metadata.LocalPackage{upperEgypt, midEgypt, noEgypt}, expectedError: "egypt has unparseable version: "},
	}

	// run tests
	for _, test := range tests {
		theLatest, theVersion, err := findLatestPackage(test.order)
		if test.expectedError != "" {
			if assert.NotNil(t, err) {
				if !strings.Contains(err.Error(), test.expectedError) {
					t.Errorf("Expecting text '%s' in error message, but got %s", test.expectedError, err.Error())
				}
			}
		} else {
			assert.Equal(t, upperEgypt, theLatest)
			assert.Equal(t, upperEgypt.Version, theVersion.String())
		}
	}
}

func TestPartitionRefsToEngine(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))

	// The large quantity of versions are necessary to ensure partitioning handles all cases.
	testLocals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "commander",
				InstallerType: "archive",
				Label:         "Commander",
				Version:       "8.0.4",
				PackageType:   "archive",
			},
			Path: "s.c.out/commander",
		},
		{
			Package: metadata.Package{
				Id:            "commander",
				InstallerType: "archive",
				Label:         "Commander",
				Version:       "7.0.4",
				PackageType:   "archive",
			},
			Path: "s.c.out/commander",
		},
		{
			Package: metadata.Package{
				Id:            "simplicity-sdk",
				InstallerType: "conan",
				Label:         "Simplicity SDK",
				Version:       "5.0.4",
				PackageType:   "archive",
			},
			Path: "s.c.out/simplicity_sdk",
		},
		{
			Package: metadata.Package{
				Id:            "simplicity-sdk",
				InstallerType: "conan",
				Label:         "Simplicity SDK",
				Version:       "2.1.4",
				PackageType:   "archive",
			},
			Path: "s.c.out/simplicity_sdk",
		},
		{
			Package: metadata.Package{
				Id:            "simplicity-sdk",
				InstallerType: "conan",
				Label:         "Simplicity SDK",
				Version:       "2.0.4",
				PackageType:   "archive",
			},
			Path: "s.c.out/simplicity_sdk",
		},
		{
			Package: metadata.Package{
				Id:            "slc_cli",
				InstallerType: "archive",
				Label:         "Simplicity SDK",
				Version:       "1.2.3",
				PackageType:   "archive",
			},
			Subpackages: []metadata.LocalSubPackage{
				{
					Id:      "slc_cli_base",
					Version: "3.4.5",
				},
				{
					Id:      "java",
					Version: "21.0.5",
				},
			},
		},
		{
			Package: metadata.Package{
				Id:            "slc_cli_base",
				InstallerType: "archive",
				Version:       "3.4.5",
			},
		},
		{
			Package: metadata.Package{
				Id:            "java",
				InstallerType: "archive",
				Version:       "21.0.5",
			},
		},
		{
			Package: metadata.Package{
				Id:            "slc_cli",
				InstallerType: "archive",
				Label:         "Simplicity SDK",
				Version:       "2.2.3",
				PackageType:   "archive",
			},
			Subpackages: []metadata.LocalSubPackage{
				{
					Id:      "slc_cli_base",
					Version: "4.4.5",
				},
				{
					Id:      "java",
					Version: "21.0.5",
				},
			},
		},
		{
			Package: metadata.Package{
				Id:            "slc_cli_base",
				InstallerType: "archive",
				Version:       "4.4.5",
			},
		},
		{
			Package: metadata.Package{
				Id:            "groupPkg",
				InstallerType: "archive",
				Version:       "5.2.3",
				PackageType:   "archive",
			},
			Subpackages: []metadata.LocalSubPackage{
				{
					Id:      "subPkg-1",
					Version: "1.2.3",
				},
				{
					Id:      "subPkg-2",
					Version: "3.4.5",
				},
			},
		},
		{
			Package: metadata.Package{
				Id:            "subPkg-1",
				InstallerType: "archive",
				Version:       "1.2.3",
			},
		},
		{
			Package: metadata.Package{
				Id:            "subPkg-2",
				InstallerType: "archive",
				Version:       "3.4.5",
			},
		},
	}

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())

	// cases and expectations
	type partitionCase struct {
		// inputs
		ref []string

		// expected outputs
		expected partitioningResult
	}

	cases := []partitionCase{
		//Standard case with versions for one and assume latest for the other
		{
			ref: []string{"commander/7.0.4", "simplicity-sdk"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"conan": []string{"simplicity-sdk/5.0.4"}, "archive": []string{"commander/7.0.4"}},
				issues:      nil,
			},
		},
		// Single case no version
		{
			ref: []string{"commander"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"commander/8.0.4"}},
				issues:      nil,
			},
		},
		// Single case a version
		{
			ref: []string{"commander/7.0.4"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"commander/7.0.4"}},
				issues:      nil,
			},
		},
		// Multiple case same id multiple versions
		{
			ref: []string{"commander/7.0.4", "commander/8.0.4"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"commander/7.0.4", "commander/8.0.4"}},
				issues:      nil,
			},
		},
		// Issues case: duplicate refs. Second produces an issue, but the overall command is not in error
		{
			ref: []string{"commander/7.0.4", "commander/7.0.4"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"commander/7.0.4"}},
				issues:      []error{errors.New("ref commander/7.0.4 listed multiple times. If this ref appeared without a version, it may be conflicting with versioned refs that happen to also refer to the latest version.")},
			},
		},
		// Issues case: duplicate refs implicitly (latest is taken, but that conflicts with specific version)
		{
			ref: []string{"commander", "commander/8.0.4"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"commander/8.0.4"}},
				issues:      []error{errors.New("ref commander/8.0.4 listed multiple times. If this ref appeared without a version, it may be conflicting with versioned refs that happen to also refer to the latest version.")},
			},
		},
		// Invalid ref is skipped (logged only); other refs still partition.
		{
			ref: []string{"commander", "wishmaster/24.0.1/pockets %L33T SUPA H4X0RZ sus"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"commander/8.0.4"}},
				issues:      nil,
			},
		},
		//sub-packages, shared pkg
		{
			ref: []string{"slc_cli"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"slc_cli/2.2.3", "slc_cli_base/4.4.5"}},
				issues:      nil,
			},
		},
		//sub-packages, no shared pkg
		{
			ref: []string{"groupPkg"},
			expected: partitioningResult{
				engineToRef: enginesRefMap{"archive": []string{"groupPkg/5.2.3", "subPkg-1/1.2.3", "subPkg-2/3.4.5"}},
				issues:      nil,
			},
		},
	}

	// test running
	for _, theCase := range cases {
		partResult := core.partitionRefsToEngine(theCase.ref, testLocals)
		// we cannot do issues comparison directly. Error objects will be inherently unequal -- we need to compare the string forms.
		// as such we will check equality of the individual pieces of the structure.
		assert.Equal(t, theCase.expected.engineToRef, partResult.engineToRef, fmt.Sprintf("Incorrect engine mapping expectation from test case -- ref was %+v", theCase.ref))

		if len(theCase.expected.issues) > 0 {
			expectedError := errorSliceToString(theCase.expected.issues)
			actualError := errorSliceToString(partResult.issues)
			assert.Equal(t, expectedError, actualError, fmt.Sprintf("Test ref %+v was supposed to have issues, but got the wrong ones.", theCase.ref))
		} else {
			assert.Empty(t, partResult.issues, fmt.Sprintf("Test ref %+v should not append partition issues (bad refs are logged only)", theCase.ref))
		}
	}
}

// quick and direct error slice to string for comparison purposes
func errorSliceToString(issues []error) string {
	sb := strings.Builder{}
	for _, issue := range issues {
		sb.WriteString(issue.Error())
	}
	return sb.String()
}

func TestUninstallWrongArgs(t *testing.T) {
	core = Core{}

	testCases := []struct {
		// name for test reporting
		name string
		//actual input to uninstall
		argsMap Args
		// error message expected
		expectedErr string
	}{
		{
			name: "wrong type for refs",
			argsMap: Args{
				"refs": "commander",
			},
			expectedErr: "refs parameter of wrong type: commander (expected []string)",
		},
		{
			name: "wrong type for includeDeps",
			argsMap: Args{
				"includeDeps": "none",
			},
			expectedErr: "includeDeps parameter of wrong type: none (expected bool)",
		},
		{
			name: "wrong type for force",
			argsMap: Args{
				"force": "none",
			},
			expectedErr: "force parameter of wrong type: none (expected bool)",
		},
		{
			name: "wrong type for json",
			argsMap: Args{
				"json": "honeybee",
			},
			expectedErr: "json parameter of wrong type: honeybee (expected bool)",
		},
		{
			name: "wrong type for all",
			argsMap: Args{
				"all": "blah",
			},
			expectedErr: "all parameter of wrong type: blah (expected bool)",
		},
	}

	core = Core{}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			ret, err := core.Uninstall(testCase.argsMap)
			assert.Equal(t, "", ret)
			assert.EqualError(t, err, testCase.expectedErr)
		})
	}
}

// Uninstallation checks locals to determine which engine a given local reference maps to. This ensures
// that function performs correctly in all sunny and error cases.
func TestFindEngineForRefLocal(t *testing.T) {
	// define a few local package examples we can refer to repeatedly in test cases.
	petals1 := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "petals",
			Version:       "1.0.0",
			InstallerType: "conan",
		},
		Path: "conan/petals_1.0.0",
	}

	petals2 := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "petals",
			Version:       "2.0.0",
			InstallerType: "conan",
		},
		Path: "conan/petals_2.0.0",
	}

	dawnguard := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "dawnguard",
			Version:       "1.3.5",
			InstallerType: "archive",
		},
		Path: "archive/dawnguard_1.3.5",
	}

	// Unique situation not sure how probable, but if an id-only reference is made, the assumption is 'use latest'.
	// In such a situation, if the latest actually has a different installer type than an earlier version, we must not accidentally
	// use the installer type of an earlier version.
	petals3 := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "petals",
			Version:       "3.0.0",
			InstallerType: "psyche!",
		},
		Path: "psyche/petals_3.0.0",
	}

	// the standard total locals, for test cases that just want to work either everything.
	basicCaseLocals := map[string][]metadata.LocalPackage{
		"petals":    {petals1, petals2, petals3},
		"dawnguard": {dawnguard},
	}

	type findEngineCase struct {
		// description for printing out which case failed and what its purpose was
		desc string

		// inputs
		// actual package reference
		ref string

		// the full locals that will make up the available packages for searching
		idToLocals map[string][]metadata.LocalPackage

		// expectations
		installerType string
		version       *semver.Version
		errorStr      string
	}

	findCases := []findEngineCase{
		{
			desc:          "basic id/version exact reference match",
			ref:           "dawnguard/1.3.5",
			idToLocals:    basicCaseLocals,
			installerType: "archive",
			version:       createVersionOrDie(t, "1.3.5"),
			errorStr:      "",
		},
		{
			desc:          "id only, so the latest of that package is grabbed. Emphasis on 'the latest'",
			ref:           "petals",
			idToLocals:    basicCaseLocals,
			installerType: "psyche!",
			version:       createVersionOrDie(t, "3.0.0"),
			errorStr:      "",
		},
		{
			desc:          "id exists but version doesn't",
			ref:           "dawnguard/9.9.9",
			idToLocals:    basicCaseLocals,
			installerType: "",
			version:       nil,
			errorStr:      "package dawnguard has no local installation of version 9.9.9",
		},
		{
			desc:          "id exists but version isn't a version",
			ref:           "petals//no",
			idToLocals:    basicCaseLocals,
			installerType: "",
			version:       nil,
			errorStr:      "cannot partition refs",
		},
		{
			desc:          "there is absolutely nothing to search in the first place for the given engine",
			ref:           "submerged_temple",
			idToLocals:    basicCaseLocals,
			installerType: "",
			version:       nil,
			errorStr:      "issues finding latest for submerged_temple",
		},
	}

	for _, testCase := range findCases {
		resultEngine, resultVersion, resultErr := findEngineForRefLocal(testCase.ref, testCase.idToLocals)
		if testCase.errorStr != "" {
			// error expected
			if assert.NotNil(t, resultErr, testCase.desc) {
				assert.True(t, strings.Contains(resultErr.Error(), testCase.errorStr),
					"String '"+testCase.errorStr+"' not in '"+resultErr.Error()+"' for test case "+testCase.desc)
			}
		} else {
			if assert.Nil(t, resultErr, testCase.desc) {
				assert.Equal(t, testCase.installerType, resultEngine, testCase.desc)
				assert.Equal(t, *testCase.version, resultVersion, testCase.errorStr, testCase.desc)
			}
		}
	}
}

// Creates an actual semver object from the given string, or fails the test if it errors. This is used for
// hardcoded test versions where we really don't actually expect an error, so any errors should be interpreted as
// test writing failures.
func createVersionOrDie(t *testing.T, vers string) *semver.Version {
	sem, err := semver.NewVersion(vers)
	assert.Nil(t, err, "invalid test version "+vers)
	return sem
}

func TestUnInstallFuncErrors(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	testCore := &Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)

	lockFnOri := testCore.lockCoreFn
	testCore.lockCoreFn = doLockCoreErrorTest
	defer func() {
		testCore.lockCoreFn = lockFnOri
	}()

	res, err := testCore.Uninstall(Args{metadata.ArgSkipRunningCheck: true})

	assert.EqualError(t, err, "lock core error")
	assert.Equal(t, "", res)
	testCore.lockCoreFn = doLockCoreTest

	res, err = testCore.Uninstall(Args{metadata.ArgCheckUpdates: "blah", metadata.ArgSkipRunningCheck: true})

	assert.Equal(t, "", res)
	assert.Contains(t, err.Error(), "checkUpdates parameter of wrong type")
}

// Created by GitHub Copilot
// TestUninstallParams tests the uninstallParams struct initialization and field access
func TestUninstallParams(t *testing.T) {
	// Test struct initialization
	engineOptions := enginesapi.EngineOptions{}
	pkgsByEngine := enginesRefMap{
		"test-engine": []string{"test-package/1.0.0"},
	}

	params := uninstallParams{
		pkgsByEngine:  pkgsByEngine,
		isJSON:        true,
		includeDeps:   false,
		force:         true,
		engineOptions: engineOptions,
	}

	// Test field access
	assert.Equal(t, pkgsByEngine, params.pkgsByEngine)
	assert.True(t, params.isJSON)
	assert.False(t, params.includeDeps)
	assert.True(t, params.force)
	assert.Equal(t, engineOptions, params.engineOptions)

	// Test with different values
	params2 := uninstallParams{
		pkgsByEngine:  enginesRefMap{"another-engine": []string{"another-package/2.0.0"}},
		isJSON:        false,
		includeDeps:   true,
		force:         false,
		engineOptions: enginesapi.EngineOptions{},
	}

	assert.NotEqual(t, params.pkgsByEngine, params2.pkgsByEngine)
	assert.NotEqual(t, params.isJSON, params2.isJSON)
	assert.NotEqual(t, params.includeDeps, params2.includeDeps)
	assert.NotEqual(t, params.force, params2.force)
}

func TestCheckRunningBeforeUninstall(t *testing.T) {
	localPackages := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "commander",
				InstallerType: "archive",
				Label:         "Commander",
				Version:       "8.0.4",
				PackageType:   "archive",
			},
		},
	}

	runningFunc := func(args Args) ([]metadata.RunningPackage, error) {
		out := make([]metadata.RunningPackage, len(localPackages))
		for i := range localPackages {
			out[i] = metadata.RunningPackage{LocalPackage: localPackages[i]}
		}
		return out, nil
	}

	err := checkRunningBeforeUninstall(runningFunc, Args{})
	assert.Contains(t, err.Error(), "cannot uninstall package(s) as they are currently in use:")
	assert.Contains(t, err.Error(), "commander/8.0.4")
	assert.NotContains(t, err.Error(), "slt running")
	err = checkRunningBeforeUninstall(runningFunc, Args{})
	assert.Contains(t, err.Error(), "cannot uninstall package(s) as they are currently in use:")
	assert.Contains(t, err.Error(), "commander/8.0.4")
	assert.NotContains(t, err.Error(), "slt running")
	runningFunc = func(args Args) ([]metadata.RunningPackage, error) {
		return []metadata.RunningPackage{}, nil
	}
	err = checkRunningBeforeUninstall(runningFunc, Args{})
	assert.Nil(t, err)
	err = checkRunningBeforeUninstall(runningFunc, Args{})
	assert.Nil(t, err)
	runningFunc = func(args Args) ([]metadata.RunningPackage, error) {
		return nil, errors.New("running broken")
	}
	err = checkRunningBeforeUninstall(runningFunc, Args{})
	assert.Nil(t, err)
	err = checkRunningBeforeUninstall(runningFunc, Args{})
	assert.Nil(t, err)
}

func TestUninstallChecksRunningPackagesAfterCoreLock(t *testing.T) {
	ctrl := gomock.NewController(t)
	engineManager := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManager.EXPECT().GetInstalledEngines().Times(1).Return([]enginesapi.EngineInfo{}, nil)
	utilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPI.EXPECT().SltDir().Times(1).Return(slttestlib.TempDir(t))

	locked := false
	core := NewCoreExt(nil, util.NewSystemAPI(), engineManager, utilAPI, apack.NewApackAPI())
	core.lockCoreFn = func() (func(), error) {
		locked = true
		return func() { locked = false }, nil
	}

	previousLocateFunc := locateFunc
	locateFunc = func(_ *Core, _ Args) (string, error) {
		assert.True(t, locked, "running-package check must execute under the Core lock")
		return "[]", nil
	}
	t.Cleanup(func() { locateFunc = previousLocateFunc })

	previousGetProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = previousGetProcesses })

	_, err := core.Uninstall(Args{})
	require.ErrorContains(t, err, "we can only forcibly remove dependencies")
	assert.False(t, locked)
}

// Created by GitHub Copilot
func TestUninstallRefs_IsUpdateTrueWithIssues(t *testing.T) {
	// Test for line 409: when isUpdate is true and sb.Len() > 0,
	// the function should NOT return an error (unlike when isUpdate is false)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().SltDir().Return("/test/slt").AnyTimes()

	// Setup locals that will cause issues during partitioning
	locals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "testpkg",
				Version:       "1.0.0",
				InstallerType: "archive",
			},
			Path: "/test/path",
		},
	}

	mockUtil.EXPECT().ReadLocals().Return(locals, nil)

	core := &Core{
		util: mockUtil,
	}

	// Setup params that will cause partitioning issues but with isUpdate=true
	params := uninstallParams{
		refs:          []string{"nonexistent/1.0.0"}, // This will cause partitioning issues
		isJSON:        false,
		includeDeps:   false,
		force:         true,
		engineOptions: enginesapi.EngineOptions{},
		pkgsByEngine:  make(map[string][]string), // Empty to skip doUninstall logic
		isUpdate:      true,                      // This is the key - should prevent error return
	}

	// Call uninstallRefs - should not return error despite partitioning issues
	result, err := core.uninstallRefs(params)

	// Verify no error is returned when isUpdate is true, even with issues
	assert.NoError(t, err)
	assert.NotEmpty(t, result) // Should contain the doUninstall result
}

// Created by GitHub Copilot
func TestPrepareUninstallAllPartitions(t *testing.T) {
	// Setup: Mock util API
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	// Create a Core instance with mocked util
	core := &Core{
		util: mockUtilAPI,
	}

	// Save original fnExecutable and restore after test
	originalFnExecutable := fnExecutable
	defer func() {
		fnExecutable = originalFnExecutable
	}()

	// Test case 1: Success case with current executable and system packages filtered out
	t.Run("Success - filters current executable and system packages", func(t *testing.T) {
		// Mock executable path
		testExePath := "/test/path/to/slt"
		fnExecutable = func() (string, error) {
			return testExePath, nil
		}

		// Mock SltDir
		sltDirTest := filepath.Join("test", "slt")
		mockUtilAPI.EXPECT().SltDir().Return(sltDirTest).AnyTimes()

		// Create test local packages
		locals := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "current-exe",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				Path: testExePath, // This should be filtered out
			},
			{
				Package: metadata.Package{
					Id:            "system-pkg",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				Path: filepath.Join(sltDirTest, "engines", "some-engine"), // This should be filtered out
			},
			{
				Package: metadata.Package{
					Id:            "user-pkg",
					Version:       "1.0.0",
					InstallerType: "conan",
				},
				Path: "/user/path/pkg",
			},
			{
				Package: metadata.Package{
					Id:            "user-pkg2",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
				Path: "/user/path/pkg2",
				Subpackages: []metadata.LocalSubPackage{
					{
						Id:      "sub-pkg",
						Version: "1.0.0",
					},
				},
			},
		}

		result := core.prepareUninstallAllPartitions(locals)

		// Verify no issues
		assert.Empty(t, result.issues)

		// Verify only user packages are included
		assert.Contains(t, result.engineToRef, "conan")
		assert.Contains(t, result.engineToRef, "archive")

		// Should contain user-pkg (conan engine)
		assert.Contains(t, result.engineToRef["conan"], "user-pkg/1.0.0")

		// Should contain user-pkg2 and sub-pkg (archive engine)
		assert.Contains(t, result.engineToRef["archive"], "user-pkg2/2.0.0")
		assert.Contains(t, result.engineToRef["archive"], "sub-pkg/1.0.0")

		// Should NOT contain current-exe or system-pkg
		for _, refs := range result.engineToRef {
			for _, ref := range refs {
				assert.NotContains(t, ref, "current-exe")
				assert.NotContains(t, ref, "system-pkg")
			}
		}
	})

	// Test case 2: Error getting executable path
	t.Run("Error - failed to get executable path", func(t *testing.T) {
		// Mock executable error
		fnExecutable = func() (string, error) {
			return "", errors.New("failed to get executable")
		}

		locals := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				Path: "/test/path",
			},
		}

		result := core.prepareUninstallAllPartitions(locals)

		// Verify error is returned
		assert.NotEmpty(t, result.issues)
		assert.Contains(t, result.issues[0].Error(), "failed to get executable path")
		assert.Empty(t, result.engineToRef)
	})

	// Test case 3: No packages to process
	t.Run("Empty locals - no packages", func(t *testing.T) {
		// Mock executable path
		fnExecutable = func() (string, error) {
			return "/test/path/to/slt", nil
		}

		mockUtilAPI.EXPECT().SltDir().Return("/test/slt").AnyTimes()

		locals := []metadata.LocalPackage{}

		result := core.prepareUninstallAllPartitions(locals)

		// Verify no issues and empty result
		assert.Empty(t, result.issues)
		assert.Empty(t, result.engineToRef)
	})

	// Test case 4: Duplicate references handling
	t.Run("Duplicate references - should be handled correctly", func(t *testing.T) {
		// Mock executable path
		fnExecutable = func() (string, error) {
			return "/different/path", nil
		}

		mockUtilAPI.EXPECT().SltDir().Return("/test/slt").AnyTimes()

		// Create test local packages with potential duplicates
		locals := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "duplicate-pkg",
					Version:       "1.0.0",
					InstallerType: "conan",
				},
				Path: "/user/path/pkg1",
			},
			{
				Package: metadata.Package{
					Id:            "duplicate-pkg",
					Version:       "1.0.0",
					InstallerType: "conan",
				},
				Path: "/user/path/pkg2", // Same id/version, different path
			},
		}

		result := core.prepareUninstallAllPartitions(locals)

		// Verify no issues
		assert.Empty(t, result.issues)

		// Verify duplicate reference is only included once
		assert.Contains(t, result.engineToRef, "conan")
		conanRefs := result.engineToRef["conan"]
		duplicateCount := 0
		for _, ref := range conanRefs {
			if ref == "duplicate-pkg/1.0.0" {
				duplicateCount++
			}
		}
		assert.Equal(t, 1, duplicateCount, "Duplicate reference should only appear once")
	})
}

func TestPrepareUninstallAllPartitionsError(t *testing.T) {
	originalFnExecutable := fnExecutable
	defer func() {
		fnExecutable = originalFnExecutable
	}()
	const fnExecutableError = "error getting exe"
	fnExecutable = func() (string, error) {
		return "", fmt.Errorf(fnExecutableError)
	}
	ctrl := initMocks(t)
	defer ctrl.Finish()
	// filler calls: mock calls intended to set up the necessary returns for any functions that aren't under the scope of testing
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))

	argsMap = Args{}
	argsMap[metadata.ArgAll] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	ret, err := api.Uninstall(argsMap)

	assert.Empty(t, ret)
	assert.Contains(t, err.Error(), fnExecutableError, err.Error())
}

func TestUninstallErrors(t *testing.T) {
	argsMap = Args{}
	argsMap[metadata.ArgAll] = true
	argsMap[metadata.ArgSkipRunningCheck] = "blah"
	defer func() {
		argsMap = nil
	}()

	core := NewCoreAPI()
	ret, err := core.Uninstall(argsMap)
	assert.Equal(t, "", ret)
	assert.EqualError(t, err, "skipRunningCheck parameter of wrong type: blah (expected bool)")

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Times(1).Return(nil, errors.New("read locals error"))

	coreTest := &Core{
		util: utilMock,
	}
	ret, err = coreTest.doUninstall(uninstallParams{})
	assert.Equal(t, "", ret)
	assert.Contains(t, err.Error(), "read locals error")
}

// TestDoUninstallCallsPreUninstallHooks verifies that doUninstall runs preuninstall hooks for archive packages before engine uninstall.
func TestDoUninstallCallsPreUninstallHooks(t *testing.T) {
	prepareObjects()

	ctrl := initMocks(t)
	defer ctrl.Finish()

	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	depsCommander := []metadata.Dependency{
		{Id: "pkgC", Version: "1.2.3", InstallerType: metadata.ArchiveEngine},
	}
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsCommander, nil)
	enginesManagerAPIMock.EXPECT().GetEngines("archive", nil).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("false", nil)

	commanderPkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "commander",
			InstallerType: metadata.ArchiveEngine,
			Label:         "Commander",
			Version:       "1.0.4",
			PackageType:   metadata.PackageTypeApack,
		},
		Path: "s.c.out/commander",
	}
	enginesAPIMockArchive.EXPECT().UninstallPackages(gomock.Any()).
		Return([]metadata.LocalPackage{commanderPkg}, nil)

	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{commanderPkg}, nil)
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{}, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)

	apackMock := mockApack.NewMockApackAPI(ctrl)
	apackStruct := &metadata.ApackStruct{
		Id:            "commander",
		ApackFileName: "s.c.out/commander/apack.json",
		Function:      map[string]metadata.ApackFunction{"preuninstall": {Cmd: "echo 'preuninstall'"}},
	}
	apackMock.EXPECT().FindApackWithFunction(gomock.Any(), "preuninstall").Return(apackStruct, true)
	apackMock.EXPECT().RunApackFunc(apackStruct, "preuninstall", nil).
		Return(&metadata.ApackExecutionResults{Stdout: "ok", Stderr: ""}, nil)
	apackMock.EXPECT().CreateApackRegistry(gomock.Any()).Return(&metadata.ApackRegistry{}, nil)

	localCore := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apackMock)
	localCore.progressInfo = &metadata.ProgressInfo{}

	argsMap := Args{
		"refs":             []string{"commander/1.0.4"},
		"force":            true,
		"json":             false,
		"includeDeps":      false,
		"skipRunningCheck": true,
	}
	data, err := localCore.Uninstall(argsMap)
	assert.NoError(t, err)
	assert.Contains(t, data, "Uninstallation complete")
}

func TestAddSubPackagesRecursionStop(t *testing.T) {
	// Test case: addSubPackages is called recursively and recursion is stopped by line 202
	// Structure:
	// - pkgMain has subpackages: subPkg1, subPkg2
	// - subPkg1 also has subpackages: subPkg2 (duplicate), subPkg3
	// When processing subPkg1's subpackages, subPkg2 should already be in alreadyExploredRefs
	// from processing pkgMain's subpackages, so recursion should stop at line 202

	testLocals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgMain",
				InstallerType: "archive",
				Version:       "1.0.0",
			},
			Subpackages: []metadata.LocalSubPackage{
				{
					Id:      "subPkg1",
					Version: "1.0.0",
				},
				{
					Id:      "subPkg2",
					Version: "2.0.0",
				},
			},
		},
		{
			Package: metadata.Package{
				Id:            "subPkg1",
				InstallerType: "archive",
				Version:       "1.0.0",
			},
			Subpackages: []metadata.LocalSubPackage{
				{
					Id:      "subPkg2", // This is a duplicate - already processed from pkgMain
					Version: "2.0.0",
				},
				{
					Id:      "subPkg3",
					Version: "3.0.0",
				},
			},
		},
		{
			Package: metadata.Package{
				Id:            "subPkg2",
				InstallerType: "archive",
				Version:       "2.0.0",
			},
		},
		{
			Package: metadata.Package{
				Id:            "subPkg3",
				InstallerType: "archive",
				Version:       "3.0.0",
			},
		},
	}

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())

	// Call partitionRefsToEngine which will call addSubPackages recursively
	// When addSubPackages processes subPkg1's subpackages, it will encounter subPkg2/2.0.0
	// which should already be in alreadyExploredRefs from processing pkgMain's subpackages
	result := core.partitionRefsToEngine([]string{"pkgMain"}, testLocals)

	// Verify no issues occurred
	assert.Empty(t, result.issues, "Should have no issues when recursion stops correctly")

	// Verify that all expected packages are in the result
	assert.Contains(t, result.engineToRef, "archive")
	archiveRefs := result.engineToRef["archive"]

	// pkgMain should be included
	assert.Contains(t, archiveRefs, "pkgMain/1.0.0", "pkgMain should be in results")

	// subPkg2 should be included (from pkgMain's subpackages)
	assert.Contains(t, archiveRefs, "subPkg2/2.0.0", "subPkg2 should be in results")

	// subPkg1 should be included
	assert.Contains(t, archiveRefs, "subPkg1/1.0.0", "subPkg1 should be in results")

	// subPkg3 should be included (from subPkg1's subpackages, after recursion)
	assert.Contains(t, archiveRefs, "subPkg3/3.0.0", "subPkg3 should be in results from recursive call")

	// Verify subPkg2/2.0.0 appears only once (not duplicated when recursion encounters it again)
	subPkg2Count := 0
	for _, ref := range archiveRefs {
		if ref == "subPkg2/2.0.0" {
			subPkg2Count++
		}
	}
	assert.Equal(t, 1, subPkg2Count, "subPkg2/2.0.0 should appear only once, proving recursion stopped at line 202")
}

// TestUninstallUpdateFiles covers uninstallUpdateFiles: early exit when nothing was uninstalled, ReadLocals
// error handling, merging locals missing from ReadLocals into the removed set, SyncTools errors,
// CreateApackRegistry only for tools/apack types (once even when multiple qualify), and registry errors.
func TestUninstallUpdateFiles(t *testing.T) {
	toolsMapFixture := metadata.ToolsPackagesMap{
		"fixture": {{Path: "/tools/fixture"}},
	}

	type caseT struct {
		name           string
		allUninstalled []metadata.LocalPackage
		localPkgs      []metadata.LocalPackage

		readLocalsRet []metadata.LocalPackage
		readLocalsErr error

		syncErr error

		expectedSDKPkgs      []metadata.LocalPackage
		saveLocalsCallCount  int
		expectCreateRegistry int
		createRegistryErr    error

		wantErrSubstring string

		verifySyncRemoved func(t *testing.T, removed []metadata.LocalPackage)
	}

	cases := []caseT{
		{
			name:           "no work when nothing was uninstalled",
			allUninstalled: nil,
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "leftover", Version: "1.0.0"}},
			},
			saveLocalsCallCount: 0,
		},
		{
			name: "ReadLocals error is returned",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "gone", Version: "1.0.0", PackageType: "archive"}},
			},
			localPkgs:           nil,
			readLocalsRet:       nil,
			readLocalsErr:       errors.New("disk full"),
			wantErrSubstring:    "metadata could not be read for update",
			expectedSDKPkgs:     nil,
			saveLocalsCallCount: 0,
		},
		{
			name: "SyncTools error is returned",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "gone", Version: "1.0.0", PackageType: "archive"}},
			},
			readLocalsRet:       []metadata.LocalPackage{},
			syncErr:             errors.New("sync tools boom"),
			wantErrSubstring:    "metadata was not updated",
			saveLocalsCallCount: 0,
		},
		{
			name: "CreateApackRegistry error is returned for tools package",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "slt-tools", Version: "1.0.0", PackageType: metadata.PackageTypeTools}},
			},
			readLocalsRet:        []metadata.LocalPackage{},
			saveLocalsCallCount:  0,
			expectCreateRegistry: 1,
			createRegistryErr:    errors.New("registry write failed"),
			wantErrSubstring:     "apack registry was not updated",
		},
		{
			name: "happy path: archive only skips CreateApackRegistry",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "arch", Version: "3.0.0", PackageType: "archive"}},
			},
			readLocalsRet:        []metadata.LocalPackage{{Package: metadata.Package{Id: "arch", Version: "3.0.0"}}},
			expectedSDKPkgs:      []metadata.LocalPackage{},
			saveLocalsCallCount:  1,
			expectCreateRegistry: 0,
		},
		{
			name: "CreateApackRegistry runs once for tools and receives tools map from SyncTools",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "t1", Version: "1.0.0", PackageType: metadata.PackageTypeTools}},
			},
			readLocalsRet:        []metadata.LocalPackage{},
			saveLocalsCallCount:  0,
			expectCreateRegistry: 1,
		},
		{
			name: "CreateApackRegistry runs once when multiple packages are tools type",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "t1", Version: "1.0.0", PackageType: metadata.PackageTypeTools}},
				{Package: metadata.Package{Id: "t2", Version: "2.0.0", PackageType: metadata.PackageTypeTools}},
			},
			readLocalsRet:        []metadata.LocalPackage{},
			saveLocalsCallCount:  0,
			expectCreateRegistry: 1,
		},
		{
			name: "apack package type triggers CreateApackRegistry",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "ap", Version: "0.1.0", PackageType: metadata.PackageTypeApack}},
			},
			readLocalsRet:        []metadata.LocalPackage{},
			saveLocalsCallCount:  0,
			expectCreateRegistry: 1,
		},
		{
			name: "local in localPkgs missing from ReadLocals is merged into removed before SyncTools",
			allUninstalled: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "removed", Version: "1.0.0"}},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "removed", Version: "1.0.0"}},
				{Package: metadata.Package{Id: "orphan", Version: "9.9.9"}},
			},
			readLocalsRet: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "removed", Version: "1.0.0"}},
			},
			expectedSDKPkgs:     []metadata.LocalPackage{},
			saveLocalsCallCount: 1,
			verifySyncRemoved: func(t *testing.T, removed []metadata.LocalPackage) {
				assert.Len(t, removed, 2)
				assert.True(t, slices.ContainsFunc(removed, func(p metadata.LocalPackage) bool {
					return p.Id == "removed" && p.Version == "1.0.0"
				}))
				assert.True(t, slices.ContainsFunc(removed, func(p metadata.LocalPackage) bool {
					return p.Id == "orphan" && p.Version == "9.9.9"
				}))
			},
		},
		{
			name: "uninstalling one Conan channel leaves sibling local row",
			allUninstalled: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "archive",
						Reference: "boards/1.2.0@silabs/2027-06#rev2",
					},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
						Reference: "boards/1.2.0@silabs#rev1",
					},
					Path: "path-silabs",
				},
				{
					Package: metadata.Package{
						Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
						Reference: "boards/1.2.0@silabs/2027-06#rev2",
					},
					Path: "path-stream",
				},
			},
			readLocalsRet: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
						Reference: "boards/1.2.0@silabs#rev1",
					},
					Path: "path-silabs",
				},
				{
					Package: metadata.Package{
						Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
						Reference: "boards/1.2.0@silabs/2027-06#rev2",
					},
					Path: "path-stream",
				},
			},
			expectedSDKPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
						Reference: "boards/1.2.0@silabs#rev1",
					},
					Path: "path-silabs",
				},
			},
			saveLocalsCallCount: 1,
			verifySyncRemoved: func(t *testing.T, removed []metadata.LocalPackage) {
				assert.Len(t, removed, 1)
				assert.Equal(t, "boards/1.2.0@silabs/2027-06", removed[0].InstallIdentity())
			},
		},
	}

	for i := range cases {
		tc := cases[i]
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			utilMock := mockUtil.NewMockUtilAPI(ctrl)
			apackMock := mockApack.NewMockApackAPI(ctrl)

			core := &Core{
				util:  utilMock,
				apack: apackMock,
			}
			utilMock.EXPECT().SaveLocals(gomock.Any()).Times(tc.saveLocalsCallCount).Return(nil)

			if len(tc.allUninstalled) > 0 {
				utilMock.EXPECT().ReadLocals().Times(1).Return(tc.readLocalsRet, tc.readLocalsErr)
				core.syncToolsFn = func(added []metadata.LocalPackage, removed []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
					assert.Nil(t, added, "SyncTools addedPkgs should be nil from uninstallUpdateFiles")
					if tc.verifySyncRemoved != nil {
						tc.verifySyncRemoved(t, removed)
					}
					if tc.syncErr != nil {
						return nil, tc.syncErr
					}
					return toolsMapFixture, nil
				}
				if tc.syncErr == nil {
					expectedSDKPkgs := tc.expectedSDKPkgs
					if expectedSDKPkgs == nil {
						expectedSDKPkgs = tc.readLocalsRet
					}
					core.syncSDKsFn = func(pkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
						assert.Equal(t, SimplicitySDKRootID, sdkRootID)
						assert.Equal(t, expectedSDKPkgs, pkgs)
						return []metadata.SiSDK{}, nil
					}
				}

				if tc.expectCreateRegistry > 0 {
					apackMock.EXPECT().CreateApackRegistry(toolsMapFixture).Times(tc.expectCreateRegistry).Return(&metadata.ApackRegistry{}, tc.createRegistryErr)
				}
			}

			err := core.uninstallUpdateFiles(tc.allUninstalled, tc.localPkgs)

			if tc.wantErrSubstring != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErrSubstring)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test Case: Verifies filterOutEditablePackages() correctly partitions local packages into
// non-registered (filtered) and registered (skipped) groups across a variety of inputs.
func TestUninstall_FilterOutRegisteredPackages(t *testing.T) {
	tests := []struct {
		name             string
		locals           []metadata.LocalPackage
		expectedFiltered []metadata.LocalPackage
		expectedSkipped  []string
	}{
		{
			name:             "EmptyInput",
			locals:           []metadata.LocalPackage{},
			expectedFiltered: nil,
			expectedSkipped:  nil,
		},
		{
			name: "NoRegisteredPackages",
			locals: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "commander", Version: "1.0.0", InstallerType: "archive"},
				},
				{
					Package: metadata.Package{Id: "sdk-tools", Version: "2.0.0", InstallerType: "conan"},
				},
			},
			expectedFiltered: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "commander", Version: "1.0.0", InstallerType: "archive"},
				},
				{
					Package: metadata.Package{Id: "sdk-tools", Version: "2.0.0", InstallerType: "conan"},
				},
			},
			expectedSkipped: nil,
		},
		{
			name: "AllRegisteredPackages",
			locals: []metadata.LocalPackage{
				{
					Package:  metadata.Package{Id: "reg-pkg-a", Version: "1.0.0"},
					Editable: true,
				},
				{
					Package:  metadata.Package{Id: "reg-pkg-b", Version: "3.5.0"},
					Editable: true,
				},
			},
			expectedFiltered: nil,
			expectedSkipped:  []string{"reg-pkg-a/1.0.0", "reg-pkg-b/3.5.0"},
		},
		{
			name: "MixedRegisteredAndNonRegistered",
			locals: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "commander", Version: "1.0.0", InstallerType: "archive"},
				},
				{
					Package:  metadata.Package{Id: "my-local-pkg", Version: "2.0.0"},
					Editable: true,
				},
				{
					Package: metadata.Package{Id: "sdk-tools", Version: "3.0.0", InstallerType: "conan"},
				},
				{
					Package:  metadata.Package{Id: "another-reg", Version: "4.0.0"},
					Editable: true,
				},
			},
			expectedFiltered: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "commander", Version: "1.0.0", InstallerType: "archive"},
				},
				{
					Package: metadata.Package{Id: "sdk-tools", Version: "3.0.0", InstallerType: "conan"},
				},
			},
			expectedSkipped: []string{"my-local-pkg/2.0.0", "another-reg/4.0.0"},
		},
		{
			name: "SingleRegistered",
			locals: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "pkg-a", Version: "1.0.0", InstallerType: "archive"},
				},
				{
					Package:  metadata.Package{Id: "registered-one", Version: "5.0.0"},
					Editable: true,
				},
				{
					Package: metadata.Package{Id: "pkg-b", Version: "2.0.0", InstallerType: "archive"},
				},
			},
			expectedFiltered: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "pkg-a", Version: "1.0.0", InstallerType: "archive"},
				},
				{
					Package: metadata.Package{Id: "pkg-b", Version: "2.0.0", InstallerType: "archive"},
				},
			},
			expectedSkipped: []string{"registered-one/5.0.0"},
		},
		{
			name: "RegisteredWithoutVersion",
			locals: []metadata.LocalPackage{
				{
					Package:  metadata.Package{Id: "versionless-reg"},
					Editable: true,
				},
			},
			expectedFiltered: nil,
			expectedSkipped:  []string{"versionless-reg"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered, skipped := filterOutEditablePackages(tt.locals)
			assert.Equal(t, tt.expectedFiltered, filtered, "filtered list mismatch")
			assert.Equal(t, tt.expectedSkipped, skipped, "skipped list mismatch")
		})
	}
}

/*
Test Case: Uninstall Refs - Registered packages are filtered out of locals before partitioning,
causing a ref that targets a registered package to produce a partitioning error rather than
being dispatched to an engine.
*/
func TestUninstall_UninstallRefs_RegisteredPackagesFilteredBeforePartitioning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilLocal := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilLocal.EXPECT().SltDir().Return("/test/slt").AnyTimes()

	locals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "registered-pkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				PackageType:   "archive",
			},
			Editable: true,
		},
		{
			Package: metadata.Package{
				Id:            "normal-pkg",
				Version:       "2.0.0",
				InstallerType: "archive",
				PackageType:   "archive",
			},
		},
	}
	mockUtilLocal.EXPECT().ReadLocals().Return(locals, nil)

	core := &Core{
		util:         mockUtilLocal,
		progressInfo: &metadata.ProgressInfo{},
	}

	params := uninstallParams{
		refs:   []string{"registered-pkg/1.0.0"},
		force:  true,
		isJSON: true,
	}

	resultJson, err := core.uninstallRefs(params)

	assert.Nil(t, err, "Expected no error, got: %v", err)
	assert.Equal(t, resultJson, "[]", "Expected empty JSON array as result since registered package was filtered out before uninstall process")

}

// Test Case: Uninstall All - Verifies that Uninstall with all=true excludes
// registered packages from the uninstall-all set, so only non-registered
// packages are sent to the engine.
func TestUninstall_Uninstall_RegisteredPackagesSkippedDuringUninstallAll(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()

	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("false", nil)

	locals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "registered-pkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				PackageType:   "archive",
			},
			Path:     "/user/path/registered",
			Editable: true,
		},
		{
			Package: metadata.Package{
				Id:            "normal-pkg",
				Version:       "2.0.0",
				InstallerType: "archive",
				PackageType:   "archive",
			},
			Path: "/user/path/normal",
		},
	}

	gomock.InOrder(
		mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(locals, nil),
		mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(
			[]metadata.LocalPackage{locals[0]}, nil),
	)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)

	enginesManagerAPIMock.EXPECT().GetEngines("archive", nil).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(nil, nil)

	enginesAPIMockArchive.EXPECT().UninstallPackages(gomock.Any()).
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			for _, ref := range params.Refs {
				assert.NotContains(t, ref, "registered-pkg",
					"Registered package should not appear in engine uninstall refs")
			}
			assert.Contains(t, params.Refs, "normal-pkg/2.0.0",
				"Non-registered package should be in engine uninstall refs")
			return []metadata.LocalPackage{locals[1]}, nil
		})

	localCore := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())

	argsMap := Args{}
	argsMap[metadata.ArgAll] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	data, err := localCore.Uninstall(argsMap)

	assert.Nil(t, err)
	assert.Contains(t, data, "Uninstallation complete")
}

func TestLocalPackageInstallIdentityForUninstall(t *testing.T) {
	tests := []struct {
		name string
		pkg  metadata.LocalPackage
		want string
	}{
		{
			name: "conan python_requires stored ref becomes id/version@user",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id: "silabs_package_assistant", Version: "1.8.0", InstallerType: metadata.ConanEngine,
					Reference: "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
				},
			},
			want: "silabs_package_assistant/1.8.0@silabs",
		},
		{
			name: "conan stored ref with user and channel strips revision",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
					Reference: "boards/1.2.0@silabs/2027-06#3b0013d4f675511a2fcf5fb762c79f5c",
				},
			},
			want: "boards/1.2.0@silabs/2027-06",
		},
		{
			name: "conan without stored ref falls back to id/version",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
				},
			},
			want: "boards/1.2.0",
		},
		{
			name: "archive ignores stored ref",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine,
					Reference: "zap/2026.06.17@ignored",
				},
			},
			want: "zap/2026.06.17",
		},
		{
			name: "conan stored ref with flags only",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id: "gcc", Version: "14.2.rel1", InstallerType: metadata.ConanEngine,
					Reference: "gcc/14.2.rel1@silabs|tool-requires",
				},
			},
			want: "gcc/14.2.rel1@silabs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.pkg.InstallIdentity())
		})
	}
}

func TestUninstallConanStoredRefSentToEngine(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := &Core{util: mockUtilAPI}

	originalFnExecutable := fnExecutable
	defer func() { fnExecutable = originalFnExecutable }()
	fnExecutable = func() (string, error) {
		return "/slt/bin/slt", nil
	}
	sltDirTest := filepath.Join("test", "slt")
	mockUtilAPI.EXPECT().SltDir().Return(sltDirTest).AnyTimes()

	assistant := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "silabs_package_assistant", Version: "1.8.0", InstallerType: metadata.ConanEngine,
			Reference: "silabs_package_assistant/1.8.0@silabs|python_requires#abc",
		},
		Path: "/user/path/assistant",
	}
	boardsNoChannel := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
			Reference: "boards/1.2.0@silabs#rev1",
		},
		Path: "/user/path/boards-default",
	}
	boardsChannel := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
			Reference: "boards/1.2.0@silabs/2027-06#rev2",
		},
		Path: "/user/path/boards-stream",
	}
	archivePkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine,
		},
		Path: "/user/path/zap",
	}
	locals := []metadata.LocalPackage{assistant, boardsNoChannel, boardsChannel, archivePkg}

	allResult := core.prepareUninstallAllPartitions(locals)
	assert.Empty(t, allResult.issues)
	assert.ElementsMatch(t, []string{
		"silabs_package_assistant/1.8.0@silabs",
		"boards/1.2.0@silabs",
		"boards/1.2.0@silabs/2027-06",
	}, allResult.engineToRef[metadata.ConanEngine])
	assert.Equal(t, []string{"zap/2026.06.17"}, allResult.engineToRef[metadata.ArchiveEngine])

	namedResult := core.partitionRefsToEngine([]string{"silabs_package_assistant/1.8.0"}, locals)
	assert.Empty(t, namedResult.issues)
	assert.Equal(t, []string{"silabs_package_assistant/1.8.0@silabs"}, namedResult.engineToRef[metadata.ConanEngine])

	exactStream := core.partitionRefsToEngine([]string{"boards/1.2.0@silabs/2027-06"}, locals)
	assert.Empty(t, exactStream.issues)
	assert.Equal(t, []string{"boards/1.2.0@silabs/2027-06"}, exactStream.engineToRef[metadata.ConanEngine])

	ambiguous := core.partitionRefsToEngine([]string{"boards/1.2.0"}, locals)
	assert.Len(t, ambiguous.issues, 1)
	assert.Contains(t, ambiguous.issues[0].Error(), "ambiguous package ref")
	assert.Contains(t, ambiguous.issues[0].Error(), "boards/1.2.0@silabs")
	assert.Contains(t, ambiguous.issues[0].Error(), "boards/1.2.0@silabs/2027-06")
	assert.Empty(t, ambiguous.engineToRef)

	bothChannels := core.partitionRefsToEngine([]string{
		"boards/1.2.0@silabs",
		"boards/1.2.0@silabs/2027-06",
	}, locals)
	assert.Empty(t, bothChannels.issues)
	assert.ElementsMatch(t, []string{
		"boards/1.2.0@silabs",
		"boards/1.2.0@silabs/2027-06",
	}, bothChannels.engineToRef[metadata.ConanEngine])
}

func TestResolveLocalPkgForRef(t *testing.T) {
	boardsNoChannel := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
			Reference: "boards/1.2.0@silabs#rev1",
		},
	}
	boardsStream := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
			Reference: "boards/1.2.0@silabs/2027-06#rev2",
		},
	}
	idToLocals := map[string][]metadata.LocalPackage{
		"boards": {boardsNoChannel, boardsStream},
	}

	tests := []struct {
		name    string
		ref     string
		wantID  string
		wantErr string
	}{
		{
			name:   "exact stream identity",
			ref:    "boards/1.2.0@silabs/2027-06",
			wantID: "boards/1.2.0@silabs/2027-06",
		},
		{
			name:   "exact user-only identity",
			ref:    "boards/1.2.0@silabs",
			wantID: "boards/1.2.0@silabs",
		},
		{
			name:    "ambiguous id/version",
			ref:     "boards/1.2.0",
			wantErr: "ambiguous package ref",
		},
		{
			name:    "missing identity",
			ref:     "boards/1.2.0@silabs/missing",
			wantErr: "no local installation matching",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveLocalPkgForRef(tt.ref, idToLocals)
			if tt.wantErr != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantID, got.InstallIdentity())
		})
	}
}

// System packages (engines, the running slt binary) must never be selected for removal,
// regardless of how their path happens to be spelled in local.json.
// Paths are built with filepath so separator handling matches the host OS; Windows-only
// spellings (UNC / raw backslashes) are skipped on non-Windows hosts.
func TestIsProtectedPackage(t *testing.T) {
	exePath := filepath.FromSlash("C:/Users/me/go/bin/slt.exe")
	enginesDir := filepath.FromSlash("C:/Users/me/.silabs/slt/engines")
	sltRoot := filepath.Dir(enginesDir)

	tests := []struct {
		name        string
		pkg         metadata.LocalPackage
		want        bool
		windowsOnly bool
	}{
		{
			name: "ordinary package is not protected",
			pkg:  metadata.LocalPackage{Path: filepath.Join(sltRoot, "installs", "conan", "p", "abc", "p")},
			want: false,
		},
		{
			name: "system package type is protected even outside engines dir",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{PackageType: metadata.PackageTypeSystem},
				Path:    filepath.FromSlash("C:/somewhere/else"),
			},
			want: true,
		},
		{
			name: "engine package under engines dir",
			pkg:  metadata.LocalPackage{Path: filepath.Join(enginesDir, "conan")},
			want: true,
		},
		{
			name: "engine package with lowercase drive and path",
			pkg:  metadata.LocalPackage{Path: strings.ToLower(filepath.Join(enginesDir, "conan"))},
			want: true,
		},
		{
			name:        "engine package in UNC form",
			pkg:         metadata.LocalPackage{Path: `\\?\C:\Users\me\.silabs\slt\engines\conan`},
			want:        true,
			windowsOnly: true,
		},
		{
			name: "engine package with forward slashes",
			pkg:  metadata.LocalPackage{Path: "C:/Users/me/.silabs/slt/engines/conan"},
			want: true,
		},
		{
			name: "engine package with redundant path elements",
			pkg:  metadata.LocalPackage{Path: filepath.Join(sltRoot, "installs", "..", "engines", "conan")},
			want: true,
		},
		{
			name: "running executable exact match",
			pkg:  metadata.LocalPackage{Path: exePath},
			want: true,
		},
		{
			name:        "running executable in UNC form with different case",
			pkg:         metadata.LocalPackage{Path: `\\?\c:\users\me\go\bin\slt.exe`},
			want:        true,
			windowsOnly: true,
		},
		{
			name: "empty package path is not protected",
			pkg:  metadata.LocalPackage{Path: ""},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.windowsOnly && runtime.GOOS != "windows" {
				t.Skip("Windows-specific path spelling")
			}
			assert.Equal(t, tt.want, isProtectedPackage(tt.pkg, exePath, enginesDir))
		})
	}
}

// A named uninstall of a system package must report the issue AND leave the package out of the
// engine work list -- reporting alone previously still deleted it.
func TestPartitionRefsToEngine_SystemPackageNotSentToEngine(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	sltDir := filepath.Join("C:", "sltdir")
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(sltDir)
	core := Core{util: mockUtilAPI}

	locals := []metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "conan", Version: "1.3.0-471", InstallerType: metadata.ArchiveEngine, Reference: "conan/1.3.0-471"},
			Path:    filepath.Join(sltDir, "engines", "conan"),
		},
		{
			Package: metadata.Package{Id: "commander", Version: "1.25.0", InstallerType: metadata.ArchiveEngine, Reference: "commander/1.25.0"},
			Path:    filepath.Join(sltDir, "installs", "archive", "commander"),
		},
	}

	res := core.partitionRefsToEngine([]string{"conan/1.3.0-471"}, locals)
	require.Len(t, res.issues, 1)
	assert.Contains(t, res.issues[0].Error(), "can not uninstall system package")
	assert.Empty(t, res.engineToRef, "system package must not be handed to any engine")

	// a normal package alongside the system one still goes through
	res = core.partitionRefsToEngine([]string{"conan/1.3.0-471", "commander/1.25.0"}, locals)
	require.Len(t, res.issues, 1)
	assert.Equal(t, []string{"commander/1.25.0"}, res.engineToRef[metadata.ArchiveEngine])
}

// prepareUninstallAllPartitions must not mutate the caller's slice, which is reused afterwards
// for shortcut removal and metadata sync.
func TestPrepareUninstallAllPartitions_DoesNotMutateCallerSlice(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	sltDir := filepath.Join("C:", "sltdir")
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(sltDir)
	core := Core{util: mockUtilAPI}

	locals := []metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "conan", Version: "1.3.0-471", InstallerType: metadata.ArchiveEngine},
			Path:    filepath.Join(sltDir, "engines", "conan"),
		},
		{
			Package: metadata.Package{Id: "commander", Version: "1.25.0", InstallerType: metadata.ArchiveEngine},
			Path:    filepath.Join(sltDir, "installs", "archive", "commander"),
		},
		{
			Package: metadata.Package{Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine},
			Path:    filepath.Join(sltDir, "installs", "archive", "zap"),
		},
	}
	before := slices.Clone(locals)

	res := core.prepareUninstallAllPartitions(locals)

	assert.Equal(t, before, locals, "caller's slice must be untouched")
	assert.NotContains(t, res.engineToRef[metadata.ArchiveEngine], "conan/1.3.0-471")
	assert.ElementsMatch(t,
		[]string{"commander/1.25.0", "zap/2026.06.17"},
		res.engineToRef[metadata.ArchiveEngine])
}
