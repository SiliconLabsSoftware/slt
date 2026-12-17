<!--***************************************************************************
 * @file
 * @brief Filter and select individual packages for a customized installation.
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
  <AdvancedSkeletonPage v-if="packageStore.loadingFlow" />
  <div style="height: 100%; width: 100%" v-else>
    <div class="review-toolbar">
      <q-checkbox
        :model-value="allVisiblePkgsSelected"
        @update:model-value="setAllVisiblePkgsSelected"
        size="sm"
        label="Select All"
        id="wizardInstallSelectAllPkgs"
      />
    </div>
    <div class="packages-status">
      <div id="selectedPackagesCount">
        {{ countSelected(packageStore.currentPkgs) }} of
        {{ selectablePkgs(packageStore.currentPkgs).length }} packages selected for install
      </div>
      <SearchFilter
        v-model="searchFilter"
        :menu-offset="[200, 10]"
        style="margin-left: auto"
      />

      <q-toggle
        v-model="installedModel"
        @update:model-value="
          (value : boolean) => setLocalStorage(installedModelPref, value)
        "
        size="sm"
        label="Show Installed"
        color="primary"
        style="margin-left: 12px"
        id="installed-toggle"
        left-label
      />
      <q-toggle
        v-if="isAltPressed || tableModel"
        v-model="tableModel"
        @update:model-value="
          (value : boolean) => setLocalStorage(tableModelPref, value)
        "
        size="sm"
        label="Table View"
        color="primary"
        style="margin-left: 12px"
        id="table-mode-toggle"
        left-label
      />
    </div>
    <q-scroll-area style="height: calc(100% - 130px)">
      <div class="packages-wrapper">
        <PackageTable v-if="tableModel" :pkgs="pkgsFiltered" />
        <q-expansion-item
          v-else
          icon="perm_identity"
          header-class="package-expansion-header"
          expand-icon-class="package-expansion-icon"
          class="package-expansion"
          v-for="(category, index) in pkgsCategorised"
          :key="index"
          @update:model-value="
        (value : boolean) => setLocalStorage(index + '-expansion', value)
      "
          :default-opened="getDefaultOpened(index + '-expansion')"
          :id="`package-expansion-section-${index}`"
        >
          <template v-slot:header>
            <q-checkbox
              size="40px"
              style="margin-right: 24px"
              :model-value="
                countSelected(category) === selectablePkgs(category).length
              "
              dense
              @update:model-value="
                setAllSelected(
                  countSelected(category) !== selectablePkgs(category).length,
                  category
                )
              "
              :disable="
                countRequired(category) === selectablePkgs(category).length ||
                selectablePkgs(category).length === 0
              "
            />

            <div
              :id="`pkg-expansion-title-${index}`"
              style="text-transform: uppercase"
            >
              {{ index }} ({{ countSelected(category) }}/{{
                selectablePkgs(category).length
              }})
            </div>
          </template>
          <div class="packages-list">
            <PackageItem
              v-for="(pkg, index) in category"
              :key="index"
              :pkg="pkg"
              :checkbox="true"
              @update:value="
              (value: boolean) => selectPkg(value,pkg)
            "
            ></PackageItem>
          </div>
        </q-expansion-item>
      </div>
    </q-scroll-area>
    <LicenseBar />
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { Pkg } from 'src/models/models';
import { useQuasar } from 'quasar';
import { usePackageStore } from 'src/stores/package';
import LicenseBar from 'src/components/LicenseBar.vue';
import PackageItem from 'src/components/PackageItem.vue';
import PackageTable from 'src/components/PackageTable.vue';
import AdvancedSkeletonPage from 'src/skeletons/AdvancedSkeletonPage.vue';
import SearchFilter from 'src/components/SearchFilter.vue';
const installedModelPref = 'installedModelPref';
const tableModelPref = 'tableModelPref';

const $q = useQuasar();
const packageStore = usePackageStore();

const searchFilter = ref('');

const tableModel = ref<InstanceType<typeof Boolean>>(
  $q.localStorage.getItem(tableModelPref) === true
);
const installedModel = ref<InstanceType<typeof Boolean>>(
  $q.localStorage.getItem(installedModelPref) === true
);
const isAltPressed = ref<boolean>(false);

const handleAltKey = (e: KeyboardEvent) => {
  isAltPressed.value = e.altKey;
};

window.addEventListener('keydown', handleAltKey);
window.addEventListener('keyup', handleAltKey);

const setLocalStorage = (key: string, value: boolean) => {
  $q.localStorage.set(key, value);
};

const getDefaultOpened = (id: string): boolean => {
  const def = $q.localStorage.getItem(id);
  if (def === null) {
    return true;
  }
  return <boolean>def;
};

const pkgsFiltered = computed(() => {
  let pkgs = [];
  const filter = searchFilter.value?.toLowerCase();
  const showInstalled = installedModel.value;
  for (const pkg of packageStore.currentPkgs) {
    if (pkg.installed && !showInstalled) {
      continue;
    }
    if (
      filter &&
      !pkg.label?.toLowerCase().includes(filter) &&
      !pkg.description?.toLowerCase().includes(filter) &&
      !pkg.id?.toLowerCase().includes(filter)
    ) {
      continue;
    }

    pkgs.push(pkg);
  }

  return pkgs;
});

const pkgsCategorised = computed(() => {
  return packageStore.sortAndCategorisePkgs(pkgsFiltered.value);
});

const allVisiblePkgsSelected = computed(() => {
  const selectableVisiblePkgs = selectablePkgs(pkgsFiltered.value);
  return (
    selectableVisiblePkgs.length > 0 &&
    countSelected(selectableVisiblePkgs) === selectableVisiblePkgs.length
  );
});

const countRequired = (pkgs: Pkg[]) => {
  let i = 0;
  for (const pkg of pkgs) {
    if (pkg.required) i++;
  }
  return i;
};

const isSelectable = (pkg: Pkg) =>
  pkg.restrictedType !== 'advertised-restricted';

const selectablePkgs = (pkgs: Pkg[]) => pkgs.filter(isSelectable);

const countSelected = (pkgs: Pkg[]) => {
  let i = 0;
  for (const pkg of pkgs) {
    if (pkg.selected && isSelectable(pkg)) i++;
  }
  return i;
};

const selectPkg = (value: boolean, pkg: Pkg) => {
  if (pkg.selected !== value) {
    packageStore.updateTechnologyCountByPkg(pkg, value);
  }
  pkg.selected = value;
};

const setAllSelected = (value: boolean, pkgs: Pkg[]) => {
  for (const pkg of pkgs) {
    if (pkg.required) continue;
    if (!isSelectable(pkg)) continue;
    selectPkg(value, pkg);
  }
};

const setAllVisiblePkgsSelected = () => {
  setAllSelected(!allVisiblePkgsSelected.value, pkgsFiltered.value);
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
.packages-status
  display: flex
  flex-wrap: wrap
  align-items: center
  height: 50px
  padding: 0 24px 0 24px
  color: var(--text-2)
  font-size: 14px
  font-weight: 500
  div:last-child
    .q-icon
      margin-right: 5px
</style>
