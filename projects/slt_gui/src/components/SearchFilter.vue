<!--***************************************************************************
 * @file
 * @brief Edit the text filter and indicate when a search is active.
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
  <span class="search-filter-wrapper">
    <q-btn
      :icon="mdiMagnify"
      flat
      size="11px"
      round
      :color="modelValue ? 'primary' : undefined"
    >
      <q-menu :offset="menuOffset">
        <q-list>
          <q-item class="q-pa-sm">
            <q-input
              :model-value="modelValue"
              @update:model-value="onUpdate"
              outlined
              dense
              clearable
              autofocus
              style="min-width: 200px"
              class="q-pa-none q-ma-none"
            />
          </q-item>
        </q-list>
      </q-menu>
    </q-btn>
    <div v-if="modelValue" class="filter-active-dot" />
  </span>
</template>

<script setup lang="ts">
import { mdiMagnify } from '@quasar/extras/mdi-v5';

const props = withDefaults(
  defineProps<{
    modelValue: string;
    menuOffset?: [number, number];
  }>(),
  {
    modelValue: '',
    menuOffset: () => [-50, -30],
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

function onUpdate(newVal: string | number | null) {
  emit('update:modelValue', newVal === null ? '' : String(newVal));
}
</script>

<style lang="sass" scoped>
.search-filter-wrapper
  position: relative
  display: inline-block
.filter-active-dot
  position: absolute
  top: 2px
  right: 2px
  width: 8px
  height: 8px
  border-radius: 50%
  background: var(--alerts)
  z-index: 100
  pointer-events: none
</style>
