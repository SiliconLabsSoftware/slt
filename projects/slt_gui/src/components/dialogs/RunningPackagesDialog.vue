<!--***************************************************************************
 * @file
 * @brief List processes blocking an operation and offer retry, stop, or cancel.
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
    title="Running Processes"
    :disable-close="false"
    id="runningProcessesDialog"
    @update:model-value="onAlertClose"
  >
    <template #text>
      <div class="running-message">
        The following processes are currently running and need to be stopped to continue {{ operationType }}:
      </div>
      <div class="running-list">
        <div
          v-for="pkg in runningPkgs"
          :key="pkg.id + (pkg.version || '')"
          class="running-pkg"
        >
          <div class="running-pkg-label">{{ pkg.label || pkg.id }}</div>
          <ul
            v-if="pkg.processes?.length"
            class="running-processes"
          >
            <li
              v-for="proc in pkg.processes"
              :key="proc.pid"
              class="running-process"
            >
              {{ proc.name || 'Process' }} (PID {{ proc.pid }})
            </li>
          </ul>
        </div>
      </div>
      <div class="running-question">
        Do you want Simplicity Installer to attempt to stop these processes and their dependencies now?
      </div>
    </template>
    <template #action>
      <q-btn
        flat
        label="Cancel"
        color="grey"
        @click="closeAndCancel"
        id="runningDialogCancelBtn"
      />
      <q-btn
      style="margin-left: auto"
        label="Try again"
        color="primary"
        flat
        outline
        @click="onTryAgain"
        id="runningDialogTryAgainBtn"
      />
      <q-btn
        color="primary"
        style="margin-left: 16px"
        label="Stop Processes"
        unelevated
        @click="onStopThem"
        id="runningDialogStopBtn"
      />
    </template>
  </AlertDialog>
</template>

<script setup lang="ts">
import { ref} from 'vue';
import { useDialogPluginComponent } from 'quasar';
import AlertDialog from 'src/components/dialogs/AlertDialog.vue';

defineEmits([...useDialogPluginComponent.emits]);

import type { Pkg } from 'src/models/models';

defineProps({
  runningPkgs: {
    type: Array as () => Pkg[],
    required: true,
  },
  operationType: {
    type: String,
    required: true,
  },
});

const showAlert = ref(true);
const {  onDialogOK,  } =
  useDialogPluginComponent();


function onAlertClose(value: boolean) {
 if (!value) {
  closeAndOk({ action: 'cancel' });
  }
}

function closeAndOk(payload: { action: string }) {
 showAlert.value = false;
  onDialogOK(payload);
}

function closeAndCancel() {
 showAlert.value = false;
 closeAndOk({ action: 'cancel' });
}

function onStopThem() {
  closeAndOk({ action: 'stop' });
}

function onTryAgain() {
  closeAndOk({ action: 'tryAgain' });
}
</script>

<style lang="sass" scoped>
.running-message
  color: var(--body-copy)
  font-size: 16px
  font-weight: 500

.running-list
  color: var(--alerts)
  font-weight: 500
  margin-top: 14px

.running-pkg
  margin-bottom: 8px

.running-pkg-label
  font-weight: 600

.running-processes
  margin: 4px 0 0 0
  padding-left: 20px

.running-process
  margin-bottom: 2px

.running-question
  margin-top: 16px
  color: var(--body-copy)
  font-size: 16px
  font-weight: 500
</style>
