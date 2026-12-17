<!--***************************************************************************
 * @file
 * @brief Display package details with selectable columns and a dependency view.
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
  <q-table
    flat
    bordered
    :rows="pkgs"
    :columns="columns"
    :visible-columns="visibleColumns"
    style="width: 100%; margin-bottom: 16px"
    hide-pagination
    row-key="compositeId"
    :rows-per-page-options="[0]"
    dense
  >
    <template v-slot:top>
      <q-select
        v-model="visibleColumns"
        multiple
        outlined
        dense
        options-dense
        :display-value="$q.lang.table.columns"
        emit-value
        map-options
        :options="columns"
        option-value="name"
        options-cover
        style="min-width: 150px"
      />
      <q-toggle
        v-model="installationsModel"
        label="Installations & Dependencies"
        color="primary"
        size="sm"
        left-label
        style="margin-left: auto"
        @update:model-value="
              (value : boolean) => setLocalStorage(installationsModelPref, value)
            "
      />
    </template>
    <template v-slot:body-cell-selected="props">
      <q-td :props="props">
        <div class="table-selected-cell">
          <q-checkbox
            :model-value="
              props.row.restrictedType === 'advertised-restricted'
                ? false
                : props.row.selected
            "
            @update:model-value="
              (value: boolean) => {
                if (props.row.restrictedType !== 'advertised-restricted') {
                  props.row.selected = value;
                  packageStore.updateTechnologyCountByPkg(props.row, value);
                }
              }
            "
            :disable="props.row.restrictedType === 'advertised-restricted'"
            size="xs"
          />
          <RestrictedPackageActions
            v-if="props.row.restrictedType === 'advertised-restricted'"
            :pkg="props.row"
          />
        </div>
      </q-td>
    </template>
    <template v-slot:body-cell-icon="props">
      <q-td :props="props">
        <q-avatar size="28px" class="package-avatar">
          <q-icon :name="props.row.icon ? props.row.icon : ''" size="20px" />
        </q-avatar>
      </q-td>
    </template>
    <template v-slot:body="props">
      <q-tr :props="props">
        <q-td v-for="col in props.cols" :key="col.name" :props="props">
          <template v-if="col.name === 'selected'">
            <div class="table-selected-cell">
              <q-checkbox
                :model-value="
                  props.row.restrictedType === 'advertised-restricted'
                    ? false
                    : props.row.selected
                "
                @update:model-value="
                  (value: boolean) => {
                    if (props.row.restrictedType !== 'advertised-restricted')
                      props.row.selected = value;
                  }
                "
                :disable="props.row.restrictedType === 'advertised-restricted'"
                size="sm"
              />
              <RestrictedPackageActions
                v-if="props.row.restrictedType === 'advertised-restricted'"
                :pkg="props.row"
              />
            </div>
          </template>
          <q-avatar
            v-else-if="col.name === 'icon'"
            size="28px"
            class="package-avatar"
          >
            <q-icon :name="props.row.icon ? props.row.icon : ''" size="20px" />
          </q-avatar>
          <template v-else>{{ col.value }}</template>
        </q-td>
      </q-tr>
      <q-tr
        v-show="
          installationsModel &&
          (props.row.installed || props.row.dependencies?.length > 0)
        "
        :props="props"
      >
        <q-td colspan="100%">
          <div v-if="props.row.dependencies?.length > 0" class="text-left">
            <strong>Dependencies:</strong>
            <div
              v-for="dep in props.row.dependencies"
              :key="dep.id"
              style="margin-left: 16px"
            >
              {{ dep.id }}- {{ dep.version }}
              <div v-if="dep.installed" class="text-left">
                <strong style="margin-left: 8px">Installations:</strong>
                <div
                  v-for="path in dep.installations"
                  :key="path"
                  style="margin-left: 16px"
                >
                  {{ path }}
                </div>
              </div>
            </div>
          </div>
          <div v-else class="text-left">
            <strong>Installations:</strong>
            <div
              v-for="path in props.row.installations"
              :key="path"
              style="margin-left: 16px"
            >
              {{ path }}
            </div>
          </div>
        </q-td>
      </q-tr>
    </template>
  </q-table>
</template>
<script setup lang="ts">
import { ref, watch } from 'vue';
import { Pkg } from 'src/models/models';
import { useQuasar, QTableProps } from 'quasar';
import { usePackageStore } from 'src/stores/package';
import RestrictedPackageActions from 'src/components/RestrictedPackageActions.vue';

const installationsModelPref = 'installationsModelPref';
const visibleColumnsPref = 'visibleColumnsPref';

const $q = useQuasar();
const packageStore = usePackageStore();

defineProps<{
  pkgs: Pkg[];
}>();

const installationsModel = ref(
  $q.localStorage.getItem(installationsModelPref) === true
);

const setLocalStorage = (key: string, value: boolean) => {
  $q.localStorage.set(key, value);
};

const getVisibleColumns = (): QTableProps['visibleColumns'] => {
  const pref = $q.localStorage.getItem(visibleColumnsPref);

  return pref
    ? <QTableProps['visibleColumns']>pref
    : [
        'selected',
        'icon',
        'compositeId',
        'id',
        'version',
        'description',
        'label',
        'packageType',
        'installerType',
        'installed',
      ];
};

const visibleColumns = ref(getVisibleColumns());

watch(
  () => visibleColumns.value,
  async (newVal) => {
    $q.localStorage.set(visibleColumnsPref, newVal);
  }
);

const columns: QTableProps['columns'] = [
  {
    name: 'selected',
    label: 'Selected',
    align: 'left',
    field: (row: Pkg) => row.selected,
    sortable: true,
  },
  {
    name: 'icon',
    label: 'Icon',
    align: 'left',
    field: (row: Pkg) => row.icon,
  },
  {
    name: 'compositeId',
    label: 'CompId',
    align: 'left',
    field: (row: Pkg) => row.compositeId,
    sortable: true,
  },
  {
    name: 'id',
    label: 'ID',
    align: 'left',
    field: (row: Pkg) => row.id,

    sortable: true,
  },
  {
    name: 'version',
    label: 'Version',
    align: 'left',
    field: (row: Pkg) => row.version,
    sortable: true,
  },
  {
    name: 'label',
    label: 'Label',
    align: 'left',
    field: (row: Pkg) => (row.label ? row.label : ''),
    sortable: true,
  },
  {
    name: 'description',
    label: 'Description',
    align: 'left',
    field: (row: Pkg) => (row.label ? row.description : ''),
    sortable: true,
  },
  {
    name: 'packageType',
    label: 'Package Type',
    align: 'left',
    field: (row: Pkg) => row.packageType,
    sortable: true,
  },
  {
    name: 'installerType',
    label: 'Installer Type',
    align: 'left',
    field: (row: Pkg) => row.installerType,
    sortable: true,
  },
  {
    name: 'installed',
    label: 'Installed',
    align: 'left',
    field: (row: Pkg) => row.installed,
    sortable: true,
  },
];
</script>
<style lang="sass" scoped>
.table-selected-cell
  display: flex
  align-items: center
  gap: 8px
</style>
