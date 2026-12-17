/*******************************************************************************
 * @file
 * @brief Verify filtering and selection behavior for the advanced package list.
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
import AdvancedInstallationPage from '/src/pages/wizard/AdvancedInstallationPage.vue';
import { Pkg } from 'src/models/models';
import { usePackageStore } from 'src/stores/package';

installQuasarPlugin({ plugins: { LocalStorage } });

describe('AdvancedInstallationPage', () => {
  it('test AdvancedInstallationPage defaults', () => {
    const wrapper = mount(AdvancedInstallationPage, {
      propsData: {
        loading: false,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            stubActions: false,
            initialState: {
              package: {
                advancedInstallPkgs: [],
                flow: 'advanced',
              },
            },
          }),
        ],
      },
    });
    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual([]);
    expect(wrapper.vm.pkgsCategorised).toStrictEqual({});
  });
  it('test AdvancedInstallationPage non defauts', async () => {
    const packageList: Pkg[] = [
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
        hidden: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
    ];

    const wrapper = mount(AdvancedInstallationPage, {
      propsData: {
        loading: false,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            stubActions: false,
            initialState: {
              package: {
                advancedInstallPkgs: packageList,
                flow: 'advanced',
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
          selected: false,
          icon: '',
          packageType: 'software',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false,
        hidden: false,
        },
      ],
      tools: [
        {
          id: 'gcc-arm-none-eabi',
          compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
        },
      ],
    };

    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual(packageList);
    expect(wrapper.vm.pkgsCategorised).toStrictEqual(output);
  });
  it('test AdvancedInstallationPage pkgsFiltered', () => {
    const packageList: Pkg[] = [
      {
        id: '7-zip',
        compositeId: '7-zip-22_01',
        subPackage: false,
        version: '22.01',
        label: '7-label',
        description: 'some tool description',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
    ];

    const wrapper = mount(AdvancedInstallationPage, {
      propsData: {
        loading: false,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                advancedInstallPkgs: packageList,
                flow: 'advanced',
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.pkgsFiltered.length).toBe(2);
    wrapper.vm.searchFilter = '7-zip';
    expect(wrapper.vm.pkgsFiltered.length).toBe(1);
    wrapper.vm.searchFilter = '7-label';
    expect(wrapper.vm.pkgsFiltered.length).toBe(1);
    wrapper.vm.searchFilter = 'tool description';
    expect(wrapper.vm.pkgsFiltered.length).toBe(1);
    wrapper.vm.searchFilter = '';
    expect(wrapper.vm.pkgsFiltered.length).toBe(2);

    wrapper.vm.installedModel = true;
    packageList[0].installed = true;

    expect(wrapper.vm.pkgsFiltered.length).toBe(2);

    wrapper.vm.installedModel = false;
    expect(wrapper.vm.pkgsFiltered.length).toBe(1);
  });
  it('test AdvancedInstallationPage countRequired', () => {
    const wrapper = mount(AdvancedInstallationPage, {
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
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
        required: true,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
    ];

    expect(wrapper.vm.countRequired(packageList)).toBe(1);
    packageList[0].required = false;
    expect(wrapper.vm.countRequired(packageList)).toBe(0);
  });
  it('test AdvancedInstallationPage countSelected', () => {
    const wrapper = mount(AdvancedInstallationPage, {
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
        hidden: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
    ];

    expect(wrapper.vm.countSelected(packageList)).toBe(1);
    packageList[0].selected = false;
    expect(wrapper.vm.countSelected(packageList)).toBe(0);
  });
  it('test AdvancedInstallationPage setAllSelected', () => {
    const wrapper = mount(AdvancedInstallationPage, {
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

    const packageList: Pkg[] = [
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
        installations: ['some install path'],
        dependencies: [
          {
            id: '7-zip dependency',
            compositeId: '7-zip-22_01',
            subPackage: false,
            version: '22.01',
            label: '',
            description: '',
            selected: false,
            icon: '',
            packageType: 'software',
            installerType: 'conan',
            installations: ['some install path'],
            dependencies: undefined,
            installed: true,
        hidden: false,
          },
        ],
        installed: true,
        hidden: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
      {
        id: 'v6',
        compositeId: 'v6-10_3_2021_10',
        subPackage: false,
        version: '10.3-2021.10',
        label: '',
        description: '',
        selected: true,
        icon: '',
        packageType: 'tools',
        required: true,
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
      },
    ];
    const packageStore = usePackageStore();
    wrapper.vm.setAllSelected(true, packageList);
    expect(packageList[0].selected).toBe(true);
    expect(packageList[1].selected).toBe(true);
    expect(packageList[2].selected).toBe(true);
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledWith(
      packageList[0],
      true
    );
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledWith(
      packageList[1],
      true
    );
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledTimes(2);
    wrapper.vm.setAllSelected(false, packageList);
    expect(packageList[0].selected).toBe(false);
    expect(packageList[1].selected).toBe(false);
    //don't set required package to false
    expect(packageList[2].selected).toBe(true);
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledWith(
      packageList[0],
      false
    );
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledWith(
      packageList[1],
      false
    );
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledTimes(4);
  });
  it('test AdvancedInstallationPage select all only selects filtered packages', async () => {
    const packageList: Pkg[] = [
      {
        id: '7-zip',
        compositeId: '7-zip-22_01',
        subPackage: false,
        version: '22.01',
        label: '7-label',
        description: 'some tool description',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
    ];

    const wrapper = mount(AdvancedInstallationPage, {
      propsData: {
        loading: false,
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            stubActions: false,
            initialState: {
              package: {
                advancedInstallPkgs: packageList,
                flow: 'advanced',
              },
            },
          }),
        ],
      },
    });

    wrapper.vm.searchFilter = '7-zip';
    await wrapper.vm.$nextTick();
    await wrapper.get('#wizardInstallSelectAllPkgs').trigger('click');

    expect(packageList[0].selected).toBe(true);
    expect(packageList[1].selected).toBe(false);
  });

  it('selectablePkgs excludes advertised-restricted packages', () => {
    const wrapper = mount(AdvancedInstallationPage, {
      propsData: { loading: false },
      global: {
        plugins: [
          createTestingPinia({ createSpy: vi.fn, initialState: {} }),
        ],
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
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
      },
      {
        id: 'secret-stack',
        compositeId: 'secret-stack-1_0_0',
        subPackage: false,
        version: '1.0.0',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'sdk',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
        restrictedType: 'advertised-restricted',
      },
    ];

    expect(wrapper.vm.isSelectable(packageList[0])).toBe(true);
    expect(wrapper.vm.isSelectable(packageList[1])).toBe(false);

    const selectable = wrapper.vm.selectablePkgs(packageList);
    expect(selectable.length).toBe(1);
    expect(selectable[0].id).toBe('7-zip');
  });

  it('setAllSelected skips advertised-restricted packages', () => {
    const wrapper = mount(AdvancedInstallationPage, {
      propsData: { loading: false },
      global: {
        plugins: [
          createTestingPinia({ createSpy: vi.fn, initialState: {} }),
        ],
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
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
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
        hidden: false,
      },
      {
        id: 'secret-stack',
        compositeId: 'secret-stack-1_0_0',
        subPackage: false,
        version: '1.0.0',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'sdk',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
        restrictedType: 'advertised-restricted',
      },
    ];

    const packageStore = usePackageStore();
    wrapper.vm.setAllSelected(true, packageList);

    expect(packageList[0].selected).toBe(true);
    expect(packageList[1].selected).toBe(true);
    // Advertised-restricted row is left alone by select-all.
    expect(packageList[2].selected).toBe(false);

    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledWith(
      packageList[0],
      true
    );
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledWith(
      packageList[1],
      true
    );
    expect(packageStore.updateTechnologyCountByPkg).not.toHaveBeenCalledWith(
      packageList[2],
      true
    );
    expect(packageStore.updateTechnologyCountByPkg).toHaveBeenCalledTimes(2);
  });

  it('select-all and count use selectable denominator (excludes advertised-restricted)', async () => {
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
        hidden: false,
      },
      {
        id: 'secret-stack',
        compositeId: 'secret-stack-1_0_0',
        subPackage: false,
        version: '1.0.0',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'sdk',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        hidden: false,
        restrictedType: 'advertised-restricted',
      },
    ];

    const wrapper = mount(AdvancedInstallationPage, {
      propsData: { loading: false },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            stubActions: false,
            initialState: {
              package: {
                advancedInstallPkgs: packageList,
                flow: 'advanced',
              },
            },
          }),
        ],
      },
    });

    await wrapper.vm.$nextTick();

    // "1 of 1 packages selected for install" because denominator excludes the
    // advertised-restricted row.
    const status = wrapper.get('#selectedPackagesCount');
    expect(status.text()).toContain('1 of 1');

    // countSelected / selectablePkgs back the Select-All model binding. Both
    // should report 1, which is what flips Select-All to checked even though a
    // (non-selectable) advertised-restricted row remains unchecked.
    expect(wrapper.vm.countSelected(packageList)).toBe(1);
    expect(wrapper.vm.selectablePkgs(packageList).length).toBe(1);
  });

  it('test AdvancedInstallationPage localstorage called', async () => {
    const wrapper = mount(AdvancedInstallationPage, {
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

    wrapper.vm.$q.localStorage.set = vi.fn();
    const toggle = wrapper.get('#installed-toggle');
    expect(wrapper.vm.installedModel).toBe(false);
    await toggle.trigger('click');
    expect(wrapper.vm.installedModel).toBe(true);
    expect(wrapper.vm.$q.localStorage.set).toHaveBeenCalledWith(
      wrapper.vm.installedModelPref,
      true
    );
  });
});
