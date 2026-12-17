<!--***************************************************************************
 * @file
 * @brief Group packages into expandable categories and remember which are open.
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
  <div class="packages-wrapper">
    <q-expansion-item
      header-class="package-expansion-header"
      expand-icon-class="package-expansion-icon"
      class="package-expansion"
      v-for="(category, index) in pkgCategories"
      :key="index"
      @update:model-value="
        (value : boolean) => setLocalStorage(index + '-expansion', value)
      "
      :default-opened="getDefaultOpened(index + '-expansion')"
      :id="`package-expansion-section-${index}`"
    >
      <template v-slot:header>
        <div :id="`pkg-expansion-title-${index}`" style="text-transform: uppercase">
          {{ index }} ({{ category.length }})
        </div>
      </template>
      <div class="packages-list">
        <PackageItem
          v-for="(pkg, index) in category"
          :key="index"
          :pkg="pkg"
        ></PackageItem>
      </div>
    </q-expansion-item>
  </div>
</template>

<script setup lang="ts">
import PackageItem from 'src/components/PackageItem.vue';
import { PkgCategory } from 'src/models/models';
import { useQuasar } from 'quasar';
const $q = useQuasar();

defineProps({
  pkgCategories: {
    type: Object,
    default: <PkgCategory>{},
  },
});

const setLocalStorage = (key: string, value: boolean) => {
  $q.localStorage.set(key, value);
};

const getDefaultOpened = (id: string): boolean => {
  const def = $q.localStorage.getItem(id);
  if (def === null || def === undefined) {
    return true;
  }
  return Boolean(def);
};
</script>
