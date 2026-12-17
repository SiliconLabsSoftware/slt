/*******************************************************************************
 * @file
 * @brief Manage the daemon WebSocket connection and dispatch incoming installer events.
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

import { WebSocketWrapper } from '@silabstools/quasar-ui-studio-library';
import { usePackageStore } from 'src/stores/package';
import { useAuthStore } from 'src/stores/auth';
import { uid } from 'quasar';
import { WebSocketMessage, MessageTypes } from 'src/models/models';
import { handleActiveInstallationChanged } from './installation-changes';

class WebSocketManager {
  private static instance: WebSocketManager | null = null;
  private ws: WebSocketWrapper | null = null;
  public wsClientId: string = uid();

  private constructor() {
    // Private constructor prevents external instantiation
  }

  static getInstance(): WebSocketManager {
    if (!WebSocketManager.instance) {
      WebSocketManager.instance = new WebSocketManager();
    }
    return WebSocketManager.instance;
  }

  installerSocketOnMessage(event: MessageEvent) {
    console.log('WebSocket message received:', event);

    try {
      const message: WebSocketMessage = JSON.parse(event.data);

      // Route messages to appropriate stores
      switch (message.type) {
        case MessageTypes.ACTIVE_INSTALLATION_CHANGED: {
          void handleActiveInstallationChanged(message.data).catch((error) => {
            console.error('Could not refresh the active installation:', error);
          });
          break;
        }
        case MessageTypes.INSTALL_PROGRESS: {
          const packageStore = usePackageStore();
          packageStore.handleInstallProgress(message.data);
          break;
        }

        case MessageTypes.AUTH_SUCCESS: {
          const authStore = useAuthStore();
          authStore.handleAuthSuccess(message.data);
          break;
        }

        case MessageTypes.AUTH_ERROR: {
          const authStoreError = useAuthStore();
          authStoreError.handleAuthError(message.data);
          break;
        }

        case MessageTypes.REMOTES_UPDATED: {
          const pkgStoreRemotes = usePackageStore();
          pkgStoreRemotes.handleRemotesUpdated();
          break;
        }

        default:
          console.warn('Unknown message type:', message.type);
      }
    } catch (error) {
      console.error('Error parsing WebSocket message:', error);
    }
  }

  installerSocketOnError(event: MessageEvent) {
    console.error('WebSocket error:', event);
  }

  create() {
    if (this.ws) {
      console.warn('WebSocket already exists, closing existing connection');
      this.close();
    }

    this.ws = new WebSocketWrapper(
      `ws://${window.location.host}/ws/${this.wsClientId}`,
      this,
      'installerSocket'
    );
    this.ws.init();
    return this.ws;
  }

  close() {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  // Optional: Method to destroy the singleton instance
  static destroyInstance() {
    if (WebSocketManager.instance) {
      WebSocketManager.instance.close();
      WebSocketManager.instance = null;
    }
  }
}

export { WebSocketManager };
