###############################################################################
# @file
# @brief Select the ARM GCC and platform packages for the Conan test application.
###############################################################################
# # License
# <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
###############################################################################
#
# SPDX-License-Identifier: LicenseRef-MSLA
#
# The licensor of this software is Silicon Laboratories Inc. Your use of this
# software is governed by the terms of the Silicon Labs Master Software License
# Agreement (MSLA) available at
# www.silabs.com/about-us/legal/master-software-license-agreement
# By installing, copying or otherwise using this software, you agree to the
# terms of the MSLA.
#
###############################################################################

from conan import ConanFile

class InstallRecipe(ConanFile):
	generators = "SLConf"
	settings = "os", "arch"
	def requirements(self):
		self.requires("gcc-arm-none-eabi/12.2.rel1@silabs")
		self.requires("platform/0.0.3@silabs")
        