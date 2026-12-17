<!--***************************************************************************
 * @file
 * @brief List available package updates and apply the user's selection.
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
  <UpdatePageSkeleton v-if="loadingUpdates" />
  <div v-else class="update-page">
    <div class="update-header">
      <div class="update-title">
        Product Updates ({{ updatePkgsValues.length }})
      </div>
      <div class="update-buttons">
        <q-btn
          label="Check for updates"
          no-caps
          outline
          size="12px"
          color="primary"
          class="update-button"
          @click="getUpdate"
        ></q-btn>
        <q-btn
          v-if="updatePkgsValues.length !== 0"
          :label="`Update (${selectedForUpdate.length})`"
          :disabled="selectedForUpdate.length === 0"
          no-caps
          size="12px"
          color="primary"
          class="update-button"
          @click="updatePackages(selectedForUpdate)"
        ></q-btn>
      </div>
    </div>
    <div class="update-packages" v-if="updatePkgsValues.length !== 0">
      <UpdateRow
        v-for="update in updatePkgs"
        :key="update.updated.id"
        :pkg="update.updated"
        style="width: 100%"
        @select="(value: boolean) => update.updated.selected = value"
        @update="updatePackages([update.original])"
        :disabled="packageStore.blockedPkgs[update.updated.id] ? true : false"
      >
      </UpdateRow>
    </div>
    <div class="allset" v-else>{{ t('allUpToDate') }}</div>
  </div>
</template>
<script setup lang="ts">
import UpdateRow from 'src/components/UpdateRow.vue';
import UpdatePageSkeleton from 'src/skeletons/UpdatePageSkeleton.vue';
import { usePackageStore } from 'src/stores/package';
import { storeToRefs } from 'pinia';
import { computed, onMounted } from 'vue';
import { Pkg } from 'src/models/models';
import { useI18n } from 'vue-i18n';
const { t } = useI18n();

const packageStore = usePackageStore();
const { updatePkgs, loadingUpdates } = storeToRefs(packageStore);

const getUpdate = () => packageStore.getUpdate();

onMounted(async () => {
  if (!packageStore.updatesFetchedOnce) {
    await getUpdate();
  }
});

const updatePkgsValues = computed(() => {
  return Object.values(updatePkgs.value);
});

const selectedForUpdate = computed(() => {
  return updatePkgsValues.value
    .filter(
      (update) =>
        update.updated.selected && !packageStore.blockedPkgs[update.updated.id]
    )
    .map((update) => update.original);
});

const updatePackages = async (pkgs: Pkg[]) => {
  await packageStore.postUpdate(pkgs);
};
</script>
<style lang="sass" scoped>

.allset
    padding: 32px
    text-align: center
    font-size: 32px
    color: var(--body-copy)
    margin-top: 32px

.update-page
    padding: 32px
    width: 100%
    .update-header
        display: flex
        align-items: center
        .update-title
            color: var(--q-primary)
            font-size: 26px
        .update-buttons
            margin-left: auto
            display: flex
            .update-button
              margin-left: 16px
    .update-packages
        margin-top: 46px
        display: flex
        width: 100%
        flex-wrap: wrap
        height: fit-content
        padding-left: 16px
        padding-right: 16px
</style>
<style lang="sass"></style>
