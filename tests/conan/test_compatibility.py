"""Smoke-test the Conan commands that SLT consumes, through conan_engine."""

import json
import os
import shutil
import subprocess
from dataclasses import dataclass
from pathlib import Path

import pytest

import build

PROJECTS = Path(__file__).resolve().parents[2] / "projects"
REMOTES = Path(__file__).with_name("remotes.json")
REMOTE = "silabs-conan-production"
REF = "ninja/1.12.1@silabs"


@dataclass(frozen=True)
class EngineConfig:
    binary: Path
    cwd: Path
    env: dict[str, str]
    conan_home: Path


def run(engine, *args, executable=None):
    result = subprocess.run(
        (executable or engine.binary, *args), cwd=engine.cwd, env=engine.env,
        stdin=subprocess.DEVNULL,
        capture_output=True, text=True, timeout=180,
    )
    details = f"{result.args} exited {result.returncode}\n{result.stdout}\n{result.stderr}"
    assert result.returncode == 0 and not result.stderr.strip(), details
    return result.stdout.strip()



@pytest.fixture(scope="module")
def engine(tmp_path_factory):
    candidate = os.environ.get("SLT_TEST_CONAN")
    if not candidate:
        pytest.skip("set SLT_TEST_CONAN to opt in to live Conan compatibility tests")
    conan = shutil.which(os.path.expanduser(candidate))
    assert conan, f"Conan executable not found: {candidate}"
    binary = PROJECTS / "target" / "bin" / "conan_engine"
    assert binary.is_file(), "Build conan_engine first (see tests/README.md)"

    work = tmp_path_factory.mktemp("case")
    home = work / "home"
    home.mkdir()
    conan_home = work / "conan-home"
    config = work / "config"
    shutil.copytree(
        PROJECTS / "slt-conan-config", config,
        ignore=shutil.ignore_patterns(".*", "__pycache__"),
    )
    shutil.copyfile(REMOTES, config / "remotes.json")
    archive = work / "slt-conan-config.zip"
    build.create_conan_config_zip(config, archive, build.conan_config_timestamp())
    resources = work / "resources"
    shutil.unpack_archive(archive, resources)

    env = {
        key: value for key, value in os.environ.items()
        if not key.startswith(("CONAN_", "SLT_", "XDG_"))
    }
    env.update(
        HOME=str(home),
        CONAN_HOME=str(conan_home),
        SLT_CONAN_HOME=str(conan_home),
        SLT_CONAN_INSTALLATION=str(Path(conan).absolute().parent),
        SLT_CONAN_ENGINE_HOME_CFG_RESOURCES=str(resources),
    )

    engine = EngineConfig(binary=binary, cwd=work, env=env, conan_home=conan_home)
    version = run(engine, "--version", executable=conan)
    expected = os.environ.get("SLT_TEST_CONAN_VERSION")
    if expected:
        assert version == f"Conan version {expected}"
    run(engine, "initialize", "--silent")
    assert (conan_home / "profiles" / "default").is_file()
    return engine


def test_production_remote(engine):
    (remote,) = json.loads(run(engine, "remote", "list"))
    assert remote["name"] == REMOTE and remote["enabled"]
    assert remote["url"] == json.loads(REMOTES.read_text())["remotes"][0]["url"]


def test_package_lifecycle(engine, tmp_path):
    listed = json.loads(run(engine, "list", "--id", REF, "--remote", REMOTE))
    assert any(row["ref"] == REF and row["source"] == REMOTE for row in listed)

    rows = json.loads(run(engine, "install", "--ref", REF))
    (installed,) = [row for row in rows if row["ref"].split("#")[0] == REF]
    path = Path(installed["path"]).resolve()
    assert path.is_relative_to(engine.conan_home) and path.is_dir()

    output = tmp_path / "resolved"
    deps = json.loads(
        run(engine, "dependencies", "--ref", installed["ref"], "--offline", "--of", output)
    )
    assert any(
        row["ref"] == installed["ref"] and Path(row["path"]).resolve() == path
        for row in deps
    )
    assert (output / "conan.slconf").is_file()

    cached = json.loads(run(engine, "list", "--id", REF, "--local-cache"))
    assert any(row["ref"] == REF and row["installed"] for row in cached)

    removed = json.loads(run(engine, "uninstall", "--id", installed["ref"]))
    assert any(row["ref"] == installed["ref"] for row in removed)
    assert not path.exists()
