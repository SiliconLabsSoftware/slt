/*******************************************************************************
 * @file
 * @brief Coalesce active-installation events while refreshing catalog and package state.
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

import { useSettingsStore } from 'src/stores/settings';
import { usePackageStore } from 'src/stores/package';
import type { ActiveInstallationChange } from 'src/models/models';

interface PendingChanges {
  seen: ActiveInstallationChange;
  latest: ActiveInstallationChange | null;
  task: Promise<void> | null;
}
const pendingChanges = new WeakMap<object, PendingChanges>();

export function handleActiveInstallationChanged(
  change: ActiveInstallationChange
): Promise<void> {
  if (
    !change ||
    typeof change.active !== 'string' ||
    !Array.isArray(change.paths) ||
    !change.paths.every((path) => typeof path === 'string') ||
    typeof change.instance !== 'string' ||
    !Number.isSafeInteger(change.generation) ||
    change.generation < 1
  ) {
    return Promise.resolve();
  }
  const settings = useSettingsStore();
  let pending = pendingChanges.get(settings);
  if (
    pending?.seen.instance === change.instance &&
    pending.seen.generation >= change.generation
  ) {
    return pending.task ?? Promise.resolve();
  }
  if (!pending) {
    pending = { seen: change, latest: null, task: null };
    pendingChanges.set(settings, pending);
  }
  pending.seen = change;
  pending.latest = change;
  const packages = usePackageStore();
  // Cover the catalog wait as well as every coalesced package refresh.
  packages.installationRefreshing = true;
  // Clear stale packages immediately, even while a local mutation or catalog
  // refresh is pending. Late responses carry the old package generation.
  packages.invalidateInstallationPackages();
  // Submit every signal immediately so it invalidates any older catalog GET.
  const catalog = settings.handleActiveInstallationChange(change);
  if (!pending.task) {
    const work = pending;
    work.task = (async () => {
      await catalog;
      while (work.latest) {
        const latest = work.latest;
        work.latest = null;
        await settings.handleActiveInstallationChange(latest);
        await packages.refreshInstalledPackages();
      }
    })().finally(() => {
      packages.installationRefreshing = false;
      work.task = null;
    });
  }
  return pending.task ?? Promise.resolve();
}
