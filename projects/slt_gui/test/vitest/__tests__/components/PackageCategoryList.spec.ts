/*******************************************************************************
 * @file
 * @brief Verify default category expansion and saved open states.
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

import PackageCategoryList from '/src/components/PackageCategoryList.vue';

installQuasarPlugin({ plugins: { LocalStorage } });

describe('PackageCategoryList', () => {
  it('test PackageCategoryList default props', async () => {
    const wrapper = mount(PackageCategoryList, {});

    expect(wrapper.vm.pkgCategories).toStrictEqual({});
  });

  it('test PackageCategoryList setLocalStorage', async () => {
    const wrapper = mount(PackageCategoryList, {});

    wrapper.vm.$q.localStorage.set = vi.fn();
    wrapper.vm.setLocalStorage('pref', true);

    expect(wrapper.vm.$q.localStorage.set).toHaveBeenCalledWith('pref', true);
  });

  it('test PackageCategoryList getDefaultOpened', async () => {
    const wrapper = mount(PackageCategoryList, {});

    wrapper.vm.$q.localStorage.getItem = vi.fn();
    let def = wrapper.vm.getDefaultOpened('pref');
    expect(def).toEqual(true);
    expect(wrapper.vm.$q.localStorage.getItem).toHaveBeenCalledWith('pref');
    wrapper.vm.$q.localStorage.getItem = vi.fn(() => false);
    def = wrapper.vm.getDefaultOpened('pref');
    expect(def).toEqual(false);
  });
});
