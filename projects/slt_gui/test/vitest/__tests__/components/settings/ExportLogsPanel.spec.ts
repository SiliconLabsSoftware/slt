/*******************************************************************************
 * @file
 * @brief Verify log export requests and user-visible failure feedback.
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

import { mount, VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubBrowserStorage } from '../../../helpers/browser-storage';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createTestingPinia } from '@pinia/testing';
import ExportLogsPanel from 'src/components/settings/ExportLogsPanel.vue';
import { usePackageStore } from 'src/stores/package';

installQuasarPlugin();
beforeEach(stubBrowserStorage);
afterEach(() => vi.unstubAllGlobals());

function findBtn(wrapper: VueWrapper, label: string) {
  const btn = wrapper
    .findAllComponents({ name: 'QBtn' })
    .find((candidate) => candidate.props('label') === label);
  expect(btn).toBeTruthy();
  return btn!;
}

describe('ExportLogsPanel', () => {
  it('exports logs through the package store', async () => {
    const wrapper = mount(ExportLogsPanel, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() => vi.fn().mockResolvedValue(undefined)),
          }),
        ],
      },
    });

    const store = usePackageStore();
    await findBtn(wrapper, 'Export Logs').trigger('click');

    expect(store.postExportLogs).toHaveBeenCalledTimes(1);
    expect(wrapper.text()).not.toContain('Failed to export logs');
  });

  it('shows an error message when export fails', async () => {
    const wrapper = mount(ExportLogsPanel, {
      global: {
        plugins: [
          createTestingPinia({
            createSpy: vi.fn(() =>
              vi.fn().mockRejectedValue(new Error('export failed'))
            ),
          }),
        ],
      },
    });

    await findBtn(wrapper, 'Export Logs').trigger('click');
    await wrapper.vm.$nextTick();

    expect(wrapper.text()).toContain('export failed');
  });
});
