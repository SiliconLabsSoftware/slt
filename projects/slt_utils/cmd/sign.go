/*******************************************************************************
 * @file
 * @brief Signing a file with a private key.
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

	"github.com/spf13/cobra"
)

var (
	signTargetFile string
	pkcs12Cert     string
	certPw         string
	verify         bool
)

var signCmd = &cobra.Command{
	Use:   "sign",
	Short: "Sign given file by private key",
	Long: `Sign given file by private key and verify signaure
both private key and public key are hardcoded.`,
	Run: func(cmd *cobra.Command, args []string) {
		privateKeyBytes, publicKeyBytes, err := keysFromPkcsCert(pkcs12Cert, certPw)
		if err != nil {
			cobra.CheckErr(err)
		}
		signature, err := createSignature(signTargetFile, privateKeyBytes)
		cobra.CheckErr(err)
		fmt.Printf("The resulted signature:\n%s\n", signature)

		if verify {
			err = VerifySignature(signature, signTargetFile, publicKeyBytes)
			cobra.CheckErr(err)
			fmt.Println("Signature verified ok")
		}
	},
}

func init() {
	rootCmd.AddCommand(signCmd)
	signCmd.Flags().StringVarP(&signTargetFile, "file", "f", "", "target file (required).")
	signCmd.Flags().StringVarP(&pkcs12Cert, "cert", "c", "", "PKCS12 certificate file (optional).")
	signCmd.Flags().StringVarP(&certPw, "password", "p", "", "PKCS12 certificate password (optional).")
	signCmd.Flags().BoolVarP(&verify, "verify", "v", false, "verify signature (optional).")
	signCmd.MarkFlagRequired("file")
}
