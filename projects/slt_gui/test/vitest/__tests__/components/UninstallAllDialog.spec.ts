/*******************************************************************************
 * @file
 * @brief Verify bulk removal with an empty catalog and a successful uninstall.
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
import { Notify } from 'quasar';
import UninstallAllDialog from '/src/components/dialogs/UninstallAllDialog.vue';

installQuasarPlugin({ plugins: { Notify } });

describe('UninstallAllDialog', () => {
  it('test UninstallAllDialog props', async () => {
    const wrapper = mount(UninstallAllDialog, {
      propsData: {
        modelValue: true,
        //  progress,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm.showAlert).toStrictEqual(true);
  });

  it('test UninstallAllDialog uninstallAllPackages nopackages', async () => {
    const wrapper = mount(UninstallAllDialog, {
      propsData: {
        modelValue: true,
        //  progress,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                locatePkgs: [],
              },
            },
          }),
        ],
      },
    });
    wrapper.vm.$q.notify = vi.fn();
    expect(wrapper.vm.showAlert).toStrictEqual(true);
    expect(wrapper.vm.resultDialog).toStrictEqual(false);
    expect(wrapper.vm.uninstalling).toStrictEqual(false);

    wrapper.vm.packageStore.getLocate = vi
      .fn()
      .mockReturnValue(Promise.resolve());
    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(0);
    wrapper.vm.uninstallAllPackages();
    expect(wrapper.vm.packageStore.getLocate).toHaveBeenCalledTimes(1);
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(1);
  });

  it('test UninstallAllDialog uninstallAllPackages success', async () => {
    const wrapper = mount(UninstallAllDialog, {
      propsData: {
        modelValue: true,
        //  progress,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                locatePkgs: [
                  {
                    id: '7-zip',
                    compositeId: '7-zip-22_01',
                    subPackage: false,
                    version: '22.01',
                    label: '',
                    description: '',
                    selected: false,
                    icon: '',
                    packageType: 'software',
                    installerType: 'conan',
                    installations: undefined,
                    dependencies: undefined,
                    installed: false,
                  },
                ],
              },
            },
          }),
        ],
      },
    });
    wrapper.vm.$q.notify = vi.fn();
    expect(wrapper.vm.showAlert).toStrictEqual(true);
    expect(wrapper.vm.resultDialog).toStrictEqual(false);
    expect(wrapper.vm.uninstalling).toStrictEqual(false);

    wrapper.vm.packageStore.getLocate = vi
      .fn()
      .mockReturnValue(Promise.resolve());
    wrapper.vm.packageStore.postUninstall = vi
      .fn()
      .mockReturnValue(Promise.resolve());

    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(0);
    wrapper.vm.uninstallAllPackages();
    expect(wrapper.vm.packageStore.getLocate).toHaveBeenCalledTimes(1);
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.packageStore.postUninstall).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(0);

    expect(wrapper.vm.showAlert).toStrictEqual(true);
    expect(wrapper.vm.resultDialog).toStrictEqual(false);
    expect(wrapper.vm.uninstalling).toStrictEqual(true);
  });
});
