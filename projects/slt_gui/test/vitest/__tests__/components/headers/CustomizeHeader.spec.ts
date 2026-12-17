/*******************************************************************************
 * @file
 * @brief Check success and failure when exporting a customization recipe.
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
import { Loading, Notify } from 'quasar';
import { createTestingPinia } from '@pinia/testing';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { usePackageStore } from 'src/stores/package';

import CustomizeHeader from '/src/components/headers/CustomizeHeader.vue';

installQuasarPlugin({ plugins: { Loading, Notify } });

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

describe('CustomizeHeader component', () => {
  beforeEach(() => {
    Loading.show = vi.fn();
    Loading.hide = vi.fn();
  });

  it('test export recipe', async () => {
    const currentPkgs = [
      {
        id: 'simplicity-commander',
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false,
      },
      {
        id: 'slc_cli',
        version: '5.8.0.0',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false,
      },
    ];
    const wrapper = await mount(CustomizeHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                advancedInstallPkgs: currentPkgs,
                flow: 'advanced',
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.route.meta.title).toBe('title');
    wrapper.vm.$q.notify = vi.fn();

    const packageStore = usePackageStore();

    packageStore.postExportRecipe = vi.fn(() => {
      return new Promise((resolve, reject) => {
        resolve({
          data: 'some recipe data',
          status: 200,
          statusText: 'OK',
        });
      });
    });

    await wrapper.vm.exportRecipe();

    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(0);
    expect(Loading.show).toHaveBeenCalledTimes(1);
    expect(packageStore.postExportRecipe).toHaveBeenLastCalledWith(currentPkgs);

    expect(Loading.hide).toHaveBeenCalledTimes(1);
  });

  it('test export recipe request error', async () => {
    const wrapper = await mount(CustomizeHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
          }),
        ],
      },
    });

    expect(wrapper.vm.route.meta.title).toBe('title');
    wrapper.vm.$q.notify = vi.fn();

    const packageStore = usePackageStore();
    const error: Error = new Error('some error');

    packageStore.postExportRecipe = vi.fn(() => {
      return new Promise((resolve, reject) => {
        reject(error);
      });
    });

    await wrapper.vm.exportRecipe();

    expect(wrapper.vm.$q.notify).toHaveBeenCalledWith({
      message: error.message,
      type: 'negative',
    });
    expect(Loading.show).toHaveBeenCalledTimes(1);
    expect(packageStore.postExportRecipe).toHaveBeenLastCalledWith([]);
    expect(Loading.hide).toHaveBeenCalledTimes(1);
  });
});
