/*******************************************************************************
 * @file
 * @brief Verify the wizard results page mounts with Pinia and Quasar.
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
import { LocalStorage } from 'quasar';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';

import SummaryPage from '/src/pages/wizard/SummaryPage.vue';

installQuasarPlugin({ plugins: { LocalStorage } });

describe('SummaryPage', () => {
  it('mount MainLayout sanity check', () => {
    const wrapper = mount(SummaryPage, {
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
