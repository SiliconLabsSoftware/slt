#!/usr/bin/env bash
###############################################################################
# @file
# @brief Exercise SLT CLI scenarios and record their results in a JUnit report.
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

set -uo pipefail

USAGE='Usage: $0 [-s <path to slt executable>] [--home <dir>] [--goto <step #>] [--junit <path>]'

SLT=""
SANITY_HOME=""
GOTO=1
JUNIT_REPORT="sanity-report.xml"
while [[ $# -gt 0 ]]; do
  case "$1" in
    -s)
      SLT="${2:-}"
      if [[ -z "$SLT" ]]; then
        echo "${USAGE//\$0/$0}" >&2
        exit 1
      fi
      shift 2
      ;;
    --home|-H)
      SANITY_HOME="${2:-}"
      if [[ -z "$SANITY_HOME" ]]; then
        echo "${USAGE//\$0/$0}" >&2
        exit 1
      fi
      shift 2
      ;;
    --goto)
      GOTO="${2:-}"
      if [[ ! "$GOTO" =~ ^[1-9][0-9]*$ ]]; then
        echo "Invalid --goto value: '${2:-}' (expected a positive integer step number)" >&2
        echo "${USAGE//\$0/$0}" >&2
        exit 1
      fi
      shift 2
      ;;
    --junit)
      JUNIT_REPORT="${2:-}"
      if [[ -z "$JUNIT_REPORT" ]]; then
        echo "${USAGE//\$0/$0}" >&2
        exit 1
      fi
      shift 2
      ;;
    -h|--help)
      echo "${USAGE//\$0/$0}"
      echo "  -s <path>       Path to slt executable (default: ./slt next to this script)"
      echo "  --home <dir>    HOME for SLT state (.silabs); required so conan_engine is found"
      echo "  --goto <n>      Jump to major step n and continue from there (default: 1)"
      echo "  --junit <path>  Write JUnit XML report to path (default: sanity-report.xml)"
      echo "Major steps:"
      echo "  1  test slt manifest"
      echo "  2  test install"
      echo "  3  test uninstall"
      echo "  4  verify zap installations"
      echo "  5  verify repeated slconf.lock slconf generation"
      echo "  6  release-stream and commands verification"
      echo "  7  installation"
      echo ""
      echo "Adding a test:"
      echo "  if suite <n> \"title\"; then"
      echo "    check \"leaf description\" <command> [args...]"
      echo "    check_bash \"leaf description\" 'bash script...'"
      echo "  fi"
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      echo "${USAGE//\$0/$0}" >&2
      exit 1
      ;;
  esac
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [[ -z "$SLT" ]]; then
  SLT="${SCRIPT_DIR}/slt"
fi
if [[ ! -x "$SLT" ]]; then
  echo "SLT executable not found or not executable: $SLT" >&2
  exit 1
fi

# SLT resolves ~/.silabs via os.UserHomeDir() ($HOME). Pin HOME so every step
# (including nested bash -c) uses the sanity-installed conan_engine.
if [[ -n "$SANITY_HOME" ]]; then
  export HOME="$SANITY_HOME"
elif [[ -z "${HOME:-}" ]]; then
  echo "HOME is unset; pass --home <dir> so SLT can find conan_engine" >&2
  exit 1
fi
export HOME
# Skip desktop shortcut create/update in CI-style runs (no Desktop/gio session).
export SLT_CI=true
CONAN_ENGINE="${HOME}/.silabs/slt/engines/conan/conan_engine"
echo "Using HOME=$HOME"
echo "Expect conan_engine at $CONAN_ENGINE"
if [[ ! -x "$CONAN_ENGINE" ]]; then
  echo "conan_engine not found or not executable at $CONAN_ENGINE" >&2
  echo "SLT would fall back to remotes / another home and fail version checks." >&2
  exit 1
fi
echo "conan_engine version: $("$CONAN_ENGINE" --version 2>/dev/null | sed -n 's/^version: //p' | tail -n1)"

