<!--***************************************************************************
 * @file
 * @brief Render a selectable side-panel entry and emit requests to open it.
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
  <div
    class="panel-entry studio-item-selected"
    :class="(selected ? 'panel-selected' : '') + (canUpdate ? 'canupdate' : '')"
    v-ripple
    @click="open"
  >
    <div class="icon-wrapper" v-if="icon">
      <q-icon class="entry-icon" :name="icon" />
    </div>
    <div class="text-title">
      {{ title }}
    </div>
    <div class="entry-overlay-wrapper" @click.prevent></div>
  </div>
</template>

<script setup lang="ts">
defineProps({
  title: {
    type: String,
    default: '',
  },
  description: {
    type: String,
    default: '',
  },
  icon: {
    type: String,
    default: '',
  },
  selected: {
    type: Boolean,
    default: false,
  },
  canUpdate: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits(['open']);
const open = () => {
  emit('open');
};
</script>

<style lang="sass" scoped>
.entry-overlay-wrapper
    display: none
    height: 100%
    width: 100%
    position: absolute
    top: 0
    left: 0
    background-color: var(--primary-select)

.panel-entry:hover
    .entry-overlay-wrapper
        display: block
.panel-entry
    height: 68px
    display: flex
    border-bottom: solid 1px var(--alto)
    cursor: pointer
    position: relative
    color: var(--dove-gray)
    width: 100%
    user-select: none
    background-color: var(--background-2)
    .icon-wrapper
        margin-left: 18px
        margin-right: 18px
        display: flex
        align-items: center
        justify-content: center
        .entry-icon
            font-size: 24px
    .text-title
        overflow: hidden
        white-space: nowrap
        font-weight: 700
        font-size: 12px
        line-height: 12px
        align-items: center
        display: flex

.canupdate:after
  content: '1'
  position: absolute
  background: #D91E2A
  display: flex
  color: white
  border-radius: 20px
  height: 16px
  width: 16px
  font-size: 10px
  font-weight: 500
  z-index: 100
  right: 17px
  top: calc(50% - 8px)
  justify-content: center

.panel-selected
  color: white !important
  background-color: var(--q-primary)
</style>
