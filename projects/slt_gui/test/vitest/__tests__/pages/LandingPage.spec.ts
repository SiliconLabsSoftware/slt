/*******************************************************************************
 * @file
 * @brief Check the install track chosen from the wizard landing page.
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
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';

import LandingPage from '/src/pages/wizard/LandingPage.vue';

vi.mock('vue-router', async () => {
  return {
    useRouter: () => ({
      push: vi.fn(),
    }),
  };
});

installQuasarPlugin();

describe('LandingPage', () => {
  it('test LandingPage setInstallTrack', async () => {
    const wrapper = mount(LandingPage, {});

    wrapper.vm.setInstallTrack('technologyInstall');

    expect(wrapper.emitted()['update:page'][0][0]).toStrictEqual(
      'technologyInstall'
    );
  });
});
