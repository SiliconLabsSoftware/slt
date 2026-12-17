/*******************************************************************************
 * @file
 * @brief Check how the result dialog uses its supplied operation and visibility.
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
import { createTestingPinia } from '@pinia/testing';
import { Progress } from 'src/models/models';
import ResultDialog from '/src/components/dialogs/ResultDialog.vue';

installQuasarPlugin();

describe('ResultDialog', () => {
  it('test ResultCategorised props', async () => {
    const progress = <Progress>{
      operationId: 'operationId',
      progress: 0,
      status: 'status',
      message: 'message',
      error: 'error',
      label: 'label',
      subLabel: 'subLabel',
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
      ],
      timeStarted: 0,
    };
    const wrapper = mount(ResultDialog, {
      propsData: {
        modelValue: true,
        progress,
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

    expect(wrapper.vm.showComp).toStrictEqual(true);
    expect(wrapper.vm.progress).toStrictEqual(progress);
  });
});
