#!/usr/bin/env python3
"""Build six CLI release archives with licenses and a SHA-256 manifest."""

import gzip
import hashlib
import io
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[1]


def go(*args, env=None):
    return subprocess.check_output(
        ["go", *args], env=env, cwd=ROOT, text=True
    ).strip()


def notices(env):
    lines = ["Go standard library", (Path(go("env", "GOROOT")) / "LICENSE").read_text()]
    fmt = '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}} {{.Module.Version}} {{.Module.Dir}}{{end}}{{end}}'
    deps = go("list", "-deps", "-f", fmt, "./cmd/goalchemy", env=env)
    for dep in sorted(set(deps.splitlines())):
        if not dep:
            continue
        module, version, directory = dep.split(" ", 2)
        files = sorted(Path(directory).glob("LICENSE*"))
        if not files:
            raise RuntimeError(f"license missing for {module}")
        lines.append(f"{module} {version}")
        for file in files + sorted(Path(directory).glob("NOTICE*")):
            lines.append(file.read_text())
    return "\n\n".join(lines).encode()


def archive(path, files):
    if path.suffix == ".zip":
        with zipfile.ZipFile(path, "w") as z:
            for name, data in files.items():
                z.writestr(zipfile.ZipInfo(name), data, compress_type=zipfile.ZIP_DEFLATED)
        return
    with path.open("wb") as f, gzip.GzipFile(filename="", fileobj=f, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w") as tar:
            for name, data in files.items():
                info = tarfile.TarInfo(name)
                info.size = len(data)
                info.mode = 0o755 if name == "goalchemy" else 0o644
                tar.addfile(info, io.BytesIO(data))


def main():
    version = go("run", "./cmd/goalchemy", "version").removeprefix("goalchemy ")
    out = ROOT / "out" / "release" / f"v{version}"
    out.mkdir(parents=True, exist_ok=True)
    checksums = []
    for system in ("linux", "darwin", "windows"):
        for arch in ("amd64", "arm64"):
            env = dict(os.environ, CGO_ENABLED="0", GOOS=system, GOARCH=arch)
            exe = "goalchemy.exe" if system == "windows" else "goalchemy"
            suffix = ".zip" if system == "windows" else ".tar.gz"
            target = out / f"goalchemy_v{version}_{system}_{arch}{suffix}"
            print(f"Building {target.name}", flush=True)
            with tempfile.TemporaryDirectory() as tmp:
                binary = Path(tmp) / exe
                go("build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w",
                   "-o", str(binary), "./cmd/goalchemy", env=env)
                archive(target, {
                    exe: binary.read_bytes(),
                    "LICENSE": (ROOT / "LICENSE").read_bytes(),
                    "THIRD_PARTY_NOTICES.txt": notices(env),
                })
            checksums.append(f"{hashlib.sha256(target.read_bytes()).hexdigest()}  {target.name}\n")
    (out / "SHA256SUMS").write_text("".join(checksums), encoding="ascii")


if __name__ == "__main__":
    main()
