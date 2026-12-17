/*******************************************************************************
 * @file
 * @brief Exercise package detail actions including updates and uninstall confirmation.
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

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import PackagePage from '/src/pages/packagemanager/PackagePage.vue';
import { createTestingPinia } from '@pinia/testing';
import { Notify } from 'quasar';
import {
  mdiCheck,
  mdiContentCopy,
} from '@quasar/extras/mdi-v5';

const { copyToClipboardMock } = vi.hoisted(() => ({
  copyToClipboardMock: vi.fn(),
}));

vi.mock('quasar', async () => {
  const actual = await vi.importActual<typeof import('quasar')>('quasar');
  return {
    ...actual,
    copyToClipboard: copyToClipboardMock,
  };
});

let routeParams = {
  pkgtype: 'software',
  pkgid: '7-zip',
};

vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      params: routeParams,
    }),
  };
});

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    d: (key: string) => key,
  }),
}));

installQuasarPlugin({ plugins: { Notify } });

describe('PackagePage', () => {
  beforeEach(() => {
    routeParams = {
      pkgtype: 'software',
      pkgid: '7-zip',
    };
    copyToClipboardMock.mockReset();
  });

  it('mount PackagePage default props', () => {
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });

  it('PackagePage postUpdate', () => {
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    wrapper.vm.postUpdate();
    expect(wrapper.vm.packageStore.postUpdate).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it('PackagePage showAlertDialog', () => {
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    wrapper.vm.postUninstall(null);
    expect(wrapper.vm.packageStore.postUninstall).toHaveBeenCalledTimes(0);
    wrapper.vm.showAlert = true;
    const pkg = {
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
    };
    wrapper.vm.postUninstall(pkg);
    expect(wrapper.vm.packageStore.postUninstall).toHaveBeenCalledTimes(1);
    expect(wrapper.emitted().close[0]).toBeTruthy();
    expect(wrapper.emitted().close[1]).toBeFalsy();
    expect(wrapper.vm.showAlert).toBe(false);
    wrapper.vm.showAlert = true;
    wrapper.vm.packageStore.locatePkgs = [pkg];
    wrapper.vm.postUninstall(pkg);
    expect(wrapper.vm.packageStore.postUninstall).toHaveBeenCalledTimes(2);
    expect(wrapper.emitted().close[0]).toBeTruthy();
    expect(wrapper.emitted().close[1]).toBeTruthy();
    expect(wrapper.vm.showAlert).toBe(false);
    wrapper.unmount();
  });

  it('PackagePage postUninstall', () => {
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    const pkg = {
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
    };
    expect(wrapper.vm.curPkg).toBe(null);
    expect(wrapper.vm.showAlert).toBe(false);
    wrapper.vm.showAlertDialog(pkg);
    expect(wrapper.vm.curPkg).toStrictEqual(pkg);
    expect(wrapper.vm.showAlert).toBe(true);
  });

  it('PackageManagerPage pkgDomain', async () => {
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: () => vi.fn(() => Promise.resolve()),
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
                    id: '7-zip',
                    compositeId: '7-zip-22_04',
                    subPackage: false,
                    version: '22.04',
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
    await wrapper.vm.$nextTick();
    await wrapper.vm.$nextTick();
    await wrapper.vm.$nextTick();
    //  expect(wrapper.vm.packageStore.locatePkgsCategorised).toStrictEqual({});
    expect(wrapper.vm.pkgDomain).toStrictEqual({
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
        {
          compositeId: '7-zip-22_04',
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
          version: '22.04',
        },
      ],
      type: 'package',
    });

    wrapper.unmount();
  });

  it('shows Launch for any packageType with launch metadata', async () => {
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: () => vi.fn(() => Promise.resolve()),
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
                    launchItems: [
                      {
                        launchId: '7-zip-ui',
                        packageId: '7-zip',
                        packageVersion: '22.01',
                        packagePath: '/7-zip',
                      },
                    ],
                  },
                ],
              },
            },
          }),
        ],
      },
    });

    await wrapper.vm.$nextTick();
    expect(wrapper.text()).toContain('Launch');
    wrapper.unmount();
  });

  it('shows and copies the first launch item install path', async () => {
    copyToClipboardMock.mockResolvedValue(undefined);
    routeParams = {
      pkgtype: 'software',
      pkgid: 'studio',
    };

    // Set up a launchable package with two paths to verify the first path wins.
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: () => vi.fn(() => Promise.resolve()),
            initialState: {
              package: {
                locatePkgs: [
                  {
                    id: 'studio',
                    compositeId: 'studio-1_0_0',
                    subPackage: false,
                    version: '1.0.0',
                    label: 'Studio',
                    description: 'Studio application',
                    selected: false,
                    icon: '',
                    packageType: 'software',
                    installerType: 'conan',
                    installed: true,
                    launchItems: [
                      {
                        launchId: 'studio-main',
                        packageId: 'studio',
                        packageVersion: '1.0.0',
                        packagePath: 'C:\\apps\\studio',
                      },
                      {
                        launchId: 'studio-configurator',
                        packageId: 'studio',
                        packageVersion: '1.0.0',
                        packagePath: 'C:\\apps\\configurator',
                      },
                    ],
                  },
                ],
              },
            },
          }),
        ],
        stubs: {
          QTooltip: {
            name: 'QTooltip',
            template: '<span class="tooltip-stub"><slot /></span>',
          },
        },
      },
    });
    const notifySpy = vi.spyOn(wrapper.vm.$q, 'notify');
    await wrapper.vm.$nextTick();

    // Verify the horizontal row and read-only path field.
    const packageCard = wrapper.find('.pm-card');
    const cardContent = wrapper.find('.pm-card-content');
    const installPathRow = wrapper.find('.install-path-row');
    const installPathField = wrapper.findComponent({ name: 'QInput' });
    expect(installPathRow.exists()).toBe(true);
    expect(installPathRow.element.parentElement).toBe(packageCard.element);
    expect(installPathRow.element.previousElementSibling).toBe(
      cardContent.element
    );
    expect(packageCard.element.lastElementChild).toBe(installPathRow.element);
    expect(installPathRow.element.children).toHaveLength(2);
    expect(wrapper.find('.install-path-label').text()).toBe('Install Path:');
    expect(installPathField.props('modelValue')).toBe('C:\\apps\\studio');
    expect(installPathField.props('readonly')).toBe(true);
    expect(installPathField.find('input').attributes('title')).toBe(
      'C:\\apps\\studio'
    );

    // Verify the icon-only action is embedded inside the path field.
    const copyButton = installPathField.findComponent({ name: 'QBtn' });
    expect(installPathField.element.contains(copyButton.element)).toBe(true);
    expect(copyButton.props('label')).toBeUndefined();
    expect(copyButton.props('icon')).toBe(mdiContentCopy);
    expect(copyButton.attributes('aria-label')).toBe('Copy install path');
    expect(copyButton.find('.tooltip-stub').text()).toBe('Copy path');

    // Copy the path and verify the transient inline-only success state.
    vi.useFakeTimers();
    await copyButton.trigger('click');
    await flushPromises();
    expect(copyToClipboardMock).toHaveBeenLastCalledWith('C:\\apps\\studio');
    expect(copyButton.props('icon')).toBe(mdiCheck);
    expect(copyButton.attributes('aria-label')).toBe('Install path copied');
    expect(copyButton.find('.tooltip-stub').text()).toBe('Copied');
    expect(notifySpy).not.toHaveBeenCalled();

    // Restore the copy affordance after the 1.6 second delay.
    vi.advanceTimersByTime(1600);
    await wrapper.vm.$nextTick();
    expect(copyButton.props('icon')).toBe(mdiContentCopy);
    expect(copyButton.attributes('aria-label')).toBe('Copy install path');
    expect(copyButton.find('.tooltip-stub').text()).toBe('Copy path');

    // Reject a later copy and verify failure feedback without a check icon.
    copyToClipboardMock.mockRejectedValueOnce(new Error('clipboard unavailable'));
    await copyButton.trigger('click');
    await flushPromises();
    expect(copyButton.props('icon')).toBe(mdiContentCopy);
    expect(notifySpy).toHaveBeenLastCalledWith(
      expect.objectContaining({
        type: 'negative',
        message: 'Failed to Copy to Clipboard',
      })
    );

    // Hide the row whenever the package operation disables Launch.
    wrapper.vm.packageStore.blockedPkgs.studio = 'operation-id';
    await wrapper.vm.$nextTick();
    expect(wrapper.find('.install-path-row').exists()).toBe(false);

    notifySpy.mockRestore();
    wrapper.unmount();
    vi.useRealTimers();
  });

  it('does not show Launch for tools without launch metadata', async () => {
    routeParams = {
      pkgtype: 'tools',
      pkgid: 'commander',
    };
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: () => vi.fn(() => Promise.resolve()),
            initialState: {
              package: {
                locatePkgs: [
                  {
                    id: 'commander',
                    compositeId: 'commander-1_0_0',
                    subPackage: false,
                    version: '1.0.0',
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

    await wrapper.vm.$nextTick();
    expect(wrapper.text()).not.toContain('Launch');
    expect(wrapper.find('.install-path-row').exists()).toBe(false);
    wrapper.unmount();
  });

  it('shows one Launch dropdown for multiple launch items on the same package', async () => {
    routeParams = {
      pkgtype: 'tools',
      pkgid: 'studio',
    };
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: () => vi.fn(() => Promise.resolve()),
            initialState: {
              package: {
                locatePkgs: [
                  {
                    id: 'studio',
                    compositeId: 'studio-1_0_0',
                    subPackage: false,
                    version: '1.0.0',
                    label: 'Studio',
                    description: '',
                    selected: false,
                    icon: '',
                    packageType: 'tools',
                    installerType: 'conan',
                    installations: undefined,
                    dependencies: undefined,
                    installed: false,
                    launchItems: [
                      {
                        launchId: 'studio-main',
                        packageId: 'studio',
                        packageVersion: '1.0.0',
                        packagePath: '/studio',
                        label: 'Studio',
                      },
                      {
                        launchId: 'studio-configurator',
                        packageId: 'studio',
                        packageVersion: '1.0.0',
                        packagePath: '/studio',
                        label: 'Configurator',
                      },
                    ],
                  },
                ],
              },
            },
          }),
        ],
      },
    });

    await wrapper.vm.$nextTick();

    const launchDropdown = wrapper.findComponent({ name: 'QBtnDropdown' });
    expect(launchDropdown.exists()).toBe(true);
    expect(launchDropdown.props('label')).toBe('Launch');
    expect(wrapper.text().match(/Launch/g)).toHaveLength(1);
    expect(
      wrapper.vm
        .getLaunchItems(wrapper.vm.pkgDomain.pkgs[0])
        .map((launchItem: { label?: string }) => launchItem.label)
    ).toStrictEqual(['Studio', 'Configurator']);
    wrapper.unmount();
  });

  it('shows Launch for each matching tool version and posts exact version', async () => {
    routeParams = {
      pkgtype: 'tools',
      pkgid: 'commander',
    };
    const wrapper = mount(PackagePage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: () => vi.fn(() => Promise.resolve()),
            initialState: {
              package: {
                locatePkgs: [
                  {
                    id: 'commander',
                    compositeId: 'commander-1_0_0',
                    subPackage: false,
                    version: '1.0.0',
                    label: '',
                    description: '',
                    selected: false,
                    icon: '',
                    packageType: 'tools',
                    installerType: 'conan',
                    installations: undefined,
                    dependencies: undefined,
                    installed: false,
                    launchItems: [
                      {
                        launchId: 'commander-ui',
                        packageId: 'commander',
                        packageVersion: '1.0.0',
                        packagePath: '/commander-1',
                      },
                    ],
                  },
                  {
                    id: 'commander',
                    compositeId: 'commander-2_0_0',
                    subPackage: false,
                    version: '2.0.0',
                    label: '',
                    description: '',
                    selected: false,
                    icon: '',
                    packageType: 'tools',
                    installerType: 'conan',
                    installations: undefined,
                    dependencies: undefined,
                    installed: false,
                    launchItems: [
                      {
                        launchId: 'commander-ui',
                        packageId: 'commander',
                        packageVersion: '2.0.0',
                        packagePath: '/commander-2',
                      },
                    ],
                  },
                ],
              },
            },
          }),
        ],
      },
    });

    await wrapper.vm.$nextTick();
    expect(wrapper.text().match(/Launch/g)).toHaveLength(2);

    await wrapper.vm.postLaunch(
      wrapper.vm.pkgDomain.pkgs[1],
      wrapper.vm.pkgDomain.pkgs[1].launchItems[0]
    );
    expect(wrapper.vm.packageStore.postLaunch).toHaveBeenLastCalledWith({
      launchId: 'commander-ui',
      packageId: 'commander/2.0.0',
    });
    wrapper.unmount();
  });
});