# ---------------------------------------------------------------------------
# Test framework
#
#   if suite <n> "title"; then
#     check "leaf description" <command> [args...]
#     check_bash "leaf description" 'inline bash...'
#   fi
#
# suite() gates on --goto. check/check_bash auto-number as "<n>.<leaf> ...",
# record pass/fail/duration for the JUnit report, and continue on failure.
# ---------------------------------------------------------------------------

FAILED_STEPS=()
RESULT_NAMES=()
RESULT_STATUS=()   # pass|fail
RESULT_TIMES=()    # seconds
RESULT_MSGS=()
RESULT_CLASSNAMES=()

SUITE_NUM=""
SUITE_TITLE=""
SUITE_CLASSNAME="slt_sanity"
SUITE_LEAF=0

should_run() {
  local n="$1"
  (( n >= GOTO ))
}

xml_escape() {
  local s="$1"
  s="${s//&/&amp;}"
  s="${s//</&lt;}"
  s="${s//>/&gt;}"
  s="${s//\"/&quot;}"
  s="${s//\'/&apos;}"
  printf '%s' "$s"
}

# slug for JUnit classname: "test slt manifest" -> "test_slt_manifest"
_suite_slug() {
  echo "$1" | tr '[:upper:]' '[:lower:]' | tr -cs 'a-z0-9' '_' | sed 's/^_\|_$//g'
}

# Begin a major suite. Returns 0 if it should run, 1 if skipped via --goto.
# Usage: if suite 1 "test slt manifest"; then ... fi
suite() {
  local n="$1"
  local title="$2"
  SUITE_NUM="$n"
  SUITE_TITLE="$title"
  SUITE_LEAF=0
  SUITE_CLASSNAME="slt_sanity.${n}_$(_suite_slug "$title")"
  if ! should_run "$n"; then
    return 1
  fi
  echo ""
  echo "==> ${n}. ${title}"
  return 0
}

# Run a leaf command and record the result.
# Usage: check "description" <command> [args...]
check() {
  local desc="$1"
  shift
  SUITE_LEAF=$((SUITE_LEAF + 1))
  local name="${SUITE_NUM}.${SUITE_LEAF} ${desc}"
  _run_recorded "$name" "$SUITE_CLASSNAME" "$@"
}

# Run an inline bash script as a leaf test (HOME/SLT exported into the script).
# Usage: check_bash "description" 'set -euo pipefail; ...'
check_bash() {
  local desc="$1"
  local script="$2"
  SUITE_LEAF=$((SUITE_LEAF + 1))
  local name="${SUITE_NUM}.${SUITE_LEAF} ${desc}"
  _run_recorded "$name" "$SUITE_CLASSNAME" bash -c "$script"
}

# Extract the last "Error:" block from command output (SLT-style errors).
# Returns empty if no such block exists.
_extract_error_block() {
  local file="$1"
  [[ -s "$file" ]] || return 0
  awk '
    /^Error:/ { start = 1; delete buf; n = 0 }
    start { buf[n++] = $0 }
    END {
      while (n > 0 && buf[n - 1] ~ /^[[:space:]]*$/) n--
      for (i = 0; i < n; i++) print buf[i]
    }
  ' "$file"
}

# Low-level runner used by check/check_bash. Prefer those when adding tests.
_run_recorded() {
  local name="$1"
  local classname="$2"
  shift 2
  echo ""
  echo "==> $name"
  local rc=0
  local start end elapsed
  local out_file
  out_file="$(mktemp)"
  start="$(date +%s)"
  set +e
  # Stream output to the console and capture it for JUnit failure details.
  env HOME="$HOME" SLT="$SLT" "$@" 2>&1 | tee "$out_file"
  rc=${PIPESTATUS[0]}
  end="$(date +%s)"
  elapsed=$((end - start))
  RESULT_NAMES+=("$name")
  RESULT_CLASSNAMES+=("$classname")
  RESULT_TIMES+=("${elapsed}")
  if (( rc != 0 )); then
    local failed_line error_block msg
    failed_line="*** FAILED: $name (exit ${rc})"
    echo "$failed_line" >&2
    error_block="$(_extract_error_block "$out_file")"
    if [[ -n "$error_block" ]]; then
      msg="${error_block}"$'\n'"${failed_line}"
    else
      msg="$failed_line"
    fi
    FAILED_STEPS+=("$name")
    RESULT_STATUS+=("fail")
    RESULT_MSGS+=("$msg")
  else
    echo "<== done: $name"
    RESULT_STATUS+=("pass")
    RESULT_MSGS+=("")
  fi
  rm -f "$out_file"
}

