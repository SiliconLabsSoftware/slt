#!/usr/bin/env bash
###############################################################################
# @file
# @brief Run Go package tests and summarize failures across the SLT workspace.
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

# MUST BE CALLED IN THE SAME DIRECTORY THE SCRIPT IS IN.
# intended as a quick way to run every test as a sanity check before making a push. Assumes every subpackage exists in the workspace.
# This is effectively an automated way of following the readme, with a lot noiser of an output if a lot of tests fail.
exit_code=0

REPO_ROOT="$(cd "$(dirname "$0")" && pwd)"
SCRIPT_DIR="$REPO_ROOT"
rm -rf "${REPO_ROOT}/target/test_data"

# Write all of the output to a file so we can grep for failures.
tmp_output="$SCRIPT_DIR/target/stdout/out.txt"
mkdir -p "$(dirname "$tmp_output")"
trap 'rm -f "$tmp_output"' EXIT

# We'll capture all of the test failures here so we can print them nicely at the end.
failures=""

run_tests() {
  local status
  # Stream output live while also capturing it so FAIL lines can be summarized at the end.
  # Disable test-result caching so every suite invocation executes the tests.
  go test -count=1 "$1" 2>&1 | tee "$tmp_output"
  status=${PIPESTATUS[0]}
  if [ "$status" -ne 0 ]; then
    failures+="$(grep FAIL "$tmp_output")"$'\n'
  fi
  if [ "$exit_code" -eq 0 ] && [ "$status" -ne 0 ]; then
    exit_code=$status
  fi
}

run_tests "$SCRIPT_DIR/wing/..."
run_tests "$SCRIPT_DIR/slt_libs/..."
run_tests "$SCRIPT_DIR/slt_cli/..."
run_tests "$SCRIPT_DIR/slt_engines/conan_engine/..."
run_tests "$SCRIPT_DIR/slt_engines/engines_api/..."
run_tests "$SCRIPT_DIR/slt_engines/engines_manager/..."
run_tests "$SCRIPT_DIR/slt_engines/git_engine/..."
run_tests "$SCRIPT_DIR/slt_engines/slt_engine/..."
run_tests "$SCRIPT_DIR/slt_test_lib/..."
run_tests "$SCRIPT_DIR/slt_core/..."
run_tests "$SCRIPT_DIR/slt_utils/..."

echo
if [ -n "$failures" ]; then
  echo "==================== FAILURES ===================="
  printf '%s' "$failures"
  echo "=================================================="
else
  echo "All tests passed!"
fi

exit "$exit_code"
