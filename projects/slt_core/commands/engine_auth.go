/*******************************************************************************
 * @file
 * @brief Authentication of installer engines against restricted remotes.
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
	"errors"
	"fmt"
	"time"

	"slt/slt_core/auth"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
)

// engineAuthUser is the username SLT uses when authenticating against
// engine remotes. Hardcoded here in the policy layer (rather than in any
// individual engine) so the engines themselves remain generic.
const engineAuthUser = "demo"

// authAPIFn allows tests to inject a mock auth.AuthAPI without exporting
// the dependency through the Core struct. Defaults to the package singleton.
var authAPIFn = func() auth.AuthAPI { return auth.NewAuthAPI() }

var ErrAnonymousRemoteAuthRequired = errors.New("anonymous session: SLT access token required to authenticate restricted remotes")

// ensureRemoteAuth authenticates the supplied engine against remotes described
// in restricted update-site remote files. SLT core deliberately treats the file
// content as engine-owned and passes paths through unchanged.
func (context *Core) ensureRemoteAuth(
	engineAPI enginesapi.EngineAPI,
	engineName string,
	remoteFiles []string,
) error {
	if len(remoteFiles) == 0 {
		return nil
	}

	token, err := authAPIFn().GetAccessToken()
	if err != nil {
		return fmt.Errorf("failed to read access token for engine %q remote auth: %w", engineName, err)
	}
	if token == "" {
		return fmt.Errorf("engine %q has %d restricted remote file(s) but no SLT session is active; run `slt login` to authenticate: %w",
			engineName, len(remoteFiles), ErrAnonymousRemoteAuthRequired)
	}

	start := time.Now()
	logger.Log("ensureRemoteAuth: authenticating engine %q using %d restricted remote file(s)", engineName, len(remoteFiles))
	err = engineAPI.RemoteLogin(remoteFiles, engineAuthUser, token)
	logger.Log("ensureRemoteAuth: engine %q remote auth completed in %s", engineName, time.Since(start))
	return err
}

func (context *Core) ensureRemoteAuthForEngines(
	pkgsByEngine pkgsByEngineMap,
	manifest []metadata.Package,
	restrictedRemoteFiles map[string][]string,
) error {
	for engineName := range pkgsByEngine {
		files := restrictedRemoteFiles[engineName]
		if len(files) == 0 {
			continue
		}
		engineInfo, err := context.engineManager.GetEngines(engineName, manifest)
		if err != nil {
			return err
		}
		if err := context.ensureRemoteAuth(engineInfo[0].API, engineName, files); err != nil {
			return err
		}
	}
	return nil
}

// ClearAllEngineAuth drops cached engine credentials by invoking
// EngineAPI.ClearAuth on every installed engine. Best effort: per-engine
// failures are logged but do not abort the iteration so that one stuck
// engine cannot prevent logout from completing.
//
// Invoked by the auth-logout flow (before AuthAPI.DeleteAuth so engines
// can still reach the ID provider if they need to during logout) and at
// the end of an ephemeral session so on-disk credential files do not
// outlive the SLT process.
func (context *Core) ClearAllEngineAuth() error {
	engines, err := context.engineManager.GetInstalledEngines()
	if err != nil {
		return fmt.Errorf("clearAllEngineAuth: failed to enumerate installed engines: %w", err)
	}

	var firstErr error
	for i := range engines {
		ei := engines[i]
		if ei.API == nil {
			continue
		}
		remoteFiles := context.restrictedRemoteFilesForEngine(ei.Name)
		if err := ei.API.ClearAuth(remoteFiles); err != nil {
			logger.LogError("clearAllEngineAuth: engine %q ClearAuth failed: %v", ei.Name, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}