write_junit_report() {
  local out="$1"
  local tests="${#RESULT_NAMES[@]}"
  local failures=0
  local i
  for (( i = 0; i < tests; i++ )); do
    if [[ "${RESULT_STATUS[$i]}" == "fail" ]]; then
      failures=$((failures + 1))
    fi
  done

  {
    printf '%s\n' '<?xml version="1.0" encoding="UTF-8"?>'
    printf '<testsuite name="slt_sanity" tests="%s" failures="%s" errors="0" skipped="0">\n' "$tests" "$failures"
    for (( i = 0; i < tests; i++ )); do
      local name_esc class_esc time_esc
      name_esc="$(xml_escape "${RESULT_NAMES[$i]}")"
      class_esc="$(xml_escape "${RESULT_CLASSNAMES[$i]}")"
      time_esc="${RESULT_TIMES[$i]}"
      if [[ "${RESULT_STATUS[$i]}" == "fail" ]]; then
        local msg_esc summary_esc
        msg_esc="$(xml_escape "${RESULT_MSGS[$i]}")"
        # Attribute must be single-line; prefer the *** FAILED: summary line.
        summary_esc="$(xml_escape "$(printf '%s\n' "${RESULT_MSGS[$i]}" | grep -E '^\*\*\* FAILED:' | tail -n1)")"
        if [[ -z "$summary_esc" ]]; then
          summary_esc="$(xml_escape "$(printf '%s\n' "${RESULT_MSGS[$i]}" | head -n1)")"
        fi
        printf '  <testcase classname="%s" name="%s" time="%s">\n' "$class_esc" "$name_esc" "$time_esc"
        printf '    <failure message="%s">%s</failure>\n' "$summary_esc" "$msg_esc"
        printf '  </testcase>\n'
      else
        printf '  <testcase classname="%s" name="%s" time="%s"/>\n' "$class_esc" "$name_esc" "$time_esc"
      fi
    done
    printf '%s\n' '</testsuite>'
  } >"$out"
  echo "Wrote JUnit report: $out ($tests tests, $failures failures)"
}

if (( GOTO > 1 )); then
  echo "==> --goto $GOTO: skipping major steps before $GOTO"
fi

# #1. test slt manifest
if suite 1 "test slt manifest"; then
  check "slt manifest -e conan" \
    "$SLT" manifest -e conan

  check "download pkg.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/pkg.slt"

  check "slt manifest --engines archive --distro ... --recipe pkg.slt" \
    "$SLT" manifest --engines archive --distro "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/distro.json" --recipe pkg.slt

  echo "<== done: 1. test slt manifest"
fi

