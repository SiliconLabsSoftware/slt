/*******************************************************************************
 * @file
 * @brief Check version retrieval and authentication checks on layout mount.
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

import { flushPromises, mount } from '@vue/test-utils';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createTestingPinia } from '@pinia/testing';
import MainLayout from '/src/layouts/MainLayout.vue';
import { useAuthStore } from 'src/stores/auth';
import { createRouter, createMemoryHistory } from 'vue-router';

installQuasarPlugin();

async function createTestRouter() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: '/',
        name: 'fork',
        component: { template: '<div />' },
      },
      {
        path: '/settings',
        name: 'settings',
        component: { template: '<div />' },
      },
    ],
  });
  await router.push('/');
  await router.isReady();
  return router;
}

describe('MainLayout', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('mount MainLayout sanity check', async () => {
    const router = await createTestRouter();
    const wrapper = mount(MainLayout, {
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn }), router],
      },
    });

    expect(wrapper.vm).toBeTruthy();
    wrapper.unmount();
  });

  it('check getVersion', async () => {
    const router = await createTestRouter();
    const wrapper = mount(MainLayout, {
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn }), router],
      },
    });
    expect(wrapper.vm.appVersion).toBe('');

    window.electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi.fn().mockResolvedValue('1.0.0'),
      openExternalUrl: vi.fn(),
    };
    await wrapper.vm.getVersion();
    expect(wrapper.vm.appVersion).toBe('- v1.0.0');

    wrapper.unmount();
  });

  it('should call checkAuthStatus on mount', async () => {
    const router = await createTestRouter();
    const pinia = createTestingPinia({ createSpy: vi.fn });
    const authStore = useAuthStore();
    const checkAuthStatusSpy = vi.spyOn(authStore, 'checkAuthStatus');

    mount(MainLayout, {
      global: {
        plugins: [pinia, router],
      },
    });

    expect(checkAuthStatusSpy).toHaveBeenCalledTimes(1);
  });

  it('should show login button when not logged in', async () => {
    const router = await createTestRouter();
    const pinia = createTestingPinia({ createSpy: vi.fn });
    const authStore = useAuthStore();
    authStore.loggedIn = false;

    const wrapper = mount(MainLayout, {
      global: {
        plugins: [pinia, router],
      },
    });

    const loginButton = wrapper.find('.auth-button');
    expect(loginButton.exists()).toBe(true);
    expect(loginButton.text()).toBe('Log In');

    const dropdown = wrapper.find('.auth-dropdown');
    expect(dropdown.exists()).toBe(false);

    wrapper.unmount();
  });

  it('should show user dropdown when logged in', async () => {
    const router = await createTestRouter();
    const pinia = createTestingPinia({ createSpy: vi.fn });
    const authStore = useAuthStore();
    authStore.loggedIn = true;
    authStore.userInfo = {
      user_id: '123',
      email: 'test@example.com',
      family_name: 'Test',
      given_name: 'User',
    };

    const wrapper = mount(MainLayout, {
      global: {
        plugins: [pinia, router],
      },
    });

    const loginButton = wrapper.find('.auth-button');
    expect(loginButton.exists()).toBe(false);

    const dropdown = wrapper.find('.auth-dropdown');
    expect(dropdown.exists()).toBe(true);
    expect(dropdown.text()).toContain('test@example.com');

    wrapper.unmount();
  });

  it('should call getAuthorizeUrl when login button is clicked', async () => {
    const router = await createTestRouter();
    const pinia = createTestingPinia({ createSpy: vi.fn });
    const authStore = useAuthStore();
    authStore.loggedIn = false;
    const getAuthorizeUrlSpy = vi.spyOn(authStore, 'getAuthorizeUrl');

    const wrapper = mount(MainLayout, {
      global: {
        plugins: [pinia, router],
      },
    });

    const loginButton = wrapper.find('.auth-button');
    await loginButton.trigger('click');

    expect(getAuthorizeUrlSpy).toHaveBeenCalledTimes(1);

    wrapper.unmount();
  });

  it('should call logout when handleLogout is called', async () => {
    const router = await createTestRouter();
    const pinia = createTestingPinia({ createSpy: vi.fn });
    const authStore = useAuthStore();
    authStore.loggedIn = true;
    authStore.userInfo = {
      user_id: '123',
      email: 'test@example.com',
      family_name: 'Test',
      given_name: 'User',
    };
    const logoutSpy = vi.spyOn(authStore, 'logout').mockResolvedValue();

    const wrapper = mount(MainLayout, {
      global: {
        plugins: [pinia, router],
      },
    });

    // Call handleLogout directly
    await wrapper.vm.handleLogout();

    expect(logoutSpy).toHaveBeenCalledTimes(1);

    wrapper.unmount();
  });

  it('navigates to Settings when the settings button is clicked', async () => {
    const router = await createTestRouter();
    const wrapper = mount(MainLayout, {
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn }), router],
      },
    });

    const settingsBtn = wrapper.find('.settings-btn');
    expect(settingsBtn.exists()).toBe(true);
    expect(settingsBtn.attributes('aria-label')).toBe('Settings');
    await settingsBtn.trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.name).toBe('settings');
  });

});
