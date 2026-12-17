/*******************************************************************************
 * @file
 * @brief Check review categories and selected package counts.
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
import ReviewInstallationPage from '/src/pages/wizard/ReviewInstallationPage.vue';
import { Pkg } from 'src/models/models';

installQuasarPlugin({ plugins: { LocalStorage } });

describe('ReviewInstallationPage', () => {
  it('test ReviewInstallationPage defaults', () => {
    const wrapper = mount(ReviewInstallationPage, {
      propsData: {
        loading: false,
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
    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual([]);
    expect(wrapper.vm.pkgCategories).toStrictEqual({});
  });
  it('test ReviewInstallationPage non defaults', () => {
    const packageList: Pkg[] = [
      {
        id: '7-zip',
        compositeId: '7-zip-22_01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: true,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
      },
      {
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
        installed: false,
      },
    ];

    const wrapper = mount(ReviewInstallationPage, {
      propsData: {
        packageList,
        loading: false,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                flow: 'advanced',
                advancedInstallPkgs: packageList,
              },
            },
          }),
        ],
      },
    });

    const output = {
      software: [
        {
          id: '7-zip',
          compositeId: '7-zip-22_01',
          subPackage: false,
          version: '22.01',
          label: '',
          description: '',
          selected: true,
          icon: '',
          packageType: 'software',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false,
        },
      ],
      tools: [
        {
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
          installed: false,
        },
      ],
    };

    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual(packageList);
    expect(wrapper.vm.pkgCategories).toStrictEqual(output);
  });

  it('test ReviewInstallationPage countSelected', () => {
    const wrapper = mount(ReviewInstallationPage, {
      propsData: {
        loading: false,
      },
    });
    const packageList: Pkg[] = [
      {
        id: '7-zip',
        compositeId: '7-zip-22_01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: true,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: '7-zip-22_01',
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
        installed: false,
      },
    ];

    expect(wrapper.vm.countSelected(packageList)).toBe(1);
    packageList[0].selected = false;
    expect(wrapper.vm.countSelected(packageList)).toBe(0);
  });
});
