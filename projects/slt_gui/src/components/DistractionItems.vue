<!--***************************************************************************
 * @file
 * @brief Show resource tiles and open their links in the browser or desktop shell.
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
    class="tile"
    v-for="distraction in metaStore.distractions"
    :key="distraction.id"
  >
    <q-icon :name="distraction.icon" class="tile-icon" color="primary" />
    <div class="tile-text">
      <div :id="`wizardResourceTitle_${distraction.id}`" class="title">
        {{ distraction.label }}
      </div>
      <div
        :id="`wizardResourceDescription_${distraction.id}`"
        class="description"
      >
        {{ distraction.description }}
      </div>
    </div>
    <q-btn
      :id="`wizardResourceOpenBtn_${distraction.id}`"
      :label="distraction.buttonLabel"
      class="button-secondary"
      color="primary"
      outline
      no-caps
      @click="openDistraction(distraction.url)"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { useMetaStore } from 'src/stores/meta';

const metaStore = useMetaStore();

onMounted(() => {
  if (metaStore.distractions && metaStore.distractions.length === 0)
    metaStore.getDistractions();
});

const openDistraction = (url: string) => {
  if (window.electronAPI) {
    window.electronAPI.openExternalUrl(url);
  } else {
    window.open(url, '_blank');
  }
};
</script>

<style lang="sass" scoped>
.tile
    display: flex
    align-items: center
    padding: 24px
    background-color: var(--background-2)
    border: solid 1px var(--alto)
    border-radius: 4px

    .tile-icon
        font-size: 32px
        margin-left: 11px
        margin-right: 23px
    .tile-text
        height: 100%
        display: flex
        flex-direction: column
        justify-content: center
        margin-right: 16px
        .title
            font-size: 18px
            line-height: 21px
            font-weight: 600
            letter-spacing: 0.34px
            margin-bottom: 8px
            color: var(--text-1)
        .description
            font-size: 12px
            letter-spacing: 0.05px
            line-height: 14px
            color: var(--text-2)
    .button-secondary
        height: 36px
        min-width: 116px
        width: 116px
        margin-left: auto
</style>
