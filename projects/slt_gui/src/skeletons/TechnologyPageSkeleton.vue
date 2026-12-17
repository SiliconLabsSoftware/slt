<!--***************************************************************************
 * @file
 * @brief Lay out placeholder choices for the technology selection step.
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
  <div class="header">
    <q-skeleton type="rect" class="check-all" />
    <q-skeleton type="rect" class="check-all-text" />
  </div>
  <div class="tech-wrapper">
    <fieldset class="platform">
      <legend>REQUIRED PACKAGES</legend>
      <q-skeleton
        type="rect"
        class="technology-tile technology-tile-skeleton"
        v-for="n in 7"
        :key="n"
      />
    </fieldset>

    <fieldset class="add-ons">
      <legend>OPTIONAL PACKAGES</legend>
      <q-skeleton
        type="rect"
        class="technology-tile technology-tile-skeleton"
        v-for="n in 4"
        :key="n"
      />
    </fieldset>
  </div>
</template>
<script setup lang="ts"></script>
<style lang="sass" scoped>


.header
    height: 60px
    border-bottom: 1px solid var(--alto)
    font-size: 20px
    display: flex
    align-items: center
    padding-left: 44px
    user-select: none
    .check-all
        height: 25px
        width: 25px
        margin-right: 5px
    .check-all-text
        height: 25px
        width: 164px
.tech-wrapper
  display: flex
  gap: 24px
  padding: 24px
  .platform
    flex: 2
    flex-grow: 2
  .add-ons
    flex: 1
    flex-grow: 1
  fieldset
      border-radius: 6px
      border: 1px solid rgba(184, 184, 184, 0.25)
      width: 100%
      padding: 14px
      display: flex
      gap: 18px
      flex-wrap: wrap
      max-height: calc(100% - 60px)
      overflow: auto
      user-select: none
      align-content: flex-start
      legend
        color: #B8B8B8
        leading-trim: both
        font-size: 10px
        font-style: normal
        font-weight: 400
        line-height: normal
      .technology-tile
        min-height: 50px
        max-height: 50px
        border-radius: 8px
        flex: 1
        flex-grow: 1
        display: flex
        align-items: center
        font-size: 20px
        color: var(--text-1-alpha)
        position: relative
        padding: 10px 24px 10px 6px
        white-space: nowrap
        line-height: normal
  .add-ons
    .technology-tile
      flex-basis: 100%

.required:hover
  cursor: not-allowed !important

.platform
  .technology-tile
      max-width: calc(50% - 9px)
      min-width: calc(50% - 9px)
  .technology-tile:nth-child(2)
    width: 100%
    min-width: 100%
    max-width: 100%
    .technology-checkbox
      padding-right: 17px
    .technology-icon
      padding-right: 20px

@media only screen and (max-width: 950px)
  .platform
    .technology-tile
      width: 100%
      min-width: 100%
      max-width: 100%
      .technology-checkbox
        padding-right: 17px
      .technology-icon
        padding-right: 20px
</style>
<style lang="sass"></style>
