###############################################################################
# @file
# @brief Test the SLT build driver and fork pull request report validation.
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

import hashlib
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import tempfile
import unittest
import zipfile
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path, PureWindowsPath
from unittest import mock

import build
from ci import fork_desktop_artifacts, validate_fork_reports


def sonarcloud_environment(**overrides):
    environment = {
        "SONAR_TOKEN": "cloud-token",
        "SONAR_ORGANIZATION": "siliconlabs",
        "SONAR_GO_PROJECT_KEY": "cloud-go",
        "SONAR_GUI_PROJECT_KEY": "cloud-gui",
    }
    environment.update(overrides)
    return environment


class CommandLineTests(unittest.TestCase):
    def test_go_only_routes_directly_to_go_tests(self):
        with mock.patch.object(
            sys, "argv", ["build.py", "--test-go-only"]
        ), mock.patch.object(
            build, "validate_go_version"
        ), mock.patch.object(
            build, "run_tests", return_value=0
        ) as go_tests, mock.patch.object(build, "run_all_tests") as all_tests:
            result = build.main()

        self.assertEqual(result, 0)
        go_tests.assert_called_once()
        self.assertEqual(go_tests.call_args.args[1:], ("go", None))
        all_tests.assert_not_called()

    def test_go_only_accepts_junit_reporter(self):
        with mock.patch.object(
            sys,
            "argv",
            [
                "build.py",
                "--test-go-only",
                "--go-junit-bin",
                "go-junit-report",
            ],
        ), mock.patch.object(
            build, "validate_go_version"
        ), mock.patch.object(build, "run_tests", return_value=0) as go_tests:
            result = build.main()

        self.assertEqual(result, 0)
        self.assertEqual(
            go_tests.call_args.args[1:],
            ("go", "go-junit-report"),
        )

    def test_go_only_rejects_full_test_mode(self):
        stderr = io.StringIO()
        with mock.patch.object(
            sys, "argv", ["build.py", "--test", "--test-go-only"]
        ), redirect_stderr(stderr), self.assertRaises(SystemExit) as error:
            build.main()

        self.assertEqual(error.exception.code, 2)
        self.assertIn("mutually exclusive", stderr.getvalue())

    def test_junit_reporter_still_requires_a_test_mode(self):
        stderr = io.StringIO()
        with mock.patch.object(
            sys,
            "argv",
            ["build.py", "--go-junit-bin", "go-junit-report"],
        ), redirect_stderr(stderr), self.assertRaises(SystemExit) as error:
            build.main()

        self.assertEqual(error.exception.code, 2)
        self.assertIn(
            "--go-junit-bin requires --test or --test-go-only",
            stderr.getvalue(),
        )

    def test_sonar_accepts_repeated_report_roots(self):
        with tempfile.TemporaryDirectory() as tmp:
            linux = Path(tmp) / "linux"
            windows = Path(tmp) / "windows"
            with mock.patch.object(
                sys,
                "argv",
                [
                    "build.py",
                    "--sonar",
                    "--sonar-reports-root",
                    os.fspath(linux),
                    "--sonar-reports-root",
                    os.fspath(windows),
                ],
            ), mock.patch.object(
                build, "run_sonar_scans", return_value=0
            ) as sonar:
                result = build.main()

        self.assertEqual(result, 0)
        self.assertEqual(
            sonar.call_args.kwargs["reports_roots"],
            [linux.resolve(), windows.resolve()],
        )


