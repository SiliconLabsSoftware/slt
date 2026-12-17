<!--***************************************************************************
 * @file
 * @brief Present a persistent alert with caller-supplied message and action slots.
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
  <q-dialog ref="dialogRef" v-model="showDialog" persistent>
    <div class="dialog-wrapper">
      <div class="dialog-header">
        <q-icon v-if="showIcon" :name="mdiAlert" size="24px" color="negative"></q-icon>
        <div :style="showIcon ? 'margin-left: 14px' : ''">{{ title }}</div>
        <q-btn
          flat
          dense
          :icon="mdiWindowClose"
          v-close-popup
          style="margin-left: auto"
          :disabled="disableClose"
          id="closeAlertDialog"
          title="Close this dialog"
        />
      </div>
      <div class="dialog-text">
        <slot name="text"></slot>
      </div>
      <slot name="action"></slot>
    </div>
  </q-dialog>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { mdiWindowClose, mdiAlert } from '@quasar/extras/mdi-v5';

const dialogRef = ref(null);
defineExpose({ dialogRef });

const emit = defineEmits(['update:modelValue']);

const props = defineProps({
  modelValue: {
    type: Boolean,
    required: true,
  },
  title: {
    type: String,
    default: '',
  },
  disableClose: {
    type: Boolean,
    required: false,
  },
  showIcon: {
    type: Boolean,
    default: true,
  },
});

const showDialog = computed({
  get: () => props['modelValue'],
  set: (value: boolean) => emit('update:modelValue', value),
});
</script>
<style lang="sass" scoped>
.dialog-wrapper
  border: 1px solid var(--primary-borders)
  border-radius: 8px
  background: var(--bg-1-platform-default)
  padding: 24px 24px 24px 24px
  display: flex
  flex-wrap: wrap
  .dialog-header
    color: var(--h1-headers)
    font-weight: 700
    font-size: 20px
    line-height: 24px
    display: flex
    align-items: center
    width: 100%
  .dialog-text
    color: var(--body-copy)
    font-size: 16px
    font-weight: 400
    padding: 24px 0px 24px 0px
    width: 100%
</style>
