/*******************************************************************************
 * @file
 * @brief Exercise installation catalog loading and external updates in the settings view.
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
import { createPinia } from 'pinia';
import { LocalStorage } from 'quasar';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { createRouter, createMemoryHistory, RouterView } from 'vue-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubBrowserStorage } from '../../helpers/browser-storage';
import routes from 'src/router/routes';
import SettingsPage from 'src/pages/SettingsPage.vue';
import InstallationsPage from 'src/pages/settings/InstallationsPage.vue';
import ExportLogsPage from 'src/pages/settings/ExportLogsPage.vue';
import PanelEntryItem from 'src/components/PanelEntryItem.vue';
import { useSettingsStore } from 'src/stores/settings';
import { api } from 'src/boot/axios.js';
import { handleActiveInstallationChanged } from 'src/services/installation-changes';

vi.mock('src/boot/axios.js', () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn() },
}));
installQuasarPlugin({ plugins: { LocalStorage } });

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

const catalogResponse = () => ({
  data: {
    status: true,
    data: {
      active: '/test/slt',
      installations: [{ path: '/test/slt', missing: false, packageCount: 2 }],
    },
  },
});

async function mountSettingsPage(
  previousPath?: string,
  entryPath = '/settings'
) {
  const settingsRoute = routes[0].children?.find(
    (route) => route.name === 'settings'
  );
  if (!settingsRoute) throw new Error('Missing production Settings route');
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: '/fork',
        name: 'fork',
        component: { template: '<div>Start page</div>' },
      },
      {
        path: '/previous',
        component: { template: '<div>Previous page</div>' },
      },
      { ...settingsRoute, path: '/settings' },
    ],
  });
  if (previousPath) await router.push(previousPath);
  await router.push(entryPath);
  await router.isReady();
  // Supply browser back-state metadata while retaining real memory-history
  // entries, so Back exercises actual navigation rather than a mocked method.
  if (previousPath)
    Object.defineProperty(router.options.history, 'state', {
      get: () => ({ back: previousPath }),
    });
  const pinia = createPinia();
  const wrapper = mount(RouterView, { global: { plugins: [pinia, router] } });
  await flushPromises();
  return { router, wrapper, store: useSettingsStore(pinia) };
}

beforeEach(() => {
  vi.resetAllMocks();
  stubBrowserStorage();
  delete window.electronAPI;
  vi.mocked(api.get).mockImplementation(async (url) => {
    if (url === '/api/installations') return catalogResponse();
    throw new Error('Remotes are not supported');
  });
});

afterEach(() => vi.unstubAllGlobals());

describe('SettingsPage with the real store and production child routes', () => {
  it.each([
    {
      name: 'adds an inactive row',
      before: ['/test/slt', '/b/slt'],
      after: ['/test/slt', '/b/slt', '/c/slt'],
    },
    {
      name: 'removes an inactive row',
      before: ['/test/slt', '/b/slt', '/c/slt'],
      after: ['/test/slt', '/c/slt'],
    },
    {
      name: 'reorders inactive rows',
      before: ['/test/slt', '/b/slt', '/c/slt'],
      after: ['/test/slt', '/c/slt', '/b/slt'],
    },
  ])(
    '$name after a catalog-only event without remounting',
    async ({ before, after }) => {
      const response = (paths: string[]) => ({
        data: {
          status: true,
          data: {
            active: '/test/slt',
            installations: paths.map((path) => ({
              path,
              missing: false,
              packageCount: 2,
            })),
          },
        },
      });
      vi.mocked(api.get).mockImplementation(async (url) => {
        if (url === '/api/installations') return response(before);
        throw new Error('Remotes are not supported');
      });
      const { wrapper, store } = await mountSettingsPage();
      const page = wrapper.findComponent(InstallationsPage).vm.$;
      try {
        vi.mocked(api.get).mockClear();
        vi.mocked(api.get).mockResolvedValueOnce(response(after));
        await handleActiveInstallationChanged({
          active: '/test/slt',
          paths: after,
          generation: 1,
          instance: 'catalog-only-daemon',
        });
        await flushPromises();
        expect(api.get).toHaveBeenCalledTimes(1);
        expect(api.get).toHaveBeenCalledWith('/api/installations');
        expect(store.activeInstallation).toBe('/test/slt');
        expect(store.installations.map((row) => row.path)).toEqual(after);
        const rows = wrapper.findAll('.installation-row');
        expect(rows).toHaveLength(after.length);
        after.forEach((path, index) =>
          expect(rows[index].text()).toContain(path)
        );
        expect(rows[0].text()).toContain('(Active)');
        rows
          .slice(1)
          .forEach((row) => expect(row.text()).not.toContain('(Active)'));
        expect(wrapper.findComponent(InstallationsPage).vm.$).toBe(page);

        // A later event with the same snapshot needs no additional catalog GET.
        await handleActiveInstallationChanged({
          active: '/test/slt',
          paths: after,
          generation: 2,
          instance: 'catalog-only-daemon',
        });
        expect(api.get).toHaveBeenCalledTimes(1);
      } finally {
        wrapper.unmount();
      }
    }
  );

  it('updates the open catalog after an external active-change event without remounting', async () => {
    const { wrapper, store } = await mountSettingsPage();
    vi.mocked(api.get).mockResolvedValueOnce({
      data: {
        status: true,
        data: {
          active: '/external/slt',
          installations: [
            { path: '/external/slt', missing: false, packageCount: 3 },
            { path: '/test/slt', missing: false, packageCount: 2 },
          ],
        },
      },
    });
    await handleActiveInstallationChanged({
      active: '/external/slt',
      paths: ['/test/slt', '/external/slt'],
      generation: 1,
      instance: 'test-daemon',
    });
    await flushPromises();
    expect(store.activeInstallation).toBe('/external/slt');
    const rows = wrapper.findAll('.installation-row');
    expect(rows[0].text()).toContain('/external/slt');
    expect(rows[0].text()).toContain('(Active)');
    expect(rows[0].text()).toContain('3 packages installed.');
    expect(rows[1].text()).not.toContain('(Active)');
    wrapper.unmount();
  });
  it('loads and selects Installation Directory without requesting remotes', async () => {
    const { router, wrapper, store } = await mountSettingsPage();
    expect(wrapper.findComponent(SettingsPage).exists()).toBe(true);
    expect(wrapper.findComponent(InstallationsPage).exists()).toBe(true);
    expect(
      wrapper
        .findAllComponents(PanelEntryItem)
        .map((entry) => entry.props('title'))
    ).toEqual(['Installation Directory', 'Export Logs']);
    expect(router.currentRoute.value.name).toBe('settings-installations');
    expect(wrapper.findAllComponents(PanelEntryItem)[0].props('selected')).toBe(
      true
    );
    expect(store.activeInstallation).toBe('/test/slt');
    expect(wrapper.text()).toContain('2 packages installed.');
    expect(store.remoteError).toBeNull();
    expect(store.installationError).toBeNull();
    expect(wrapper.find('.settings-error-banner').exists()).toBe(false);
    expect(api.get).toHaveBeenCalledWith('/api/installations');
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(api.put).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('shows Installation Directory and its spinner while the initial catalog is pending', async () => {
    const catalog = deferred<ReturnType<typeof catalogResponse>>();
    vi.mocked(api.get).mockReturnValueOnce(catalog.promise);
    const { router, wrapper, store } = await mountSettingsPage();
    expect(router.currentRoute.value.name).toBe('settings-installations');
    expect(wrapper.findAllComponents(PanelEntryItem)[0].props('selected')).toBe(
      true
    );
    expect(wrapper.findComponent(InstallationsPage).exists()).toBe(true);
    expect(wrapper.get('output.installation-state').text()).toContain(
      'Loading installations'
    );
    expect(wrapper.findComponent({ name: 'QSpinner' }).exists()).toBe(true);
    expect(wrapper.findAll('.installation-row')).toHaveLength(0);
    expect(store.installationLoading).toBe(true);
    expect(api.get).toHaveBeenCalledTimes(1);

    catalog.resolve(catalogResponse());
    await flushPromises();
    expect(store.installationLoading).toBe(false);
    expect(wrapper.find('.installation-state').exists()).toBe(false);
    expect(wrapper.findAll('.installation-row')).toHaveLength(1);
    wrapper.unmount();
  });

  it('stays on Export Logs when a pending catalog request completes', async () => {
    const catalog = deferred<ReturnType<typeof catalogResponse>>();
    vi.mocked(api.get).mockReturnValueOnce(catalog.promise);
    const { router, wrapper } = await mountSettingsPage();
    await wrapper.findAllComponents(PanelEntryItem)[1].trigger('click');
    await flushPromises();
    expect(wrapper.findComponent(ExportLogsPage).exists()).toBe(true);
    catalog.resolve(catalogResponse());
    await flushPromises();
    expect(router.currentRoute.value.name).toBe('settings-logs');
    expect(wrapper.findComponent(ExportLogsPage).exists()).toBe(true);
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(api.put).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('preserves an explicit Export Logs entry route', async () => {
    const { router, wrapper } = await mountSettingsPage(
      undefined,
      '/settings/logs'
    );
    expect(router.currentRoute.value.name).toBe('settings-logs');
    expect(wrapper.findComponent(ExportLogsPage).exists()).toBe(true);
    expect(wrapper.findAllComponents(PanelEntryItem)[1].props('selected')).toBe(
      true
    );
    wrapper.unmount();
  });

  it('loads the catalog independently of a delayed Electron app version', async () => {
    const version = deferred<string>();
    const catalog = deferred<ReturnType<typeof catalogResponse>>();
    window.electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi.fn().mockReturnValue(version.promise),
      openExternalUrl: vi.fn(),
    };
    vi.mocked(api.get).mockReturnValueOnce(catalog.promise);
    const { wrapper, store } = await mountSettingsPage();
    expect(window.electronAPI.getAppVersion).toHaveBeenCalledTimes(1);
    expect(api.get).toHaveBeenCalledWith('/api/installations');
    expect(store.installationLoading).toBe(true);
    expect(wrapper.get('.installation-state').text()).toContain(
      'Loading installations'
    );
    catalog.resolve(catalogResponse());
    await flushPromises();
    expect(wrapper.text()).toContain('2 packages installed.');
    expect(wrapper.find('.settings-header__version').exists()).toBe(false);
    version.resolve('1.2.3');
    await flushPromises();
    expect(wrapper.get('.settings-header__version').text()).toBe('v1.2.3');
    wrapper.unmount();
  });

  it('keeps Settings usable when Electron app version retrieval fails', async () => {
    window.electronAPI = {
      quitApp: vi.fn(),
      getAppVersion: vi
        .fn()
        .mockRejectedValue(new Error('Version unavailable')),
      openExternalUrl: vi.fn(),
    };
    const { router, wrapper, store } = await mountSettingsPage();
    expect(router.currentRoute.value.name).toBe('settings-installations');
    expect(wrapper.text()).toContain('2 packages installed.');
    expect(wrapper.find('.settings-header__version').exists()).toBe(false);
    expect(store.installationLoading).toBe(false);
    expect(store.installationError).toBeNull();
    expect(store.error).toBeNull();
    wrapper.unmount();
  });

  it('does not autosave future remotes drafts from the current Settings shell', async () => {
    const { wrapper, store } = await mountSettingsPage();
    store.draftRemotes = [
      { name: 'future', url: 'https://example.com/manifest.json' },
    ];
    await flushPromises();
    expect(api.put).not.toHaveBeenCalled();
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(api.get).toHaveBeenCalledWith('/api/installations');
    wrapper.unmount();
  });

  it('opens the real Export Logs route and returns to Installation Directory', async () => {
    const { router, wrapper } = await mountSettingsPage();
    await wrapper.findAllComponents(PanelEntryItem)[1].trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.name).toBe('settings-logs');
    expect(wrapper.findComponent(ExportLogsPage).exists()).toBe(true);
    await wrapper.findAllComponents(PanelEntryItem)[0].trigger('click');
    await flushPromises();
    expect(wrapper.findComponent(InstallationsPage).exists()).toBe(true);
    wrapper.unmount();
  });

  it('returns through Back to the page before Settings after replacing tabs', async () => {
    const { router, wrapper } = await mountSettingsPage('/previous');
    await wrapper.findAllComponents(PanelEntryItem)[1].trigger('click');
    await flushPromises();
    await wrapper.get('.settings-footer__back').trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.path).toBe('/previous');
    wrapper.unmount();
  });

  it('falls back to the start page when Back has no previous history', async () => {
    const { router, wrapper } = await mountSettingsPage();
    expect(wrapper.get('.settings-footer__back').text()).toBe('Back');
    await wrapper.get('.settings-footer__back').trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.name).toBe('fork');
    wrapper.unmount();
  });

  it('recovers from a catalog loading error through the real Retry action', async () => {
    vi.mocked(api.get).mockRejectedValueOnce(new Error('Catalog unavailable'));
    const { wrapper, store } = await mountSettingsPage();
    expect(wrapper.text()).toContain('Catalog unavailable');
    const retry = wrapper
      .findAllComponents({ name: 'QBtn' })
      .find((item) => item.props('label') === 'Retry refresh');
    if (!retry) throw new Error('Missing catalog retry');
    await retry.trigger('click');
    await flushPromises();
    expect(store.installationError).toBeNull();
    expect(wrapper.text()).toContain('/test/slt');
    expect(wrapper.text()).not.toContain('Catalog unavailable');
    expect(api.get).toHaveBeenCalledTimes(2);
    expect(
      vi
        .mocked(api.get)
        .mock.calls.every(([url]) => url === '/api/installations')
    ).toBe(true);
    expect(api.put).not.toHaveBeenCalled();
    wrapper.unmount();
  });
});
