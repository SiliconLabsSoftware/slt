/*******************************************************************************
 * @file
 * @brief Exercise recipe imports, exports, and error handling in the advanced step.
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
import { AxiosHeaders, AxiosResponse } from 'axios';

import AdvancedHeader from '/src/components/headers/AdvancedHeader.vue';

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

describe('AdvancedHeader component', () => {
  beforeEach(() => {
    Loading.show = vi.fn();
    Loading.hide = vi.fn();
  });

  it('test import recipe', async () => {
    const wrapper = await mount(AdvancedHeader, {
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

    packageStore.postImportRecipe = vi.fn(
      (file: File): Promise<AxiosResponse<any, any>> => {
        return new Promise((resolve, reject) => {
          resolve({
            data: null,
            status: 200,
            statusText: 'OK',
            headers: {},
            config: {
              headers: new AxiosHeaders(),
            },
          });
        });
      }
    );

    const testFile = new File(['foo'], 'foo.txt', {
      type: 'text/plain',
    });
    wrapper.vm.file = testFile;

    await wrapper.vm.importRecipe();

    expect(Loading.show).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(0);
    expect(packageStore.postImportRecipe).toHaveBeenLastCalledWith(testFile);
    expect(Loading.hide).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.file).toBe(null);
  });

  it('test import recipe error', async () => {
    const wrapper = await mount(AdvancedHeader, {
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

    packageStore.postImportRecipe = vi.fn(
      (file: File): Promise<AxiosResponse<any, any>> => {
        return new Promise((resolve, reject) => {
          reject(error);
        });
      }
    );

    const testFile = new File(['foo'], 'foo.txt', {
      type: 'text/plain',
    });
    wrapper.vm.file = testFile;

    await wrapper.vm.importRecipe();

    expect(Loading.show).toHaveBeenCalledTimes(1);
    expect(packageStore.postImportRecipe).toHaveBeenLastCalledWith(testFile);

    expect(wrapper.vm.$q.notify).toHaveBeenCalledWith({
      message: error.message,
      type: 'negative',
    });
    expect(Loading.hide).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.file).toBe(null);
  });

  it('test export recipe', async () => {
    const advancedInstallPkgs = [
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
    const wrapper = await mount(AdvancedHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                advancedInstallPkgs,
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
    expect(packageStore.postExportRecipe).toHaveBeenLastCalledWith(
      advancedInstallPkgs
    );

    expect(Loading.hide).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.file).toBe(null);
  });

  it('test export recipe request error', async () => {
    const wrapper = await mount(AdvancedHeader, {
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
    expect(wrapper.vm.file).toBe(null);
  });
});
