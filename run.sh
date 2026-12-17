#!/bin/bash
###############################################################################
# @file
# @brief Rebuild the local SLT CLI and forward command-line arguments to it.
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

# Grab the script directory
SCRIPT_DIR=$(dirname "$0")

# Rebuild the binary (Go sources live under projects/)
python3 "$SCRIPT_DIR/build.py"

# Now run it
"$SCRIPT_DIR/projects/target/bin/slt" "$@"
