<!--***************************************************************************
 * @file
 * @brief Request an installer log export and report the result to the user.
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
  <div class="settings-panel">
    <div class="settings-panel__title">Export Logs</div>
    <q-card flat bordered class="settings-panel__card">
      <q-card-section>
        <p class="text-body2 q-mb-md">
          Export the current log files as a zip archive for troubleshooting.
        </p>
        <q-btn
          label="Export Logs"
          icon="download"
          color="primary"
          unelevated
          no-caps
          :loading="loading"
          @click="exportLogs"
        />
        <div v-if="errorMsg" class="text-negative q-mt-sm text-caption">{{ errorMsg }}</div>
      </q-card-section>
    </q-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { usePackageStore } from 'src/stores/package';

const packageStore = usePackageStore();
const loading = ref(false);
const errorMsg = ref('');

async function exportLogs() {
  loading.value = true;
  errorMsg.value = '';
  try {
    await packageStore.postExportLogs();
  } catch (e: any) {
    errorMsg.value = e?.message ?? 'Failed to export logs';
  } finally {
    loading.value = false;
  }
}
</script>

<style lang="sass" scoped>
.settings-panel
  padding: 24px
  &__title
    font-size: 16px
    font-weight: 600
    margin-bottom: 16px
    color: var(--text-1-alpha)
  &__card
    border-radius: 4px
</style>
