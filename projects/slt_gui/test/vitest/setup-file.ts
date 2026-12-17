/*******************************************************************************
 * @file
 * @brief Set up browser storage and component cleanup for GUI tests.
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

// This file will be run before each test file

import { enableAutoUnmount } from '@vue/test-utils';
import { afterEach } from 'vitest';
import { stubBrowserStorage } from './helpers/browser-storage';

stubBrowserStorage();
// Dispose dialogs (and their pending transitions) while the test DOM still exists.
enableAutoUnmount(afterEach);
