/*******************************************************************************
 * @file
 * @brief Verify how resource tiles open links in browser and Electron contexts.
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
import { createTestingPinia } from '@pinia/testing';
import DistractionItems from '/src/components/DistractionItems.vue';
import { useMetaStore } from 'src/stores/meta';

installQuasarPlugin();

describe('DistractionItems', () => {
  it('test DistractionItems mount openDistraction default', async () => {
    const wrapper = mount(DistractionItems, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
          }),
        ],
      },
    });

    const metaStore = useMetaStore();

    window.open = vi.fn();

    expect(metaStore.getDistractions).toHaveBeenCalledTimes(1);

    wrapper.vm.openDistraction('http://example.com');

    expect(window.open).toHaveBeenLastCalledWith(
      'http://example.com',
      '_blank'
    );
  });

  it('test DistractionItems openDistraction electronAPI', async () => {
    const wrapper = mount(DistractionItems, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
          }),
        ],
      },
    });

    const metaStore = useMetaStore();

    window.electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi.fn(),
      openExternalUrl: vi.fn(),
    };

    expect(metaStore.getDistractions).toHaveBeenCalledTimes(1);

    wrapper.vm.openDistraction('http://example.com');

    expect(window.electronAPI.openExternalUrl).toHaveBeenLastCalledWith(
      'http://example.com'
    );
  });
});
