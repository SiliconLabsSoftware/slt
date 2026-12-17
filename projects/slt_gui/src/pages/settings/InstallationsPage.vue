<!--***************************************************************************
 * @file
 * @brief Manage registered installation directories and show their active and missing states.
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
  <q-scroll-area class="installations-page">
    <section class="installations-panel" aria-labelledby="installations-title">
      <h1 id="installations-title" class="installations-title">
        Installation Directory
      </h1>
      <p class="installations-description">
        Your installation directories are listed below. The active directory will be used for installing, updating and removing packages.
        Use "Browse" and "Setup new" to add more installation directories.
      </p>
      <q-linear-progress
        v-if="store.installationLoading && store.installations.length"
        indeterminate
        color="primary"
        class="q-mb-sm"
        aria-label="Refreshing installations"
      />

      <q-banner
        v-if="store.installationError && !isProcessConflict"
        class="installation-error q-mb-md"
        rounded
        dense
        role="alert"
      >
        <template #avatar>
          <q-icon name="error_outline" color="negative" />
        </template>
        <div>
          <div class="text-body2">{{ store.installationError.message }}</div>
          <div
            v-if="store.installationError.committed"
            class="text-caption q-mt-xs"
          >
            The change was committed. The catalog below reflects the committed
            state; a follow-up operation needs attention.
          </div>
          <div
            v-if="store.installationError.targetSltDir"
            class="text-caption q-mt-xs"
          >
            Processes are running from
            {{ store.installationError.targetSltDir }}.
          </div>
          <ul
            v-if="store.installationError.running?.length"
            class="running-list"
          >
            <li
              v-for="(pkg, index) in store.installationError.running"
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
        </div>
        <template #action>
          <q-btn
            flat
            no-caps
            label="Retry refresh"
            :loading="store.installationLoading"
            @click="store.fetchInstallations()"
          />
        </template>
      </q-banner>
      <q-banner
        v-if="browseError"
        class="installation-error q-mb-md"
        dense
        role="alert"
      >
        {{ browseError }}
      </q-banner>

      <output
        v-if="store.installationLoading && !store.installations.length"
        class="installation-state"
      >
        <q-spinner color="primary" size="28px" />
        <span>Loading installations…</span>
      </output>
      <div
        v-else-if="!store.installations.length && !store.installationError"
        class="installation-state"
      >
        <span>No installations were returned.</span>
        <q-btn flat no-caps label="Retry" @click="store.fetchInstallations()" />
      </div>

      <div
        v-else-if="store.installations.length"
        class="installation-list"
        role="radiogroup"
        aria-label="Installations"
      >
        <div
          v-for="installation in store.installations"
          :key="installation.path"
          class="installation-row"
          :class="{ 'installation-row--active': installation.active }"
        >
          <q-radio
            :model-value="store.activeInstallation"
            :val="installation.path"
            color="primary"
            :aria-label="`Make ${installation.path} active`"
            :disable="
              store.installationBusy ||
              installation.missing ||
              installation.active
            "
            @update:model-value="requestSet(installation.path)"
          />
          <div class="installation-details">
            <div class="installation-path" :title="installation.path">
              {{ installation.path }}
            </div>
            <div class="installation-count">
              <template v-if="installation.missing"
                >Not found on disk.</template
              >
              <template v-else-if="installation.packageCount === null"
                >Package count unavailable.</template
              >
              <template v-else
                >{{ installation.packageCount }}
                {{ installation.packageCount === 1 ? 'package' : 'packages' }}
                installed.</template
              >
            </div>
          </div>
          <span
            v-if="installation.active"
            class="installation-status installation-status--active"
            >(Active)</span
          >
          <span
            v-else-if="installation.missing"
            class="installation-status installation-status--missing"
            >(missing)</span
          >
          <q-btn
            flat
            dense
            round
            icon="delete_outline"
            color="primary"
            :aria-label="`Remove ${installation.path}`"
            :title="`Remove ${installation.path}`"
            :disable="store.installationBusy"
            @click="requestDelete(installation)"
          />
        </div>
      </div>

      <div
        class="add-installation-row"
        :class="{ 'add-installation-row--with-browse': canBrowse }"
      >
        <div v-if="canBrowse" class="browse-control">
          <q-btn
            outline
            no-caps
            color="primary"
            label="Browse…"
            :disable="store.installationBusy || browsing"
            :loading="browsing"
            title="Choose an installation folder"
            @click="browseForInstallation"
          />
        </div>
        <q-input
          v-model="installationPath"
          outlined
          dense
          aria-label="Installation path"
          class="installation-path-input"
          :disable="store.installationBusy || browsing"
          @keyup.enter="requestAdd"
        />
        <q-btn
          unelevated
          no-caps
          color="primary"
          label="Setup new"
          :disable="
            !installationPath.trim() || store.installationBusy || browsing
          "
          @click="requestAdd"
        />
      </div>
    </section>

    <q-dialog v-model="showSetConfirmation" persistent>
      <q-card class="confirmation-card">
        <q-card-section class="text-h6"
          >Change active installation</q-card-section
        >
        <q-card-section>
          Switching makes this installation active in the UI and CLI, updates
          your shortcuts, and directs future package installs and removals here;
          packages in other installations remain unchanged. Do you want to
          proceed?
          <div class="confirmation-path">{{ pendingSetPath }}</div>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn
            flat
            no-caps
            label="Cancel"
            :disable="isMutating"
            @click="
              showSetConfirmation = false;
              pendingSetPath = '';
            "
          />
          <q-btn
            unelevated
            no-caps
            color="primary"
            label="Switch"
            :loading="isMutating"
            @click="confirmSet"
          />
        </q-card-actions>
      </q-card>
    </q-dialog>

    <q-dialog v-model="showAddConfirmation" persistent>
      <q-card class="confirmation-card">
        <q-card-section class="text-h6">Setup new</q-card-section>
        <q-card-section>
          A new, empty installation will be created at
          <span class="confirmation-path">{{ pendingAddPath }}</span>
          and made active. Do you want to proceed?
          <p v-if="isWindowsInstallation" class="setup-new-note">
            Warning: Note that on Windows, tools may have path length
            limitations.
          </p>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn
            flat
            no-caps
            label="Cancel"
            :disable="isMutating"
            @click="
              showAddConfirmation = false;
              pendingAddPath = '';
            "
          />
          <q-btn
            unelevated
            no-caps
            color="primary"
            label="Setup new"
            :loading="isMutating"
            @click="confirmAdd"
          />
        </q-card-actions>
      </q-card>
    </q-dialog>

    <q-dialog v-model="showDeleteConfirmation" persistent>
      <q-card class="confirmation-card">
        <q-card-section class="text-h6">Remove installation</q-card-section>
        <q-card-section>
          {{ deleteConfirmationText }}
          <div class="confirmation-path">{{ pendingDelete?.path }}</div>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn
            flat
            no-caps
            label="Cancel"
            :disable="isMutating"
            @click="
              showDeleteConfirmation = false;
              pendingDelete = null;
            "
          />
          <q-btn
            unelevated
            no-caps
            color="primary"
            label="Remove"
            :loading="isMutating"
            @click="confirmDelete"
          />
        </q-card-actions>
      </q-card>
    </q-dialog>
    <q-dialog v-model="showProcessConfirmation" persistent>
      <q-card class="confirmation-card">
        <q-card-section class="text-h6">Packages are running</q-card-section>
        <q-card-section>
          <p>{{ processConflict?.message }}</p>
          <p>
            Stop the processes listed below and retry the
            {{ retryOperation?.kind === 'delete' ? 'removal' : 'change' }}?
            Unsaved work in these applications may be lost.
          </p>
          <div>Requested installation:</div>
          <div class="confirmation-path">{{ retryOperation?.path }}</div>
          <div class="q-mt-sm">Processes are running from:</div>
          <div class="confirmation-path">
            {{ processConflict?.targetSltDir }}
          </div>
          <ul class="running-list">
            <li
              v-for="(pkg, index) in processConflict?.running"
              :key="`${pkg.id}-${pkg.path}-${index}`"
            >
              {{ pkg.id }}<span v-if="pkg.version">/{{ pkg.version }}</span>
              <div class="confirmation-path">{{ pkg.path }}</div>
              <ul>
                <li
                  v-for="process in pkg.processes"
                  :key="`${process.pid}-${process.name}`"
                >
                  {{ process.name || 'Process' }} (PID {{ process.pid }})
                </li>
              </ul>
            </li>
          </ul>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn
            flat
            no-caps
            label="Cancel"
            :disable="store.installationBusy"
            @click="cancelProcessRetry"
          />
          <q-btn
            unelevated
            no-caps
            color="primary"
            label="Stop and retry"
            :loading="isMutating"
            :disable="store.installationBusy"
            @click="retryAfterStopping"
          />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </q-scroll-area>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import type {
  InstallationAPIError,
  InstallationSetting,
} from 'src/models/models';
import { useSettingsStore } from 'src/stores/settings';

