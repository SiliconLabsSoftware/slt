#!/usr/bin/env bash
###############################################################################
# @file
# @brief Build SLT and its Conan engine and run sanity tests in an isolated home.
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

# Local equivalent of the Jenkins "SLT Sanity" stage.
#
# 1. Builds slt and conan_engine for the host OS/arch.
# 2. Points HOME / USERPROFILE at target/sanity so "~" is a throwaway home.
# 3. Populates ~/.silabs/slt/engines/conan with the engine binary, conan_engine.json,
#    slt-conan-config.zip and the Conan runtime.
# 4. Copies slt_cli/docs/sanity into target/sanity/tests and runs test_slt.sh
#    there against the built slt, so test output never touches tracked files.
#
# Usage: ./sanity-test.sh [-h|--help] [test_slt.sh args...]   (e.g. --goto 4, --junit out.xml)
#
# Environment:
#   SLT_CONAN_CONFIG  path to an slt-conan-config checkout (default: ../slt-conan-config)
#   CONAN_VERSION     Conan runtime version to download (default: 2.35.0)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SANITY_DIR="$ROOT/target/sanity"
ENGINE_DIR="$SANITY_DIR/.silabs/slt/engines/conan"
SANITY_SRC_DIR="$ROOT/slt_cli/docs/sanity"
SANITY_TEST_DIR="$SANITY_DIR/tests"

SLT_CONAN_CONFIG="${SLT_CONAN_CONFIG:-$ROOT/slt-conan-config}"
CONAN_VERSION="${CONAN_VERSION:-2.35.0}"
CONAN_RELEASE_BASE_URL="https://github.com/conan-io/conan/releases/download/$CONAN_VERSION"

log() { echo "==> $*"; }
die() { echo "sanity-test: $*" >&2; exit 1; }

usage() {
  cat <<EOF
Usage: $0 [-h|--help] [test_slt.sh args...]

Local equivalent of the Jenkins "SLT Sanity" stage. Builds slt and conan_engine
for this machine, sets up a throwaway home under target/sanity, and runs
slt_cli/docs/sanity/test_slt.sh against the built slt.

Steps:
  1. rm -rf target/sanity, then go build slt_cli -> target/sanity/slt and
     slt_engines/conan_engine -> target/sanity/.silabs/slt/engines/conan/conan_engine
  2. Populate the engine dir: conan_engine.json, slt-conan-config.zip (built from
     an slt-conan-config checkout), and the verified official Conan runtime
  3. export HOME and USERPROFILE to target/sanity and write .silabs/slt/local.json
  4. Copy slt_cli/docs/sanity to target/sanity/tests, then
     cd target/sanity/tests && bash test_slt.sh -s <slt> --home target/sanity [args...]
     Downloaded recipes, .lock files, autogen/ output and the JUnit report stay
     in target/sanity/tests, so the tracked slt_cli/docs/sanity is never modified.

Options:
  -h, --help        Show this help and exit.
  <anything else>   Passed through to test_slt.sh, for example:
                      --goto <n>       start at major step n (1-6)
                      --junit <path>   write the JUnit report to <path>; relative
                                       paths resolve inside target/sanity/tests
                                       (default: target/sanity/tests/sanity-report.xml)
                    Run 'bash slt_cli/docs/sanity/test_slt.sh --help' for the full list.

Environment:
  SLT_CONAN_CONFIG  Path to an slt-conan-config checkout.
                    Default: $ROOT/slt-conan-config
  CONAN_VERSION     Conan runtime version to download. Default: 2.35.0

Paths:
  Sanity home       $ROOT/target/sanity
  Engine dir        $ROOT/target/sanity/.silabs/slt/engines/conan
  Test workspace    $ROOT/target/sanity/tests
  Conan download    $CONAN_RELEASE_BASE_URL

Requires: go, zip, curl, tar, sha256sum or shasum (and unzip on Windows).
Exit status is that of test_slt.sh.
EOF
}

case "${1:-}" in
  -h|--help)
    usage
    exit 0
    ;;
esac

