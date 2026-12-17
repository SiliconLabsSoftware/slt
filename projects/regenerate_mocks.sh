#!/usr/bin/env bash
###############################################################################
# @file
# @brief Regenerate SLT GoMock test doubles.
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

# intended to be run in Linux/Mac or via git-bash in Windows.
# just runs mockgen on every mockable thing.
# This script MUST BE RUN in the current directory, otherwise the paths will not work.
mockgen -source=slt_libs/util/api.go -destination=slt_libs/mocks/util/util_mock.go
mockgen -source=slt_engines/engines_api/api.go -destination=slt_libs/mocks/engine/engines_api_mock.go
mockgen -source=slt_core/auth/api.go -destination=slt_libs/mocks/core/auth/api_mock.go
mockgen -source=slt_core/shortcuts/api.go -destination=slt_libs/mocks/core/shortcuts/api_mock.go
mockgen -source=slt_core/fileassoc/api.go -destination=slt_libs/mocks/core/fileassoc/api_mock.go
mockgen -source=slt_libs/apack/api.go -destination=slt_libs/mocks/apack/apack_mock.go
mockgen -source=slt_core/commands/api.go -destination=slt_libs/mocks/core/core_api_mock.go