<!--***************************************************************************
 * @file
 * @brief Show package operation history, progress, cancellation, and results.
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
  <div class="pm-header">
    <div id="headerTitle">{{ route?.meta.title }}</div>

    <q-circular-progress
      show-value
      font-size="16px"
      size="40px"
      indeterminate
      :thickness="0.1"
      :color="inProgress ? 'primary' : 'transparent'"
      style="margin-left: auto"
    >
      <q-btn
        :icon="mdiDownload"
        flat
        dense
        color="primary"
        rounded
        title="View installer progress"
      >
        <q-menu style="height: 100%" class="progress-menu">
          <q-toolbar class="progress-toolbar" bordered>
            <q-toolbar-title>Installer progress</q-toolbar-title>
            <q-btn
              flat
              dense
              :icon="mdiWindowClose"
              v-close-popup
              style="margin-left: auto"
            />
          </q-toolbar>
          <q-scroll-area style="height: calc(100% - 50px); width: 450px">
            <q-item
              v-if="Object.keys(packageStore.progress).length === 0"
              style="border-top: 1px solid rgba(51, 51, 51, 0.18)"
            >
              <q-item-section>
                <q-item-label caption
                  >No installation, update or uninstall progress</q-item-label
                >
              </q-item-section>
            </q-item>
            <q-list
              v-else
              style="height: 100%; min-width: 450px; max-width: 450px"
              bordered
              separator
            >
              <q-item
                v-for="(progress, index) in progressSorted"
                :key="index"
                :clickable="progress.timeEnded > 0"
                v-ripple="progress.timeEnded > 0"
                @click="showResultDialog(progress)"
              >
                <q-item-section>
                  <q-item-label>{{
                    date.formatDate(progress.timeStarted, 'YYYY-MM-DD HH:mm:ss')
                  }}</q-item-label>
                  <q-item-label
                    caption
                    :class="getStatusClass(progress.status)"
                    >{{ progress.label }}</q-item-label
                  >
                  <q-item-label caption lines="2" v-if="!progress.timeEnded">
                    <q-linear-progress indeterminate color="primary" rounded
                  /></q-item-label>
                  <q-item-label caption lines="3">{{
                    progress.subLabel
                  }}</q-item-label>
                </q-item-section>
                <q-item-section side>
                  <q-btn
                    v-if="progress.timeEnded > 0"
                    flat
                    dense
                    :icon="mdiTrashCanOutline"
                    style="margin-left: auto"
                    @click="packageStore.removeProgress(progress.operationId)"
                    @click.stop
                  >
                    <q-tooltip> Remove entry </q-tooltip></q-btn
                  >

                  <q-btn
                    v-else
                    flat
                    dense
                    :icon="mdiWindowClose"
                    style="margin-left: auto"
                    @click.stop
                    @click="postCancel(progress.operationId)"
                  >
                    <q-tooltip anchor="top middle" self="bottom middle">
                      Cancel operation
                    </q-tooltip></q-btn
                  >
                </q-item-section>
              </q-item>
            </q-list>
          </q-scroll-area>
        </q-menu>
      </q-btn>
    </q-circular-progress>
    <ResultDialog
      v-if="resultProgress"
      v-model="resultDialog"
      :progress="resultProgress"
    />
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router';
import { computed, ref } from 'vue';
import type { RouteLocationNormalizedLoaded } from 'vue-router';
import {
  mdiDownload,
  mdiTrashCanOutline,
  mdiWindowClose,
} from '@quasar/extras/mdi-v5';
import { usePackageStore } from 'src/stores/package';
import { date } from 'quasar';
import ResultDialog from 'src/components/dialogs/ResultDialog.vue';
import { Progress } from 'src/models/models';

const resultDialog = ref(false);
const resultProgress = ref<Progress | null>(null);

const showResultDialog = (progress: Progress) => {
  resultProgress.value = progress;
  resultDialog.value = true;
};

const packageStore = usePackageStore();

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { title: string };
};

const inProgress = computed(() => {
  for (const progress of Object.values(packageStore.progress)) {
    if (progress.progress < 100) return true;
  }
  return false;
});

const progressSorted = computed(() => {
  return Object.values(packageStore.progress).sort((a, b) => {
    return b.timeStarted - a.timeStarted;
  });
});

const getStatusClass = (status: string) => {
  switch (status) {
    case 'success':
      return 'progress-success';
    case 'error':
      return 'progress-error';
    default:
      return '';
  }
};

const postCancel = (operationId: string) => {
  packageStore.postCancel(operationId);
};
</script>
<style lang="sass" scoped>
.progress-toolbar
  background: var(--background-1)
  color: var(--text-1)
  font-size: 20px
  font-weight: 400 !important

.progress-success
    color: var(--q-positive)
.progress-error
    color: var(--q-negative)

.pm-header
    height: 62px
    border-top: 1px solid #d9d9d9
    border-bottom: 1px solid #d9d9d9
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
