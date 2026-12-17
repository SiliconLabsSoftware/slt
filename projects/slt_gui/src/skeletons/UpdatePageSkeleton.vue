<!--***************************************************************************
 * @file
 * @brief Assemble the update page placeholders while checking for updates.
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
  <div class="update-page">
    <div class="update-header">
      <div class="update-title">Product Updates</div>
      <div class="update-buttons">
        <q-skeleton type="QBtn" class="update-button" style="width: 130.08px" />
        <q-skeleton
          type="QBtn"
          class="update-button"
          style="width: 87.38; margin-left: 16px"
        />
      </div>
    </div>
    <div class="update-packages">
      <UpdateRow v-for="n in 3" :key="n"> </UpdateRow>
    </div>
  </div>
</template>
<script setup lang="ts">
import UpdateRow from 'src/skeletons/UpdateRowSkeleton.vue';
</script>

<style lang="sass" scoped>
.update-page
    padding: 32px
    width: 100%
    .update-header
        display: flex
        align-items: center
        .update-title
            color: var(--q-primary)
            font-size: 26px
        .update-buttons
            margin-left: auto
            display: flex
            .update-button
              margin-left: 16px
    .update-packages
        margin-top: 46px
        display: flex
        width: 100%
        flex-wrap: wrap
        height: fit-content
        padding-left: 16px
        padding-right: 16px
</style>
<style lang="sass"></style>
