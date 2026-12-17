/*******************************************************************************
 * @file
 * @brief Verify the metadata store's defaults and resource tile retrieval.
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
 ******************************************************************************/

import { Loading, Notify } from 'quasar';
import { setActivePinia, createPinia } from 'pinia';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { useMetaStore } from 'src/stores/meta';
import { api } from 'boot/axios';
import { Distraction } from 'src/models/models';

installQuasarPlugin({ plugins: { Loading, Notify } });

describe('Metastore', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  it('test Metastore default values', async () => {
    const metaStore = useMetaStore();

    expect(metaStore.distractions).toStrictEqual([]);
    expect(metaStore.technologies).toStrictEqual([]);
  });
  it('test Metastore getDistractions', async () => {
    const metaStore = useMetaStore();
    const input: Distraction[] = [
      {
        id: 'dist id',
        url: 'some url',
        label: 'some label',
        description: 'some description',
        buttonLabel: 'some button label',
        icon: 'some icon',
      },
    ];
    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: input,
        },
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(metaStore.distractions).toStrictEqual([]);
    await metaStore.getDistractions();
    expect(api.get).toHaveBeenLastCalledWith('/api/distractions');
    expect(metaStore.distractions).toStrictEqual(input);
  });
});