const store = useSettingsStore();
const installationPath = ref('');
const pendingSetPath = ref('');
const pendingAddPath = ref('');
const pendingDelete = ref<InstallationSetting | null>(null);
const showSetConfirmation = ref(false);
const showAddConfirmation = ref(false);
const showDeleteConfirmation = ref(false);
// Retain the original request, not the process target: switching checks the
// installation being left, while deletion checks the installation being removed.
type PendingOperation = { kind: 'set' | 'add' | 'delete'; path: string };
const retryOperation = ref<PendingOperation | null>(null);
const processConflict = ref<InstallationAPIError | null>(null);
const showProcessConfirmation = ref(false);
const browsing = ref(false);
const browseError = ref('');
const canBrowse = computed(
  () => typeof window.electronAPI?.chooseInstallationDirectory === 'function'
);
// Daemon path style: Windows installs use drive-letter roots.
const isWindowsInstallation = computed(() =>
  /^[a-z]:[\\/]/i.test(store.activeInstallation)
);
const isMutating = computed(() => store.installationMutation !== null);
// Uncommitted process conflicts are handled by the Stop and retry dialog.
// Keep committed failures visible: those must not be retried as a switch.
const isProcessConflict = computed(
  () =>
    store.installationError?.code === 'installation_processes_running' &&
    !store.installationError.committed
);
const deleteConfirmationText = computed(() => {
  const target = pendingDelete.value;
  if (!target) return '';
  if (!target.active) {
    return 'Removing this installation permanently deletes its packages and files. The active installation stays unchanged.';
  }
  if (store.installations.length > 1) {
    return 'Removing the active installation permanently deletes its packages and files, then switches to another available installation and updates shortcuts.';
  }
  return 'Removing the active installation permanently deletes its packages and files, then recreates an empty default installation and makes it active.';
});

