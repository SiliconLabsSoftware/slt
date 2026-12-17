<!--***************************************************************************
 * @file
 * @brief Offer sign-in or sales contact for restricted packages.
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
  <q-btn
    v-if="pkg.restrictedAction === 'login'"
    size="sm"
    color="primary"
    outline
    no-caps
    label="Log In"
    :id="`pkg_login_${pkg.id}_${pkg.version}`"
    @click="login"
  >
    <q-tooltip>
      This package is restricted. Log in to check whether your account has
      access.
    </q-tooltip>
  </q-btn>
  <q-btn
    v-else-if="pkg.restrictedAction === 'contact-sales'"
    size="sm"
    color="primary"
    outline
    no-caps
    label="Contact Sales"
    :disable="!pkg.contactUrl"
    :id="`pkg_contact_${pkg.id}_${pkg.version}`"
    @click="contactSales"
  >
    <q-tooltip v-if="!pkg.contactUrl">
      No contact URL was provided for this package.
    </q-tooltip>
    <q-tooltip v-else>
      Your account does not have access to this package. Contact sales to
      request access.
    </q-tooltip>
  </q-btn>
</template>

<script setup lang="ts">
import { Pkg } from 'src/models/models';
import { useAuthStore } from 'src/stores/auth';

const props = defineProps({
  pkg: {
    type: Object as () => Pkg,
    required: true,
  },
});

const authStore = useAuthStore();

const login = () => {
  authStore.getAuthorizeUrl();
};

const contactSales = () => {
  const url = props.pkg.contactUrl;
  if (!url) return;
  if (window.electronAPI) {
    window.electronAPI.openExternalUrl(url);
  } else {
    window.open(url, '_blank');
  }
};
</script>
