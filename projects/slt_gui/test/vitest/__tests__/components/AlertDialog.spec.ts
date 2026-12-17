/*******************************************************************************
 * @file
 * @brief Check the alert dialog's presentation for supplied props.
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
import AlertDialog from '/src/components/dialogs/AlertDialog.vue';

installQuasarPlugin();

describe('AlertDialog', () => {
  it('test AlertDialog props', async () => {
    const props = {
      modelValue: true,
      title: 'Title',
      disableClose: true,
    };
    const wrapper = mount(AlertDialog, {
      propsData: props,
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm.showDialog).toStrictEqual(props.modelValue);
    expect(wrapper.vm.title).toStrictEqual(props.title);
    expect(wrapper.vm.disableClose).toStrictEqual(props.disableClose);
  });
});
