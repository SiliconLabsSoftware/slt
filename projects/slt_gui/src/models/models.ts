/*******************************************************************************
 * @file
 * @brief Define GUI types for packages, installation catalogs, progress, and daemon events.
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

declare global {
  interface Window {
    electronAPI?: {
      quitApp: () => void;
      getAppVersion: () => Promise<string>;
      openExternalUrl: (
        url: string
      ) => Promise<{ success: boolean; error?: string }>;
      chooseInstallationDirectory?: () => Promise<string | null>;
    };
  }
}

/** Top-level running process info (PID and name) for a package. */
export interface ProcessInfo {
  pid: number;
  name: string;
}

export interface LaunchListItem {
  launchId: string;
  packageId: string;
  packageVersion?: string;
  packagePath: string;
  apackId?: string;
  apackPath?: string;
  label?: string;
  toolTip?: string;
  category?: string;
  launchUiFunction?: string;
  uiKey?: string;
}

export interface Pkg {
  compositeId: string;
  id: string;
  version: string;
  label: string;
  description: string;
  icon: string;
  selected: boolean;
  subPackage: boolean;
  hidden: boolean;
  packageType: string;
  installerType: string;
  installations?: string[];
  path?: string;
  installed: boolean;
  dependencies?: Pkg[];
  technologies?: string[];
  required?: boolean;
  update?: Pkg;
  sltPropertyMap?: SltPropertyMap;
  userAdded?: boolean;
  subpackages?: { id: string; version: string }[];
  launchItems?: LaunchListItem[];
  /** Manifest restriction: "", "hidden-restricted", "advertised-restricted". */
  restrictedType?: string;
  /** Sales/landing URL shown on the "Contact Sales" CTA for advertised-restricted packages. */
  contactUrl?: string;
  /**
   * Server-computed CTA for advertised-restricted packages, fixed at list-fetch
   * time. "login" before authenticating, "contact-sales" once authenticated
   * without entitlement. Driven by the list response (not the live auth flag)
   * so the button only changes when the list is re-fetched.
   */
  restrictedAction?: 'login' | 'contact-sales' | '';
  /** Top-level SLT processes for this package (when returned from running check). */
  processes?: ProcessInfo[];
}

export interface SiSDK {
  id: string;
  label: string;
  description: string;
  extensions: Pkg[];
  hasUpdate: boolean;
}
export interface UpdatePkg {
  updated: Pkg;
  original: Pkg;
}
export interface UpdatePkgs {
  [key: string]: UpdatePkg;
}

export interface SltPropertyMap {
  sdkLtsTag?: string;
  sdkLtsTags?: string;
  releaseStream?: string;
  releaseNotesUrl?: string;
}

export interface PkgCategory {
  [key: string]: Pkg[];
}

export interface PkgDomain {
  [key: string]: {
    hasUpdate: boolean;
    label: string;
    type: string;
    pkgs: Pkg[];
  };
}
export interface PkgManagerCategory {
  [key: string]: PkgDomain;
}

export interface Distraction {
  id: string;
  url: string;
  label: string;
  description: string;
  buttonLabel: string;
  icon: string;
}

export interface Technology {
  id: string;
  recipeFile: string;
  label: string;
  description: string;
  icon: string;
  iconColor: string;
  totalCount: number;
  currentCount: number;
  selected: boolean;
  required: boolean;
}

export interface Progress {
  operationId: string;
  status: string;
  label: string;
  progress: number;
  result: Pkg[];
  subLabel: string;
  timeStarted: number;
  timeEnded: number;
  error: string;
  errorSummary?: string;
  errorDetails?: string[];
}

export interface ButtonOption {
  visible: boolean;
  enabled: boolean;
  label: string;
  page: string;
  outline: boolean;
  flat: boolean;
  action?: () => void;
}

export interface Launchable {
  launchId?: string;
  packageId?: string;
}

export interface AuthSuccessData {
  userInfo: Record<string, any>;
  accessToken?: string; // Only if needed client-side
  expiresIn?: number;
}

export interface UserInfo {
  user_id: string;
  email: string;
  given_name: string;
  family_name: string;
}

export interface WebSocketMessage<T = any> {
  type: string;
  data: T;
  timestamp: number;
  clientId?: string;
  id?: string; // For message correlation
}

// --- Settings types ---------------------------------------------------

export interface ManifestRemote {
  name: string;
  url: string;
}

/** One installation row as presented to Settings. */
export interface InstallationSetting {
  path: string;
  missing: boolean;
  /** Null means Core could not read or decode this installation's local state. */
  packageCount: number | null;
  active: boolean;
}

export interface InstallationCatalogResponse {
  active: string;
  locationConfirmed?: boolean;
  installations: {
    path: string;
    missing: boolean;
    packageCount?: number;
  }[];
}

export interface InstallationAPIError {
  code: string;
  message: string;
  targetSltDir?: string;
  running?: RunningPackage[];
  committed?: boolean;
}

export interface ActiveInstallationChange {
  active: string;
  paths: string[];
  generation: number;
  instance: string;
}

export interface InstallationAPIResponse {
  status: boolean;
  data: InstallationCatalogResponse | null;
  error: InstallationAPIError | null;
}

export interface RunningPackage {
  id: string;
  version: string;
  path: string;
  processes: ProcessInfo[];
}

// ----------------------------------------------------------------------

export const MessageTypes = {
  // Installation progress events
  INSTALL_PROGRESS: 'install_progress',

  // Authentication events
  AUTH_SUCCESS: 'auth_success',
  AUTH_ERROR: 'auth_error',

  // Remotes (update sites) changed
  REMOTES_UPDATED: 'remotes_updated',
  ACTIVE_INSTALLATION_CHANGED: 'active_installation_changed',
} as const;
