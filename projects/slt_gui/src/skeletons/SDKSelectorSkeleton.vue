<!--***************************************************************************
 * @file
 * @brief Represent the SDK selection control while version choices load.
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
  <div class="selector-content">
    <q-skeleton
      type="rect"
      class="selector-label"
      style="height: 12px; width: 40px"
    />
    <q-skeleton type="rect" class="selector-dropdown" style="height: 40px" />
    <q-skeleton
      type="rect"
      class="selector-label"
      style="height: 12px; width: 70px"
    />
    <q-scroll-area class="selector-pkgs">
      <div class="package-tile">
        <div class="package-checkbox">
          <q-skeleton type="rect" style="height: 18px; width: 18px" />
        </div>

        <q-skeleton
          type="circle"
          class="package-avatar"
          style="height: 30px; width: 30px"
        />

        <div class="package-content">
          <div class="package-title">
            <q-skeleton type="rect" style="height: 16px; width: 90px" />
          </div>
          <div class="package-description">
            <q-skeleton type="rect" style="height: 14px; width: 120px" />
          </div>
        </div>
      </div>
      <div class="package-tile">
        <div class="package-checkbox">
          <q-skeleton type="rect" style="height: 18px; width: 18px" />
        </div>

        <q-skeleton
          type="circle"
          class="package-avatar"
          style="height: 30px; width: 30px"
        />

        <div class="package-content">
          <div class="package-title">
            <q-skeleton type="rect" style="height: 16px; width: 80px" />
          </div>
          <div class="package-description">
            <q-skeleton type="rect" style="height: 14px; width: 250px" />
          </div>
        </div>
      </div>
      <div class="package-tile">
        <div class="package-checkbox">
          <q-skeleton type="rect" style="height: 18px; width: 18px" />
        </div>

        <q-skeleton
          type="circle"
          class="package-avatar"
          style="height: 30px; width: 30px"
        />

        <div class="package-content">
          <div class="package-title">
            <q-skeleton type="rect" style="height: 16px; width: 60px" />
          </div>
          <div class="package-description">
            <q-skeleton type="rect" style="height: 14px; width: 200px" />
          </div>
        </div>
      </div>
    </q-scroll-area>
  </div>
</template>
<script setup lang="ts"></script>

<style lang="sass" scoped>

.selector-label
    font-size: 12px
    line-height: 12px
    font-weight: 700
    color: var(--h1-headers)
    margin-bottom: 14px
    margin-top: 14px
    width: 100%
.selector-content
    display: flex
    padding: 0px 24px 0px 24px
    flex-wrap: wrap
    .selector-dropdown
        width: 100%
        margin-bottom: 14px
    .selector-pkgs
        height: calc(65vh - 250px)
        width: 100%
.package-tile
    min-height: 60px
    border-top: 1px solid #F2F2F2
    border-bottom: 1px solid #F2F2F2
    background: var(--background-2)
    flex-basis: 100%
    display: flex
    color: var(--text-1-alpha)
    padding: 14px 0 14px 0px
    position: relative
    .package-checkbox
      padding: 4px 0px 4px 0px
      margin-right: 14px
    .package-avatar
      display: flex
      margin-right: 14px
    .package-content
      display: flex
      flex-direction: column
      .package-title
          font-size: 16px
          font-weight: 500
          line-height: 16px
          text-transform: capitalize
      .package-description
          font-size: 14px
          line-height: 14px
          margin-top: 12px
          text-transform: capitalize
      .package-release-notes
          font-size: 14px
          line-height: 14px
          margin-top: 18px
.package-tile:last-of-type
    margin-bottom: 14px
</style>
