/*******************************************************************************
 * @file
 * @brief Blink examples functions
 *******************************************************************************
 * # License
 * <b>Copyright 2020 Silicon Laboratories Inc. www.silabs.com</b>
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

 #ifndef BLINK_H
 #define BLINK_H
 
 /***************************************************************************//**
  * Initialize blink example
  ******************************************************************************/
 void blink_init(void);
 
 /***************************************************************************//**
  * Blink ticking function
  ******************************************************************************/
 void blink_process_action(void);
 
 #endif  // BLINK_H