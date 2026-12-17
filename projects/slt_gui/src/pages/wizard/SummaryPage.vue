<!--***************************************************************************
 * @file
 * @brief Present the results of the wizard's installation operation.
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
  <q-scroll-area style="height: 100%">
    <InstallSummary :operationId="packageStore.wizardOperationId" />
  </q-scroll-area>
</template>

<script setup lang="ts">
import { usePackageStore } from 'src/stores/package';
import InstallSummary from 'src/components/InstallSummary.vue';

const packageStore = usePackageStore();
</script>
<style lang="sass"></style>
