<!--***************************************************************************
 * @file
 * @brief Provide expand, collapse, and filter controls for grouped package lists.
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
  <div class="q-pt-xs toolbar">
    <q-btn
      :icon="mdiCollapseAllOutline"
      flat
      size="sm"
      round
      color="dove-gray"
      class="q-ml-sm"
      @click="collapseAll"
    />
    <q-btn
      :icon="mdiExpandAllOutline"
      flat
      size="sm"
      round
      color="dove-gray"
      @click="expandAll"
    />
    <span class="float-right q-pr-sm">
      <SearchFilter
        :model-value="props.filterValue"
        @update:model-value="updateFilter"
      />
    </span>
  </div>
</template>

<script setup lang="ts">
import {
  mdiCollapseAllOutline,
  mdiExpandAllOutline,
} from '@quasar/extras/mdi-v5';
import SearchFilter from 'src/components/SearchFilter.vue';
const props = defineProps({
  filterValue: {
    type: String,
    default: '',
  },
});

const emit = defineEmits([
  'expandAll',
  'collapseAll',
  'setFilter',
  'updateFilter',
]);

function expandAll() {
  emit('expandAll');
}

function collapseAll() {
  emit('collapseAll');
}

function updateFilter(newVal: string | number | null) {
  if (newVal === null) {
    newVal = '';
  }

  emit('updateFilter', newVal);
}
</script>

<style lang="sass" scoped>
.body--light .toolbar
  border-bottom: solid 1px var(--alto)
.body--dark .toolbar
  //DOTO
  //border-bottom: solid 1px $background-dark-3
.toolbar
  height: 42px
</style>
