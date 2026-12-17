<!--***************************************************************************
 * @file
 * @brief Group the results of a package operation and expose its error details.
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
  <div
    class="packages-wrapper wrapper-error"
    style="margin-top: 24px"
    v-if="hasError"
  >
    <q-expansion-item
      header-class="package-expansion-header"
      expand-icon-class="package-expansion-icon"
      class="package-expansion"
      @update:model-value="
        (value : boolean) => setLocalStorage('error-expansion', value)
      "
      :default-opened="getDefaultOpened('error-expansion')"
      id="package-expansion"
    >
      <template v-slot:header>
        <div style="text-transform: uppercase">Error</div>
      </template>
      <div class="packages-list">
        <div class="error-card">
          <div class="error-card-content">
            <div class="error-card-status">
              <div id="packagesInstallErrorLabel" class="error-summary">
                {{ errorSummary }}
              </div>
              <pre class="error-details" v-if="errorDetailsText">{{
                errorDetailsText
              }}</pre>
            </div>
          </div>
        </div>
      </div>
    </q-expansion-item>
  </div>
  <div v-if="Object.keys(resultCategorised(operationId)).length !== 0">
    <div class="packages-status">
      <div id="packagesInstalledSuccessLabel">{{ progress.subLabel }}</div>
    </div>

    <PackageCategoryList :pkgCategories="resultCategorised(operationId)" />
  </div>
</template>

<script setup lang="ts">
import { usePackageStore } from 'src/stores/package';
import { storeToRefs } from 'pinia';
import { computed } from 'vue';
import PackageCategoryList from 'src/components/PackageCategoryList.vue';
import { useQuasar } from 'quasar';
const $q = useQuasar();

const packageStore = usePackageStore();
const { resultCategorised } = storeToRefs(packageStore);

const props = defineProps({
  operationId: {
    type: String,
    required: true,
  },
});

const progress = computed(() => {
  return packageStore.getProgress(props.operationId);
});

const errorDetails = computed(() => {
  if (progress.value.errorDetails?.length) {
    return progress.value.errorDetails;
  }
  return progress.value.error
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);
});

const errorSummary = computed(() => {
  return progress.value.errorSummary || 'Operation failed';
});

const errorDetailsText = computed(() => {
  return errorDetails.value.join('\n');
});

const hasError = computed(() => {
  return Boolean(progress.value.error || progress.value.errorSummary);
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
<style lang="sass">
.wrapper-error
  .package-expansion-header
    color: var(--q-negative)

.error-body
  padding: 12px 24px 12px 24px
.error-card
  min-height: 60px
  border: 1px solid #d9d9d9
  border-radius: 6px
  background: var(--background-2)
  flex-basis: 100%
  display: flex
  color: var(--text-1-alpha)
  padding: 18px 24px 18px 24px
  position: relative
  flex-wrap: wrap
  .error-card-header
    font-size: 16px
    font-weight: 500
    color: var(--text-1)
    margin-bottom: 12px
    width: 100%
  .error-card-status
    display: block
    color: var(--q-negative)
    font-size: 14px
    font-weight: 500
    width: 100%
  .error-card-status::first-letter
    text-transform: uppercase
  .error-summary
    margin-bottom: 8px
    overflow-wrap: anywhere
  .error-details
    margin: 0
    white-space: pre-wrap
    overflow-wrap: anywhere
    color: var(--text-1-alpha)
    font-weight: 400
    font-family: inherit

.packages-status
  display: flex
  flex-wrap: wrap
  align-items: center
  padding: 12px 24px 12px 24px
  color: var(--text-2)
  font-size: 14px
  font-weight: 500
</style>
