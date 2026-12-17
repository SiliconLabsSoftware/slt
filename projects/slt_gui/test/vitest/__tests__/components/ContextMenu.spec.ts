/*******************************************************************************
 * @file
 * @brief Check menu rendering with default and supplied action items.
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

import ContextMenu from '/src/components/ContextMenu.vue';

installQuasarPlugin();

describe('ContextMenu', () => {
  it('test ContextMenu default props', async () => {
    const wrapper = mount(ContextMenu, {});

    expect(wrapper.vm.items).toStrictEqual([]);
    expect(wrapper.vm.isOpen).toStrictEqual(false);
  });
  it('test ContextMenu non defaut props', async () => {
    const propsData = {
      items: [
        { label: 'item1', tooltip: 'tooltip1', type: 'type1' },
        { label: 'item2', tooltip: 'tooltip2', type: 'type2' },
      ],
      isOpen: true,
    };
    const wrapper = mount(ContextMenu, {
      propsData,
    });

    expect(wrapper.vm.items).toStrictEqual(propsData.items);
    expect(wrapper.vm.isOpen).toStrictEqual(propsData.isOpen);
  });
});
