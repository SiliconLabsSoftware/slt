/*******************************************************************************
 * @file
 * @brief Reading interactive input and prompting for confirmation.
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

package w_go

import (
	"bufio"
	"fmt"
	"os"

	"golang.org/x/term"
)

func ReadUserInput(prompt string) (string, error) {
	fmt.Printf("%s: ", prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return scanner.Text(), nil
	} else {
		return "", scanner.Err()
	}
}

func YesNo(prompt string, noEmoji bool) bool {
	// Set the terminal to raw mode
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)
	fmt.Printf("%v%v [y/n]", EmojiQuestion.Emoji(noEmoji), prompt)
	b := make([]byte, 1)
	_, err = os.Stdin.Read(b)
	if err != nil {
		fmt.Println(err)
		return false
	}
	ch := string(b[0])
	fmt.Printf("\r\n")
	if ch == "y" || ch == "Y" {
		return true
	} else {
		return false
	}
}
