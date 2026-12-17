/*******************************************************************************
 * @file
 * @brief Verify filter state and the toolbar's expand and collapse events.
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

import CommonToolBar from '/src/components/CommonToolBar.vue';

installQuasarPlugin();

describe('CommonToolBar', () => {
  it('test CommonToolBar initial values', async () => {
    const propsData = {
      filterValue: 'someValue',
    };
    const wrapper = mount(CommonToolBar, {
      propsData,
    });

    expect(wrapper.vm.filterValue).toBe(propsData.filterValue);
  });
  it('test CommonToolBar expandAll', async () => {
    const wrapper = mount(CommonToolBar, {});

    wrapper.vm.expandAll();
    expect(wrapper.vm.filterValue).toBe('');
    expect(wrapper.emitted().expandAll).toBeTruthy();
  });
  it('test CommonToolBar collapseAll', async () => {
    const wrapper = mount(CommonToolBar, {});
    wrapper.vm.collapseAll();

    expect(wrapper.vm.filterValue).toBe('');
    expect(wrapper.emitted().collapseAll).toBeTruthy();
  });
  it('test CommonToolBar updateFilter', async () => {
    const wrapper = mount(CommonToolBar, {});
    wrapper.vm.updateFilter();

    expect(wrapper.vm.filterValue).toBe('');
    expect(wrapper.emitted().updateFilter).toBeTruthy();
  });
  it('test CommonToolBar updateFilter', async () => {
    const wrapper = mount(CommonToolBar, {});
    wrapper.vm.updateFilter('someValue');

    expect(wrapper.vm.filterValue).toBe('');
    expect(wrapper.emitted().updateFilter[0][0]).toBe('someValue');
  });
});
