#!/usr/bin/env python3
###############################################################################
# Copyright 2026 Silicon Laboratories Inc. www.silabs.com
# SPDX-License-Identifier: LicenseRef-MSLA
###############################################################################
"""Stage and verify the inputs and outputs of fork desktop packaging."""

import argparse
import shutil
import stat
from pathlib import Path
from zipfile import ZipFile


TARGETS = {
    "linux": ({"amd64", "arm64"}, (".AppImage", ".deb", ".zip")),
    "windows": ({"amd64"}, (".exe",)),
    "darwin": ({"amd64", "arm64"}, (".dmg", ".zip")),
}


def stage_cli(archive_dir: Path, app_dir: Path, platform: str, arch: str) -> None:
    if arch not in TARGETS[platform][0]:
        raise ValueError(f"unsupported desktop target: {platform}/{arch}")
    archive_path = archive_dir / f"slt-cli_{platform}_{arch}.zip"
    executable = "slt.exe" if platform == "windows" else "slt"
    destination = app_dir / executable
    with ZipFile(archive_path) as archive:
        members = archive.infolist()
        if (
            len(members) != 1
            or members[0].filename != executable
            or not members[0].file_size
        ):
            raise ValueError(f"{archive_path} must contain only a nonempty {executable}")
        with archive.open(members[0]) as source, destination.open("wb") as target:
            shutil.copyfileobj(source, target)
    if platform != "windows":
        execute_bits = stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH
        destination.chmod(destination.stat().st_mode | execute_bits)


def verify_installers(dist: Path, platform: str) -> None:
    for suffix in TARGETS[platform][1]:
        if not any(
            path.is_file() and path.stat().st_size for path in dist.glob(f"*{suffix}")
        ):
            raise ValueError(f"missing nonempty {suffix} installer in {dist}")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    stage = commands.add_parser("stage")
    stage.add_argument("archive_dir", type=Path)
    stage.add_argument("app_dir", type=Path)
    stage.add_argument("platform", choices=TARGETS)
    stage.add_argument("arch")
    verify = commands.add_parser("verify")
    verify.add_argument("dist", type=Path)
    verify.add_argument("platform", choices=TARGETS)
    args = parser.parse_args()
    if args.command == "stage":
        stage_cli(args.archive_dir, args.app_dir, args.platform, args.arch)
    else:
        verify_installers(args.dist, args.platform)


if __name__ == "__main__":
    main()
