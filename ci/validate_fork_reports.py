#!/usr/bin/env python3
###############################################################################
# @file
# @brief Validate the provenance and checksums of fork pull request reports.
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
import hashlib
import json
import re
import urllib.request
from pathlib import Path
from typing import Callable, Dict


REPORT_SCHEMA = 2
REPORT_NAMES = {
    "coverage.out",
    "coverage.filtered.out",
    "junit.xml",
    "go-test.json",
    "frontend/junit.xml",
    "frontend/lcov.info",
    "app/junit.xml",
    "windows/coverage.out",
    "windows/go-test.json",
    "darwin/coverage.out",
    "darwin/go-test.json",
}
METADATA_KEYS = {
    "schema",
    "pr_number",
    "head_repository",
    "head_ref",
    "head_sha",
    "base_repository",
    "base_ref",
    "reports",
}
ALLOWED_BASE_REFS = {"main", "production/rel"}
REPOSITORY_PATTERN = re.compile(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+")
SHA_PATTERN = re.compile(r"[0-9a-f]{40}")
REF_PATTERN = re.compile(r"[A-Za-z0-9][A-Za-z0-9._/-]{0,254}")


def require_repository(value: object, label: str) -> str:
    if not isinstance(value, str) or not REPOSITORY_PATTERN.fullmatch(value):
        raise ValueError(f"{label} is invalid")
    return value


def require_sha(value: object) -> str:
    if not isinstance(value, str) or not SHA_PATTERN.fullmatch(value):
        raise ValueError("head SHA is invalid")
    return value


def require_ref(value: object, label: str) -> str:
    if (
        not isinstance(value, str)
        or not REF_PATTERN.fullmatch(value)
        or ".." in value
        or "@{" in value
        or "//" in value
        or value.endswith(("/", ".", ".lock"))
    ):
        raise ValueError(f"{label} is invalid")
    return value


def github_pull_request(
    api_url: str,
    repository: str,
    pr_number: str,
    token: str,
    urlopen: Callable = urllib.request.urlopen,
) -> Dict:
    request = urllib.request.Request(
        f"{api_url.rstrip('/')}/repos/{repository}/pulls/{pr_number}",
        headers={
            "Accept": "application/vnd.github+json",
            "Authorization": f"Bearer {token}",
            "X-GitHub-Api-Version": "2022-11-28",
        },
    )
    with urlopen(request, timeout=30) as response:
        return json.load(response)


def validate_fork_reports(
    report_root: Path,
    base_repository: str,
    expected_head_repository: str,
    expected_head_ref: str,
    api_url: str,
    token: str,
    urlopen: Callable = urllib.request.urlopen,
) -> Dict[str, str]:
    report_root = report_root.resolve()
    metadata_path = report_root / "fork-pr-metadata.json"
    if not metadata_path.is_file():
        raise ValueError("fork metadata manifest is missing")
    metadata = json.loads(metadata_path.read_text(encoding="utf-8"))
    if not isinstance(metadata, dict):
        raise ValueError("fork metadata manifest must be an object")
    if set(metadata) != METADATA_KEYS or metadata["schema"] != REPORT_SCHEMA:
        raise ValueError("fork metadata schema is invalid")

    pr_number = str(metadata["pr_number"])
    if not re.fullmatch(r"[1-9][0-9]*", pr_number):
        raise ValueError("pull request number is invalid")

    manifest_base_repository = require_repository(
        metadata["base_repository"], "base repository"
    )
    head_repository = require_repository(
        metadata["head_repository"], "head repository"
    )
    head_sha = require_sha(metadata["head_sha"])
    head_ref = require_ref(metadata["head_ref"], "head ref")
    base_ref = require_ref(metadata["base_ref"], "base ref")

    if manifest_base_repository != base_repository:
        raise ValueError("base repository does not match this repository")
    if head_repository == manifest_base_repository:
        raise ValueError("originating pull request is not from a fork")
    if base_ref not in ALLOWED_BASE_REFS:
        raise ValueError("base ref is not an allowed target")
    if head_repository != expected_head_repository:
        raise ValueError("head repository does not match workflow run")
    if head_ref != expected_head_ref:
        raise ValueError("head ref does not match workflow run")

    pull_request = github_pull_request(
        api_url,
        manifest_base_repository,
        pr_number,
        token,
        urlopen=urlopen,
    )
    api_values = {
        "head_repository": pull_request["head"]["repo"]["full_name"],
        "head_ref": pull_request["head"]["ref"],
        "head_sha": pull_request["head"]["sha"],
        "base_repository": pull_request["base"]["repo"]["full_name"],
        "base_ref": pull_request["base"]["ref"],
    }
    for key, expected in api_values.items():
        if metadata[key] != expected:
            raise ValueError(f"{key} does not match GitHub pull request")

    hashes = metadata["reports"]
    if not isinstance(hashes, dict) or set(hashes) != REPORT_NAMES:
        raise ValueError("report inventory is invalid")
    for name, expected_hash in hashes.items():
        if not isinstance(expected_hash, str) or not re.fullmatch(
            r"[0-9a-f]{64}", expected_hash
        ):
            raise ValueError(f"report hash is invalid: {name}")
        report = (report_root / name).resolve()
        if report_root not in report.parents:
            raise ValueError(f"report path escapes artifact root: {name}")
        if not report.is_file() or report.stat().st_size == 0:
            raise ValueError(f"report is missing or empty: {name}")
        actual_hash = hashlib.sha256(report.read_bytes()).hexdigest()
        if actual_hash != expected_hash:
            raise ValueError(f"report hash mismatch: {name}")

    return {
        "pr_number": pr_number,
        "head_repository": head_repository,
        "head_ref": head_ref,
        "head_sha": head_sha,
        "base_ref": base_ref,
    }


def write_github_outputs(path: Path, values: Dict[str, str]) -> None:
    with path.open("a", encoding="utf-8") as stream:
        for key, value in values.items():
            stream.write(f"{key}={value}\n")


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Validate an untrusted fork report artifact."
    )
    parser.add_argument("--reports-root", required=True, type=Path)
    parser.add_argument("--base-repository", required=True)
    parser.add_argument("--expected-head-repository", required=True)
    parser.add_argument("--expected-head-ref", required=True)
    parser.add_argument("--api-url", required=True)
    parser.add_argument("--github-token", required=True)
    parser.add_argument("--github-output", required=True, type=Path)
    args = parser.parse_args()

    values = validate_fork_reports(
        args.reports_root,
        args.base_repository,
        args.expected_head_repository,
        args.expected_head_ref,
        args.api_url,
        args.github_token,
    )
    write_github_outputs(args.github_output, values)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
