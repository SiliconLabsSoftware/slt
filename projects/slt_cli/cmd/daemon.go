/*******************************************************************************
 * @file
 * @brief Command-line control of the local SLT daemon.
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

//Package cmd implementation

package cmd

import (
	"fmt"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"slt/slt_web_server/daemon"
	"slt/slt_web_server/webutil"

	"github.com/spf13/cobra"
)

var port int
var start bool
var run bool
var stop bool
var open bool
var local bool
var initializeInstallationLocation bool

var daemonCmd *cobra.Command

func newDaemonCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "daemon",
		Short: "Start/Stop Daemon",
		Long:  `Start and stop the Daemon process`,
		Run: func(cmd *cobra.Command, args []string) {
			var argsMap = daemon.Args{}
			// we do not suspend stdout/err even with json when invoking the daemon -- it is merely
			// passed through.
			argsMap[metadata.ArgJsonOutput] = argJsonOutput
			argsMap["port"] = port
			argsMap["open"] = open
			argsMap["local"] = local

			var err error
			ret := ""

			if initializeInstallationLocation && !start {
				err = fmt.Errorf("--initialize-installation-location requires --start")
			} else if start {
				if initializeInstallationLocation {
					err = coreAPI.InstallationInitializeLocationConfirmation()
				}
				if err == nil {
					ret, err = daemonAPI.Start(argsMap)
				}
			} else if stop {
				ret, err = daemonAPI.Stop(argsMap)
			} else if run {
				// Ensure Core instances created by the web server know the SLT version
				// (same ldflags-injected value as root.go uses for the CLI coreAPI).
				webutil.SetSltVersion(sltVersion)
				err = daemonAPI.Run(argsMap)
			}

			cobra.CheckErr(err)
			if err != nil {
				logger.FlushLog()
				exitFn(1)
				return
			}
			fmt.Fprint(cmd.OutOrStdout(), ret)

		},
	}
}

func InitDaemonCMD(cmd *cobra.Command) {
	daemonCmd = newDaemonCmd()
	daemonCmd.Hidden = true

	cmd.AddCommand(daemonCmd)

	daemonCmd.Flags().BoolVarP(&start, "start", "s", false, "start daemon")
	daemonCmd.Flags().BoolVarP(&run, "run", "r", false, "run server (intended for internal use only)")
	//TODO: Find a better shorthand not conflifcitng with start
	daemonCmd.Flags().BoolVarP(&stop, "stop", "t", false, "stop/terminate daemon")
	daemonCmd.Flags().BoolVarP(&open, "open", "o", false, "open Simplicity Installer in default browser")
	daemonCmd.Flags().BoolVarP(&local, "local", "l", false, "lockfile and logfiles will be created at execution directory, otherwise in ~/.silabs/daemon")
	daemonCmd.Flags().IntVarP(&port, "port", "p", 52000, "specify none default(52000) port in range of 1024-65535 for the Daemon Web Server")
	daemonCmd.Flags().BoolVar(&initializeInstallationLocation, "initialize-installation-location", false, "initialize installation location confirmation (intended for internal use only)")
	_ = daemonCmd.Flags().MarkHidden("initialize-installation-location")

	daemonCmd.MarkFlagsMutuallyExclusive("start", "stop", "run")
	daemonCmd.MarkFlagsMutuallyExclusive("stop", "open")
	daemonCmd.MarkFlagsMutuallyExclusive("stop", "port")
	daemonCmd.MarkFlagsOneRequired("start", "stop", "run")
}

func init() {
	InitDaemonCMD(rootCmd)
}
