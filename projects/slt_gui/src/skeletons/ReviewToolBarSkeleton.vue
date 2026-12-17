<!--***************************************************************************
 * @file
 * @brief Show a placeholder for review controls until selections are available.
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
  <div class="review-toolbar">
    <q-skeleton class="skeleton-checkbox"></q-skeleton>
    <q-skeleton class="skeleton-license-text"></q-skeleton>
  </div>
</template>

<style lang="sass" scoped>
.review-toolbar
    height: 40px
    max-height:40px
    padding: 0 30px 0 30px
    display: flex
    align-items: center
    background-color: var(--background-2)
    border-bottom: 1px solid #d9d9d9
    .skeleton-checkbox
        width: 21px
        height: 21px
        margin-right: 14px
    .skeleton-license-text
        width: 93px
        height:21px
</style>
