#!/usr/bin/env python3
###############################################################################
# @file
# @brief Build SLT, package releases and run tests and coverage checks.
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

import argparse
import datetime
import hashlib
import json
import os
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile
import urllib.parse
import urllib.request
import zipfile
from dataclasses import dataclass
from pathlib import Path
from typing import Dict, Iterable, List, Optional, Sequence, Set, Tuple

# require Go 1.27+ to fix macOS DWARF linker failure
MIN_GO_VERSION = (1, 27)
PROJECTS_DIR_NAME = "projects"
BUILD_ARTIFACTS_DIR = "target"
BUILD_BINARY_SUBDIR = "bin"
BUILD_TEST_SUBDIR = "test"
BUILD_RELEASE_SUBDIR = "release"
FRONTEND_DIR = "slt_gui"
FRONTEND_OUTPUT_DIR = Path("slt_web_server") / "daemon" / "public"
FRONTEND_MARKER = "index.html"
APP_DIR = "slt_app"
CONAN_VERSION = "2.35.0"
CONAN_RELEASE_BASE_URL = (
    f"https://github.com/conan-io/conan/releases/download/{CONAN_VERSION}"
)
DEFAULT_ARTIFACTORY_URL = "https://artifactory-local.silabs.net/artifactory/"
DEFAULT_ARTIFACTORY_BASE = "studio-generic-development/gh-slt"
LOCAL_COVERAGE_MINIMUM_PERCENT = 90.0
CHANGED_LINE_COVERAGE_WAIVER = 10
SONAR_PROPERTIES_FILE = "sonar-project.properties"
SONAR_EXCLUSIONS_KEY = "sonar.exclusions"
COVERAGE_MODULE_PREFIX = "slt/"
FILTERED_COVERAGE_NAME = "coverage.filtered.out"
GO_COVERAGE_NAME = "coverage.out"
GO_JUNIT_NAME = "junit.xml"
GO_TEST_JSON_NAME = "go-test.json"
FRONTEND_COVERAGE_NAME = "lcov.info"
FRONTEND_JUNIT_NAME = "junit.xml"
APP_JUNIT_NAME = "junit.xml"
_COVERAGE_TOTAL = re.compile(
    r"^total:\s+\(statements\)\s+([0-9]+(?:\.[0-9]+)?)%\s*$"
)
_COVERAGE_STATEMENT = re.compile(
    r"^(?P<path>.+):\d+\.\d+,\d+\.\d+ \d+ \d+$"
)
_COVERAGE_BLOCK = re.compile(
    r"^(?P<path>.+):(?P<start>\d+)\.\d+,(?P<end>\d+)\.\d+ \d+ (?P<count>\d+)$"
)
_DIFF_HUNK = re.compile(
    r"^@@ -\d+(?:,(?P<old_count>\d+))? "
    r"\+(?P<start>\d+)(?:,(?P<new_count>\d+))? @@"
)

RELEASE_TARGETS = {
    "linux": (
        (
            "linux",
            "amd64",
            f"conan-{CONAN_VERSION}-linux-x86_64.tgz",
            "686271a6d00cf0f37673c93682d4ef87bbb0c5107997124c24dca912494ef520",
        ),
        (
            "linux",
            "arm64",
            f"conan-{CONAN_VERSION}-linux-aarch64.tgz",
            "d32c3e4d69fa7f300c1a2e45ee0def12b4fac4b4d8e1d7aa8ad6a4e767230305",
        ),
    ),
    "darwin": (
        (
            "darwin",
            "amd64",
            f"conan-{CONAN_VERSION}-macos-x86_64.tgz",
            "d792ffb48f2f0a4352fd5c2e1bc8366473e3743d173c219977d22ac1e7dbdda3",
        ),
        (
            "darwin",
            "arm64",
            f"conan-{CONAN_VERSION}-macos-arm64.tgz",
            "659ba5be052b8b94ba18d46d841d0965e3de324511b6f27f4c1afae77df7381f",
        ),
    ),
    "windows": (
        (
            "windows",
            "amd64",
            f"conan-{CONAN_VERSION}-windows-x86_64.zip",
            "f2d5b4a5d8c4b38422f8c312fe2776b32adcbb4a8f65c6e571ce741760fd7d4d",
        ),
    ),
}


@dataclass(frozen=True)
class BuildTarget:
    module_path: Path
    binary_name: str


@dataclass(frozen=True)
class CoverageBlock:
    path: str
    start_line: int
    end_line: int
    count: int


@dataclass(frozen=True)
class ChangedLineCoverage:
    go_line_count: int
    executable: int
    covered: int
    uncovered: Tuple[str, ...]


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Build and test the SLT Go workspace."
    )
    parser.add_argument(
        "--test",
        action="store_true",
        help=(
            "Run tests and write a coverage profile. Without --test-go-only or --location "
            "tests every module in go.work and applies the coverage gates."
        ),
    )
    parser.add_argument(
        "--test-go-only",
        action="store_true",
        help=(
            "Run only Go tests for every module in go.work and enforce "
            "the Go coverage gate."
        ),
    )
    parser.add_argument(
        "--location",
        help=(
            "With --test, test only this directory under projects/ and its "
            "subpackages. Example: slt_core/commands. Coverage gates are skipped."
        ),
    )
    parser.add_argument(
        "--go-bin",
        default="go",
        help="Path to the Go binary (default: go from PATH).",
    )
    parser.add_argument(
        "--npm-bin",
        default="npm",
        help="Path to the npm binary (default: npm from PATH).",
    )
    parser.add_argument(
        "--node-bin",
        default="node",
        help="Path to the Node.js binary (default: node from PATH).",
    )
    parser.add_argument(
        "--go-junit-bin",
        help=(
            "Path to go-junit-report. With --test or --test-go-only, writes "
            "Go JUnit and JSON reports for CI."
        ),
    )
    parser.add_argument(
        "--coverage-base",
        help=(
            "Branch or commit for the local changed-line coverage gate. "
            "Requires --test. Defaults to the remote configured for local "
            "main (branch.main.remote), then that remote's HEAD, then "
            "<remote>/main. Do not pass master."
        ),
    )
    parser.add_argument(
        "--release",
        action="store_true",
        help="Build and package release artifacts for the current operating system.",
    )
    parser.add_argument(
        "--site-only",
        action="store_true",
        help="Generate site.json from release archives without building.",
    )
    parser.add_argument(
        "--sonar",
        action="store_true",
        help="Scan the Go and GUI projects and wait for both quality gates.",
    )
    parser.add_argument(
        "--sonar-bin",
        default="sonar-scanner-npm",
        help=(
            "Path to the Sonar scanner "
            "(default: sonar-scanner-npm from PATH)."
        ),
    )
    parser.add_argument(
        "--projects-root",
        type=Path,
        help=(
            "Projects source root to build or scan "
            "(defaults to <repository>/projects)."
        ),
    )
    parser.add_argument(
        "--sonar-reports-root",
        type=Path,
        action="append",
        help=(
            "Normalized Sonar report root. Repeat once per operating system; "
            "the first root must also contain frontend reports "
            "(defaults to <projects-root>/target/test)."
        ),
    )
    parser.add_argument(
        "--sonar-settings-root",
        type=Path,
        help=(
            "Trusted Sonar settings root "
            "(defaults to <projects-root>)."
        ),
    )
    parser.add_argument(
        "--build-number",
        default=os.environ.get("GITHUB_RUN_NUMBER"),
        help="Build number appended to build.verison (defaults to GITHUB_RUN_NUMBER).",
    )
    parser.add_argument(
        "--unstable-site-root",
        help=(
            "URL, or path below ARTIFACTORY_URL/ARTIFACTORY_BASE, containing "
            "the release archives."
        ),
    )
    args = parser.parse_args()

    if args.go_junit_bin and not (args.test or args.test_go_only):
        parser.error("--go-junit-bin requires --test or --test-go-only")
    if args.location and not args.test:
        parser.error("--location requires --test")
    if args.coverage_base and not args.test:
        parser.error("--coverage-base requires --test")
    if args.coverage_base and args.go_junit_bin:
        parser.error("--coverage-base cannot be used with --go-junit-bin")
    if args.location and args.coverage_base:
        parser.error("--location cannot be used with --coverage-base")
    modes = (
        args.test,
        args.test_go_only,
        args.release,
        args.site_only,
        args.sonar,
    )
    if sum(bool(value) for value in modes) > 1:
        parser.error(
            "--test, --test-go-only, --release, --site-only, and --sonar "
            "are mutually exclusive"
        )
    if args.site_only and not args.unstable_site_root:
        parser.error("--site-only requires --unstable-site-root")

    repo_root = Path(__file__).resolve().parent
    projects_root = (
        args.projects_root.resolve()
        if args.projects_root
        else repo_root / PROJECTS_DIR_NAME
    )
    validate_projects_root(projects_root)

    if args.site_only:
        generate_site(
            projects_root / BUILD_ARTIFACTS_DIR / BUILD_RELEASE_SUBDIR,
            release_version(projects_root, args.build_number),
            site_root_url(args.unstable_site_root),
        )
        return 0

    if args.sonar:
        reports_roots = (
            [root.resolve() for root in args.sonar_reports_root]
            if args.sonar_reports_root
            else None
        )
        settings_root = (
            args.sonar_settings_root.resolve()
            if args.sonar_settings_root
            else None
        )
        return run_sonar_scans(
            projects_root,
            args.sonar_bin,
            reports_roots=reports_roots,
            settings_root=settings_root,
        )

    validate_go_version(args.go_bin)

    if args.test_go_only:
        return run_tests(projects_root, args.go_bin, args.go_junit_bin)

    if args.test:
        return run_all_tests(
            projects_root,
            args.go_bin,
            args.npm_bin,
            args.node_bin,
            args.go_junit_bin,
            args.coverage_base,
        )

    frontend_exit_code = ensure_frontend(projects_root, args.npm_bin)
    if frontend_exit_code != 0:
        print("FAILURE")
        return frontend_exit_code
    if args.test:
        return run_tests(
            projects_root,
            args.go_bin,
            args.go_junit_bin,
            args.coverage_base,
            args.location,
        )

    if args.release:
        exit_code = run_release(projects_root, args.go_bin, args.build_number)
        if exit_code == 0 and args.unstable_site_root:
            generate_site(
                projects_root / BUILD_ARTIFACTS_DIR / BUILD_RELEASE_SUBDIR,
                release_version(projects_root, args.build_number),
                site_root_url(args.unstable_site_root),
            )
        return exit_code
    return run_build(projects_root, args.go_bin)