# ---------------------------------------------------------------------------
# Host detection
# ---------------------------------------------------------------------------
HOST_OS="$(uname -s)"
HOST_ARCH="$(uname -m)"
EXE_SUFFIX=""
case "$HOST_OS" in
  Darwin)
    case "$HOST_ARCH" in
      arm64|aarch64) CONAN_ARCHIVE="conan-${CONAN_VERSION}-macos-arm64.tgz" ;;
      x86_64)        CONAN_ARCHIVE="conan-${CONAN_VERSION}-macos-x86_64.tgz" ;;
      *) die "unsupported macOS arch: $HOST_ARCH" ;;
    esac
    ;;
  Linux)
    case "$HOST_ARCH" in
      arm64|aarch64) CONAN_ARCHIVE="conan-${CONAN_VERSION}-linux-aarch64.tgz" ;;
      x86_64)        CONAN_ARCHIVE="conan-${CONAN_VERSION}-linux-x86_64.tgz" ;;
      *) die "unsupported Linux arch: $HOST_ARCH" ;;
    esac
    ;;
  MINGW*|MSYS*|CYGWIN*|Windows_NT)
    CONAN_ARCHIVE="conan-${CONAN_VERSION}-windows-x86_64.zip"
    EXE_SUFFIX=".exe"
    ;;
  *) die "unsupported OS: $HOST_OS" ;;
esac

case "$CONAN_ARCHIVE" in
  conan-2.35.0-linux-x86_64.tgz)
    CONAN_SHA256="686271a6d00cf0f37673c93682d4ef87bbb0c5107997124c24dca912494ef520"
    ;;
  conan-2.35.0-linux-aarch64.tgz)
    CONAN_SHA256="d32c3e4d69fa7f300c1a2e45ee0def12b4fac4b4d8e1d7aa8ad6a4e767230305"
    ;;
  conan-2.35.0-macos-x86_64.tgz)
    CONAN_SHA256="d792ffb48f2f0a4352fd5c2e1bc8366473e3743d173c219977d22ac1e7dbdda3"
    ;;
  conan-2.35.0-macos-arm64.tgz)
    CONAN_SHA256="659ba5be052b8b94ba18d46d841d0965e3de324511b6f27f4c1afae77df7381f"
    ;;
  conan-2.35.0-windows-x86_64.zip)
    CONAN_SHA256="f2d5b4a5d8c4b38422f8c312fe2776b32adcbb4a8f65c6e571ce741760fd7d4d"
    ;;
  *) die "no pinned SHA-256 for Conan runtime: $CONAN_ARCHIVE" ;;
esac

SLT_BIN="$SANITY_DIR/slt${EXE_SUFFIX}"
CONAN_ENGINE_BIN="$ENGINE_DIR/conan_engine${EXE_SUFFIX}"

# ---------------------------------------------------------------------------
# Preconditions
# ---------------------------------------------------------------------------
command -v go >/dev/null 2>&1 || die "go not found on PATH"
command -v zip >/dev/null 2>&1 || die "zip not found on PATH"
command -v curl >/dev/null 2>&1 || die "curl not found on PATH"
if ! command -v sha256sum >/dev/null 2>&1 &&
   ! command -v shasum >/dev/null 2>&1; then
  die "sha256sum or shasum not found on PATH"
fi
if [[ ! -d "$SLT_CONAN_CONFIG" ]]; then
  die "slt-conan-config checkout not found at '$SLT_CONAN_CONFIG' (set SLT_CONAN_CONFIG to override)"
fi
if [[ ! -f "$SANITY_SRC_DIR/test_slt.sh" ]]; then
  die "test_slt.sh not found at $SANITY_SRC_DIR"
fi

# ---------------------------------------------------------------------------
# 1. Clean and build
# ---------------------------------------------------------------------------
log "Cleaning $SANITY_DIR"
rm -rf "$SANITY_DIR"
mkdir -p "$ENGINE_DIR"

log "Building slt -> $SLT_BIN"
go build -C "$ROOT/slt_cli" -buildvcs=false -o "$SLT_BIN"

log "Building conan_engine -> $CONAN_ENGINE_BIN"
go build -C "$ROOT/slt_engines/conan_engine" -buildvcs=false -o "$CONAN_ENGINE_BIN"

# ---------------------------------------------------------------------------
# 2. Populate the engine dir
# ---------------------------------------------------------------------------
log "Copying conan_engine.json"
cp "$ROOT/slt_engines/conan_engine/conan_engine.json" "$ENGINE_DIR/"

