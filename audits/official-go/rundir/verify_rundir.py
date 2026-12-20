#!/usr/bin/env python3
"""Freeze and verify the exact no-flags rundir graph; no source rewriting."""
import argparse
from hashlib import sha1, sha256
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

PACKAGE = re.compile(rb"(?m)^package ([A-Za-z_][A-Za-z0-9_]*)")
CASE = re.compile(r"[a-z][a-z0-9]*")
FILE = re.compile(r"[a-zA-Z0-9_]+\.go")

def inspect(path, blob):
    if not path.is_file() or path.is_symlink():
        raise ValueError(f"not an original ordinary file: {path}")
    data = path.read_bytes()
    actual = sha1(f"blob {len(data)}\0".encode() + data).hexdigest()
    if actual != blob:
        raise ValueError(f"source hash mismatch: {path}: {actual} != {blob}")
    return data

def stage(root, output, selection, frozen):
    src = root / "test/typeparam"
    inspect(root / "src/cmd/internal/testdir/testdir_test.go", frozen["testdir_git_blob"])
    plans = {}
    for name in selection:
        if CASE.fullmatch(name) is None or name not in frozen["cases"]:
            raise ValueError(f"case not in pinned cohort: {name}")
        cfg = frozen["cases"][name]
        expected_out = src / f"{name}.out"
        expected_stderr = None
        if "stderr" in cfg:
            expected_stderr = inspect(expected_out, cfg["stderr"])
        else:
            try:
                expected_out.lstat()
            except FileNotFoundError:
                pass
            else:
                raise ValueError(f"{name}: this cohort requires the expected-output sibling to be absent")
        driver = inspect(src / f"{name}.go", cfg["driver"])
        if not driver.startswith(b"// rundir\n\n"):
            raise ValueError(f"{name}: only exact unflagged rundir is implemented")
        folder = src / f"{name}.dir"
        if {f.name for f in folder.iterdir() if f.suffix == ".go"} != set(cfg["files"]):
            raise ValueError(f"{name}: original Go file inventory mismatch")
        groups, payloads = {}, {}
        for f in sorted(cfg["files"]):
            if FILE.fullmatch(f) is None:
                raise ValueError(f"unsupported fixture filename: {f}")
            data = inspect(folder / f, cfg["files"][f])
            m = PACKAGE.search(data)
            if not m:
                raise ValueError(f"{name}/{f}: missing ordinary package declaration")
            package = m.group(1).decode()
            groups.setdefault(package, []).append(f)
            payloads[f] = data
        if list(groups)[-1:] != ["main"]:
            raise ValueError(f"{name}: official last-package entry must be main")
        imports = set()
        packages = []
        for group, files in groups.items():
            identity = "test/" + files[0].removesuffix(".go")
            if identity in imports:
                raise ValueError(f"{name}: ambiguous official package identity {identity}")
            imports.add(identity)
            packages.append({
                "declared_package": group,
                "importcfg_identity": identity,
                "compile_identity": "main" if group == "main" else identity,
                "files": [
                    {"name": f, "git_blob": cfg["files"][f],
                     "sha256": sha256(payloads[f]).hexdigest()}
                    for f in files
                ],
            })
        dest = output / f"{name}.dir"
        dest.mkdir()
        (output / f"{name}.go").write_bytes(driver)
        if expected_stderr is not None:
            (output / f"{name}.out").write_bytes(expected_stderr)
        for f, data in payloads.items():
            (dest / f).write_bytes(data)
        plans[name] = {
            "directive": "rundir",
            "compile_directory_option": "test",
            "flags": [],
            "single_file_packages": False,
            "driver_git_blob": cfg["driver"],
            **({"expected_stderr_git_blob": cfg["stderr"]} if expected_stderr is not None else {}),
            "packages": packages,
        }
    return plans