def validate_go_version(go_bin: str) -> None:
    result = subprocess.check_output([go_bin, "env", "GOVERSION"], text=True).strip()
    if not result:
        raise ValueError(f"failed to get Go version: {result}")
    match = re.match(r"go(\d+\.\d+\.\d+)", result)
    if not match:
        raise ValueError(f"failed to parse Go version: {result}")
    version_tuple = tuple(int(part) for part in match.group(1).split("."))
    if version_tuple[:2] < MIN_GO_VERSION:
        raise ValueError(f"Go version {version_tuple} is less than minimum required version {MIN_GO_VERSION}: {result}")

def validate_projects_root(projects_root: Path) -> None:
    if not projects_root.is_dir():
        raise ValueError(f"projects directory not found: {projects_root}")
    if not (projects_root / "go.work").is_file():
        raise ValueError(f"Go workspace not found: {projects_root / 'go.work'}")


def ensure_frontend(projects_root: Path, npm_bin: str) -> int:
    frontend_root = projects_root / FRONTEND_DIR
    frontend_output = projects_root / FRONTEND_OUTPUT_DIR
    frontend_marker = frontend_output / FRONTEND_MARKER

    if frontend_marker.is_file():
        print(f"Frontend: {frontend_output}", flush=True)
        return 0
    if not (frontend_root / "package.json").is_file():
        raise ValueError(f"frontend package not found: {frontend_root}")

    resolved_npm_bin = shutil.which(npm_bin)
    if resolved_npm_bin is None:
        raise ValueError(
            f"npm binary not found: {npm_bin}; install Node.js or use --npm-bin"
        )

    print("Frontend output is missing; installing dependencies...", flush=True)
    exit_code = run_streaming([resolved_npm_bin, "ci"], frontend_root)
    if exit_code != 0:
        return exit_code

    print("Building frontend...", flush=True)
    exit_code = build_frontend(
        resolved_npm_bin, frontend_root, frontend_output
    )
    if exit_code != 0:
        return exit_code
    if not frontend_marker.is_file():
        raise ValueError(
            f"frontend build did not create required file: {frontend_marker}"
        )

    print(f"Frontend: {frontend_output}", flush=True)
    return 0


def run_all_tests(
    projects_root: Path,
    go_bin: str,
    npm_bin: str,
    node_bin: str,
    go_junit_bin: Optional[str],
    coverage_base: Optional[str] = None,
) -> int:
    output_root = projects_root / BUILD_ARTIFACTS_DIR / BUILD_TEST_SUBDIR
    reset_directory(output_root)
    remove_path(projects_root / BUILD_ARTIFACTS_DIR / "test_data")

    frontend_code = run_frontend_tests(projects_root, npm_bin, output_root)
    if frontend_code != 0:
        print("FAILURE")
        return frontend_code

    app_code = run_app_tests(projects_root, node_bin, output_root)
    if app_code != 0:
        print("FAILURE")
        return app_code

    return run_tests(
        projects_root,
        go_bin,
        go_junit_bin,
        coverage_base,
        reset_output=False,
        reset_test_data=False,
    )


def run_frontend_tests(
    projects_root: Path, npm_bin: str, output_root: Path
) -> int:
    frontend_root = projects_root / FRONTEND_DIR
    resolved_npm = require_executable(npm_bin, "npm")

    print("Installing frontend dependencies...", flush=True)
    exit_code = run_streaming([resolved_npm, "ci"], frontend_root)
    if exit_code != 0:
        return exit_code

    print("Building frontend...", flush=True)
    exit_code = build_frontend(
        resolved_npm,
        frontend_root,
        projects_root / FRONTEND_OUTPUT_DIR,
    )
    if exit_code != 0:
        return exit_code

    print("Testing frontend...", flush=True)
    exit_code = run_streaming(
        [resolved_npm, "run", "test:unit:ci"], frontend_root
    )
    if exit_code != 0:
        return exit_code

    source_junit = frontend_root / "junit-report.xml"
    source_coverage = frontend_root / "coverage" / FRONTEND_COVERAGE_NAME
    frontend_reports = output_root / "frontend"
    require_report(source_junit, "frontend JUnit")
    require_report(source_coverage, "frontend LCOV")
    frontend_reports.mkdir(parents=True, exist_ok=True)
    shutil.move(source_junit, frontend_reports / FRONTEND_JUNIT_NAME)
    shutil.copy2(source_coverage, frontend_reports / FRONTEND_COVERAGE_NAME)
    print(f"Frontend JUnit: {frontend_reports / FRONTEND_JUNIT_NAME}")
    print(f"Frontend coverage: {frontend_reports / FRONTEND_COVERAGE_NAME}")
    return 0


def build_frontend(
    npm_bin: str, frontend_root: Path, frontend_output: Path
) -> int:
    ignore_path = frontend_output / ".gitignore"
    ignore_content = ignore_path.read_bytes() if ignore_path.is_file() else None
    try:
        return run_streaming([npm_bin, "run", "build"], frontend_root)
    finally:
        if ignore_content is not None:
            frontend_output.mkdir(parents=True, exist_ok=True)
            ignore_path.write_bytes(ignore_content)


