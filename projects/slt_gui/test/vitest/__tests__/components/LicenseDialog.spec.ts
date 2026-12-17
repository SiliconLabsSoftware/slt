/*******************************************************************************
 * @file
 * @brief Verify agreement links and the consent requirement for Continue.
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
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createTestingPinia } from '@pinia/testing';

const mockOnDialogOK = vi.fn();
const mockOnDialogCancel = vi.fn();

vi.mock('quasar', async (importOriginal) => {
  const actual = await importOriginal<typeof import('quasar')>();
  const mockUseDialogPluginComponent = Object.assign(
    () => ({
      dialogRef: { value: null },
      onDialogOK: mockOnDialogOK,
      onDialogCancel: mockOnDialogCancel,
      onDialogHide: vi.fn(),
    }),
    { emits: ['ok', 'hide'] }
  );
  return {
    ...actual,
    useDialogPluginComponent: mockUseDialogPluginComponent,
  };
});

import LicenseDialog from '/src/components/dialogs/LicenseDialog.vue';

installQuasarPlugin();

const AlertDialogStub = {
  name: 'AlertDialog',
  template: `
    <div class="alert-dialog-stub">
      <div class="dialog-title">{{ title }}</div>
      <div class="dialog-text"><slot name="text"></slot></div>
      <div class="dialog-actions"><slot name="action"></slot></div>
    </div>
  `,
  props: ['modelValue', 'title', 'disableClose', 'showIcon'],
  emits: ['update:modelValue'],
};

function mountDialog() {
  return mount(LicenseDialog, {
    global: {
      plugins: [
        createTestingPinia({
          createSpy: vi.fn,
          initialState: {},
        }),
      ],
      stubs: { AlertDialog: AlertDialogStub },
    },
  });
}

describe('LicenseDialog', () => {
  beforeEach(() => {
    mockOnDialogOK.mockClear();
    mockOnDialogCancel.mockClear();
  });

  it('renders title and agreement text', () => {
    const wrapper = mountDialog();
    expect(wrapper.text()).toContain('License Agreement');
    expect(wrapper.text()).toContain(
      'By continuing, you agree to our'
    );
    expect(wrapper.text()).toContain(
      'I agree to the Terms of Service, License Agreement, and EVB/Kit Disclaimer'
    );
  });

  it('links to all three agreement documents', () => {
    const wrapper = mountDialog();
    const termsLink = wrapper.find('#licenseDialogTermsLink');
    const licenseLink = wrapper.find('#licenseDialogLicenseLink');

    expect(termsLink.exists()).toBe(true);
    expect(termsLink.text()).toBe('Terms of Service');
    expect(termsLink.attributes('href')).toContain(
      'Simplicity_Studio_Terms_of_Use_and_Privacy_Statement'
    );

    expect(licenseLink.exists()).toBe(true);
    expect(licenseLink.text()).toBe('License Agreement');
    expect(licenseLink.attributes('href')).toContain(
      'Master_Software_License_Agreement'
    );

    const disclaimerLink = wrapper.get('#licenseDialogDisclaimerLink');
    expect(disclaimerLink.text()).toBe('EVB/Kit Disclaimer');
    expect(disclaimerLink.attributes('href')).toBe(
      'https://updates.silabs.com/studio/licenses/EVB_Kit_Disclaimer.html'
    );
  });

  it('Continue button is disabled by default', () => {
    const wrapper = mountDialog();
    const continueBtn = wrapper.find('#licenseDialogAcceptBtn');
    expect(continueBtn.exists()).toBe(true);
    expect(continueBtn.attributes('disabled')).toBeDefined();
  });

  it('Continue button is enabled after checking the checkbox', async () => {
    const wrapper = mountDialog();
    const checkbox = wrapper.findComponent({ name: 'QCheckbox' });
    await checkbox.setValue(true);

    const continueBtn = wrapper.find('#licenseDialogAcceptBtn');
    expect(continueBtn.attributes('disabled')).toBeUndefined();
  });

  it('Cancel button exists and is always enabled', () => {
    const wrapper = mountDialog();
    const cancelBtn = wrapper.find('#licenseDialogCancelBtn');
    expect(cancelBtn.exists()).toBe(true);
    expect(cancelBtn.text()).toContain('Cancel');
    expect(cancelBtn.attributes('disabled')).toBeUndefined();
  });

  it('clicking Cancel sets showAlert to false and calls onDialogCancel', async () => {
    const wrapper = mountDialog();
    const cancelBtn = wrapper.find('#licenseDialogCancelBtn');
    await cancelBtn.trigger('click');
    expect(wrapper.vm.showAlert).toBe(false);
    expect(mockOnDialogCancel).toHaveBeenCalledTimes(1);
  });

  it('clicking Continue sets showAlert to false and calls onDialogOK', async () => {
    const wrapper = mountDialog();
    const checkbox = wrapper.findComponent({ name: 'QCheckbox' });
    await checkbox.setValue(true);

    const continueBtn = wrapper.find('#licenseDialogAcceptBtn');
    await continueBtn.trigger('click');
    expect(wrapper.vm.showAlert).toBe(false);
    expect(mockOnDialogOK).toHaveBeenCalledTimes(1);
  });

  it('onAlertClose with false calls onDialogCancel', () => {
    const wrapper = mountDialog();
    wrapper.vm.onAlertClose(false);
    expect(mockOnDialogCancel).toHaveBeenCalledTimes(1);
  });

  it('onAlertClose with true does not call onDialogCancel', () => {
    const wrapper = mountDialog();
    wrapper.vm.onAlertClose(true);
    expect(mockOnDialogCancel).toHaveBeenCalledTimes(0);
    expect(wrapper.vm.showAlert).toBe(true);
  });
});