# #2. test install
if suite 2 "test install"; then
  check "download performance.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/performance.slt"

  check "slt install -f performance.slt" \
    "$SLT" install -f performance.slt

  check "download recipe.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/recipe.slt"

  check "slt install -f recipe.slt" \
    "$SLT" install -f recipe.slt

  check_bash "slt locate --all and verify installed packages" '
    set -euo pipefail
    locate_output="$("$SLT" locate --all)"
    printf "%s\n" "$locate_output"
    grep -q "slc-cli" <<< "$locate_output" || { echo "Missing slc-cli"; exit 1; }
    grep -q "v6" <<< "$locate_output" || { echo "Missing v6"; exit 1; }
  '

  echo ""
  echo "==> 2.7 verify lock install flow"

  check "download bluetooth_le.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/bluetooth_le.slt"

  check "slt install -f bluetooth_le.slt" \
    "$SLT" install -f bluetooth_le.slt

  check "verify bluetooth_le.lock is created" \
    test -f bluetooth_le.lock

  check "download aiml.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/aiml.slt"

  check "slt install -f aiml.slt" \
    "$SLT" install -f aiml.slt

  check "verify aiml.lock is created" \
    test -f aiml.lock

  check "slt install bluetooth_le.slt & bluetooth_le.lock" \
    "$SLT" install -f bluetooth_le.slt

  check "slt install -f aiml.slt & aiml.lock" \
    "$SLT" install -f aiml.slt

  echo "<== done: 2.7 verify lock install flow"

  echo ""
  echo "==> 2.8 verify release-stream install flow"

  check "download release-stream.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/release-stream.slt"

  check "remove existing release-stream.lock (install without sibling lock)" \
    rm -f release-stream.lock

  check "slt install -f release-stream.slt (no sibling lock)" \
    "$SLT" install -f release-stream.slt

  check "verify release-stream.lock is created" \
    test -f release-stream.lock

  check "slt install -f release-stream.slt (with sibling lock)" \
    "$SLT" install -f release-stream.slt

  check "verify release-stream.lock is created" \
    test -f release-stream.lock || { echo "Missing release-stream.lock after install"; exit 1; }

  check "slt install -f release-stream.slt (with sibling lock)" \
    "$SLT" install -f release-stream.slt

  echo "<== done: 2.8 verify release-stream install flow"

  echo ""
  echo "==> 2.9 verify repeated slc-cli install keeps subpackages"

  check "slt install slc-cli" \
    "$SLT" install slc-cli

  check "slt install slc-cli again" \
    "$SLT" install slc-cli

  check_bash "slt locate slc-cli contains subpackages" '
    locate_slc_output="$("$SLT" locate slc-cli)"
    printf '%s\n' "$locate_slc_output"
    grep -q "Subpackages:" <<< "$locate_slc_output" || { echo "Missing subpackages for slc-cli after repeated install"; exit 1; }
  '

  echo ""
  echo "==> 2.10 test slt lock create for release-stream"

  check "download lock_create.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/lock_create.slt"

  check "slt lock create -f lock_create.slt" \
    "$SLT" lock create -f lock_create.slt

  check "slt install -f lock_create.slt" \
    "$SLT" install -f lock_create.slt

  echo "<== done: 2.10 test slt lock create for release-stream"
fi

# #3. test uninstall
if suite 3 "test uninstall"; then
  check "slt uninstall --all -f" \
    "$SLT" uninstall --all -f

  check_bash "slt locate --all (expect error: no packages found)" '
    set -uo pipefail
    set +e
    locate_output="$("$SLT" locate --all 2>&1)"
    locate_exit_code=$?
    set -e
    printf "%s\n" "$locate_output"
    if [[ $locate_exit_code -eq 0 ]]; then
      echo "Expected '\''slt locate --all'\'' to return error after uninstall, but it succeeded."
      echo "Actual output:"
      printf "%s\n" "$locate_output"
      exit 1
    fi
  '

  echo "<== done: 3. test uninstall"
fi

# #4. test zap installations
if suite 4 "verify zap installations"; then
  check "slt install zap" \
    "$SLT" install zap

  check "slt install zap" \
    "$SLT" install zap

  check_bash "slt install zap (cached, no download expected)" '
    set -euo pipefail
    zap_install_output="$("$SLT" install zap 2>&1)"
    printf "%s\n" "$zap_install_output"
    if grep -Fq "Package zap downloaded" <<< "$zap_install_output"; then
      echo "Unexpected download on repeat '\''slt install zap'\''."
      echo "Actual output:"
      printf "%s\n" "$zap_install_output"
      exit 1
    fi
  '

  echo "<== done: 4. verify zap installations"
fi

