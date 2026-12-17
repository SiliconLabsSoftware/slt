/*******************************************************************************
 * @file
 * @brief Manage catalog selections, package operations, launch targets, and progress.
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
import { getRouter } from 'src/router';
import { WebSocketManager } from 'src/services';
import { api } from 'src/boot/axios.js';
import { compare, valid } from 'semver';
import {
  Pkg,
  LaunchListItem,
  Progress,
  PkgCategory,
  PkgManagerCategory,
  PkgDomain,
  Technology,
  SiSDK,
  UpdatePkgs,
  Launchable
} from 'src/models/models';
import { AxiosResponse } from 'axios';
import { exportFile, Notify, uid, Dialog } from 'quasar';
import RunningPackagesDialog from 'src/components/dialogs/RunningPackagesDialog.vue';
import LicenseDialog from 'src/components/dialogs/LicenseDialog.vue';

const FTI_KEY = 'firstTimeInstall';

interface State {
  installationGeneration: number;
  installationRefreshing: boolean;
  installationRefreshError: string | null;
  locatePkgs: Pkg[];
  launchItemsList: LaunchListItem[];
  locateSiSDKs: SiSDK[];
  siSDKs: SiSDK[];
  updatePkgs: UpdatePkgs;
  loadingUpdates: boolean;
  /** True after a successful getUpdate(); UpdatePage mounts fetch once until then. */
  updatesFetchedOnce: boolean;
  fullInstallPkgs: Pkg[];
  demoInstallPkgs: Pkg[];
  advancedInstallPkgs: Pkg[];
  technologies: Technology[];
  technologyInstallPkgsMap: { [key: string]: Pkg };
  wizardOperationId: string;
  progress: { [key: string]: Progress };
  licenseAccepted: boolean;
  firstTimeInstall: boolean;
  flow: string;
  loadingFlow: boolean;
  blockedPkgs: { [key: string]: string };
}

const getPkgType = (pkg: Pkg): string => {
  return pkg.packageType ? pkg.packageType : 'Other';
};

const getPkgLabel = (pkg: Pkg): string => {
  return pkg.label ? pkg.label : pkg.id;
};

const sortCategorisedPkgs = (pkgs: PkgCategory | PkgManagerCategory) => {
  const ordered = <PkgCategory | PkgManagerCategory>{};
  Object.keys(pkgs)
    .sort((a, b) => {
      if (a.toUpperCase() === 'studio'.toUpperCase()) return -1;
      if (b.toUpperCase() === 'studio'.toUpperCase()) return 1;
      if (a.toUpperCase() === 'sdk'.toUpperCase()) return -1;
      if (b.toUpperCase() === 'sdk'.toUpperCase()) return 1;
      return a.localeCompare(b);
    })
    .forEach((key) => {
      ordered[key] = pkgs[key];
    });
  return ordered;
};

const categorisePkgs = (pkgs: Pkg[]) => {
  const catPkgs = <PkgCategory>{};
  for (const pkg of pkgs) {
    const type = getPkgType(pkg);
    if (catPkgs[type]) {
      catPkgs[type].push(pkg);
    } else {
      catPkgs[type] = [pkg];
    }
  }
  return catPkgs;
};

const sortPkgs = (pkgs: Pkg[]) => {
  pkgs.sort((a, b) => {
    if (a.id === b.id) {
      if (valid(a.version) && valid(b.version)) {
        return compare(b.version, a.version);
      } else {
        return b.version.localeCompare(a.version);
      }
    }
    return getPkgLabel(a).localeCompare(getPkgLabel(b));
  });
};

const sortSiSDKs = (siSDKs: SiSDK[]) => {
  siSDKs.sort((a: SiSDK, b: SiSDK) => {
    if (valid(a.id) && valid(b.id)) {
      return compare(b.id, a.id);
    } else {
      return b.id.localeCompare(a.id);
    }
  });
};

const getCompositeId = (pkg: Pkg) => {
  return pkg.id + '-' + pkg.version.replace(/\./g, '_');
};

const isPkgHidden = (pkg: Pkg) => {
  return (
    pkg.hidden ||
    pkg.subPackage ||
    pkg.packageType === 'system' ||
    pkg.id === 'simplicity-installer' ||
    pkg.id === 'slt-cli'
  );
};

const initPkg = (pkg: Pkg, selected: boolean) => {
  pkg.compositeId = getCompositeId(pkg);
  pkg.selected = selected;
  pkg.label = getPkgLabel(pkg);
};

