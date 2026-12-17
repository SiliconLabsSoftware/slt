<!--***************************************************************************
 * @file
 * @brief Confirm the installation directory before continuing with installer setup.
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
  <q-dialog :model-value="showLoadError" persistent>
    <q-card class="location-card">
      <q-card-section class="text-h6">Choose Installation Directory</q-card-section>
      <q-card-section>
        {{ store.installationError?.message || 'Failed to load installations' }}
      </q-card-section>
      <q-card-actions align="right">
        <q-btn
          unelevated
          no-caps
          color="primary"
          label="Retry"
          :loading="store.installationLoading"
          @click="retryLoad"
        />
      </q-card-actions>
    </q-card>
  </q-dialog>

  <q-dialog :model-value="showChooser" persistent>
    <q-card class="location-card">
      <q-card-section class="text-h6">Choose Installation Directory</q-card-section>
      <q-card-section>
        Please choose the directory to install your packages.
        The default location is {{ store.activeInstallation }}.
        <div
          class="location-entry"
          :class="{ 'location-entry--with-browse': canBrowse }"
        >
          <div v-if="canBrowse" class="browse-control">
            <q-btn
              outline
              no-caps
              color="primary"
              label="Browse…"
              class="location-action-button"
              :disable="store.installationBusy || browsing"
              :loading="browsing"
              title="Choose a parent folder or an empty installation folder"
              @click="browseForInstallation"
            />
          </div>
          <q-input
            v-model="location"
            outlined
            dense
            label="Location"
            aria-label="Location"
            class="location-input"
            :disable="store.installationBusy || browsing"
            :error="Boolean(browseError)"
            :error-message="browseError"
            @keyup.enter="continueWithLocation"
          />
          <q-btn
            unelevated
            no-caps
            color="primary"
            label="Continue"
            class="location-action-button"
            :disable="!location.trim() || store.installationBusy || browsing"
            :loading="confirming"
            @click="continueWithLocation"
          />
        </div>
      </q-card-section>
    </q-card>
  </q-dialog>

  <q-dialog :model-value="showCreateConfirmation" persistent>
    <q-card class="location-card">
      <q-card-section class="text-h6">Setup new</q-card-section>
      <q-card-section>
        A new, empty installation will be created at
        <span class="confirmation-path">{{ pendingDestination }}</span>
        and made active. Do you want to proceed?
      </q-card-section>
      <q-card-actions align="right">
        <q-btn
          flat
          no-caps
          label="Cancel"
          :disable="store.installationBusy"
          @click="cancelCreate"
        />
        <q-btn
          unelevated
          no-caps
          color="primary"
          label="Setup new"
          :loading="store.installationBusy"
          @click="confirmCreate"
        />
      </q-card-actions>
    </q-card>
  </q-dialog>

  <q-dialog :model-value="showFailure" persistent>
    <q-card class="location-card">
      <q-card-section class="text-h6">Choose Installation Directory</q-card-section>
      <q-card-section v-if="failure">
        <div>{{ failure.message }}</div>
        <div v-if="failure.committed" class="failure-detail">
          The change was committed. The catalog below reflects the committed
          state; a follow-up operation needs attention.
        </div>
        <div v-if="failure.targetSltDir" class="failure-detail">
          Processes are running from {{ failure.targetSltDir }}.
        </div>
        <ul v-if="failure.running?.length" class="running-list">
          <li
            v-for="(pkg, index) in failure.running"
            :key="`${pkg.id}-${pkg.path}-${index}`"
          >
            {{ pkg.id }}<span v-if="pkg.version">/{{ pkg.version }}</span>
            <span
              v-for="process in pkg.processes"
              :key="`${process.pid}-${process.name}`"
            >
              — {{ process.name || 'Process' }} (PID {{ process.pid }})
            </span>
          </li>
        </ul>
      </q-card-section>
      <q-card-actions align="right">
        <q-btn unelevated no-caps color="primary" label="OK" @click="dismissFailure" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useSettingsStore } from 'src/stores/settings';
import type { InstallationAPIError } from 'src/models/models';

const store = useSettingsStore();
const ready = ref(false);
const showLoadError = ref(false);
const showChooser = ref(false);
const showCreateConfirmation = ref(false);
const showFailure = ref(false);
const location = ref('');
const pendingDestination = ref('');
const confirming = ref(false);
const browsing = ref(false);
const browseError = ref('');
const failure = ref<InstallationAPIError | null>(null);
const canBrowse = computed(
  () => typeof window.electronAPI?.chooseInstallationDirectory === 'function'
);

