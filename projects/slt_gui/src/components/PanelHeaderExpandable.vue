<!--***************************************************************************
 * @file
 * @brief Toggle a panel section and remember its expanded state.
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
  <q-expansion-item
    switch-toggle-side
    expand-separator
    :label="title"
    class="expansion"
    header-class="header-expansion"
    expand-icon-class="header-expansion-icon"
    :model-value="expandedModel"
    @update:model-value="setExpanded"
  >
    <slot></slot>
  </q-expansion-item>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useQuasar } from 'quasar';

const props = defineProps({
  title: {
    type: String,
    default: '',
  },
});
const key = `panel-expanded-${props.title}`;
const $q = useQuasar();
const panelExpanded = $q.localStorage.getItem(key);

const expandedModel = ref(
  panelExpanded === null ? true : Boolean(panelExpanded)
);
const storeExpanded = (expanded: boolean) => {
  $q.localStorage.set(key, expanded);
};

const setExpanded = (expanded: boolean) => {
  expandedModel.value = expanded;
  storeExpanded(expanded);
};

defineExpose({ setExpanded });
</script>

<style lang="sass" scoped>
.expansion
    width: 100%
</style>
<style lang="sass">
.header-expansion
    font-size: 10px
    background-color: rgba(113, 113, 113, 0.1)
    color: var(--dove-gray)
    height: 24px
    min-height: unset
    line-height: 1.2
    font-weight: bold
    padding: 0

.header-expansion-icon
    min-width: fit-content
    padding-left: 9px
    padding-right: 3px
    .q-icon
        font-size: 22px
</style>
