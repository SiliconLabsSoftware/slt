<!--***************************************************************************
 * @file
 * @brief Require agreement to the linked license documents before continuing.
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
  <AlertDialog
    v-model="showAlert"
    title="License Agreement"
    :disable-close="false"
    :show-icon="false"
    id="licenseDialog"
    @update:model-value="onAlertClose"
  >
    <template #text>
      <div class="license-section">
        By continuing, you agree to our
        <a
          target="_blank"
          rel="noopener noreferrer"
          :href="TERMS_OF_SERVICE_URL"
          class="license-link"
          id="licenseDialogTermsLink"
        >Terms of Service</a>,
        <a
          target="_blank"
          rel="noopener noreferrer"
          :href="LICENSE_AGREEMENT_URL"
          class="license-link"
          id="licenseDialogLicenseLink"
        >License Agreement</a>, and
        <a
          target="_blank"
          rel="noopener noreferrer"
          :href="EVB_KIT_DISCLAIMER_URL"
          class="license-link"
          id="licenseDialogDisclaimerLink"
        >EVB/Kit Disclaimer</a>.
      </div>
      <div class="license-checkbox-row">
        <q-checkbox
          v-model="accepted"
          dense
          color="primary"
          id="licenseDialogCheckbox"
        />
        <span>I agree to the Terms of Service, License Agreement, and EVB/Kit Disclaimer</span>
      </div>
    </template>
    <template #action>
      <q-btn
        flat
        label="Cancel"
        color="grey"
        @click="closeAndCancel"
        id="licenseDialogCancelBtn"
      />
      <q-btn
        color="primary"
        style="margin-left: auto"
        label="Continue"
        unelevated
        :disable="!accepted"
        @click="closeAndAccept"
        id="licenseDialogAcceptBtn"
      />
    </template>
  </AlertDialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useDialogPluginComponent } from 'quasar';
import AlertDialog from 'src/components/dialogs/AlertDialog.vue';
import { TERMS_OF_SERVICE_URL, LICENSE_AGREEMENT_URL, EVB_KIT_DISCLAIMER_URL } from 'src/constants/license';

defineEmits([...useDialogPluginComponent.emits]);

const showAlert = ref(true);
const accepted = ref(false);
const { onDialogOK, onDialogCancel } = useDialogPluginComponent();

function onAlertClose(value: boolean) {
  if (!value) {
    onDialogCancel();
  }
}

function closeAndCancel() {
  showAlert.value = false;
  onDialogCancel();
}

function closeAndAccept() {
  showAlert.value = false;
  onDialogOK();
}
</script>

<style lang="sass" scoped>
.license-section
  font-size: 14px
  line-height: 1.6
  color: var(--body-copy)

.license-link
  color: var(--q-primary)
  text-decoration: none
  &:hover
    text-decoration: underline

.license-checkbox-row
  margin-top: 16px
  display: flex
  align-items: center
  gap: 8px
  font-size: 14px
</style>
