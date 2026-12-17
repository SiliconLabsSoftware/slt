<!--***************************************************************************
 * @file
 * @brief Show package versions with launch, update, uninstall, and copy-path actions.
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
 ***************************************************************************-->

<template>
  <div class="pm-container">
    <div class="pm-header text-h5">
      <span v-if="!pkgDomain"> Not found</span>
      <span v-else style="text-transform: capitalize">{{
        pkgDomain.label
      }}</span>
      <div class="pm-header-buttons">
        <q-btn
          class="close"
          :icon="mdiClose"
          flat
          dense
          @click="emit('close')"
        />
      </div>
    </div>
    <q-scroll-area class="pm-body-scroll" v-if="pkgDomain">
      <div class="pm-body">
        <div class="pm-card" v-for="pkg in pkgDomain.pkgs" :key="pkg.id">
          <div class="pm-card-header-wrapper">
            <div class="pm-card-rectangle"></div>
            <div
              class="pm-card-header"
              :id="`pkg_title_${pkg.id}_${pkg.version}`"
            >
              {{ pkg.version }}
            </div>
            <div class="pm-card-header-buttons">
              <PackageLaunchButton
                :pkg="pkg"
                :launch-items="getLaunchItems(pkg)"
                :disabled="Boolean(packageStore.blockedPkgs[pkg.id])"
                :operation-in-progress-label="t('operationInProgress')"
                @launch="postLaunch(pkg, $event)"
              />
              <q-btn
                v-if="pkg.update"
                :disabled="packageStore.blockedPkgs[pkg.id]"
                label="Update"
                no-caps
                size="12px"
                color="primary"
                @click="postUpdate(pkg)"
              >
                <q-tooltip v-if="packageStore.blockedPkgs[pkg.id]">
                  {{ t('operationInProgress') }}
                </q-tooltip>
                <q-tooltip v-else>Update this package</q-tooltip>
              </q-btn>
              <q-btn
                label="Uninstall"
                color="primary"
                no-caps
                outline
                size="12px"
                :disabled="packageStore.blockedPkgs[pkg.id]"
                @click="showAlertDialog(pkg)"
              >
                <q-tooltip v-if="packageStore.blockedPkgs[pkg.id]">
                  {{ t('operationInProgress') }}</q-tooltip
                >
                <q-tooltip v-else>Uninstall this package</q-tooltip></q-btn
              >
            </div>
          </div>
          <div class="pm-card-content">
            {{ pkg.description ? pkg.description : pkg.label }}
            <a
              target="_blank"
              v-if="pkg.sltPropertyMap?.releaseNotesUrl"
              :href="pkg.sltPropertyMap.releaseNotesUrl"
              rel="noopener noreferrer"
              class="click-link release-notes"
              :id="`releaseNotesLink_${pkg.id}_${pkg.version}`"
            >
              Release Notes
            </a>
          </div>
          <div
            v-if="
              getLaunchItems(pkg).length > 0 &&
              !packageStore.blockedPkgs[pkg.id]
            "
            class="install-path-row"
          >
            <span class="install-path-label">Install Path:</span>
            <q-input
              class="install-path-field"
              :class="{
                'install-path-field--copied': isInstallPathCopied(pkg),
              }"
              :model-value="getInstallPath(pkg)"
              :title="getInstallPath(pkg)"
              dense
              outlined
              readonly
            >
              <template #append>
                <q-btn
                  class="install-path-copy-button"
                  :aria-label="
                    isInstallPathCopied(pkg)
                      ? 'Install path copied'
                      : 'Copy install path'
                  "
                  :color="isInstallPathCopied(pkg) ? 'primary' : 'grey-7'"
                  :icon="
                    isInstallPathCopied(pkg) ? mdiCheck : mdiContentCopy
                  "
                  dense
                  flat
                  round
                  @click.stop="copyInstallPath(pkg)"
                >
                  <q-tooltip>
                    {{ isInstallPathCopied(pkg) ? 'Copied' : 'Copy path' }}
                  </q-tooltip>
                </q-btn>
              </template>
            </q-input>
          </div>
        </div>
      </div>
    </q-scroll-area>
    <AlertDialog v-model="showAlert" title="Are you sure?">
      <template #text>
        <div>
          Are you sure you want to uninstall this package? It can be reinstalled
          later using the
          <span style="color: var(--alerts); font-weight: 700"
            >Advanced Installation option.</span
          >
        </div>
      </template>
      <template #action>
        <q-btn
          :label="`Uninstall ${curPkg?.label}`"
          @click="postUninstall(curPkg)"
          color="negative"
          class="confirm-btn"
          id="uninstallAllBtn"
          outline
          title="Uninstall this package"
        />
      </template>
    </AlertDialog>
  </div>
