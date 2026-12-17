/*******************************************************************************
 * @file
 * @brief Selection of access guidance for restricted packages.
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

	"slt/slt_core/auth"
	"slt/slt_core/metadata"
)

// isLoggedIn reports whether the current user has a usable access token.
// Package-level var (not func) so tests can swap it.
var isLoggedIn = auth.CurrentSessionIsLoggedIn

// Restricted action hints surfaced to GUI clients via the list JSON, so the GUI
// can render the right CTA from the list response instead of a live login flag
// (the button then only changes when the list is re-fetched).
const (
	restrictedActionNone         = ""
	restrictedActionLogin        = "login"
	restrictedActionContactSales = "contact-sales"
)

// advertisedAccessAction returns the GUI CTA for a package. Only
// advertised-restricted survivors get a CTA; an entitled user's package would
// have won the manifest merge and never reach a client as advertised.
func advertisedAccessAction(p *metadata.Package) string {
	return advertisedAccessActionForLogin(p, isLoggedIn())
}

func advertisedAccessActionForLogin(p *metadata.Package, loggedIn bool) string {
	if p.RestrictedType != metadata.RestrictedAdvertised {
		return restrictedActionNone
	}
	if !loggedIn {
		return restrictedActionLogin
	}
	return restrictedActionContactSales
}

// advertisedAccessMessage returns the user-facing hint for an advertised-
// restricted package the current user cannot install. It derives from the same
// action used by the GUI so the CLI wording and GUI CTA stay in sync.
func advertisedAccessMessage(p *metadata.Package) string {
	switch advertisedAccessAction(p) {
	case restrictedActionLogin:
		return "Run 'slt auth login' for access."
	case restrictedActionContactSales:
		if p.ContactUrl != "" {
			return fmt.Sprintf("Contact sales: %s", p.ContactUrl)
		}
		return "Contact sales for access."
	default:
		return ""
	}
}
