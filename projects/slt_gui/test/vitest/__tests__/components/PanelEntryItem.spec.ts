/*******************************************************************************
 * @file
 * @brief Verify side-panel entry properties and its open event.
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

import PanelEntryItem from '/src/components/PanelEntryItem.vue';

installQuasarPlugin();

describe('PanelEntryItem', () => {
  it('test PanelEntryItem default props', async () => {
    const wrapper = mount(PanelEntryItem, {});

    expect(wrapper.vm.title).toStrictEqual('');
    expect(wrapper.vm.description).toStrictEqual('');
    expect(wrapper.vm.icon).toStrictEqual('');
    expect(wrapper.vm.selected).toStrictEqual(false);
  });
  it('test PanelEntryItem non defaut props', async () => {
    const propsData = {
      title: 'title',
      description: 'description',
      icon: 'icon',
      selected: true,
    };
    const wrapper = mount(PanelEntryItem, {
      propsData,
    });

    expect(wrapper.vm.title).toStrictEqual(propsData.title);
    expect(wrapper.vm.description).toStrictEqual(propsData.description);
    expect(wrapper.vm.icon).toStrictEqual(propsData.icon);
    expect(wrapper.vm.selected).toStrictEqual(propsData.selected);
  });

  it('test PanelEntryItem open', async () => {
    const wrapper = mount(PanelEntryItem, {});
    wrapper.vm.open();

    expect(wrapper.emitted().open).toBeTruthy();
  });
});