onMounted(async () => {
  await store.fetchInstallations();
  ready.value = true;
  presentAfterLoad();
});

function presentAfterLoad() {
  if (!ready.value || store.locationConfirmed) {
    showLoadError.value = false;
    showChooser.value = false;
    return;
  }
  if (store.installationError) {
    showLoadError.value = true;
    showChooser.value = false;
    return;
  }
  location.value = store.activeInstallation;
  showLoadError.value = false;
  showChooser.value = true;
}

async function retryLoad() {
  await store.fetchInstallations();
  presentAfterLoad();
}

function trimTrailingSeparators(path: string, windowsPath: boolean) {
  let end = path.length;
  while (end > 0) {
    const character = path[end - 1];
    if (character !== '/' && (!windowsPath || character !== '\\')) break;
    end--;
  }
  return path.slice(0, end);
}

function destinationFor(input: string) {
  const path = input.trim();
  const windowsPath = /^[a-z]:[\\/]/i.test(store.activeInstallation);
  return trimTrailingSeparators(path, windowsPath);
}

function sameInstallation(left: string, right: string) {
  const windowsPath = /^[a-z]:[\\/]/i.test(store.activeInstallation);
  return windowsPath
    ? left.toLowerCase() === right.toLowerCase()
    : left === right;
}

function openFailure() {
  failure.value = store.installationError;
  showChooser.value = false;
  showCreateConfirmation.value = false;
  showFailure.value = true;
}

function dismissFailure() {
  showFailure.value = false;
  failure.value = null;
  location.value = store.activeInstallation;
  showChooser.value = true;
}

function isKnownInstallation(destination: string) {
  return store.installations.some((entry) =>
    sameInstallation(entry.path, destination)
  );
}

async function finishChooser() {
  showChooser.value = !store.locationConfirmed;
}

async function continueWithLocation() {
  if (!location.value.trim() || store.installationBusy || browsing.value) return;
  browseError.value = '';
  const destination = destinationFor(location.value);
  if (sameInstallation(destination, store.activeInstallation)) {
    confirming.value = true;
    try {
      await store.confirmInstallationLocation(destination);
      await finishChooser();
    } catch {
      openFailure();
    } finally {
      confirming.value = false;
    }
    return;
  }
  // A catalogued path must be activated, not created as Setup new.
  if (isKnownInstallation(destination)) {
    confirming.value = true;
    try {
      await store.setInstallation(destination, false);
      await store.confirmInstallationLocation(destination);
      await finishChooser();
    } catch {
      openFailure();
    } finally {
      confirming.value = false;
    }
    return;
  }
  pendingDestination.value = destination;
  showCreateConfirmation.value = true;
}

function cancelCreate() {
  if (store.installationBusy) return;
  showCreateConfirmation.value = false;
  showChooser.value = true;
}

async function confirmCreate() {
  if (!pendingDestination.value || store.installationBusy) return;
  try {
    await store.createInstallation(pendingDestination.value, false);
    showCreateConfirmation.value = false;
    showChooser.value = !store.locationConfirmed;
  } catch {
    openFailure();
  }
}

async function browseForInstallation() {
  if (!canBrowse.value || store.installationBusy || browsing.value) return;
  browsing.value = true;
  browseError.value = '';
  try {
    const selectedPath = await window.electronAPI?.chooseInstallationDirectory?.();
    if (selectedPath) location.value = selectedPath;
  } catch {
    browseError.value =
      'Could not open the folder picker. Enter a path manually and try again.';
  } finally {
    browsing.value = false;
  }
}
</script>

<style lang="sass" scoped>
.location-card
  width: min(640px, calc(100vw - 32px))

.location-entry
  display: grid
  grid-template-columns: minmax(0, 1fr) auto
  align-items: start
  gap: 12px
  margin-top: 16px
  &--with-browse
    grid-template-columns: auto minmax(0, 1fr) auto

.browse-control
  display: flex
  min-width: 92px
  min-height: 40px
  align-items: center
  justify-content: center

.location-action-button
  min-height: 40px
  padding: 4px 16px

.location-input
  min-width: 0
  :deep(.q-field__control)
    min-height: 40px
    height: 40px

.confirmation-path
  overflow-wrap: anywhere
  color: var(--dove-gray)
  font-family: monospace

.failure-detail
  margin-top: 8px

.running-list
  margin: 6px 0 0
  padding-left: 18px
</style>
