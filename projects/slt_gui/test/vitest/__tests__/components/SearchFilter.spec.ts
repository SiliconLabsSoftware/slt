/*******************************************************************************
 * @file
 * @brief Check filter props and the active indicator for nonempty input.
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

import SearchFilter from '/src/components/SearchFilter.vue';

installQuasarPlugin();

describe('SearchFilter', () => {
  it('default props', async () => {
    const wrapper = mount(SearchFilter, {
      props: { modelValue: '' },
    });

    expect(wrapper.vm.modelValue).toBe('');
    expect(wrapper.vm.menuOffset).toStrictEqual([-50, -30]);
  });

  it('custom props', async () => {
    const wrapper = mount(SearchFilter, {
      props: {
        modelValue: 'test',
        menuOffset: [200, 10],
      },
    });

    expect(wrapper.vm.modelValue).toBe('test');
    expect(wrapper.vm.menuOffset).toStrictEqual([200, 10]);
  });

  it('shows filter-active-dot when modelValue is set', async () => {
    const wrapper = mount(SearchFilter, {
      props: { modelValue: 'test' },
    });

    expect(wrapper.find('.filter-active-dot').exists()).toBe(true);
  });

  it('hides filter-active-dot when modelValue is empty', async () => {
    const wrapper = mount(SearchFilter, {
      props: { modelValue: '' },
    });

    expect(wrapper.find('.filter-active-dot').exists()).toBe(false);
  });

  it('emits update:modelValue on input', async () => {
    const wrapper = mount(SearchFilter, {
      props: { modelValue: '' },
    });
    wrapper.vm.onUpdate('someValue');

    expect(wrapper.emitted()['update:modelValue']).toBeTruthy();
    expect(wrapper.emitted()['update:modelValue']![0][0]).toBe('someValue');
  });

  it('emits empty string when input is cleared (null)', async () => {
    const wrapper = mount(SearchFilter, {
      props: { modelValue: '' },
    });
    wrapper.vm.onUpdate(null);

    expect(wrapper.emitted()['update:modelValue']![0][0]).toBe('');
  });
});
