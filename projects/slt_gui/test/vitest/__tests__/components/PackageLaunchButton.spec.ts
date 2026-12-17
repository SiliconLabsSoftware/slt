/*******************************************************************************
 * @file
 * @brief Check empty, single-command, and multiple-command launch controls.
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

import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import { installQuasarPlugin } from '@quasar/quasar-app-extension-testing-unit-vitest';
import PackageLaunchButton from '/src/components/PackageLaunchButton.vue';
import { LaunchListItem, Pkg } from 'src/models/models';

installQuasarPlugin();

const pkg: Pkg = {
  id: 'studio',
  compositeId: 'studio-1_0_0',
  subPackage: false,
  version: '1.0.0',
  label: 'Studio',
  description: '',
  selected: false,
  icon: '',
  packageType: 'tools',
  installerType: 'conan',
  installed: false,
  hidden: false,
};

const launchItem = (
  launchId: string,
  label?: string,
  toolTip?: string
): LaunchListItem => ({
  launchId,
  packageId: 'studio',
  packageVersion: '1.0.0',
  packagePath: '/studio',
  label,
  toolTip,
});

const mountLaunchButton = (launchItems: LaunchListItem[], disabled = false) => {
  return mount(PackageLaunchButton, {
    props: {
      pkg,
      launchItems,
      disabled,
      operationInProgressLabel: 'operationInProgress',
    },
    global: {
      stubs: {
        QBtn: {
          name: 'QBtn',
          props: ['label', 'disabled', 'disable'],
          emits: ['click'],
          template:
            '<button :disabled="disabled || disable" @click="$emit(\'click\')">{{ label }}<slot /></button>',
        },
        QBtnDropdown: {
          name: 'QBtnDropdown',
          props: ['label', 'disable', 'contentClass'],
          template: '<div><button>{{ label }}</button><slot /></div>',
        },
      },
    },
  });
};

describe('PackageLaunchButton', () => {
  it('renders nothing without launch items', () => {
    const wrapper = mountLaunchButton([]);

    expect(wrapper.findComponent({ name: 'QBtn' }).exists()).toBe(false);
    expect(wrapper.findComponent({ name: 'QBtnDropdown' }).exists()).toBe(false);
    wrapper.unmount();
  });

  it('renders a single launch button and emits launch item', async () => {
    const item = launchItem('studio-main', 'Studio');
    const wrapper = mountLaunchButton([item]);

    const button = wrapper.findComponent({ name: 'QBtn' });
    expect(button.exists()).toBe(true);
    expect(button.props('label')).toBe('Launch');

    await button.trigger('click');

    expect(wrapper.emitted('launch')).toStrictEqual([[item]]);
    wrapper.unmount();
  });

  it('renders a dropdown for multiple launch items', async () => {
    const main = launchItem('studio-main', 'Studio');
    const configurator = launchItem(
      'studio-configurator',
      'Configurator',
      'Launch Configurator'
    );
    const wrapper = mountLaunchButton([main, configurator]);

    const dropdown = wrapper.findComponent({ name: 'QBtnDropdown' });
    expect(dropdown.exists()).toBe(true);
    expect(dropdown.props('label')).toBe('Launch');
    expect(dropdown.props('contentClass')).toBe('package-launch-menu');
    expect(wrapper.find('.launch-menu-list').exists()).toBe(true);
    expect(wrapper.findAllComponents({ name: 'QItem' })).toHaveLength(2);
    expect(wrapper.findAll('.launch-item-label')).toHaveLength(2);

    await wrapper.findAllComponents({ name: 'QItem' })[1].trigger('click');

    expect(wrapper.emitted('launch')).toStrictEqual([[configurator]]);
    wrapper.unmount();
  });

  it('passes disabled state to the single launch button', () => {
    const wrapper = mountLaunchButton([launchItem('studio-main')], true);

    expect(wrapper.findComponent({ name: 'QBtn' }).props('disabled')).toBe(true);
    wrapper.unmount();
  });

  it('passes disabled state to the dropdown launch button', () => {
    const wrapper = mountLaunchButton(
      [launchItem('studio-main'), launchItem('studio-configurator')],
      true
    );

    expect(wrapper.findComponent({ name: 'QBtnDropdown' }).props('disable')).toBe(
      true
    );
    wrapper.unmount();
  });
});
