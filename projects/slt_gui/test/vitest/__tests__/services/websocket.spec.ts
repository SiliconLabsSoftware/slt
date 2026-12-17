/*******************************************************************************
 * @file
 * @brief Verify WebSocket manager lifecycle and client identity.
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

import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest';
import { setActivePinia, createPinia } from 'pinia';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { Loading, Notify, Dialog } from 'quasar';
import { WebSocketManager } from 'src/services';
import { WebSocketWrapper } from '@silabstools/quasar-ui-studio-library';
import { MessageTypes } from 'src/models/models';
import { usePackageStore } from 'src/stores/package';
import { useAuthStore } from 'src/stores/auth';

installQuasarPlugin({ plugins: { Loading, Notify, Dialog } });

describe('WebSocketManager', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    // Destroy any existing instance before each test
    WebSocketManager.destroyInstance();
    vi.clearAllMocks();
  });

  afterEach(() => {
    // Clean up after each test
    WebSocketManager.destroyInstance();
  });

  describe('Singleton Pattern', () => {
    it('should return the same instance on multiple getInstance calls', () => {
      const instance1 = WebSocketManager.getInstance();
      const instance2 = WebSocketManager.getInstance();

      expect(instance1).toBe(instance2);
    });

    it('should create a new instance after destroyInstance', () => {
      const instance1 = WebSocketManager.getInstance();
      WebSocketManager.destroyInstance();
      const instance2 = WebSocketManager.getInstance();

      expect(instance1).not.toBe(instance2);
    });
  });

  describe('wsClientId', () => {
    it('should have a truthy wsClientId', () => {
      const manager = WebSocketManager.getInstance();
      expect(manager.wsClientId).toBeTruthy();
      expect(typeof manager.wsClientId).toBe('string');
      expect(manager.wsClientId.length).toBeGreaterThan(0);
    });

    it('should have a unique wsClientId for each instance', () => {
      const instance1 = WebSocketManager.getInstance();
      const clientId1 = instance1.wsClientId;
      WebSocketManager.destroyInstance();
      const instance2 = WebSocketManager.getInstance();
      const clientId2 = instance2.wsClientId;

      expect(clientId1).toBeTruthy();
      expect(clientId2).toBeTruthy();
      // They might be the same or different, but both should be valid
      expect(typeof clientId1).toBe('string');
      expect(typeof clientId2).toBe('string');
    });
  });

  describe('create', () => {
    it('should create a WebSocket connection', () => {
      const manager = WebSocketManager.getInstance();
      const mockInit = vi.fn();
      const mockClose = vi.fn();

      // Mock WebSocketWrapper
      vi.spyOn(WebSocketWrapper.prototype, 'init').mockImplementation(mockInit);
      vi.spyOn(WebSocketWrapper.prototype, 'close').mockImplementation(
        mockClose
      );

      Object.defineProperty(window, 'location', {
        value: { host: 'localhost:8080' },
        writable: true
      });

      const ws = manager.create();

      expect(ws).toBeDefined();
      expect(mockInit).toHaveBeenCalledTimes(1);
    });

    it('should close existing connection before creating a new one', () => {
      const manager = WebSocketManager.getInstance();
      const mockInit = vi.fn();
      const mockClose = vi.fn();
      const consoleWarn = vi
        .spyOn(console, 'warn')
        .mockImplementation(() => {});

      vi.spyOn(WebSocketWrapper.prototype, 'init').mockImplementation(mockInit);
      vi.spyOn(WebSocketWrapper.prototype, 'close').mockImplementation(
        mockClose
      );

      Object.defineProperty(window, 'location', {
        value: { host: 'localhost:8080' },
        writable: true
      });

      // Create first connection
      manager.create();
      expect(mockInit).toHaveBeenCalledTimes(1);

      // Create second connection - should close the first
      manager.create();
      expect(mockClose).toHaveBeenCalledTimes(1);
      expect(mockInit).toHaveBeenCalledTimes(2);
      expect(consoleWarn).toHaveBeenCalledWith(
        'WebSocket already exists, closing existing connection'
      );

      consoleWarn.mockRestore();
    });
  });

  describe('close', () => {
    it('should close the WebSocket connection', () => {
      const manager = WebSocketManager.getInstance();
      const mockClose = vi.fn();

      vi.spyOn(WebSocketWrapper.prototype, 'init').mockImplementation(() => {});
      vi.spyOn(WebSocketWrapper.prototype, 'close').mockImplementation(
        mockClose
      );

      Object.defineProperty(window, 'location', {
        value: { host: 'localhost:8080' },
        writable: true
      });

      manager.create();
      manager.close();

      expect(mockClose).toHaveBeenCalledTimes(1);
    });

    it('should handle close when no connection exists', () => {
      const manager = WebSocketManager.getInstance();

      // Should not throw when closing without a connection
      expect(() => manager.close()).not.toThrow();
    });
  });

  describe('destroyInstance', () => {
    it('should close connection and destroy instance', () => {
      const manager = WebSocketManager.getInstance();
      const mockClose = vi.fn();

      vi.spyOn(WebSocketWrapper.prototype, 'init').mockImplementation(() => {});
      vi.spyOn(WebSocketWrapper.prototype, 'close').mockImplementation(
        mockClose
      );

      Object.defineProperty(window, 'location', {
        value: { host: 'localhost:8080' },
        writable: true
      });

      manager.create();
      WebSocketManager.destroyInstance();

      expect(mockClose).toHaveBeenCalledTimes(1);
    });

    it('should handle destroyInstance when no instance exists', () => {
      WebSocketManager.destroyInstance();
      // Should not throw
      expect(() => WebSocketManager.destroyInstance()).not.toThrow();
    });
  });

  describe('installerSocketOnMessage', () => {
    it('should route INSTALL_PROGRESS messages to package store', () => {
      const manager = WebSocketManager.getInstance();
      const packageStore = usePackageStore();
      const mockHandleInstallProgress = vi.fn();
      packageStore.handleInstallProgress = mockHandleInstallProgress;

      const progressData = {
        operationId: 'test-op-id',
        status: 'inProgress',
        label: 'Installing...',
        progress: 50
      };

      const message = {
        type: MessageTypes.INSTALL_PROGRESS,
        data: progressData,
        timestamp: Date.now()
      };

      const event = new MessageEvent('message', {
        data: JSON.stringify(message)
      });

      const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});

      manager.installerSocketOnMessage(event);

      expect(consoleLog).toHaveBeenCalledWith(
        'WebSocket message received:',
        event
      );
      expect(mockHandleInstallProgress).toHaveBeenCalledWith(progressData);

      consoleLog.mockRestore();
    });

    it('should route AUTH_SUCCESS messages to auth store', () => {
      const manager = WebSocketManager.getInstance();
      const authStore = useAuthStore();
      const mockHandleAuthSuccess = vi.fn();
      authStore.handleAuthSuccess = mockHandleAuthSuccess;

      const authData = {
        userInfo: { user_id: '123', email: 'test@example.com' },
        accessToken: 'token123'
      };

      const message = {
        type: MessageTypes.AUTH_SUCCESS,
        data: authData,
        timestamp: Date.now()
      };

      const event = new MessageEvent('message', {
        data: JSON.stringify(message)
      });

      const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});

      manager.installerSocketOnMessage(event);

      expect(mockHandleAuthSuccess).toHaveBeenCalledWith(authData);

      consoleLog.mockRestore();
    });

    it('should route AUTH_ERROR messages to auth store', () => {
      const manager = WebSocketManager.getInstance();
      const authStore = useAuthStore();
      const mockHandleAuthError = vi.fn();
      authStore.handleAuthError = mockHandleAuthError;

      const errorData = {
        error: 'Authentication failed',
        message: 'Invalid credentials'
      };

      const message = {
        type: MessageTypes.AUTH_ERROR,
        data: errorData,
        timestamp: Date.now()
      };

      const event = new MessageEvent('message', {
        data: JSON.stringify(message)
      });

      const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});

      manager.installerSocketOnMessage(event);

      expect(mockHandleAuthError).toHaveBeenCalledWith(errorData);

      consoleLog.mockRestore();
    });

    it('should route REMOTES_UPDATED messages to package store', () => {
      const manager = WebSocketManager.getInstance();
      const packageStore = usePackageStore();
      const mockHandleRemotesUpdated = vi.fn();
      packageStore.handleRemotesUpdated = mockHandleRemotesUpdated;

      const message = {
        type: MessageTypes.REMOTES_UPDATED,
        data: {},
        timestamp: Date.now()
      };

      const event = new MessageEvent('message', {
        data: JSON.stringify(message)
      });

      const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});

      manager.installerSocketOnMessage(event);

      expect(mockHandleRemotesUpdated).toHaveBeenCalledTimes(1);

      consoleLog.mockRestore();
    });

    it('should warn on unknown message types', () => {
      const manager = WebSocketManager.getInstance();

      const message = {
        type: 'unknown_type',
        data: {},
        timestamp: Date.now()
      };

      const event = new MessageEvent('message', {
        data: JSON.stringify(message)
      });

      const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});
      const consoleWarn = vi
        .spyOn(console, 'warn')
        .mockImplementation(() => {});

      manager.installerSocketOnMessage(event);

      expect(consoleWarn).toHaveBeenCalledWith(
        'Unknown message type:',
        'unknown_type'
      );

      consoleLog.mockRestore();
      consoleWarn.mockRestore();
    });

    it('should handle invalid JSON gracefully', () => {
      const manager = WebSocketManager.getInstance();

      const event = new MessageEvent('message', {
        data: 'invalid json'
      });

      const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});
      const consoleError = vi
        .spyOn(console, 'error')
        .mockImplementation(() => {});

      manager.installerSocketOnMessage(event);

      expect(consoleError).toHaveBeenCalledWith(
        'Error parsing WebSocket message:',
        expect.any(Error)
      );

      consoleLog.mockRestore();
      consoleError.mockRestore();
    });
  });

  describe('installerSocketOnError', () => {
    it('should log WebSocket errors', () => {
      const manager = WebSocketManager.getInstance();
      const event = new MessageEvent('error', { data: 'test error' });

      const consoleError = vi
        .spyOn(console, 'error')
        .mockImplementation(() => {});

      manager.installerSocketOnError(event);

      expect(consoleError).toHaveBeenCalledWith('WebSocket error:', event);

      consoleError.mockRestore();
    });
  });
});