# #5. verify repeated slconf.lock slconf generation
if suite 5 "verify repeated slconf.lock slconf generation"; then
  check_bash "slt install -f slconf.slt" '
    set -euo pipefail
    "$SLT" install -f slconf.slt
    test -f autogen/slconf.slconf || { echo "Missing autogen/slconf.slconf after first slconf.lock install"; exit 1; }
    cp slconf.lock slconf_02.slt
  '

  check_bash "slt install -f slconf_02.slt" '
    set -euo pipefail
    "$SLT" install -f slconf_02.slt
    test -f autogen/slconf_02.slconf || { echo "Missing autogen/slconf_02.slconf"; exit 1; }
  '

  check_bash "compare autogen/slconf.slconf with autogen/slconf_02.slconf" '
    set -euo pipefail
    if ! cmp -s autogen/slconf_02.slconf autogen/slconf.slconf; then
      echo "autogen/slconf.slconf differs from autogen/slconf_02.slconf"
      diff -u autogen/slconf_02.slconf autogen/slconf.slconf || true
      exit 1
    fi
  '

  echo "<== done: 5. verify repeated slconf.lock slconf generation"
fi

# #6. release-stream and commands verification
if suite 6 "release-stream and commands verification"; then
  check "download release-stream.slt" \
    curl --ssl-revoke-best-effort -fLO "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/production/daily_test/release-stream.slt"

  check_bash "slt lock create -f release-stream.slt" '
    set -euo pipefail
    "$SLT" lock create -f release-stream.slt
    test -f release-stream.lock || { echo "Missing release-stream.lock after lock create"; exit 1; }
  '

  check "slt update -f release-stream.slt --force" \
    "$SLT" update -f release-stream.slt --force

  check "slt install -f release-stream.slt" \
    "$SLT" install -f release-stream.slt

  check_bash "slt pkg remove simplicity-sdk -f release-stream.slt --force" '
    set -euo pipefail
    "$SLT" pkg remove simplicity-sdk -f release-stream.slt --force
    if grep -q "simplicity-sdk" release-stream.slt; then
      echo "Expected simplicity-sdk to be removed from release-stream.slt"
      echo "Actual recipe:"
      cat release-stream.slt
      exit 1
    fi
  '

  check_bash "slt pkg add simplicity-sdk -f release-stream.slt --force" '
    set -euo pipefail
    "$SLT" pkg add simplicity-sdk -f release-stream.slt --force
    if ! grep -q "simplicity-sdk" release-stream.slt; then
      echo "Expected simplicity-sdk to be added to release-stream.slt"
      echo "Actual recipe:"
      cat release-stream.slt
      exit 1
    fi
  '

  # TODO: re-enable this test when we have have release-stream info in some manifest
  # check_bash "slt pkg upgrade -f release-stream.slt --force" '
  #   set -euo pipefail
  #   "$SLT" pkg upgrade -f release-stream.slt --force
  #   if ! grep -Eq "simplicity-sdk[[:space:]]*=[[:space:]]*\"~\"|simplicity-sdk[[:space:]]*=[[:space:]]*\{[^}]*version[[:space:]]*=[[:space:]]*\"~\"" release-stream.slt; then
  #     echo "Expected simplicity-sdk version \"~\" in release-stream.slt after pkg upgrade"
  #     echo "Actual recipe:"
  #     cat release-stream.slt
  #     exit 1
  #   fi
  # '

  check "slt install -f release-stream.slt" \
    "$SLT" install -f release-stream.slt

  echo "<== done: 6. release-stream and commands verification"
fi

