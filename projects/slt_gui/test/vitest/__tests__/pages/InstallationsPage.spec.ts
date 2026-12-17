/*******************************************************************************
 * @file
 * @brief Verify catalog ordering, directory states, and recovery from refresh failures.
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
import InstallationsPage from 'src/pages/settings/InstallationsPage.vue';
import { useSettingsStore } from 'src/stores/settings';
import { api } from 'src/boot/axios.js';

vi.mock('src/boot/axios.js', () => ({ api: { get: vi.fn(), post: vi.fn() } }));
installQuasarPlugin();

function button(wrapper: VueWrapper, label: string, last = false) {
  const matches = wrapper
    .findAllComponents({ name: 'QBtn' })
    .filter((item) => item.props('label') === label);
  const result = matches[last ? matches.length - 1 : 0];
  if (!result) throw new Error(`Missing ${label} button`);
  return result;
}

function mountPage() {
  const pinia = createPinia();
  const store = useSettingsStore(pinia);
  store.activeInstallation = '/host/current';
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
  return { store, wrapper };
}

function electronPicker(choose: () => Promise<string | null>) {
  window.electronAPI = {
    quitApp: vi.fn(),
    getAppVersion: vi.fn().mockResolvedValue('1.0.0'),
    openExternalUrl: vi.fn().mockResolvedValue({ success: true }),
    chooseInstallationDirectory: choose,
  };
}

beforeEach(() => {
  vi.resetAllMocks();
  delete window.electronAPI;
});

describe('Installation Directory', () => {
  it.each([
    {
      active: 'C:\\old\\slt',
      input: '  D:\\Kits  ',
      destination: 'D:\\Kits',
    },
    {
      active: 'C:\\old\\slt',
      input: 'D:\\Kits\\slt\\',
      destination: 'D:\\Kits\\slt',
    },
    {
      active: 'C:\\old\\slt',
      input: 'D:/Kits/SLT/',
      destination: 'D:/Kits/SLT',
    },
    {
      active: '/home/old/slt',
      input: '/home/New Kit',
      destination: '/home/New Kit',
    },
    {
      active: '/home/old/slt',
      input: '/home/New Kit/slt/',
      destination: '/home/New Kit/slt',
    },
    {
      active: '/Users/old/slt',
      input: '/Users/New Kit/SLT',
      destination: '/Users/New Kit/SLT',
    },
  ])(
    'confirms and submits $input as $destination using the daemon path style',
    async ({ active, input, destination }) => {
      vi.mocked(api.post).mockResolvedValue({
        data: { status: true, data: catalog(destination, [destination]) },
      });
      const { store, wrapper } = mountPage();
      store.activeInstallation = active;
      try {
        await wrapper.getComponent({ name: 'QInput' }).setValue(input);
        await button(wrapper, 'Setup new').trigger('click');
        await flushPromises();
        expect(
          wrapper.findAll('.confirmation-path').map((path) => path.text())
        ).toContain(destination);
        expect(wrapper.text().replace(/\s+/g, ' ')).toContain(
          `A new, empty installation will be created at ${destination} and made active. Do you want to proceed?`
        );
        const pathLengthNote =
          'Warning: Note that on Windows, tools may have path length limitations.';
        if (/^[a-z]:[\\/]/i.test(active)) {
          expect(wrapper.text().replace(/\s+/g, ' ')).toContain(pathLengthNote);
        } else {
          expect(wrapper.text()).not.toContain(pathLengthNote);
        }
        expect(button(wrapper, 'Cancel').exists()).toBe(true);
        expect(api.get).not.toHaveBeenCalled();
        expect(api.post).not.toHaveBeenCalled();
        await button(wrapper, 'Setup new', true).trigger('click');
        await flushPromises();
        expect(api.post).toHaveBeenCalledTimes(1);
        expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
          path: destination,
          stopRunning: false,
          createOnly: true,
        });
        expect(store.activeInstallation).toBe(destination);
      } finally {
        wrapper.unmount();
      }
    }
  );

  it('renders the server catalog order, active marker, counts and missing states', async () => {
    vi.mocked(api.get).mockResolvedValue({
      data: {
        status: true,
        data: {
          active: '/active/slt',
          installations: [
            { path: '/active/slt', missing: false, packageCount: 1 },
            { path: '/empty/slt', missing: false, packageCount: 0 },
            { path: '/unreadable/slt', missing: false },
            { path: '/missing/slt', missing: true },
          ],
        },
      },
    });
    const { store, wrapper } = mountPage();
    await store.fetchInstallations();
    await flushPromises();
    const rows = wrapper.findAll('.installation-row');
    expect(rows.map((row) => row.get('.installation-path').text())).toEqual([
      '/active/slt',
      '/empty/slt',
      '/unreadable/slt',
      '/missing/slt',
    ]);
    expect(rows[0].text()).toContain('(Active)');
    expect(rows[0].text()).toContain('1 package installed.');
    expect(rows[1].text()).toContain('0 packages installed.');
    expect(rows[2].text()).toContain('Package count unavailable.');
    expect(rows[3].text()).toContain('Not found on disk.');
    expect(rows[3].text()).toContain('(missing)');
    const radios = wrapper.findAllComponents({ name: 'QRadio' });
    expect(radios[0].props('disable')).toBe(true);
    expect(radios[1].props('disable')).toBe(false);
    expect(radios[3].props('disable')).toBe(true);
    expect(api.post).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('shows initial loading, retains rows during refresh failure, and recovers through Retry refresh', async () => {
    let finish!: (value: unknown) => void;
    vi.mocked(api.get)
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            finish = resolve;
          })
      )
      .mockRejectedValueOnce(new Error('Refresh offline'))
      .mockResolvedValueOnce({
        data: { status: true, data: catalog(other, [other]) },
      });
    const { store, wrapper } = mountPage();
    const loading = store.fetchInstallations();
    await flushPromises();
    expect(wrapper.text()).toContain('Loading installations');
    expect(button(wrapper, 'Setup new').props('disable')).toBe(true);
    finish({ data: { status: true, data: catalog() } });
    await loading;
    await store.fetchInstallations();
    await flushPromises();
    expect(wrapper.findAll('.installation-row')).toHaveLength(2);
    expect(wrapper.text()).toContain('Refresh offline');
    await button(wrapper, 'Retry refresh').trigger('click');
    await flushPromises();
    expect(wrapper.findAll('.installation-row')).toHaveLength(1);
    expect(wrapper.text()).not.toContain('Refresh offline');
    expect(store.activeInstallation).toBe(other);
    wrapper.unmount();
  });

  it('shows only the error banner on initial failure and recovers through its retry', async () => {
    vi.mocked(api.get)
      .mockRejectedValueOnce(new Error('Catalog unavailable'))
      .mockResolvedValueOnce({ data: { status: true, data: catalog() } });
    const { store, wrapper } = mountPage();
    await store.fetchInstallations();
    await flushPromises();
    expect(wrapper.get('.installation-error').text()).toContain(
      'Catalog unavailable'
    );
    expect(wrapper.find('.installation-state').exists()).toBe(false);
    expect(wrapper.find('.installation-list').exists()).toBe(false);
    expect(wrapper.text()).not.toContain('No installations were returned.');
    const retries = wrapper
      .findAllComponents({ name: 'QBtn' })
      .filter((item) =>
        ['Retry', 'Retry refresh'].includes(item.props('label'))
      );
    expect(retries).toHaveLength(1);
    expect(retries[0].props('label')).toBe('Retry refresh');
    await retries[0].trigger('click');
    await flushPromises();
    expect(wrapper.find('.installation-error').exists()).toBe(false);
    expect(wrapper.findAll('.installation-row')).toHaveLength(2);
    expect(api.get).toHaveBeenCalledTimes(2);
    wrapper.unmount();
  });

  it('renders an empty result with a working retry action', async () => {
    vi.mocked(api.get)
      .mockResolvedValueOnce({
        data: { status: true, data: { active: '', installations: [] } },
      })
      .mockResolvedValueOnce({ data: { status: true, data: catalog() } });
    const { store, wrapper } = mountPage();
    await store.fetchInstallations();
    await flushPromises();
    expect(wrapper.text()).toContain('No installations were returned.');
    await button(wrapper, 'Retry').trigger('click');
    await flushPromises();
    expect(wrapper.findAll('.installation-row')).toHaveLength(2);
    wrapper.unmount();
  });

  it('retains manual input and the catalog after validation fails', async () => {
    vi.mocked(api.post).mockRejectedValue({
      response: {
        data: {
          status: false,
          data: null,
          error: {
            code: 'installation_validation_failed',
            message: 'Installation overlaps an existing path',
          },
        },
      },
    });
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog());
    await requestOperation(wrapper, 'add');
    await button(wrapper, 'Setup new', true).trigger('click');
    await flushPromises();
    expect(wrapper.text()).toContain('Installation overlaps an existing path');
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      other
    );
    expect(button(wrapper, 'Setup new').props('disable')).toBe(false);
    expect(store.activeInstallation).toBe(current);
    wrapper.unmount();
  });

  it.each(['set', 'add'] as const)(
    'shows committed %s errors with the returned active state',
    async (kind) => {
      vi.mocked(api.post).mockRejectedValue({
        response: {
          data: {
            status: false,
            data: catalog(other),
            error: {
              code: 'installation_post_commit_failure',
              message: 'Shortcut reconciliation failed',
              committed: true,
            },
          },
        },
      });
      const { store, wrapper } = mountPage();
      store.applyInstallationCatalog(catalog());
      await requestOperation(wrapper, kind);
      await button(
        wrapper,
        kind === 'set' ? 'Switch' : 'Setup new',
        true
      ).trigger('click');
      await flushPromises();
      expect(store.activeInstallation).toBe(other);
      expect(wrapper.text()).toContain('The change was committed');
      expect(wrapper.text()).toContain('Shortcut reconciliation failed');
      expect(wrapper.text()).not.toContain('Packages are running');
      expect(api.post).toHaveBeenCalledTimes(1);
      if (kind === 'add')
        expect(
          wrapper.getComponent({ name: 'QInput' }).props('modelValue')
        ).toBe('');
      wrapper.unmount();
    }
  );

  it('blocks duplicate native picker requests and mutation until selection completes', async () => {
    let choosePath!: (path: string) => void;
    const choose = vi.fn(
      () =>
        new Promise<string>((resolve) => {
          choosePath = resolve;
        })
    );
    electronPicker(choose);
    const { wrapper } = mountPage();
    await wrapper.getComponent({ name: 'QInput' }).setValue('/typed');
    await button(wrapper, 'Browse…').trigger('click');
    expect(button(wrapper, 'Browse…').props('disable')).toBe(true);
    expect(button(wrapper, 'Setup new').props('disable')).toBe(true);
    button(wrapper, 'Browse…').vm.$emit('click');
    expect(choose).toHaveBeenCalledTimes(1);
    choosePath('/chosen');
    await flushPromises();
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      '/chosen'
    );
    expect(api.post).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  const current = '/host/current/slt';
  const other = '/host/other/slt';
  function catalog(active = current, paths = [current, other]) {
    return {
      active,
      installations: paths.map((path) => ({
        path,
        missing: false,
        packageCount: 0,
      })),
    };
  }

  function conflict(pid = 123) {
    return {
      response: {
        data: {
          status: false,
          data: null,
          error: {
            code: 'installation_processes_running',
            message: 'Installation packages are running',
            targetSltDir: current,
            running: [
              {
                id: 'studio',
                version: '1.0',
                path: `${current}/studio`,
                processes: [{ pid, name: 'studio-process' }],
              },
            ],
          },
        },
      },
    };
  }

  async function requestOperation(
    wrapper: VueWrapper,
    kind: 'set' | 'add' | 'delete'
  ) {
    await flushPromises();
    if (kind === 'set') {
      wrapper
        .findAllComponents({ name: 'QRadio' })[1]
        .vm.$emit('update:modelValue', other);
    } else if (kind === 'add') {
      await wrapper.getComponent({ name: 'QInput' }).setValue(other);
      await button(wrapper, 'Setup new').trigger('click');
    } else {
      await wrapper.get(`[aria-label="Remove ${other}"]`).trigger('click');
    }
    await flushPromises();
  }

  it.each(['set', 'add', 'delete'] as const)(
    'cancels %s before any mutation request',
    async (kind) => {
      const { store, wrapper } = mountPage();
      store.applyInstallationCatalog(catalog());
      await requestOperation(wrapper, kind);
      if (kind === 'delete') {
        expect(wrapper.text()).toContain(
          'The active installation stays unchanged'
        );
      }
      await button(wrapper, 'Cancel').trigger('click');
      expect(api.post).not.toHaveBeenCalled();
      expect(store.activeInstallation).toBe(current);
      expect(wrapper.text()).not.toContain('Do you want to proceed?');
      wrapper.unmount();
    }
  );

  it.each(['set', 'add', 'delete'] as const)(
    'retries the original %s path only after explicit stop authorization',
    async (kind) => {
      vi.mocked(api.post)
        .mockRejectedValueOnce(conflict())
        .mockRejectedValueOnce(conflict(456))
        .mockResolvedValueOnce({
          data: { status: true, data: catalog(other, [other]) },
        });
      const { store, wrapper } = mountPage();
      store.applyInstallationCatalog(catalog());
      await requestOperation(wrapper, kind);
      expect(api.post).not.toHaveBeenCalled();
      await button(
        wrapper,
        kind === 'delete' ? 'Remove' : kind === 'set' ? 'Switch' : 'Setup new',
        true
      ).trigger('click');
      await flushPromises();
      const endpoint = `/api/installations/${
        kind === 'delete' ? 'delete' : 'set'
      }`;
      expect(api.post).toHaveBeenNthCalledWith(1, endpoint, {
        path: other,
        stopRunning: false,
        ...(kind === 'add' ? { createOnly: true } : {}),
      });
      expect(store.activeInstallation).toBe(current);
      expect(store.installations).toHaveLength(2);
      expect(wrapper.text()).toContain('studio/1.0');
      expect(wrapper.text()).toContain('studio-process (PID 123)');
      expect(wrapper.text()).toContain('Packages are running');
      expect(wrapper.find('.installation-error').exists()).toBe(false);
      expect(wrapper.text()).not.toContain('Retry refresh');
      expect(wrapper.text()).toContain(`${current}/studio`);
      await button(wrapper, 'Stop and retry').trigger('click');
      await flushPromises();
      expect(api.post).toHaveBeenNthCalledWith(2, endpoint, {
        path: other,
        stopRunning: true,
        ...(kind === 'add' ? { createOnly: true } : {}),
      });
      expect(wrapper.text()).toContain('studio-process (PID 456)');
      expect(wrapper.find('.installation-error').exists()).toBe(false);
      expect(wrapper.text()).not.toContain('Retry refresh');
      expect(store.activeInstallation).toBe(current);
      expect(api.post).toHaveBeenCalledTimes(2);
      await button(wrapper, 'Stop and retry').trigger('click');
      await flushPromises();
      expect(api.post).toHaveBeenCalledTimes(3);
      expect(store.activeInstallation).toBe(other);
      expect(store.installations).toHaveLength(1);
      expect(wrapper.text()).not.toContain('Packages are running');
      wrapper.unmount();
    }
  );

  it('keeps committed process errors visible in the banner', async () => {
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog());
    store.installationError = {
      code: 'installation_processes_running',
      message: 'A follow-up operation needs attention',
      committed: true,
    };
    await flushPromises();
    expect(wrapper.get('.installation-error').text()).toContain(
      'A follow-up operation needs attention'
    );
    expect(wrapper.text()).toContain('The change was committed');
    expect(wrapper.text()).not.toContain('Packages are running');
    wrapper.unmount();
  });

  it('cancels a process conflict without retrying', async () => {
    vi.mocked(api.post).mockRejectedValueOnce(conflict());
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog());
    await requestOperation(wrapper, 'delete');
    await button(wrapper, 'Remove').trigger('click');
    await flushPromises();
    await button(wrapper, 'Cancel').trigger('click');
    expect(api.post).toHaveBeenCalledTimes(1);
    expect(store.installations).toHaveLength(2);
    expect(wrapper.text()).not.toContain('Packages are running');
    expect(wrapper.find('.installation-error').exists()).toBe(false);
    expect(wrapper.text()).not.toContain('Retry refresh');
    wrapper.unmount();
  });

  it('blocks duplicate retry and cancellation while the authorized request is pending', async () => {
    let complete!: (value: unknown) => void;
    vi.mocked(api.post)
      .mockRejectedValueOnce(conflict())
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            complete = resolve;
          })
      );
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog());
    await requestOperation(wrapper, 'delete');
    await button(wrapper, 'Remove').trigger('click');
    await flushPromises();
    await button(wrapper, 'Stop and retry').trigger('click');
    expect(store.installationBusy).toBe(true);
    expect(button(wrapper, 'Cancel').props('disable')).toBe(true);
    expect(button(wrapper, 'Stop and retry').props('disable')).toBe(true);
    // Even a direct event cannot submit a second request while Core is busy.
    button(wrapper, 'Stop and retry').vm.$emit('click');
    expect(api.post).toHaveBeenCalledTimes(2);
    complete({ data: { status: true, data: catalog(current, [current]) } });
    await flushPromises();
    expect(store.installationBusy).toBe(false);
    expect(store.installations.map((item) => item.path)).toEqual([current]);
    expect(wrapper.text()).not.toContain('Packages are running');
    wrapper.unmount();
  });

  it('keeps the catalog unchanged on an ordinary retry failure', async () => {
    vi.mocked(api.post)
      .mockRejectedValueOnce(conflict())
      .mockRejectedValueOnce({
        response: {
          data: {
            status: false,
            data: null,
            error: {
              code: 'installation_operation_failed',
              message: 'Could not stop process',
            },
          },
        },
      });
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog());
    await requestOperation(wrapper, 'delete');
    await button(wrapper, 'Remove').trigger('click');
    await flushPromises();
    await button(wrapper, 'Stop and retry').trigger('click');
    await flushPromises();
    expect(store.activeInstallation).toBe(current);
    expect(store.installations).toHaveLength(2);
    expect(wrapper.text()).toContain('Could not stop process');
    expect(wrapper.get('.installation-error').text()).toContain(
      'Could not stop process'
    );
    expect(wrapper.text()).not.toContain('Packages are running');
    expect(api.post).toHaveBeenCalledTimes(2);
    wrapper.unmount();
  });

  it('applies committed delete state and reports partial failure without retrying', async () => {
    vi.mocked(api.post).mockRejectedValueOnce({
      response: {
        data: {
          status: false,
          data: catalog(other, [other]),
          error: {
            code: 'installation_post_commit_failure',
            message: 'Projection failed',
            committed: true,
          },
        },
      },
    });
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog());
    await flushPromises();
    await wrapper.get(`[aria-label="Remove ${current}"]`).trigger('click');
    await flushPromises();
    expect(wrapper.text()).toContain(
      'switches to another available installation'
    );
    await button(wrapper, 'Remove').trigger('click');
    await flushPromises();
    expect(store.activeInstallation).toBe(other);
    expect(store.installations.map((item) => item.path)).toEqual([other]);
    expect(wrapper.text()).toContain('Projection failed');
    expect(wrapper.text()).toContain('The change was committed');
    expect(wrapper.text()).not.toContain('Packages are running');
    expect(api.post).toHaveBeenCalledTimes(1);
    wrapper.unmount();
  });

  it('explains recreation when removing the final installation', async () => {
    const { store, wrapper } = mountPage();
    store.applyInstallationCatalog(catalog(current, [current]));
    await flushPromises();
    await wrapper.get(`[aria-label="Remove ${current}"]`).trigger('click');
    await flushPromises();
    expect(wrapper.text()).toContain('recreates an empty default installation');
    expect(api.post).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('hides Browse in the browser and submits a pasted path only after confirmation', async () => {
    const path = 'C:\\work\\new home';
    const destination = path;
    vi.mocked(api.post).mockResolvedValue({
      data: {
        status: true,
        data: {
          active: destination,
          installations: [
            { path: destination, missing: false, packageCount: 0 },
          ],
        },
      },
    });
    const { store, wrapper } = mountPage();
    store.activeInstallation = 'C:\\old\\slt';
    expect(wrapper.get('h1').text()).toBe('Installation Directory');
    expect(
      wrapper
        .findAllComponents({ name: 'QBtn' })
        .some((item) => item.props('label') === 'Browse…')
    ).toBe(false);
    await wrapper.getComponent({ name: 'QInput' }).setValue(path);
    await button(wrapper, 'Setup new').trigger('click');
    expect(api.post).not.toHaveBeenCalled();
    await button(wrapper, 'Setup new', true).trigger('click');
    await flushPromises();
    expect(api.post).toHaveBeenCalledWith('/api/installations/set', {
      path: destination,
      stopRunning: false,
      createOnly: true,
    });
    expect(store.activeInstallation).toBe(destination);
    wrapper.unmount();
  });

  it.each([
    'C:\\work\\selected folder',
    '/home/user/selected',
    '/Users/user/selected',
  ])(
    'uses the native Electron path %s without a daemon browse request',
    async (path) => {
      const choose = vi.fn().mockResolvedValue(path);
      electronPicker(choose);
      const { store, wrapper } = mountPage();
      await button(wrapper, 'Browse…').trigger('click');
      await flushPromises();
      expect(choose).toHaveBeenCalledTimes(1);
      expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
        path
      );
      expect(store.activeInstallation).toBe('/host/current');
      expect(api.get).not.toHaveBeenCalled();
      expect(api.post).not.toHaveBeenCalled();
      wrapper.unmount();
    }
  );

  it('preserves a typed path when the native picker is cancelled', async () => {
    electronPicker(vi.fn().mockResolvedValue(null));
    const { wrapper } = mountPage();
    await wrapper.getComponent({ name: 'QInput' }).setValue('/unchanged');
    await button(wrapper, 'Browse…').trigger('click');
    await flushPromises();
    expect(wrapper.getComponent({ name: 'QInput' }).props('modelValue')).toBe(
      '/unchanged'
    );
    expect(api.post).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('keeps manual entry usable after a native picker error', async () => {
    electronPicker(vi.fn().mockRejectedValue(new Error('dialog unavailable')));
    const { wrapper } = mountPage();
    await button(wrapper, 'Browse…').trigger('click');
    await flushPromises();
    expect(wrapper.get('[role="alert"]').text()).toContain(
      'Enter a path manually'
    );
    const input = wrapper.getComponent({ name: 'QInput' });
    expect(input.props('disable')).toBe(false);
    await input.setValue('/manual');
    expect(button(wrapper, 'Setup new').props('disable')).toBe(false);
    wrapper.unmount();
  });
});