const initPkgs = (pkgs: Pkg[], selected: boolean) => {
  const filteredPkgs = <Pkg[]>[];
  for (const pkg of pkgs) {
    if (isPkgHidden(pkg)) continue;
    filteredPkgs.push(pkg);
    initPkg(pkg, selected);
  }
  sortPkgs(filteredPkgs);

  return filteredPkgs;
};

const launchItemKey = (id: string, version: string) => `${id}\x00${version}`;

const buildLaunchItemsByPkg = (launchItemsList: LaunchListItem[]) => {
  const byPkg = new Map<string, LaunchListItem[]>();

  for (const item of launchItemsList) {
    if (!item.packageId || !item.launchId) continue;
    const key = launchItemKey(item.packageId, item.packageVersion ?? '');
    byPkg.set(key, [...(byPkg.get(key) ?? []), item]);
  }

  return byPkg;
};

const getLaunchItemsForPkg = (
  pkg: Pkg,
  byPkg: Map<string, LaunchListItem[]>
) => {
  const directItems = byPkg.get(launchItemKey(pkg.id, pkg.version)) ?? [];
  const subpackageItems = (pkg.subpackages ?? []).flatMap((sub) => {
    return byPkg.get(launchItemKey(sub.id, sub.version)) ?? [];
  });

  return [...directItems, ...subpackageItems];
};

const applyLaunchItems = (
  locatePkgs: Pkg[],
  launchItemsList: LaunchListItem[]
) => {
  if (!launchItemsList.length || !locatePkgs.length) return;

  const byPkg = buildLaunchItemsByPkg(launchItemsList);

  for (const pkg of locatePkgs) {
    const items = getLaunchItemsForPkg(pkg, byPkg);
    pkg.launchItems = items.length ? items : undefined;
  }
};

