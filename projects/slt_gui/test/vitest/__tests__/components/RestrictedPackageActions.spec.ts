/*******************************************************************************
 * @file
 * @brief Verify sign-in and sales contact actions for restricted packages.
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
import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createTestingPinia } from '@pinia/testing';
import RestrictedPackageActions from '/src/components/RestrictedPackageActions.vue';
import { useAuthStore } from 'src/stores/auth';
import { Pkg } from 'src/models/models';

installQuasarPlugin();

const advertisedPkg: Pkg = {
  compositeId: 'restricted-thing/1.0.0',
  id: 'restricted-thing',
  version: '1.0.0',
  label: 'Restricted Thing',
  description: 'Advertised restricted package',
  icon: '',
  selected: false,
  subPackage: false,
  hidden: false,
  packageType: 'sdk',
  installerType: 'conan',
  installed: false,
  restrictedType: 'advertised-restricted',
  contactUrl: 'https://example.com/sales',
  restrictedAction: 'contact-sales',
};

const makeWrapper = async (pkg: Pkg) => {
  const pinia = createTestingPinia({
    createSpy: vi.fn,
    stubActions: false,
  });
  const wrapper = mount(RestrictedPackageActions, {
    props: { pkg },
    global: { plugins: [pinia] },
  });
  const authStore = useAuthStore();
  vi.spyOn(authStore, 'getAuthorizeUrl').mockResolvedValue(undefined as never);
  await wrapper.vm.$nextTick();
  return { wrapper, authStore };
};

describe('RestrictedPackageActions', () => {
  beforeEach(() => {
    window.open = vi.fn();
    delete (window as unknown as { electronAPI?: unknown }).electronAPI;
  });

  afterEach(() => {
    delete (window as unknown as { electronAPI?: unknown }).electronAPI;
  });

  it('shows Log In when restrictedAction is "login" and triggers OAuth on click', async () => {
    const loginPkg: Pkg = { ...advertisedPkg, restrictedAction: 'login' };
    const { wrapper, authStore } = await makeWrapper(loginPkg);
    const rootId = (wrapper.element as HTMLElement).id;
    expect(rootId).toBe(
      `pkg_login_${advertisedPkg.id}_${advertisedPkg.version}`
    );
    expect(wrapper.text()).toContain('Log In');

    await wrapper.trigger('click');
    expect(authStore.getAuthorizeUrl).toHaveBeenCalledTimes(1);
    expect(window.open).not.toHaveBeenCalled();
  });

  it('shows Contact Sales when restrictedAction is "contact-sales" and opens contactUrl via window.open by default', async () => {
    const { wrapper, authStore } = await makeWrapper(advertisedPkg);
    const rootId = (wrapper.element as HTMLElement).id;
    expect(rootId).toBe(
      `pkg_contact_${advertisedPkg.id}_${advertisedPkg.version}`
    );
    expect(wrapper.text()).toContain('Contact Sales');

    await wrapper.trigger('click');
    expect(window.open).toHaveBeenCalledWith(
      'https://example.com/sales',
      '_blank'
    );
    expect(authStore.getAuthorizeUrl).not.toHaveBeenCalled();
  });

  it('uses electronAPI.openExternalUrl when available', async () => {
    const openExternalUrl = vi.fn();
    (window as unknown as { electronAPI: unknown }).electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi.fn(),
      openExternalUrl,
    };
    const { wrapper } = await makeWrapper(advertisedPkg);
    await wrapper.trigger('click');
    expect(openExternalUrl).toHaveBeenCalledWith('https://example.com/sales');
    expect(window.open).not.toHaveBeenCalled();
  });

  it('disables Contact Sales when contactUrl is missing', async () => {
    const noUrlPkg: Pkg = { ...advertisedPkg, contactUrl: undefined };
    const { wrapper } = await makeWrapper(noUrlPkg);
    expect((wrapper.element as HTMLButtonElement).disabled).toBe(true);

    await wrapper.trigger('click');
    expect(window.open).not.toHaveBeenCalled();
  });

  it('renders nothing when restrictedAction is unset', async () => {
    const neutralPkg: Pkg = { ...advertisedPkg, restrictedAction: '' };
    const { wrapper } = await makeWrapper(neutralPkg);
    expect(wrapper.find('button').exists()).toBe(false);
  });
});
