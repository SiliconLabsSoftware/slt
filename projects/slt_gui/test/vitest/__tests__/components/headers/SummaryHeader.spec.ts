/*******************************************************************************
 * @file
 * @brief Verify the installation summary header mounts with a test store.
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
import { describe, expect, it, vi } from 'vitest';
import { createTestingPinia } from '@pinia/testing';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';

import SummaryHeader from '/src/components/headers/SummaryHeader.vue';

installQuasarPlugin();

describe('SummaryHeader', () => {
  it('mount SummaryHeader sanity check', () => {
    const wrapper = mount(SummaryHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(),
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });
});
