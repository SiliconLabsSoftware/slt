<!--***************************************************************************
 * @file
 * @brief Host the routed GUI and manage its WebSocket connection while mounted.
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
  <router-view />
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount } from 'vue';
import { useRouter } from 'vue-router';
import { WebSocketManager } from 'src/services';

const router = useRouter();

onMounted(async () => {
  await router.isReady();
  const wsManager = WebSocketManager.getInstance();
  wsManager.create();
});

onBeforeUnmount(() => {
  const wsManager = WebSocketManager.getInstance();
  wsManager.close();
});
</script>
