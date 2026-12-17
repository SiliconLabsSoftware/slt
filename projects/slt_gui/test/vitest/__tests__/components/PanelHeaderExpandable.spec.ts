/*******************************************************************************
 * @file
 * @brief Check opening and persisted expansion of panel headers.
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
import { LocalStorage } from 'quasar';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';

import PanelHeaderExpandable from '/src/components/PanelHeaderExpandable.vue';

installQuasarPlugin({ plugins: { LocalStorage } });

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

describe('PanelHeaderExpandable', () => {
  it('test PanelHeaderExpandable default props', async () => {
    const wrapper = mount(PanelHeaderExpandable, {});

    expect(wrapper.vm.title).toStrictEqual('');
  });
  it('test PanelHeaderExpandable non defaut props', async () => {
    const propsData = {
      title: 'title',
    };
    const wrapper = mount(PanelHeaderExpandable, {
      propsData,
    });

    expect(wrapper.vm.title).toStrictEqual(propsData.title);
  });

  it('test PanelHeaderExpandable open', async () => {
    const propsData = {
      title: 'title',
    };
    const wrapper = await mount(PanelHeaderExpandable, {
      propsData,
    });
    wrapper.vm.$q.localStorage.set = vi.fn();
    wrapper.vm.setExpanded(true);

    expect(wrapper.vm.expandedModel).toBe(true);
    expect(wrapper.vm.$q.localStorage.set).toHaveBeenCalledWith(
      'panel-expanded-title',
      true
    );
  });
});
