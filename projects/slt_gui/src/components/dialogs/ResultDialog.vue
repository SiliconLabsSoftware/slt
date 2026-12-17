<!--***************************************************************************
 * @file
 * @brief Open an installation summary for a specific package operation.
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
  <q-dialog v-model="showComp" id="resultDialog">
    <div class="result-dialog">
      <q-toolbar class="result-toolbar" bordered>
        <q-toolbar-title id="resultDialogTitle">{{ progress.label }}</q-toolbar-title>
        <q-btn
          flat
          dense
          :icon="mdiWindowClose"
          v-close-popup
          style="margin-left: auto"
        />
      </q-toolbar>

      <div class="result-body">
        <InstallSummary :operationId="progress.operationId" />
      </div>
    </div>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { Progress } from 'src/models/models';
import InstallSummary from 'src/components/InstallSummary.vue';
import { mdiWindowClose } from '@quasar/extras/mdi-v5';

const emit = defineEmits(['update:modelValue']);

const props = defineProps({
  modelValue: {
    type: Boolean,
    required: true,
  },
  progress: {
    type: Object as () => Progress,
    required: true,
  },
});

const showComp = computed({
  get: () => props['modelValue'],
  set: (value: boolean) => emit('update:modelValue', value),
});
</script>
<style lang="sass" scoped>
.result-dialog
  background: var(--bg-2-body)
  min-width: 70%
  .result-toolbar
    background: var(--background-1)
    color: var(--text-1)
    font-size: 20px
    font-weight: 400 !important
    border: 1px solid #d9d9d9
    height: 62px
    padding-left: 24px
  .result-body
    max-height: 80vh
    overflow: auto
    padding: 8px 16px 16px 16px
</style>
