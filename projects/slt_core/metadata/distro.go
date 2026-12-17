/*******************************************************************************
 * @file
 * @brief Distribution and site metadata models.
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

// This is the feature level of the SLT CLI. The way this is expected to work:
//
//	When fetching a `site.json` or `distro.json` the feature level in that file is compared with the feature level that is burnt into the library right here.
//	   a.) If the feature level in `site.json` or `distro.json` is same or less than the one here, then proceed without any warnings.
//
//	   b.) If the feature level in `site.json` or `distro.json` is MORE than the one here then:
//	          - the sdm (or slt) installer is considered "out-of-date".
//	          - a loud message will be printed to that effect, prompting user to upgrade to a newer sdm.
//	          - user will still be allowed to proceed, with with ample warnings that they are running an old version and results will be unpredictable.
const SltFeatureLevel = 1

//Distro struct
type Distro struct {
	Id           string       `json:"id"`
	Description  string       `json:"description,omitempty"`
	FeatureLevel int          `json:"featureLevel,omitempty"`
	Sites        []DistroSite `json:"sites,omitempty"`
}

//DistroSite struct
type DistroSite struct {
	Id           string `json:"id"`
	Description  string `json:"description,omitempty"`
	URL          string `json:"url,omitempty"`
	FeatureLevel int    `json:"featureLevel,omitempty"`
	Availability string `json:"availability,omitempty"`
}