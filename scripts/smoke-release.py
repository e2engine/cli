#!/usr/bin/env python3
"""Install one GoReleaser candidate package and exercise the CLI."""

import argparse
import hashlib
import json
import os
import platform
import shutil
import subprocess
import tarfile
import tempfile
import zipfile
from pathlib import Path


def select_package(directory: Path, target: str, package: str) -> Path:
    os_name, arch = target.split("-", 1)
    if package == "archive":
        release_os = {"darwin": "Darwin", "windows": "Windows"}[os_name]
        release_arch = "x86_64" if arch == "amd64" else "arm64"
        extension = ".zip" if os_name == "windows" else ".tar.gz"
        matches = list(directory.glob(f"e2engine_{release_os}_{release_arch}{extension}"))
    else:
        extension = ".deb" if package == "deb" else ".rpm"
        arch_names = ("amd64", "x86_64") if arch == "amd64" else ("arm64", "aarch64")
        matches = [
            path for path in directory.glob(f"e2engine_*{extension}")
            if any(path.stem.endswith("_" + name) for name in arch_names)
        ]
    if len(matches) != 1:
        raise RuntimeError(f"Expected one {target} {package} package, found: {matches}")
    return matches[0]


def verify_checksum(package: Path, checksum_file: Path) -> None:
    entries = {}
    for line in checksum_file.read_text().splitlines():
        digest, filename = line.split(maxsplit=1)
        entries[filename.lstrip("*")] = digest
    expected = entries.get(package.name)
    if expected is None:
        raise RuntimeError(f"No checksum for {package.name}")
    with package.open("rb") as source:
        actual = hashlib.file_digest(source, "sha256").hexdigest()
    if actual != expected:
        raise RuntimeError(f"Checksum mismatch for {package.name}")


def install_archive(package: Path, target: str, install_dir: Path) -> Path:
    executable = "e2engine.exe" if target.startswith("windows-") else "e2engine"
    install_dir.mkdir(parents=True)
    destination = install_dir / executable
    if package.suffix == ".zip":
        with zipfile.ZipFile(package) as archive:
            members = [name for name in archive.namelist() if Path(name).name == executable]
            if len(members) != 1:
                raise RuntimeError(f"Expected one {executable} in {package.name}")
            with archive.open(members[0]) as source, destination.open("wb") as output:
                shutil.copyfileobj(source, output)
    else:
        with tarfile.open(package, "r:gz") as archive:
            members = [member for member in archive if Path(member.name).name == executable]
            if len(members) != 1:
                raise RuntimeError(f"Expected one {executable} in {package.name}")
            source = archive.extractfile(members[0])
            if source is None:
                raise RuntimeError(f"Cannot extract {executable} from {package.name}")
            with source, destination.open("wb") as output:
                shutil.copyfileobj(source, output)
    destination.chmod(0o755)
    return destination


def install_system_package(package: Path, kind: str) -> Path:
    command = (["apt-get", "install", "-y", str(package)] if kind == "deb" else
               ["dnf", "install", "-y", "--disablerepo=*", str(package)])
    if os.geteuid() != 0:
        command.insert(0, "sudo")
    env = os.environ.copy()
    env["DEBIAN_FRONTEND"] = "noninteractive"
    subprocess.run(command, check=True, env=env)
    executable = shutil.which("e2engine")
    if executable is None:
        raise RuntimeError("Package installation did not put e2engine on PATH")
    return Path(executable)


def check_target(target: str) -> None:
    expected_os, expected_arch = target.split("-", 1)
    actual_os = {"Darwin": "darwin", "Windows": "windows", "Linux": "linux"}[platform.system()]
    actual_arch = platform.machine().lower()
    actual_arch = "amd64" if actual_arch in ("x86_64", "amd64") else actual_arch
    actual_arch = "arm64" if actual_arch in ("aarch64", "arm64") else actual_arch
    if (actual_os, actual_arch) != (expected_os, expected_arch):
        raise RuntimeError(f"Runner is {actual_os}-{actual_arch}, expected {target}")


def smoke_test(executable: Path, tag: str, data_dir: Path) -> None:
    env = os.environ.copy()
    env["E2ENGINE_DATA_DIR"] = str(data_dir)
    env["E2ENGINE_TELEMETRY_DISABLED"] = "true"

    def run(*arguments: str) -> str:
        result = subprocess.run(
            [str(executable), "--output", "json", *arguments],
            capture_output=True, text=True, env=env,
        )
        if result.returncode != 0:
            raise RuntimeError(
                f"{executable} {' '.join(arguments)} exited {result.returncode}\n"
                f"stdout:\n{result.stdout}\nstderr:\n{result.stderr}"
            )
        return result.stdout

    version = run("version")
    reported = json.loads(version)["version"]
    if reported != tag.removeprefix("v"):
        raise RuntimeError(f"Installed version {reported!r}, expected {tag!r}")

    json.loads(run("get", "envs"))
    print(f"PASS {tag}: {executable} get envs")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact-dir", required=True, type=Path)
    parser.add_argument("--target", required=True)
    parser.add_argument("--package", choices=("archive", "deb", "rpm"), required=True)
    parser.add_argument("--tag", default=os.environ.get("RELEASE_TAG"))
    args = parser.parse_args()
    if not args.tag:
        parser.error("--tag or RELEASE_TAG is required")

    check_target(args.target)
    directory = args.artifact_dir.resolve()
    package = select_package(directory, args.target, args.package)
    verify_checksum(package, directory / "checksums.txt")
    with tempfile.TemporaryDirectory(prefix="e2engine-release-smoke-") as temporary:
        root = Path(temporary)
        executable = (install_archive(package, args.target, root / "bin")
                      if args.package == "archive" else
                      install_system_package(package, args.package))
        smoke_test(executable, args.tag, root / "data")


if __name__ == "__main__":
    main()
