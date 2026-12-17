/*******************************************************************************
 * @file
 * @brief Check the wizard cancellation page on mount.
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
import CancelPage from '/src/pages/wizard/CancelPage.vue';
import { usePackageStore } from 'src/stores/package';

installQuasarPlugin();

describe('CancelPage', () => {
  it('test CancelPage mount', async () => {
    const wrapper = mount(CancelPage, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn,
          }),
        ],
      },
    });

    const packageStore = usePackageStore();

    expect(packageStore.postCancel).toHaveBeenLastCalledWith(
      packageStore.wizardOperationId
    );
  });
});
