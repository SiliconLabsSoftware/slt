/*******************************************************************************
 * @file
 * @brief Check first-install routing and navigation between installer entry points.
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
import { LocalStorage } from 'quasar';
import ForkPage from '/src/pages/ForkPage.vue';

installQuasarPlugin({ plugins: { LocalStorage } });

const routerPush = vi.fn();
vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      meta: {},
    }),
    useRouter: () => ({
      push: routerPush,
      isReady: vi.fn(),
    }),
  };
});

describe('ForkPage', () => {
  it('test ForkPage onMounted', async () => {
    const wrapper = mount(ForkPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm.packageStore.resetWizard).toHaveBeenCalledTimes(1);
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenLastCalledWith({ name: 'home' });
    expect(wrapper.vm.packageStore.getUpdate).toHaveBeenCalledTimes(0);
    wrapper.unmount();
  });
  it('test ForkPage onMounted not firstTimeInstall', async () => {
    const wrapper = mount(ForkPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                firstTimeInstall: false,
              },
            },
          }),
        ],
      },
    });
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenLastCalledWith({ name: 'home' });
    expect(wrapper.vm.packageStore.getUpdate).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });
  it('test ForkPage setPage', async () => {
    const wrapper = mount(ForkPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm.packageStore.resetWizard).toHaveBeenCalledTimes(1);
    wrapper.vm.setPage('page');
    expect(routerPush).toHaveBeenLastCalledWith({ name: 'page' });
    wrapper.unmount();
  });
});
