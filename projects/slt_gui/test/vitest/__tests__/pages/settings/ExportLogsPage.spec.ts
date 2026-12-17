/*******************************************************************************
 * @file
 * @brief Check that log export controls appear inside the settings scroll area.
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
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubBrowserStorage } from '../../../helpers/browser-storage';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createTestingPinia } from '@pinia/testing';
import ExportLogsPage from 'src/pages/settings/ExportLogsPage.vue';
import ExportLogsPanel from 'src/components/settings/ExportLogsPanel.vue';

installQuasarPlugin();
beforeEach(stubBrowserStorage);
afterEach(() => vi.unstubAllGlobals());

describe('ExportLogsPage', () => {
  it('renders the export logs panel inside a scroll area', () => {
    const wrapper = mount(ExportLogsPage, {
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn })],
      },
    });

    expect(wrapper.findComponent({ name: 'QScrollArea' }).exists()).toBe(true);
    expect(wrapper.findComponent(ExportLogsPanel).exists()).toBe(true);
  });
});
