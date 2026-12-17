/*******************************************************************************
 * @file
 * @brief Verify initial review controls and navigation to the requested page.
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

import ReviewHeader from '/src/components/headers/ReviewHeader.vue';
import { ButtonOption } from 'src/models/models';

installQuasarPlugin();

const reviewButton: ButtonOption = {
  visible: true,
  enabled: true,
  label: 'Review',
  page: 'reviewPage',
  outline: false,
  flat: false,
};

vi.mock('vue-router', async () => {
  return {
    RouterView: {},
    useRoute: () => ({
      meta: {
        title: 'title',
        reviewButton,
      },
    }),
    useRouter: () => ({
      push: vi.fn(),
    }),
  };
});

describe('ReviewHeader', () => {
  it('test ReviewHeader initial values', async () => {
    const wrapper = mount(ReviewHeader, {});

    expect(wrapper.vm.route.meta.title).toBe('title');
    expect(wrapper.vm.route.meta.reviewButton).toBe(reviewButton);
  });

  it('test ReviewHeader goPage', async () => {
    const wrapper = mount(ReviewHeader, {});
    wrapper.vm.goPage('reviewPage');
    expect(wrapper.vm.router.push).toHaveBeenCalledWith({ name: 'reviewPage' });
  });
});
