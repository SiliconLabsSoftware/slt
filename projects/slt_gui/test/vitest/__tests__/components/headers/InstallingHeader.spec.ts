/*******************************************************************************
 * @file
 * @brief Check the installation progress header's initial state.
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
import { createTestingPinia } from '@pinia/testing';
import { describe, expect, it, vi } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import InstallingHeader from '/src/components/headers/InstallingHeader.vue';

installQuasarPlugin();

vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      meta: {
        title: 'title',
      },
    }),
  };
});

describe('InstallingHeader', () => {
  it('test InstallingHeader initial values', async () => {
    const progress = {
      label: 'label',
      progress: 0,
      result: [],
      status: '',
      subLabel: 'sublabel',
    };
    const wrapper = mount(InstallingHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    wrapper.vm.packageStore.progress[
      wrapper.vm.packageStore.wizardOperationId
    ] = progress;

    expect(wrapper.vm.route.meta.title).toBe('title');
    expect(wrapper.vm.progress).toEqual(progress);
  });
});
