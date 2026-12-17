/*******************************************************************************
 * @file
 * @brief Verify that the routed application root mounts.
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
import App from '/src/App.vue';

installQuasarPlugin();

vi.mock('vue-router', async () => {
  return {
    useRouter: () => ({
      isReady: vi.fn(),
    }),
  };
});

vi.mock('src/services', () => ({
  WebSocketManager: {
    getInstance: vi.fn(() => ({
      create: vi.fn(),
      close: vi.fn(),
    })),
  },
}));

describe('App', () => {
  it('mount App sanity check', () => {
    const wrapper = mount(App, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
          }),
        ],
      },
    });

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });
});
