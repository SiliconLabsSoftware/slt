<!--***************************************************************************
 * @file
 * @brief Wrap installer pages with version, settings, and account controls.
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
  <q-layout view="lHh Lpr lFf">
    <div class="wizard-header">
      <div>
        Simplicity Installer <span>&nbsp;{{ appVersion }}</span>
      </div>
      <div class="wizard-header-buttons">
        <q-btn
          v-if="showSettingsCog"
          :icon="mdiCog"
          flat
          dense
          round
          color="primary"
          class="settings-btn"
          aria-label="Settings"
          :to="{ name: 'settings' }"
        >
          <q-tooltip>Settings</q-tooltip>
        </q-btn>
        <q-btn
          label="Log In"
          class="auth-button"
          v-if="!authStore.loggedIn && !isBlockedRoute"
          @click="openAuthWindow"
          flat
          no-caps
        ></q-btn>
        <q-btn-dropdown
          v-else-if="authStore.loggedIn"
          :label="authStore.userInfo.email"
          :title="`Logged in as ${authStore.userInfo.given_name} ${authStore.userInfo.family_name}`"
          :id="`userid-${authStore.userInfo.user_id}`"
          class="auth-dropdown"
          flat
          no-caps
        >
          <q-list>
            <q-item clickable v-close-popup @click="handleLogout">
              <q-item-section>
                <q-item-label>Log Out</q-item-label>
              </q-item-section>
            </q-item>
          </q-list>
        </q-btn-dropdown>
      </div>
    </div>
    <q-page-container>
      <router-view class="router-page" />
    </q-page-container>
    <ChooseInstallationLocationDialog />
  </q-layout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import { useQuasar } from 'quasar';
import { usePackageStore } from 'src/stores/package';
import { useAuthStore } from 'src/stores/auth';
import { mdiCog } from '@quasar/extras/mdi-v5';
import ChooseInstallationLocationDialog from 'src/components/ChooseInstallationLocationDialog.vue';

const route = useRoute();
const $q = useQuasar();
const packageStore = usePackageStore();

const authStore = useAuthStore();
const appVersion = ref('');
// Hide the settings cog while already inside the settings section, and while an
// install is in progress (distraction/cancel/summary) — changing remote sites
// there is meaningless and could surprise the user mid-install.
const showSettingsCog = computed(() => {
  const name = String(route.name);
  if (name.startsWith('settings')) return false;
  return !['distraction', 'cancel', 'summary'].includes(name);
});

const getVersion = async () => {
  if (!window.electronAPI) return;
  const version = await window.electronAPI.getAppVersion();
  if (version) appVersion.value = `- v${version}`;
};

const openAuthWindow = () => {
  authStore.getAuthorizeUrl();
};

const handleLogout = async () => {
  await authStore.logout();
};

function checkAuthStatus() {
  authStore.checkAuthStatus();
}

onMounted(() => {
  checkAuthStatus();
  getVersion();
});
</script>
<style lang="sass" scoped>

.wizard-header
  height: 50px
  line-height: 50px
  font-weight: 700
  font-size: 20px
  color: var(--text-1-alpha)
  padding-left: 23px
  display: flex
  align-items: center
  padding-right: 23px
  span
    font-weight: 400
    font-size: 16px
  .wizard-header-buttons
    display: flex
    align-items: center
    margin-left: auto
  .settings-btn
    margin-right: 18px
  .auth-dropdown, .auth-button
    background: var(--bg-1-platform-default)
    border: 1px solid var(--primary-borders)
.router-page
  height: calc(100vh - 50px)
  max-height: calc(100vh - 50px)
  overflow: hidden
</style>
