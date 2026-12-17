<!--***************************************************************************
 * @file
 * @brief Render separators and clickable actions from a list of menu items.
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
  <q-menu v-if="props.items?.length > 0" :model-value="isOpen">
    <q-list
      class="context-menu"
      v-for="item in props.items"
      :key="item"
      style="min-width: 100px"
    >
      <q-separator v-if="item.type === 'separator'" />
      <q-item v-else clickable v-close-popup @click="item.action()">
        <q-tooltip v-if="item.tooltip">{{ item.tooltip }}</q-tooltip>
        <q-item-section>
          <span>
            <q-icon size="xs" :name="item.icon" />
            {{ item.label }}
          </span>
        </q-item-section>
      </q-item>
    </q-list>
  </q-menu>
</template>

<script setup>
const props = defineProps({
  items: {
    type: Array,
    default: () => [],
  },
  isOpen: {
    type: Boolean,
    default: false,
  },
});
</script>

<style lang="sass" scoped>
.context-menu
  color: var(--dove-gray)
</style>