log "Creating slt-conan-config.zip from $SLT_CONAN_CONFIG"
CONFIG_STAGE="$(mktemp -d)"
trap 'rm -rf "$CONFIG_STAGE"' EXIT
# Mirror the Jenkins zip step: exclude dotfiles and extensions/plugins/**, and
# add a .timestamp sidecar for every config file.
CONFIG_TIMESTAMP="$(date +%Y%m%d%H%M%S)"
(
  cd "$SLT_CONAN_CONFIG"
  find . -type f \
    ! -path '*/.*' \
    ! -path './extensions/plugins/*' \
    -print0
) | while IFS= read -r -d '' rel; do
  mkdir -p "$CONFIG_STAGE/$(dirname "$rel")"
  cp "$SLT_CONAN_CONFIG/$rel" "$CONFIG_STAGE/$rel"
  echo "$CONFIG_TIMESTAMP" > "$CONFIG_STAGE/$rel.timestamp"
done
( cd "$CONFIG_STAGE" && zip -qr "$ENGINE_DIR/slt-conan-config.zip" . )
rm -rf "$CONFIG_STAGE"
trap - EXIT

log "Downloading Conan runtime: $CONAN_ARCHIVE"
CONAN_DOWNLOAD="$SANITY_DIR/$CONAN_ARCHIVE"
curl -fsSL "$CONAN_RELEASE_BASE_URL/$CONAN_ARCHIVE" --output "$CONAN_DOWNLOAD"

if command -v sha256sum >/dev/null 2>&1; then
  CONAN_ACTUAL_SHA256="$(sha256sum "$CONAN_DOWNLOAD" | awk '{print $1}')"
else
  CONAN_ACTUAL_SHA256="$(shasum -a 256 "$CONAN_DOWNLOAD" | awk '{print $1}')"
fi
if [[ "$CONAN_ACTUAL_SHA256" != "$CONAN_SHA256" ]]; then
  rm -f "$CONAN_DOWNLOAD"
  die "SHA-256 mismatch for $CONAN_ARCHIVE: expected $CONAN_SHA256, got $CONAN_ACTUAL_SHA256"
fi

log "Extracting Conan runtime -> $ENGINE_DIR/conan"
if [[ "$CONAN_ARCHIVE" == *.zip ]]; then
  command -v unzip >/dev/null 2>&1 || die "unzip not found on PATH"
  unzip -q -o "$CONAN_DOWNLOAD" -d "$ENGINE_DIR/conan"
else
  # The tgz unpacks to bin/; Jenkins renames it to conan/.
  tar -xf "$CONAN_DOWNLOAD" -C "$ENGINE_DIR"
  if [[ -d "$ENGINE_DIR/bin" ]]; then
    mv "$ENGINE_DIR/bin" "$ENGINE_DIR/conan"
  fi
fi
rm -f "$CONAN_DOWNLOAD"
[[ -d "$ENGINE_DIR/conan" ]] || die "Conan runtime did not unpack to $ENGINE_DIR/conan"

chmod 755 "$CONAN_ENGINE_BIN"
chmod -R 755 "$ENGINE_DIR/conan"

# ---------------------------------------------------------------------------
# 3. Point ~ at target/sanity and register the engine
# ---------------------------------------------------------------------------
export HOME="$SANITY_DIR"
export USERPROFILE="$SANITY_DIR"

CONAN_ENGINE_VERSION="$("$CONAN_ENGINE_BIN" --version 2>/dev/null | sed -n 's/^version: //p' | tail -n1)"
[[ -n "$CONAN_ENGINE_VERSION" ]] || die "could not parse conan_engine version from '$CONAN_ENGINE_BIN --version'"
SLT_VERSION="$("$SLT_BIN" --version 2>/dev/null | sed -n 's/^SLT version: //p' | tail -n1)"
[[ -n "$SLT_VERSION" ]] || die "could not parse SLT version from '$SLT_BIN --version'"

log "SLT version: $SLT_VERSION"
log "conan_engine version: $CONAN_ENGINE_VERSION"

cat > "$SANITY_DIR/.silabs/slt/local.json" <<EOF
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

# Linux shortcut creation writes $HOME/Desktop/*.desktop; make sure it exists.
mkdir -p "$SANITY_DIR/Desktop"

log "Sanity home: $SANITY_DIR"
ls -la "$ENGINE_DIR"

# ---------------------------------------------------------------------------
# 4. Run the sanity suite
# ---------------------------------------------------------------------------
log "Copying $SANITY_SRC_DIR -> $SANITY_TEST_DIR"
mkdir -p "$SANITY_TEST_DIR"
cp -R "$SANITY_SRC_DIR/." "$SANITY_TEST_DIR/"

log "Running test_slt.sh in $SANITY_TEST_DIR"
cd "$SANITY_TEST_DIR"
exec bash test_slt.sh -s "$SLT_BIN" --home "$SANITY_DIR" "$@"
