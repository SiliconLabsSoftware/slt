<!--***************************************************************************
 * @file
 * @brief Organize installer settings into searchable sections with routed detail views.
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
  <div>
    <!-- Header -->
    <div class="settings-header">
      <span>Settings</span>
      <span v-if="appVersion" class="settings-header__version">{{ appVersion }}</span>
    </div>

    <!-- Body: splitter -->
    <q-banner
      v-if="store.error"
      class="settings-error-banner q-mx-md q-mt-sm"
      rounded
      dense
    >
      <template #avatar>
        <q-icon name="error_outline" color="negative" />
      </template>
      <div class="settings-error-banner__content">
        <div class="text-body2 text-weight-medium">Could not load settings.toml</div>
        <div class="text-caption q-mt-xs">{{ store.error }}</div>
        <div class="text-caption text-grey-7 q-mt-xs">
          Remove the unsupported entries manually, or use Reset to Defaults.
          Resetting will erase all current settings.
        </div>
      </div>
      <template #action>
        <q-btn
          flat
          no-caps
          color="primary"
          label="Retry"
          :loading="store.loading"
          class="q-mr-xs"
          @click="store.fetchAll()"
        />
        <q-btn
          flat
          no-caps
          color="negative"
          label="Reset to Defaults"
          @click="showResetDialog = true"
        />
      </template>
    </q-banner>

    <AlertDialog
      v-model="showResetDialog"
      title="Reset Settings to Defaults"
      :disable-close="resetting"
      id="resetSettingsDialog"
    >
      <template #text>
        <div>
          <span style="color: var(--alerts); font-weight: 700">Warning:</span>
          This will permanently delete <code>settings.toml</code> and recreate it
          with the default settings. All custom settings will be lost.
        </div>
      </template>
      <template #action>
        <q-btn
          label="Reset All Settings"
          color="negative"
          class="confirm-btn"
          outline
          :loading="resetting"
          @click="handleHardReset"
        />
      </template>
    </AlertDialog>

    <q-splitter
      v-model="splitterModel"
      unit="px"
      @update:model-value="storeResize"
      style="height: calc(100% - 122px); width: 100%"
      :limits="[150, Infinity]"
    >
      <template #before>
        <div class="side-panel">
          <CommonToolBar
            :filterValue="filterValue"
            @expandAll="expandAll"
            @collapseAll="collapseAll"
            @updateFilter="updateFilter"
          />
          <q-scroll-area class="expandables">
            <PanelExpandable
              v-for="section in filteredSections"
              :key="section.title"
              :title="section.title"
              ref="items"
            >
              <PanelEntry
                v-for="entry in section.entries"
                :key="entry.routeName"
                :title="entry.title"
                :icon="entry.icon"
                :selected="isRoute(entry.routeName)"
                @open="router.replace({ name: entry.routeName })"
              />
            </PanelExpandable>
          </q-scroll-area>
        </div>
      </template>

      <template #after>
        <router-view />
      </template>
    </q-splitter>

    <!-- Footer -->
    <div class="settings-footer">
      <q-btn
        outline
        no-caps
        label="Back"
        color="primary"
        class="settings-footer__back"
        @click="handleDone"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useQuasar } from 'quasar';
import {
  mdiFolderOpenOutline,
  mdiFileDocumentOutline,
} from '@quasar/extras/mdi-v5';
import PanelExpandable from 'src/components/PanelHeaderExpandable.vue';
import PanelEntry from 'src/components/PanelEntryItem.vue';
import CommonToolBar from 'src/components/CommonToolBar.vue';
import AlertDialog from 'src/components/dialogs/AlertDialog.vue';
import { useSettingsStore } from 'src/stores/settings';

interface SettingsEntry {
  title: string;
  icon: string;
  routeName: string;
}

interface SettingsSection {
  title: string;
  entries: SettingsEntry[];
}

const router = useRouter();
const route = useRoute();
const $q = useQuasar();
const store = useSettingsStore();

const appVersion = ref('');
const showResetDialog = ref(false);
const resetting = ref(false);

const storedSize = $q.localStorage.getItem('settings-split-page');
const splitterModel = ref(typeof storedSize === 'number' ? storedSize : 232);

const storeResize = (size: number) => $q.localStorage.set('settings-split-page', size);

const isRoute = (name: string) => route.name === name;

const sections: SettingsSection[] = [
  {
    title: 'SETUP',
    entries: [
      { title: 'Installation Directory', icon: mdiFolderOpenOutline, routeName: 'settings-installations' },
    ],
  },
  {
    title: 'DIAGNOSTICS',
    entries: [
      { title: 'Export Logs', icon: mdiFileDocumentOutline, routeName: 'settings-logs' },
    ],
  },
];

const items = ref<InstanceType<typeof PanelExpandable>[]>([]);
const filterValue = ref('');

const filteredSections = computed<SettingsSection[]>(() => {
  const filter = filterValue.value.trim().toLowerCase();
  if (!filter) return sections;
  return sections
    .map((section) => ({
      ...section,
      entries: section.entries.filter((entry) =>
        entry.title.toLowerCase().includes(filter)
      ),
    }))
    .filter((section) => section.entries.length > 0);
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

async function handleHardReset() {
  resetting.value = true;
  try {
    await store.resetToDefaults();
    showResetDialog.value = false;
  } catch {
    // store.error already set
  } finally {
    resetting.value = false;
  }
}

function handleDone() {
  // Return to wherever the user opened Settings from. In-section tab switches
  // use router.replace, so history.back points at the pre-settings page. Fall
  // back to the fork page when Settings was the entry point (no history).
  if (router.options.history.state.back) {
    router.back();
  } else {
    router.push({ name: 'fork' });
  }
}

async function loadAppVersion() {
  if (!window.electronAPI) return;
  try {
    const v = await window.electronAPI.getAppVersion();
    if (v) appVersion.value = `v${v}`;
  } catch {
    // Version display is optional and must not affect installation loading.
    appVersion.value = '';
  }
}

onMounted(() => {
  // The router already selected Simplicity Home (or an explicit child route).
  // Set loading immediately so its existing progress/Retry UI owns the wait.
  store.fetchAll();
  loadAppVersion();
});
</script>

<style lang="sass" scoped>
.settings-header
  height: 62px
  border-top: 1px solid #d9d9d9
  border-bottom: 1px solid #d9d9d9
  display: flex
  align-items: center
  padding-left: 24px
  padding-right: 24px
  font-size: 20px
  color: var(--text-1)
  &__version
    margin-left: auto
    font-size: 13px
    color: var(--dove-gray)

.side-panel
  height: 100%
  width: 100%
  min-width: 150px
  background: var(--background-1)

.expandables
  height: calc(100% - 42px)
  width: 100%

.settings-error-banner
  background: color-mix(in srgb, var(--q-negative) 8%, transparent)
  border: 1px solid color-mix(in srgb, var(--q-negative) 25%, transparent)
  &__content
    code
      font-size: 11px

.settings-footer
  height: 60px
  padding: 0 24px
  border-top: 1px solid #d9d9d9
  background-color: var(--background-2)
  display: flex
  align-items: center
  justify-content: flex-end
  &__back
    min-width: 80px
    margin-right: auto

.confirm-btn
  margin-left: auto
  margin-right: auto
</style>
