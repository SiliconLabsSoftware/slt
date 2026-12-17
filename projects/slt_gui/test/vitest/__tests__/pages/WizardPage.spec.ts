/*******************************************************************************
 * @file
 * @brief Check wizard navigation, operation status changes, and quit behavior.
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
import { usePackageStore } from 'src/stores/package';
import WizardPage from '/src/pages/WizardPage.vue';

installQuasarPlugin({ plugins: { LocalStorage } });

const routerPush = vi.fn();
const meta = { rightRightBtn: {}, rightLeftBtn: {} };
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
      getRoutes: vi.fn(() => [{ name: 'summary', meta }]),
    }),
  };
});

describe('WizardPage', () => {
  it('test WizardPage setPage', async () => {
    const wrapper = mount(WizardPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                technologies: [
                  {
                    id: 'bluetooth',
                    required: false,
                    recipeFile: 'bluetooth.toml',
                    label: 'some label',
                    description: 'some description',
                    icon: 'some icon',
                    iconColor: 'some icon color',
                    totalCount: 2,
                    currentCount: 0,
                    selected: false,
                  },
                ],
              },
            },
          }),
        ],
      },
    });
    wrapper.vm.packageStore.getTechnologies = vi
      .fn()
      .mockReturnValue(Promise.resolve());
    wrapper.vm.packageStore.getTechnology = vi
      .fn()
      .mockReturnValue(Promise.resolve());

    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual([]);
    wrapper.vm.setPage('page');

    const packageStore = usePackageStore();
    expect(packageStore.postInstall).toHaveBeenCalledTimes(0);
    await wrapper.vm.setPage('distraction');
    expect(packageStore.postInstall).toHaveBeenCalledTimes(1);

    await wrapper.vm.setPage('advancedReview');
    expect(packageStore.getList).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.packageStore.flow).toStrictEqual('advanced');

    await wrapper.vm.setPage('technologyInstall');

    expect(packageStore.getTechnologies).toHaveBeenCalledTimes(1);
    expect(packageStore.getTechnology).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.packageStore.flow).toStrictEqual('technology');

    await wrapper.vm.setPage('fullReview');
    expect(packageStore.getFullInstall).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.packageStore.flow).toStrictEqual('full');

    await wrapper.vm.setPage('demoReview');
    expect(packageStore.getDemoInstall).toHaveBeenCalledTimes(1);
    expect(wrapper.vm.packageStore.flow).toStrictEqual('demo');

    wrapper.unmount();
  });

  it('test WizardPage watch status', async () => {
    const wrapper = mount(WizardPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    wrapper.vm.packageStore.progress[
      wrapper.vm.packageStore.wizardOperationId
    ] = {
      status: '',
      operationId: '',
      label: '',
      subLabel: '',
      timeStarted: '',
      error: '',
      progress: 0,
      result: [
        {
          id: 'bluetooth',
          required: false,
          recipeFile: 'bluetooth.toml',
          label: 'some label',
          description: 'some description',
          icon: 'some icon',
          iconColor: 'some icon color',
          totalCount: 2,
          currentCount: 0,
          selected: false,
        },
      ],
    };

    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual([]);

    const packageStore = usePackageStore();

    packageStore.progress[packageStore.wizardOperationId].status = 'error';
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenNthCalledWith(1, { name: 'summary' });

    packageStore.progress[packageStore.wizardOperationId].status = 'success';
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenNthCalledWith(2, { name: 'summary' });

    expect(meta).toStrictEqual({
      rightLeftBtn: {
        visible: false,
      },
      rightRightBtn: {
        action: wrapper.vm.quitApp,
        label: 'Close',
        visible: false,
      },
    });

    wrapper.vm.packageStore.progress[
      wrapper.vm.packageStore.wizardOperationId
    ].result[0].id = 'v6';

    packageStore.progress[packageStore.wizardOperationId].status = 'error';
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenNthCalledWith(3, { name: 'summary' });

    expect(meta).toStrictEqual({
      rightLeftBtn: {
        action: wrapper.vm.quitApp,
        visible: false,
      },
      rightRightBtn: {
        action: wrapper.vm.openStudio,
        label: 'Launch Studio',
        visible: true,
      },
    });
    window.electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi.fn().mockResolvedValue('mock-version'),
      openExternalUrl: vi.fn(),
    };

    packageStore.progress[packageStore.wizardOperationId].status = 'success';
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenNthCalledWith(4, { name: 'summary' });

    expect(meta).toStrictEqual({
      rightLeftBtn: {
        action: wrapper.vm.quitApp,
        visible: true,
      },
      rightRightBtn: {
        action: wrapper.vm.openStudio,
        label: 'Launch Studio',
        visible: true,
      },
    });

    wrapper.vm.packageStore.progress[
      wrapper.vm.packageStore.wizardOperationId
    ].result[0].id = 'bluetooth';

    packageStore.progress[packageStore.wizardOperationId].status = 'error';
    await wrapper.vm.$nextTick();
    expect(routerPush).toHaveBeenNthCalledWith(5, { name: 'summary' });

    expect(meta).toStrictEqual({
      rightLeftBtn: {
        action: wrapper.vm.quitApp,
        visible: false,
      },
      rightRightBtn: {
        action: wrapper.vm.quitApp,
        label: 'Close',
        visible: true,
      },
    });

    wrapper.unmount();
  });
  it('test WizardPage quitApp', async () => {
    const wrapper = mount(WizardPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    window.electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi.fn(),
      openExternalUrl: vi.fn(),
    };
    wrapper.vm.quitApp();
    expect(window.electronAPI.quitApp).toHaveBeenCalledTimes(1);
  });
  it('test WizardPage openStudio', async () => {
    const wrapper = mount(WizardPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    wrapper.vm.$q.notify = vi.fn();

    wrapper.vm.packageStore.postLaunch = vi
      .fn()
      .mockReturnValue(Promise.resolve());
    await wrapper.vm.openStudio();
    expect(wrapper.vm.packageStore.postLaunch).toHaveBeenCalledWith({
      launchId: 'simplicity-studio',
    });
    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(1);
    wrapper.vm.packageStore.postLaunch = vi
      .fn()
      .mockRejectedValue(new Error('mock error'));

    await wrapper.vm.openStudio();
    expect(wrapper.vm.packageStore.postLaunch).toHaveBeenCalledWith({
      launchId: 'simplicity-studio',
    });
    expect(wrapper.vm.$q.notify).toHaveBeenCalledTimes(2);
  });
  it('test WizardPage canInstall', async () => {
    const advancedInstallPkgs = [
      {
        id: 'simplicity-commander',
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: true,
      },
    ];

    const wrapper = mount(WizardPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                advancedInstallPkgs,
              },
            },
          }),
        ],
      },
    });
    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual([]);
    expect(wrapper.vm.canInstall).toBe(false);
    await wrapper.vm.setPage('advancedReview');

    expect(wrapper.vm.packageStore.currentPkgs).toStrictEqual(
      advancedInstallPkgs
    );
    expect(wrapper.vm.canInstall).toBe(true);
    wrapper.unmount();
  });
});