class BuildReleaseTests(unittest.TestCase):
    def test_release_target_matrix_matches_jenkins_artifacts(self):
        self.assertEqual(
            [(target[0], target[1]) for target in build.RELEASE_TARGETS["linux"]],
            [("linux", "amd64"), ("linux", "arm64")],
        )
        self.assertEqual(
            [(target[0], target[1]) for target in build.RELEASE_TARGETS["darwin"]],
            [("darwin", "amd64"), ("darwin", "arm64")],
        )
        self.assertEqual(
            [(target[0], target[1]) for target in build.RELEASE_TARGETS["windows"]],
            [("windows", "amd64")],
        )

    def test_conan_release_targets_use_official_versioned_assets_and_hashes(self):
        self.assertEqual(
            build.CONAN_RELEASE_BASE_URL,
            (
                "https://github.com/conan-io/conan/releases/download/"
                + build.CONAN_VERSION
            ),
        )
        for targets in build.RELEASE_TARGETS.values():
            for _, _, archive_name, digest in targets:
                self.assertIn(build.CONAN_VERSION, archive_name)
                self.assertRegex(digest, r"^[0-9a-f]{64}$")

    def test_release_version_uses_build_number(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / "build.properties").write_text(
                "build.verison=1.3.0\n", encoding="utf-8"
            )

            self.assertEqual(build.release_version(projects, "42"), "1.3.0-42")
            self.assertEqual(build.release_version(projects, None), "1.3.0")

    def test_conan_config_timestamp_matches_jenkins_shape(self):
        self.assertRegex(build.conan_config_timestamp(), r"^\d{23}$")

    def test_build_go_release_binary_sets_target_and_ldflags(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            output = projects / "out" / "slt"
            output.parent.mkdir()
            captured = {}

            def fake_run(command, cwd, env):
                captured.update(command=command, cwd=cwd, env=env)
                return 0

            with mock.patch.object(build, "run_streaming", side_effect=fake_run):
                result = build.build_go_release_binary(
                    projects,
                    "go",
                    Path("slt_cli"),
                    output,
                    "linux",
                    "arm64",
                    ["slt/slt_cli/cmd.sltVersion=1.3.0-42"],
                )

            self.assertEqual(result, 0)
            self.assertEqual(captured["env"]["GOOS"], "linux")
            self.assertEqual(captured["env"]["GOARCH"], "arm64")
            self.assertEqual(captured["env"]["CGO_ENABLED"], "0")
            self.assertIn(
                "-X slt/slt_cli/cmd.sltVersion=1.3.0-42",
                captured["command"],
            )
            self.assertEqual(captured["command"][-1], "./slt_cli")

    def test_conan_config_zip_adds_timestamps_and_excludes_metadata(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            config = root / "config"
            (config / "profiles").mkdir(parents=True)
            (config / "extensions" / "plugins" / "sign").mkdir(parents=True)
            (config / ".git").mkdir()
            (config / "profiles" / "default").write_text("profile", encoding="utf-8")
            (config / "global.conf").write_text("global", encoding="utf-8")
            (config / ".git" / "HEAD").write_text("main", encoding="utf-8")
            (config / "extensions" / "plugins" / "sign" / "sign.py").write_text(
                "ignored", encoding="utf-8"
            )
            destination = root / "slt-conan-config.zip"

            build.create_conan_config_zip(config, destination, "20260929123456000000000")

            with zipfile.ZipFile(destination) as archive:
                names = set(archive.namelist())
                self.assertEqual(
                    names,
                    {
                        "global.conf",
                        "global.conf.timestamp",
                        "profiles/default",
                        "profiles/default.timestamp",
                    },
                )
                self.assertEqual(
                    archive.read("profiles/default.timestamp"),
                    b"20260929123456000000000",
                )

    def test_conan_engine_archive_layout_modes_and_checksum(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            engine_root = projects / "slt_engines" / "conan_engine"
            config_root = projects / "slt-conan-config"
            output_root = projects / "target" / "release"
            downloads_root = projects / "target" / "downloads"
            engine_root.mkdir(parents=True)
            config_root.mkdir()
            output_root.mkdir(parents=True)
            downloads_root.mkdir(parents=True)
            (engine_root / "conan_engine.json").write_text("{}", encoding="utf-8")
            (config_root / "global.conf").write_text("config", encoding="utf-8")
            conan_binary = projects / "conan_engine"
            conan_binary.write_bytes(b"engine")

            install_name = "conan-test-linux.tgz"
            with tarfile.open(downloads_root / install_name, "w:gz") as archive:
                payload = b"conan"
                info = tarfile.TarInfo("bin/conan")
                info.size = len(payload)
                info.mode = 0o755
                archive.addfile(info, io.BytesIO(payload))
            install_sha256 = build.file_sha256(downloads_root / install_name)

            archive_path = build.create_conan_engine_archive(
                projects,
                output_root,
                conan_binary,
                "linux",
                "amd64",
                install_name,
                install_sha256,
                "20260929123456000000000",
            )

            with zipfile.ZipFile(archive_path) as archive:
                names = set(archive.namelist())
                self.assertEqual(
                    names,
                    {
                        "conan/conan",
                        "conan_engine",
                        "conan_engine.json",
                        "slt-conan-config.zip",
                    },
                )
                engine_mode = archive.getinfo("conan_engine").external_attr >> 16
                conan_mode = archive.getinfo("conan/conan").external_attr >> 16
                self.assertEqual(engine_mode & 0o777, 0o755)
                self.assertEqual(conan_mode & 0o777, 0o755)
                with zipfile.ZipFile(
                    io.BytesIO(archive.read("slt-conan-config.zip"))
                ) as config_archive:
                    self.assertIn("global.conf.timestamp", config_archive.namelist())

            checksum = Path(str(archive_path) + ".sha256").read_text(
                encoding="ascii"
            ).strip()
            self.assertEqual(checksum, hashlib.sha256(archive_path.read_bytes()).hexdigest())

    def test_conan_engine_archive_downloads_from_official_release(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            engine_root = projects / "slt_engines" / "conan_engine"
            config_root = projects / "slt-conan-config"
            output_root = projects / "target" / "release"
            engine_root.mkdir(parents=True)
            config_root.mkdir()
            output_root.mkdir(parents=True)
            (engine_root / "conan_engine.json").write_text("{}", encoding="utf-8")
            (config_root / "global.conf").write_text("config", encoding="utf-8")
            conan_binary = projects / "conan_engine"
            conan_binary.write_bytes(b"engine")

            payload = io.BytesIO()
            with tarfile.open(fileobj=payload, mode="w:gz") as archive:
                conan = b"conan"
                info = tarfile.TarInfo("bin/conan")
                info.size = len(conan)
                info.mode = 0o755
                archive.addfile(info, io.BytesIO(conan))
            archive_bytes = payload.getvalue()
            install_name = f"conan-{build.CONAN_VERSION}-linux-x86_64.tgz"
            install_sha256 = hashlib.sha256(archive_bytes).hexdigest()

            def fake_download(url, destination):
                self.assertEqual(
                    url, f"{build.CONAN_RELEASE_BASE_URL}/{install_name}"
                )
                destination.write_bytes(archive_bytes)

            with mock.patch.object(
                build, "download_file", side_effect=fake_download
            ) as download:
                build.create_conan_engine_archive(
                    projects,
                    output_root,
                    conan_binary,
                    "linux",
                    "amd64",
                    install_name,
                    install_sha256,
                    "20260929123456000000000",
                )

            download.assert_called_once()

    def test_conan_engine_archive_rejects_bad_cached_checksum(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            downloads_root = projects / "target" / "downloads"
            downloads_root.mkdir(parents=True)
            install_name = f"conan-{build.CONAN_VERSION}-linux-x86_64.tgz"
            cached_archive = downloads_root / install_name
            cached_archive.write_bytes(b"tampered")

            with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                build.create_conan_engine_archive(
                    projects,
                    projects / "target" / "release",
                    projects / "conan_engine",
                    "linux",
                    "amd64",
                    install_name,
                    "0" * 64,
                    "20260929123456000000000",
                )

            self.assertFalse(cached_archive.exists())

    def test_generate_site_uses_artifact_names_and_root(self):
        with tempfile.TemporaryDirectory() as tmp:
            output = Path(tmp)
            (output / "slt-cli_linux_amd64.zip").write_bytes(b"cli")
            (output / "conan_engine_darwin_arm64.zip").write_bytes(b"engine")
            (output / "not-a-release.zip").write_bytes(b"ignored")

            site_path = build.generate_site(
                output,
                "1.3.0-42",
                "https://artifactory.example/repo/main/42/",
            )

            site = json.loads(site_path.read_text(encoding="utf-8"))
            self.assertEqual(site["id"], "slt-site")
            self.assertEqual(site["packageType"], "system")
            self.assertEqual(
                site["packages"],
                [
                    {
                        "id": "conan_engine",
                        "os": "darwin",
                        "arch": "arm64",
                        "version": "1.3.0-42",
                        "url": (
                            "https://artifactory.example/repo/main/42/"
                            "conan_engine_darwin_arm64.zip"
                        ),
                    },
                    {
                        "id": "slt-cli",
                        "os": "linux",
                        "arch": "amd64",
                        "version": "1.3.0-42",
                        "url": (
                            "https://artifactory.example/repo/main/42/"
                            "slt-cli_linux_amd64.zip"
                        ),
                    },
                ],
            )

    def test_site_root_url_uses_artifactory_environment(self):
        with mock.patch.dict(
            os.environ,
            {
                "ARTIFACTORY_URL": "https://artifactory.example/artifactory/",
                "ARTIFACTORY_BASE": "repo/slt",
            },
        ):
            self.assertEqual(
                build.site_root_url("main/42/"),
                "https://artifactory.example/artifactory/repo/slt/main/42/",
            )


class FrontendAndAppTests(unittest.TestCase):
    def test_frontend_runs_fresh_build_and_stages_reports(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            frontend = projects / build.FRONTEND_DIR
            frontend.mkdir()
            output = projects / "target" / "test"
            commands = []

            def fake_run(command, cwd, env=None):
                commands.append((command, cwd))
                if command[-2:] == ["run", "test:unit:ci"]:
                    (frontend / "coverage").mkdir()
                    (frontend / "junit-report.xml").write_text(
                        "<testsuites/>", encoding="utf-8"
                    )
                    (frontend / "coverage" / "lcov.info").write_text(
                        "TN:\n", encoding="utf-8"
                    )
                return 0

            with mock.patch.object(
                build, "require_executable", return_value="npm"
            ), mock.patch.object(build, "run_streaming", side_effect=fake_run):
                result = build.run_frontend_tests(projects, "npm", output)

            self.assertEqual(result, 0)
            self.assertEqual(
                [command for command, _cwd in commands],
                [
                    ["npm", "ci"],
                    ["npm", "run", "build"],
                    ["npm", "run", "test:unit:ci"],
                ],
            )
            self.assertTrue((output / "frontend" / "junit.xml").is_file())
            self.assertTrue((output / "frontend" / "lcov.info").is_file())

    def test_frontend_fails_closed_when_report_is_missing(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / build.FRONTEND_DIR).mkdir()
            with mock.patch.object(
                build, "require_executable", return_value="npm"
            ), mock.patch.object(build, "run_streaming", return_value=0):
                with self.assertRaisesRegex(ValueError, "frontend JUnit"):
                    build.run_frontend_tests(projects, "npm", projects / "target")

    def test_frontend_build_preserves_tracked_output_ignore_file(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            frontend = root / "slt_gui"
            output = root / "public"
            frontend.mkdir()
            output.mkdir()
            ignore = output / ".gitignore"
            original = b"*\n!.gitignore"
            ignore.write_bytes(original)

            def fake_build(*_args, **_kwargs):
                ignore.unlink()
                return 0

            with mock.patch.object(
                build, "run_streaming", side_effect=fake_build
            ):
                result = build.build_frontend("npm", frontend, output)

            self.assertEqual(result, 0)
            self.assertEqual(ignore.read_bytes(), original)

    def test_app_test_writes_junit_report(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / build.APP_DIR).mkdir()
            output = projects / "target" / "test"
            captured = {}

            def fake_to_file(command, cwd, destination):
                captured.update(command=command, cwd=cwd, destination=destination)
                destination.write_text("<testsuites/>", encoding="utf-8")
                return 0

            with mock.patch.object(
                build, "require_executable", return_value="node"
            ), mock.patch.object(build, "run_to_file", side_effect=fake_to_file):
                result = build.run_app_tests(projects, "node", output)

            self.assertEqual(result, 0)
            self.assertIn("--test-reporter=junit", captured["command"])
            self.assertEqual(captured["destination"], output / "app" / "junit.xml")

    def test_all_tests_stop_after_frontend_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            with mock.patch.object(
                build, "run_frontend_tests", return_value=7
            ), mock.patch.object(build, "run_app_tests") as app, mock.patch.object(
                build, "run_tests"
            ) as go_tests:
                result = build.run_all_tests(
                    projects, "go", "npm", "node", "go-junit-report"
                )
            self.assertEqual(result, 7)
            app.assert_not_called()
            go_tests.assert_not_called()


class SonarTests(unittest.TestCase):
    def make_projects(self, root):
        projects = Path(root)
        test_output = projects / "target" / "test"
        frontend_output = test_output / "frontend"
        frontend_root = projects / build.FRONTEND_DIR
        frontend_output.mkdir(parents=True)
        frontend_root.mkdir()
        for path in (
            test_output / build.GO_COVERAGE_NAME,
            test_output / build.GO_JUNIT_NAME,
            test_output / build.GO_TEST_JSON_NAME,
            frontend_output / build.FRONTEND_COVERAGE_NAME,
            frontend_output / build.FRONTEND_JUNIT_NAME,
        ):
            path.write_text("report\n", encoding="utf-8")
        (projects / build.SONAR_PROPERTIES_FILE).write_text(
            "sonar.projectKey=go\n", encoding="utf-8"
        )
        (frontend_root / build.SONAR_PROPERTIES_FILE).write_text(
            "sonar.projectKey=gui\n", encoding="utf-8"
        )
        return projects

    def test_scans_both_projects_and_waits_for_quality_gates(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            calls = []

            def fake_run(command, cwd, env=None):
                calls.append((command, cwd, env))
                return 0

            environment = {
                "SONAR_TOKEN": "secret",
                "SONAR_HOST_URL": "https://sonar.example.test",
                "GITHUB_REF_NAME": "main",
            }
            with mock.patch.dict(os.environ, environment, clear=True), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(build, "run_streaming", side_effect=fake_run):
                result = build.run_sonar_scans(projects, "sonar-scanner")

            self.assertEqual(result, 0)
            self.assertEqual(len(calls), 2)
            for command, _cwd, env in calls:
                self.assertIn("-Dsonar.qualitygate.wait=true", command)
                self.assertIn("-Dsonar.branch.name=main", command)
                self.assertEqual(env["SONAR_TOKEN"], "secret")

    def test_sonarcloud_configuration_is_provider_neutral(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            calls = []
            environment = sonarcloud_environment(
                SONAR_HOST_URL="https://sonarcloud.io",
                GITHUB_REF_NAME="main",
            )
            with mock.patch.dict(os.environ, environment, clear=True), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(
                build,
                "run_streaming",
                side_effect=lambda command, cwd, env=None: calls.append(command) or 0,
            ):
                result = build.run_sonar_scans(projects, "sonar-scanner")

            self.assertEqual(result, 0)
            self.assertIn("-Dsonar.organization=siliconlabs", calls[0])
            self.assertIn("-Dsonar.projectKey=cloud-go", calls[0])
            self.assertIn("-Dsonar.projectKey=cloud-gui", calls[1])

    def test_sonarcloud_requires_organization_and_both_project_keys(self):
        required = (
            "SONAR_ORGANIZATION",
            "SONAR_GO_PROJECT_KEY",
            "SONAR_GUI_PROJECT_KEY",
        )
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            for missing in required:
                with self.subTest(missing=missing):
                    environment = {
                        "SONAR_TOKEN": "cloud-token",
                        "SONAR_HOST_URL": "https://sonarcloud.io",
                        "SONAR_ORGANIZATION": "siliconlabs",
                        "SONAR_GO_PROJECT_KEY": "cloud-go",
                        "SONAR_GUI_PROJECT_KEY": "cloud-gui",
                    }
                    del environment[missing]
                    with mock.patch.dict(
                        os.environ, environment, clear=True
                    ), mock.patch.object(
                        build, "require_executable", return_value="sonar-scanner"
                    ):
                        with self.assertRaisesRegex(ValueError, missing):
                            build.run_sonar_scans(projects, "sonar-scanner")

    def test_missing_frontend_settings_fails_before_scans(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            (projects / build.FRONTEND_DIR / build.SONAR_PROPERTIES_FILE).unlink()
            run_streaming = mock.Mock()
            with mock.patch.dict(
                os.environ, sonarcloud_environment(), clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(build, "run_streaming", run_streaming):
                with self.assertRaisesRegex(ValueError, "Sonar settings not found"):
                    build.run_sonar_scans(projects, "sonar-scanner")

            run_streaming.assert_not_called()

    def test_second_quality_gate_failure_fails_command(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            run_streaming = mock.Mock(side_effect=[0, 2])
            with mock.patch.dict(
                os.environ, sonarcloud_environment(), clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(build, "run_streaming", run_streaming):
                result = build.run_sonar_scans(projects, "sonar-scanner")
            self.assertEqual(result, 2)
            self.assertEqual(run_streaming.call_count, 2)

    def test_first_quality_gate_failure_still_runs_second_scan(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            run_streaming = mock.Mock(side_effect=[2, 0])
            stdout = io.StringIO()
            stderr = io.StringIO()
            with mock.patch.dict(
                os.environ, sonarcloud_environment(), clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(
                build, "run_streaming", run_streaming
            ), redirect_stdout(stdout), redirect_stderr(stderr):
                result = build.run_sonar_scans(projects, "sonar-scanner")

            self.assertEqual(result, 2)
            self.assertEqual(run_streaming.call_count, 2)
            self.assertIn("Go Sonar analysis or quality gate failed", stderr.getvalue())
            self.assertNotIn(
                "frontend Sonar analysis or quality gate failed", stderr.getvalue()
            )
            self.assertIn("FAILURE", stdout.getvalue())

    def test_both_quality_gate_failures_return_first_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(tmp)
            run_streaming = mock.Mock(side_effect=[2, 3])
            stdout = io.StringIO()
            stderr = io.StringIO()
            with mock.patch.dict(
                os.environ, sonarcloud_environment(), clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(
                build, "run_streaming", run_streaming
            ), redirect_stdout(stdout), redirect_stderr(stderr):
                result = build.run_sonar_scans(projects, "sonar-scanner")

            self.assertEqual(result, 2)
            self.assertEqual(run_streaming.call_count, 2)
            self.assertIn("Go Sonar analysis or quality gate failed", stderr.getvalue())
            self.assertIn(
                "frontend Sonar analysis or quality gate failed", stderr.getvalue()
            )
            self.assertIn("FAILURE", stdout.getvalue())

    def test_pull_request_arguments_require_complete_metadata(self):
        with mock.patch.dict(
            os.environ,
            {
                "GITHUB_EVENT_NAME": "pull_request",
                "GITHUB_REF": "refs/pull/123/merge",
                "GITHUB_HEAD_REF": "feature",
                "GITHUB_BASE_REF": "main",
            },
            clear=True,
        ):
            self.assertEqual(
                build.sonar_reference_arguments(),
                [
                    "-Dsonar.pullrequest.key=123",
                    "-Dsonar.pullrequest.branch=feature",
                    "-Dsonar.pullrequest.base=main",
                ],
            )

    def test_explicit_pull_request_arguments_include_revision(self):
        environment = {
            "SONAR_PR_KEY": "42",
            "SONAR_PR_BRANCH": "feature/fork-scan",
            "SONAR_PR_BASE": "main",
            "SONAR_SCM_REVISION": "a" * 40,
        }
        with mock.patch.dict(os.environ, environment, clear=True):
            self.assertEqual(
                build.sonar_reference_arguments(),
                [
                    "-Dsonar.pullrequest.key=42",
                    "-Dsonar.pullrequest.branch=feature/fork-scan",
                    "-Dsonar.pullrequest.base=main",
                    f"-Dsonar.scm.revision={'a' * 40}",
                ],
            )

    def test_explicit_pull_request_arguments_fail_closed(self):
        with mock.patch.dict(
            os.environ,
            {
                "SONAR_PR_KEY": "42",
                "SONAR_PR_BRANCH": "feature",
            },
            clear=True,
        ):
            with self.assertRaisesRegex(ValueError, "number, head, and base"):
                build.sonar_reference_arguments()

        with mock.patch.dict(
            os.environ,
            {
                "SONAR_PR_KEY": "42",
                "SONAR_PR_BRANCH": "feature",
                "SONAR_PR_BASE": "main",
                "SONAR_SCM_REVISION": "not-a-sha",
            },
            clear=True,
        ):
            with self.assertRaisesRegex(ValueError, "40-character SHA"):
                build.sonar_reference_arguments()

    def test_scans_separate_source_reports_and_trusted_settings(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            source = self.make_projects(root / "source")
            reports = source / "target" / "test"
            trusted = root / "trusted"
            (trusted / build.FRONTEND_DIR).mkdir(parents=True)
            (trusted / build.SONAR_PROPERTIES_FILE).write_text(
                "sonar.projectKey=trusted-go\n", encoding="utf-8"
            )
            (
                trusted / build.FRONTEND_DIR / build.SONAR_PROPERTIES_FILE
            ).write_text("sonar.projectKey=trusted-gui\n", encoding="utf-8")
            calls = []

            with mock.patch.dict(
                os.environ,
                sonarcloud_environment(SONAR_BRANCH="main"),
                clear=True,
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(
                build,
                "run_streaming",
                side_effect=lambda command, cwd, env=None: calls.append(
                    (command, cwd)
                )
                or 0,
            ):
                result = build.run_sonar_scans(
                    source,
                    "sonar-scanner",
                    reports_roots=[reports],
                    settings_root=trusted,
                )

            self.assertEqual(result, 0)
            self.assertIn(
                f"-Dproject.settings={trusted / build.SONAR_PROPERTIES_FILE}",
                calls[0][0],
            )
            self.assertIn(
                (
                    "-Dsonar.javascript.lcov.reportPaths="
                    f"{(reports / 'frontend' / build.FRONTEND_COVERAGE_NAME).resolve().as_posix()}"
                ),
                calls[1][0],
            )
            self.assertEqual(calls[0][1], source)
            self.assertEqual(calls[1][1], source / build.FRONTEND_DIR)

    def test_scans_all_go_report_roots(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(Path(tmp) / "source")
            linux = projects / "target" / "test"
            windows = Path(tmp) / "reports" / "windows"
            darwin = Path(tmp) / "reports" / "darwin"
            for root in (windows, darwin):
                root.mkdir(parents=True)
                (root / build.GO_COVERAGE_NAME).write_text(
                    "mode: atomic\n", encoding="utf-8"
                )
                (root / build.GO_TEST_JSON_NAME).write_text(
                    '{"Action":"pass"}\n', encoding="utf-8"
                )
            calls = []

            with mock.patch.dict(
                os.environ, sonarcloud_environment(), clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(
                build,
                "run_streaming",
                side_effect=lambda command, cwd, env=None: calls.append(command) or 0,
            ):
                result = build.run_sonar_scans(
                    projects,
                    "sonar-scanner",
                    reports_roots=[linux, windows, darwin],
                )

            self.assertEqual(result, 0)
            coverage_argument = next(
                value
                for value in calls[0]
                if value.startswith("-Dsonar.go.coverage.reportPaths=")
            )
            tests_argument = next(
                value
                for value in calls[0]
                if value.startswith("-Dsonar.go.tests.reportPaths=")
            )
            for root in (linux, windows, darwin):
                self.assertIn(
                    (root / build.GO_COVERAGE_NAME).resolve().as_posix(),
                    coverage_argument,
                )
                self.assertIn(
                    (root / build.GO_TEST_JSON_NAME).resolve().as_posix(),
                    tests_argument,
                )

    def test_missing_additional_go_report_fails_closed(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = self.make_projects(Path(tmp) / "source")
            windows = Path(tmp) / "reports" / "windows"
            windows.mkdir(parents=True)
            (windows / build.GO_TEST_JSON_NAME).write_text(
                '{"Action":"pass"}\n', encoding="utf-8"
            )

            with mock.patch.dict(
                os.environ, {"SONAR_TOKEN": "secret"}, clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ):
                with self.assertRaisesRegex(
                    ValueError, r"Go coverage .*missing or empty"
                ):
                    build.run_sonar_scans(
                        projects,
                        "sonar-scanner",
                        reports_roots=[projects / "target" / "test", windows],
                    )


class ForkReportValidationTests(unittest.TestCase):
    def make_artifact(self, root: Path):
        values = {}
        for name in validate_fork_reports.REPORT_NAMES:
            report = root / name
            report.parent.mkdir(parents=True, exist_ok=True)
            report.write_text(f"report:{name}\n", encoding="utf-8")
            values[name] = hashlib.sha256(report.read_bytes()).hexdigest()
        metadata = {
            "schema": validate_fork_reports.REPORT_SCHEMA,
            "pr_number": "46",
            "head_repository": "contributor/slt",
            "head_ref": "feature/fork-scan",
            "head_sha": "a" * 40,
            "base_repository": "SiliconLabsSoftware/slt",
            "base_ref": "main",
            "reports": values,
        }
        (root / "fork-pr-metadata.json").write_text(
            json.dumps(metadata), encoding="utf-8"
        )
        return metadata

    @staticmethod
    def response(metadata):
        payload = {
            "head": {
                "repo": {"full_name": metadata["head_repository"]},
                "ref": metadata["head_ref"],
                "sha": metadata["head_sha"],
            },
            "base": {
                "repo": {"full_name": metadata["base_repository"]},
                "ref": metadata["base_ref"],
            },
        }
        response = mock.MagicMock()
        response.__enter__.return_value = io.BytesIO(
            json.dumps(payload).encode("utf-8")
        )
        return response

    def validate(self, root, metadata):
        return validate_fork_reports.validate_fork_reports(
            root,
            "SiliconLabsSoftware/slt",
            "contributor/slt",
            "feature/fork-scan",
            "https://api.github.test",
            "token",
            urlopen=lambda request, timeout: self.response(metadata),
        )

    def test_validates_manifest_reports_and_pull_request(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            metadata = self.make_artifact(root)
            values = self.validate(root, metadata)

            self.assertEqual(values["pr_number"], "46")
            self.assertEqual(values["head_sha"], "a" * 40)
            self.assertEqual(values["base_ref"], "main")

    def test_rejects_report_hash_mismatch(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            metadata = self.make_artifact(root)
            (root / "windows" / "coverage.out").write_text(
                "tampered\n", encoding="utf-8"
            )

            with self.assertRaisesRegex(ValueError, "hash mismatch: windows/coverage"):
                self.validate(root, metadata)

    def test_requires_inventory_and_nonempty_reports_for_each_os(self):
        for name in (
            "coverage.out",
            "windows/coverage.out",
            "windows/go-test.json",
            "darwin/coverage.out",
            "darwin/go-test.json",
        ):
            for change in ("unlisted", "missing", "empty"):
                with (
                    self.subTest(name=name, change=change),
                    tempfile.TemporaryDirectory() as tmp,
                ):
                    root = Path(tmp)
                    metadata = self.make_artifact(root)
                    report = root / name
                    if change == "unlisted":
                        del metadata["reports"][name]
                        (root / "fork-pr-metadata.json").write_text(
                            json.dumps(metadata), encoding="utf-8"
                        )
                        error = "report inventory is invalid"
                    else:
                        if change == "missing":
                            report.unlink()
                        else:
                            report.write_bytes(b"")
                        error = "report is missing or empty:"
                    with self.assertRaisesRegex(ValueError, error):
                        self.validate(root, metadata)

    def test_rejects_workflow_and_api_metadata_mismatch(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            metadata = self.make_artifact(root)
            with self.assertRaisesRegex(ValueError, "workflow run"):
                validate_fork_reports.validate_fork_reports(
                    root,
                    "SiliconLabsSoftware/slt",
                    "different/slt",
                    "feature/fork-scan",
                    "https://api.github.test",
                    "token",
                )

            api_metadata = dict(metadata)
            api_metadata["head_sha"] = "b" * 40
            with self.assertRaisesRegex(ValueError, "head_sha"):
                self.validate(root, api_metadata)

    def test_validated_fork_reports_feed_trusted_sonar_control(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            reports = root / "fork-reports"
            metadata = self.make_artifact(reports)
            source = root / "source" / "projects"
            (source / build.FRONTEND_DIR).mkdir(parents=True)
            trusted = root / "trusted" / "projects"
            (trusted / build.FRONTEND_DIR).mkdir(parents=True)
            (trusted / build.SONAR_PROPERTIES_FILE).write_text(
                "sonar.projectKey=trusted-go\n", encoding="utf-8"
            )
            (
                trusted / build.FRONTEND_DIR / build.SONAR_PROPERTIES_FILE
            ).write_text("sonar.projectKey=trusted-gui\n", encoding="utf-8")

            validated = self.validate(reports, metadata)
            report_roots = [reports, reports / "windows", reports / "darwin"]
            calls = []
            environment = sonarcloud_environment(
                SONAR_TOKEN="local-simulation",
                SONAR_PR_KEY=validated["pr_number"],
                SONAR_PR_BRANCH=validated["head_ref"],
                SONAR_PR_BASE=validated["base_ref"],
                SONAR_SCM_REVISION=validated["head_sha"],
            )
            with mock.patch.dict(
                os.environ, environment, clear=True
            ), mock.patch.object(
                build, "require_executable", return_value="sonar-scanner"
            ), mock.patch.object(
                build,
                "run_streaming",
                side_effect=lambda command, cwd, env=None: calls.append(
                    (command, cwd, env)
                )
                or 0,
            ):
                result = build.run_sonar_scans(
                    source,
                    "sonar-scanner",
                    reports_roots=report_roots,
                    settings_root=trusted,
                )

            self.assertEqual(result, 0)
            self.assertEqual(len(calls), 2)
            go_command, go_cwd, go_env = calls[0]
            frontend_command, frontend_cwd, frontend_env = calls[1]
            for property_name, filename in (
                ("sonar.go.coverage.reportPaths", build.GO_COVERAGE_NAME),
                ("sonar.go.tests.reportPaths", build.GO_TEST_JSON_NAME),
            ):
                paths = ",".join(
                    (root / filename).resolve().as_posix() for root in report_roots
                )
                self.assertIn(f"-D{property_name}={paths}", go_command)
            self.assertNotIn(
                (reports / build.FILTERED_COVERAGE_NAME).resolve().as_posix(),
                " ".join(go_command),
            )
            self.assertIn(
                f"-Dproject.settings={trusted / build.SONAR_PROPERTIES_FILE}",
                go_command,
            )
            self.assertIn(
                (
                    "-Dsonar.javascript.lcov.reportPaths="
                    f"{(reports / 'frontend' / build.FRONTEND_COVERAGE_NAME).resolve().as_posix()}"
                ),
                frontend_command,
            )
            for command in (go_command, frontend_command):
                self.assertIn("-Dsonar.pullrequest.key=46", command)
                self.assertIn(
                    "-Dsonar.pullrequest.branch=feature/fork-scan", command
                )
                self.assertIn("-Dsonar.pullrequest.base=main", command)
                self.assertIn(f"-Dsonar.scm.revision={'a' * 40}", command)
            self.assertEqual(go_cwd, source)
            self.assertEqual(frontend_cwd, source / build.FRONTEND_DIR)
            self.assertEqual(go_env["SONAR_TOKEN"], "local-simulation")
            self.assertEqual(frontend_env["SONAR_TOKEN"], "local-simulation")


class WorkflowContractTests(unittest.TestCase):
    @staticmethod
    def workflow(name):
        return (
            Path(__file__).resolve().parent / ".github" / "workflows" / name
        ).read_text(encoding="utf-8")

    def assert_validation_matrix(self, job, artifact_prefix):
        for platform, runner, mode, suffix in (
            ("linux", "ubuntu-latest", "--test", ""),
            ("windows", "windows-latest", "--test-go-only", ".exe"),
            ("darwin", "macos-latest", "--test-go-only", ""),
        ):
            self.assertIn(
                f"          - platform: {platform}\n"
                f"            runner: {runner}\n"
                f"            test_mode: {mode}\n"
                f'            junit_suffix: "{suffix}"\n',
                job,
            )
        self.assertIn("fail-fast: false", job)
        self.assertIn("runs-on: ${{ matrix.runner }}", job)
        self.assertIn("python -m unittest -v test_build.py", job)
        self.assertIn("run: python build.py\n", job)
        self.assertIn(
            "- name: Test and generate reports\n"
            "        env:\n"
            "          PYTHONIOENCODING: utf-8\n"
            "        run: >-\n"
            "          python build.py ${{ matrix.test_mode }}\n",
            job,
        )
        self.assertIn(
            '--go-junit-bin "$(go env GOPATH)/bin/go-junit-report'
            '${{ matrix.junit_suffix }}"',
            job,
        )
        self.assertIn(f"name: {artifact_prefix}-${{{{ matrix.platform }}}}", job)

    def test_report_step_streams_unicode_to_redirected_stdout(self):
        output = "\u2588\u2588 GUI starting"
        event = json.dumps({"Action": "output", "Output": output})
        completed = subprocess.run(
            [
                sys.executable,
                "-c",
                "import sys; from build import print_go_test_event; "
                "print_go_test_event(sys.argv[1])",
                event,
            ],
            cwd=Path(__file__).resolve().parent,
            env={**os.environ, "PYTHONIOENCODING": "utf-8"},
            capture_output=True,
            check=True,
        )
        self.assertEqual(completed.stdout, output.encode("utf-8"))

    def assert_release_matrix(self, job, dependency):
        self.assertIn(f"needs: [{dependency}]", job)
        self.assertIn("runs-on: ${{ matrix.runner }}", job)
        for name, runner, artifact in (
            ("Linux", "ubuntu-latest", "linux"),
            ("Windows", "windows-latest", "windows"),
            ("macOS", "macos-latest", "macos"),
        ):
            self.assertIn(
                f"          - name: {name}\n"
                f"            runner: {runner}\n"
                f"            artifact: {artifact}\n",
                job,
            )
        self.assertIn('node-version: "22.12.0"', job)
        self.assertIn(
            'python build.py --release --build-number "${{ github.run_number }}"',
            job,
        )
        self.assertIn("name: slt-release-${{ matrix.artifact }}", job)
        self.assertIn("projects/target/release/*.zip", job)
        self.assertIn("projects/target/release/*.sha256", job)
        self.assertIn("if-no-files-found: error", job)

    def assert_sonar_report_roots(self, job, root):
        self.assertIn(
            f"          --sonar-reports-root {root}\n"
            f"          --sonar-reports-root {root}/windows\n"
            f"          --sonar-reports-root {root}/darwin\n",
            job,
        )

    def test_frontend_dependencies_use_only_public_npm(self):
        repo_root = Path(__file__).resolve().parent
        npmrc = (repo_root / "projects" / "slt_gui" / ".npmrc").read_text(
            encoding="utf-8"
        )
        package_lock = json.loads(
            (repo_root / "projects" / "slt_gui" / "package-lock.json").read_text(
                encoding="utf-8"
            )
        )

        self.assertIn("registry=https://registry.npmjs.org/", npmrc)
        self.assertNotIn("strict-ssl=false", npmrc)
        self.assertNotIn("artifactory", npmrc.lower())
        resolved_urls = [
            package["resolved"]
            for package in package_lock["packages"].values()
            if "resolved" in package
        ]
        self.assertTrue(resolved_urls)
        for resolved in resolved_urls:
            self.assertTrue(
                resolved.startswith("https://registry.npmjs.org/"),
                resolved,
            )

    def test_fork_producer_is_public_and_credential_free(self):
        workflow = self.workflow("02-Fork-PR-Validation.yml")
        validation, rest = workflow.split("\n  collect-reports:\n", 1)
        collection, rest = rest.split("\n  release:\n", 1)
        release, _ = rest.split("\n  release-app:\n", 1)

        self.assertIn("name: 02-Fork-PR-Validation", workflow)
        self.assert_validation_matrix(validation, "slt-fork-validation")
        self.assert_release_matrix(release, "collect-reports")
        self.assertIn("runs-on: ubuntu-latest", collection)
        self.assertIn("needs: [public-pr-validation]", collection)
        self.assertIn(
            "github.event.pull_request.head.repo.full_name != github.repository",
            workflow,
        )
        self.assertIn(
            "repository: ${{ github.repository }}", workflow
        )
        self.assertIn(
            "ref: refs/pull/${{ github.event.pull_request.number }}/head",
            workflow,
        )
        self.assertIn("Verify exact fork head", workflow)
        self.assertIn(
            "EXPECTED_HEAD_SHA: ${{ github.event.pull_request.head.sha }}",
            workflow,
        )
        self.assertLess(
            workflow.index("Verify exact fork head"),
            workflow.index("Install Go"),
        )
        self.assertIn("cache: false", workflow)
        self.assertIn("    permissions:\n      contents: read", workflow)
        self.assertNotIn("silabs-internal", workflow)
        self.assertNotIn("id-token: write", workflow)
        self.assertNotIn("VAULT_SECRET_CONFIG", workflow)
        self.assertNotIn("SONAR_TOKEN", workflow)
        self.assertIn("fork-pr-metadata.json", collection)
        self.assertIn(
            "from ci.validate_fork_reports import REPORT_NAMES, REPORT_SCHEMA",
            collection,
        )
        for platform in ("linux", "windows", "darwin"):
            self.assertIn(
                f"name: slt-fork-validation-{platform}\n"
                f"          path: platform-reports/{platform}\n",
                collection,
            )
        self.assertNotRegex(release, r"uses:\s+\S+@v\d+(?:\.\d+)*")
        for action in (
            "actions/checkout@11d5960a326750d5838078e36cf38b85af677262",
            "actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff",
            "actions/setup-node@49933ea5288caeca8642d1e84afbd3f7d6820020",
            "actions/setup-python@a26af69be951a213d495a4c3e4e4022e16d87065",
            "actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02",
        ):
            self.assertIn(action, release)
        self.assertIn("name: slt-fork-validation\n", collection)

    def test_fork_desktop_packaging_is_unsigned_and_nonblocking(self):
        workflow = self.workflow("02-Fork-PR-Validation.yml")
        required, desktop = workflow.split("\n  release-app:\n", 1)
        self.assertNotIn("continue-on-error:", required)
        self.assertIn("\n    continue-on-error: true\n", desktop)
        self.assertIn("\n    needs: [release]\n", desktop)
        self.assertIn("fail-fast: false", desktop)
        self.assertIn("contents: read", desktop)
        self.assertIn("persist-credentials: false", desktop)
        self.assertIn("Verify exact fork head", desktop)
        self.assertIn('node-version: "22.12.0"', desktop)
        self.assertIn("name: slt-release-${{ matrix.release_artifact }}", desktop)
        self.assertNotIn("run-id:", desktop)
        self.assertNotIn("github-token:", desktop)
        self.assertNotIn("secrets.", desktop)
        self.assertNotIn("build.py", desktop)
        self.assertIn("run: npm ci", desktop)
        self.assertIn(
            "${{ matrix.npm_command }} run dist -- ${{ matrix.builder_args }} --publish never",
            desktop,
        )
        self.assertIn('CSC_IDENTITY_AUTO_DISCOVERY: "false"', desktop)
        self.assertIn('REQUIRE_SIGN_WINDOWS: "false"', desktop)
        self.assertIn('REQUIRE_NOTARIZE: "false"', desktop)
        self.assertIn(
            "name: slt-app-${{ matrix.platform }}-${{ matrix.arch }}-unsigned",
            desktop,
        )
        self.assertLess(
            desktop.index("Verify desktop installers"),
            desktop.index("Upload unsigned desktop installers"),
        )
        for platform, arch, runner, npm_command, artifact, args in (
            ("linux", "amd64", "ubuntu-latest", "npm", "linux", "--linux --x64"),
            ("linux", "arm64", "ubuntu-24.04-arm", "npm", "linux", "--linux --arm64"),
            (
                "windows", "amd64", "windows-latest", "npm.cmd", "windows",
                "--win --x64 -c.win.signExecutable=false",
            ),
            (
                "darwin", "amd64", "macos-15-intel", "npm", "macos",
                "--mac --x64 -c.mac.identity=null -c.mac.notarize=false",
            ),
            (
                "darwin", "arm64", "macos-latest", "npm", "macos",
                "--mac --arm64 -c.mac.identity=null -c.mac.notarize=false",
            ),
        ):
            with self.subTest(platform=platform, arch=arch):
                self.assertIn(
                    f"          - platform: {platform}\n"
                    f"            arch: {arch}\n"
                    f"            runner: {runner}\n"
                    f"            npm_command: {npm_command}\n"
                    f"            release_artifact: {artifact}\n"
                    f"            builder_args: {args}\n",
                    desktop,
                )

    def test_fork_desktop_stages_only_the_matching_cli(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for platform, (architectures, _) in fork_desktop_artifacts.TARGETS.items():
                executable = "slt.exe" if platform == "windows" else "slt"
                for arch in architectures:
                    with self.subTest(platform=platform, arch=arch):
                        archive = root / f"slt-cli_{platform}_{arch}.zip"
                        contents = f"{platform}-{arch}".encode()
                        with zipfile.ZipFile(archive, "w") as cli_zip:
                            cli_zip.writestr(executable, contents)
                        fork_desktop_artifacts.stage_cli(root, root, platform, arch)
                        staged = root / executable
                        self.assertEqual(staged.read_bytes(), contents)
                        if os.name != "nt" and platform != "windows":
                            self.assertTrue(os.access(staged, os.X_OK))
            with zipfile.ZipFile(root / "slt-cli_windows_amd64.zip", "w") as cli_zip:
                cli_zip.writestr("not-slt.exe", b"unexpected")
            with self.assertRaisesRegex(ValueError, "must contain only"):
                fork_desktop_artifacts.stage_cli(root, root, "windows", "amd64")
            with self.assertRaisesRegex(ValueError, "unsupported desktop target"):
                fork_desktop_artifacts.stage_cli(root, root, "windows", "arm64")

    def test_fork_desktop_requires_each_expected_installer(self):
        with tempfile.TemporaryDirectory() as tmp:
            dist = Path(tmp)
            for platform, suffixes in {
                "linux": (".AppImage", ".deb", ".zip"),
                "windows": (".exe",),
                "darwin": (".dmg", ".zip"),
            }.items():
                target_dist = dist / platform
                target_dist.mkdir()
                for suffix in suffixes:
                    installer = target_dist / f"Installer{suffix}"
                    installer.touch()
                    with self.assertRaisesRegex(
                        ValueError, f"missing nonempty {re.escape(suffix)}"
                    ):
                        fork_desktop_artifacts.verify_installers(target_dist, platform)
                    installer.write_bytes(b"packaged")
                fork_desktop_artifacts.verify_installers(target_dist, platform)

    def test_main_release_workflow_builds_tests_analyzes_and_archives(self):
        workflow = self.workflow("04-Main-Release-Validation.yml")
        validation, rest = workflow.split("\n  branch-sonar:\n", 1)
        sonar, release = rest.split("\n  release:\n", 1)
        self.assert_validation_matrix(validation, "slt-branch-validation")
        self.assert_release_matrix(release, "branch-sonar")

        self.assertIn("name: 04-Main-Release-Validation", workflow)
        self.assertIn(
            "push:\n"
            "    branches:\n"
            "      - main\n"
            "      - release/**\n",
            workflow,
        )
        self.assertIn("workflow_dispatch:", workflow)
        self.assertIn("group: ${{ github.workflow }}-${{ github.ref }}", workflow)
        self.assertIn("cancel-in-progress: true", workflow)
        self.assertIn("permissions:\n  contents: read", workflow)
        self.assertNotIn("contents: write", workflow)
        self.assertNotIn("id-token: write", workflow)
        self.assertIn("fetch-depth: 0", sonar)
        self.assertIn("persist-credentials: false", workflow)
        self.assertIn("needs: [validation]", sonar)
        self.assertIn("SONAR_BRANCH: ${{ github.ref_name }}", sonar)
        self.assertIn("SONAR_HOST_URL: ${{ vars.SONAR_URL }}", sonar)
        self.assertIn(
            "SONAR_ORGANIZATION: ${{ vars.SONAR_ORGANIZATION }}", sonar
        )
        self.assertIn(
            "SONAR_GO_PROJECT_KEY: ${{ vars.SONAR_GO_PROJECT_KEY }}", sonar
        )
        self.assertIn(
            "SONAR_GUI_PROJECT_KEY: ${{ vars.SONAR_GUI_PROJECT_KEY }}", sonar
        )
        self.assertEqual(
            workflow.count("SONAR_TOKEN: ${{ secrets.SONAR_TOKEN }}"), 1
        )
        self.assertNotIn("SONAR_TOKEN", validation)
        self.assertNotIn("SONAR_TOKEN", release)
        self.assertIn("npm install --global @sonar/scan@5.1.0", sonar)
        self.assertIn("python build.py --sonar", sonar)
        self.assert_sonar_report_roots(sonar, "branch-reports")
        for platform, directory in (
            ("linux", "branch-reports"),
            ("windows", "branch-reports/windows"),
            ("darwin", "branch-reports/darwin"),
        ):
            self.assertIn(
                f"name: slt-branch-validation-{platform}\n"
                f"          path: {directory}\n",
                sonar,
            )
        self.assertIn("if: ${{ always() }}", validation)

        self.assertEqual(workflow.count("retention-days: 14"), 2)
        self.assertNotIn("softprops/action-gh-release", workflow)

        for action in (
            "actions/checkout@11d5960a326750d5838078e36cf38b85af677262",
            "actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff",
            "actions/setup-node@49933ea5288caeca8642d1e84afbd3f7d6820020",
            "actions/setup-python@a26af69be951a213d495a4c3e4e4022e16d87065",
            "actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02",
        ):
            self.assertIn(action, validation)
            self.assertIn(action, release)

    def test_fork_consumer_uses_exact_run_and_trusted_control(self):
        workflow = self.workflow("05-Fork-PR-Sonar.yml")

        self.assertIn("workflow_run:", workflow)
        self.assertIn("workflow_dispatch:", workflow)
        self.assertIn(
            "workflows:\n"
            "      - 02-Fork-PR-Validation\n",
            workflow,
        )
        self.assertIn("github.event_name == 'workflow_run'", workflow)
        self.assertIn("github.event.workflow_run.conclusion == 'success'", workflow)
        self.assertIn(
            "github.event.workflow_run.head_repository.full_name != github.repository",
            workflow,
        )
        self.assertIn("run-id: ${{ github.event.workflow_run.id }}", workflow)
        self.assertIn("runs-on: ubuntu-latest", workflow)
        self.assertIn("trusted/ci/validate_fork_reports.py", workflow)
        self.assertIn(
            "ref: ${{ github.event.repository.default_branch }}", workflow
        )
        self.assertIn(
            "ref: refs/pull/${{ steps.validate.outputs.pr_number }}/head",
            workflow,
        )
        self.assertIn("repository: ${{ github.repository }}", workflow)
        self.assertIn("persist-credentials: false", workflow)
        self.assertEqual(workflow.count("allow-unsafe-pr-checkout: true"), 1)
        self.assertIn("Verify validated fork SHA", workflow)
        self.assertIn("working-directory: source", workflow)
        self.assertIn(
            "EXPECTED_HEAD_SHA: ${{ steps.validate.outputs.head_sha }}",
            workflow,
        )
        self.assertIn(
            "SONAR_HOST_URL: ${{ vars.SONAR_URL }}", workflow
        )
        self.assertIn(
            "SONAR_ORGANIZATION: ${{ vars.SONAR_ORGANIZATION }}", workflow
        )
        self.assertIn(
            "SONAR_GO_PROJECT_KEY: ${{ vars.SONAR_GO_PROJECT_KEY }}", workflow
        )
        self.assertIn(
            "SONAR_GUI_PROJECT_KEY: ${{ vars.SONAR_GUI_PROJECT_KEY }}", workflow
        )
        self.assertEqual(
            workflow.count("SONAR_TOKEN: ${{ secrets.SONAR_TOKEN }}"), 2
        )
        self.assertNotIn("silabs-internal", workflow)
        self.assertNotIn("github.event.repository.private == true", workflow)
        self.assertNotIn("silabs-EricR/slt", workflow)
        self.assertNotIn("id-token: write", workflow)
        self.assertNotIn("VAULT_SECRET_CONFIG", workflow)
        self.assertNotIn("Load SonarQube token from Vault", workflow)
        self.assertNotIn("python source/build.py", workflow)
        self.assertNotIn("npm ci", workflow)
        self.assertNotIn("go test", workflow)
        self.assertLess(
            workflow.index("Validate fork metadata and reports"),
            workflow.index("Checkout exact fork source without credentials"),
        )
        self.assertLess(
            workflow.index("Install Sonar scanner"),
            workflow.index("Checkout exact fork source without credentials"),
        )
        self.assertLess(
            workflow.index("Checkout exact fork source without credentials"),
            workflow.index("Verify validated fork SHA"),
        )
        self.assertLess(
            workflow.index("Verify validated fork SHA"),
            workflow.index("Analyze validated fork reports"),
        )
        self.assertIn("--sonar-settings-root trusted/projects", workflow)
        self.assert_sonar_report_roots(workflow, "fork-reports")
        self.assertIn("Bootstrap Main SonarCloud Analysis", workflow)
        self.assertIn(
            "github.ref_name == github.event.repository.default_branch",
            workflow,
        )
        self.assertIn("SONAR_BRANCH: main", workflow)
        self.assertIn("python3 build.py --sonar", workflow)

    def test_sonarcloud_contract_is_documented(self):
        workflow = self.workflow("05-Fork-PR-Sonar.yml")

        self.assertIn("SONAR_HOST_URL: ${{ vars.SONAR_URL }}", workflow)
        self.assertIn("secrets.SONAR_TOKEN", workflow)
        self.assertIn("SONAR_ORGANIZATION", workflow)
        self.assertIn("npm install --global @sonar/scan@5.1.0", workflow)
        self.assertIn("build.py --sonar", workflow)


class LocalCoverageGateTests(unittest.TestCase):
    def test_statement_coverage_percent_reads_total_line(self):
        output = (
            "slt/slt_cli/cmd/root.go:1:\tExecute\t0.0%\n"
            "total:\t\t\t\t\t\t\t(statements)\t\t\t90.1%\n"
        )
        self.assertEqual(build.statement_coverage_percent(output), 90.1)

    def test_unicode_function_name_does_not_break_coverage_total(self):
        result, stdout, _stderr, _original, _kept = self.run_profile_gate(
            "mode: atomic\nslt/slt_core/metadata/recipe.go:1.1,2.1 1 1\n",
            "",
            cover_stdout=(
                "slt/slt_core/metadata/recipe.go:275:\t"
                "MakeReсipeFromRef\t100.0%\n"
                "total:\t\t\t(statements)\t\t90.1%\n"
            ),
        )

        self.assertEqual(result, 0)
        self.assertIn("Statement coverage: 90.1%", stdout)

    def test_local_tests_pass_when_coverage_is_over_90(self):
        result, stdout = self.run_local_tests("90.1%")

        self.assertEqual(result, 0)
        self.assertIn("Statement coverage: 90.1%", stdout)
        self.assertLess(stdout.index("Statement coverage: 90.1%"), stdout.index("SUCCESS"))

    def test_local_tests_fail_when_coverage_is_90(self):
        result, stdout = self.run_local_tests("90.0%")

        self.assertEqual(result, 1)
        self.assertIn("Statement coverage: 90.0%", stdout)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_local_tests_fail_when_coverage_is_below_90(self):
        result, stdout = self.run_local_tests("89.9%")

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_local_tests_fail_when_coverage_profile_is_missing(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            with mock.patch.object(
                build, "workspace_modules", return_value=[Path("slt_cli")]
            ), mock.patch.object(build, "run_streaming", return_value=0):
                stdout = io.StringIO()
                with redirect_stdout(stdout), redirect_stderr(io.StringIO()):
                    result = build.run_tests(projects, "go")

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout.getvalue())
        self.assertNotIn("SUCCESS", stdout.getvalue())

    def test_local_tests_fail_when_coverage_total_is_missing(self):
        result, stdout = self.run_local_tests(None)

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_local_tests_fail_cleanly_when_cover_output_is_unavailable(self):
        result, stdout, stderr, _original, _kept = self.run_profile_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            cover_stdout=None,
        )

        self.assertEqual(result, 1)
        self.assertIn("go tool cover produced no output", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_failed_local_tests_skip_coverage_check(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            with mock.patch.object(
                build, "workspace_modules", return_value=[Path("slt_cli")]
            ), mock.patch.object(build, "run_streaming", return_value=1), mock.patch.object(
                build.subprocess, "run"
            ) as cover:
                stdout = io.StringIO()
                with redirect_stdout(stdout):
                    result = build.run_tests(projects, "go")

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout.getvalue())
        self.assertNotIn("SUCCESS", stdout.getvalue())
        cover.assert_not_called()

    def test_junit_path_generates_filtered_report_without_coverage_gates(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            output = projects / "target" / "test"
            (projects / "sonar-project.properties").write_text(
                "sonar.exclusions=**/*_mock.go\n", encoding="utf-8"
            )

            def write_reports(*_args, **_kwargs):
                output.mkdir(parents=True, exist_ok=True)
                (output / build.GO_COVERAGE_NAME).write_text(
                    "mode: atomic\n"
                    "slt/slt_cli/main.go:1.1,2.1 1 1\n"
                    "slt/slt_libs/util_mock.go:1.1,2.1 1 0\n",
                    encoding="utf-8",
                )
                (output / build.GO_JUNIT_NAME).write_text(
                    "<testsuites/>", encoding="utf-8"
                )
                (output / build.GO_TEST_JSON_NAME).write_text(
                    '{"Action":"pass","Package":"slt/example"}\n',
                    encoding="utf-8",
                )
                return 0

            with mock.patch.object(
                build, "workspace_modules", return_value=[Path("slt_cli")]
            ), mock.patch.object(
                build, "run_tests_with_junit", side_effect=write_reports
            ) as junit, mock.patch.object(
                build, "enforce_local_coverage"
            ) as enforce, mock.patch.object(
                build, "enforce_diff_coverage"
            ) as diff_coverage:
                stdout = io.StringIO()
                with redirect_stdout(stdout):
                    result = build.run_tests(projects, "go", go_junit_bin="go-junit-report")
                filtered = (output / build.FILTERED_COVERAGE_NAME).read_text(
                    encoding="utf-8"
                )

        self.assertEqual(result, 0)
        self.assertIn("SUCCESS", stdout.getvalue())
        junit.assert_called_once()
        enforce.assert_not_called()
        diff_coverage.assert_not_called()
        self.assertIn("slt/slt_cli/main.go:", filtered)
        self.assertNotIn("slt/slt_libs/util_mock.go:", filtered)

    def test_excluded_mock_statements_do_not_lower_the_total(self):
        profile = (
            "mode: atomic\n"
            "slt/slt_libs/mocks/util/util_mock.go:1.1,10.1 200 0\n"
            "slt/slt_cli/cmd/root.go:1.1,10.1 95 1\n"
            "slt/slt_cli/cmd/root.go:11.1,20.1 5 0\n"
        )
        unfiltered = self.profile_statement_percent(profile)
        filtered = self.profile_statement_percent(
            self.profile_without_paths_ending(profile, "_mock.go")
        )
        self.assertLess(unfiltered, build.LOCAL_COVERAGE_MINIMUM_PERCENT)
        self.assertGreater(filtered, build.LOCAL_COVERAGE_MINIMUM_PERCENT)

        result, stdout, _stderr, original, kept = self.run_profile_gate(
            profile, self.repo_exclusion_text()
        )

        self.assertEqual(result, 0)
        self.assertIn(f"Statement coverage: {filtered:.1f}%", stdout)
        self.assertIn("SUCCESS", stdout)
        self.assertEqual(original, profile)
        self.assertNotIn("_mock.go:", kept)
        self.assertIn("slt/slt_cli/cmd/root.go:", kept)

    def test_real_code_under_90_fails_when_covered_mocks_are_excluded(self):
        profile = (
            "mode: atomic\n"
            "slt/slt_libs/mocks/util/util_mock.go:1.1,10.1 1000 1\n"
            "slt/slt_cli/cmd/root.go:1.1,10.1 85 1\n"
            "slt/slt_cli/cmd/root.go:11.1,20.1 15 0\n"
        )
        unfiltered = self.profile_statement_percent(profile)
        filtered = self.profile_statement_percent(
            self.profile_without_paths_ending(profile, "_mock.go")
        )
        self.assertGreater(unfiltered, build.LOCAL_COVERAGE_MINIMUM_PERCENT)
        self.assertLess(filtered, build.LOCAL_COVERAGE_MINIMUM_PERCENT)

        result, stdout, _stderr, _original, kept = self.run_profile_gate(
            profile, self.repo_exclusion_text()
        )
        self.assertNotIn("_mock.go:", kept)

        self.assertEqual(result, 1)
        self.assertIn(f"Statement coverage: {filtered:.1f}%", stdout)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_each_sonar_exclusion_drops_only_its_matching_paths(self):
        cases = (
            ("**/*_test.go", "slt/slt_cli/cmd/root_test.go", "slt/slt_cli/cmd/root.go"),
            (
                "**/*_mock.go",
                "slt/slt_libs/mocks/util/util_mock.go",
                "slt/slt_libs/mocks/util/mock.go",
            ),
            (
                "**/vendor/**",
                "slt/slt_libs/vendor/mod/file.go",
                "slt/slt_libs/util/file.go",
            ),
            (
                "slt_web_server/main.go",
                "slt/slt_web_server/main.go",
                "slt/slt_web_server/daemon/main.go",
            ),
            (
                "**/conan_upgrade_output_generator.py",
                "slt/slt_engines/conan_engine/conan_upgrade_output_generator.py",
                "slt/slt_engines/conan_engine/cmd/root.go",
            ),
            (
                "slt_web_server/*.go",
                "slt/slt_web_server/main.go",
                "slt/slt_web_server/daemon/main.go",
            ),
        )
        for glob, dropped, kept in cases:
            with self.subTest(glob=glob, dropped=dropped):
                self.assert_profile_filter(glob, dropped, kept)

    def test_double_star_matches_zero_or_many_directories(self):
        pattern = build.sonar_exclusion_pattern("**/vendor/**")
        for path in ("vendor/file.go", "a/vendor/file.go", "a/b/vendor/c/d.go"):
            self.assertIsNotNone(pattern.match(path), path)
        for path in ("a/b/notvendor/c.go", "vendorfile/a.go", "a/vendor"):
            self.assertIsNone(pattern.match(path), path)

    def test_repo_exclusions_drop_generated_paths_and_keep_sources(self):
        projects = Path(__file__).resolve().parent / "projects"
        patterns = build.load_sonar_exclusions(projects)
        dropped = [
            "slt/root_test.go",
            "slt/slt_cli/cmd/root_test.go",
            "slt/slt_libs/mocks/util/util_mock.go",
            "slt/vendor/file.go",
            "slt/slt_libs/vendor/mod/file.go",
            "slt/slt_web_server/main.go",
            "slt/slt_engines/conan_engine/conan_upgrade_output_generator.py",
        ]
        kept = [
            "slt/slt_libs/mocks/util/mock.go",
            "slt/slt_cli/main.go",
            "slt/slt_web_server/daemon/main.go",
            "slt/slt_cli/cmd/root.go",
        ]
        with tempfile.TemporaryDirectory() as tmp:
            text = self.filter_paths(Path(tmp), patterns, dropped + kept)
        for path in dropped:
            self.assertNotIn(path + ":", text, path)
        for path in kept:
            self.assertIn(path + ":", text, path)
        self.assertEqual(text.count(":1.1,2.1 "), len(kept))
        self.assertIn("mode: atomic\n", text)

    def test_missing_sonar_properties_fails_closed(self):
        result, stdout, stderr, _original, _kept = self.run_profile_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            None,
        )

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)
        self.assertIn("sonar properties not found", stderr)

    def test_missing_sonar_exclusions_key_fails_closed(self):
        result, stdout, stderr, _original, _kept = self.run_profile_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            None,
            properties_text=(
                "sonar.projectKey=studio-gh-slt\n"
                "# sonar.exclusions=**/*_mock.go\n"
                "sonar.sources=slt_cli\n"
            ),
        )

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)
        self.assertIn("has no sonar.exclusions key", stderr)

    def test_empty_exclusions_keep_every_statement(self):
        profile = (
            "mode: atomic\n"
            "slt/slt_libs/mocks/util/util_mock.go:1.1,10.1 200 0\n"
            "slt/slt_cli/cmd/root.go:1.1,10.1 95 1\n"
            "slt/slt_cli/cmd/root.go:11.1,20.1 5 0\n"
        )
        unfiltered = self.profile_statement_percent(profile)
        self.assertLess(unfiltered, build.LOCAL_COVERAGE_MINIMUM_PERCENT)

        result, stdout, _stderr, _original, kept = self.run_profile_gate(
            profile, ""
        )

        self.assertEqual(result, 1)
        self.assertIn(f"Statement coverage: {unfiltered:.1f}%", stdout)
        self.assertIn("util_mock.go:", kept)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_filtered_profile_with_no_statements_fails_closed(self):
        profile = (
            "mode: atomic\n"
            "slt/slt_libs/mocks/util/util_mock.go:1.1,2.1 1 0\n"
        )
        result, stdout, stderr, original, kept = self.run_profile_gate(
            profile, "**/*_mock.go"
        )

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)
        self.assertIn("filtered coverage profile has no statements", stderr)
        self.assertEqual(original, profile)
        self.assertNotIn("util_mock.go:", kept)

    def test_exclusion_tokens_ignore_surrounding_whitespace(self):
        patterns = self.patterns_from(
            "sonar.exclusions= **/*_mock.go , slt_web_server/main.go \n"
        )
        self.assertTrue(
            build.coverage_path_excluded(
                "slt/slt_libs/mocks/util/util_mock.go", patterns
            )
        )
        self.assertTrue(
            build.coverage_path_excluded("slt/slt_web_server/main.go", patterns)
        )
        self.assertFalse(
            build.coverage_path_excluded("slt/slt_cli/cmd/root.go", patterns)
        )

    def test_added_lines_from_diff_reads_hunks_and_ignores_deletions(self):
        diff = (
            "diff --git a/projects/slt_cli/cmd/root.go "
            "b/projects/slt_cli/cmd/root.go\n"
            "--- a/projects/slt_cli/cmd/root.go\n"
            "+++ b/projects/slt_cli/cmd/root.go\n"
            "@@ -1,0 +2,3 @@\n"
            "+one\n"
            "+two\n"
            "+three\n"
            "@@ -20 +24 @@\n"
            "-old\n"
            "+new\n"
            "diff --git a/projects/slt_cli/cmd/old.go "
            "b/projects/slt_cli/cmd/old.go\n"
            "deleted file mode 100644\n"
            "--- a/projects/slt_cli/cmd/old.go\n"
            "+++ /dev/null\n"
            "@@ -1,2 +0,0 @@\n"
            "-gone\n"
            "-also\n"
            "diff --git a/projects/slt_cli/old.go b/projects/slt_cli/new.go\n"
            "rename from projects/slt_cli/old.go\n"
            "rename to projects/slt_cli/new.go\n"
            "--- a/projects/slt_cli/old.go\n"
            "+++ b/projects/slt_cli/new.go\n"
            "@@ -1 +1 @@\n"
            "-old\n"
            "+new\n"
        )
        added = build.added_lines_from_diff(diff)

        self.assertEqual(added["projects/slt_cli/cmd/root.go"], {2, 3, 4, 24})
        self.assertNotIn("projects/slt_cli/cmd/old.go", added)
        self.assertEqual(added["projects/slt_cli/new.go"], {1})
        self.assertNotIn("projects/slt_cli/old.go", added)

    def test_added_lines_that_look_like_headers_stay_hunk_content(self):
        diff = (
            "diff --git a/projects/slt_cli/cmd/root.go "
            "b/projects/slt_cli/cmd/root.go\n"
            "--- a/projects/slt_cli/cmd/root.go\n"
            "+++ b/projects/slt_cli/cmd/root.go\n"
            "@@ -0,0 +5,4 @@\n"
            "+first\n"
            "+++ counter\n"
            "+@@ -1 +9 @@\n"
            "+last\n"
            "@@ -20,2 +30,1 @@\n"
            "---- removed\n"
            "-+++ removed\n"
            "+replacement\n"
            "\\ No newline at end of file\n"
            "diff --git a/projects/slt_cli/cmd/other.go "
            "b/projects/slt_cli/cmd/other.go\n"
            "--- a/projects/slt_cli/cmd/other.go\n"
            "+++ b/projects/slt_cli/cmd/other.go\n"
            "@@ -3 +3 @@\n"
            "-old\n"
            "+new\n"
        )
        added = build.added_lines_from_diff(diff)

        self.assertEqual(
            added["projects/slt_cli/cmd/root.go"], {5, 6, 7, 8, 30}
        )
        self.assertEqual(added["projects/slt_cli/cmd/other.go"], {3})
        self.assertEqual(set(added), {
            "projects/slt_cli/cmd/root.go",
            "projects/slt_cli/cmd/other.go",
        })

    def test_context_lines_advance_the_new_line_number(self):
        diff = (
            "diff --git a/projects/a.go b/projects/a.go\n"
            "--- a/projects/a.go\n"
            "+++ b/projects/a.go\n"
            "@@ -1,3 +1,4 @@\n"
            " keep\n"
            "+added\n"
            " keep\n"
            " keep\n"
        )

        self.assertEqual(build.added_lines_from_diff(diff), {"projects/a.go": {2}})

    def test_coverage_diff_ignores_user_diff_configuration(self):
        calls = []

        def git_handler(command, **kwargs):
            calls.append(list(command))
            return self.git_result(
                command,
                stdout=self.go_addition_diff("slt_cli/cmd/root.go", 2),
            )

        with mock.patch.object(build.subprocess, "run", side_effect=git_handler):
            text = build.coverage_diff(Path("."), "abc123")

        self.assertIn("diff --git a/projects/", text)
        self.assertEqual(len(calls), 1)
        command = calls[0]
        self.assertEqual(command[:2], ["git", "diff"])
        for option in (
            "-U0",
            "--no-color",
            "--no-ext-diff",
            "--no-textconv",
            "--src-prefix=a/",
            "--dst-prefix=b/",
        ):
            self.assertIn(option, command)
        self.assertEqual(command[-3:], ["abc123", "--", "projects"])

    def test_unrecognized_diff_output_fails_closed(self):
        def git_handler(command):
            if command[1] == "diff":
                return self.git_result(command, stdout="custom diff driver output\n")
            configured = self.answer_git_config(command)
            if configured is not None:
                return configured
            if command[1] == "symbolic-ref":
                return self.git_result(command, stdout="upstream/main\n")
            if command[1] == "merge-base":
                return self.git_result(command, stdout="abc123\n")
            self.fail(f"unexpected git command: {command}")

        result, stdout, stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 0\n",
            "",
            git_handler=git_handler,
        )

        self.assertEqual(result, 1)
        self.assertIn("unrecognized git diff output against abc123", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_overlapping_blocks_require_every_block_covered(self):
        blocks = [
            build.CoverageBlock("slt/slt_cli/cmd/root.go", 1, 1, 1),
            build.CoverageBlock("slt/slt_cli/cmd/root.go", 1, 1, 0),
        ]
        result = build.changed_line_coverage(
            {"projects/slt_cli/cmd/root.go": {1}},
            blocks,
            [],
        )

        self.assertEqual(result.executable, 1)
        self.assertEqual(result.covered, 0)
        self.assertEqual(result.uncovered, ("projects/slt_cli/cmd/root.go:1",))

    def test_tests_mocks_and_markdown_do_not_count_toward_the_waiver(self):
        added = {
            "projects/slt_cli/cmd/root_test.go": set(range(1, 11)),
            "projects/slt_libs/mocks/util/util_mock.go": set(range(1, 11)),
            "projects/slt_cli/docs/note.md": set(range(1, 11)),
            "README.md": {1},
        }
        patterns = [
            build.sonar_exclusion_pattern("**/*_test.go"),
            build.sonar_exclusion_pattern("**/*_mock.go"),
        ]
        result = build.changed_line_coverage(added, [], patterns)

        self.assertEqual(result.go_line_count, 0)
        self.assertEqual(result.executable, 0)

    def test_fewer_than_10_go_lines_waive_uncovered_changes(self):
        result, stdout, stderr = self.run_diff_gate(
            self.profile_for_lines("slt/slt_cli/cmd/root.go", 9, covered=0),
            self.go_addition_diff("slt_cli/cmd/root.go", 9),
        )

        self.assertEqual(result, 0)
        self.assertIn("Changed-line coverage base: upstream/main", stdout)
        self.assertIn(
            "Changed-line coverage waived: 9 non-excluded Go lines changed "
            "(fewer than 10)",
            stdout,
        )
        self.assertIn("SUCCESS", stdout)
        self.assertNotIn("FAILURE", stdout)
        self.assertNotIn("is not over", stderr)

    def test_ten_executable_lines_at_100_percent_pass(self):
        result, stdout, _stderr = self.run_diff_gate(
            self.profile_for_lines("slt/slt_cli/cmd/root.go", 10, covered=10),
            self.go_addition_diff("slt_cli/cmd/root.go", 10),
        )

        self.assertEqual(result, 0)
        self.assertIn(
            "Changed-line coverage: 100.0% "
            "(10/10 executable lines, 10 Go lines changed)",
            stdout,
        )
        self.assertIn("SUCCESS", stdout)
        self.assertNotIn("waived", stdout)

    def test_ten_executable_lines_at_90_percent_fail(self):
        result, stdout, stderr = self.run_diff_gate(
            self.profile_for_lines("slt/slt_cli/cmd/root.go", 10, covered=9),
            self.go_addition_diff("slt_cli/cmd/root.go", 10),
        )

        self.assertEqual(result, 1)
        self.assertIn("Changed-line coverage: 90.0%", stdout)
        self.assertIn("Changed-line coverage 90.0% is not over 90%", stderr)
        self.assertIn("projects/slt_cli/cmd/root.go:10", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_ten_executable_lines_at_80_percent_fail(self):
        result, stdout, stderr = self.run_diff_gate(
            self.profile_for_lines("slt/slt_cli/cmd/root.go", 10, covered=8),
            self.go_addition_diff("slt_cli/cmd/root.go", 10),
        )

        self.assertEqual(result, 1)
        self.assertIn("Changed-line coverage: 80.0%", stdout)
        self.assertIn("Changed-line coverage 80.0% is not over 90%", stderr)
        self.assertIn("projects/slt_cli/cmd/root.go:9", stderr)
        self.assertIn("projects/slt_cli/cmd/root.go:10", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_comments_do_not_excuse_uncovered_statements(self):
        profile = (
            "mode: atomic\n"
            "slt/slt_cli/cmd/root.go:11.1,11.2 1 0\n"
            "slt/slt_cli/cmd/root.go:12.1,12.2 1 0\n"
        )
        result, stdout, stderr = self.run_diff_gate(
            profile,
            self.go_addition_diff("slt_cli/cmd/root.go", 12),
        )

        self.assertEqual(result, 1)
        self.assertIn(
            "Changed-line coverage: 0.0% "
            "(0/2 executable lines, 12 Go lines changed)",
            stdout,
        )
        self.assertIn("Changed-line coverage 0.0% is not over 90%", stderr)
        self.assertNotIn("waived", stdout)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_comment_only_go_lines_pass_when_nothing_is_executable(self):
        profile = "mode: atomic\nslt/slt_cli/cmd/root.go:100.1,100.2 1 1\n"
        result, stdout, _stderr = self.run_diff_gate(
            profile,
            self.go_addition_diff("slt_cli/cmd/root.go", 15),
        )

        self.assertEqual(result, 0)
        self.assertIn(
            "Changed-line coverage: no executable lines (15 Go lines changed)",
            stdout,
        )
        self.assertIn("SUCCESS", stdout)
        self.assertNotIn("FAILURE", stdout)

    def test_untracked_go_lines_count_as_added(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            projects = repo / "projects"
            source = projects / "slt_cli" / "cmd" / "new.go"
            source.parent.mkdir(parents=True)
            source.write_text("a\nb\nc\nd\n", encoding="utf-8")
            (projects / "sonar-project.properties").write_text(
                "sonar.exclusions=\n", encoding="utf-8"
            )
            filtered = projects / "target" / "test" / build.FILTERED_COVERAGE_NAME
            filtered.parent.mkdir(parents=True)
            filtered.write_text(
                "mode: atomic\nslt/slt_cli/cmd/new.go:1.1,4.1 4 0\n",
                encoding="utf-8",
            )

            def git_handler(command, **kwargs):
                configured = self.answer_git_config(command)
                if configured is not None:
                    return configured
                if command[1] == "symbolic-ref":
                    self.assertEqual(command[-1], "refs/remotes/upstream/HEAD")
                    return self.git_result(command, stdout="upstream/main\n")
                if command[1] == "merge-base":
                    self.assertEqual(command, ["git", "merge-base", "HEAD", "upstream/main"])
                    return self.git_result(command, stdout="abc\n")
                if command[1] == "diff":
                    return self.git_result(command, stdout="")
                if command[1] == "ls-files":
                    return self.git_result(
                        command, stdout="projects/slt_cli/cmd/new.go\n"
                    )
                self.fail(f"unexpected git command: {command}")

            with mock.patch.object(build.subprocess, "run", side_effect=git_handler):
                stdout = io.StringIO()
                stderr = io.StringIO()
                with redirect_stdout(stdout), redirect_stderr(stderr):
                    result = build.enforce_diff_coverage(
                        projects, filtered.with_name("coverage.out"), None
                    )

        self.assertEqual(result, 0)
        self.assertIn(
            "Changed-line coverage waived: 4 non-excluded Go lines changed "
            "(fewer than 10)",
            stdout.getvalue(),
        )
        self.assertNotIn("FAILURE", stdout.getvalue())

    def test_missing_merge_base_fails_closed(self):
        def git_handler(command):
            configured = self.answer_git_config(command)
            if configured is not None:
                return configured
            if command[1] == "symbolic-ref":
                self.assertEqual(command[-1], "refs/remotes/upstream/HEAD")
                return self.git_result(command, stdout="upstream/main\n")
            if command[1] == "merge-base":
                return self.git_result(command, returncode=1, stderr="no merge base\n")
            self.fail(f"unexpected git command: {command}")

        result, stdout, stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
        )

        self.assertEqual(result, 1)
        self.assertIn("unable to resolve merge-base with upstream/main", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_missing_default_branch_fails_closed_without_master(self):
        commands = []

        def git_handler(command):
            commands.append(list(command))
            configured = self.answer_git_config(command)
            if configured is not None:
                return configured
            if command[1] == "symbolic-ref":
                self.assertEqual(command[-1], "refs/remotes/upstream/HEAD")
                return self.git_result(command, returncode=1, stderr="missing\n")
            if command[1] == "rev-parse":
                self.assertEqual(command[-1], "upstream/main^{commit}")
                return self.git_result(command, returncode=1, stderr="")
            self.fail(f"unexpected git command: {command}")

        result, stdout, stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
        )

        self.assertEqual(result, 1)
        self.assertIn(
            "coverage base not found: upstream/HEAD is unset and "
            "upstream/main does not exist",
            stderr,
        )
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)
        joined = " ".join(arg for command in commands for arg in command)
        self.assertNotIn("origin", joined)
        self.assertNotIn("master", joined)

    def test_missing_main_remote_does_not_use_origin(self):
        commands = []

        def git_handler(command):
            commands.append(list(command))
            configured = self.answer_git_config(command, remote_set=False)
            if configured is not None:
                return configured
            self.fail(f"unexpected git command: {command}")

        result, stdout, stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
        )

        self.assertEqual(result, 1)
        self.assertIn("coverage base not found: branch.main.remote is unset", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)
        joined = " ".join(arg for command in commands for arg in command)
        self.assertNotIn("origin", joined)

    def test_main_branch_remote_is_not_assumed_to_be_origin(self):
        def git_handler(command):
            configured = self.answer_git_config(command, remote="github")
            if configured is not None:
                return configured
            if command[1] == "symbolic-ref":
                self.assertEqual(command[-1], "refs/remotes/github/HEAD")
                return self.git_result(command, stdout="github/main\n")
            if command[1] == "merge-base":
                self.assertEqual(command, ["git", "merge-base", "HEAD", "github/main"])
                return self.git_result(command, stdout="abc123\n")
            if command[1] in ("diff", "ls-files"):
                return self.git_result(command, stdout="")
            self.fail(f"unexpected git command: {command}")

        result, stdout, _stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
        )

        self.assertEqual(result, 0)
        self.assertIn("Changed-line coverage base: github/main", stdout)
        self.assertNotIn("origin", stdout)
        self.assertIn("SUCCESS", stdout)

    def test_remote_head_pointing_at_master_uses_tracked_main(self):
        def git_handler(command):
            configured = self.answer_git_config(command)
            if configured is not None:
                return configured
            if command[1] == "symbolic-ref":
                self.assertEqual(command[-1], "refs/remotes/upstream/HEAD")
                return self.git_result(command, stdout="upstream/master\n")
            if command[1] == "rev-parse":
                self.assertEqual(command[-1], "upstream/main^{commit}")
                return self.git_result(command, stdout="abc123\n")
            if command[1] == "merge-base":
                self.assertEqual(
                    command, ["git", "merge-base", "HEAD", "upstream/main"]
                )
                return self.git_result(command, stdout="abc123\n")
            if command[1] in ("diff", "ls-files"):
                return self.git_result(command, stdout="")
            self.fail(f"unexpected git command: {command}")

        result, stdout, _stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
        )

        self.assertEqual(result, 0)
        self.assertIn("Changed-line coverage base: upstream/main", stdout)
        self.assertNotIn("master", stdout)
        self.assertIn("SUCCESS", stdout)

    def test_coverage_base_uses_the_injected_ref(self):
        for ref in ("production/rel", "0123456789abcdef"):
            with self.subTest(ref=ref):
                calls = []

                def git_handler(command, ref=ref):
                    calls.append(list(command))
                    if command[1] in ("symbolic-ref", "config"):
                        self.fail("default resolver should not run")
                    if command[1] == "rev-parse":
                        self.assertEqual(command[-1], f"{ref}^{{commit}}")
                        return self.git_result(command, stdout="deadbeef\n")
                    if command[1] == "merge-base":
                        self.assertEqual(
                            command, ["git", "merge-base", "HEAD", ref]
                        )
                        return self.git_result(command, stdout="deadbeef\n")
                    if command[1] in ("diff", "ls-files"):
                        return self.git_result(command, stdout="")
                    self.fail(f"unexpected git command: {command}")

                result, stdout, _stderr = self.run_diff_gate(
                    "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
                    "",
                    git_handler=git_handler,
                    coverage_base=ref,
                )

                self.assertEqual(result, 0)
                self.assertIn(f"Changed-line coverage base: {ref}", stdout)
                self.assertIn("SUCCESS", stdout)
                self.assertTrue(any(command[1] == "merge-base" for command in calls))
                self.assertFalse(
                    any(command[1] in ("symbolic-ref", "config") for command in calls)
                )

    def test_injected_master_fails_closed(self):
        def git_handler(command):
            self.fail(f"git should not run for master: {command}")

        result, stdout, stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
            coverage_base="master",
        )

        self.assertEqual(result, 1)
        self.assertIn("coverage base must not be master", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_missing_injected_base_fails_closed(self):
        def git_handler(command):
            if command[1] == "rev-parse":
                return self.git_result(command, returncode=1, stderr="")
            self.fail(f"unexpected git command: {command}")

        result, stdout, stderr = self.run_diff_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            git_handler=git_handler,
            coverage_base="production/rel",
        )

        self.assertEqual(result, 1)
        self.assertIn("coverage base not found: production/rel", stderr)
        self.assertIn("FAILURE", stdout)
        self.assertNotIn("SUCCESS", stdout)

    def test_coverage_base_requires_test(self):
        stderr = self.assert_argparse_error(["build.py", "--coverage-base", "main"])
        self.assertIn("--coverage-base requires --test", stderr)

    def test_coverage_base_cannot_combine_with_junit(self):
        stderr = self.assert_argparse_error(
            [
                "build.py",
                "--test",
                "--go-junit-bin",
                "go-junit-report",
                "--coverage-base",
                "production/rel",
            ]
        )
        self.assertIn("--coverage-base cannot be used with --go-junit-bin", stderr)

    def test_location_requires_test(self):
        stderr = self.assert_argparse_error(
            ["build.py", "--location", "slt_core/commands"]
        )
        self.assertIn("--location requires --test", stderr)

    def test_location_cannot_combine_with_coverage_base(self):
        stderr = self.assert_argparse_error(
            [
                "build.py",
                "--test",
                "--location",
                "slt_core/commands",
                "--coverage-base",
                "production/rel",
            ]
        )
        self.assertIn("--location cannot be used with --coverage-base", stderr)

    def test_location_runs_only_that_package_tree(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / "slt_core" / "commands").mkdir(parents=True)
            captured = {}

            def fake_run(command, cwd, env=None):
                captured["command"] = command
                captured["cwd"] = cwd
                return 0

            with mock.patch.object(build, "workspace_modules") as modules, mock.patch.object(
                build, "enforce_local_coverage"
            ) as local_coverage, mock.patch.object(
                build, "enforce_diff_coverage"
            ) as diff_coverage, mock.patch.object(
                build, "run_streaming", side_effect=fake_run
            ):
                stdout = io.StringIO()
                with redirect_stdout(stdout):
                    result = build.run_tests(
                        projects, "go", location="projects/slt_core/commands/..."
                    )

        self.assertEqual(result, 0)
        self.assertIn("SUCCESS", stdout.getvalue())
        self.assertNotIn("Statement coverage:", stdout.getvalue())
        self.assertEqual(
            captured["command"],
            [
                "go",
                "test",
                "-p",
                "1",
                "-covermode=atomic",
                f"-coverprofile={projects / 'target' / 'test' / 'coverage.out'}",
                "./slt_core/commands/...",
            ],
        )
        self.assertEqual(captured["cwd"], projects)
        modules.assert_not_called()
        local_coverage.assert_not_called()
        diff_coverage.assert_not_called()

    def test_location_accepts_projects_relative_forms(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / "slt_libs" / "util").mkdir(parents=True)

            self.assertEqual(
                build.resolve_test_location(projects, "slt_libs/util"),
                Path("slt_libs/util"),
            )
            self.assertEqual(
                build.resolve_test_location(projects, "./slt_libs/util/..."),
                Path("slt_libs/util"),
            )
            self.assertEqual(
                build.resolve_test_location(projects, "projects\\slt_libs\\util"),
                Path("slt_libs/util"),
            )

    def test_location_junit_uses_the_same_package(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            output = projects / "target" / "test"
            (projects / "slt_cli" / "cmd").mkdir(parents=True)
            (projects / build.SONAR_PROPERTIES_FILE).write_text(
                "sonar.exclusions=**/*_mock.go\n", encoding="utf-8"
            )

            def write_reports(*_args, **_kwargs):
                output.mkdir(parents=True, exist_ok=True)
                (output / build.GO_COVERAGE_NAME).write_text(
                    "mode: atomic\n"
                    "slt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
                    encoding="utf-8",
                )
                (output / build.GO_JUNIT_NAME).write_text(
                    "<testsuites/>", encoding="utf-8"
                )
                (output / build.GO_TEST_JSON_NAME).write_text(
                    '{"Action":"pass","Package":"slt/slt_cli/cmd"}\n',
                    encoding="utf-8",
                )
                return 0

            with mock.patch.object(
                build, "run_tests_with_junit", side_effect=write_reports
            ) as junit:
                stdout = io.StringIO()
                with redirect_stdout(stdout):
                    result = build.run_tests(
                        projects,
                        "go",
                        go_junit_bin="go-junit-report",
                        location="./slt_cli/cmd",
                    )
                filtered_exists = (
                    output / build.FILTERED_COVERAGE_NAME
                ).is_file()

        self.assertEqual(result, 0)
        self.assertIn("SUCCESS", stdout.getvalue())
        test_command = junit.call_args[0][0]
        self.assertEqual(test_command[-1], "./slt_cli/cmd/...")
        self.assertTrue(filtered_exists)

    def test_failed_location_skips_coverage_gates(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / "slt_core" / "commands").mkdir(parents=True)
            with mock.patch.object(
                build, "run_streaming", return_value=1
            ), mock.patch.object(
                build, "enforce_local_coverage"
            ) as local_coverage, mock.patch.object(
                build, "enforce_diff_coverage"
            ) as diff_coverage:
                stdout = io.StringIO()
                with redirect_stdout(stdout):
                    result = build.run_tests(
                        projects, "go", location="slt_core/commands"
                    )

        self.assertEqual(result, 1)
        self.assertIn("FAILURE", stdout.getvalue())
        self.assertNotIn("SUCCESS", stdout.getvalue())
        local_coverage.assert_not_called()
        diff_coverage.assert_not_called()

    def test_location_rejects_workspace_root_and_missing_directories(self):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / "slt_core").mkdir()
            (projects / "slt_core" / "file.go").write_text("package core\n", encoding="utf-8")

            for location in (".", "./", "./...", "projects", "projects/"):
                with self.assertRaises(ValueError) as caught:
                    build.resolve_test_location(projects, location)
                self.assertIn("workspace root", str(caught.exception))

            with self.assertRaises(ValueError) as caught:
                build.resolve_test_location(projects, "../outside")
            self.assertIn("relative path", str(caught.exception))

            with self.assertRaises(ValueError) as caught:
                build.resolve_test_location(projects, "/tmp")
            self.assertIn("relative path", str(caught.exception))

            with self.assertRaises(ValueError) as caught:
                build.resolve_test_location(projects, "slt_core/missing")
            self.assertIn("not a directory: slt_core/missing", str(caught.exception))

            with self.assertRaises(ValueError) as caught:
                build.resolve_test_location(projects, "slt_core/file.go")
            self.assertIn("not a directory: slt_core/file.go", str(caught.exception))

    def test_location_rejects_windows_paths_with_a_root_or_drive(self):
        projects = PureWindowsPath("C:/repo/projects")
        # Exercise Windows path parsing even when the tests run on POSIX.
        with mock.patch.object(build, "Path", PureWindowsPath):
            for location in (
                "/",
                "/...",
                "/tmp",
                "\\tmp",
                "C:/tmp",
                "C:tmp",
                "//server/share/tmp",
                "projects/C:tmp",
            ):
                with self.subTest(location=location):
                    with self.assertRaisesRegex(ValueError, "must be a relative path"):
                        build.resolve_test_location(projects, location)

    def run_local_tests(self, total):
        result, stdout, _stderr, _original, _kept = self.run_profile_gate(
            "mode: atomic\nslt/slt_cli/cmd/root.go:1.1,2.1 1 1\n",
            "",
            cover_stdout=self.cover_stdout(total),
        )
        return result, stdout

    def run_diff_gate(self, profile, diff_text, git_handler=None, coverage_base=None):
        if git_handler is None:
            git_handler = self.git_diff_handler(diff_text)
        result, stdout, stderr, _original, _kept = self.run_profile_gate(
            profile,
            "",
            cover_stdout=self.cover_stdout("90.1%"),
            git_handler=git_handler,
            coverage_base=coverage_base,
        )
        return result, stdout, stderr

    def run_profile_gate(
        self,
        profile,
        exclusions,
        properties_text=None,
        cover_stdout=mock.DEFAULT,
        git_handler=None,
        coverage_base=None,
    ):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            if properties_text is None and exclusions is not None:
                properties_text = f"sonar.exclusions={exclusions}\n"
            if properties_text is not None:
                (projects / "sonar-project.properties").write_text(
                    properties_text, encoding="utf-8"
                )
            coverage_path = projects / "target" / "test" / "coverage.out"
            filtered_path = coverage_path.with_name(build.FILTERED_COVERAGE_NAME)

            def fake_run(command, cwd, env=None):
                coverage_path.parent.mkdir(parents=True, exist_ok=True)
                coverage_path.write_text(profile, encoding="utf-8")
                return 0

            def default_git(command):
                configured = self.answer_git_config(command)
                if configured is not None:
                    return configured
                if command[1] == "symbolic-ref":
                    self.assertEqual(command[-1], "refs/remotes/upstream/HEAD")
                    return self.git_result(command, stdout="upstream/main\n")
                if command[1] == "rev-parse":
                    return self.git_result(command, stdout="abc123\n")
                if command[1] == "merge-base":
                    return self.git_result(command, stdout="abc123\n")
                if command[1] in ("diff", "ls-files"):
                    return self.git_result(command, stdout="")
                self.fail(f"unexpected git command: {command}")

            answer_git = git_handler or default_git

            def fake_subprocess(command, **kwargs):
                if command and command[0] == "git":
                    return answer_git(command)
                self.assertEqual(command[:3], ["go", "tool", "cover"])
                self.assertEqual(command[3], f"-func={filtered_path}")
                self.assertTrue(kwargs["text"])
                self.assertEqual(kwargs["encoding"], "utf-8")
                self.assertEqual(kwargs["errors"], "replace")
                if cover_stdout is mock.DEFAULT:
                    percent = self.profile_statement_percent(
                        filtered_path.read_text(encoding="utf-8")
                    )
                    stdout = (
                        "slt/slt_cli/cmd/root.go:1:\tExecute\t0.0%\n"
                        f"total:\t\t\t(statements)\t\t{percent:.1f}%\n"
                    )
                else:
                    stdout = cover_stdout
                return subprocess.CompletedProcess(command, 0, stdout=stdout, stderr="")

            with mock.patch.object(
                build, "workspace_modules", return_value=[Path("slt_cli")]
            ), mock.patch.object(
                build, "run_streaming", side_effect=fake_run
            ), mock.patch.object(build.subprocess, "run", side_effect=fake_subprocess):
                stdout = io.StringIO()
                stderr = io.StringIO()
                with redirect_stdout(stdout), redirect_stderr(stderr):
                    result = build.run_tests(
                        projects, "go", coverage_base=coverage_base
                    )
            original = (
                coverage_path.read_text(encoding="utf-8")
                if coverage_path.is_file()
                else ""
            )
            filtered = (
                filtered_path.read_text(encoding="utf-8")
                if filtered_path.is_file()
                else ""
            )
            return result, stdout.getvalue(), stderr.getvalue(), original, filtered

    def git_result(self, command, stdout="", stderr="", returncode=0):
        return subprocess.CompletedProcess(
            command, returncode, stdout=stdout, stderr=stderr
        )

    def answer_git_config(self, command, remote="upstream", merge="refs/heads/main", remote_set=True):
        if command[1] != "config":
            return None
        self.assertEqual(command[2:4], ["--local", "--get"])
        if not remote_set:
            return self.git_result(command, returncode=1, stderr="")
        key = command[4]
        if key == "branch.main.remote":
            return self.git_result(command, stdout=f"{remote}\n")
        if key == "branch.main.merge":
            return self.git_result(command, stdout=f"{merge}\n")
        self.fail(f"unexpected git config key: {key}")

    def git_diff_handler(self, diff_text):
        def handler(command):
            configured = self.answer_git_config(command)
            if configured is not None:
                return configured
            if command[1] == "symbolic-ref":
                self.assertEqual(command[-1], "refs/remotes/upstream/HEAD")
                return self.git_result(command, stdout="upstream/main\n")
            if command[1] == "merge-base":
                self.assertEqual(
                    command, ["git", "merge-base", "HEAD", "upstream/main"]
                )
                return self.git_result(command, stdout="abc123\n")
            if command[1] == "diff":
                return self.git_result(command, stdout=diff_text)
            if command[1] == "ls-files":
                return self.git_result(command, stdout="")
            self.fail(f"unexpected git command: {command}")

        return handler

    def go_addition_diff(self, relative_go_path, line_count, start=1):
        git_path = f"projects/{relative_go_path}"
        plus = "\n".join(
            f"+added {number}" for number in range(start, start + line_count)
        )
        return (
            f"diff --git a/{git_path} b/{git_path}\n"
            f"--- a/{git_path}\n"
            f"+++ b/{git_path}\n"
            f"@@ -0,0 +{start},{line_count} @@\n"
            f"{plus}\n"
        )

    def profile_for_lines(self, coverage_path, line_count, covered):
        lines = ["mode: atomic"]
        for number in range(1, line_count + 1):
            count = 1 if number <= covered else 0
            lines.append(f"{coverage_path}:{number}.1,{number}.2 1 {count}")
        return "\n".join(lines) + "\n"

    def assert_argparse_error(self, argv):
        stderr = io.StringIO()
        with mock.patch.object(sys, "argv", argv):
            with redirect_stderr(stderr):
                with self.assertRaises(SystemExit) as caught:
                    build.main()
        self.assertEqual(caught.exception.code, 2)
        return stderr.getvalue()

    def cover_stdout(self, total):
        if total is None:
            return "slt/slt_cli/cmd/root.go:1:\tExecute\t0.0%\n"
        return (
            "slt/slt_cli/cmd/root.go:1:\tExecute\t0.0%\n"
            f"total:\t\t\t(statements)\t\t{total}\n"
        )

    def repo_exclusion_text(self):
        properties = (
            Path(__file__).resolve().parent
            / "projects"
            / "sonar-project.properties"
        )
        for line in properties.read_text(encoding="utf-8").splitlines():
            stripped = line.strip()
            if stripped.startswith("sonar.exclusions="):
                return stripped.split("=", 1)[1].strip()
        self.fail("projects/sonar-project.properties has no sonar.exclusions")

    def patterns_from(self, properties_text):
        with tempfile.TemporaryDirectory() as tmp:
            projects = Path(tmp)
            (projects / "sonar-project.properties").write_text(
                properties_text, encoding="utf-8"
            )
            return build.load_sonar_exclusions(projects)

    def assert_profile_filter(self, glob, dropped, kept):
        with tempfile.TemporaryDirectory() as tmp:
            text = self.filter_paths(
                Path(tmp),
                [build.sonar_exclusion_pattern(glob)],
                [dropped, kept],
            )
        self.assertNotIn(dropped + ":", text)
        self.assertIn(kept + ":", text)
        self.assertEqual(text.count(":1.1,2.1 "), 1)
        self.assertTrue(text.startswith("mode: atomic\n"))

    def filter_paths(self, root, patterns, paths):
        source = root / "coverage.out"
        destination = root / "coverage.filtered.out"
        lines = ["mode: atomic"]
        lines.extend(f"{path}:1.1,2.1 1 0" for path in paths)
        original = "\n".join(lines) + "\n"
        source.write_text(original, encoding="utf-8")
        build.filter_coverage_profile(source, destination, patterns)
        self.assertEqual(source.read_text(encoding="utf-8"), original)
        return destination.read_text(encoding="utf-8")

    def profile_without_paths_ending(self, profile, suffix):
        kept = []
        for line in profile.splitlines():
            path = line.split(":", 1)[0]
            if path.endswith(suffix):
                continue
            kept.append(line)
        return "\n".join(kept) + "\n"

    def profile_statement_percent(self, profile):
        total = 0
        covered = 0
        statement = re.compile(r"^.+:\d+\.\d+,\d+\.\d+ (\d+) (\d+)$")
        for line in profile.splitlines():
            match = statement.match(line.strip())
            if match is None:
                continue
            statements = int(match.group(1))
            total += statements
            if int(match.group(2)) > 0:
                covered += statements
        self.assertGreater(total, 0)
        return 100.0 * covered / total


if __name__ == "__main__":
    unittest.main()