</template>
<script setup lang="ts">
import AlertDialog from 'src/components/dialogs/AlertDialog.vue';
import PackageLaunchButton from 'src/components/PackageLaunchButton.vue';
import {
  mdiCheck,
  mdiClose,
  mdiContentCopy,
} from '@quasar/extras/mdi-v5';
import { useRoute } from 'vue-router';
import { computed, onBeforeUnmount, ref } from 'vue';
import { usePackageStore } from 'src/stores/package';
import { LaunchListItem, Pkg, PkgDomain } from 'src/models/models';
import { useI18n } from 'vue-i18n';
import { copyToClipboard, uid, useQuasar } from 'quasar';
const { t } = useI18n();
const route = useRoute();
const packageStore = usePackageStore();
const $q = useQuasar();


const emit = defineEmits(['close']);
const showAlert = ref(false);
const curPkg = ref<Pkg | null>(null);
const copiedPackages = ref<Record<string, boolean>>({});
const copyResetTimers = new Map<string, ReturnType<typeof setTimeout>>();

const pkgDomain = computed(() => {
  const pkgDomains = packageStore.locatePkgsCategorised[
    String(route.params.pkgtype)
  ] as PkgDomain | undefined;
  if (pkgDomains) {
    return pkgDomains[String(route.params.pkgid)];
  }
  return null;
});

const postUpdate = (pkg: Pkg) => {
  packageStore.postUpdate([pkg]);
};

const getLaunchItems = (pkg: Pkg): LaunchListItem[] => {
  return pkg.launchItems || [];
};

const getInstallPath = (pkg: Pkg): string => {
  return getLaunchItems(pkg)[0]?.packagePath || '';
};

const getPackageKey = (pkg: Pkg): string => {
  return pkg.compositeId || `${pkg.id}/${pkg.version}`;
};

const isInstallPathCopied = (pkg: Pkg): boolean => {
  return Boolean(copiedPackages.value[getPackageKey(pkg)]);
};

const clearCopyResetTimer = (packageKey: string) => {
  const timer = copyResetTimers.get(packageKey);
  if (timer) {
    clearTimeout(timer);
    copyResetTimers.delete(packageKey);
  }
};

const copyInstallPath = async (pkg: Pkg) => {
  const packageKey = getPackageKey(pkg);
  clearCopyResetTimer(packageKey);

  try {
    await copyToClipboard(getInstallPath(pkg));
    copiedPackages.value[packageKey] = true;
    copyResetTimers.set(
      packageKey,
      setTimeout(() => {
        copiedPackages.value[packageKey] = false;
        copyResetTimers.delete(packageKey);
      }, 1600)
    );
  } catch {
    copiedPackages.value[packageKey] = false;
    $q.notify({
      type: 'negative',
      message: 'Failed to Copy to Clipboard',
    });
  }
};

onBeforeUnmount(() => {
  copyResetTimers.forEach((timer) => clearTimeout(timer));
  copyResetTimers.clear();
});

const postLaunch = async (pkg: Pkg, launchItem: LaunchListItem) => {
  const launchPkgId = launchItem.packageVersion
    ? `${launchItem.packageId}/${launchItem.packageVersion}`
    : launchItem.packageId;
  await packageStore
    .postLaunch({
      launchId: launchItem.launchId,
      packageId: launchPkgId
    })
    .then(() => {
      $q.notify({
        type: 'positive',
        message: `Launched ${launchItem.label || pkg.label}`,
        progress: true,
        timeout: 3000,
        actions: [{ icon: 'close', color: 'white' }]
      });
    })
    .catch((error) => {
      const errorMsg =
        error?.response?.data?.error?.toUpperCase() ||
        `Failed to launch ${launchItem.label || pkg.label}!`;
      $q.notify({
        type: 'negative',
        message: errorMsg,
        timeout: 0,
        actions: [{ icon: 'close', color: 'white' }]
      });
    });
};

const showAlertDialog = (pkg: Pkg) => {
  curPkg.value = pkg;
  showAlert.value = true;
};

const postUninstall = async (pkg: Pkg | null) => {
  if (!pkg) return;
  showAlert.value = false;
  packageStore.postUninstall(uid(), [pkg]);
  if ((pkgDomain.value?.pkgs?.length ?? 0) > 1) return;
  emit('close');
};
</script>
<style lang="sass" scoped>
.release-note
  padding-left: 16px
  padding-right: 16px
.confirm-btn
  margin-left: auto
  margin-right: auto
.install-path-row
  align-items: center
  display: flex
  gap: 12px
  padding: 0 16px 16px
  width: 100%
.install-path-label
  flex: 0 0 auto
  font-weight: 700
.install-path-field
  flex: 1 1 auto
  min-width: 0
  :deep(.q-field__control:before)
    border-style: dashed
  :deep(.q-field__native)
    overflow: hidden
    text-overflow: ellipsis
    white-space: nowrap
.install-path-field--copied
  :deep(.q-field__control:after)
    transform: scale3d(1, 1, 1)
.install-path-copy-button
  height: 32px
  min-height: 32px
  min-width: 32px
  width: 32px
</style>
