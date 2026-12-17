<!--***************************************************************************
 * @file
 * @brief Confirm bulk package removal and track the uninstall operation.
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
  <AlertDialog
    v-model="showAlert"
    title="Uninstall All Packages"
    :disableClose="uninstalling"
    id="uninstallAllPkgsDialog"
  >
    <template #text>
      <div id="uninstallAllPkgsWarningMsg">
        <span style="color: var(--alerts); font-weight: 700">Warning:</span>
        This action will uninstall your currently active installation.
        All Simplicity components, tools, and SDKs in that active installation will be uninstalled.
        The Simplicity Installer will remain installed, but all development tools
        and associated resources installed by Simplicity Installer will be
        removed. Proceed only if you no longer need these packages.
      </div>
    </template>
    <template #action>
      <q-btn
        v-if="!uninstalling"
        label="Uninstall all Packages"
        @click="uninstallAllPackages"
        color="negative"
        class="confirm-btn"
        id="uninstallAllBtn"
        outline
        title="Uninstall all installed Packages"
      />

      <div v-else id="uninstallAllPkgsProgressBar" class="uninstall-progress">
        <div id="uninstallAllPkgsProgressBarMainTitle" class="uninstall-label">
          {{ progress?.label }}
        </div>
        <q-linear-progress
          size="20px"
          indeterminate
          :value="progress.progress / 100"
          color="negative"
          rounded
        />
        <div id="uninstallAllPkgsProgressBarSubTitle" class="uninstall-sub-label">
          {{ progress?.subLabel }}
        </div>
      </div>
    </template>
  </AlertDialog>

  <ResultDialog v-model="resultDialog" :progress="progress" />
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { uid, useQuasar } from 'quasar';
import { usePackageStore } from 'src/stores/package';
import AlertDialog from 'src/components/dialogs/AlertDialog.vue';
import ResultDialog from 'src/components/dialogs/ResultDialog.vue';
const $q = useQuasar();

const packageStore = usePackageStore();
const resultDialog = ref(false);
const uninstalling = ref(false);
const uninstallId = ref('');
const emit = defineEmits(['update:modelValue']);

const props = defineProps({
  modelValue: {
    type: Boolean,
    required: true,
  },
});

const showAlert = computed({
  get: () => props['modelValue'],
  set: (value: boolean) => emit('update:modelValue', value),
});

const progress = computed(() => {
  return packageStore.getProgress(uninstallId.value);
});

watch(
  () => progress.value.status,
  (status) => {
    if (status === 'success' || status === 'error') {
      showAlert.value = false;
      resultDialog.value = true;
      uninstalling.value = false;
    }
  }
);

const uninstallAllPackages = async () => {
  uninstallId.value = uid();
  uninstalling.value = true;
  await packageStore.getLocate().then(() => {
    if (packageStore.locatePkgs.length === 0) {
      uninstalling.value = false;
      $q.notify({
        type: 'negative',
        message: 'No packages found to uninstall.',
        progress: true,
        timeout: 2000,
        actions: [{ icon: 'close', color: 'white' }],
      });
      return;
    }

    packageStore.postUninstall(uninstallId.value, packageStore.locatePkgs);
  });
};
</script>
<style lang="sass" scoped>
.confirm-btn
  margin-left: auto
  margin-right: auto
.uninstall-progress
    border-top: 1px solid var(--divider-lines)
    border-bottom: 1px solid var(--divider-lines)
    color: var(--h1-headers)
    padding: 0px 24px 0px 24px
    width: 100%
    .uninstall-label
      font-size: 12px
      line-height: 12px
      padding: 11px 0 8px 0
    .uninstall-sub-label
      font-size: 10px
      line-height: 10px
      padding: 11px 0 8px 0
</style>