def run_app_tests(
    projects_root: Path,
    node_bin: str,
    output_root: Path,
) -> int:
    app_root = projects_root / APP_DIR
    resolved_node = require_executable(node_bin, "node")
    # The Node test imports only repository-local modules. Avoid installing
    # Electron here: its postinstall download is packaging work, not a unit
    # test dependency, and would make public validation depend on a large
    # external binary download.

    app_reports = output_root / "app"
    app_reports.mkdir(parents=True, exist_ok=True)
    junit_path = app_reports / APP_JUNIT_NAME
    print("Testing desktop app...", flush=True)
    exit_code = run_to_file(
        [
            resolved_node,
            "--test",
            "--test-reporter=junit",
            "test/native-directory-dialog.test.js",
        ],
        app_root,
        junit_path,
    )
    if exit_code != 0:
        return exit_code
    require_report(junit_path, "desktop app JUnit")
    print(f"Desktop app JUnit: {junit_path}")
    return 0


def build_targets(projects_root: Path) -> List[BuildTarget]:
    targets = [
        BuildTarget(Path("slt_cli"), "slt"),
        BuildTarget(Path("slt_utils"), "slt_utils"),
    ]

    engines_root = projects_root / "slt_engines"
    for main_file in sorted(engines_root.glob("*/main.go")):
        targets.append(
            BuildTarget(
                main_file.parent.relative_to(projects_root),
                main_file.parent.name,
            )
        )
    return targets


def run_build(projects_root: Path, go_bin: str) -> int:
    output_root = projects_root / BUILD_ARTIFACTS_DIR / BUILD_BINARY_SUBDIR
    reset_directory(output_root)

    for target in build_targets(projects_root):
        binary_name = target.binary_name
        if os.name == "nt":
            binary_name += ".exe"
        output_path = output_root / binary_name
        command = [
            go_bin,
            "build",
            "-buildvcs=false",
            "-o",
            os.fspath(output_path),
            directory_package_pattern(target.module_path),
        ]
        print(f"Building {target.binary_name}...")
        exit_code = run_streaming(command, projects_root)
        if exit_code != 0:
            print("FAILURE")
            return exit_code
        print(f"Binary: {output_path}")

    print("SUCCESS")
    return 0


def current_release_os() -> str:
    if sys.platform.startswith("linux"):
        return "linux"
    if sys.platform == "darwin":
        return "darwin"
    if os.name == "nt":
        return "windows"
    raise ValueError(f"unsupported release operating system: {sys.platform}")


def release_version(projects_root: Path, build_number: Optional[str]) -> str:
    properties_path = projects_root / "build.properties"
    version = None
    for line in properties_path.read_text(encoding="utf-8").splitlines():
        key, separator, value = line.partition("=")
        if separator and key.strip() == "build.verison":
            version = value.strip()
            break
    if not version:
        raise ValueError(f"build.verison not found in {properties_path}")
    return f"{version}-{build_number}" if build_number else version


def conan_config_timestamp() -> str:
    now = datetime.datetime.now()
    # Jenkins uses yyyyMMddHHmmss followed by a nine-digit fractional field.
    return now.strftime("%Y%m%d%H%M%S%f") + "000"


def run_release(
    projects_root: Path, go_bin: str, build_number: Optional[str] = None
) -> int:
    release_os = current_release_os()
    output_root = projects_root / BUILD_ARTIFACTS_DIR / BUILD_RELEASE_SUBDIR
    build_root = projects_root / BUILD_ARTIFACTS_DIR / "release-build" / release_os
    reset_directory(output_root)
    reset_directory(build_root)

    version = release_version(projects_root, build_number)
    config_timestamp = conan_config_timestamp()
    print(f"Building {release_os} release {version}...", flush=True)

    for (
        goos,
        goarch,
        conan_install_archive,
        conan_install_sha256,
    ) in RELEASE_TARGETS[release_os]:
        target_root = build_root / goarch
        target_root.mkdir(parents=True, exist_ok=True)
        executable_suffix = ".exe" if goos == "windows" else ""
        slt_binary = target_root / f"slt{executable_suffix}"
        conan_binary = target_root / f"conan_engine{executable_suffix}"

        exit_code = build_go_release_binary(
            projects_root,
            go_bin,
            Path("slt_cli"),
            slt_binary,
            goos,
            goarch,
            [f"slt/slt_cli/cmd.sltVersion={version}"],
        )
        if exit_code != 0:
            return exit_code
        exit_code = build_go_release_binary(
            projects_root,
            go_bin,
            Path("slt_engines") / "conan_engine",
            conan_binary,
            goos,
            goarch,
            [
                f"slt/slt_engines/conan_engine/cmd.version={version}",
                (
                    "slt/slt_engines/conan_engine/cmd."
                    f"conanConfigFilesTimestamp={config_timestamp}"
                ),
            ],
        )
        if exit_code != 0:
            return exit_code

        create_single_file_zip(
            output_root / f"slt-cli_{goos}_{goarch}.zip",
            slt_binary,
            slt_binary.name,
            executable=goos != "windows",
        )
        create_conan_engine_archive(
            projects_root,
            output_root,
            conan_binary,
            goos,
            goarch,
            conan_install_archive,
            conan_install_sha256,
            config_timestamp,
        )

    print(f"Release artifacts: {output_root}")
    print("SUCCESS")
    return 0


def build_go_release_binary(
    projects_root: Path,
    go_bin: str,
    module_path: Path,
    output_path: Path,
    goos: str,
    goarch: str,
    linker_values: Iterable[str],
) -> int:
    env = os.environ.copy()
    env.update({"GOOS": goos, "GOARCH": goarch, "CGO_ENABLED": "0"})
    ldflags = " ".join(f"-X {value}" for value in linker_values)
    command = [
        go_bin,
        "build",
        "-buildvcs=false",
        "-ldflags",
        ldflags,
        "-o",
        os.fspath(output_path),
        directory_package_pattern(module_path),
    ]
    print(f"Building {module_path.name} for {goos}/{goarch}...", flush=True)
    exit_code = run_streaming(command, projects_root, env)
    if exit_code != 0:
        print("FAILURE")
    return exit_code


def create_single_file_zip(
    archive_path: Path, source_path: Path, archive_name: str, executable: bool
) -> None:
    archive_path.parent.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(
        archive_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9
    ) as archive:
        add_file_to_zip(
            archive, source_path, archive_name, 0o755 if executable else 0o644
        )
    print(f"Archive: {archive_path}")


def create_conan_config_zip(
    config_root: Path, destination: Path, timestamp: str
) -> None:
    if not config_root.is_dir():
        raise ValueError(f"Conan configuration directory not found: {config_root}")
    with zipfile.ZipFile(
        destination, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9
    ) as archive:
        for source in sorted(config_root.rglob("*")):
            if not source.is_file():
                continue
            relative = source.relative_to(config_root)
            if ".git" in relative.parts:
                continue
            if relative.parts[:2] == ("extensions", "plugins"):
                continue
            archive_name = relative.as_posix()
            add_file_to_zip(archive, source, archive_name, 0o644)
            add_bytes_to_zip(
                archive,
                f"{archive_name}.timestamp",
                timestamp.encode("utf-8"),
                0o644,
            )


