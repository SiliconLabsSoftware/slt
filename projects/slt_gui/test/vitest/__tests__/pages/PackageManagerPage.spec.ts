/*******************************************************************************
 * @file
 * @brief Verify the package browser's refresh banner, errors, and retry action.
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
import { LocalStorage } from 'quasar';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import PackageManagerPage from '/src/pages/PackageManagerPage.vue';
import { createTestingPinia } from '@pinia/testing';
import { usePackageStore } from 'src/stores/package';
import { stubBrowserStorage } from '../../helpers/browser-storage';

stubBrowserStorage();

installQuasarPlugin({ plugins: { LocalStorage } });

const routerPush = vi.fn();
vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      meta: {
        title: 'title',
        rightButton: {
          label: 'label',
          page: 'page',
          visible: true,
        },
        leftButton: {
          label: 'label',
          page: 'page',
          visible: true,
        },
      },
    }),
    useRouter: () => ({
      push: routerPush,
      isReady: vi.fn(),
      currentRoute: {
        value: {
          query: {
            package: 'studio',
          },
        },
      },
    }),
  };
});

describe('PackageManagerPage', () => {
  it('shows the configuration refresh banner and spinner only while refreshing', async () => {
    const pinia = createTestingPinia({
      createSpy: () => vi.fn().mockResolvedValue(undefined),
    });
    const wrapper = mount(PackageManagerPage, {
      global: { plugins: [pinia], stubs: { RouterView: true } },
    });
    const packages = usePackageStore(pinia);
    try {
      expect(wrapper.find('output').exists()).toBe(false);
      packages.installationRefreshing = true;
      await wrapper.vm.$nextTick();
      const banner = wrapper.get('output');
      expect(banner.text()).toContain(
        'Configuration has been changed from the command line, refreshing...'
      );
      expect(banner.attributes('role')).toBeUndefined();
      expect(banner.find('.q-spinner').exists()).toBe(true);

      packages.installationRefreshing = false;
      await wrapper.vm.$nextTick();
      expect(wrapper.find('output').exists()).toBe(false);
    } finally {
      wrapper.unmount();
    }
  });

  it('replaces the refresh banner with the existing error and Retry action on failure', async () => {
    const pinia = createTestingPinia({
      createSpy: () => vi.fn().mockResolvedValue(undefined),
      initialState: { package: { installationRefreshing: true } },
    });
    const wrapper = mount(PackageManagerPage, {
      global: { plugins: [pinia], stubs: { RouterView: true } },
    });
    const packages = usePackageStore(pinia);
    try {
      expect(wrapper.find('output').exists()).toBe(true);
      packages.installationRefreshError = 'Could not refresh packages.';
      packages.installationRefreshing = false;
      await wrapper.vm.$nextTick();
      expect(wrapper.find('output').exists()).toBe(false);
      const error = wrapper.get('[role="alert"]');
      expect(error.text()).toContain('Could not refresh packages.');
      const retry = error.get('button');
      expect(retry.text()).toBe('Retry');
      await retry.trigger('click');
      expect(packages.refreshInstalledPackages).toHaveBeenCalledOnce();
    } finally {
      wrapper.unmount();
    }
  });

  it('mount PackageManagerPage sanity check', () => {
    const wrapper = mount(PackageManagerPage, {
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

  it('PackageManagerPage storeResize', () => {
    const wrapper = mount(PackageManagerPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {},
          }),
        ],
      },
    });

    wrapper.vm.$q.localStorage.set = vi.fn();
    wrapper.vm.storeResize(true);
    expect(wrapper.vm.$q.localStorage.set).toHaveBeenCalledWith(
      'pm-split-page',
      true
    );

    wrapper.unmount();
  });

  it('PackageManagerPage openPackage', () => {
    const wrapper = mount(PackageManagerPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),

            initialState: {},
          }),
        ],
      },
    });

    wrapper.vm.openPackage('studio', 'package', 'v6');
    expect(routerPush).toHaveBeenCalledWith({
      name: 'package',
      params: { pkgtype: 'studio', pkgid: 'v6' },
    });

    wrapper.unmount();
  });

  it('PackageManagerPage closePage', () => {
    const wrapper = mount(PackageManagerPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
            initialState: {},
          }),
        ],
      },
    });

    wrapper.vm.closePage('studio', 'v6');
    expect(routerPush).toHaveBeenCalledWith({ name: 'update' });

    wrapper.unmount();
  });

  it('PackageManagerPage expandAll collapseAll updateFilter', () => {
    const wrapper = mount(PackageManagerPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => () => Promise.resolve()),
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
                  },
                ],
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.pkgsFiltered).toStrictEqual({
      sdk: {},
      software: {
        '7-zip': {
          hasUpdate: false,
          label: '7-zip',
          pkgs: [
            {
              compositeId: '7-zip-22_01',
              dependencies: undefined,
              description: '',
              icon: '',
              id: '7-zip',
              installations: undefined,
              installed: false,
              installerType: 'conan',
              label: '',
              packageType: 'software',
              selected: false,
              subPackage: false,
              update: undefined,
              version: '22.01',
            },
          ],
          type: 'package',
        },
      },
      tools: {
        'gcc-arm-none-eabi': {
          hasUpdate: false,
          label: 'gcc-arm-none-eabi',
          pkgs: [
            {
              compositeId: 'gcc-arm-none-eabi-10_3_2021_10',
              dependencies: undefined,
              description: '',
              icon: '',
              id: 'gcc-arm-none-eabi',
              installations: undefined,
              installed: false,
              installerType: 'conan',
              label: '',
              packageType: 'tools',
              selected: false,
              subPackage: false,
              update: undefined,
              version: '10.3-2021.10',
            },
          ],
          type: 'package',
        },
      },
    });
    wrapper.vm.items[0].setExpanded = vi.fn();
    wrapper.vm.items[1].setExpanded = vi.fn();
    wrapper.vm.collapseAll();
    expect(wrapper.vm.items[0].setExpanded).toHaveBeenCalledWith(false);
    expect(wrapper.vm.items[1].setExpanded).toHaveBeenCalledWith(false);
    wrapper.vm.expandAll();
    expect(wrapper.vm.items[0].setExpanded).toHaveBeenCalledWith(true);
    expect(wrapper.vm.items[1].setExpanded).toHaveBeenCalledWith(true);
    wrapper.vm.updateFilter('7-zip');
    expect(Object.keys(wrapper.vm.pkgsFiltered).length).toBe(1);

    wrapper.unmount();
  });
});
