/*******************************************************************************
 * @file
 * @brief Verify the missing-route page renders with its default state.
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

import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import ErrorNotFound from '/src/pages/ErrorNotFound.vue';

installQuasarPlugin();

describe('ErrorNotFound', () => {
  it('mount ErrorNotFound default props', () => {
    const wrapper = mount(ErrorNotFound, {});

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });
});
