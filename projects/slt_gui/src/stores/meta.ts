/*******************************************************************************
 * @file
 * @brief Load and cache resource tiles for the installation wizard.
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

import { defineStore } from 'pinia';
import { api } from 'src/boot/axios.js';
import { Distraction, Technology } from 'src/models/models';

interface State {
  distractions: Distraction[];
  technologies: Technology[];
}

export const useMetaStore = defineStore('meta', {
  state: (): State => ({
    distractions: [],
    technologies: [],
  }),
  getters: {},
  actions: {
    async getDistractions() {
      const url = '/api/distractions';
      return new Promise((resolve) => {
        return api.get(url).then((response) => {
          this.distractions = response.data.data;
          resolve(response);
        });
      });
    },
  },
});
