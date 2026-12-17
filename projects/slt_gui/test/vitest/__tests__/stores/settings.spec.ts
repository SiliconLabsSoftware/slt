/*******************************************************************************
 * @file
 * @brief Verify catalog mutations, count mapping, and recovery from refresh failures.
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

import { createPinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { useSettingsStore } from 'src/stores/settings';
import { api } from 'src/boot/axios.js';
import type { InstallationCatalogResponse } from 'src/models/models';

vi.mock('src/boot/axios.js', () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn() },
}));

const initial: InstallationCatalogResponse = {
  active: '/old/slt',
  installations: [
    { path: '/old/slt', missing: false, packageCount: 0 },
    { path: '/other/slt', missing: false },
    { path: '/missing/slt', missing: true },
  ],
};
const committed: InstallationCatalogResponse = {
  active: '/other/slt',
  installations: [{ path: '/other/slt', missing: false, packageCount: 3 }],
};
const success = (data = initial) => ({
  data: { status: true, data, error: null },
});
function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

beforeEach(() => vi.resetAllMocks());

describe('Settings store installation transport', () => {
  it.each([false, true])(
    'creates through the set endpoint with createOnly and stopRunning=%s',
    async (stopRunning) => {
      vi.mocked(api.post).mockResolvedValue(success(committed));
      const store = useSettingsStore(createPinia());
      store.applyInstallationCatalog(initial);
      await store.createInstallation('/new/slt', stopRunning);
      expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
        path: '/new/slt',
        stopRunning,
        createOnly: true,
      });
      expect(store.activeInstallation).toBe(committed.active);
      expect(store.installationBusy).toBe(false);
    }
  );

  it('retains catalog and registration error when creation is rejected', async () => {
    const error = {
      code: 'installation_validation_failed',
      message: 'Already registered; select its row',
    };
    vi.mocked(api.post).mockRejectedValue({
      response: { data: { status: false, data: null, error } },
    });
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);
    await expect(store.createInstallation('/other/slt')).rejects.toEqual(error);
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.installations).toHaveLength(initial.installations.length);
    expect(store.installationError).toEqual(error);
    expect(store.installationBusy).toBe(false);
  });

  it('loads and maps zero and unavailable counts without changing server order', async () => {
    vi.mocked(api.get).mockResolvedValue(success());
    const store = useSettingsStore(createPinia());
    await store.fetchInstallations();
    expect(api.get).toHaveBeenCalledWith('/api/installations');
    expect(
      store.installations.map((row) => [row.path, row.active, row.packageCount])
    ).toEqual([
      ['/old/slt', true, 0],
      ['/other/slt', false, null],
      ['/missing/slt', false, null],
    ]);
    expect(store.installations[2].missing).toBe(true);
    expect(store.installationBusy).toBe(false);
  });

  it('keeps the last catalog during refresh and after a network error, then recovers', async () => {
    const response = deferred<ReturnType<typeof success>>();
    vi.mocked(api.get)
      .mockReturnValueOnce(response.promise)
      .mockRejectedValueOnce(new Error('Offline'))
      .mockResolvedValueOnce(success(committed));
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);
    const refreshing = store.fetchInstallations();
    expect(store.installationLoading).toBe(true);
    expect(store.installations).toHaveLength(3);
    response.resolve(success());
    await refreshing;
    expect(await store.fetchInstallations()).toBeNull();
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.installations).toHaveLength(3);
    expect(store.installationError?.message).toBe('Offline');
    await store.fetchInstallations();
    expect(store.activeInstallation).toBe(committed.active);
    expect(store.installationError).toBeNull();
  });

  it('fetchAll loads installations only and exposes loading until the catalog arrives', async () => {
    const response = deferred<ReturnType<typeof success>>();
    vi.mocked(api.get).mockImplementation((url) => {
      if (url === '/api/installations') return response.promise;
      return Promise.reject(new Error('Remotes unsupported'));
    });
    const store = useSettingsStore(createPinia());
    const loading = store.fetchAll();
    expect(store.loading).toBe(true);
    expect(store.installationLoading).toBe(true);
    expect(store.installations).toHaveLength(0);
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(api.get).toHaveBeenCalledWith('/api/installations');
    response.resolve(success());
    await loading;
    expect(store.remoteError).toBeNull();
    expect(store.installationError).toBeNull();
    expect(store.error).toBeNull();
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.loading).toBe(false);
    expect(store.installationLoading).toBe(false);
    expect(api.put).not.toHaveBeenCalled();
  });

  it('clears loading after a failed fetchAll and retries without remotes requests', async () => {
    vi.mocked(api.get)
      .mockRejectedValueOnce(new Error('Catalog unavailable'))
      .mockResolvedValueOnce(success());
    const store = useSettingsStore(createPinia());
    await store.fetchAll();
    expect(store.loading).toBe(false);
    expect(store.installationLoading).toBe(false);
    expect(store.installationError?.message).toBe('Catalog unavailable');
    expect(store.installations).toHaveLength(0);
    expect(store.remoteError).toBeNull();
    expect(store.error).toBeNull();
    await store.fetchAll();
    expect(store.installationError).toBeNull();
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.loading).toBe(false);
    expect(store.installationLoading).toBe(false);
    expect(api.get).toHaveBeenCalledTimes(2);
    expect(
      vi
        .mocked(api.get)
        .mock.calls.every(([url]) => url === '/api/installations')
    ).toBe(true);
    expect(api.put).not.toHaveBeenCalled();
  });

  it.each(['set', 'delete'] as const)(
    'submits %s with explicit authorization and applies the response',
    async (kind) => {
      vi.mocked(api.post).mockResolvedValue(success(committed));
      const store = useSettingsStore(createPinia());
      store.applyInstallationCatalog(initial);
      await store.mutateInstallation(kind, '/other/slt', true);
      expect(api.post).toHaveBeenCalledWith(`/api/installations/${kind}`, {
        path: '/other/slt',
        stopRunning: true,
      });
      expect(store.activeInstallation).toBe(committed.active);
      expect(store.installations).toHaveLength(1);
      expect(store.installationMutation).toBeNull();
    }
  );

  it('prevents concurrent mutations and does not update the catalog optimistically', async () => {
    const response = deferred<ReturnType<typeof success>>();
    vi.mocked(api.post).mockReturnValue(response.promise);
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);
    const pending = store.setInstallation('/other/slt');
    expect(store.installationMutation).toBe('set');
    expect(store.activeInstallation).toBe(initial.active);
    await expect(store.deleteInstallation('/old/slt')).rejects.toMatchObject({
      code: 'installation_operation_in_progress',
    });
    expect(api.post).toHaveBeenCalledTimes(1);
    expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
      path: '/other/slt',
      stopRunning: false,
    });
    response.resolve(success(committed));
    await pending;
    expect(store.installationBusy).toBe(false);
    expect(store.installationError).toBeNull();
  });

  it.each([
    'installation_validation_failed',
    'installation_processes_running',
    'installation_operation_failed',
  ])('preserves the catalog and structured %s error', async (code) => {
    const error = {
      code,
      message: 'Operation failed',
      targetSltDir: '/old/slt',
      running: [
        {
          id: 'test',
          version: '1',
          path: '/old/slt/test',
          processes: [{ name: 'test', pid: 12 }],
        },
      ],
    };
    vi.mocked(api.post).mockRejectedValue({
      response: { data: { status: false, data: null, error } },
    });
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);
    await expect(store.deleteInstallation('/old/slt')).rejects.toEqual(error);
    expect(store.installationError).toEqual(error);
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.installations).toHaveLength(3);
    expect(store.installationBusy).toBe(false);
  });

  it.each(['set', 'delete'] as const)(
    'applies committed %s failure data while retaining its error',
    async (kind) => {
      const error = {
        code: 'installation_post_commit_failure',
        message: 'Projection failed',
        committed: true,
      };
      vi.mocked(api.post).mockRejectedValue({
        response: { data: { status: false, data: committed, error } },
      });
      const store = useSettingsStore(createPinia());
      store.applyInstallationCatalog(initial);
      await expect(
        store.mutateInstallation(kind, '/other/slt', false)
      ).rejects.toEqual(error);
      expect(store.activeInstallation).toBe(committed.active);
      expect(store.installations).toHaveLength(1);
      expect(store.installationError).toEqual(error);
      expect(api.post).toHaveBeenCalledTimes(1);
      expect(store.installationBusy).toBe(false);
    }
  );

  it.each([
    null,
    { status: true, data: null },
    {
      status: false,
      data: null,
      error: { code: 'bad_response', message: 'Rejected' },
    },
  ])(
    'rejects an invalid mutation response without replacing the last catalog: %j',
    async (data) => {
      vi.mocked(api.post).mockResolvedValue({ data });
      const store = useSettingsStore(createPinia());
      store.applyInstallationCatalog(initial);
      await expect(store.setInstallation('/other/slt')).rejects.toBeDefined();
      expect(store.activeInstallation).toBe(initial.active);
      expect(store.installationBusy).toBe(false);
      expect(store.installationError).not.toBeNull();
    }
  );

  it('reports reset errors separately without erasing the installation catalog', async () => {
    vi.mocked(api.post).mockRejectedValue(new Error('Reset unsupported'));
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);
    await expect(store.resetToDefaults()).rejects.toThrow('Reset unsupported');
    expect(store.error).toBe('Reset unsupported');
    expect(store.installationError).toBeNull();
    expect(store.installations).toHaveLength(3);
  });
});

describe('Settings store locationConfirmed', () => {
  it.each([
    { name: 'absent', catalog: initial, expected: false },
    {
      name: 'false',
      catalog: { ...initial, locationConfirmed: false },
      expected: false,
    },
    {
      name: 'true',
      catalog: { ...initial, locationConfirmed: true },
      expected: true,
    },
  ])('maps $name flag from the catalog response', ({ catalog, expected }) => {
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(catalog);
    expect(store.locationConfirmed).toBe(expected);
  });

  it('confirms the active path and stores true from the response', async () => {
    const confirmed: InstallationCatalogResponse = {
      ...initial,
      locationConfirmed: true,
    };
    vi.mocked(api.post).mockResolvedValue(success(confirmed));
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);
    expect(store.locationConfirmed).toBe(false);

    await store.confirmInstallationLocation(initial.active);

    expect(api.post).toHaveBeenCalledWith(
      '/api/installations/confirm-location',
      { path: initial.active }
    );
    expect(api.post).toHaveBeenCalledTimes(1);
    expect(store.locationConfirmed).toBe(true);
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.installationError).toBeNull();
    expect(store.installationBusy).toBe(false);
  });

  it('keeps locationConfirmed false after a failed confirm', async () => {
    const error = {
      code: 'installation_validation_failed',
      message: 'not the active installation',
    };
    vi.mocked(api.post).mockRejectedValue({
      response: { data: { status: false, data: null, error } },
    });
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);

    await expect(
      store.confirmInstallationLocation('/other/slt')
    ).rejects.toEqual(error);
    expect(store.locationConfirmed).toBe(false);
    expect(store.installationError).toEqual(error);
    expect(store.activeInstallation).toBe(initial.active);
    expect(store.installationBusy).toBe(false);
  });

  it('stores locationConfirmed from a successful create response', async () => {
    const created: InstallationCatalogResponse = {
      ...committed,
      locationConfirmed: true,
    };
    vi.mocked(api.post).mockResolvedValue(success(created));
    const store = useSettingsStore(createPinia());
    store.applyInstallationCatalog(initial);

    await store.createInstallation('/new/slt');

    expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
      path: '/new/slt',
      stopRunning: false,
      createOnly: true,
    });
    expect(store.locationConfirmed).toBe(true);
    expect(store.activeInstallation).toBe(created.active);
  });
});
