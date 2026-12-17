<!--***************************************************************************
 * @file
 * @brief Group the selected packages for review before installation.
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
  <ReviewInstallationSkeletonPage v-if="packageStore.loadingFlow" />
  <div style="height: 100%; width: 100%" v-else>
    <div class="packages-status">
      <div id="selectedPackagesCount">
        {{ countSelected(packageStore.currentPkgs) }} packages included in this
        install
      </div>
    </div>
    <q-scroll-area style="height: calc(100% - 90px)">
      <PackageCategoryList :pkgCategories="pkgCategories" />
    </q-scroll-area>
    <LicenseBar />
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { Pkg, PkgCategory } from 'src/models/models';
import LicenseBar from 'src/components/LicenseBar.vue';
import PackageCategoryList from 'src/components/PackageCategoryList.vue';
import ReviewInstallationSkeletonPage from 'src/skeletons/ReviewInstallationSkeletonPage.vue';
import { usePackageStore } from 'src/stores/package';

const packageStore = usePackageStore();

const pkgCategories = computed(() => {
  let pkgs = <PkgCategory>{};
  for (const pkg of packageStore.currentPkgs) {
    if (!pkg.selected) continue;
    let type = pkg.packageType ? pkg.packageType : 'Other';
    pkgs[type] ? pkgs[type].push(pkg) : (pkgs[type] = [pkg]);
  }

  return pkgs;
});

const countSelected = (pkgs: Pkg[]) => {
  let i = 0;
  for (const pkg of pkgs) {
    if (pkg.selected) i++;
  }
  return i;
};
</script>
<style lang="sass" scoped>
.review-toolbar
  display: flex
  height: 40px
  width: 100%
  background-color: var(--background-2)
  border-bottom: 1px solid #d9d9d9
  padding: 0 25px 0 25px
  button
    margin-left: auto
  .product-search
      margin-left: 25px
.packages-status
  display: flex
  flex-wrap: wrap
  align-items: center
  height: 50px
  padding: 14px 24px 4px 24px
  color: var(--text-2)
  font-size: 14px
  font-weight: 500
  div:last-child
    .q-icon
      margin-right: 5px
</style>
