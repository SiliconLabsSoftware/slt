<!--***************************************************************************
 * @file
 * @brief Coordinate guided installation steps, operation progress, and completion actions.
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
  <q-stepper
    v-model="step"
    ref="stepper"
    color="primary"
    animated
    flat
    keep-alive
    class="installer-stepper"
    header-class="installer-stepper-header"
    :class="route.meta.hideTimeline ? 'installing' : ''"
    infinite
  >
    <template v-slot:message>
      <router-view name="header" />
    </template>
    <template v-slot:default>
      <q-step
        :name="1"
        title="Select installation track"
        icon="settings"
        :done="step > 1"
      >
        <router-view name="page1" @update:page="setPage" />
      </q-step>
      <q-step
        :name="2"
        title="Review Installation"
        :icon="mdiClipboardText"
        :done="step > 2"
      >
        <router-view name="page2" />
      </q-step>

      <q-step :name="3" title="Install" :icon="mdiDownload">
        <router-view name="page3" />
      </q-step>
    </template>
    <template v-slot:navigation>
      <q-stepper-navigation style="padding: 0">
        <NavBar
          :backVisible="!(step === 1 && packageStore.firstTimeInstall)"
          :nextEnabled="canInstall"
          @update:page="setPage"
        />
      </q-stepper-navigation>
    </template>
  </q-stepper>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue';
import { mdiDownload, mdiClipboardText } from '@quasar/extras/mdi-v5';
import { useRouter, useRoute } from 'vue-router';
import NavBar from 'src/components/NavBar.vue';
import { usePackageStore } from 'src/stores/package';
import { ButtonOption } from 'src/models/models';
import type { RouteLocationNormalizedLoaded } from 'vue-router';
import { useQuasar } from 'quasar';

const $q = useQuasar();

const packageStore = usePackageStore();

const router = useRouter();

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { step: number; leftBtn: ButtonOption; rightRightBtn: ButtonOption };
};
const step = ref<number>(Number(route.meta.step) || 1);
watch(
  () => route.meta.step,
  (newQuery) => {
    step.value = Number(newQuery) || 1;
  },
  {
    immediate: true,
  }
);

const setPage = async (newPage: string) => {
  if (newPage == 'distraction') {
    packageStore.postInstall(
      packageStore.wizardOperationId,
      packageStore.currentPkgs
    );
  } else if (newPage === 'advancedReview') {
    packageStore.flow = 'advanced';
    if (packageStore.advancedInstallPkgs.length === 0) {
      await packageStore.getList();
    }
  } else if (newPage === 'fullReview') {
    packageStore.flow = 'full';
    if (packageStore.fullInstallPkgs.length === 0) {
      await packageStore.getFullInstall();
    }
  } else if (newPage === 'demoReview') {
    packageStore.flow = 'demo';
    if (packageStore.demoInstallPkgs.length === 0) {
      await packageStore.getDemoInstall();
    }
  } else if (newPage === 'technologyInstall') {
    packageStore.flow = 'technology';
    if (packageStore.technologyInstallPkgs.length === 0) {
      packageStore.loadingFlow = true;
      await packageStore.getTechnologies();
      await Promise.all(
        packageStore.technologies.map((technology) =>
          packageStore.getTechnology(technology)
        )
      ).catch((err) => {
        console.error('Error fetching technology recipe:', err);
      });
      packageStore.loadingFlow = false;
    }
  }
};

const progress = computed(() => {
  return packageStore.getProgress(packageStore.wizardOperationId);
});

const openStudio = async () => {
  await packageStore
    .postLaunch({ launchId: 'simplicity-studio' })
    .then(() => {
      $q.notify({
        type: 'positive',
        message: 'Launched Simplicity Studio 6',
        progress: true,
        timeout: 2000,
        actions: [{ icon: 'close', color: 'white' }],
      });
    })
    .catch((error) => {
      const errorMsg =
        error?.response?.data?.error?.toUpperCase() ||
        'Failed to launch Simplicity Studio 6!';
      $q.notify({
        type: 'negative',
        message: errorMsg,
        progress: true,
        timeout: 2000,
        actions: [{ icon: 'close', color: 'white' }],
      });
    });
};

const quitApp = () => {
  if (window.electronAPI) window.electronAPI.quitApp();
};

watch(
  () => progress.value.status,
  (status) => {
    if (status === 'success' || status === 'error') {
      const summaryRoute = router.getRoutes().find((r) => r.name === 'summary');
      let launchStudio = false;
      if (progress.value.result) {
        for (const pkg of progress.value.result) {
          if (pkg.id === 'v6') {
            launchStudio = true;
            break;
          }
        }
      }
      const meta = summaryRoute?.meta as {
        rightRightBtn: ButtonOption;
        rightLeftBtn: ButtonOption;
      };
      const showCloseBtn = Boolean(window.electronAPI);
      if (launchStudio) {
        meta.rightRightBtn.label = 'Launch Studio';
        meta.rightRightBtn.action = openStudio;
        meta.rightRightBtn.visible = true;
        meta.rightLeftBtn.visible = showCloseBtn;
        meta.rightLeftBtn.action = quitApp;
      } else {
        meta.rightRightBtn.label = 'Close';
        meta.rightRightBtn.action = quitApp;
        meta.rightRightBtn.visible = showCloseBtn;
        meta.rightLeftBtn.visible = false;
      }

      router.push({ name: 'summary' });
    }
  }
);

const canInstall = computed(() => {
  if (
    route.meta.rightRightBtn?.page === 'distraction' &&
    !packageStore.licenseAccepted
  )
    return false;

  for (const pkg of packageStore.currentPkgs) {
    if (pkg.selected) return true;
  }
  return false;
});
</script>
<style lang="sass" scoped></style>

<style lang="sass">
.installer-stepper
  background-color: var(--background-1)
  .installer-stepper-header, .installer-install-bar
    background-color: var(--background-2)
    border-top: 1px solid #d9d9d9
    border-bottom: 1px solid #d9d9d9
  .q-panel-parent
    height: calc(100% - 194px)
  // Quasar keeps inactive horizontal step wrappers in the DOM. Only size the active one.
  .q-stepper__step--horizontal[role="group"]
    height: 100%
  .q-stepper__step-content, .q-stepper__step-inner
    height: 100%
.q-stepper--horizontal .q-stepper__step-inner
  padding: 0
.installing
  .installer-stepper-header
    display: none
</style>
