/*******************************************************************************
 * @file
 * @brief Verify blocking process details and available recovery actions.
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
import { describe, expect, it } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createTestingPinia } from '@pinia/testing';
import { vi } from 'vitest';
import RunningPackagesDialog from '/src/components/dialogs/RunningPackagesDialog.vue';
import type { Pkg } from 'src/models/models';

installQuasarPlugin();

// AlertDialog uses q-dialog which teleports to body; stub it so slot content is in the wrapper
const AlertDialogStub = {
  name: 'AlertDialog',
  template: `
    <div class="alert-dialog-stub">
      <div class="dialog-title">{{ title }}</div>
      <div class="dialog-text"><slot name="text"></slot></div>
      <div class="dialog-actions"><slot name="action"></slot></div>
    </div>
  `,
  props: ['modelValue', 'title', 'disableClose'],
  emits: ['update:modelValue']
};

const runningPkgs: Pkg[] = [
  {
    id: 'pkgA',
    compositeId: 'pkgA-1.0.0',
    version: '1.0.0',
    label: 'Package A',
    description: '',
    icon: '',
    selected: false,
    subPackage: false,
    hidden: false,
    packageType: 'tools',
    installerType: 'archive',
    installed: true,
    processes: [
      { pid: 100, name: 'myproc' },
      { pid: 101, name: '' }
    ]
  } as Pkg,
  {
    id: 'pkgB',
    compositeId: 'pkgB-2.0.0',
    version: '2.0.0',
    label: '',
    description: '',
    icon: '',
    selected: false,
    subPackage: false,
    hidden: false,
    packageType: 'other',
    installerType: 'archive',
    installed: true,
    processes: [{ pid: 200, name: 'ProcB' }]
  } as Pkg
];

describe('RunningPackagesDialog', () => {
  it('renders title and operation type', () => {
    const wrapper = mount(RunningPackagesDialog, {
      props: {
        runningPkgs,
        operationType: 'uninstall'
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {}
          })
        ],
        stubs: { AlertDialog: AlertDialogStub }
      }
    });

    expect(wrapper.text()).toContain('Running Processes');
    expect(wrapper.text()).toContain('need to be stopped to continue uninstall');
    expect(wrapper.text()).toContain(
      'Do you want Simplicity Installer to attempt to stop these processes'
    );
  });

  it('renders running processes', () => {
    const wrapper = mount(RunningPackagesDialog, {
      props: {
        runningPkgs,
        operationType: 'update'
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {}
          })
        ],
        stubs: { AlertDialog: AlertDialogStub }
      }
    });

    expect(wrapper.text()).toContain('Package A');
    expect(wrapper.text()).toContain('myproc (PID 100)');
    expect(wrapper.text()).toContain('Process (PID 101)');
    expect(wrapper.text()).toContain('pkgB');
    expect(wrapper.text()).toContain('ProcB (PID 200)');
    expect(wrapper.text()).toContain('need to be stopped to continue update');
  });

  it('has Cancel, Try again and Stop Processes buttons', () => {
    const wrapper = mount(RunningPackagesDialog, {
      props: {
        runningPkgs,
        operationType: 'uninstall'
      },
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {}
          })
        ],
        stubs: { AlertDialog: AlertDialogStub }
      }
    });

    expect(wrapper.find('#runningDialogCancelBtn').exists()).toBe(true);
    expect(wrapper.find('#runningDialogCancelBtn').text()).toContain('Cancel');
    expect(wrapper.find('#runningDialogTryAgainBtn').exists()).toBe(true);
    expect(wrapper.find('#runningDialogTryAgainBtn').text()).toContain('Try again');
    expect(wrapper.find('#runningDialogStopBtn').exists()).toBe(true);
    expect(wrapper.find('#runningDialogStopBtn').text()).toContain('Stop Processes');
  });
});
