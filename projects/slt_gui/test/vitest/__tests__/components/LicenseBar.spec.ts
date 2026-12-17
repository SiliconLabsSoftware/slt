/*******************************************************************************
 * @file
 * @brief Check license acceptance and the link to the kit disclaimer.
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

import LicenseBar from '/src/components/LicenseBar.vue';

installQuasarPlugin();

describe('LicenseBar', () => {
  it('check LicenseBar accept license', async () => {
    const wrapper = mount(LicenseBar, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: { licenseAccepted: false },
          }),
        ],
      },
    });

    expect(wrapper.vm).toBeTruthy();

    const toggle = wrapper.get('#license_checkbox');
    expect(wrapper.vm.packageStore.licenseAccepted).toBe(false);
    await toggle.trigger('click');
    expect(wrapper.vm.packageStore.licenseAccepted).toBe(true);

    wrapper.unmount();
  });
});

describe('EVB/Kit Disclaimer link', () => {
  it('displays the disclaimer and links to the EVB/Kit Disclaimer page', () => {
    const wrapper = mount(LicenseBar, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
          }),
        ],
      },
    });

    const disclaimerLink = wrapper.get('#evbKitDisclaimerLink');
    expect(disclaimerLink.text()).toBe('EVB/Kit Disclaimer');
    expect(disclaimerLink.attributes('href')).toBe(
      'https://updates.silabs.com/studio/licenses/EVB_Kit_Disclaimer.html',
    );

    wrapper.unmount();
  });
});
