<!--***************************************************************************
 * @file
 * @brief Export the current package selection as a recipe during customization.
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
  <div class="installer-stepper-message">
    <div id="headerTitle">{{ route.meta.title }}</div>
    <q-btn
      label="Export Recipe"
      @click="exportRecipe"
      :icon="mdiExport"
      no-caps
      flat
      style="margin-left: auto"
      :disable="packageStore.currentPkgs?.length === 0"
    />
  </div>
</template>

<script setup lang="ts">
import { useQuasar } from 'quasar';
import { usePackageStore } from 'src/stores/package';
import { useRoute } from 'vue-router';
import { ButtonOption } from 'src/models/models';
import type { RouteLocationNormalizedLoaded } from 'vue-router';
import { mdiExport } from '@quasar/extras/mdi-v4';
const $q = useQuasar();
const packageStore = usePackageStore();
const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { title: string; reviewButton: ButtonOption };
};

const exportRecipe = async () => {
  $q.loading.show({
    message: 'Exporting recipe ',
    spinnerColor: 'primary',
    delay: 400,
  });
  await packageStore
    .postExportRecipe(packageStore.currentPkgs)
    .catch((e: Error) => {
      console.error(e);
      $q.notify({
        type: 'negative',
        message: e.message,
      });
    })
    .finally(() => {
      $q.loading.hide();
    });
};
</script>

<style lang="sass" scoped>
.installer-stepper-message
    height: 62px
    border-bottom: 1px solid rgba(51, 51, 51, 0.18)
    display: flex
    align-items: center
    padding-left: 24px
    padding-right: 24px
    div
        font-size: 20px
        color: var(--text-1)
    a
        margin-left: auto
        font-size: 14px
</style>