# #7. installation
if suite 7 "installation"; then
  check_bash "install-1 path must not already exist" '
    set -euo pipefail
    install_root="$HOME/test/installation/install-1"
    if [[ -e "$install_root" ]]; then
      echo "$install_root already present; remove or rename it before testing"
      exit 1
    fi
  '

  # Suite 5 leaves user.slconf in CWD; installation checks need the global
  # catalog view, so locate here always uses --ignore-slconf.
  check_bash "slt locate --all --json (save baseline)" '
    set -euo pipefail
    baseline="${HOME}/.sanity_locate_all_before_installation.json"
    "$SLT" locate --all --json --ignore-slconf > "$baseline"
    test -s "$baseline" || {
      echo "Empty baseline from slt locate --all --json --ignore-slconf"
      exit 1
    }
  '

  check "slt settings installation set ~/test/installation/install-1" \
    "$SLT" settings installation set "$HOME/test/installation/install-1"

  check_bash "slt locate returns only slt-cli" '
    set -euo pipefail
    locate_output="$("$SLT" locate --ignore-slconf)"
    printf "%s\n" "$locate_output"
    grep -q "Id: slt-cli" <<< "$locate_output" || {
      echo "Missing slt-cli after switching to new installation"
      exit 1
    }
    id_count="$(grep -c '^[[:space:]]*Id:' <<< "$locate_output" || true)"
    if [[ "$id_count" -ne 1 ]]; then
      echo "Expected only slt-cli after new installation set, found ${id_count} Id entries"
      exit 1
    fi
  '

  check_bash "seed conan engine into install-1" '
    set -euo pipefail
    CONAN_ENGINE_VERSION="$("$SLT" --version 2>/dev/null | sed -n "s/^SLT version: //p" | tail -n1)"
    test -n "$CONAN_ENGINE_VERSION" || {
      echo "Could not parse SLT version from '\''$SLT --version'\''"
      exit 1
    }
    ENGINE_DIR="$HOME/test/installation/install-1/engines/conan"
    SRC_ENGINE_DIR="$HOME/.silabs/slt/engines/conan"
    test -d "$SRC_ENGINE_DIR" || {
      echo "Missing source conan engine dir: $SRC_ENGINE_DIR"
      exit 1
    }
    mkdir -p "$(dirname "$ENGINE_DIR")"
    rm -rf "$ENGINE_DIR"
    cp -a "$SRC_ENGINE_DIR" "$ENGINE_DIR"
    cat > "$HOME/test/installation/install-1/local.json" <<EOF
[
  {
    "id": "conan",
    "installerType": "archive",
    "version": "${CONAN_ENGINE_VERSION}",
    "path": "${ENGINE_DIR}",
    "hidden": true
  }
]
EOF
  '

  check "slt install sdm" \
    "$SLT" install sdm

  check "slt install ninja" \
    "$SLT" install ninja

  check_bash "slt locate contains sdm and ninja" '
    set -euo pipefail
    locate_output="$("$SLT" locate --ignore-slconf)"
    printf "%s\n" "$locate_output"
    grep -q "Id: sdm" <<< "$locate_output" || { echo "Missing sdm"; exit 1; }
    grep -q "Id: ninja" <<< "$locate_output" || { echo "Missing ninja"; exit 1; }
  '

  check "slt settings installation delete ~/test/installation/install-1 --force" \
    "$SLT" settings installation delete "$HOME/test/installation/install-1" --force

  check_bash "install-1 folder is gone" '
    set -euo pipefail
    install_dir="$HOME/test/installation/install-1"
    if [[ -e "$install_dir" ]]; then
      echo "Expected installation folder to be removed: $install_dir"
      ls -la "$install_dir" || true
      exit 1
    fi
  '

  check_bash "slt locate --all --json matches baseline from 7.1" '
    set -euo pipefail
    baseline="${HOME}/.sanity_locate_all_before_installation.json"
    locate_after="${HOME}/.sanity_locate_all_after_installation.json"
    "$SLT" locate --all --json --ignore-slconf > "$locate_after"
    if ! cmp -s "$baseline" "$locate_after"; then
      echo "locate --all --json --ignore-slconf after installation delete does not match baseline"
      echo "--- baseline (7.1) ---"
      cat "$baseline"
      echo "--- after delete (7.7) ---"
      cat "$locate_after"
      echo "--- diff ---"
      diff -u "$baseline" "$locate_after" || true
      exit 1
    fi
  '

  check_bash "clean up installation test artifacts" '
    set -euo pipefail
    rm -f "${HOME}/.sanity_locate_all_before_installation.json"
    rm -f "${HOME}/.sanity_locate_all_after_installation.json"
    rm -rf "${HOME}/test/installation/install-1"
  '

  echo "<== done: 7. installation"
fi

write_junit_report "$JUNIT_REPORT"

echo ""
echo "========================================"
if (( ${#FAILED_STEPS[@]} == 0 )); then
  echo "All sanity steps passed."
  exit 0
fi

echo "Failed sanity steps (${#FAILED_STEPS[@]}):"
for name in "${FAILED_STEPS[@]}"; do
  echo "  - $name"
done
echo "========================================"
exit 1