def create_conan_engine_archive(
    projects_root: Path,
    output_root: Path,
    conan_binary: Path,
    goos: str,
    goarch: str,
    conan_install_archive: str,
    conan_install_sha256: str,
    timestamp: str,
) -> Path:
    archive_name = f"conan_engine_{goos}_{goarch}.zip"
    archive_path = output_root / archive_name
    downloads_root = projects_root / BUILD_ARTIFACTS_DIR / "downloads"
    downloads_root.mkdir(parents=True, exist_ok=True)
    download_path = downloads_root / conan_install_archive
    if not download_path.is_file():
        download_file(
            f"{CONAN_RELEASE_BASE_URL}/{conan_install_archive}", download_path
        )
    verify_file_sha256(download_path, conan_install_sha256)

    with tempfile.TemporaryDirectory(
        prefix=f"conan-{goos}-{goarch}-",
        dir=projects_root / BUILD_ARTIFACTS_DIR,
    ) as temp_dir:
        resources_root = Path(temp_dir)
        conan_root = resources_root / "conan"
        extract_conan_install(download_path, conan_root)
        shutil.copy2(
            projects_root / "slt_engines" / "conan_engine" / "conan_engine.json",
            resources_root / "conan_engine.json",
        )
        shutil.copy2(conan_binary, resources_root / conan_binary.name)
        create_conan_config_zip(
            projects_root / "slt-conan-config",
            resources_root / "slt-conan-config.zip",
            timestamp,
        )
        create_directory_zip(
            archive_path,
            resources_root,
            executable_names={conan_binary.name},
            executable_trees={"conan"} if goos != "windows" else set(),
        )

    digest = file_sha256(archive_path)
    checksum_path = archive_path.with_name(archive_path.name + ".sha256")
    checksum_path.write_text(digest + "\n", encoding="ascii")
    print(f"Archive: {archive_path}")
    print(f"Checksum: {checksum_path}")
    return archive_path


def download_file(url: str, destination: Path) -> None:
    print(f"Downloading {url}...", flush=True)
    request = urllib.request.Request(url, headers={"User-Agent": "slt-build"})
    partial = destination.with_name(destination.name + ".part")
    partial.unlink(missing_ok=True)
    try:
        with urllib.request.urlopen(request) as response, partial.open("wb") as output:
            shutil.copyfileobj(response, output)
        partial.replace(destination)
    finally:
        partial.unlink(missing_ok=True)


