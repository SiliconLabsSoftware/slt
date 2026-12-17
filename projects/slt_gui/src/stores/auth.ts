/*******************************************************************************
 * @file
 * @brief Track the current user's sign-in state and manage authentication actions.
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
import { UserInfo } from 'src/models/models';
import { Notify } from 'quasar';

interface State {
  authorizeUrl: string;
  loggedIn: boolean;
  userInfo: UserInfo;
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    authorizeUrl: '',
    loggedIn: false,
    userInfo: {
      user_id: '',
      email: '',
      family_name: '',
      given_name: ''
    }
  }),
  getters: {},
  actions: {
    async getAuthorizeUrl() {
      const url = '/api/auth/sf/authorize-url';
      try {
        const response = await api.get(url);
        // Open the verification URI in a new tab
        const verificationUri = response.data.data.verification_uri;
        window.open(verificationUri, '_blank');
        return response;
      } catch (error: any) {
        // Extract error message from response
        const errorMessage =
          error?.response?.data?.error ||
          error?.message ||
          'Failed to get authorization URL';

        // Display error to user
        this.handleAuthError(errorMessage);
        throw error;
      }
    },
    async checkAuthStatus() {
      const url = '/api/auth/status';
      try {
        const response = await api.get(url);
        const authStatus = response.data.data;
        this.loggedIn = authStatus.authenticated;
        if (authStatus.authenticated && authStatus.user_info) {
          this.handleAuthSuccess(authStatus.user_info);
        } else {
          // Reset user info if not authenticated
          this.userInfo = {
            user_id: '',
            email: '',
            family_name: '',
            given_name: ''
          };
        }
        return response;
      } catch (error) {
        window.console.error('Error checking auth status:', error);
        this.loggedIn = false;
        this.userInfo = {
          user_id: '',
          email: '',
          family_name: '',
          given_name: ''
        };
        throw error;
      }
    },
    handleAuthSuccess(userInfo: UserInfo) {
      this.userInfo = userInfo;
      this.loggedIn = true;
    },
    handleAuthError(errorData: { error?: string } | string) {
      // Extract error message
      const errorMessage =
        typeof errorData === 'string'
          ? errorData
          : errorData?.error ?? 'Authentication failed';

      // Reset auth state on error
      this.loggedIn = false;
      this.userInfo = {
        user_id: '',
        email: '',
        family_name: '',
        given_name: ''
      };

      // Display error notification to user
      Notify.create({
        type: 'negative',
        message: `Authentication Error: ${errorMessage}`,
        position: 'top',
        timeout: 5000,
        actions: [{ icon: 'close', color: 'white' }]
      });

      window.console.error('Authentication error:', errorMessage);
    },
    async logout() {
      const url = '/api/auth/logout';
      try {
        await api.post(url);
        // Reset state after successful logout
        this.loggedIn = false;
        this.userInfo = {
          user_id: '',
          email: '',
          family_name: '',
          given_name: ''
        };
      } catch (error) {
        window.console.error('Error logging out:', error);
        // Still reset state even if API call fails
        this.loggedIn = false;
        this.userInfo = {
          user_id: '',
          email: '',
          family_name: '',
          given_name: ''
        };
        throw error;
      }
    }
  }
});
