/*******************************************************************************
 * @file
 * @brief Check event coalescing, catalog ordering, and refresh state during installation changes.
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

import { createPinia, setActivePinia } from 'pinia';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushPromises } from '@vue/test-utils';
import { useSettingsStore } from 'src/stores/settings';
import { usePackageStore } from 'src/stores/package';
import { handleActiveInstallationChanged } from 'src/services/installation-changes';
import { WebSocketManager } from 'src/services/websocket';
import { api } from 'src/boot/axios.js';
import type { ActiveInstallationChange } from 'src/models/models';
import { stubBrowserStorage } from '../../helpers/browser-storage';

const { route } = vi.hoisted(() => ({
  route: { path: '/settings/installations', name: 'settings-installations' },
}));
vi.mock('src/router', () => ({
  getRouter: () => ({ currentRoute: { value: route } }),
}));
vi.mock('src/boot/axios.js', () => ({ api: { get: vi.fn(), post: vi.fn() } }));
vi.mock('@silabstools/quasar-ui-studio-library', () => ({ WebSocketWrapper: vi.fn() }));

const first = '/a/slt';
const second = '/b/slt';
const paths = [first, second];
function catalog(active = first, entries = paths) {
  return {
    active,
    installations: [active, ...entries.filter((path) => path !== active)].map(
      (path) => ({ path, missing: false, packageCount: 0 })
    ),
  };
}
function event(
  active = second,
  generation = 1,
  entries = paths
): ActiveInstallationChange {
  return { active, paths: entries, generation, instance: 'daemon-1' };
}
function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}
const response = (active = second, entries = paths) => ({
  data: { status: true, data: catalog(active, entries) },
});

beforeEach(() => {
  vi.resetAllMocks();
  stubBrowserStorage();
  setActivePinia(createPinia());
  route.path = '/settings/installations';
  route.name = 'settings-installations';
  useSettingsStore().applyInstallationCatalog(catalog());
  vi.mocked(api.get).mockImplementation(async (url) => {
    if (url === '/api/installations') return response();
    if (url === '/api/locate')
      return {
        data: {
          data: [
            { id: 'new-package', version: '1.0.0', path: `${second}/tool` },
          ],
        },
      };
    return { data: { data: [] } };
  });
});
afterEach(() => {
  vi.unstubAllGlobals();
  WebSocketManager.destroyInstance();
});

describe('active installation events with real stores and mocked HTTP', () => {
  it('normalizes creation order to active-first display order before coalescing', async () => {
    const third = '/c/slt';
    useSettingsStore().applyInstallationCatalog(
      catalog(second, [first, second, third])
    );
    await handleActiveInstallationChanged(
      event(second, 1, [first, second, third])
    );
    expect(api.get).not.toHaveBeenCalled();
    expect(useSettingsStore().installations.map((row) => row.path)).toEqual([
      second,
      first,
      third,
    ]);

    vi.mocked(api.get).mockResolvedValueOnce(
      response(second, [third, second, first])
    );
    await handleActiveInstallationChanged(
      event(second, 2, [third, second, first])
    );
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(api.get).toHaveBeenCalledWith('/api/installations');
    expect(useSettingsStore().installations.map((row) => row.path)).toEqual([
      second,
      third,
      first,
    ]);
    expect(useSettingsStore().activeInstallation).toBe(second);
  });

  it('refreshes the open package view for an inactive deletion while keeping active unchanged', async () => {
    route.path = '/packagemanager';
    route.name = 'update';
    vi.mocked(api.get).mockResolvedValueOnce(response(first, [first]));
    const packages = usePackageStore();
    const refresh = handleActiveInstallationChanged(event(first, 1, [first]));
    expect(packages.installationRefreshing).toBe(true);
    await refresh;
    expect(useSettingsStore().activeInstallation).toBe(first);
    expect(useSettingsStore().installations.map((row) => row.path)).toEqual([
      first,
    ]);
    for (const url of [
      '/api/installations',
      '/api/locate',
      '/api/locatesisdk',
      '/api/launch-items',
      '/api/update',
    ]) {
      expect(api.get).toHaveBeenCalledWith(url);
    }
    expect(packages.installationRefreshing).toBe(false);
    expect(packages.installationRefreshError).toBeNull();
  });

  it('keeps the refresh banner active throughout the catalog wait and package requests', async () => {
    route.path = '/packagemanager';
    route.name = 'update';
    const packages = usePackageStore();
    const pendingCatalog = deferred<ReturnType<typeof response>>();
    const pendingUpdates = deferred<{ data: { data: unknown[] } }>();
    const get = vi.mocked(api.get).getMockImplementation();
    if (!get) throw new Error('Expected the default HTTP mock');
    vi.mocked(api.get).mockImplementation((url, config) => {
      if (url === '/api/installations') return pendingCatalog.promise;
      if (url === '/api/update') return pendingUpdates.promise;
      return get(url, config);
    });

    expect(packages.installationRefreshing).toBe(false);
    const refresh = handleActiveInstallationChanged(event());
    expect(packages.installationRefreshing).toBe(true);
    await flushPromises();
    expect(api.get).not.toHaveBeenCalledWith('/api/update');
    expect(packages.installationRefreshing).toBe(true);

    pendingCatalog.resolve(response());
    await flushPromises();
    expect(api.get).toHaveBeenCalledWith('/api/update');
    expect(packages.locatePkgs.map((pkg) => pkg.id)).toEqual(['new-package']);
    expect(packages.installationRefreshing).toBe(true);

    pendingUpdates.resolve({ data: { data: [] } });
    await refresh;
    expect(packages.installationRefreshing).toBe(false);
  });

  it('keeps the banner active when an older package refresh finishes during a newer switch', async () => {
    route.path = '/packagemanager';
    route.name = 'update';
    const oldUpdates = deferred<{ data: { data: unknown[] } }>();
    const newUpdates = deferred<{ data: { data: unknown[] } }>();
    const get = vi.mocked(api.get).getMockImplementation();
    if (!get) throw new Error('Expected the default HTTP mock');
    let updateRequests = 0;
    vi.mocked(api.get).mockImplementation((url, config) => {
      if (url === '/api/installations') return Promise.resolve(response(first));
      if (url === '/api/update') {
        return ++updateRequests === 1 ? oldUpdates.promise : newUpdates.promise;
      }
      return get(url, config);
    });
    // Start with A selected and return B for the first catalog request.
    vi.mocked(api.get).mockResolvedValueOnce(response());
    const packages = usePackageStore();
    const initial = handleActiveInstallationChanged(event());
    await flushPromises();
    expect(updateRequests).toBe(1);
    const latest = handleActiveInstallationChanged(event(first, 2));
    oldUpdates.resolve({ data: { data: [] } });
    await flushPromises();
    expect(updateRequests).toBe(2);
    expect(packages.installationRefreshing).toBe(true);

    newUpdates.resolve({ data: { data: [] } });
    await Promise.all([initial, latest]);
    expect(packages.installationRefreshing).toBe(false);
    expect(useSettingsStore().activeInstallation).toBe(first);
  });

  it('clears the refresh banner and retains the error when a package request fails', async () => {
    route.path = '/packagemanager';
    route.name = 'update';
    const get = vi.mocked(api.get).getMockImplementation();
    if (!get) throw new Error('Expected the default HTTP mock');
    vi.mocked(api.get).mockImplementation((url, config) => {
      if (url === '/api/locate')
        return Promise.reject(new Error('Locate offline'));
      return get(url, config);
    });
    const packages = usePackageStore();
    const refresh = handleActiveInstallationChanged(event());
    expect(packages.installationRefreshing).toBe(true);
    await refresh;
    expect(packages.installationRefreshing).toBe(false);
    expect(packages.installationRefreshError).toContain('Could not refresh');
  });

  it('clears the banner if the refresh task rejects and can show it for the next event', async () => {
    const packages = usePackageStore();
    vi.spyOn(
      useSettingsStore(),
      'handleActiveInstallationChange'
    ).mockRejectedValueOnce(new Error('Unexpected catalog failure'));
    const refresh = handleActiveInstallationChanged(event());
    expect(packages.installationRefreshing).toBe(true);
    await expect(refresh).rejects.toThrow('Unexpected catalog failure');
    expect(packages.installationRefreshing).toBe(false);

    const next = handleActiveInstallationChanged(event(first, 2));
    expect(packages.installationRefreshing).toBe(true);
    await next;
    expect(packages.installationRefreshing).toBe(false);
  });

  it('routes the WebSocket event to catalog refresh and invalidates hidden package caches', async () => {
    const packages = usePackageStore();
    packages.locatePkgs = [{ id: 'old', version: '1.0.0' } as never];
    packages.updatesFetchedOnce = true;
    WebSocketManager.getInstance().installerSocketOnMessage(
      new MessageEvent('message', {
        data: JSON.stringify({
          type: 'active_installation_changed',
          data: event(),
        }),
      })
    );
    expect(packages.locatePkgs).toEqual([]);
    await flushPromises();
    expect(useSettingsStore().activeInstallation).toBe(second);
    expect(packages.updatesFetchedOnce).toBe(false);
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(api.get).toHaveBeenCalledWith('/api/installations');
  });

  it('refreshes the open installed-package view, SDKs, launch actions and updates', async () => {
    route.path = '/packagemanager';
    route.name = 'update';
    await handleActiveInstallationChanged(event());
    expect(usePackageStore().locatePkgs.map((pkg) => pkg.id)).toEqual([
      'new-package',
    ]);
    for (const url of [
      '/api/installations',
      '/api/locate',
      '/api/locatesisdk',
      '/api/launch-items',
      '/api/update',
    ]) {
      expect(api.get).toHaveBeenCalledWith(url);
    }
    expect(usePackageStore().installationRefreshError).toBeNull();
  });

  it.each([false, true])(
    'coalesces a local mutation event arriving before its %s committed response',
    async (partial) => {
      const pending = deferred<ReturnType<typeof response>>();
      vi.mocked(api.post).mockReturnValueOnce(pending.promise);
      const settings = useSettingsStore();
      const mutation = settings.setInstallation(second).catch(() => undefined);
      const refresh = handleActiveInstallationChanged(event());
      await flushPromises();
      expect(api.get).not.toHaveBeenCalled();
      if (partial) {
        pending.resolve({
          data: {
            ...response().data,
            status: false,
            error: {
              code: 'installation_post_commit_failure',
              message: 'Projection failed',
              committed: true,
            },
          },
        } as ReturnType<typeof response>);
      } else pending.resolve(response());
      await mutation;
      await refresh;
      expect(api.get).not.toHaveBeenCalled();
      expect(settings.activeInstallation).toBe(second);
      expect(settings.installationError?.committed ?? false).toBe(partial);
    }
  );

  it('coalesces an event arriving after the local response and ignores duplicate/older generations', async () => {
    vi.mocked(api.post).mockResolvedValueOnce(response());
    await useSettingsStore().setInstallation(second);
    await handleActiveInstallationChanged(event());
    const generation = usePackageStore().installationGeneration;
    await handleActiveInstallationChanged(event());
    await handleActiveInstallationChanged(event(first, 0));
    expect(api.get).not.toHaveBeenCalled();
    expect(usePackageStore().installationGeneration).toBe(generation);
    expect(usePackageStore().installationRefreshing).toBe(false);
  });

  it('refreshes when the active path matches but catalog entries differ', async () => {
    vi.mocked(api.get).mockResolvedValueOnce(response(first, [first]));
    await handleActiveInstallationChanged(event(first, 1, [first]));
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(useSettingsStore().installations).toHaveLength(1);
  });

  it('accepts a fresh daemon instance even when its generation is lower', async () => {
    await handleActiveInstallationChanged(event(second, 10));
    vi.mocked(api.get).mockResolvedValueOnce(response(first));
    await handleActiveInstallationChanged({
      ...event(first),
      instance: 'daemon-2',
    });
    expect(useSettingsStore().activeInstallation).toBe(first);
    expect(api.get).toHaveBeenCalledTimes(2);
  });

  it('ignores a stale catalog response after a newer event and reloads the latest snapshot', async () => {
    const pending = deferred<ReturnType<typeof response>>();
    vi.mocked(api.get)
      .mockReturnValueOnce(pending.promise)
      .mockResolvedValueOnce(response(first, [first]));
    const initial = handleActiveInstallationChanged(event());
    await flushPromises();
    const latest = handleActiveInstallationChanged(event(first, 2, [first]));
    pending.resolve(response());
    await initial;
    await latest;
    expect(useSettingsStore().activeInstallation).toBe(first);
    expect(useSettingsStore().installations).toHaveLength(1);
  });

  it('ignores an old package request finishing after invalidation', async () => {
    const pending = deferred<{ data: { data: unknown[] } }>();
    vi.mocked(api.get).mockReturnValueOnce(pending.promise);
    const packages = usePackageStore();
    const old = packages.getLocate();
    await handleActiveInstallationChanged(event());
    pending.resolve({ data: { data: [{ id: 'stale', version: '1.0.0' }] } });
    await old;
    expect(packages.locatePkgs).toEqual([]);
  });

  it('fetches a newer external catalog after a different local mutation finishes', async () => {
    const pending = deferred<ReturnType<typeof response>>();
    vi.mocked(api.post).mockReturnValueOnce(pending.promise);
    vi.mocked(api.get).mockResolvedValueOnce(response(first, [first]));
    const mutation = useSettingsStore().setInstallation(second);
    const refresh = handleActiveInstallationChanged(event(first, 1, [first]));
    pending.resolve(response());
    await mutation;
    await refresh;
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(useSettingsStore().activeInstallation).toBe(first);
    expect(useSettingsStore().installations).toHaveLength(1);
  });

  it('does not let old SDK, launch, or update requests refill invalidated caches', async () => {
    const sdk = deferred<{ data: { data: unknown[] } }>();
    const launch = deferred<{ data: { data: unknown[] } }>();
    const updates = deferred<{ data: { data: unknown[] } }>();
    vi.mocked(api.get)
      .mockReturnValueOnce(sdk.promise)
      .mockReturnValueOnce(launch.promise)
      .mockReturnValueOnce(updates.promise);
    const packages = usePackageStore();
    const pending = [
      packages.getLocateSiSDK(),
      packages.getLaunchItems(),
      packages.getUpdate(),
    ];
    await handleActiveInstallationChanged(event());
    sdk.resolve({ data: { data: [{ id: 'stale', extensions: [] }] } });
    launch.resolve({ data: { data: [{ launchId: 'stale' }] } });
    updates.resolve({ data: { data: [] } });
    await Promise.all(pending);
    expect(packages.locateSiSDKs).toEqual([]);
    expect(packages.launchItemsList).toEqual([]);
    expect(packages.updatesFetchedOnce).toBe(false);
  });

  it('preserves catalog/error recovery and displays package refresh failures for retry', async () => {
    route.path = '/packagemanager';
    route.name = 'package';
    vi.mocked(api.get).mockRejectedValueOnce(new Error('Catalog offline'));
    await handleActiveInstallationChanged(event());
    expect(useSettingsStore().activeInstallation).toBe(first);
    expect(useSettingsStore().installationError?.message).toBe(
      'Catalog offline'
    );
    vi.mocked(api.get).mockRejectedValueOnce(new Error('Locate offline'));
    await usePackageStore().refreshInstalledPackages();
    expect(usePackageStore().installationRefreshError).toContain(
      'Could not refresh'
    );
    await usePackageStore().refreshInstalledPackages();
    expect(usePackageStore().installationRefreshError).toBeNull();
  });
});