def file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as source:
        for chunk in iter(lambda: source.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def verify_file_sha256(path: Path, expected: str) -> None:
    actual = file_sha256(path)
    if actual == expected:
        return
    path.unlink(missing_ok=True)
    raise ValueError(
        f"SHA-256 mismatch for {path.name}: expected {expected}, got {actual}"
    )


def extract_conan_install(archive_path: Path, destination: Path) -> None:
    with tempfile.TemporaryDirectory(prefix="extract-", dir=archive_path.parent) as tmp:
        extract_root = Path(tmp)
        if archive_path.suffix == ".zip":
            with zipfile.ZipFile(archive_path) as archive:
                safe_extract_zip(archive, extract_root)
            destination.mkdir(parents=True)
            for child in extract_root.iterdir():
                shutil.move(os.fspath(child), destination / child.name)
            return

        with tarfile.open(archive_path, "r:*") as archive:
            safe_extract_tar(archive, extract_root)
        source = extract_root / "bin"
        if not source.is_dir():
            raise ValueError(f"Conan archive does not contain bin/: {archive_path}")
        shutil.move(os.fspath(source), destination)


def safe_extract_zip(archive: zipfile.ZipFile, destination: Path) -> None:
    root = destination.resolve()
    for member in archive.infolist():
        target = (destination / member.filename).resolve()
        if target != root and root not in target.parents:
            raise ValueError(f"unsafe path in ZIP archive: {member.filename}")
    archive.extractall(destination)


def safe_extract_tar(archive: tarfile.TarFile, destination: Path) -> None:
    # Python 3.12's data filter rejects path traversal and unsafe links while
    # retaining valid relative links used by packaged Python distributions.
    if hasattr(tarfile, "data_filter"):
        archive.extractall(destination, filter="data")
        return

    root = destination.resolve()
    for member in archive.getmembers():
        target = (destination / member.name).resolve()
        if target != root and root not in target.parents:
            raise ValueError(f"unsafe path in tar archive: {member.name}")
        if member.issym() or member.islnk():
            raise ValueError(f"links require Python 3.12 or newer: {member.name}")
    archive.extractall(destination)


def create_directory_zip(
    archive_path: Path,
    source_root: Path,
    executable_names: set,
    executable_trees: set,
) -> None:
    with zipfile.ZipFile(
        archive_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9
    ) as archive:
        for source in sorted(source_root.rglob("*")):
            if not source.is_file():
                continue
            relative = source.relative_to(source_root)
            executable = (
                relative.as_posix() in executable_names
                or bool(relative.parts and relative.parts[0] in executable_trees)
            )
            add_file_to_zip(
                archive,
                source,
                relative.as_posix(),
                0o755 if executable else 0o644,
            )


def add_file_to_zip(
    archive: zipfile.ZipFile, source: Path, archive_name: str, mode: int
) -> None:
    add_bytes_to_zip(archive, archive_name, source.read_bytes(), mode)


def add_bytes_to_zip(
    archive: zipfile.ZipFile, archive_name: str, content: bytes, mode: int
) -> None:
    info = zipfile.ZipInfo(archive_name)
    info.create_system = 3
    info.external_attr = (stat.S_IFREG | (mode & 0xFFFF)) << 16
    archive.writestr(info, content, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)


def site_root_url(root: str) -> str:
    if urllib.parse.urlparse(root).scheme:
        return root.rstrip("/") + "/"
    artifactory_url = os.environ.get(
        "ARTIFACTORY_URL", DEFAULT_ARTIFACTORY_URL
    ).rstrip("/")
    artifactory_base = os.environ.get(
        "ARTIFACTORY_BASE", DEFAULT_ARTIFACTORY_BASE
    ).strip("/")
    return f"{artifactory_url}/{artifactory_base}/{root.strip('/')}/"


def generate_site(output_root: Path, version: str, root_url: str) -> Path:
    packages = []
    for archive_path in sorted(output_root.glob("*.zip")):
        parts = archive_path.stem.rsplit("_", 2)
        if len(parts) != 3:
            print(f"Skipping unrecognized release archive: {archive_path.name}")
            continue
        package_id, goos, goarch = parts
        packages.append(
            {
                "id": package_id,
                "os": goos,
                "arch": goarch,
                "version": version,
                "url": urllib.parse.urljoin(root_url, archive_path.name),
            }
        )
    if not packages:
        raise ValueError(f"no release ZIP archives found in {output_root}")
    site = {
        "id": "slt-site",
        "description": "Autogenerated by build.py",
        "featureLevel": 0,
        "packages": packages,
        "packageType": "system",
    }
    site_path = output_root / "site.json"
    site_path.write_text(json.dumps(site, indent=2) + "\n", encoding="utf-8")
    print(f"Site: {site_path}")
    return site_path


def run_tests(
    projects_root: Path,
    go_bin: str,
    go_junit_bin: Optional[str] = None,
    coverage_base: Optional[str] = None,
    reset_output: bool = True,
    reset_test_data: bool = True,
    location: Optional[str] = None,
) -> int:
    output_root = projects_root / BUILD_ARTIFACTS_DIR / BUILD_TEST_SUBDIR
    if reset_output:
        reset_directory(output_root)
    else:
        output_root.mkdir(parents=True, exist_ok=True)
    if reset_test_data:
        remove_path(projects_root / BUILD_ARTIFACTS_DIR / "test_data")

    coverage_path = output_root / GO_COVERAGE_NAME
    if location:
        package_patterns = [
            recursive_package_pattern(resolve_test_location(projects_root, location))
        ]
    else:
        package_patterns = [
            recursive_package_pattern(module)
            for module in workspace_modules(projects_root, go_bin)
        ]

    test_command = [
        go_bin,
        "test",
        "-p",
        "1",
        "-covermode=atomic",
        f"-coverprofile={coverage_path}",
        *package_patterns,
    ]  # elr TODO *[recursive_package_pattern(module) for module in package_patterns],

    if go_junit_bin:
        junit_path = output_root / GO_JUNIT_NAME
        exit_code = run_tests_with_junit(
            test_command,
            projects_root,
            go_junit_bin,
            junit_path,
        )
        if exit_code != 0:
            print("FAILURE")
            return exit_code
        require_report(coverage_path, "Go coverage")
        require_report(junit_path, "Go JUnit")
        require_report(junit_path.with_name(GO_TEST_JSON_NAME), "Go test JSON")
        filtered_path = generate_filtered_coverage(projects_root, coverage_path)
        if filtered_path is None:
            return 1
        require_report(filtered_path, "filtered Go coverage")
        print(f"Coverage: {coverage_path}")
        print(f"Filtered coverage: {filtered_path}")
        print(f"JUnit report: {junit_path}")
        print(f"Go test JSON: {junit_path.with_name(GO_TEST_JSON_NAME)}")
        print("SUCCESS")
        return 0

    exit_code = run_streaming(test_command, projects_root)
    if exit_code != 0:
        print("FAILURE")
        return exit_code

    print(f"Coverage: {coverage_path}")
    if location:
        print("SUCCESS")
        return 0
    exit_code = enforce_local_coverage(projects_root, go_bin, coverage_path)
    if exit_code != 0:
        return exit_code
    exit_code = enforce_diff_coverage(projects_root, coverage_path, coverage_base)
    if exit_code != 0:
        return exit_code
    print("SUCCESS")
    return 0


def run_sonar_scans(
    projects_root: Path,
    sonar_bin: str,
    reports_roots: Optional[Sequence[Path]] = None,
    settings_root: Optional[Path] = None,
) -> int:
    scanner = require_executable(sonar_bin, "sonar-scanner")
    token = os.environ.get("SONAR_TOKEN") or os.environ.get("SONARQUBE_TOKEN")
    if not token:
        raise ValueError("SONAR_TOKEN or SONARQUBE_TOKEN is required for --sonar")

    reports_roots = list(reports_roots or (
        projects_root / BUILD_ARTIFACTS_DIR / BUILD_TEST_SUBDIR,
    ))
    reports_root = reports_roots[0]
    settings_root = settings_root or projects_root
    frontend_reports = reports_root / "frontend"
    reports = [
        *[
            (root / GO_COVERAGE_NAME, f"Go coverage ({root})")
            for root in reports_roots
        ],
        *[
            (root / GO_TEST_JSON_NAME, f"Go test JSON ({root})")
            for root in reports_roots
        ],
        (reports_root / GO_JUNIT_NAME, "Go JUnit"),
        (frontend_reports / FRONTEND_COVERAGE_NAME, "frontend LCOV"),
        (frontend_reports / FRONTEND_JUNIT_NAME, "frontend JUnit"),
    ]
    for report, description in reports:
        require_report(report, description)

    env = os.environ.copy()
    env["SONAR_TOKEN"] = token
    host_url = os.environ.get(
        "SONAR_HOST_URL", "https://sonarcloud.io"
    ).rstrip("/")
    organization = os.environ.get("SONAR_ORGANIZATION")
    go_project_key = os.environ.get("SONAR_GO_PROJECT_KEY")
    gui_project_key = os.environ.get("SONAR_GUI_PROJECT_KEY")
    if host_url == "https://sonarcloud.io":
        required_cloud_values = {
            "SONAR_ORGANIZATION": organization,
            "SONAR_GO_PROJECT_KEY": go_project_key,
            "SONAR_GUI_PROJECT_KEY": gui_project_key,
        }
        missing = [
            name for name, value in required_cloud_values.items() if not value
        ]
        if missing:
            raise ValueError("SonarCloud requires " + ", ".join(missing))
    common = [
        f"-Dsonar.host.url={host_url}",
        "-Dsonar.qualitygate.wait=true",
        "-Dsonar.qualitygate.timeout=600",
        *sonar_reference_arguments(),
    ]
    if organization:
        common.append(f"-Dsonar.organization={organization}")

    scans = [
        (
            "Go",
            projects_root,
            settings_root / SONAR_PROPERTIES_FILE,
            [
                (
                    "-Dsonar.go.coverage.reportPaths="
                    + ",".join(
                        (root / GO_COVERAGE_NAME).resolve().as_posix()
                        for root in reports_roots
                    )
                ),
                (
                    "-Dsonar.go.tests.reportPaths="
                    + ",".join(
                        (root / GO_TEST_JSON_NAME).resolve().as_posix()
                        for root in reports_roots
                    )
                ),
            ],
            go_project_key,
        ),
        (
            "frontend",
            projects_root / FRONTEND_DIR,
            settings_root / FRONTEND_DIR / SONAR_PROPERTIES_FILE,
            [
                (
                    "-Dsonar.javascript.lcov.reportPaths="
                    f"{(frontend_reports / FRONTEND_COVERAGE_NAME).resolve().as_posix()}"
                ),
                (
                    "-Dsonar.typescript.tsconfigPaths="
                    f"{(projects_root / FRONTEND_DIR / 'tsconfig.json').resolve().as_posix()}"
                ),
            ],
            gui_project_key,
        ),
    ]

    for _name, _cwd, settings, _report_args, _project_key in scans:
        if not settings.is_file():
            raise ValueError(f"Sonar settings not found: {settings}")

    failure_code = 0
    for name, cwd, settings, report_args, project_key in scans:
        command = [
            scanner,
            f"-Dproject.settings={settings}",
            *common,
            *report_args,
        ]
        if project_key:
            command.append(f"-Dsonar.projectKey={project_key}")
        print(f"Running {name} Sonar analysis against {host_url}...", flush=True)
        exit_code = run_streaming(command, cwd, env)
        if exit_code != 0:
            print(f"{name} Sonar analysis or quality gate failed", file=sys.stderr)
            if failure_code == 0:
                failure_code = exit_code

    if failure_code != 0:
        print("FAILURE")
        return failure_code

    print("SUCCESS")
    return 0


def sonar_reference_arguments() -> List[str]:
    pull_request = os.environ.get("SONAR_PR_KEY")
    head = os.environ.get("SONAR_PR_BRANCH")
    base = os.environ.get("SONAR_PR_BASE")
    explicit_pull_request = any((pull_request, head, base))

    if explicit_pull_request or os.environ.get("GITHUB_EVENT_NAME") == "pull_request":
        pull_request = pull_request or github_pull_request_number()
        head = head or os.environ.get("GITHUB_HEAD_REF")
        base = base or os.environ.get("GITHUB_BASE_REF")
        if not pull_request or not head or not base:
            raise ValueError(
                "SONAR/GitHub pull request number, head, and base are "
                "required for pull request analysis"
            )
        if not re.fullmatch(r"[1-9][0-9]*", pull_request):
            raise ValueError("Sonar pull request number is invalid")
        validate_sonar_ref(head, "pull request branch")
        validate_sonar_ref(base, "pull request base")
        arguments = [
            f"-Dsonar.pullrequest.key={pull_request}",
            f"-Dsonar.pullrequest.branch={head}",
            f"-Dsonar.pullrequest.base={base}",
        ]
    else:
        branch = (
            os.environ.get("SONAR_BRANCH")
            or os.environ.get("GITHUB_HEAD_REF")
            or os.environ.get("GITHUB_REF_NAME")
        )
        if branch:
            validate_sonar_ref(branch, "branch")
            arguments = [f"-Dsonar.branch.name={branch}"]
        else:
            arguments = []

    revision = os.environ.get("SONAR_SCM_REVISION")
    if revision:
        if not re.fullmatch(r"[0-9a-f]{40}", revision):
            raise ValueError("Sonar SCM revision must be a lowercase 40-character SHA")
        arguments.append(f"-Dsonar.scm.revision={revision}")
    return arguments


def validate_sonar_ref(value: str, description: str) -> None:
    if (
        not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]{0,254}", value)
        or ".." in value
        or "@{" in value
        or "//" in value
        or value.endswith(("/", ".", ".lock"))
    ):
        raise ValueError(f"Sonar {description} is invalid")


def github_pull_request_number() -> Optional[str]:
    event_path = os.environ.get("GITHUB_EVENT_PATH")
    if event_path:
        try:
            event = json.loads(Path(event_path).read_text(encoding="utf-8"))
            number = event.get("pull_request", {}).get("number") or event.get("number")
            if number is not None:
                return str(number)
        except (OSError, json.JSONDecodeError, AttributeError):
            pass

    match = re.match(r"refs/pull/(\d+)/", os.environ.get("GITHUB_REF", ""))
    return match.group(1) if match else None


