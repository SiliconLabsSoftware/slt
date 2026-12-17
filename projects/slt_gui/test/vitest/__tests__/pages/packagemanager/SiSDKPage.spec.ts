/*******************************************************************************
 * @file
 * @brief Check update and uninstall actions on the SDK detail page.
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

import { mount, shallowMount } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import SiSDKPage from '/src/pages/packagemanager/SiSDKPage.vue';
import { createTestingPinia } from '@pinia/testing';

installQuasarPlugin();

describe('SiSDKPage', () => {
  it('mount SiSDKPage default props', () => {
    const wrapper = shallowMount(SiSDKPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });

  it('PackagePage postUpdate', () => {
    const wrapper = shallowMount(SiSDKPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    const pkgs = [
      {
        compositeId: 'updateable-22_01',
        dependencies: undefined,
        description: '',
        icon: '',
        id: 'updateable',
        installations: undefined,
        installed: false,
        installerType: 'conan',
        label: '',
        packageType: 'software',
        selected: false,
        subPackage: false,
        update: {
          compositeId: 'updateable-22_04',
          dependencies: [],
          description: '',
          icon: '',
          id: 'updateable',
          installations: [],
          installed: false,
          installerType: 'conan',
          label: '',
          packageType: 'tools',
          selected: false,
          subPackage: false,
          version: '22.04',
        },
        version: '22.01',
      },
      {
        compositeId: 'unupdateable-22_01',
        dependencies: undefined,
        description: '',
        icon: '',
        id: 'unupdateable',
        installations: undefined,
        installed: false,
        installerType: 'conan',
        label: '',
        packageType: 'software',
        selected: false,
        subPackage: false,
        version: '22.01',
      },
    ];

    wrapper.vm.postUpdate(pkgs);
    expect(wrapper.vm.packageStore.postUpdate).toHaveBeenCalledWith([pkgs[0]]);
    wrapper.unmount();
  });

  it('SiSDKPage postUninstall', () => {
    const wrapper = shallowMount(SiSDKPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    wrapper.vm.postUninstall();
    expect(wrapper.vm.packageStore.postUninstall).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });
});
