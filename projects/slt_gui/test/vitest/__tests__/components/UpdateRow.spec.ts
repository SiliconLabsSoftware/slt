/*******************************************************************************
 * @file
 * @brief Check the update row with default and supplied package properties.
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

import UpdateRow from '/src/components/UpdateRow.vue';

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    d: (key: string) => key,
  }),
}));

installQuasarPlugin();

describe('UpdateRow', () => {
  it('test UpdateRow default props', async () => {
    const wrapper = mount(UpdateRow, {});

    expect(wrapper.vm.pkg).toStrictEqual({});
    expect(wrapper.vm.loading).toStrictEqual(false);
    expect(wrapper.vm.disabled).toStrictEqual(false);
  });
  it('test UpdateRow non defaut props', async () => {
    const pkg = {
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
    };

    const propsData = {
      pkg: pkg,
      loading: true,
      disabled: true,
    };
    const wrapper = mount(UpdateRow, {
      propsData,
    });

    expect(wrapper.vm.pkg).toStrictEqual(pkg);
    expect(wrapper.vm.loading).toStrictEqual(true);
    expect(wrapper.vm.disabled).toStrictEqual(true);
  });
});