function requestSet(path: string) {
  if (path === store.activeInstallation || store.installationBusy) return;
  pendingSetPath.value = path;
  showSetConfirmation.value = true;
}

async function confirmSet() {
  if (!pendingSetPath.value) return;
  await runOperation({ kind: 'set', path: pendingSetPath.value });
  showSetConfirmation.value = false;
  pendingSetPath.value = '';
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

function requestAdd() {
  if (
    !installationPath.value.trim() ||
    store.installationBusy ||
    browsing.value
  )
    return;
  const path = installationPath.value.trim();
  // Trim a trailing separator using the daemon path style. The path is used as entered.
  const windowsPath = /^[a-z]:[\\/]/i.test(store.activeInstallation);
  pendingAddPath.value = trimTrailingSeparators(path, windowsPath);
  showAddConfirmation.value = true;
}

async function confirmAdd() {
  if (!pendingAddPath.value) return;
  await runOperation({ kind: 'add', path: pendingAddPath.value });
  showAddConfirmation.value = false;
  pendingAddPath.value = '';
}

function requestDelete(installation: InstallationSetting) {
  if (store.installationBusy) return;
  pendingDelete.value = installation;
  showDeleteConfirmation.value = true;
}

async function confirmDelete() {
  const target = pendingDelete.value;
  if (!target) return;
  await runOperation({ kind: 'delete', path: target.path });
  showDeleteConfirmation.value = false;
  pendingDelete.value = null;
}

function clearProcessRetry() {
  showProcessConfirmation.value = false;
  retryOperation.value = null;
  processConflict.value = null;
}

function cancelProcessRetry() {
  if (store.installationBusy) return;
  clearProcessRetry();
}

async function retryAfterStopping() {
  const operation = retryOperation.value;
  if (!operation || store.installationBusy) return;
  // Each click authorizes one fresh request. Core reacquires its lock and
  // rechecks processes; another conflict requires another explicit decision.
  await runOperation(operation, true);
}

async function runOperation(operation: PendingOperation, stopRunning = false) {
  if (store.installationBusy) return;
  try {
    if (operation.kind === 'delete') {
      await store.deleteInstallation(operation.path, stopRunning);
    } else if (operation.kind === 'add') {
      await store.createInstallation(operation.path, stopRunning);
    } else {
      await store.setInstallation(operation.path, stopRunning);
    }
    if (operation.kind === 'add') installationPath.value = '';
    clearProcessRetry();
  } catch {
    const error = store.installationError;
    if (error?.code === 'installation_processes_running' && !error.committed) {
      retryOperation.value = operation;
      processConflict.value = error;
      showProcessConfirmation.value = true;
      return;
    }
    // The store applies any committed catalog before surfacing a partial failure.
    // Never retry a committed change as if it had been rolled back.
    if (error?.committed && operation.kind === 'add')
      installationPath.value = '';
    clearProcessRetry();
  }
}

async function browseForInstallation() {
  if (!canBrowse.value || store.installationBusy || browsing.value) return;
  browsing.value = true;
  browseError.value = '';
  try {
    const selectedPath =
      await window.electronAPI?.chooseInstallationDirectory?.();
    if (selectedPath) installationPath.value = selectedPath;
  } catch {
    browseError.value =
      'Could not open the folder picker. Enter a path manually and try again.';
  } finally {
    browsing.value = false;
  }
}
</script>

<style lang="sass" scoped>
.installations-page
  height: 100%
  width: 100%

.installations-panel
  min-height: 100%
  margin: 14px 16px
  padding: 18px 24px
  border: 1px solid var(--alto)
  border-radius: 6px
  background: var(--background-2)

.installations-title
  margin: 0 0 6px
  color: var(--text-1)
  font-size: 18px
  font-weight: 600
  line-height: 1.2

.installations-description
  margin: 0 0 12px
  color: var(--dove-gray)
  font-size: 13px
  line-height: 1.5

.installation-list
  width: 100%

.installation-row
  display: flex
  align-items: center
  gap: 10px
  min-height: 68px
  border-bottom: 1px solid var(--alto)

.installation-details
  min-width: 0
  flex: 1

.installation-path
  overflow: hidden
  color: var(--text-1)
  font-size: 14px
  font-weight: 600
  text-overflow: ellipsis
  white-space: nowrap

.installation-count
  margin-top: 3px
  color: var(--dove-gray)
  font-size: 12px

.installation-status
  flex: 0 0 auto
  font-size: 13px
  white-space: nowrap
  &--active
    color: var(--primary)
  &--missing
    color: var(--q-warning)

.add-installation-row
  display: grid
  grid-template-columns: minmax(120px, 1fr) auto
  align-items: start
  gap: 12px
  margin-top: 14px
  &--with-browse
    grid-template-columns: auto minmax(120px, 1fr) auto

.browse-control
  display: flex
  min-width: 92px
  min-height: 40px
  align-items: center
  justify-content: center

.installation-path-input
  min-width: 0

.installation-state
  display: flex
  align-items: center
  justify-content: center
  gap: 12px
  min-height: 120px
  color: var(--dove-gray)

.installation-error
  background: color-mix(in srgb, var(--q-negative) 8%, transparent)
  border: 1px solid color-mix(in srgb, var(--q-negative) 25%, transparent)

.running-list
  margin: 6px 0 0
  padding-left: 18px

.confirmation-card
  width: min(520px, calc(100vw - 32px))

.confirmation-path
  margin-top: 12px
  overflow-wrap: anywhere
  color: var(--dove-gray)
  font-family: monospace

.setup-new-note
  margin: 12px 0 0
  color: var(--dove-gray)

@media (max-width: 650px)
  .installations-panel
    margin: 8px
    padding: 14px

  .installation-row
    gap: 4px

  .installation-status
    font-size: 11px

  .add-installation-row, .add-installation-row--with-browse
    grid-template-columns: minmax(0, 1fr) auto
    gap: 8px

  .browse-control
    grid-column: 1 / -1

  .installation-path-input
    grid-column: 1
</style>
