/*******************************************************************************
 * @file
 * @brief Check route-driven navigation button state and page changes.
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
import NavBar from '/src/components/NavBar.vue';

installQuasarPlugin();
const routerPush = vi.fn();
vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      meta: {
        title: 'title',
        leftBtn: {
          label: 'label',
          page: 'leftBtn',
          visible: true,
          enabled: true,
        },
        rightLeftBtn: {
          label: 'label',
          page: 'rightLeftBtn',
          visible: true,
          enabled: true,
        },
        rightRightBtn: {
          label: 'label',
          page: 'rightRightBtn',
          visible: true,
          enabled: true,
        },
      },
    }),
    useRouter: () => ({
      push: routerPush,
      isReady: vi.fn(),
    }),
  };
});

describe('NavBar', () => {
  it('test NavBar default props', async () => {
    const wrapper = mount(NavBar, {
      propsData: {},
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });

    expect(wrapper.vm.backVisible).toStrictEqual(true);
    expect(wrapper.vm.nextEnabled).toStrictEqual(true);
  });
  it('test NavBar setPage', async () => {
    const wrapper = mount(NavBar, {
      propsData: {},
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
            initialState: {},
          }),
        ],
      },
    });
    const leftBtn = wrapper.get('#nav_left_btn');
    await leftBtn.trigger('click');
    expect(routerPush).toHaveBeenCalledWith({ name: 'leftBtn' });
    expect(wrapper.emitted()['update:page'][0][0]).toStrictEqual('leftBtn');
    const rightLeftBtn = wrapper.get('#nav_right_left_btn');
    await rightLeftBtn.trigger('click');
    expect(routerPush).toHaveBeenCalledWith({ name: 'rightLeftBtn' });
    expect(wrapper.emitted()['update:page'][1][0]).toStrictEqual(
      'rightLeftBtn'
    );
    const rightRightBtn = wrapper.get('#nav_right_right_btn');
    await rightRightBtn.trigger('click');
    expect(routerPush).toHaveBeenCalledWith({ name: 'rightRightBtn' });
    expect(wrapper.emitted()['update:page'][2][0]).toStrictEqual(
      'rightRightBtn'
    );
  });
});