def load_sonar_exclusions(projects_root: Path) -> List[re.Pattern]:
    properties_path = projects_root / SONAR_PROPERTIES_FILE
    if not properties_path.is_file():
        raise ValueError(f"sonar properties not found: {properties_path}")

    exclusions = None
    for raw_line in properties_path.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip()
        if not line or line.startswith("#"):
            continue
        key, separator, value = line.partition("=")
        if separator != "=" or key.strip() != SONAR_EXCLUSIONS_KEY:
            continue
        exclusions = value.strip()
        break
    if exclusions is None:
        raise ValueError(f"{properties_path} has no {SONAR_EXCLUSIONS_KEY} key")

    patterns = []
    for token in exclusions.split(","):
        glob = token.strip()
        if glob:
            patterns.append(sonar_exclusion_pattern(glob))
    return patterns


def sonar_exclusion_pattern(glob: str) -> re.Pattern:
    """Anchor a Sonar exclusion glob.

    '**/' matches any directory prefix, including none. '*' stays inside
    one path segment.
    """
    parts = ["^"]
    index = 0
    while index < len(glob):
        if glob.startswith("**/", index):
            parts.append("(?:.*/)?")
            index += 3
            continue
        if glob.startswith("**", index):
            parts.append(".*")
            index += 2
            continue
        if glob[index] == "*":
            parts.append("[^/]*")
        else:
            parts.append(re.escape(glob[index]))
        index += 1
    parts.append("$")
    return re.compile("".join(parts))


def coverage_statement_path(line: str) -> Optional[str]:
    match = _COVERAGE_STATEMENT.match(line.strip())
    if match is None:
        return None
    return match.group("path")


def coverage_path_excluded(profile_path: str, patterns: Iterable[re.Pattern]) -> bool:
    match_path = profile_path
    if match_path.startswith(COVERAGE_MODULE_PREFIX):
        match_path = match_path[len(COVERAGE_MODULE_PREFIX):]
    return any(pattern.match(match_path) is not None for pattern in patterns)


def filter_coverage_profile(
    source: Path, destination: Path, patterns: Iterable[re.Pattern]
) -> int:
    """Write source without excluded statement lines. Source is left unchanged."""
    kept_statements = 0
    output_lines = []
    for raw_line in source.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip()
        if not line:
            continue
        if line.startswith("mode:"):
            output_lines.append(line)
            continue
        profile_path = coverage_statement_path(line)
        if profile_path is not None and coverage_path_excluded(profile_path, patterns):
            continue
        output_lines.append(line)
        if profile_path is not None:
            kept_statements += 1

    text = "\n".join(output_lines)
    if output_lines:
        text += "\n"
    destination.write_text(text, encoding="utf-8")
    return kept_statements


def statement_coverage_percent(cover_func_output: str) -> float:
    percent = None
    for line in cover_func_output.splitlines():
        match = _COVERAGE_TOTAL.match(line.strip())
        if match:
            percent = float(match.group(1))
    if percent is None:
        raise ValueError("coverage profile has no statement total")
    return percent


