<!--***************************************************************************
 * @file
 * @brief Import and export package selection recipes from the advanced wizard step.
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

    <q-file
      v-model="file"
      accept=".toml"
      @update:model-value="importRecipe"
      ref="recipeImport"
      v-show="false"
    >
    </q-file>
    <q-btn
      @click="recipeImportRef?.pickFiles()"
      label="Import Recipe"
      :icon="mdiImport"
      no-caps
      flat
      style="margin-left: auto"
      :disable="packageStore.currentPkgs?.length === 0"
    />
    <q-btn
      label="Export Recipe"
      @click="exportRecipe"
      :icon="mdiExport"
      no-caps
      flat
      :disable="packageStore.currentPkgs?.length === 0"
    />
  </div>
</template>

<script setup lang="ts">
import { useQuasar } from 'quasar';
import { ref, useTemplateRef } from 'vue';
import { useRoute } from 'vue-router';
import type { RouteLocationNormalizedLoaded } from 'vue-router';
import { usePackageStore } from 'src/stores/package';
import { mdiImport, mdiExport } from '@quasar/extras/mdi-v4';

const packageStore = usePackageStore();
const $q = useQuasar();
const recipeImportRef = useTemplateRef('recipeImport');

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { title: string };
};

const file = ref<File | null>(null);

const importRecipe = async () => {
  if (file.value) {
    $q.loading.show({
      message: `Importing recipe ${file.value.name}`,
      spinnerColor: 'primary',
      delay: 400,
    });
    await packageStore
      .postImportRecipe(file.value)
      .catch((e: Error) => {
        console.error(e);
        $q.notify({
          type: 'negative',
          message: e.message,
        });
      })
      .finally(() => {
        $q.loading.hide();
        file.value = null;
      });
  }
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
</style>
<style lang="sass">
.installer-stepper-message .q-field--float .q-field__label
  transform: none !important
.installer-stepper-message
  .q-btn
    color: rgba(51, 51, 51, 0.8)
    .q-icon
      color: #000000
</style>
