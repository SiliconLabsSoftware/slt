<!--***************************************************************************
 * @file
 * @brief Drive wizard navigation from the current route's button definitions.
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
  <div class="nav-wrapper">
    <div class="nav-buttons-left">
      <q-btn
        v-if="route.meta.leftBtn?.visible && backVisible"
        @click="
          route.meta.leftBtn.action
            ? route.meta.leftBtn.action()
            : setPage(route.meta.leftBtn.page)
        "
        color="primary"
        :label="route.meta.leftBtn?.label"
        :outline="route.meta.leftBtn?.outline"
        :flat="route.meta.leftBtn?.flat"
        :disabled="!route.meta.leftBtn.enabled"
        class="q-ml-sm"
        id="nav_left_btn"
      />
    </div>
    <div class="nav-buttons-right">
      <q-btn
        v-if="route.meta.rightLeftBtn?.visible"
        @click="
          route.meta.rightLeftBtn.action
            ? route.meta.rightLeftBtn.action()
            : setPage(route.meta.rightLeftBtn.page)
        "
        color="primary"
        :label="route.meta.rightLeftBtn?.label"
        :outline="route.meta.rightLeftBtn?.outline"
        :flat="route.meta.rightLeftBtn?.flat"
        :disabled="!route.meta.rightLeftBtn.enabled"
        class="q-ml-sm"
        id="nav_right_left_btn"
      />
      <q-btn
        v-if="route.meta.rightRightBtn?.visible"
        @click="
          route.meta.rightRightBtn.action
            ? route.meta.rightRightBtn.action()
            : setPage(route.meta.rightRightBtn.page)
        "
        color="primary"
        :label="route.meta.rightRightBtn?.label"
        :outline="route.meta.rightRightBtn?.outline"
        :flat="route.meta.rightRightBtn?.flat"
        :disabled="!route.meta.rightRightBtn.enabled || !nextEnabled"
        id="nav_right_right_btn"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter, useRoute } from 'vue-router';
import { ButtonOption } from 'src/models/models';
import type { RouteLocationNormalizedLoaded } from 'vue-router';

defineProps({
  backVisible: {
    type: Boolean,
    default: true,
  },
  nextEnabled: {
    type: Boolean,
    default: true,
  },
});

const emit = defineEmits(['update:page']);

const router = useRouter();

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: {
    leftBtn: ButtonOption;
    rightLeftBtn: ButtonOption;
    rightRightBtn: ButtonOption;
  };
};

const setPage = (newPage: string) => {
  router.push({ name: newPage });
  emit('update:page', newPage);
};
</script>
<style lang="sass" scoped>

.nav-wrapper
    padding: 0 24px 0 24px
    background-color: var(--background-2)
    height: 60px
    border-top: 1px solid #d9d9d9
    display: flex
    align-items: center
    .nav-buttons-left
        width: fit-content
    .nav-buttons-right
        width: fit-content
        margin-left: auto
        button
            margin-left: 18px
</style>
