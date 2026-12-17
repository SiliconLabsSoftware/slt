/*******************************************************************************
 * @file
 * @brief Manage installer settings, registered directories, and catalog mutations.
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

import { defineStore } from 'pinia';
import { api } from 'src/boot/axios.js';
import type {
  ActiveInstallationChange,
  InstallationAPIError,
  InstallationAPIResponse,
  InstallationCatalogResponse,
  InstallationSetting,
  ManifestRemote,
} from 'src/models/models';

type InstallationMutation = 'set' | 'delete' | 'confirm' | null;

let commitChain: Promise<unknown> = Promise.resolve();

// Promises belong to one store instance and are not persisted Pinia state.
interface InstallationRequests {
  request: number;
  loading: number;
  mutation: Promise<void> | null;
  changes: Promise<void> | null;
  latest: ActiveInstallationChange | null;
  seen: ActiveInstallationChange | null;
}
const installationRequests = new WeakMap<object, InstallationRequests>();
function requests(store: object): InstallationRequests {
  let value = installationRequests.get(store);
  if (!value) {
    value = {
      request: 0,
      loading: 0,
      mutation: null,
      changes: null,
      latest: null,
      seen: null,
    };
    installationRequests.set(store, value);
  }
  return value;
}

interface State {
  // Remotes fields/actions intentionally follow the future remotes-store shape.
  remotes: ManifestRemote[];
  draftRemotes: ManifestRemote[];
  loading: boolean;
  error: string | null;
  remoteLoading: boolean;
  remoteError: string | null;

  installations: InstallationSetting[];
  activeInstallation: string;
  locationConfirmed: boolean;
  installationLoading: boolean;
  installationMutation: InstallationMutation;
  installationError: InstallationAPIError | null;
}

function errorMessage(error: unknown, fallback: string): string {
  const value = error as {
    response?: { data?: { error?: { message?: string } | string } };
    message?: string;
  };
  const apiError = value?.response?.data?.error;
  if (typeof apiError === 'string') return apiError;
  if (apiError?.message) return apiError.message;
  return value?.message ?? fallback;
}

function failedInstallationResponse(
  result: InstallationAPIResponse | undefined,
  message: string
): Error {
  return Object.assign(new Error(message), {
    response: { data: result },
  });
}

function installationError(
  error: unknown,
  fallback: string
): InstallationAPIError {
  const value = error as {
    response?: { data?: InstallationAPIResponse };
    message?: string;
  };
  const apiError = value?.response?.data?.error;
  if (apiError?.code && apiError.message) return apiError;
  return {
    code: 'installation_request_failed',
    message: errorMessage(error, fallback),
  };
}

function mapCatalog(
  catalog: InstallationCatalogResponse
): InstallationSetting[] {
  return (catalog.installations ?? []).map((installation) => ({
    path: installation.path,
    missing: installation.missing,
    packageCount: installation.packageCount ?? null,
    active: installation.path === catalog.active,
  }));
}

export const useSettingsStore = defineStore('settings', {
  state: (): State => ({
    remotes: [],
    draftRemotes: [],
    loading: false,
    error: null,
    remoteLoading: false,
    remoteError: null,
    installations: [],
    activeInstallation: '',
    locationConfirmed: false,
    installationLoading: false,
    installationMutation: null,
    installationError: null,
  }),

  getters: {
    isDirty(state): boolean {
      return (
        JSON.stringify(state.draftRemotes) !== JSON.stringify(state.remotes)
      );
    },
    installationBusy(state): boolean {
      return state.installationLoading || state.installationMutation !== null;
    },
  },

  actions: {
    async fetchRemotes() {
      this.remoteLoading = true;
      this.remoteError = null;
      try {
        const response = await api.get('/api/settings/remotes');
        this.remotes = (response.data.data ?? []).map(
          (remote: ManifestRemote) => ({ ...remote })
        );
        this.draftRemotes = this.remotes.map((remote) => ({ ...remote }));
      } catch (error) {
        // Keep remotes failures separate: the endpoint is not available in this
        // build and must not make the installation catalog look unavailable.
        this.remoteError = errorMessage(error, 'Failed to load remotes');
      } finally {
        this.remoteLoading = false;
      }
    },

    async fetchInstallations() {
      const pending = requests(this);
      const request = ++pending.request;
      pending.loading++;
      this.installationLoading = true;
      this.installationError = null;
      try {
        const response = await api.get<InstallationAPIResponse>(
          '/api/installations'
        );
        const result = response.data;
        if (!result?.status || !result.data) {
          throw failedInstallationResponse(
            result,
            'Failed to load installations'
          );
        }
        if (request !== pending.request) return null;
        this.applyInstallationCatalog(result.data);
        return result.data;
      } catch (error) {
        if (request !== pending.request) return null;
        this.installationError = installationError(
          error,
          'Failed to load installations'
        );
        return null;
      } finally {
        this.installationLoading = --pending.loading > 0;
      }
    },

    handleActiveInstallationChange(
      change: ActiveInstallationChange
    ): Promise<void> {
      const pending = requests(this);
      if (
        pending.seen?.instance === change.instance &&
        pending.seen.generation >= change.generation
      ) {
        return pending.changes ?? Promise.resolve();
      }
      pending.seen = change;
      pending.latest = change;
      // A GET started before this signal must not overwrite a newer catalog.
      pending.request++;
      if (!pending.changes) {
        pending.changes = (async () => {
          while (pending.latest) {
            await pending.mutation;
            const latest = pending.latest;
            pending.latest = null;
            if (!latest) continue;
            const paths = this.installations.map((row) => row.path);
            // Events carry catalog creation order; the list displays active first.
            const expectedPaths = [
              latest.active,
              ...latest.paths.filter((path) => path !== latest.active),
            ];
            const matches =
              this.activeInstallation === latest.active &&
              paths.length === expectedPaths.length &&
              expectedPaths.every((path, index) => paths[index] === path);
            // A local success/committed response may already contain this exact
            // catalog. Compare order as well as membership to catch reordered rows.
            if (!matches) await this.fetchInstallations();
          }
        })().finally(() => {
          pending.changes = null;
        });
      }
      return pending.changes;
    },

    applyInstallationCatalog(catalog: InstallationCatalogResponse) {
      this.activeInstallation = catalog.active;
      this.installations = mapCatalog(catalog);
      this.locationConfirmed = catalog.locationConfirmed === true;
      this.installationError = null;
    },

    async fetchAll() {
      this.loading = true;
      this.error = null;
      try {
        // Remotes transport is retained for future support, but no remotes
        // view or endpoint is available in the current Settings UI.
        await this.fetchInstallations();
      } finally {
        this.loading = false;
      }
    },

    async setInstallation(path: string, stopRunning = false) {
      return this.mutateInstallation('set', path, stopRunning);
    },

    async createInstallation(path: string, stopRunning = false) {
      return this.mutateInstallation('set', path, stopRunning, true);
    },

    async deleteInstallation(path: string, stopRunning = false) {
      return this.mutateInstallation('delete', path, stopRunning);
    },

    async confirmInstallationLocation(path: string) {
      if (this.installationMutation !== null) {
        const error: InstallationAPIError = {
          code: 'installation_operation_in_progress',
          message: 'An installation operation is already in progress',
        };
        this.installationError = error;
        throw error;
      }

      this.installationMutation = 'confirm';
      const pending = requests(this);
      pending.request++;
      let finishMutation!: () => void;
      pending.mutation = new Promise<void>((resolve) => {
        finishMutation = resolve;
      });
      this.installationError = null;
      try {
        const response = await api.post<InstallationAPIResponse>(
          '/api/installations/confirm-location',
          { path }
        );
        const result = response.data;
        if (!result?.status || !result.data) {
          throw failedInstallationResponse(
            result,
            'Failed to confirm installation location'
          );
        }
        this.applyInstallationCatalog(result.data);
        return result.data;
      } catch (error) {
        const parsed = installationError(
          error,
          'Failed to confirm installation location'
        );
        this.installationError = parsed;
        throw parsed;
      } finally {
        this.installationMutation = null;
        pending.mutation = null;
        finishMutation();
      }
    },

    async mutateInstallation(
      mutation: Exclude<InstallationMutation, null>,
      path: string,
      stopRunning: boolean,
      createOnly = false
    ) {
      if (this.installationMutation !== null) {
        const error: InstallationAPIError = {
          code: 'installation_operation_in_progress',
          message: 'An installation operation is already in progress',
        };
        this.installationError = error;
        throw error;
      }

      this.installationMutation = mutation;
      const pending = requests(this);
      pending.request++;
      let finishMutation!: () => void;
      pending.mutation = new Promise<void>((resolve) => {
        finishMutation = resolve;
      });
      this.installationError = null;
      try {
        const endpoint =
          mutation === 'set'
            ? '/api/installations/set'
            : '/api/installations/delete';
        const response = await api.post<InstallationAPIResponse>(endpoint, {
          path,
          stopRunning,
          ...(createOnly ? { createOnly: true } : {}),
        });
        const result = response.data;
        if (!result?.status || !result.data) {
          throw failedInstallationResponse(
            result,
            `Failed to ${mutation} installation`
          );
        }
        this.applyInstallationCatalog(result.data);
        return result.data;
      } catch (error) {
        const parsed = installationError(
          error,
          `Failed to ${mutation} installation`
        );
        const responseData = (
          error as { response?: { data?: InstallationAPIResponse } }
        )?.response?.data;
        if (parsed.committed && responseData?.data) {
          this.applyInstallationCatalog(responseData.data);
        }
        this.installationError = parsed;
        throw parsed;
      } finally {
        this.installationMutation = null;
        pending.mutation = null;
        finishMutation();
      }
    },

    // Draft actions retain the shape used by the future remotes settings view.
    draftAddRemote(remote: ManifestRemote) {
      const index = this.draftRemotes.findIndex(
        (item) => item.name === remote.name
      );
      const next = this.draftRemotes.map((item) => ({ ...item }));
      if (index < 0) next.push({ ...remote });
      else next[index] = { ...remote };
      this.draftRemotes = next;
    },

    draftDeleteRemote(name: string) {
      this.draftRemotes = this.draftRemotes.filter(
        (remote) => remote.name !== name
      );
    },

    draftReorderRemotes(remotes: ManifestRemote[]) {
      this.draftRemotes = remotes.map((remote) => ({ ...remote }));
    },

    resetDraft() {
      this.draftRemotes = this.remotes.map((remote) => ({ ...remote }));
    },

    async commitDraft() {
      const run = async () => {
        if (!this.isDirty) return;
        this.error = null;
        const snapshot = this.draftRemotes.map((remote) => ({ ...remote }));
        try {
          await api.put('/api/settings/remotes', snapshot);
          this.remotes = snapshot.map((remote) => ({ ...remote }));
          this.remoteError = null;
        } catch (error) {
          this.remoteError = errorMessage(error, 'Failed to save remotes');
          this.error = this.remoteError;
          throw error;
        }
      };

      commitChain = commitChain.then(run, run);
      return commitChain;
    },

    async resetToDefaults() {
      this.error = null;
      try {
        await api.post('/api/settings/reset');
        await this.fetchAll();
      } catch (error) {
        this.error = errorMessage(error, 'Failed to reset settings');
        throw error;
      }
    },
  },
});
