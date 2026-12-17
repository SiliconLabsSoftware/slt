/*******************************************************************************
 * @file
 * @brief Check package store initialization, technology selections, and operation progress.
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

import { Loading, Notify, Dialog } from 'quasar';
import { setActivePinia, createPinia } from 'pinia';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import { usePackageStore } from 'src/stores/package';
import { getRouter } from 'src/router';
import { api } from 'boot/axios';
import { WebSocketWrapper } from '@silabstools/quasar-ui-studio-library';
import { Technology, Pkg, MessageTypes } from 'src/models/models';
import { AxiosHeaders } from 'axios';
import { WebSocketManager } from 'src/services';

vi.mock('src/router', () => ({ getRouter: vi.fn() }));

installQuasarPlugin({ plugins: { Loading, Notify, Dialog } });

describe('Packagestore', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  it('test packagestore default values', async () => {
    const packageStore = usePackageStore();

    expect(packageStore.fullInstallPkgs).toStrictEqual([]);
    expect(packageStore.advancedInstallPkgs).toStrictEqual([]);
    expect(packageStore.technologyInstallPkgsMap).toStrictEqual({});
    expect(packageStore.progress).toStrictEqual({});
  });
  it('test packagestore getter technologyInstallPkgs', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.technologyInstallPkgs).toStrictEqual([]);
    packageStore.technologyInstallPkgsMap = {
      id: {
        id: '7-zip',
        compositeId: '7-zip-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      },
      id2: {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10.3-2021.10',
        subPackage: false,
        version: '10.3-2021.10',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    };

    expect(packageStore.technologyInstallPkgs).toStrictEqual([
      {
        id: '7-zip',
        compositeId: '7-zip-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      },

      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10.3-2021.10',
        subPackage: false,
        version: '10.3-2021.10',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    ]);
  });
  it('test packagestore getter getProgress', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.getProgress('')).toStrictEqual({
      status: '',
      label: '',
      operationId: '',
      subLabel: '',
      progress: 0,
      result: [],
      error: '',
      errorSummary: '',
      errorDetails: [],
      timeEnded: 0,
      timeStarted: 0
    });

    const progress = {
      status: 'status',
      label: 'label',
      subLabel: 'sublabel',
      error: '',
      progress: 40,
      operationId: packageStore.wizardOperationId,
      timeStarted: 1744231667,
      result: [
        {
          id: '7-zip',
          compositeId: '7-zip-22.01',
          subPackage: false,
          version: '22.01',
          label: '',
          description: '',
          selected: false,
          icon: '',
          packageType: 'software',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        },
        {
          id: 'gcc-arm-none-eabi',
          compositeId: 'gcc-arm-none-eabi-10.3-2021.10',
          subPackage: false,
          version: '10.3-2021.10',
          label: '',
          description: '',
          selected: false,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        }
      ]
    };

    packageStore.progress[packageStore.wizardOperationId] = progress;

    expect(
      packageStore.getProgress(packageStore.wizardOperationId)
    ).toStrictEqual(progress);
  });
  it('test packagestore getter currentPkgs', async () => {
    const packageStore = usePackageStore();
    const full = [
      {
        id: 'full',
        compositeId: 'full-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    ];
    packageStore.fullInstallPkgs = full;
    const demo = [
      {
        id: 'demo',
        compositeId: 'demo-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    ];
    packageStore.demoInstallPkgs = demo;
    const advanced = [
      {
        id: 'advanced',
        compositeId: 'advanced-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    ];
    packageStore.advancedInstallPkgs = advanced;
    const technology = {
      id: {
        id: 'technology',
        compositeId: 'technology-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    };
    packageStore.technologyInstallPkgsMap = technology;
    expect(packageStore.currentPkgs).toStrictEqual([]);
    packageStore.flow = 'full';
    expect(packageStore.currentPkgs).toStrictEqual(full);
    packageStore.flow = 'demo';
    expect(packageStore.currentPkgs).toStrictEqual(demo);
    packageStore.flow = 'advanced';
    expect(packageStore.currentPkgs).toStrictEqual(advanced);
    packageStore.flow = 'technology';
    expect(packageStore.currentPkgs).toStrictEqual([technology.id]);
  });
  it('test packagestore getter resultCategorised', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.resultCategorised('')).toStrictEqual({});
    packageStore.progress[packageStore.wizardOperationId] = {
      status: 'status',
      label: 'label',
      subLabel: 'sublabel',
      error: '',
      progress: 40,
      operationId: packageStore.wizardOperationId,
      timeStarted: 1744231667,
      result: [
        {
          id: '7-zip',
          compositeId: '7-zip-22_01',
          subPackage: false,
          version: '22.01',
          label: '',
          description: '',
          selected: false,
          icon: '',
          packageType: 'software',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        },
        {
          id: 'gcc-arm-none-eabi',
          compositeId: 'gcc-arm-none-eabi-10_3-2021_10',
          subPackage: false,
          version: '10.3-2021.10',
          label: '',
          description: '',
          selected: false,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        }
      ]
    };

    expect(
      packageStore.resultCategorised(packageStore.wizardOperationId)
    ).toStrictEqual({
      software: [
        {
          id: '7-zip',
          compositeId: '7-zip-22_01',
          subPackage: false,
          version: '22.01',
          label: '7-zip',
          description: '',
          selected: false,
          icon: '',
          packageType: 'software',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        }
      ],
      tools: [
        {
          id: 'gcc-arm-none-eabi',
          compositeId: 'gcc-arm-none-eabi-10_3-2021_10',
          subPackage: false,
          version: '10.3-2021.10',
          label: 'gcc-arm-none-eabi',
          description: '',
          selected: false,
          icon: '',
          packageType: 'tools',
          installerType: 'conan',
          installations: undefined,
          dependencies: undefined,
          installed: false
        }
      ]
    });
  });

  it('test packagestore getter isSiSDKBlocked', async () => {
    const packageStore = usePackageStore();
    packageStore.siSDKs = [
      {
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1',
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        hasUpdate: false,
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            id: 'wiseconnect',
            version: '3.4.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1'
            },
            installerType: 'conan',
            installed: true,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            subPackage: false,
            userAdded: false
          }
        ]
      }
    ];
    expect(packageStore.isSiSDKBlocked).toBe(false);
    packageStore.blockedPkgs['wiseconnect'] = 'operationId';
    expect(packageStore.isSiSDKBlocked).toBe(true);
  });
  it('test packagestore getter locatePkgsCategorised', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.locatePkgsCategorised).toStrictEqual({ sdk: {} });

    packageStore.updatePkgs = {
      'updateable-22_01': {
        original: {
          id: 'updateable',
          compositeId: 'updateable-22_01',
          version: '22.01',
          label: '',
          description: '',
          icon: '',
          selected: false,
          subPackage: false,
          packageType: 'tools',
          installerType: 'conan',
          installations: [],
          dependencies: [],
          installed: false
        },
        updated: {
          id: 'updateable',
          compositeId: 'updateable-22_04',
          version: '22.04',
          label: '',
          description: '',
          icon: '',
          selected: false,
          subPackage: false,
          packageType: 'tools',
          installerType: 'conan',
          installations: [],
          dependencies: [],
          installed: false
        }
      }
    };

    packageStore.locatePkgs = [
      {
        id: 'updateable',
        compositeId: 'updateable-22_01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      },
      {
        id: 'gcc-arm-none-eabi',
        compositeId: 'gcc-arm-none-eabi-10_3-2021_10',
        subPackage: false,
        version: '10.3-2021.10',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false
      }
    ];

    expect(packageStore.locatePkgsCategorised).toStrictEqual({
      sdk: {},
      software: {
        updateable: {
          hasUpdate: true,
          label: 'updateable',
          pkgs: [
            {
              compositeId: 'updateable-22_01',
              dependencies: undefined,
              description: '',
              icon: '',
              id: 'updateable',
              installations: undefined,
              installed: false,
              installerType: 'conan',
              label: '',
              packageType: 'software',
              selected: false,
              subPackage: false,
              update: {
                compositeId: 'updateable-22_04',
                dependencies: [],
                description: '',
                icon: '',
                id: 'updateable',
                installations: [],
                installed: false,
                installerType: 'conan',
                label: '',
                packageType: 'tools',
                selected: false,
                subPackage: false,
                version: '22.04'
              },
              version: '22.01'
            }
          ],
          type: 'package'
        }
      },
      tools: {
        'gcc-arm-none-eabi': {
          hasUpdate: false,
          label: 'gcc-arm-none-eabi',
          pkgs: [
            {
              compositeId: 'gcc-arm-none-eabi-10_3-2021_10',
              dependencies: undefined,
              description: '',
              icon: '',
              id: 'gcc-arm-none-eabi',
              installations: undefined,
              installed: false,
              installerType: 'conan',
              label: '',
              packageType: 'tools',
              selected: false,
              subPackage: false,
              update: undefined,
              version: '10.3-2021.10'
            }
          ],
          type: 'package'
        }
      }
    });
  });
  it('test packagestore getter locateSiSDKsMerged', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.locateSiSDKsMerged).toStrictEqual([]);

    packageStore.updatePkgs = {
      'wiseconnect-3_4_1': {
        original: {
          id: 'wiseconnect',
          compositeId: 'wiseconnect-3_4_1',
          version: '3.4.1',
          label: '',
          description: '',
          icon: '',
          selected: false,
          subPackage: false,
          packageType: 'tools',
          installerType: 'conan',
          installations: [],
          dependencies: [],
          installed: false
        },
        updated: {
          id: 'wiseconnect',
          compositeId: 'wiseconnect-3_4_2',
          version: '3.4.2',
          label: '',
          description: '',
          icon: '',
          selected: false,
          subPackage: false,
          packageType: 'tools',
          installerType: 'conan',
          installations: [],
          dependencies: [],
          installed: false
        }
      }
    };

    packageStore.locateSiSDKs = [
      {
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1',
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        hasUpdate: false,
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            id: 'wiseconnect',
            version: '3.4.1',
            label: '',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1'
            },
            installerType: 'conan',
            installed: true,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            subPackage: false,
            userAdded: false
          }
        ]
      }
    ];
    expect(packageStore.locateSiSDKsMerged).toStrictEqual([
      {
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            description: '',
            icon: '',
            id: 'wiseconnect',
            installed: true,
            installerType: 'conan',
            label: '',
            packageType: 'sdk',
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            sltPropertyMap: {
              sdkLtsTag: '2024.12.1'
            },
            subPackage: false,
            update: {
              compositeId: 'wiseconnect-3_4_2',
              dependencies: [],
              description: '',
              icon: '',
              id: 'wiseconnect',
              installations: [],
              installed: false,
              installerType: 'conan',
              label: '',
              packageType: 'tools',
              selected: false,
              subPackage: false,
              version: '3.4.2'
            },
            userAdded: false,
            version: '3.4.1'
          }
        ],
        hasUpdate: true,
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1'
      }
    ]);
  });
  it('test packagestore removeProgress', async () => {
    const packageStore = usePackageStore();
    const progress = {
      status: 'status',
      label: 'label',
      subLabel: 'sublabel',
      error: '',
      progress: 40,
      operationId: packageStore.wizardOperationId,
      timeStarted: 1744231667,
      result: []
    };

    packageStore.progress[packageStore.wizardOperationId] = progress;
    expect(Object.values(packageStore.progress)).toStrictEqual([progress]);
    packageStore.removeProgress(packageStore.wizardOperationId);
    expect(Object.values(packageStore.progress)).toStrictEqual([]);
  });
  it('test packagestore resetWizard', async () => {
    const packageStore = usePackageStore();
    const pkgs = [
      {
        id: '8-zip',
        compositeId: '8-zip-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        technologies: ['id']
      }
    ];
    packageStore.technologies = [
      {
        id: 'id2',
        required: false,
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 0,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: false
      }
    ];
    packageStore.fullInstallPkgs = pkgs;
    packageStore.demoInstallPkgs = pkgs;
    packageStore.advancedInstallPkgs = pkgs;
    packageStore.licenseAccepted = true;
    packageStore.resetWizard();
    expect(packageStore.fullInstallPkgs).toStrictEqual([]);
    expect(packageStore.demoInstallPkgs).toStrictEqual([]);
    expect(packageStore.advancedInstallPkgs).toStrictEqual([]);
    expect(packageStore.licenseAccepted).toBe(false);
    expect(packageStore.technologies.length).toBe(0);
  });
  it('test updateTechnologyCountByPkg', async () => {
    const packageStore = usePackageStore();
    packageStore.technologies = [
      {
        id: 'id',
        required: false,
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 0,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: false
      },
      {
        id: 'id2',
        required: false,
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 2,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: true
      }
    ];

    const pkg = {
      id: '7-zip',
      compositeId: '7-zip-22.01',
      subPackage: false,
      version: '22.01',
      label: '',
      description: '',
      selected: false,
      icon: '',
      packageType: 'software',
      installerType: 'conan',
      installations: undefined,
      dependencies: undefined,
      index: 0,
      installed: false,
      technologies: ['id', 'id2']
    };
    expect(packageStore.technologies[0].currentCount).toBe(0);
    await packageStore.updateTechnologyCountByPkg(pkg, true);
    expect(packageStore.technologies[0].currentCount).toBe(1);
    await packageStore.updateTechnologyCountByPkg(pkg, false);
    expect(packageStore.technologies[0].currentCount).toBe(0);
  });

  it('test updateTechnologyCountByPkgByTechnology', async () => {
    const packageStore = usePackageStore();
    packageStore.technologies = [
      {
        id: 'id',
        required: false,
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 0,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: false
      },
      {
        id: 'id2',
        required: false,
        recipeFile: 'path',
        totalCount: 2,
        currentCount: 0,
        label: 'label',
        description: 'description',
        icon: 'icon',
        iconColor: 'iconColor',
        selected: false
      }
    ];

    packageStore.technologyInstallPkgsMap = {
      '7-zip': {
        id: '7-zip',
        compositeId: '7-zip-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        technologies: ['id', 'id2']
      },
      '8-zip': {
        id: '8-zip',
        compositeId: '8-zip-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        technologies: ['id']
      },
      '9-zip': {
        id: '8-zip',
        compositeId: '8-zip-22.01',
        subPackage: false,
        version: '22.01',
        label: '',
        description: '',
        selected: false,
        icon: '',
        packageType: 'software',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        technologies: ['id2']
      }
    };
    expect(packageStore.technologies[0].currentCount).toBe(0);
    expect(packageStore.technologies[1].currentCount).toBe(0);
    expect(packageStore.technologyInstallPkgsMap['7-zip'].selected).toBe(false);
    expect(packageStore.technologyInstallPkgsMap['8-zip'].selected).toBe(false);
    expect(packageStore.technologyInstallPkgsMap['9-zip'].selected).toBe(false);
    await packageStore.updateTechnologyCountByPkgByTechnology('id', true);
    expect(packageStore.technologies[0].currentCount).toBe(2);
    expect(packageStore.technologies[1].currentCount).toBe(1);
    expect(packageStore.technologyInstallPkgsMap['7-zip'].selected).toBe(true);
    expect(packageStore.technologyInstallPkgsMap['8-zip'].selected).toBe(true);
    expect(packageStore.technologyInstallPkgsMap['9-zip'].selected).toBe(false);
    await packageStore.updateTechnologyCountByPkgByTechnology('id2', true);
    expect(packageStore.technologies[0].currentCount).toBe(2);
    expect(packageStore.technologies[1].currentCount).toBe(2);
    expect(packageStore.technologyInstallPkgsMap['7-zip'].selected).toBe(true);
    expect(packageStore.technologyInstallPkgsMap['8-zip'].selected).toBe(true);
    expect(packageStore.technologyInstallPkgsMap['9-zip'].selected).toBe(true);
    await packageStore.updateTechnologyCountByPkgByTechnology('id', false);
    expect(packageStore.technologies[0].currentCount).toBe(1);
    expect(packageStore.technologies[1].currentCount).toBe(2);
    expect(packageStore.technologyInstallPkgsMap['7-zip'].selected).toBe(true);
    expect(packageStore.technologyInstallPkgsMap['8-zip'].selected).toBe(false);
    expect(packageStore.technologyInstallPkgsMap['9-zip'].selected).toBe(true);
    await packageStore.updateTechnologyCountByPkgByTechnology('id2', false);
    expect(packageStore.technologies[0].currentCount).toBe(0);
    expect(packageStore.technologies[1].currentCount).toBe(0);
    expect(packageStore.technologyInstallPkgsMap['7-zip'].selected).toBe(false);
    expect(packageStore.technologyInstallPkgsMap['8-zip'].selected).toBe(false);
    expect(packageStore.technologyInstallPkgsMap['9-zip'].selected).toBe(false);
  });

  it('test packagestore getList', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: 'simplicity-commander',
              version: '1.16.3',
              packageType: 'tools',
              installerType: 'conan',
              installations: null,
              dependencies: null,
              launchItems: [
                {
                  launchId: 'commander-ui',
                  packageId: 'simplicity-commander',
                  packageVersion: '1.16.3',
                  packagePath: '/commander',
                },
              ],
              installed: false,
              restrictedType: ''
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.advancedInstallPkgs).toStrictEqual([]);
    expect(packageStore.loadingFlow).toBe(false);
    const listPromise = packageStore.getList();
    expect(packageStore.loadingFlow).toBe(true);
    await listPromise;
    expect(packageStore.loadingFlow).toBe(false);
    expect(api.get).toHaveBeenLastCalledWith('/api/list');
    expect(packageStore.advancedInstallPkgs).toStrictEqual([
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1_16_3',
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        label: 'simplicity-commander',
        installations: null,
        dependencies: null,
        launchItems: [
          {
            launchId: 'commander-ui',
            packageId: 'simplicity-commander',
            packageVersion: '1.16.3',
            packagePath: '/commander',
          },
        ],
        installed: false,
        restrictedType: ''
      }
    ]);
  });

  it('test packagestore getListSiSDK', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: '2024.12.1',
              label: 'Simplicity SDK 2024.12.1',
              description: 'Silicon Labs Simplicity SDK 2024.12.1',
              extensions: [
                {
                  id: 'wiseconnect',
                  version: '3.4.1',
                  label: '',
                  description: '',
                  icon: '',
                  packageType: 'sdk',
                  sltPropertyMap: {
                    compatibleVersion: '3.4.1',
                    packageType: 'sdk',
                    sdkLtsTag: '2024.12.1',
                    subPackage: 'False'
                  },
                  installerType: 'conan',
                  installations: null,
                  installed: true,
                  dependencies: null,
                  path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
                  subPackage: false,
                  userAdded: false
                }
              ]
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.siSDKs).toStrictEqual([]);
    await packageStore.getListSiSDK();
    expect(api.get).toHaveBeenLastCalledWith('/api/listsisdk');
    expect(packageStore.siSDKs).toStrictEqual([
      {
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1',
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        extensions: [
          {
            compositeId: 'wiseconnect-3_4_1',
            id: 'wiseconnect',
            version: '3.4.1',
            label: 'wiseconnect',
            description: '',
            icon: '',
            packageType: 'sdk',
            sltPropertyMap: {
              compatibleVersion: '3.4.1',
              packageType: 'sdk',
              sdkLtsTag: '2024.12.1',
              subPackage: 'False'
            },
            installerType: 'conan',
            installations: null,
            installed: true,
            dependencies: null,
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            subPackage: false,
            userAdded: false
          }
        ]
      }
    ]);

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: null
        }
      })
    );
    await packageStore.getListSiSDK();
    expect(packageStore.siSDKs).toStrictEqual([]);
  });

  it('test packagestore getFullInstall', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: 'simplicity-commander',
              version: '1.16.3',
              packageType: 'tools',
              installerType: 'conan',
              installations: null,
              dependencies: null,
              installed: false
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.fullInstallPkgs).toStrictEqual([]);
    const fullPromise = packageStore.getFullInstall();
    expect(packageStore.loadingFlow).toBe(true);
    await fullPromise;
    expect(packageStore.loadingFlow).toBe(false);
    expect(api.get).toHaveBeenLastCalledWith('/api/listrecipe', {
      params: { recipeFile: 'full-install.toml' }
    });
    expect(packageStore.fullInstallPkgs).toStrictEqual([
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1_16_3',
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        label: 'simplicity-commander',
        installations: null,
        dependencies: null,
        installed: false
      }
    ]);
  });
  it('test packagestore getDemoInstall', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: 'simplicity-commander',
              version: '1.16.3',
              packageType: 'tools',
              installerType: 'conan',
              installations: null,
              dependencies: null,
              installed: false
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.demoInstallPkgs).toStrictEqual([]);
    const demoPromise = packageStore.getDemoInstall();
    expect(packageStore.loadingFlow).toBe(true);
    await demoPromise;
    expect(packageStore.loadingFlow).toBe(false);
    expect(api.get).toHaveBeenLastCalledWith('/api/listrecipe', {
      params: { recipeFile: 'demo-install.toml' }
    });
    expect(packageStore.demoInstallPkgs).toStrictEqual([
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1_16_3',
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        label: 'simplicity-commander',
        installations: null,
        dependencies: null,
        installed: false
      }
    ]);
  });
  it('test packagestore getTechnologies', async () => {
    const packageStore = usePackageStore();
    const technologiesInput: Technology[] = [
      {
        id: 'bluetooth',
        required: false,
        recipeFile: 'bluetooth.toml',
        label: 'some label',
        description: 'some description',
        icon: 'some icon',
        iconColor: 'some icon color',
        totalCount: 2,
        currentCount: 0,
        selected: false
      },
      {
        id: 'thread',
        required: false,
        recipeFile: 'thread.toml',
        label: 'some label',
        description: 'some description',
        icon: 'some icon',
        iconColor: 'some icon color',
        totalCount: 2,
        currentCount: 0,
        selected: false
      }
    ];
    const blePkgs = [
      {
        id: 'ble-pkg',
        version: '1.16.3',
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false
      },
      {
        id: 'multi-pkg',
        version: '1.16.3',
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false
      }
    ];
    const threadPkgs = [
      {
        id: 'thread-pkg',
        version: '1.16.3',
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false
      },
      {
        id: 'multi-pkg',
        version: '1.16.3',
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false
      }
    ];

    api.get = vi
      .fn()
      .mockReturnValueOnce(
        Promise.resolve({
          data: {
            data: technologiesInput
          }
        })
      )
      .mockReturnValueOnce(
        Promise.resolve({
          data: {
            data: blePkgs
          }
        })
      )
      .mockReturnValueOnce(
        Promise.resolve({
          data: {
            data: threadPkgs
          }
        })
      );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.technologies).toStrictEqual([]);

    const promises: Promise<any>[] = [];
    await packageStore.getTechnologies().then(() => {
      for (const technology of packageStore.technologies) {
        promises.push(packageStore.getTechnology(technology));
      }
    });
    await Promise.all(promises);

    expect(api.get).toHaveBeenNthCalledWith(1, '/api/technologies');
    expect(api.get).toHaveBeenNthCalledWith(2, '/api/listrecipe', {
      params: { recipeFile: 'bluetooth.toml' }
    });
    expect(api.get).toHaveBeenLastCalledWith('/api/listrecipe', {
      params: { recipeFile: 'thread.toml' }
    });
    expect(packageStore.technologies).toStrictEqual(technologiesInput);
    expect(
      packageStore.technologyInstallPkgsMap['thread-pkg1.16.3'].technologies
    ).toStrictEqual(['thread']);
    expect(
      packageStore.technologyInstallPkgsMap['multi-pkg1.16.3'].technologies
    ).toStrictEqual(['bluetooth', 'thread']);
    expect(
      packageStore.technologyInstallPkgsMap['ble-pkg1.16.3'].technologies
    ).toStrictEqual(['bluetooth']);
  });
  it('test packagestore getLocate', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: 'simplicity-commander',
              version: '1.16.3',
              packageType: 'tools',
              installerType: 'conan',
              installations: null,
              dependencies: null,
              installed: false
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.locatePkgs).toStrictEqual([]);
    await packageStore.getLocate();
    expect(api.get).toHaveBeenLastCalledWith('/api/locate');
    expect(packageStore.locatePkgs).toStrictEqual([
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1_16_3',
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        label: 'simplicity-commander',
        installations: null,
        dependencies: null,
        installed: false
      }
    ]);
  });
  it('test packagestore getLaunchItems populates launchItemsList', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              launchId: 'simplicity-studio',
              packageId: 'v6-base',
              packageVersion: '6.1.5-244',
              packagePath: '/v6-base',
              label: 'Simplicity Studio 6',
            },
          ],
        },
      })
    );

    await packageStore.getLaunchItems();
    expect(api.get).toHaveBeenLastCalledWith('/api/launch-items');
    expect(packageStore.launchItemsList).toHaveLength(1);
    expect(packageStore.launchItemsList[0].launchId).toBe('simplicity-studio');
  });

  it('test packagestore getLaunchItems merges into locatePkgs by direct id', async () => {
    const packageStore = usePackageStore();

    packageStore.locatePkgs = [
      {
        id: 'commander',
        compositeId: 'commander-1_23_1',
        version: '1.23.1',
        packageType: 'apack',
        installerType: 'archive',
        label: 'Commander',
        selected: false,
        installed: true,
        subPackage: false,
        hidden: false,
        description: '',
        icon: '',
      },
    ];

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              launchId: 'simplicity_commander',
              packageId: 'commander',
              packageVersion: '1.23.1',
              packagePath: '/commander',
              label: 'Commander',
            },
          ],
        },
      })
    );

    await packageStore.getLaunchItems();
    expect(packageStore.locatePkgs[0].launchItems).toHaveLength(1);
    expect(packageStore.locatePkgs[0].launchItems![0].launchId).toBe('simplicity_commander');
  });

  it('test packagestore getLaunchItems merges via subpackages', async () => {
    const packageStore = usePackageStore();

    packageStore.locatePkgs = [
      {
        id: 'v6',
        compositeId: 'v6-6_1_5-244',
        version: '6.1.5-244',
        packageType: 'tools',
        installerType: 'archive',
        label: 'Simplicity Studio Package',
        selected: false,
        installed: true,
        subPackage: false,
        hidden: false,
        description: '',
        icon: '',
        subpackages: [{ id: 'v6-base', version: '6.1.5-244' }],
      },
    ];

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              launchId: 'simplicity-studio',
              packageId: 'v6-base',
              packageVersion: '6.1.5-244',
              packagePath: '/v6-base',
              label: 'Simplicity Studio 6',
            },
          ],
        },
      })
    );

    await packageStore.getLaunchItems();
    expect(packageStore.locatePkgs[0].launchItems).toHaveLength(1);
    expect(packageStore.locatePkgs[0].launchItems![0].launchId).toBe('simplicity-studio');
  });

  it('test packagestore getLaunchItems leaves unmatched pkgs without launchItems', async () => {
    const packageStore = usePackageStore();

    packageStore.locatePkgs = [
      {
        id: 'cmake',
        compositeId: 'cmake-3_30_2',
        version: '3.30.2',
        packageType: 'apack',
        installerType: 'archive',
        label: 'cmake',
        selected: false,
        installed: true,
        subPackage: false,
        hidden: false,
        description: '',
        icon: '',
      },
    ];

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              launchId: 'simplicity_commander',
              packageId: 'commander',
              packageVersion: '1.23.1',
              packagePath: '/commander',
            },
          ],
        },
      })
    );

    await packageStore.getLaunchItems();
    expect(packageStore.locatePkgs[0].launchItems).toBeUndefined();
  });

  it('test packagestore getLocateSiSDK', async () => {
    const packageStore = usePackageStore();

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: '2024.12.1',
              label: 'Simplicity SDK 2024.12.1',
              description: 'Silicon Labs Simplicity SDK 2024.12.1',
              extensions: [
                {
                  id: 'wiseconnect',
                  version: '3.4.1',
                  label: '',
                  description: '',
                  icon: '',
                  packageType: 'sdk',
                  sltPropertyMap: {
                    compatibleVersion: '3.4.1',
                    packageType: 'sdk',
                    sdkLtsTag: '2024.12.1',
                    subPackage: 'False'
                  },
                  installerType: 'conan',
                  installations: null,
                  installed: true,
                  dependencies: null,
                  path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
                  subPackage: false,
                  userAdded: false
                },
                {
                  id: 'aiml',
                  version: '2.0.0',
                  label: '',
                  description: '',
                  icon: '',
                  packageType: 'sdk',
                  sltPropertyMap: {
                    compatibleVersion: '2.0.0',
                    packageType: 'sdk',
                    sdkLtsTag: '2024.12.1',
                    subPackage: 'False'
                  },
                  installerType: 'conan',
                  installations: null,
                  installed: true,
                  dependencies: null,
                  path: '/Users/habugge/.silabs/slt/installs/conan/p/aiml8cd956e54dc55/p',
                  subPackage: false,
                  userAdded: false
                }
              ]
            },
            {
              id: '2024.12.2',
              label: 'Simplicity SDK 2024.12.2',
              description: 'Silicon Labs Simplicity SDK 2024.12.2',
              extensions: [
                {
                  id: 'aiml',
                  version: '3.0.0',
                  label: '',
                  description: '',
                  icon: '',
                  packageType: 'sdk',
                  sltPropertyMap: {
                    compatibleVersion: '2.0.0',
                    packageType: 'sdk',
                    sdkLtsTag: '2024.12.1',
                    subPackage: 'False'
                  },
                  installerType: 'conan',
                  installations: null,
                  installed: true,
                  dependencies: null,
                  path: '/Users/habugge/.silabs/slt/installs/conan/p/aiml8cd956e54dc55/p',
                  subPackage: false,
                  userAdded: false
                }
              ]
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.locatePkgs).toStrictEqual([]);
    await packageStore.getLocateSiSDK();
    expect(api.get).toHaveBeenLastCalledWith('/api/locatesisdk');
    expect(packageStore.locateSiSDKs).toStrictEqual([
      {
        description: 'Silicon Labs Simplicity SDK 2024.12.2',
        extensions: [
          {
            compositeId: 'aiml-3_0_0',
            dependencies: null,
            description: '',
            icon: '',
            id: 'aiml',
            installations: null,
            installed: true,
            installerType: 'conan',
            label: 'aiml',
            packageType: 'sdk',
            path: '/Users/habugge/.silabs/slt/installs/conan/p/aiml8cd956e54dc55/p',
            selected: false,
            sltPropertyMap: {
              compatibleVersion: '2.0.0',
              packageType: 'sdk',
              sdkLtsTag: '2024.12.1',
              subPackage: 'False'
            },
            subPackage: false,
            userAdded: false,
            version: '3.0.0'
          }
        ],
        id: '2024.12.2',
        label: 'Simplicity SDK 2024.12.2'
      },
      {
        description: 'Silicon Labs Simplicity SDK 2024.12.1',
        extensions: [
          {
            compositeId: 'aiml-2_0_0',
            dependencies: null,
            description: '',
            icon: '',
            id: 'aiml',
            installations: null,
            installed: true,
            installerType: 'conan',
            label: 'aiml',
            packageType: 'sdk',
            path: '/Users/habugge/.silabs/slt/installs/conan/p/aiml8cd956e54dc55/p',
            selected: false,
            sltPropertyMap: {
              compatibleVersion: '2.0.0',
              packageType: 'sdk',
              sdkLtsTag: '2024.12.1',
              subPackage: 'False'
            },
            subPackage: false,
            userAdded: false,
            version: '2.0.0'
          },
          {
            compositeId: 'wiseconnect-3_4_1',
            dependencies: null,
            description: '',
            icon: '',
            id: 'wiseconnect',
            installations: null,
            installed: true,
            installerType: 'conan',
            label: 'wiseconnect',
            packageType: 'sdk',
            path: '/Users/habugge/.silabs/slt/installs/conan/p/wisec4aa3926717bab/p',
            selected: false,
            sltPropertyMap: {
              compatibleVersion: '3.4.1',
              packageType: 'sdk',
              sdkLtsTag: '2024.12.1',
              subPackage: 'False'
            },
            subPackage: false,
            userAdded: false,
            version: '3.4.1'
          }
        ],
        id: '2024.12.1',
        label: 'Simplicity SDK 2024.12.1'
      }
    ]);
  });
  it('test packagestore getUpdate', async () => {
    const unselected = {
      original: {
        id: 'unselected',
        compositeId: 'unselected-1_16_3',
        version: '1.16.3',
        label: '',
        description: '',
        icon: '',
        selected: false,
        subPackage: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: [],
        dependencies: [],
        installed: false
      },
      updated: {
        id: 'unselected',
        compositeId: 'unselected-1_16_4',
        version: '1.16.4',
        label: '',
        description: '',
        icon: '',
        selected: false,
        subPackage: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: [],
        dependencies: [],
        installed: false
      }
    };
    const packageStore = usePackageStore();
    packageStore.updatePkgs['unselected-1_16_3'] = unselected;
    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              original: {
                id: 'simplicity-commander',
                version: '1.16.3',
                packageType: 'tools',
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              },
              updated: {
                id: 'simplicity-commander',
                version: '1.16.4',
                packageType: 'tools',
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              }
            },
            {
              original: {
                id: 'unselected',
                version: '1.16.3',
                packageType: 'tools',
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              },
              updated: {
                id: 'unselected',
                version: '1.16.4',
                packageType: 'tools',
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              }
            },
            {
              original: {
                id: 'system-pkg',
                version: '1.16.3',
                packageType: 'system',
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              },
              updated: {
                id: 'system-pkg',
                version: '1.16.4',
                packageType: 'system',
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              }
            },
            {
              original: {
                id: 'sub-pkg',
                version: '1.16.3',
                packageType: 'tools',
                subPackage: true,
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              },
              updated: {
                id: 'sub-pkg',
                version: '1.16.4',
                packageType: 'tools',
                subPackage: true,
                installerType: 'conan',
                installations: null,
                dependencies: null,
                installed: false
              }
            }
          ]
        }
      })
    );

    expect(api.get).toHaveBeenCalledTimes(0);

    expect(packageStore.updatePkgs).toStrictEqual({
      'unselected-1_16_3': unselected
    });
    await packageStore.getUpdate();
    expect(api.get).toHaveBeenLastCalledWith('/api/update');
    expect(packageStore.updatesFetchedOnce).toBe(true);
    expect(packageStore.updatePkgs).toStrictEqual({
      'simplicity-commander-1_16_3': {
        original: {
          id: 'simplicity-commander',
          version: '1.16.3',
          packageType: 'tools',
          installerType: 'conan',
          installations: null,
          dependencies: null,
          installed: false
        },
        updated: {
          id: 'simplicity-commander',
          version: '1.16.4',
          packageType: 'tools',
          installerType: 'conan',
          label: 'simplicity-commander',
          installations: null,
          selected: true,
          dependencies: null,
          installed: false
        }
      },
      'unselected-1_16_3': {
        original: {
          dependencies: null,
          id: 'unselected',
          installations: null,
          installed: false,
          installerType: 'conan',
          packageType: 'tools',
          version: '1.16.3'
        },
        updated: {
          dependencies: null,
          id: 'unselected',
          installations: null,
          installed: false,
          installerType: 'conan',
          label: 'unselected',
          packageType: 'tools',
          selected: false,
          version: '1.16.4'
        }
      }
    });
  });
  it('test packagestore postImportRecipe', async () => {
    const packageStore = usePackageStore();

    packageStore.advancedInstallPkgs = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];

    api.post = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: [
            {
              id: 'simplicity-commander',
              version: '1.16.3',
              selected: true,
              packageType: 'tools',
              installerType: 'conan',
              installations: null,
              dependencies: null,
              installed: false
            }
          ]
        }
      })
    );

    expect(api.post).toHaveBeenCalledTimes(0);
    expect(packageStore.advancedInstallPkgs[0].selected).toBe(false);
    const testFile = new File(['foo'], 'foo.txt', {
      type: 'text/plain'
    });
    const formData = new FormData();
    formData.append('file', testFile);
    await packageStore.postImportRecipe(testFile);
    expect(api.post).toHaveBeenLastCalledWith('/api/importrecipe', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    });
    expect(packageStore.advancedInstallPkgs[0].selected).toBe(true);
  });

  it('test packagestore postInstall', async () => {
    const packageStore = usePackageStore();
    packageStore.licenseAccepted = true;

    api.post = vi.fn().mockReturnValue(Promise.resolve());

    expect(api.post).toHaveBeenCalledTimes(0);
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      },
      {
        id: 'simplicity-something',
        compositeId: 'simplicity-something-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postInstall(packageStore.wizardOperationId, input);
    expect(api.post).toHaveBeenLastCalledWith(
      `/api/install/${WebSocketManager.getInstance().wsClientId}/${
        packageStore.wizardOperationId
      }`,
      [input[0]]
    );
  });

  it('test promptLicenseAcceptance returns true when already accepted', async () => {
    const packageStore = usePackageStore();
    packageStore.licenseAccepted = true;
    const result = await packageStore.promptLicenseAcceptance();
    expect(result).toBe(true);
  });

  it('test promptLicenseAcceptance shows dialog and returns true on accept', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.licenseAccepted).toBe(false);

    const dialog = vi.fn().mockImplementation(() => {
      return {
        onOk: function (cb: () => void) {
          cb();
          return this;
        },
        onCancel: function () {
          return this;
        }
      };
    });
    Dialog.create = dialog;

    const result = await packageStore.promptLicenseAcceptance();
    expect(dialog).toHaveBeenCalledTimes(1);
    expect(result).toBe(true);
    expect(packageStore.licenseAccepted).toBe(true);
  });

  it('test promptLicenseAcceptance shows dialog and returns false on cancel', async () => {
    const packageStore = usePackageStore();
    expect(packageStore.licenseAccepted).toBe(false);

    const dialog = vi.fn().mockImplementation(() => {
      return {
        onOk: function () {
          return this;
        },
        onCancel: function (cb: () => void) {
          cb();
          return this;
        }
      };
    });
    Dialog.create = dialog;

    const result = await packageStore.promptLicenseAcceptance();
    expect(dialog).toHaveBeenCalledTimes(1);
    expect(result).toBe(false);
    expect(packageStore.licenseAccepted).toBe(false);
  });

  it('test postInstall blocked when license declined', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(Promise.resolve());

    const dialog = vi.fn().mockImplementation(() => {
      return {
        onOk: function () {
          return this;
        },
        onCancel: function (cb: () => void) {
          cb();
          return this;
        }
      };
    });
    Dialog.create = dialog;

    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    await packageStore.postInstall(packageStore.wizardOperationId, input);
    expect(api.post).toHaveBeenCalledTimes(0);
  });

  it('test postUpdate blocked when license declined', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(Promise.resolve());
    packageStore.checkRunning = vi.fn().mockReturnValue(false);

    const dialog = vi.fn().mockImplementation(() => {
      return {
        onOk: function () {
          return this;
        },
        onCancel: function (cb: () => void) {
          cb();
          return this;
        }
      };
    });
    Dialog.create = dialog;

    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    await packageStore.postUpdate(input);
    expect(api.post).toHaveBeenCalledTimes(0);
    expect(packageStore.checkRunning).toHaveBeenCalledTimes(0);
  });

  it('test packagestore checkRunning success', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: []
        }
      })
    );
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    expect(api.post).toHaveBeenCalledTimes(0);
    const output = await packageStore.checkRunning('123', input, 'uninstall');
    expect(output).toBe(false);
    expect(api.post).toHaveBeenLastCalledWith('/api/running', [input[0]]);
  });

  it('test packagestore checkRunning blocked then try again and has been cleared', async () => {
    const packageStore = usePackageStore();
    api.post = vi
      .fn()
      .mockReturnValueOnce(
        Promise.resolve({
          data: {
            data: [
              {
                id: 'some-id'
              }
            ]
          }
        })
      )
      .mockReturnValueOnce(
        Promise.resolve({
          data: {
            data: []
          }
        })
      );
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];

    const dialog = vi.fn().mockImplementation(() => {
      let callCount = 0;
      return {
        onOk: function (cb) {
          if (callCount === 0 && cb) cb(); // simulate user clicking OK first time
          callCount++;
          return this;
        }
      };
    });
    Dialog.create = dialog;

    expect(api.post).toHaveBeenCalledTimes(0);
    const cancelled = await packageStore.checkRunning(
      '123',
      input,
      'uninstall'
    );

    expect(dialog).toHaveBeenCalledTimes(1);

    expect(cancelled).toBe(false);
    expect(api.post).toHaveBeenCalledTimes(2);
  });

  it('test packagestore checkRunning cancelled', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValueOnce(
      Promise.resolve({
        data: {
          data: [
            {
              id: 'some-id'
            }
          ]
        }
      })
    );

    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];

    const dialog = vi.fn().mockImplementation(() => {
      const callCount = 0;
      return {
        onOk: function (cb) {},
        onCancel: function (cb) {
          cb();
        }
      };
    });
    Dialog.create = dialog;

    expect(api.post).toHaveBeenCalledTimes(0);
    const cancelled = await packageStore.checkRunning(
      '123',
      input,
      'uninstall'
    );

    expect(dialog).toHaveBeenCalledTimes(1);

    expect(cancelled).toBe(true);
    expect(api.post).toHaveBeenCalledTimes(1);
  });

  it('test packagestore postUpdate', async () => {
    const packageStore = usePackageStore();
    packageStore.licenseAccepted = true;
    api.post = vi.fn().mockReturnValue(Promise.resolve());
    packageStore.checkRunning = vi.fn().mockReturnValue(false);
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postUpdate(input);
    expect(api.post).toHaveBeenLastCalledWith(
      `/api/update/${WebSocketManager.getInstance().wsClientId}/${
        Object.values(packageStore.blockedPkgs)[0]
      }`,
      [input[0]]
    );
    expect(Object.keys(packageStore.blockedPkgs)[0]).toEqual(
      'simplicity-commander'
    );
  });

  it('test packagestore postUpdate running cancelled', async () => {
    const packageStore = usePackageStore();
    packageStore.licenseAccepted = true;
    api.post = vi.fn().mockReturnValue(Promise.resolve());
    packageStore.checkRunning = vi.fn().mockReturnValue(true);
    expect(api.post).toHaveBeenCalledTimes(0);
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postUpdate(input);
    expect(api.post).toHaveBeenCalledTimes(0);
    expect(packageStore.checkRunning).toHaveBeenCalledWith(
      expect.anything(),
      input,
      'update'
    );

    expect(packageStore.blockedPkgs).toEqual({});
  });

  it('test packagestore postUninstall', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(Promise.resolve());
    packageStore.checkRunning = vi.fn().mockReturnValue(false);
    expect(api.post).toHaveBeenCalledTimes(0);
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    await packageStore.postUninstall('uninstallId', input);
    expect(api.post).toHaveBeenLastCalledWith(
      `/api/uninstall/${WebSocketManager.getInstance().wsClientId}/${
        Object.values(packageStore.blockedPkgs)[0]
      }`,
      [input[0]]
    );
    expect(Object.keys(packageStore.blockedPkgs)[0]).toEqual(
      'simplicity-commander'
    );
  });

  it('test packagestore postUninstall running cancelled', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(Promise.resolve());
    packageStore.checkRunning = vi.fn().mockReturnValue(true);
    expect(api.post).toHaveBeenCalledTimes(0);
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postUninstall('123', input);
    expect(api.post).toHaveBeenCalledTimes(0);
    expect(packageStore.checkRunning).toHaveBeenCalledWith(
      '123',
      input,
      'uninstall'
    );

    expect(packageStore.blockedPkgs).toEqual({});
  });
  it('test packagestore postCancel', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(Promise.resolve());

    expect(api.post).toHaveBeenCalledTimes(0);

    const operationId = 'opId123';
    await packageStore.postCancel(operationId);
    expect(api.post).toHaveBeenLastCalledWith(`/api/cancel/${operationId}`, {});
  });
  it('test packagestore postLaunch', async () => {
    const packageStore = usePackageStore();
    api.post = vi.fn().mockReturnValue(Promise.resolve());

    expect(api.post).toHaveBeenCalledTimes(0);

    const body = { launchId: 'launchId', packageId: 'packageId' };
    await packageStore.postLaunch(body);
    expect(api.post).toHaveBeenLastCalledWith('/api/launch', body);
  });
  it('test packagestore postExportRecipe', async () => {
    const input: Pkg[] = [
      {
        id: 'simplicity-commander',
        compositeId: 'simplicity-commander-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      },
      {
        id: 'simplicity-something',
        compositeId: 'simplicity-something-1.16.3',
        subPackage: false,
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: undefined,
        dependencies: undefined,
        installed: false,
        label: '',
        description: '',
        icon: ''
      }
    ];
    const { exportFile } = vi.hoisted(() => {
      return {
        exportFile: vi.fn((filename) => filename !== 'errorfile.toml')
      };
    });
    const { notify } = vi.hoisted(() => {
      return { notify: vi.fn(() => true) };
    });

    vi.mock(import('quasar'), async (importOriginal) => {
      const actual = await importOriginal();
      return {
        ...actual,
        exportFile: exportFile,
        Notify: {
          create: notify
        }
      };
    });
    let packageStore = usePackageStore();

    api.post = vi.fn().mockReturnValue(
      Promise.resolve({
        data: 'some recipe data',
        status: 200,
        statusText: 'OK',
        headers: new AxiosHeaders({
          'Content-Disposition': 'attachment; filename=somefilename.toml',
          'Content-Type': 'application/toml'
        }),
        config: {
          headers: new AxiosHeaders({
            'Content-Disposition': 'attachment; filename=somefilename.toml',
            'Content-Type': 'application/toml'
          })
        }
      })
    );

    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postExportRecipe(input);
    expect(api.post).toHaveBeenLastCalledWith('/api/exportrecipe', [input[0]]);

    expect(notify).toHaveBeenCalledTimes(0);
    expect(exportFile).toHaveBeenLastCalledWith(
      'somefilename.toml',
      'some recipe data',
      'application/toml'
    );

    // don't return filename from server
    packageStore = usePackageStore();

    api.post = vi.fn().mockReturnValue(
      Promise.resolve({
        data: 'some recipe data',
        status: 200,
        statusText: 'OK',
        headers: new AxiosHeaders({
          'Content-Type': 'application/toml'
        }),
        config: {
          headers: new AxiosHeaders({
            'Content-Type': 'application/toml'
          })
        }
      })
    );

    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postExportRecipe(input);
    expect(api.post).toHaveBeenLastCalledWith('/api/exportrecipe', [input[0]]);

    expect(notify).toHaveBeenCalledTimes(0);
    expect(exportFile).toHaveBeenLastCalledWith(
      'recipe.toml',
      'some recipe data',
      'application/toml'
    );
    //export file error

    api.post = vi.fn().mockReturnValue(
      Promise.resolve({
        data: 'some recipe data',
        status: 200,
        statusText: 'OK',
        headers: new AxiosHeaders({
          'Content-Disposition': 'attachment; filename=errorfile.toml',
          'Content-Type': 'application/toml'
        }),
        config: {
          headers: new AxiosHeaders({
            'Content-Disposition': 'attachment; filename=errorfile.toml',
            'Content-Type': 'application/toml'
          })
        }
      })
    );

    packageStore = usePackageStore();
    expect(api.post).toHaveBeenCalledTimes(0);
    await packageStore.postExportRecipe(input);
    expect(api.post).toHaveBeenLastCalledWith('/api/exportrecipe', [input[0]]);

    expect(exportFile).toHaveBeenLastCalledWith(
      'errorfile.toml',
      'some recipe data',
      'application/toml'
    );
    expect(notify).toHaveBeenLastCalledWith({
      color: 'negative',
      icon: 'warning',
      message: 'Browser denied file download...'
    });
  });

  it('test packagestore postExportLogs', async () => {
    api.get = vi.fn().mockResolvedValue({
      data: new ArrayBuffer(8),
      headers: {
        'Content-Disposition': 'attachment; filename=slt_logs.zip',
        'Content-Type': 'application/zip'
      }
    });
    const packageStore = usePackageStore();
    await packageStore.postExportLogs();
    expect(api.get).toHaveBeenCalledWith('/api/logs/export', {
      responseType: 'arraybuffer'
    });
  });

  it('test packagestore initializePkgs', async () => {
    const packageStore = usePackageStore();

    const input = [
      {
        id: 'simplicity-commander',
        version: '1.16.3',
        selected: true,
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: [
          {
            id: 'simplicity-dependency',
            version: '1.16.3',
            selected: true,
            packageType: 'tools',
            installerType: 'conan',
            installations: null,
            dependencies: null,
            installed: true
          }
        ],
        installed: true
      },
      {
        id: 'ml-profiler',
        version: '1.0.0-beta',
        selected: false,
        packageType: 'tools',
        installerType: 'archive',
        installations: ['ml-profiler install path'],
        dependencies: [
          {
            id: 'commander',
            version: '1.16.3',
            selected: false,
            packageType: 'tools',
            installerType: 'archive',
            installations: null,
            dependencies: null,
            installed: false,
          },
        ],
        installed: true,
      },
      {
        id: 'simplicity-something',
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: [
          {
            id: 'simplicity-dependency',
            version: '1.16.3',
            selected: true,
            packageType: 'tools',
            installerType: 'conan',
            installations: ['some install path'],
            dependencies: null,
            installed: false
          }
        ],
        installed: false
      },
      {
        id: 'simplicity-something',
        version: '1.16.3',
        selected: false,
        packageType: 'tools',
        installerType: 'conan',
        installations: null,
        dependencies: null,
        installed: false
      }
    ];

    api.get = vi.fn().mockReturnValue(
      Promise.resolve({
        data: {
          data: input
        }
      })
    );
    packageStore.flow = 'advanced';
    await packageStore.getList();

    const mlProfiler = packageStore.currentPkgs.find(
      (pkg) => pkg.id === 'ml-profiler'
    )!;
    expect(mlProfiler.installed).toBe(true);
    expect(mlProfiler.dependencies![0].installed).toBe(false);

    const commander = packageStore.currentPkgs.find(
      (pkg) => pkg.id === 'simplicity-commander'
    )!;
    expect(commander.installed).toBe(true);
    expect(commander.dependencies![0].installed).toBe(true);

    const somethingWithDependency = packageStore.currentPkgs.find(
      (pkg) => pkg.dependencies?.[0]?.installations?.length
    )!;
    expect(somethingWithDependency.installed).toBe(false);
    expect(somethingWithDependency.dependencies![0].installed).toBe(false);
  });

  it('test packagestore installerSocketOnError', async () => {
    window.console.error = vi.fn();

    const manager = WebSocketManager.getInstance();
    const event = new MessageEvent('error', { data: 'some error' });
    manager.installerSocketOnError(event);
    expect(window.console.error).toHaveBeenLastCalledWith(
      'WebSocket error:',
      event
    );
  });

  it('test packagestore installerSocketOnMessage', async () => {
    const consoleLog = vi.spyOn(console, 'log').mockImplementation(() => {});
    const result = {
      id: '7-zip',
      compositeId: '7-zip-22.01',
      subPackage: false,
      version: '22.01',
      label: '',
      description: '',
      selected: false,
      icon: '',
      packageType: 'software',
      installerType: 'conan',
      installed: false
    };
    const packageStore = usePackageStore();
    packageStore.blockedPkgs['7-zip'] = '123';
    packageStore.blockedPkgs['8-zip'] = '124';
    expect(packageStore.progress).toStrictEqual({});
    expect(packageStore.firstTimeInstall).toBe(true);
    packageStore.getLocate = vi.fn();
    packageStore.getLocateSiSDK = vi.fn();
    packageStore.getUpdate = vi.fn();
    const input = {
      status: 'success',
      label: 'installed all',
      subLabel: '',
      progress: 100,
      timeEnded: 123456,
      result,
      operationId: '123'
    };

    const manager = WebSocketManager.getInstance();
    const message = {
      type: MessageTypes.INSTALL_PROGRESS,
      data: input,
      timestamp: Date.now()
    };
    let event = new MessageEvent('', { data: JSON.stringify(message) });
    manager.installerSocketOnMessage(event);

    expect(consoleLog).toHaveBeenLastCalledWith(
      'WebSocket message received:',
      event
    );

    expect(packageStore.progress['123']).toStrictEqual(input);

    expect(packageStore.getLocate).toHaveBeenCalledTimes(1);
    expect(packageStore.getLocateSiSDK).toHaveBeenCalledTimes(1);
    expect(packageStore.getUpdate).toHaveBeenCalledTimes(1);
    expect(packageStore.blockedPkgs['7-zip']).toBeUndefined();
    expect(packageStore.blockedPkgs['8-zip']).toBe('124');
    expect(packageStore.firstTimeInstall).toBe(false);
    const latemessage = {
      type: MessageTypes.INSTALL_PROGRESS,
      data: {
        status: 'installing something',
        label: 'installing',
        subLabel: '',
        progress: 99,
        result,
        operationId: '123',
        timeEnded: 0
      },
      timestamp: Date.now()
    };
    event = new MessageEvent('', { data: JSON.stringify(latemessage) });
    manager.installerSocketOnMessage(event);
    // latemessage should not update completed progress
    expect(packageStore.progress['123']).toStrictEqual(input);
    consoleLog.mockRestore();
  });

  it('test packagestore createInstallerSocket', async () => {
    WebSocketWrapper.prototype.init = vi.fn();

    const manager = WebSocketManager.getInstance();
    Object.defineProperty(window, 'location', {
      value: { host: 'localhost:8080' },
      writable: true
    });
    expect(WebSocketWrapper.prototype.init).toHaveBeenCalledTimes(0);
    manager.create();
    expect(WebSocketWrapper.prototype.init).toHaveBeenCalledTimes(1);
  });

  it('test handleRemotesUpdated shows toast when on wizard route', () => {
    vi.mocked(getRouter).mockReturnValue({
      currentRoute: { value: { path: '/wizard', name: 'home' } },
      push: vi.fn().mockResolvedValue(undefined)
    } as any);
    const notifyCreate = vi.spyOn(Notify, 'create');
    const packageStore = usePackageStore();
    packageStore.handleRemotesUpdated();
    expect(notifyCreate).toHaveBeenCalledWith(
      expect.objectContaining({
        type: 'info',
        message: 'Your remote update sites have changed.'
      })
    );
    notifyCreate.mockRestore();
  });

  it('test handleRemotesUpdated does nothing when getRouter returns null', () => {
    vi.mocked(getRouter).mockReturnValue(null);
    const notifyCreate = vi.spyOn(Notify, 'create');
    const packageStore = usePackageStore();
    packageStore.handleRemotesUpdated();
    expect(notifyCreate).not.toHaveBeenCalled();
    notifyCreate.mockRestore();
  });

  it('test handleRemotesUpdated does nothing when route is blocked', () => {
    vi.mocked(getRouter).mockReturnValue({
      currentRoute: { value: { path: '/wizard/summary', name: 'summary' } },
      push: vi.fn()
    } as any);
    const notifyCreate = vi.spyOn(Notify, 'create');
    const packageStore = usePackageStore();
    packageStore.handleRemotesUpdated();
    expect(notifyCreate).not.toHaveBeenCalled();
    notifyCreate.mockRestore();
  });

  it('test reloadCurrentFlow advanced', async () => {
    const packageStore = usePackageStore();
    packageStore.flow = 'advanced';
    packageStore.getList = vi.fn().mockResolvedValue(undefined);
    await packageStore.reloadCurrentFlow();
    expect(packageStore.getList).toHaveBeenCalledTimes(1);
  });

  it('test reloadCurrentFlow full', async () => {
    const packageStore = usePackageStore();
    packageStore.flow = 'full';
    packageStore.getFullInstall = vi.fn().mockResolvedValue(undefined);
    await packageStore.reloadCurrentFlow();
    expect(packageStore.getFullInstall).toHaveBeenCalledTimes(1);
  });

  it('test reloadCurrentFlow demo', async () => {
    const packageStore = usePackageStore();
    packageStore.flow = 'demo';
    packageStore.getDemoInstall = vi.fn().mockResolvedValue(undefined);
    await packageStore.reloadCurrentFlow();
    expect(packageStore.getDemoInstall).toHaveBeenCalledTimes(1);
  });

  it('test reloadCurrentFlow technology', async () => {
    const packageStore = usePackageStore();
    packageStore.flow = 'technology';
    packageStore.technologies = [
      {
        id: 'ble',
        recipeFile: 'ble.toml',
        label: 'BLE',
        description: '',
        icon: '',
        iconColor: '',
        totalCount: 0,
        currentCount: 0,
        selected: false,
        required: false
      }
    ];
    packageStore.getTechnologies = vi.fn().mockResolvedValue(undefined);
    packageStore.getTechnology = vi.fn().mockResolvedValue(undefined);
    await packageStore.reloadCurrentFlow();
    expect(packageStore.getTechnologies).toHaveBeenCalledTimes(1);
    expect(packageStore.getTechnology).toHaveBeenCalledTimes(1);
  });

  it('test locatePkgsCategorised hides stream and LTS grouped packages', () => {
    vi.stubGlobal('localStorage', {
      getItem: () => null,
      setItem: () => undefined,
      removeItem: () => undefined,
      clear: () => undefined
    });
    const packageStore = usePackageStore();
    const tests: { name: string; sltPropertyMap?: Pkg['sltPropertyMap']; wantHidden: boolean }[] = [
      { name: 'no grouping properties', sltPropertyMap: undefined, wantHidden: false },
      { name: 'sdkLtsTag', sltPropertyMap: { sdkLtsTag: '2025.12.2' }, wantHidden: true },
      {
        name: 'sdkLtsTags',
        sltPropertyMap: { sdkLtsTags: "['2025.12.2']" },
        wantHidden: true
      },
      {
        name: 'releaseStream',
        sltPropertyMap: { releaseStream: '2026-12' },
        wantHidden: true
      },
      {
        name: 'releaseStream and LTS on the same package',
        sltPropertyMap: { releaseStream: '2026-12', sdkLtsTag: '2026.6.1' },
        wantHidden: true
      },
      {
        name: 'whitespace releaseStream is not hidden',
        sltPropertyMap: { releaseStream: '  ' },
        wantHidden: false
      }
    ];

    for (const tt of tests) {
      packageStore.locatePkgs = [
        {
          id: 'flat-sdk',
          compositeId: 'flat-sdk-1_0_0',
          version: '1.0.0',
          label: 'Flat SDK',
          description: '',
          icon: '',
          packageType: 'sdk',
          installerType: 'conan',
          selected: false,
          subPackage: false,
          installed: true,
          sltPropertyMap: tt.sltPropertyMap
        }
      ];

      const categorised = packageStore.locatePkgsCategorised;
      const shown = categorised.sdk?.['flat-sdk']?.pkgs ?? [];
      if (tt.wantHidden) {
        expect(shown, tt.name).toEqual([]);
      } else {
        expect(shown.map((pkg) => pkg.id), tt.name).toEqual(['flat-sdk']);
      }
    }
  });
});
