<!--***************************************************************************
 * @file
 * @brief Show a package update and expose actions for that version.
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
  <div class="tile">
    <q-skeleton
      v-if="loading"
      type="circle"
      class="tile-icon"
      style="height: 20px; width: 20px"
    />
    <q-icon v-else :name="mdiWrenchOutline" class="tile-icon" color="primary" />
    <div class="tile-text">
      <q-skeleton
        v-if="loading"
        type="text"
        class="title"
        style="width: 100px"
      />
      <div v-else class="title">
        {{ `${pkg.label} - ${pkg.version}` }}
      </div>

      <q-skeleton v-if="loading" type="text" class="description" />
      <div v-else class="description">
        <q-tooltip>{{ pkg.label }}</q-tooltip
        >{{ pkg.label }}
      </div>
    </div>
    <q-checkbox
      size="sm"
      :model-value="pkg.selected"
      id="checkbox_update"
      @update:model-value="(value) => $emit('select', value)"
      :disable="disabled"
    >
      <q-tooltip v-if="disabled">{{ t('operationInProgress') }}</q-tooltip>
    </q-checkbox>
    <q-skeleton
      v-if="loading"
      type="circle"
      class="button-wrapper"
      style="height: 20px; width: 8px"
    />
    <div v-else class="button-wrapper">
      <q-btn
        @click.stop
        class="button-secondary"
        outline
        no-caps
        flat
        dense
        :title="disabled ? t('operationInProgress') : 'Update actions'"
        :disable="disabled"
      >
        <q-icon size="sm" :name="mdiDotsVertical" />
        <ContextMenu
          :items="[
            {
              label: 'Update',
              icon: mdiWrenchOutline,
              tooltip: 'Update this package',
              action: () => $emit('update'),
            },
          ]"
        />
      </q-btn>
    </div>
  </div>
</template>

<script setup lang="ts">
import ContextMenu from 'src/components/ContextMenu.vue';
import { mdiDotsVertical, mdiWrenchOutline } from '@quasar/extras/mdi-v5';
import { Pkg } from 'src/models/models';
import { PropType } from 'vue';
import { useI18n } from 'vue-i18n';
const { t } = useI18n();

defineProps({
  pkg: {
    type: Object as PropType<Pkg>,
    default: () => ({}),
  },
  loading: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

defineEmits(['update', 'select']);
</script>

<style lang="sass" scoped>
.tile
    display: grid
    grid-template-columns: 63px minmax(100px, 2.6fr) 32px 32px
    border-bottom: solid 1px rgba(113, 113, 113, 0.15)
    align-items: center
    padding-top: 10px
    padding-bottom: 7px
    .tile-icon
        font-size: 20px
        margin-left: 13px
    .tile-text
        display: flex
        flex-direction: column
        justify-content: center
        margin-right: 15px
        .title
            font-size: 14px
            line-height: 16px
            font-weight: 500
            letter-spacing: 0.34px
            margin-bottom: 4px
        .description
            font-size: 12px
            letter-spacing: 0.05px
            line-height: 14px
            overflow: hidden
            white-space: nowrap
            text-overflow: ellipsis
    .type, .last-opened
        font-size: 14px
    .button-wrapper
        justify-self: center

.body--light
  .header-text, .title, .type, .last-opened, .button-wrapper .button-secondary
    color: rgba(51, 51, 51, 0.8)
  .description
    color: rgba(113, 113, 113, 0.8)

.body--dark
  .header-text, .title, .type, .last-opened, .button-wrapper .button-secondary
    color: var(--sub-headers)
  .description
    color: var(--body-copy)
</style>
