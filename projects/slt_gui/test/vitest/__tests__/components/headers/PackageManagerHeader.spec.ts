/*******************************************************************************
 * @file
 * @brief Verify the operation results dialog, activity indicator, and progress ordering.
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
import { Loading, Notify } from 'quasar';
import { createTestingPinia } from '@pinia/testing';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import PackageManagerHeader from '/src/components/headers/PackageManagerHeader.vue';

installQuasarPlugin({ plugins: { Loading, Notify } });

vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      meta: {
        title: 'title',
      },
    }),
  };
});

describe('PackageManagerHeader component', () => {
  beforeEach(() => {
    Loading.show = vi.fn();
    Loading.hide = vi.fn();
  });
  it('test PackageManagerHeader showResultDialog', async () => {
    const progress = {
      'b041718c-12bd-4813-8e8f-6fecaaa64579': {
        operationId: 'b041718c-12bd-4813-8e8f-6fecaaa64579',
        status: 'success',
        label: 'The update was successful!',
        subLabel: '7 package(s) updated',
        progress: 100,
        error: '',
        result: [
          {
            id: 'demo-sdk',
            version: '2024.12.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'software',
            installerType: 'conan',
            installations: [],
            dependencies: [],
          },
        ],
        timeStarted: 1743446414000,
      },
    };
    const wrapper = mount(PackageManagerHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm.inProgress).toEqual(false);

    wrapper.vm.showResultDialog(progress);
    expect(wrapper.vm.resultDialog).toEqual(true);
    expect(wrapper.vm.resultProgress).toEqual(progress);
  });
  it('test PackageManagerHeader inProgress', async () => {
    const wrapper = mount(PackageManagerHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                progress: {
                  'b041718c-12bd-4813-8e8f-5fecaaa64579': {
                    operationId: 'b041718c-12bd-4813-8e8f-5fecaaa64579',
                    status: 'inProgress',
                    label: 'Updating',
                    subLabel: 'Updating SDM',
                    progress: 0,
                    result: [],
                    timeStarted: 1743446516000,
                    error: '',
                  },
                  'b041718c-12bd-4813-8e8f-6fecaaa64579': {
                    operationId: 'b041718c-12bd-4813-8e8f-6fecaaa64579',
                    status: 'success',
                    label: 'The update was successful!',
                    subLabel: '7 package(s) updated',
                    progress: 100,
                    error: '',
                    result: [
                      {
                        id: 'demo-sdk',
                        version: '2024.12.1',
                        label: '',
                        description: '',
                        icon: '',
                        packageType: 'software',
                        installerType: 'conan',
                        installations: [],
                        dependencies: [],
                      },
                    ],
                    timeStarted: 1743446414000,
                  },
                },
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.route.meta.title).toBe('title');
    expect(wrapper.vm.inProgress).toEqual(true);
    delete wrapper.vm.packageStore.progress[
      'b041718c-12bd-4813-8e8f-5fecaaa64579'
    ];
    expect(wrapper.vm.inProgress).toEqual(false);
  });
  it('test PackageManagerHeader progressSorted', async () => {
    const wrapper = mount(PackageManagerHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                progress: {
                  'b041718c-12bd-4813-8e8f-6fecaaa64579': {
                    operationId: 'b041718c-12bd-4813-8e8f-6fecaaa64579',
                    status: 'success',
                    label: 'The update was successful!',
                    subLabel: '7 package(s) updated',
                    progress: 100,
                    error: '',
                    result: [],
                    timeStarted: 1743446414000,
                  },
                  'b041718c-12bd-4813-8e8f-5fecaaa64579': {
                    operationId: 'b041718c-12bd-4813-8e8f-5fecaaa64579',
                    status: 'inProgress',
                    label: 'Updating',
                    subLabel: 'Updating SDM',
                    progress: 0,
                    result: [],
                    timeStarted: 1743446516000,
                    error: '',
                  },
                },
              },
            },
          }),
        ],
      },
    });

    expect(wrapper.vm.progressSorted).toStrictEqual([
      {
        operationId: 'b041718c-12bd-4813-8e8f-5fecaaa64579',
        status: 'inProgress',
        label: 'Updating',
        subLabel: 'Updating SDM',
        progress: 0,
        result: [],
        timeStarted: 1743446516000,
        error: '',
      },
      {
        operationId: 'b041718c-12bd-4813-8e8f-6fecaaa64579',
        status: 'success',
        label: 'The update was successful!',
        subLabel: '7 package(s) updated',
        progress: 100,
        error: '',
        result: [],
        timeStarted: 1743446414000,
      },
    ]);
  });
  it('test PackageManagerHeader getStatusClass', async () => {
    const wrapper = mount(PackageManagerHeader, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    let result = wrapper.vm.getStatusClass('');
    expect(result).toEqual('');
    result = wrapper.vm.getStatusClass('success');
    expect(result).toEqual('progress-success');
    result = wrapper.vm.getStatusClass('error');
    expect(result).toEqual('progress-error');
  });
});
