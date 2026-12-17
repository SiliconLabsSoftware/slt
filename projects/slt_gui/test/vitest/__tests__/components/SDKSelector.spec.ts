/*******************************************************************************
 * @file
 * @brief Verify SDK retrieval and the list of versions selected for installation.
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
import { QCheckbox, QMenu } from 'quasar';
import SDKSelector from '/src/components/SDKSelector.vue';
import RestrictedPackageActions from '/src/components/RestrictedPackageActions.vue';
import { createTestingPinia } from '@pinia/testing';

installQuasarPlugin();

describe('SDKSelector', () => {
  it('mount SDKSelector default props', () => {
    const wrapper = mount(SDKSelector, {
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
  it('mount SDKSelector getSiSDKs', async () => {
    const siSDKs = [
      {
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1',
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            id: 'wiseconnect',
            version: '3.4.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1',
            },
            installerType: 'conan',
            installations: null,
            installed: true,
            dependencies: null,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            subPackage: false,
            userAdded: false,
          },
        ],
      },
    ];
    const wrapper = mount(SDKSelector, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {
              package: {
                siSDKs,
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.model).toBeNull();

    wrapper.vm.packageStore.getListSiSDK = vi
      .fn()
      .mockReturnValue(Promise.resolve());
    wrapper.vm.getSiSDKs();
    await wrapper.vm.$nextTick();
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.packageStore.getListSiSDK).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.model).toEqual(siSDKs[0]);
    expect(wrapper.vm.loadingSiSDKs).toBe(false);
    wrapper.unmount();
  });
  it('mount SDKSelector toInstall', async () => {
    const siSDKs = [
      {
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1',
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            id: 'wiseconnect',
            version: '3.4.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1',
            },
            installerType: 'conan',
            installations: null,
            installed: true,
            dependencies: null,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            subPackage: false,
            userAdded: false,
          },
          {
            compositeId: 'aiml-3_4_1',
            id: 'aiml',
            version: '3.4.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1',
            },
            installerType: 'conan',
            installations: null,
            installed: false,
            dependencies: null,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: true,
            subPackage: false,
            userAdded: false,
          },
          {
            compositeId: 'ble-3_4_1',
            id: 'ble',
            version: '3.4.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1',
            },
            installerType: 'conan',
            installations: null,
            installed: false,
            dependencies: null,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            subPackage: false,
            userAdded: false,
          },
        ],
      },
    ];
    const wrapper = mount(SDKSelector, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {
              package: {
                siSDKs,
              },
            },
          }),
        ],
      },
    });
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.toInstall.length).toEqual(1);
    expect(wrapper.vm.siSDKs[0].extensions[1]).toEqual(wrapper.vm.toInstall[0]);
    wrapper.unmount();
  });

  it('renders restricted SDK extension indicators in Add new SDK', async () => {
    const siSDKs = [
      {
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1',
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            id: 'wiseconnect',
            version: '3.4.1',
            label: 'Wiseconnect',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: { sdkLtsTag: '2024.12.1' },
            installerType: 'conan',
            installations: null,
            installed: false,
            dependencies: null,
            path: '',
            selected: true,
            subPackage: false,
            userAdded: false,
          },
          {
            compositeId: 'secret-stack-1_0_0',
            id: 'secret-stack',
            version: '1.0.0',
            label: 'Secret Stack',
            description: 'Restricted extension',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: { sdkLtsTag: '2024.12.1' },
            installerType: 'conan',
            installations: null,
            installed: false,
            dependencies: null,
            path: '',
            // `selected: true` on purpose: the checkbox must still render
            // unchecked when the extension is advertised-restricted.
            selected: true,
            subPackage: false,
            userAdded: false,
            restrictedType: 'advertised-restricted',
            contactUrl: 'https://example.com/sales',
            restrictedAction: 'contact-sales',
          },
          {
            compositeId: 'entitled-stack-1_0_0',
            id: 'entitled-stack',
            version: '1.0.0',
            label: 'Entitled Stack',
            description: 'Entitled restricted extension',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: { sdkLtsTag: '2024.12.1' },
            installerType: 'conan',
            installations: null,
            installed: false,
            dependencies: null,
            path: '',
            selected: false,
            subPackage: false,
            userAdded: false,
            restrictedType: 'hidden-restricted',
          },
        ],
      },
    ];
    const wrapper = mount(SDKSelector, {
      attachTo: document.body,
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {
              package: { siSDKs },
            },
          }),
        ],
      },
    });

    // Allow onMounted -> getSSDKs() to populate `model`.
    await wrapper.vm.$nextTick();
    await wrapper.vm.$nextTick();

    // q-menu content is teleported and only rendered when open. Open it so
    // the extension tiles get mounted.
    const menu = wrapper.findComponent(QMenu);
    menu.vm.show();
    await wrapper.vm.$nextTick();
    await wrapper.vm.$nextTick();

    const checkboxes = wrapper.findAllComponents(QCheckbox);
    expect(checkboxes.length).toBe(3);
    // Non-restricted extension: checkbox enabled, reflects `selected`.
    expect(checkboxes[0].props('disable')).toBe(false);
    expect(checkboxes[0].props('modelValue')).toBe(true);
    // Advertised-restricted extension: checkbox disabled and forced unchecked.
    expect(checkboxes[1].props('disable')).toBe(true);
    expect(checkboxes[1].props('modelValue')).toBe(false);
    // Hidden-restricted extension is selectable and shows the restricted icon.
    expect(checkboxes[2].props('disable')).toBe(false);
    expect(checkboxes[2].props('modelValue')).toBe(false);

    const actions = wrapper.findAllComponents(RestrictedPackageActions);
    expect(actions.length).toBe(1);
    expect(actions[0].props('pkg').id).toBe('secret-stack');

    const locks = document.body.querySelectorAll('.package-tile-lock');
    expect(locks.length).toBe(1);

    wrapper.unmount();
  });

  it('SDKSelector postInstall', () => {
    const wrapper = mount(SDKSelector, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {},
          }),
        ],
      },
    });
    wrapper.vm.packageStore.postInstall = vi.fn();
    wrapper.vm.postInstall();
    expect(wrapper.vm.packageStore.postInstall).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });
});