export const usePackageStore = defineStore('package', {
  state: (): State => ({
    installationGeneration: 0,
    installationRefreshing: false,
    installationRefreshError: null,
    locatePkgs: [],
    launchItemsList: [],
    locateSiSDKs: [],
    updatePkgs: {},
    loadingUpdates: false,
    updatesFetchedOnce: false,
    fullInstallPkgs: [],
    demoInstallPkgs: [],
    advancedInstallPkgs: [],
    siSDKs: [],
    wizardOperationId: uid(),
    technologies: [],
    technologyInstallPkgsMap: {},
    progress: {},
    flow: '',
    loadingFlow: false,
    licenseAccepted: false,
    firstTimeInstall: localStorage.getItem(FTI_KEY) !== 'false',
    blockedPkgs: {}
  }),
  getters: {
    getProgress: (state): ((operationId: string) => Progress) => {
      return (operationId: string) => {
        if (state.progress[operationId]) {
          return state.progress[operationId];
        }
        return {
          operationId,
          status: '',
          label: '',
          subLabel: '',
          progress: 0,
          result: [],
          timeStarted: 0,
          timeEnded: 0,
          error: '',
          errorSummary: '',
          errorDetails: []
        };
      };
    },
    technologyInstallPkgs: (state) => {
      const pkgs = [];
      for (const value of Object.values(state.technologyInstallPkgsMap)) {
        pkgs.push(value);
      }
      return pkgs;
    },
    currentPkgs: (state) => {
      const pkgs = [];
      switch (state.flow) {
        case 'full':
          return state.fullInstallPkgs;
        case 'demo':
          return state.demoInstallPkgs;
        case 'advanced':
          return state.advancedInstallPkgs;
        case 'technology':
          for (const value of Object.values(state.technologyInstallPkgsMap)) {
            pkgs.push(value);
          }
          return pkgs;
        default:
          return [];
      }
    },
    resultCategorised: (state) => {
      return (operationId: string) => {
        let catPkgs = <PkgCategory>{};
        if (state.progress[operationId]?.result) {
          const pkgs = state.progress[operationId].result;
          const initializedPkgs = initPkgs(pkgs, false);
          catPkgs = categorisePkgs(initializedPkgs);
          return sortCategorisedPkgs(catPkgs);
        }
        return catPkgs;
      };
    },
    isSiSDKBlocked: (state) => {
      for (const sdk of state.siSDKs) {
        for (const ext of sdk.extensions) {
          if (state.blockedPkgs[ext.id]) {
            return true;
          }
        }
      }
      return false;
    },
    locatePkgsCategorised: (state) => {
      const pkgs = <PkgManagerCategory>{};
      // sdk PkgDomain always needs to be there
      pkgs['sdk'] = <PkgDomain>{};
      for (const pkg of state.locatePkgs) {
        // we ask for SiSDKs separately (LTS tags and release stream)
        if (
          pkg.sltPropertyMap?.sdkLtsTag ||
          pkg.sltPropertyMap?.sdkLtsTags ||
          pkg.sltPropertyMap?.releaseStream?.trim()
        )
          continue;

        pkg.update = state.updatePkgs[pkg.compositeId]?.updated;

        const pkgType = getPkgType(pkg);

        if (!pkgs[pkgType]) pkgs[pkgType] = <PkgDomain>{};

        const domainType = 'package';
        const id = pkg.id;

        const pkgDomain = pkgs[pkgType];
        if (!pkgDomain[id]) {
          pkgDomain[id] = {
            label: getPkgLabel(pkg),
            type: domainType,
            hasUpdate: false,
            pkgs: []
          };
        }
        if (pkg.update) pkgDomain[id].hasUpdate = true;
        pkgDomain[id].pkgs.push(pkg);
      }
      return sortCategorisedPkgs(pkgs);
    },
    locateSiSDKsMerged: (state): SiSDK[] => {
      for (const siSDK of state.locateSiSDKs) {
        siSDK.hasUpdate = false;
        for (const pkg of siSDK.extensions) {
          pkg.update = state.updatePkgs[pkg.compositeId]?.updated;
          if (pkg.update) {
            siSDK.hasUpdate = true;
          }
        }
      }
      return state.locateSiSDKs;
    }
  },
  actions: {
    sortAndCategorisePkgs(pkgs: Pkg[]): PkgCategory {
      const categorised = categorisePkgs(pkgs);
      return sortCategorisedPkgs(categorised) as PkgCategory;
    },
    async removeProgress(operationId: string) {
      if (this.progress[operationId]) {
        delete this.progress[operationId];
      }
    },
    async resetWizard() {
      this.wizardOperationId = uid();
      this.fullInstallPkgs = [];
      this.demoInstallPkgs = [];
      this.advancedInstallPkgs = [];
      this.licenseAccepted = false;
      this.technologies = [];
      this.technologyInstallPkgsMap = {};
    },

    async promptLicenseAcceptance(): Promise<boolean> {
      if (this.licenseAccepted) return true;

      return new Promise((resolve) => {
        Dialog.create({
          component: LicenseDialog
        })
          .onOk(() => {
            this.licenseAccepted = true;
            resolve(true);
          })
          .onCancel(() => {
            resolve(false);
          });
      });
    },

    async updateTechnologyCountByPkg(pkg: Pkg, value: boolean) {
      if (!pkg.technologies || pkg.technologies.length === 0) return;

      const count = value ? 1 : -1;
      for (const id of pkg.technologies) {
        const technology = this.technologies.find(
          (tech: Technology) => tech.id === id
        );
        if (technology) technology.currentCount += count;
      }
    },
    async updateTechnologyCountByPkgByTechnology(id: string, value: boolean) {
      outerLoop: for (const pkg of this.technologyInstallPkgs) {
        if (value === pkg.selected || !pkg.technologies?.includes(id)) {
          continue;
        }
        let count = 0;
        const affectedTechnologies = [];
        for (const technology of pkg.technologies) {
          const tech = this.technologies.find(
            (tech: Technology) => tech.id === technology
          );
          if (tech) affectedTechnologies.push(tech);
        }

        if (value) {
          count = 1;
        } else {
          count = -1;
          //if any other technology is selected, do not unselect
          for (const technology of affectedTechnologies) {
            if (
              id !== technology.id &&
              technology.currentCount == technology.totalCount
            ) {
              continue outerLoop;
            }
          }
        }
        pkg.selected = value;

        for (const technology of affectedTechnologies) {
          technology.currentCount += count;
        }
      }
    },
    async getList() {
      this.loadingFlow = true;
      const url = '/api/list';
      return api
        .get(url)
        .then((response) => {
          this.advancedInstallPkgs = initPkgs(response.data.data, false);
        })
        .finally(() => {
          this.loadingFlow = false;
        });
    },
    async getListSiSDK() {
      const url = '/api/listsisdk';
      return api.get(url).then((response) => {
        const siSDKs = response.data.data;
        if (!siSDKs) {
          this.siSDKs = [];
          return;
        }
        siSDKs.forEach((sdk: SiSDK, index: number, arr: SiSDK[]) => {
          const extensions = initPkgs(sdk.extensions, false);
          for (const ext of extensions) {
            if (ext.installations && ext.installations.length !== 0)
              ext.selected = true;
          }
          arr[index].extensions = extensions;
        });
        sortSiSDKs(siSDKs);
        this.siSDKs = siSDKs;
      });
    },
    async getFullInstall() {
      this.loadingFlow = true;
      const url = '/api/listrecipe';

      return api
        .get(url, { params: { recipeFile: 'full-install.toml' } })
        .then((response) => {
          this.fullInstallPkgs = initPkgs(response.data.data, true);
        })
        .finally(() => {
          this.loadingFlow = false;
        });
    },
    async getDemoInstall() {
      this.loadingFlow = true;
      const url = '/api/listrecipe';

      return api
        .get(url, { params: { recipeFile: 'demo-install.toml' } })
        .then((response) => {
          this.demoInstallPkgs = initPkgs(response.data.data, true);
        })
        .finally(() => {
          this.loadingFlow = false;
        });
    },
    async getTechnology(technology: Technology) {
      const url = '/api/listrecipe';
      return api
        .get(url, {
          params: { recipeFile: technology.recipeFile }
        })
        .then((response) => {
          const pkgs = initPkgs(response.data.data, false);
          technology.totalCount = pkgs.length;
          technology.currentCount = technology.required ? pkgs.length : 0;

          for (const pkg of pkgs) {
            const id = pkg.id + pkg.version;
            pkg.selected = technology.required;
            pkg.required = technology.required;
            if (!this.technologyInstallPkgsMap[id]) {
              this.technologyInstallPkgsMap[id] = pkg;
              this.technologyInstallPkgsMap[id].technologies = [technology.id];
            } else {
              this.technologyInstallPkgsMap[id].technologies?.push(
                technology.id
              );
            }
          }
        });
    },
    async getTechnologies() {
      const url = '/api/technologies';
      return api.get(url).then((response) => {
        this.technologies = response.data.data;
      });
    },
    async getLocate() {
      const generation = this.installationGeneration;
      const url = '/api/locate';
      return api.get(url).then((response) => {
        if (generation !== this.installationGeneration) return;
        this.locatePkgs = initPkgs(response.data.data, false);
        applyLaunchItems(this.locatePkgs, this.launchItemsList);
      });
    },
    async getLaunchItems() {
      const generation = this.installationGeneration;
      const url = '/api/launch-items';
      return api.get(url).then((response) => {
        if (generation !== this.installationGeneration) return;
        this.launchItemsList = response.data.data ?? [];
        applyLaunchItems(this.locatePkgs, this.launchItemsList);
      });
    },
    async getLocateSiSDK() {
      const generation = this.installationGeneration;
      const url = '/api/locatesisdk';
      return api.get(url).then((response) => {
        if (generation !== this.installationGeneration) return;
        const siSDKs = response.data.data;
        siSDKs.forEach((sdk: SiSDK) => {
          sdk.extensions = initPkgs(sdk.extensions, false);
        });
        sortSiSDKs(siSDKs);

        if (JSON.stringify(this.locateSiSDKs) !== JSON.stringify(siSDKs)) {
          this.siSDKs = [];
          this.locateSiSDKs = response.data.data;
        }
      });
    },
    async getUpdate() {
      const generation = this.installationGeneration;
      const url = '/api/update';
      this.loadingUpdates = true;

      return api
        .get(url)
        .then((response) => {
          if (generation !== this.installationGeneration) return;
          const updatePkgs: UpdatePkgs = {};
          for (const pkg of response.data.data) {
            if (isPkgHidden(pkg.original) || isPkgHidden(pkg.updated)) continue;

            const compositeId = getCompositeId(pkg.original);

            const existingPkg = this.updatePkgs[compositeId];
            pkg.updated.selected = existingPkg
              ? existingPkg.updated.selected
              : true;
            pkg.updated.label = getPkgLabel(pkg.updated);
            // we don't want to override user select in progress
            updatePkgs[compositeId] = pkg;
          }
          this.updatePkgs = updatePkgs;
          this.updatesFetchedOnce = true;
        })
        .finally(() => {
          if (generation === this.installationGeneration) this.loadingUpdates = false;
        });
    },
    invalidateInstallationPackages() {
      this.installationGeneration++;
      this.locatePkgs = [];
      this.launchItemsList = [];
      this.locateSiSDKs = [];
      this.siSDKs = [];
      this.updatePkgs = {};
      this.updatesFetchedOnce = false;
      this.loadingUpdates = false;
      this.installationRefreshError = null;
    },
    async refreshInstalledPackages() {
      const route = getRouter()?.currentRoute.value;
      if (!route?.path.startsWith('/packagemanager')) return;
      const generation = this.installationGeneration;
      this.installationRefreshError = null;
      const results = await Promise.allSettled([
        this.getLocate(), this.getLocateSiSDK(), this.getLaunchItems(),
        ...(route.name === 'update' ? [this.getUpdate()] : []),
      ]);
      if (generation === this.installationGeneration && results.some((result) => result.status === 'rejected')) {
        this.installationRefreshError = 'Could not refresh packages for the active installation. Retry to load its packages.';
      }
    },
    async postInstall(operationId: string, pkgs: Pkg[]) {
      const accepted = await this.promptLicenseAcceptance();
      if (!accepted) return;

      const url = `/api/install/${
        WebSocketManager.getInstance().wsClientId
      }/${operationId}`;
      const toInstall = [];
      for (const pkg of pkgs) {
        if (pkg.selected) {
          this.blockedPkgs[pkg.id] = operationId;
          toInstall.push(pkg);
        }
      }
      return api.post(url, toInstall);
    },
    async checkRunning(
      operationId: string,
      pkgs: Pkg[],
      operationType: string
    ) {
      const progress = {
        operationId,
        status: 'inProgress',
        label: 'Checking for running processes...',
        subLabel: '',
        progress: 0,
        result: [],
        timeStarted: Date.now(),
        timeEnded: 0,
        error: '',
        errorSummary: '',
        errorDetails: []
      };

      while (true) {
        this.progress[operationId] = progress;
        const response = await api.post('/api/running', pkgs);
        if (!response?.data?.data || response.data.data.length === 0) {
          return false;
        }

        this.progress[operationId] = {
          ...this.progress[operationId],
          label: 'Waiting for user action'
        };

        const runningPkgs = response.data.data as Pkg[];
        let cancelled = false;
        await new Promise<void>((resolve, reject) => {
          Dialog.create({
            component: RunningPackagesDialog,
            componentProps: {
              runningPkgs,
              operationType
            }
          })
            .onOk(async (data: { action?: string }) => {
              if (data?.action === 'stop') {
                this.progress[operationId] = {
                  ...this.progress[operationId],
                  label: 'Stopping processes...'
                };
                try {
                  await api.post('/api/running/stop', runningPkgs);
                } catch (err) {
                  Notify.create({
                    type: 'negative',
                    message:
                      err && typeof err === 'object' && 'message' in err
                        ? String((err as Error).message)
                        : 'Failed to stop running processes'
                  });
                }
              } else if (data?.action === 'cancel') {
                reject(new Error('User cancelled the dialog'));
              }
              resolve();
            })
            .onCancel(() => {
              reject(new Error('User cancelled the dialog'));
            });
        }).catch(() => {
          this.progress[operationId] = {
            ...this.progress[operationId],
            status: 'error',
            label: 'Cancelled',
            progress: 100,
            timeEnded: Date.now(),
            subLabel: `The ${operationType} was cancelled by the user due to running processes`,
            error: `The ${operationType} was cancelled by the user due to running processes`
          };

          cancelled = true;
        });
        if (cancelled) return true;
      }
    },
    async postUpdate(pkgs: Pkg[]) {
      const accepted = await this.promptLicenseAcceptance();
      if (!accepted) return;

      const operationId = uid();
      for (const pkg of pkgs) {
        this.blockedPkgs[pkg.id] = operationId;
      }
      const cancelled = await this.checkRunning(operationId, pkgs, 'update');
      if (cancelled) {
        for (const pkg of pkgs) {
          delete this.blockedPkgs[pkg.id];
        }
        return;
      }
      const url = `/api/update/${
        WebSocketManager.getInstance().wsClientId
      }/${operationId}`;

      return api.post(url, pkgs);
    },
    async postUninstall(operationId: string, pkgs: Pkg[]) {
      for (const pkg of pkgs) {
        this.blockedPkgs[pkg.id] = operationId;
      }
      const cancelled = await this.checkRunning(operationId, pkgs, 'uninstall');
      const url = `/api/uninstall/${
        WebSocketManager.getInstance().wsClientId
      }/${operationId}`;

      if (cancelled) {
        for (const pkg of pkgs) {
          delete this.blockedPkgs[pkg.id];
        }
        return;
      }
      return api.post(url, pkgs);
    },
    async postCancel(operationId: string) {
      const url = `/api/cancel/${operationId}`;
      return api.post(url, {});
    },
    async postLaunch(launchable: Launchable) {
      const url = '/api/launch';
      return api.post(url, launchable);
    },
    async postImportRecipe(file: File): Promise<AxiosResponse> {
      const url = '/api/importrecipe';
      const formData = new FormData();
      formData.append('file', file);
      return api
        .post(url, formData, {
          headers: {
            'Content-Type': 'multipart/form-data'
          }
        })
        .then((response) => {
          for (const pkg of this.advancedInstallPkgs) {
            for (const recipePkg of response.data.data) {
              if (
                pkg.id === recipePkg.id &&
                pkg.version === recipePkg.version
              ) {
                pkg.selected = true;
              }
            }
          }
        });
    },
    async postExportRecipe(pkgs: Pkg[]) {
      const url = '/api/exportrecipe';
      const toExport: Pkg[] = [];
      for (const pkg of pkgs) {
        if (pkg.selected) {
          toExport.push(pkg);
        }
      }

      return api.post(url, toExport).then((response) => {
        let filename = '';

        const contentDisposition =
          response.headers['Content-Disposition']?.toString();
        if (contentDisposition) {
          [, filename] = contentDisposition.split('filename=');
        }
        if (!filename) {
          filename = 'recipe.toml';
        }

        const status = exportFile(
          filename,
          response.data,
          typeof response.headers['Content-Type'] === 'string'
            ? response.headers['Content-Type']
            : 'application/toml'
        );

        if (status !== true) {
          Notify.create({
            message: 'Browser denied file download...',
            color: 'negative',
            icon: 'warning'
          });
        }
      });
    },
    async postExportLogs() {
      const url = '/api/logs/export';
      const response = await api.get(url, { responseType: 'arraybuffer' });
      let filename = 'slt_logs.zip';
      const contentDisposition =
        response.headers['Content-Disposition']?.toString();
      if (contentDisposition) {
        const match = contentDisposition.split('filename=')[1];
        if (match) filename = match.trim();
      }
      const blob = new Blob([response.data], { type: 'application/zip' });
      const status = exportFile(filename, blob, 'application/zip');
      if (status !== true) {
        Notify.create({
          message: 'Browser denied file download...',
          color: 'negative',
          icon: 'warning'
        });
      }
    },
    handleRemotesUpdated() {
      const router = getRouter();
      if (!router) return;
      const route = router.currentRoute.value;
      const blockedRoutes = new Set(['distraction', 'cancel', 'summary']);
      if (blockedRoutes.has(String(route.name))) return;

      const isInWizard = route.path.startsWith('/wizard');
      const isInPackageManager = route.path.startsWith('/packagemanager');
      if (!isInWizard && !isInPackageManager) return;

      Notify.create({
        type: 'info',
        message: 'Your remote update sites have changed.',
        caption:
          'Reload to refresh the package list. Your current selections will be lost.',
        position: 'bottom',
        timeout: 0,
        actions: [
          {
            label: 'Reload',
            color: 'white',
            handler: () => {
              if (route.path.startsWith('/wizard')) {
                void this.reloadCurrentFlow();
              } else if (route.path.startsWith('/packagemanager')) {
                void router.push({ name: 'packagemanager' }).finally(() => {
                  window.location.reload();
                });
              }
            }
          },
          { label: 'Later', color: 'white' }
        ]
      });
    },
    async reloadCurrentFlow() {
      switch (this.flow) {
        case 'advanced':
          await this.getList();
          break;
        case 'full':
          await this.getFullInstall();
          break;
        case 'demo':
          await this.getDemoInstall();
          break;
        case 'technology':
          this.loadingFlow = true;
          this.technologyInstallPkgsMap = {};
          await this.getTechnologies();
          await Promise.all(
            this.technologies.map((t) => this.getTechnology(t))
          );
          this.loadingFlow = false;
          break;
      }
    },
    handleInstallProgress(progress: Progress) {
      if (!this.progress[progress.operationId]?.timeEnded) {
        this.progress[progress.operationId] = progress;
      }
      if (progress.timeEnded > 0) {
        localStorage.setItem(FTI_KEY, 'false');
        this.firstTimeInstall = false;
        this.getLocate();
        this.getLocateSiSDK();
        this.getUpdate();
        for (const pkgId in this.blockedPkgs) {
          if (this.blockedPkgs[pkgId] === progress.operationId) {
            delete this.blockedPkgs[pkgId];
          }
        }
      }
    }
  }
});
