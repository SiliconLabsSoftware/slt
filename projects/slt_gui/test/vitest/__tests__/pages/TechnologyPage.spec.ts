/*******************************************************************************
 * @file
 * @brief Check bulk selection and checkbox state on the technology step.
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
import { createTestingPinia } from '@pinia/testing';
import { describe, expect, it, vi } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import TechnologyPage from '/src/pages/wizard/TechnologyPage.vue';
import { Technology, Pkg } from 'src/models/models';
import { usePackageStore } from 'src/stores/package';

installQuasarPlugin();

describe('TechnologyPage', () => {
  it('test TechnologyPage selectAll', () => {
    const technologyInstallPkgsMap: { [key: string]: Pkg } = {
      id: {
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
      id2: {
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
    };

    const technologies: Technology[] = [
      {
        id: 'id',
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 2,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: false,
        required: false,
      },
      {
        id: 'id2',
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 2,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: true,
        required: false,
      },
    ];

    const wrapper = mount(TechnologyPage, {
      propsData: {
        loading: false,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                technologies,
                technologyInstallPkgsMap,
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.allSelected).toBe(true);
    expect(wrapper.vm.technologies[0].currentCount).toBe(2);
    expect(wrapper.vm.technologies[1].currentCount).toBe(2);
    expect(wrapper.vm.technologyInstallPkgs[0].selected).toBe(true);
    expect(wrapper.vm.technologyInstallPkgs[1].selected).toBe(true);
    wrapper.vm.allSelected = false;
    expect(wrapper.vm.allSelected).toBe(false);
    expect(wrapper.vm.technologies[0].currentCount).toBe(0);
    expect(wrapper.vm.technologies[1].currentCount).toBe(0);
    expect(wrapper.vm.technologyInstallPkgs[0].selected).toBe(false);
    expect(wrapper.vm.technologyInstallPkgs[1].selected).toBe(false);
    wrapper.vm.allSelected = true;
    expect(wrapper.vm.technologies[0].currentCount).toBe(2);
    expect(wrapper.vm.technologies[1].currentCount).toBe(2);
    expect(wrapper.vm.technologyInstallPkgs[0].selected).toBe(true);
    expect(wrapper.vm.technologyInstallPkgs[1].selected).toBe(true);
  });
  it('test TechnologyPage checkAll', () => {
    const wrapper = mount(TechnologyPage, {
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

    const packageStore = usePackageStore();
    wrapper.vm.updateTechnologyCountByPkgByTechnology('id', true);
    expect(
      packageStore.updateTechnologyCountByPkgByTechnology
    ).toHaveBeenCalledWith('id', true);
  });
});
