/*******************************************************************************
 * @file
 * @brief Check operation progress, error details, and persisted expansion state.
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
import { LocalStorage } from 'quasar';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { Progress } from 'src/models/models';
import InstallSummary from '/src/components/InstallSummary.vue';

installQuasarPlugin({ plugins: { LocalStorage } });

describe('InstallSummary', () => {
  it('test InstallSummary progress', async () => {
    const progress: Progress = {
      operationId: 'operationId',
      status: 'status',
      label: 'label',
      subLabel: 'sublabel',
      progress: 40,
      error: '',
      timeStarted: 123456,
      result: [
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
          compositeId: 'gcc-arm-none-eabi-10_3-2021_10',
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
    };
    const propsData = {
      operationId: '123',
    };

    const wrapper = mount(InstallSummary, {
      propsData,
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {
              package: {
                wizardOperationId: propsData.operationId,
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
          label: '7-zip',
          description: '',
          selected: false,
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
          label: 'gcc-arm-none-eabi',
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
    };

    expect(wrapper.vm.progress).toStrictEqual({
      error: '',
      errorSummary: '',
      errorDetails: [],
      label: '',
      operationId: '123',
      progress: 0,
      result: [],
      status: '',
      subLabel: '',
      timeEnded: 0,
      timeStarted: 0,
    });
    wrapper.vm.packageStore.progress[
      wrapper.vm.packageStore.wizardOperationId
    ] = progress;
    await wrapper.vm.$nextTick();
    expect(wrapper.vm.progress).toStrictEqual(progress);
    expect(
      wrapper.vm.resultCategorised(wrapper.vm.packageStore.wizardOperationId)
    ).toStrictEqual(output);
  });

  it('test InstallSummary setLocalStorage', async () => {
    const wrapper = mount(InstallSummary, {});

    wrapper.vm.$q.localStorage.set = vi.fn();
    wrapper.vm.setLocalStorage('pref', true);

    expect(wrapper.vm.$q.localStorage.set).toHaveBeenCalledWith('pref', true);
  });

  it('test InstallSummary getDefaultOpened', async () => {
    const wrapper = mount(InstallSummary, {});

    wrapper.vm.$q.localStorage.getItem = vi.fn();
    let def = wrapper.vm.getDefaultOpened('pref');
    expect(def).toEqual(true);
    expect(wrapper.vm.$q.localStorage.getItem).toHaveBeenCalledWith('pref');
    wrapper.vm.$q.localStorage.getItem = vi.fn(() => false);
    def = wrapper.vm.getDefaultOpened('pref');
    expect(def).toEqual(false);
  });
});

describe('InstallSummary error display', () => {
  const OP_ID = 'test-op';

  function mountWithProgress(partial: Partial<Progress>) {
    const wrapper = mount(InstallSummary, {
      propsData: { operationId: OP_ID },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: { package: { wizardOperationId: OP_ID } },
          }),
        ],
      },
    });
    const base: Progress = {
      operationId: OP_ID,
      status: 'error',
      label: 'Error Installing',
      subLabel: '5 package(s) installed',
      progress: 100,
      result: [],
      timeStarted: 1000,
      timeEnded: 2000,
      error: '',
    };
    wrapper.vm.packageStore.progress[OP_ID] = { ...base, ...partial };
    return wrapper;
  }

  describe('hasError', () => {
    it('is false when both error and errorSummary are empty', async () => {
      const wrapper = mountWithProgress({ error: '', errorSummary: '' });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.hasError).toBe(false);
    });

    it('is true when error is set', async () => {
      const wrapper = mountWithProgress({ error: 'something failed' });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.hasError).toBe(true);
    });

    it('is true when errorSummary is set even if error is empty', async () => {
      const wrapper = mountWithProgress({ error: '', errorSummary: 'Installation failed' });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.hasError).toBe(true);
    });
  });

  describe('errorSummary', () => {
    it('prefers errorSummary from progress when set', async () => {
      const wrapper = mountWithProgress({
        error: 'raw error text',
        errorSummary: 'Installation failed',
      });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorSummary).toBe('Installation failed');
    });

    it('falls back to "Operation failed" when errorSummary is absent', async () => {
      const wrapper = mountWithProgress({ error: 'raw error text' });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorSummary).toBe('Operation failed');
    });
  });

  describe('errorDetails', () => {
    it('uses errorDetails array from progress when populated', async () => {
      const wrapper = mountWithProgress({
        error: 'raw multi\nline',
        errorDetails: ['structured line 1', 'structured line 2'],
      });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorDetails).toEqual(['structured line 1', 'structured line 2']);
    });

    it('falls back to splitting the raw error string when errorDetails is absent', async () => {
      const wrapper = mountWithProgress({
        error: 'first failure\nsecond failure',
      });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorDetails).toEqual(['first failure', 'second failure']);
    });

    it('filters blank lines when splitting the raw error string', async () => {
      const wrapper = mountWithProgress({ error: 'line one\n\n  \nline two' });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorDetails).toEqual(['line one', 'line two']);
    });
  });

  describe('errorDetailsText', () => {
    it('joins detail lines with newline', async () => {
      const wrapper = mountWithProgress({
        errorDetails: ['pkg/1.0 missing', 'pkg/2.0 missing'],
      });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorDetailsText).toBe('pkg/1.0 missing\npkg/2.0 missing');
    });

    it('is empty string when there are no details', async () => {
      const wrapper = mountWithProgress({ error: '', errorDetails: [] });
      await wrapper.vm.$nextTick();
      expect(wrapper.vm.errorDetailsText).toBe('');
    });
  });

  describe('template rendering', () => {
    it('hides the error expansion when there is no error', async () => {
      const wrapper = mountWithProgress({ error: '', errorSummary: '' });
      await wrapper.vm.$nextTick();
      expect(wrapper.find('#package-expansion').exists()).toBe(false);
    });

    it('shows the error expansion when error is set', async () => {
      const wrapper = mountWithProgress({ error: 'something went wrong' });
      await wrapper.vm.$nextTick();
      expect(wrapper.find('#package-expansion').exists()).toBe(true);
    });

    it('renders errorSummary text in the summary element', async () => {
      const wrapper = mountWithProgress({
        error: 'raw',
        errorSummary: 'Installation failed',
      });
      await wrapper.vm.$nextTick();
      expect(wrapper.find('#packagesInstallErrorLabel').text()).toContain(
        'Installation failed'
      );
    });

    it('renders details in a pre block', async () => {
      const wrapper = mountWithProgress({
        error: 'detail one\ndetail two',
        errorSummary: 'Installation failed',
      });
      await wrapper.vm.$nextTick();
      const pre = wrapper.find('pre.error-details');
      expect(pre.exists()).toBe(true);
      expect(pre.text()).toContain('detail one');
      expect(pre.text()).toContain('detail two');
    });

    it('hides pre block when there are no details', async () => {
      const wrapper = mountWithProgress({ error: '', errorSummary: 'Installation failed' });
      await wrapper.vm.$nextTick();
      expect(wrapper.find('pre.error-details').exists()).toBe(false);
    });
  });
});
