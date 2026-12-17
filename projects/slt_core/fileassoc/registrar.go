/*******************************************************************************
 * @file
 * @brief Selection and invocation of platform file association registrars.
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

//Package fileassoc implementation
package fileassoc

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"slt/slt_core/metadata"
)

// registration describes one association to register for the current OS.
type registration struct {
	PackageId string
	// Label is shown to the user when the association needs a name.
	Label string
	// ExePath is the resolved executable for the current platform.
	ExePath string
	Spec    metadata.ApackAssociation
}

// registrar performs the OS specific work. Register returns the record that
// Unregister later needs; Unregister must tolerate already-missing items.
type registrar interface {
	Register(req registration) (metadata.FileAssociationRecord, error)
	Unregister(rec metadata.FileAssociationRecord) error
}

// commandRunner runs an external command and returns its standard output.
type commandRunner func(name string, args ...string) (string, error)

const commandTimeout = 60 * time.Second

func defaultCommandRunner(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		var stderr string
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr = strings.TrimSpace(string(exitErr.Stderr))
		}
		if stderr != "" {
			return string(out), fmt.Errorf("%s: %w: %s", name, err, stderr)
		}
		return string(out), fmt.Errorf("%s: %w", name, err)
	}
	return string(out), nil
}

// newRegistrar selects the registrar for a GOOS value.
func newRegistrar(goos string) registrar {
	switch goos {
	case "windows":
		return newWindowsRegistrar()
	case "linux":
		return newLinuxRegistrar()
	case "darwin":
		return newDarwinRegistrar()
	default:
		return unsupportedRegistrar{goos: goos}
	}
}

type unsupportedRegistrar struct{ goos string }

func (u unsupportedRegistrar) Register(registration) (metadata.FileAssociationRecord, error) {
	return metadata.FileAssociationRecord{}, fmt.Errorf("file associations are not supported on %s", u.goos)
}

func (u unsupportedRegistrar) Unregister(metadata.FileAssociationRecord) error { return nil }
