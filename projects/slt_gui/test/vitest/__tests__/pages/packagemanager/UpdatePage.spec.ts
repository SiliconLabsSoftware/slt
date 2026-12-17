/*******************************************************************************
 * @file
 * @brief Verify update retrieval and the page's first-load behavior.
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
import UpdatePage from '/src/pages/packagemanager/UpdatePage.vue';
import { createTestingPinia } from '@pinia/testing';

installQuasarPlugin();
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    d: (key: string) => key
  })
}));

describe('UpdatePage', () => {
  it('mount UpdatePage default props', () => {
    const wrapper = mount(UpdatePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {}
          })
        ]
      }
    });

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });

  it('UpdatePage getUpdate', () => {
    const wrapper = mount(UpdatePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: { package: { updatesFetchedOnce: true } }
          })
        ]
      }
    });

    wrapper.vm.getUpdate();
    expect(wrapper.vm.packageStore.getUpdate).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it('UpdatePage onMounted calls getUpdate when updatesFetchedOnce is false', async () => {
    const wrapper = mount(UpdatePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: { package: { updatesFetchedOnce: false } }
          })
        ]
      }
    });
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.packageStore.getUpdate).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it('UpdatePage onMounted does not call getUpdate when updatesFetchedOnce is true', async () => {
    const wrapper = mount(UpdatePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: { package: { updatesFetchedOnce: true } }
          })
        ]
      }
    });
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.packageStore.getUpdate).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('UpdatePage updatePackages', () => {
    const wrapper = mount(UpdatePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {}
          })
        ]
      }
    });

    wrapper.vm.updatePackages();
    expect(wrapper.vm.packageStore.postUpdate).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it('UpdatePage selectedForUpdate', async () => {
    const updatePkgs = [
      {
        original: {
          id: 'gcc-arm-none-eabi',
          compositeId: 'gcc-arm-none-eabi-10_3-2021_10',
          subPackage: false,
          version: '10.3-2021.10',
          label: '',
          description: '',
          selected: true,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        },
        updated: {
          id: 'gcc-arm-none-eabi',
          compositeId: 'gcc-arm-none-eabi-10_3-2022_10',
          subPackage: false,
          version: '10.3-2022.10',
          label: '',
          description: '',
          selected: true,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        }
      },
      {
        original: {
          id: 'iar',
          compositeId: 'iar-10_3-2021_10',
          subPackage: false,
          version: '10.3-2021.10',
          label: '',
          description: '',
          selected: false,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        },
        updated: {
          id: 'gcc-arm-none-eabi',
          compositeId: 'iar-10_3-2022_10',
          subPackage: false,
          version: '10.3-2022.10',
          label: '',
          description: '',
          selected: false,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        }
      }
    ];
    const wrapper = mount(UpdatePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: { package: { updatePkgs } }
          })
        ]
      }
    });

    await wrapper.vm.$nextTick();
    expect(wrapper.vm.packageStore.updatePkgs.length).toBe(2);
    expect(wrapper.vm.selectedForUpdate.length).toBe(1);
    expect(wrapper.vm.selectedForUpdate[0]).toStrictEqual(
      updatePkgs[0].original
    );
    wrapper.vm.packageStore.blockedPkgs = {
      'gcc-arm-none-eabi': 'someoperationid'
    };
    expect(wrapper.vm.selectedForUpdate.length).toBe(0);
    wrapper.unmount();
  });
});
