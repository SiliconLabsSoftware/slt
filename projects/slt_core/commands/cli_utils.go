/*******************************************************************************
 * @file
 * @brief Typed command argument extraction and engine option construction.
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
	"fmt"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
)

// general utility functions applicable to several different cli commands

// Creates an engine options passthrough object for relevant engine apis, based on the argument mapping passed in. This
// automatically performs the necessary extraction and type deduction of the argument listing, so the caller need
// only care about their specific arguments, and then call this at the end to collect the remaining arguments that
// might otherwise be relevant to pass to the underling engine
func createEngineOptions(args map[string]any) (enginesapi.EngineOptions, error) {

	// checkUpdates maps to both --check-updates and --update. --check-updates is specific to a python scripted
	// extension, but for now on the SLT side checkUpdates is a trigger for both of them.
	checkUpdates, err := extractOption(args, metadata.ArgCheckUpdates, false)
	if err != nil {
		return enginesapi.EngineOptions{}, wrongTypeWarning(args[metadata.ArgCheckUpdates], checkUpdates, metadata.ArgCheckUpdates)
	}

	// don't even bother including an option if it isn't actually supplied, otherwise we will kill the
	// concept of 'engine defaults'. If it isn't supplied, it shouldn't appear in the map at all.
	optionsMap := make(map[string]any)
	if checkUpdates {
		// ensure both --update and --check-updates are accounted for
		optionsMap[enginesapi.EngineOptionsCheckUpdates] = checkUpdates
		optionsMap[enginesapi.EngineOptionsUpdate] = checkUpdates
	}

	return enginesapi.EngineOptions{
		Options: optionsMap,
	}, nil
}

// Extracts the value if it exists. The second return is false if it
// did not exist. The first return is the actual value, which would be
// the zero value for this type in the event it didn't exist.
// If the type check fails, this will log out an issue, but otherwise
// act like the value didn't exist.
// When there is no valid value to extract, this will return emptyVal.
// As such, the client always defines the default value to take.
func extractOption[E any](args Args, index string, emptyVal E) (E, error) {
	if value, okHasArg := args[index]; okHasArg {
		if extracted, okType := value.(E); okType {
			return extracted, nil
		}
		// arg existed, but type was wrong. This is the worst case, as it implies
		// a usage issue
		return emptyVal, fmt.Errorf("wrong arg type - expected %T but got %T", *new(E), value)
	}

	return emptyVal, nil
}

// when an option is not of an expected type for extraction, this should be called with the raw value and name. In
// return, it will return an error object that describes the type incongruity, piggy backing off of the existing error.
// primarily intended so that all option type issues share the same phrasing in the error message.
func wrongTypeWarning(badVar any, expectedType any, name string) error {
	return fmt.Errorf("%s parameter of wrong type: %v (expected %T)", name, badVar, expectedType)
}
