<!--***************************************************************************
 * @file
 * @brief Coordinate catalog filtering, package navigation, and refresh state.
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
  <div class="package-manager-page">
    <PackageManagerHeader />
    <output
      v-if="packageStore.installationRefreshing"
      class="q-banner row items-center q-mx-md q-mb-sm"
    >
      <div class="q-banner__avatar col-auto row items-center self-start">
        <q-spinner color="primary" />
      </div>
      <div class="q-banner__content col text-body2">
        Configuration has been changed from the command line, refreshing...
      </div>
    </output>
    <q-banner
      v-if="packageStore.installationRefreshError"
      role="alert"
      class="q-mx-md q-mb-sm"
    >
      {{ packageStore.installationRefreshError }}
      <template #action>
        <q-btn
          flat
          no-caps
          label="Retry"
          @click="packageStore.refreshInstalledPackages()"
        />
      </template>
    </q-banner>
    <q-splitter
      v-model="splitterModel"
      unit="px"
      @update:model-value="storeResize"
      class="package-manager-content"
      :limits="[0, Infinity]"
    >
      <template v-slot:before>
        <SidePanelSkeleton v-if="loadingLocate" />
        <div v-else class="side-panel">
          <common-tool-bar
            @expandAll="expandAll"
            @collapseAll="collapseAll"
            @updateFilter="updateFilter"
            :filterValue="filterValue"
          />
          <q-scroll-area class="expandables">
            <PanelExpandable
              v-for="(pkgDomains, pkgType) in pkgsFiltered"
              :key="pkgType"
              :title="`${pkgType} (${
                Object.keys(pkgDomains).length + (pkgType === 'sdk' ? 1 : 0)
              })`"
              style="text-transform: uppercase"
              ref="items"
            >
              <PanelEntry
                v-if="
                  pkgType === 'sdk' &&
                  (!filterValue || 'Simplicity SDKs'.includes(filterValue))
                "
                title="Simplicity SDKs"
                @open="openPackage(String(pkgType), 'sisdkpackage', 'sisdk')"
                :icon="mdiPackageVariantClosed"
                style="text-transform: capitalize"
                :canUpdate="siSDKHasUpdate"
                :id="`entry_${pkgType}_sisdkpackage_sisdk`"
              />
              <PanelEntry
                v-for="(domain, pkgId) in pkgDomains"
                :key="pkgId"
                :title="domain.label"
                @open="
                  openPackage(
                    String(pkgType),
                    String(domain.type),
                    String(pkgId)
                  )
                "
                :id="`entry_${pkgType}_${domain.type}_${pkgId}`"
                :icon="mdiPackageVariantClosed"
                style="text-transform: capitalize"
                :canUpdate="domain.hasUpdate"
              />
            </PanelExpandable>
          </q-scroll-area>
        </div>
      </template>

      <template v-slot:after>
        <router-view @close="closePage" />
      </template>
    </q-splitter>
    <NavBar />
  </div>
</template>
<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useQuasar } from 'quasar';
import PackageManagerHeader from 'src/components/headers/PackageManagerHeader.vue';
import NavBar from 'src/components/NavBar.vue';
import CommonToolBar from 'src/components/CommonToolBar.vue';
import PanelExpandable from 'src/components/PanelHeaderExpandable.vue';
import SidePanelSkeleton from 'src/skeletons/SidePanelSkeleton.vue';
import PanelEntry from 'src/components/PanelEntryItem.vue';
import { mdiPackageVariantClosed } from '@quasar/extras/mdi-v5';
import { usePackageStore } from 'src/stores/package';
import { storeToRefs } from 'pinia';
import { PkgManagerCategory } from 'src/models/models';

const packageStore = usePackageStore();
const { locatePkgsCategorised, locateSiSDKsMerged } = storeToRefs(packageStore);

const $q = useQuasar();
const router = useRouter();

const storedSize = $q.localStorage.getItem('pm-split-page');
const splitterModel = ref(typeof storedSize === 'number' ? storedSize : 240);

const loadingLocate = ref(false);

const storeResize = (size: number) => {
  $q.localStorage.set('pm-split-page', size);
};

const siSDKHasUpdate = computed(() => {
  for (const siSDK of locateSiSDKsMerged.value) {
    if (siSDK.hasUpdate) return true;
  }
  return false;
});

const items = ref<InstanceType<typeof PanelExpandable>[]>([]);
const filterValue = ref<string>('');

const pkgsFiltered = computed(() => {
  const categories = <PkgManagerCategory>{};
  if (filterValue.value) {
    for (const catkey in locatePkgsCategorised.value) {
      const category = locatePkgsCategorised.value[catkey];
      for (const domainkey in category) {
        const domain = category[domainkey];
        if (
          domain.label?.toLowerCase().includes(filterValue.value.toLowerCase())
        ) {
          if (!categories[catkey]) {
            categories[catkey] = {};
          }
          categories[catkey][domainkey] = domain;
        }
      }
    }
    return categories;
  }
  return locatePkgsCategorised.value;
});

const updateFilter = (value: string) => {
  filterValue.value = value;
};

function expandAll() {
  for (const item of items.value) {
    item.setExpanded(true);
  }
}

function collapseAll() {
  for (const item of items.value) {
    item.setExpanded(false);
  }
}

const openPackage = (pkgtype: string, domaintype: string, pkgid: string) => {
  router.push({ name: domaintype, params: { pkgtype, pkgid } });
};

const closePage = () => {
  router.push({ name: 'update' });
};

onMounted(async () => {
  loadingLocate.value = true;
  // DOTO, we wait for locate to load, but what if user just wants to look at SDKS
  packageStore.getLocate().finally(() => {
    loadingLocate.value = false;
  });
  packageStore.getLaunchItems();
  packageStore.getLocateSiSDK();
});
</script>
<style lang="sass" scoped>
.package-manager-page
    display: flex
    flex-direction: column
    > :not(.package-manager-content)
        flex-shrink: 0
.package-manager-content
    flex: 1
    min-height: 0
    width: 100%
.side-panel
    height: 100%
    width: 100%
    min-width: 150px
    background: var(--background-1)
.expandables
    max-height: calc(100% - 42px)
    height: calc(100% - 42px)
    width: 100%
</style>

<style lang="sass"></style>
