/*******************************************************************************
 * @file
 * @brief Verify when location confirmation appears and how path input enables Continue.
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

import { flushPromises, mount, type VueWrapper } from '@vue/test-utils';
import { createPinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import ChooseInstallationLocationDialog from 'src/components/ChooseInstallationLocationDialog.vue';
import InstallationsPage from 'src/pages/settings/InstallationsPage.vue';
import { useSettingsStore } from 'src/stores/settings';
import { api } from 'src/boot/axios.js';
import type { InstallationCatalogResponse } from 'src/models/models';

vi.mock('src/boot/axios.js', () => ({ api: { get: vi.fn(), post: vi.fn() } }));
installQuasarPlugin();

const active = '/host/current/slt';

function catalog(
  overrides: Partial<InstallationCatalogResponse> = {}
): InstallationCatalogResponse {
  return {
    active,
    locationConfirmed: false,
    installations: [{ path: active, missing: false, packageCount: 0 }],
    ...overrides,
  };
}

function success(data = catalog()) {
  return { data: { status: true, data, error: null } };
}

function button(wrapper: VueWrapper, label: string, last = false) {
  const matches = wrapper
    .findAllComponents({ name: 'QBtn' })
    .filter((item) => item.props('label') === label);
  const result = matches[last ? matches.length - 1 : 0];
  if (!result) throw new Error(`Missing ${label} button`);
  return result;
}

function electronPicker(choose: () => Promise<string | null>) {
  window.electronAPI = {
    quitApp: vi.fn(),
    getAppVersion: vi.fn().mockResolvedValue('1.0.0'),
    openExternalUrl: vi.fn().mockResolvedValue({ success: true }),
    chooseInstallationDirectory: choose,
  };
}

async function mountDialog() {
  const pinia = createPinia();
  const store = useSettingsStore(pinia);
  const wrapper = mount(ChooseInstallationLocationDialog, {
    global: {
      plugins: [pinia],
      stubs: {
        QDialog: {
          props: ['modelValue'],
          template: '<div v-if="modelValue"><slot /></div>',
        },
      },
    },
  });
  await flushPromises();
  return { store, wrapper };
}

beforeEach(() => {
  vi.resetAllMocks();
  delete window.electronAPI;
});

describe('Choose Installation Directory dialog', () => {
  it('stays hidden when the location is already confirmed', async () => {
    vi.mocked(api.get).mockResolvedValue(
      success(catalog({ locationConfirmed: true }))
    );
    const { wrapper } = await mountDialog();
    expect(wrapper.text()).not.toContain('Choose Installation Directory');
    expect(api.post).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('shows for an existing catalog with a missing flag and prefills the active path', async () => {
    vi.mocked(api.get).mockResolvedValue(success());
    const { wrapper } = await mountDialog();
    expect(wrapper.text()).toContain('Choose Installation Directory');
    expect(wrapper.text()).toContain(active);
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      active
    );
    expect(
      wrapper.findAllComponents({ name: 'QBtn' }).some((item) =>
        item.props('label')?.startsWith('Browse')
      )
    ).toBe(false);
    wrapper.unmount();
  });

  it('disables Continue while Location is empty', async () => {
    vi.mocked(api.get).mockResolvedValue(success());
    const { wrapper } = await mountDialog();
    await wrapper.getComponent({ name: 'QInput' }).setValue('   ');
    expect(button(wrapper, 'Continue').props('disable')).toBe(true);
    await wrapper.getComponent({ name: 'QInput' }).setValue(active);
    expect(button(wrapper, 'Continue').props('disable')).toBe(false);
    wrapper.unmount();
  });

  it('shows Electron Browse and fills Location from the picker', async () => {
    electronPicker(vi.fn().mockResolvedValue('/picked/folder'));
    vi.mocked(api.get).mockResolvedValue(success());
    const { wrapper } = await mountDialog();
    expect(button(wrapper, 'Browse…').exists()).toBe(true);
    await button(wrapper, 'Browse…').trigger('click');
    await flushPromises();
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      '/picked/folder'
    );
    wrapper.unmount();
  });

  it('leaves Location unchanged when the Electron picker is cancelled', async () => {
    electronPicker(vi.fn().mockResolvedValue(null));
    vi.mocked(api.get).mockResolvedValue(success());
    const { wrapper } = await mountDialog();
    await wrapper.getComponent({ name: 'QInput' }).setValue('/typed');
    await button(wrapper, 'Browse…').trigger('click');
    await flushPromises();
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      '/typed'
    );
    wrapper.unmount();
  });

  it('confirms and closes when Continue keeps the active installation', async () => {
    vi.mocked(api.get).mockResolvedValue(success());
    vi.mocked(api.post).mockResolvedValue(
      success(catalog({ locationConfirmed: true }))
    );
    const { store, wrapper } = await mountDialog();
    await button(wrapper, 'Continue').trigger('click');
    await flushPromises();
    expect(api.post).toHaveBeenCalledWith(
      '/api/installations/confirm-location',
      { path: active }
    );
    expect(api.post).toHaveBeenCalledTimes(1);
    expect(store.locationConfirmed).toBe(true);
    expect(wrapper.text()).not.toContain('Choose Installation Directory');
    wrapper.unmount();
  });

  it('activates a known installation and closes without Setup new', async () => {
    const known = '/host/known/slt';
    vi.mocked(api.get).mockResolvedValue(
      success(
        catalog({
          installations: [
            { path: active, missing: false, packageCount: 0 },
            { path: known, missing: false, packageCount: 12 },
          ],
        })
      )
    );
    vi.mocked(api.post)
      .mockResolvedValueOnce(
        success(
          catalog({
            active: known,
            installations: [
              { path: known, missing: false, packageCount: 12 },
              { path: active, missing: false, packageCount: 0 },
            ],
          })
        )
      )
      .mockResolvedValueOnce(
        success(
          catalog({
            active: known,
            locationConfirmed: true,
            installations: [
              { path: known, missing: false, packageCount: 12 },
              { path: active, missing: false, packageCount: 0 },
            ],
          })
        )
      );
    const { store, wrapper } = await mountDialog();
    await wrapper.getComponent({ name: 'QInput' }).setValue(known);
    await button(wrapper, 'Continue').trigger('click');
    await flushPromises();
    expect(wrapper.text()).not.toContain('Setup new');
    expect(api.post).toHaveBeenNthCalledWith(1, '/api/installations/set', {
      path: known,
      stopRunning: false,
    });
    expect(api.post).toHaveBeenNthCalledWith(
      2,
      '/api/installations/confirm-location',
      { path: known }
    );
    expect(store.activeInstallation).toBe(known);
    expect(store.locationConfirmed).toBe(true);
    expect(wrapper.text()).not.toContain('Choose Installation Directory');
    wrapper.unmount();
  });

  it('opens Setup new, cancels without a request, then creates with stopRunning false', async () => {
    const destination = '/host/new';
    vi.mocked(api.get).mockResolvedValue(success());
    vi.mocked(api.post).mockResolvedValue(
      success(
        catalog({
          active: destination,
          locationConfirmed: true,
          installations: [{ path: destination, missing: false, packageCount: 0 }],
        })
      )
    );
    const { store, wrapper } = await mountDialog();
    await wrapper.getComponent({ name: 'QInput' }).setValue(destination);
    await button(wrapper, 'Continue').trigger('click');
    await flushPromises();
    expect(wrapper.text()).toContain(
      `A new, empty installation will be created at ${destination} and made active.`
    );
    expect(api.post).not.toHaveBeenCalled();

    await button(wrapper, 'Cancel').trigger('click');
    await flushPromises();
    expect(api.post).not.toHaveBeenCalled();
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      destination
    );

    await button(wrapper, 'Continue').trigger('click');
    await flushPromises();
    await button(wrapper, 'Setup new', true).trigger('click');
    await flushPromises();
    expect(api.post).toHaveBeenCalledTimes(1);
    expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
      path: destination,
      stopRunning: false,
      createOnly: true,
    });
    expect(store.locationConfirmed).toBe(true);
    expect(wrapper.text()).not.toContain('Choose Installation Directory');
    wrapper.unmount();
  });

  it.each([
    {
      name: 'validation error',
      error: {
        code: 'installation_validation_failed',
        message: 'Already registered; select its row',
      },
    },
    {
      name: 'running-process conflict',
      error: {
        code: 'installation_processes_running',
        message: 'Packages are still running',
        targetSltDir: active,
        running: [
          {
            id: 'tool',
            version: '1.0.0',
            path: '/pkg',
            processes: [{ pid: 42, name: 'tool.exe' }],
          },
        ],
      },
    },
  ])(
    'shows a $name popup then returns to the chooser with the active path',
    async ({ error }) => {
      vi.mocked(api.get).mockResolvedValue(success());
      vi.mocked(api.post).mockRejectedValue({
        response: { data: { status: false, data: null, error } },
      });
      const { wrapper } = await mountDialog();
      await wrapper.getComponent({ name: 'QInput' }).setValue('/host/new');
      await button(wrapper, 'Continue').trigger('click');
      await flushPromises();
      await button(wrapper, 'Setup new', true).trigger('click');
      await flushPromises();

      expect(wrapper.text()).toContain(error.message);
      expect(wrapper.text()).not.toContain('Stop and retry');
      expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
        path: '/host/new',
        stopRunning: false,
        createOnly: true,
      });

      await button(wrapper, 'OK').trigger('click');
      await flushPromises();
      expect(wrapper.text()).toContain('Choose Installation Directory');
      expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
        active
      );
      expect(
        vi.mocked(api.post).mock.calls.every(
          ([, body]) =>
            !body ||
            typeof body !== 'object' ||
            (body as { stopRunning?: boolean }).stopRunning !== true
        )
      ).toBe(true);
      wrapper.unmount();
    }
  );

  it('shows Retry when the installation list fails to load', async () => {
    vi.mocked(api.get).mockRejectedValue(new Error('Offline'));
    const { wrapper } = await mountDialog();
    expect(wrapper.text()).toContain('Offline');
    expect(button(wrapper, 'Retry').exists()).toBe(true);
    expect(
      wrapper
        .findAllComponents({ name: 'QBtn' })
        .some((item) => item.props('label') === 'Continue')
    ).toBe(false);

    vi.mocked(api.get).mockResolvedValue(success());
    await button(wrapper, 'Retry').trigger('click');
    await flushPromises();
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      active
    );
    wrapper.unmount();
  });

  it('keeps Stop and retry on Installation Directory for Setup new conflicts', async () => {
    const pinia = createPinia();
    const store = useSettingsStore(pinia);
    store.activeInstallation = active;
    store.applyInstallationCatalog(catalog());
    const wrapper = mount(InstallationsPage, {
      global: {
        plugins: [pinia],
        stubs: {
          QDialog: {
            props: ['modelValue'],
            template: '<div v-if="modelValue"><slot /></div>',
          },
        },
      },
    });
    await wrapper.getComponent({ name: 'QInput' }).setValue('/host/new');
    await button(wrapper, 'Setup new').trigger('click');
    await flushPromises();
    vi.mocked(api.post).mockRejectedValue({
      response: {
        data: {
          status: false,
          data: null,
          error: {
            code: 'installation_processes_running',
            message: 'Packages are still running',
            targetSltDir: active,
            running: [],
          },
        },
      },
    });
    await button(wrapper, 'Setup new', true).trigger('click');
    await flushPromises();
    expect(wrapper.text()).toContain('Stop and retry');
    expect(button(wrapper, 'Stop and retry').exists()).toBe(true);
    wrapper.unmount();
  });

  it.each([
    {
      activePath: '/host/current/slt',
      input: '  /host/new  ',
      destination: '/host/new',
    },
    {
      activePath: '/host/current/slt',
      input: '/host/new/',
      destination: '/host/new',
    },
    {
      activePath: 'C:\\old\\slt',
      input: '  D:\\Kits\\blah  ',
      destination: 'D:\\Kits\\blah',
    },
    {
      activePath: 'C:\\old\\slt',
      input: 'D:\\Kits\\blah\\',
      destination: 'D:\\Kits\\blah',
    },
    {
      activePath: 'C:\\old\\slt',
      input: 'D:\\Kits\\slt',
      destination: 'D:\\Kits\\slt',
    },
  ])(
    'uses path as-is for Setup new: $input -> $destination',
    async ({ activePath, input, destination }) => {
      vi.mocked(api.get).mockResolvedValue(
        success(
          catalog({
            active: activePath,
            installations: [
              { path: activePath, missing: false, packageCount: 0 },
            ],
          })
        )
      );
      vi.mocked(api.post).mockResolvedValue(
        success(
          catalog({
            active: destination,
            locationConfirmed: true,
            installations: [
              { path: destination, missing: false, packageCount: 0 },
            ],
          })
        )
      );
      const { wrapper } = await mountDialog();
      await wrapper.getComponent({ name: 'QInput' }).setValue(input);
      await button(wrapper, 'Continue').trigger('click');
      await flushPromises();
      expect(wrapper.text()).toContain(
        `A new, empty installation will be created at ${destination} and made active.`
      );
      await button(wrapper, 'Setup new', true).trigger('click');
      await flushPromises();
      expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
        path: destination,
        stopRunning: false,
        createOnly: true,
      });
      wrapper.unmount();
    }
  );
});
