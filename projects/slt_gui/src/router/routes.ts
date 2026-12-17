/*******************************************************************************
 * @file
 * @brief Map installer URLs to wizard steps, package views, and settings panels.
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

import { RouteRecordRaw } from 'vue-router';

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('layouts/MainLayout.vue'),
    children: [
      {
        path: '',
        name: 'fork',
        meta: { title: 'Select Option' },
        component: () => import('pages/ForkPage.vue'),
      },
      {
        path: 'settings',
        name: 'settings',
        redirect: { name: 'settings-installations' },
        meta: {
          title: 'Settings',
        },
        component: () => import('pages/SettingsPage.vue'),
        children: [
          {
            path: 'logs',
            name: 'settings-logs',
            component: () => import('src/pages/settings/ExportLogsPage.vue'),
          },
          {
            path: 'installations',
            name: 'settings-installations',
            component: () => import('src/pages/settings/InstallationsPage.vue'),
          },
        ],
      },
      {
        path: 'packagemanager',
        name: 'packagemanager',
        meta: {
          step: 1,
          title: 'Package Manager',
          leftBtn: {
            visible: true,
            enabled: true,
            label: 'Back',
            page: 'fork',
            outline: true,
          },
        },
        component: () => import('src/pages/PackageManagerPage.vue'),
        children: [
          {
            path: '',
            name: 'update',
            component: () => import('src/pages/packagemanager/UpdatePage.vue'),
          },
          {
            path: ':pkgtype/package/:pkgid',
            name: 'package',
            component: () => import('src/pages/packagemanager/PackagePage.vue'),
          },
          {
            path: ':pkgtype/sisdkpackage/:pkgid',
            name: 'sisdkpackage',
            component: () => import('src/pages/packagemanager/SiSDKPage.vue'),
          },
        ],
      },
      {
        path: 'wizard',
        component: () => import('pages/WizardPage.vue'),
        children: [
          {
            path: '',
            name: 'home',
            meta: {
              step: 1,
              title: 'Select Installation Track',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'fork',
                outline: true,
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () => import('src/components/headers/ReviewHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
            },
          },
          {
            path: 'advancedreview',
            name: 'advancedReview',
            meta: {
              step: 2,
              title: 'Advanced Installation',
              flow: 'advanced',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'home',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () => import('src/components/headers/AdvancedHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/AdvancedInstallationPage.vue'),
            },
          },
          {
            path: 'technologyinstall',
            name: 'technologyInstall',

            meta: {
              step: 2,
              title: 'Select Technology Type',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'home',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Next',
                page: 'technologyReview',
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () => import('src/components/headers/ReviewHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () => import('src/pages/wizard/TechnologyPage.vue'),
            },
          },
          {
            path: 'technologyreview',
            name: 'technologyReview',
            meta: {
              step: 2,
              title: 'Review Installation: Technology',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'technologyInstall',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: true,
                enabled: true,
                label: 'Customize Install',
                page: 'technologyAdvanced',
              },
            },
            components: {
              header: () => import('src/components/headers/ReviewHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/ReviewInstallationPage.vue'),
            },
          },
          {
            path: 'technologyadvanced',
            name: 'technologyAdvanced',
            meta: {
              step: 2,
              title: 'Review Installation: Advanced',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'technologyReview',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () =>
                import('src/components/headers/CustomizeHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/AdvancedInstallationPage.vue'),
            },
          },
          {
            path: 'fullreview',
            name: 'fullReview',
            meta: {
              step: 2,
              title: 'Review Installation : Full',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'home',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: true,
                enabled: true,
                label: 'Customize Install',
                page: 'fullAdvanced',
              },
            },
            components: {
              header: () => import('src/components/headers/ReviewHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/ReviewInstallationPage.vue'),
            },
          },
          {
            path: 'fulladvanced',
            name: 'fullAdvanced',
            meta: {
              step: 2,
              title: 'Review Installation : Advanced',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'fullReview',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () =>
                import('src/components/headers/CustomizeHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/AdvancedInstallationPage.vue'),
            },
          },
          {
            path: 'demoreview',
            name: 'demoReview',
            meta: {
              step: 2,
              title: 'Review Installation : Demo Only',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'home',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: true,
                enabled: true,
                label: 'Customize Install',
                page: 'demoAdvanced',
              },
            },
            components: {
              header: () => import('src/components/headers/ReviewHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/ReviewInstallationPage.vue'),
            },
          },
          {
            path: 'demoadvanced',
            name: 'demoAdvanced',
            meta: {
              step: 2,
              title: 'Review Installation : Advanced',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: true,
                enabled: true,
                label: 'Back',
                page: 'demoReview',
                outline: true,
              },
              rightRightBtn: {
                visible: true,
                enabled: true,
                label: 'Install',
                page: 'distraction',
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () =>
                import('src/components/headers/CustomizeHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page2: () =>
                import('src/pages/wizard/AdvancedInstallationPage.vue'),
            },
          },
          {
            path: 'distraction',
            name: 'distraction',
            meta: {
              step: 3,
              title: 'Resources',
              hideTimeline: true,
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Cancel',
                page: 'cancel',
                flat: true,
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () =>
                import('src/components/headers/InstallingHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page3: () => import('src/pages/wizard/DistractionPage.vue'),
            },
          },
          {
            path: 'summary',
            name: 'summary',
            meta: {
              step: 3,
              title: 'Installation Summary',
              leftBtn: {
                visible: true,
                enabled: true,
                label: 'Home',
                page: 'fork',
                flat: true,
              },
              rightLeftBtn: {
                visible: false,
                enabled: true,
                label: 'Close',
                page: 'fork',
                outline: true,
              },
              rightRightBtn: {
                visible: false,
                enabled: true,
                label: 'Close',
                page: 'fork',
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () => import('src/components/headers/SummaryHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page3: () => import('src/pages/wizard/SummaryPage.vue'),
            },
          },
          {
            path: 'cancel',
            name: 'cancel',
            meta: {
              step: 3,
              title: 'Cancelling Installation',
              hideTimeline: true,
              leftBtn: {
                visible: true,
                enabled: false,
                label: 'Cancel',
                page: 'cancel',
                flat: true,
              },
              reviewButton: {
                visible: false,
                enabled: false,
              },
            },
            components: {
              header: () =>
                import('src/components/headers/InstallingHeader.vue'),
              page1: () => import('src/pages/wizard/LandingPage.vue'),
              page3: () => import('src/pages/wizard/CancelPage.vue'),
            },
          },
        ],
      },
    ],
  },

  // Always leave this as last one,
  // but you can also remove it
  {
    path: '/:catchAll(.*)*',
    component: () => import('pages/ErrorNotFound.vue'),
  },
];

export default routes;