def enforce_local_coverage(
    projects_root: Path, go_bin: str, coverage_path: Path
) -> int:
    filtered_path = generate_filtered_coverage(projects_root, coverage_path)
    if filtered_path is None:
        return 1

    completed = subprocess.run(
        [go_bin, "tool", "cover", f"-func={filtered_path}"],
        cwd=projects_root,
        check=False,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if completed.returncode != 0:
        if completed.stderr:
            print(completed.stderr, end="", file=sys.stderr)
        print(
            f"unable to read coverage profile {filtered_path}: "
            f"exit code {completed.returncode}",
            file=sys.stderr,
        )
        print("FAILURE")
        return 1

    if not isinstance(completed.stdout, str):
        print(
            f"unable to read coverage profile {filtered_path}: "
            "go tool cover produced no output",
            file=sys.stderr,
        )
        print("FAILURE")
        return 1

    try:
        percent = statement_coverage_percent(completed.stdout)
    except ValueError as error:
        print(error, file=sys.stderr)
        print("FAILURE")
        return 1

    print(f"Statement coverage: {percent}%")
    if percent <= LOCAL_COVERAGE_MINIMUM_PERCENT:
        print(
            f"Statement coverage {percent}% is not over "
            f"{LOCAL_COVERAGE_MINIMUM_PERCENT:g}%",
            file=sys.stderr,
        )
        print("FAILURE")
        return 1
    return 0


def generate_filtered_coverage(
    projects_root: Path, coverage_path: Path
) -> Optional[Path]:
    if not coverage_path.is_file():
        print(f"coverage profile not found: {coverage_path}", file=sys.stderr)
        print("FAILURE")
        return None

    try:
        patterns = load_sonar_exclusions(projects_root)
    except ValueError as error:
        print(error, file=sys.stderr)
        print("FAILURE")
        return None

    filtered_path = coverage_path.with_name(FILTERED_COVERAGE_NAME)
    if filter_coverage_profile(coverage_path, filtered_path, patterns) == 0:
        print(
            f"filtered coverage profile has no statements: {filtered_path}",
            file=sys.stderr,
        )
        print("FAILURE")
        return None
    return filtered_path


def enforce_diff_coverage(
    projects_root: Path,
    coverage_path: Path,
    coverage_base: Optional[str] = None,
) -> int:
    try:
        ref, result = diff_coverage_result(
            projects_root, coverage_path, coverage_base
        )
    except ValueError as error:
        print(error, file=sys.stderr)
        print("FAILURE")
        return 1

    print(f"Changed-line coverage base: {ref}")
    return report_changed_line_coverage(result)


def diff_coverage_result(
    projects_root: Path,
    coverage_path: Path,
    coverage_base: Optional[str],
) -> Tuple[str, ChangedLineCoverage]:
    repo_root = projects_root.parent
    patterns = load_sonar_exclusions(projects_root)
    ref = resolve_coverage_base(repo_root, coverage_base)
    base_commit = coverage_merge_base(repo_root, ref)
    added = added_lines_from_diff(coverage_diff(repo_root, base_commit))
    merge_added_lines(added, untracked_go_lines(repo_root))
    filtered_path = coverage_path.with_name(FILTERED_COVERAGE_NAME)
    if not filtered_path.is_file():
        raise ValueError(f"filtered coverage profile not found: {filtered_path}")
    blocks = coverage_blocks(filtered_path.read_text(encoding="utf-8"))
    return ref, changed_line_coverage(added, blocks, patterns)


def report_changed_line_coverage(result: ChangedLineCoverage) -> int:
    if result.go_line_count < CHANGED_LINE_COVERAGE_WAIVER:
        print(
            "Changed-line coverage waived: "
            f"{result.go_line_count} non-excluded Go lines changed "
            f"(fewer than {CHANGED_LINE_COVERAGE_WAIVER})"
        )
        return 0

    if result.executable == 0:
        print(
            "Changed-line coverage: no executable lines "
            f"({result.go_line_count} Go lines changed)"
        )
        return 0

    percent = 100.0 * result.covered / result.executable
    print(
        f"Changed-line coverage: {percent:.1f}% "
        f"({result.covered}/{result.executable} executable lines, "
        f"{result.go_line_count} Go lines changed)"
    )
    if percent <= LOCAL_COVERAGE_MINIMUM_PERCENT:
        print(
            f"Changed-line coverage {percent:.1f}% is not over "
            f"{LOCAL_COVERAGE_MINIMUM_PERCENT:g}%",
            file=sys.stderr,
        )
        if result.uncovered:
            print("Uncovered changed lines:", file=sys.stderr)
            for location in result.uncovered:
                print(f"  {location}", file=sys.stderr)
        print("FAILURE")
        return 1
    return 0


def resolve_coverage_base(repo_root: Path, coverage_base: Optional[str]) -> str:
    """Branch or commit the diff gate compares against.

    An explicit ref wins. Otherwise use the remote configured for the local
    main branch. That is the real upstream when origin is a fork, and origin
    when this clone's main tracks origin. master is never selected.
    """
    if coverage_base is not None:
        if ref_is_master(coverage_base):
            raise ValueError("coverage base must not be master")
        if not git_ref_exists(repo_root, coverage_base):
            raise ValueError(f"coverage base not found: {coverage_base}")
        return coverage_base

    remote, tracked = main_branch_upstream(repo_root)
    head_ref = remote_head_ref(repo_root, remote)
    if head_ref and not ref_is_master(head_ref):
        return head_ref
    candidate = f"{remote}/{tracked}"
    if ref_is_master(candidate):
        raise ValueError("coverage base must not be master")
    if git_ref_exists(repo_root, candidate):
        return candidate
    if head_ref and ref_is_master(head_ref):
        raise ValueError("coverage base must not be master")
    raise ValueError(
        f"coverage base not found: {remote}/HEAD is unset and "
        f"{candidate} does not exist"
    )


def main_branch_upstream(repo_root: Path) -> Tuple[str, str]:
    """Remote and branch name from branch.main.remote and branch.main.merge."""
    remote = git_config_value(repo_root, "branch.main.remote")
    merge = git_config_value(repo_root, "branch.main.merge")
    tracked = ""
    if merge and merge.startswith("refs/heads/"):
        tracked = merge[len("refs/heads/"):]
    if not remote or not tracked:
        raise ValueError("coverage base not found: branch.main.remote is unset")
    if ref_is_master(tracked):
        raise ValueError("coverage base must not be master")
    return remote, tracked


def git_config_value(repo_root: Path, key: str) -> Optional[str]:
    completed = run_git(repo_root, ["config", "--local", "--get", key])
    if completed.returncode != 0:
        return None
    value = completed.stdout.strip()
    return value or None


def remote_head_ref(repo_root: Path, remote: str) -> Optional[str]:
    completed = run_git(
        repo_root,
        ["symbolic-ref", "--short", f"refs/remotes/{remote}/HEAD"],
    )
    if completed.returncode != 0:
        return None
    ref = completed.stdout.strip()
    return ref or None


def ref_is_master(ref: str) -> bool:
    name = ref.strip().replace("\\", "/").rstrip("/")
    return name == "master" or name.endswith("/master")


def run_git(repo_root: Path, args: List[str]) -> subprocess.CompletedProcess:
    try:
        return subprocess.run(
            ["git", *args],
            cwd=repo_root,
            check=False,
            capture_output=True,
            text=True,
        )
    except OSError as error:
        raise ValueError(f"unable to run git: {error}") from error


def git_ref_exists(repo_root: Path, ref: str) -> bool:
    completed = run_git(
        repo_root,
        ["rev-parse", "--verify", "--quiet", f"{ref}^{{commit}}"],
    )
    return completed.returncode == 0


def coverage_merge_base(repo_root: Path, ref: str) -> str:
    completed = run_git(repo_root, ["merge-base", "HEAD", ref])
    commit = completed.stdout.strip()
    if completed.returncode != 0 or not commit:
        detail = completed.stderr.strip() or f"exit code {completed.returncode}"
        raise ValueError(f"unable to resolve merge-base with {ref}: {detail}")
    return commit


COVERAGE_DIFF_OPTIONS = (
    "-U0",
    "--no-color",
    "--no-ext-diff",
    "--no-textconv",
    "--src-prefix=a/",
    "--dst-prefix=b/",
)


def coverage_diff(repo_root: Path, base_commit: str) -> str:
    """Plain unified diff, independent of the user's git diff configuration.

    The options pin the output format so diff.external, diff drivers,
    diff.noprefix, and diff.mnemonicPrefix cannot change what the parser sees.
    """
    completed = run_git(
        repo_root,
        ["diff", *COVERAGE_DIFF_OPTIONS, base_commit, "--", PROJECTS_DIR_NAME],
    )
    if completed.returncode != 0:
        detail = completed.stderr.strip() or f"exit code {completed.returncode}"
        raise ValueError(f"unable to diff against {base_commit}: {detail}")
    text = completed.stdout
    if text.strip() and not any(
        line.startswith("diff --git ") for line in text.splitlines()
    ):
        raise ValueError(f"unrecognized git diff output against {base_commit}")
    return text


def untracked_go_lines(repo_root: Path) -> Dict[str, Set[int]]:
    completed = run_git(
        repo_root,
        [
            "ls-files",
            "--others",
            "--exclude-standard",
            "--",
            PROJECTS_DIR_NAME,
        ],
    )
    if completed.returncode != 0:
        detail = completed.stderr.strip() or f"exit code {completed.returncode}"
        raise ValueError(f"unable to list untracked files: {detail}")

    added: Dict[str, Set[int]] = {}
    for raw_path in completed.stdout.splitlines():
        path = raw_path.strip()
        if not path.endswith(".go"):
            continue
        try:
            text = (repo_root / path).read_text(encoding="utf-8")
        except (OSError, UnicodeError) as error:
            raise ValueError(
                f"unable to read untracked file {path}: {error}"
            ) from error
        line_count = len(text.splitlines())
        if line_count == 0:
            continue
        added[path] = set(range(1, line_count + 1))
    return added


def merge_added_lines(dest: Dict[str, Set[int]], extra: Dict[str, Set[int]]) -> None:
    for path, lines in extra.items():
        dest.setdefault(path, set()).update(lines)


def diff_new_path(spec: str) -> Optional[str]:
    path = spec.strip()
    if path == "/dev/null":
        return None
    if len(path) >= 2 and path[0] == '"' and path[-1] == '"':
        path = path[1:-1]
    if path.startswith("b/"):
        path = path[2:]
    return path or None


def added_lines_from_diff(diff_text: str) -> Dict[str, Set[int]]:
    """Map git paths to added line numbers in a unified diff.

    Each hunk header gives how many old and new lines the hunk holds. Lines
    are hunk content until both counts reach zero, so an added line such as
    "+++ x" or "+@@ -1 +1 @@" is never read as a file or hunk header.
    """
    added: Dict[str, Set[int]] = {}
    current_path: Optional[str] = None
    new_line = 0
    old_remaining = 0
    new_remaining = 0
    for raw_line in diff_text.splitlines():
        if raw_line.startswith("diff --git "):
            current_path = None
            old_remaining = 0
            new_remaining = 0
            continue
        if old_remaining > 0 or new_remaining > 0:
            if raw_line.startswith("\\"):
                continue
            if raw_line.startswith("+"):
                if current_path is not None:
                    added.setdefault(current_path, set()).add(new_line)
                new_line += 1
                new_remaining -= 1
            elif raw_line.startswith("-"):
                old_remaining -= 1
            else:
                new_line += 1
                old_remaining -= 1
                new_remaining -= 1
            continue
        if raw_line.startswith("+++ "):
            current_path = diff_new_path(raw_line[4:])
            continue
        hunk = _DIFF_HUNK.match(raw_line)
        if hunk:
            new_line = int(hunk.group("start"))
            old_count = hunk.group("old_count")
            new_count = hunk.group("new_count")
            old_remaining = 1 if old_count is None else int(old_count)
            new_remaining = 1 if new_count is None else int(new_count)
    return added


def git_path_to_coverage_path(git_path: str) -> Optional[str]:
    prefix = PROJECTS_DIR_NAME + "/"
    if not git_path.startswith(prefix) or not git_path.endswith(".go"):
        return None
    rest = git_path[len(prefix):]
    if not rest:
        return None
    return COVERAGE_MODULE_PREFIX + rest


def coverage_blocks(profile_text: str) -> List[CoverageBlock]:
    blocks = []
    for raw_line in profile_text.splitlines():
        match = _COVERAGE_BLOCK.match(raw_line.strip())
        if match is None:
            continue
        blocks.append(
            CoverageBlock(
                path=match.group("path"),
                start_line=int(match.group("start")),
                end_line=int(match.group("end")),
                count=int(match.group("count")),
            )
        )
    return blocks


def changed_line_coverage(
    added: Dict[str, Set[int]],
    blocks: Iterable[CoverageBlock],
    patterns: Iterable[re.Pattern],
) -> ChangedLineCoverage:
    by_path: Dict[str, List[CoverageBlock]] = {}
    for block in blocks:
        by_path.setdefault(block.path, []).append(block)

    go_line_count = 0
    executable = 0
    covered = 0
    uncovered: List[str] = []
    for git_path in sorted(added):
        coverage_path = git_path_to_coverage_path(git_path)
        if coverage_path is None:
            continue
        if coverage_path_excluded(coverage_path, patterns):
            continue
        for line in sorted(added[git_path]):
            go_line_count += 1
            overlapping = [
                block
                for block in by_path.get(coverage_path, [])
                if block.start_line <= line <= block.end_line
            ]
            if not overlapping:
                continue
            executable += 1
            if all(block.count > 0 for block in overlapping):
                covered += 1
            else:
                uncovered.append(f"{git_path}:{line}")
    return ChangedLineCoverage(
        go_line_count=go_line_count,
        executable=executable,
        covered=covered,
        uncovered=tuple(uncovered),
    )


def workspace_modules(projects_root: Path, go_bin: str) -> List[Path]:
    completed = subprocess.run(
        [go_bin, "work", "edit", "-json"],
        cwd=projects_root,
        check=False,
        capture_output=True,
        text=True,
    )
    if completed.returncode != 0:
        if completed.stderr:
            print(completed.stderr, end="", file=sys.stderr)
        raise ValueError(
            f"unable to read {projects_root / 'go.work'}: "
            f"exit code {completed.returncode}"
        )

    try:
        workspace = json.loads(completed.stdout)
        uses = workspace["Use"]
    except (json.JSONDecodeError, KeyError, TypeError) as error:
        raise ValueError(f"unable to parse Go workspace: {error}") from error

    modules: List[Path] = []
    for use in uses:
        try:
            disk_path = use["DiskPath"]
        except (KeyError, TypeError) as error:
            raise ValueError(f"invalid Go workspace module entry: {use!r}") from error

        module_path = (projects_root / disk_path).resolve()
        try:
            relative_path = module_path.relative_to(projects_root.resolve())
        except ValueError as error:
            raise ValueError(
                f"workspace module is outside projects directory: {module_path}"
            ) from error
        if not (module_path / "go.mod").is_file():
            raise ValueError(f"workspace module does not contain go.mod: {module_path}")
        modules.append(relative_path)

    if not modules:
        raise ValueError(f"Go workspace has no modules: {projects_root / 'go.work'}")
    return modules


def run_tests_with_junit(
    test_command: List[str],
    projects_root: Path,
    go_junit_bin: str,
    junit_path: Path,
) -> int:
    json_path = junit_path.with_name(GO_TEST_JSON_NAME)
    test_process = subprocess.Popen(
        [*test_command, "-json"],
        cwd=projects_root,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    assert test_process.stdout is not None

    try:
        junit_process = subprocess.Popen(
            [
                go_junit_bin,
                "-out",
                os.fspath(junit_path),
                "-parser",
                "gojson",
                "-set-exit-code",
            ],
            cwd=projects_root,
            stdin=subprocess.PIPE,
            text=True,
            encoding="utf-8",
        )
    except OSError:
        test_process.kill()
        test_process.wait()
        raise

    assert junit_process.stdin is not None
    junit_input_open = True
    with json_path.open("w", encoding="utf-8") as json_report:
        for line in test_process.stdout:
            json_report.write(line)
            if junit_input_open:
                try:
                    junit_process.stdin.write(line)
                    junit_process.stdin.flush()
                except (BrokenPipeError, OSError):
                    junit_input_open = False
            print_go_test_event(line)

    test_process.stdout.close()
    try:
        junit_process.stdin.close()
    except OSError:
        pass

    test_code = test_process.wait()
    junit_code = junit_process.wait()
    if test_code != 0:
        print(f"Tests failed with exit code {test_code}", file=sys.stderr)
        return test_code
    if junit_code != 0:
        print(
            f"JUnit report generation failed with exit code {junit_code}",
            file=sys.stderr,
        )
        return junit_code
    return 0


def print_go_test_event(line: str) -> None:
    try:
        event = json.loads(line)
    except (json.JSONDecodeError, TypeError):
        print(line, end="", flush=True)
        return

    output = event.get("Output")
    if isinstance(output, str):
        print(output, end="", flush=True)

    action = event.get("Action")
    package = event.get("Package")
    if action not in ("pass", "fail", "skip") or not package or event.get("Test"):
        return

    elapsed = event.get("Elapsed")
    duration = f" ({elapsed:.3f}s)" if isinstance(elapsed, (int, float)) else ""
    print(f"{action.upper()} {package}{duration}", flush=True)

def resolve_test_location(projects_root: Path, location: str) -> Path:
    """Return a directory under projects/ for a single-location test run.

    Accepts a projects-relative path, an optional projects/ prefix, and a
    trailing /... . The workspace root itself is not a location.
    """
    raw = location.strip().replace("\\", "/")
    if raw.endswith("/..."):
        raw = raw[:-3]  # Keep the slash so a rooted path stays rooted.
    if raw.startswith("./"):
        raw = raw[2:]

    candidate = Path(raw)
    if candidate.parts[:1] == (PROJECTS_DIR_NAME,):
        candidate = Path(*candidate.parts[1:])
    # On Windows, a path can have a root or a drive without being absolute.
    if candidate.anchor or ".." in candidate.parts:
        raise ValueError(
            f"location must be a relative path under projects/: {location}"
        )
    if not candidate.parts:
        raise ValueError(
            "location must name a directory under projects/, not the workspace root"
        )

    directory = (projects_root / candidate).resolve()
    try:
        relative = directory.relative_to(projects_root.resolve())
    except ValueError as error:
        raise ValueError(f"location is outside projects/: {location}") from error
    if not directory.is_dir():
        raise ValueError(f"location is not a directory: {relative.as_posix()}")
    return relative

def directory_package_pattern(path: Path) -> str:
    return "./" + path.as_posix()


def recursive_package_pattern(path: Path) -> str:
    return directory_package_pattern(path) + "/..."


def reset_directory(path: Path) -> None:
    if path.exists():
        if path.is_dir():
            shutil.rmtree(path)
        else:
            path.unlink()
    path.mkdir(parents=True, exist_ok=True)


def remove_path(path: Path) -> None:
    if path.is_dir():
        shutil.rmtree(path)
    elif path.exists():
        path.unlink()


def require_executable(value: str, description: str) -> str:
    resolved = shutil.which(value)
    if resolved is None:
        raise ValueError(f"{description} binary not found: {value}")
    return resolved


def require_report(path: Path, description: str) -> None:
    if not path.is_file() or path.stat().st_size == 0:
        raise ValueError(f"{description} report is missing or empty: {path}")


def run_to_file(command: List[str], cwd: Path, output: Path) -> int:
    output.parent.mkdir(parents=True, exist_ok=True)
    with output.open("w", encoding="utf-8") as stream:
        completed = subprocess.run(
            command,
            cwd=cwd,
            check=False,
            stdout=stream,
        )
    return completed.returncode


def run_streaming(
    command: List[str],
    cwd: Path,
    env: Optional[Dict[str, str]] = None,
) -> int:
    completed = subprocess.run(command, cwd=cwd, check=False, env=env)
    return completed.returncode


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, ValueError) as error:
        print(error, file=sys.stderr)
        print("FAILURE")
        raise SystemExit(1)