def run_native(go, selection, output, plans):
    names = "|".join(re.escape(x) for x in selection)
    opts = [
        "test", "-p", "1", "-count=1", "-parallel=1", "-v",
        "-run", rf"^Test$/^typeparam$/^({names})\.go$",
        "cmd/internal/testdir",
    ]
    with tempfile.TemporaryDirectory(prefix="rundir-native-") as tmp:
        env = os.environ | {
            "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
            "GOROOT": str(go.parent.parent), "GO111MODULE": "",
            "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
            "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "-p=1",
            "GOMAXPROCS": "1", "GODEBUG": "", "GO_GCFLAGS": "",
            "TMPDIR": tmp, "GOTMPDIR": tmp,
        }
        result = subprocess.run([str(go), *opts], env=env, cwd=tmp, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=300, check=False)
        (output / "official-go.log").write_bytes(result.stdout)
        seen = set(re.findall(rb"(?m)^\s*--- PASS: Test/typeparam/([a-z][a-z0-9]*)\.go\b", result.stdout))
        if result.returncode or seen != {x.encode() for x in selection}:
            raise RuntimeError(f"official native test mismatch: rc={result.returncode}, roots={sorted(seen)}")
        # The pinned harness ignores the error returned by checkExpectedOutput
        # in this branch. Replay its compile/link graph to check actual bytes.
        verify_native_bytes(go, output, plans, env, Path(tmp))
    return "passed-official-testdir-and-byte-replay"

def verify_native_bytes(go, output, plans, env, temp):
    base = subprocess.check_output([
        str(go), "list", "-export", "-f",
        "{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}", "std",
    ], env=env, cwd=temp, timeout=300)

    def call(cmd, directory):
        return subprocess.run([str(go), *cmd], cwd=directory, env=env, check=True, timeout=90)

    for name, plan in plans.items():
        stage = temp / name
        stage.mkdir()
        (stage / "test").mkdir()
        cfg = stage / "importcfg"
        cfg.write_bytes(base + b"".join(
            f"\npackagefile {group['importcfg_identity']}={stage}/{group['importcfg_identity']}.a".encode()
            for group in plan["packages"]
        ))
        for group in plan["packages"]:
            args = ["tool", "compile", "-e", "-D", "test", "-importcfg="+str(cfg), "-p="+group["compile_identity"]]
            if group["compile_identity"] != "main":
                args += ["-o", group["importcfg_identity"]+".a"]
            args += [str((output / f"{name}.dir" / row["name"]).resolve()) for row in group["files"]]
            call(args, stage)
        root = plan["packages"][-1]["files"][0]["name"].removesuffix(".go")
        call(["tool", "link", "-s", "-w", "-buildid=test", "-o", "a.exe", "-importcfg="+str(cfg), root+".o"], stage)
        result = subprocess.run([str(stage/"a.exe")], cwd=stage, env=env, capture_output=True, timeout=90)
        (output/f"{name}.stdout").write_bytes(result.stdout)
        (output/f"{name}.stderr").write_bytes(result.stderr)
        expected_stderr = (output / f"{name}.out").read_bytes() if "expected_stderr_git_blob" in plan else b""
        if result.returncode != 0 or result.stdout or result.stderr != expected_stderr:
            raise RuntimeError(f"{name}: unexpected native status or output")

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--catalog", required=True, type=Path)
    ap.add_argument("--goroot", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--case", action="append")
    ap.add_argument("--native", action="store_true")
    args = ap.parse_args()
    frozen = json.loads(args.catalog.read_text())
    chosen = args.case or list(frozen["cases"])
    if len(chosen) != len(set(chosen)):
        raise ValueError("duplicate selected fixture")
    go = args.goroot.resolve() / "bin/go"
    version = subprocess.check_output([go, "version"], env=os.environ | {"GOTOOLCHAIN":"local", "GOROOT":str(go.parent.parent)}, text=True).strip()
    if version != frozen["go_version"]:
        raise ValueError(f"unexpected Go toolchain: {version}")
    args.out.mkdir()
    plans = stage(args.goroot, args.out, chosen, frozen)
    # Preserve official metadata and original physical layout for later compiler
    # graph loading. This input is *not* an ordinary translated Go module.
    metadata = {
        "schema": frozen["schema"], "go_ref": frozen["go_ref"],
        "native_status": "not-run", "rust_status": "not-run",
        "cases": plans,
    }
    manifest = args.out / "rundir-graph.json"
    manifest.write_text(json.dumps(metadata, indent=2) + "\n")
    if args.native:
        metadata["native_status"] = run_native(go, chosen, args.out, plans)
        manifest.write_text(json.dumps(metadata, indent=2) + "\n")

if __name__ == "__main__":
    main()
