#!/usr/bin/env python3
"""Replay the policy-free selected-library source inventory helper on
one independently authenticated, retained source-custody artifact.
No network, module acquisition, original Go code execution, native
reader, Rust or startup/effect authority."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import platform
import re
import stat
import subprocess
import sys
import tarfile
import zipfile

ORIGINAL_COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
GO_ARCHIVE_SHA = "2b2cfc7148493da5e73981bffbf3353af381d5f93e789c82c79aff64962eb556"
HELPER_SHA = "78ab13a7d5502f0db1115ad0b9fcab36cad1420113bc8d63ebeaba98e43fb208"
MAX_ARTIFACT = 512 * 1024 * 1024
MAX_EXPANDED = 768 * 1024 * 1024
SHA = re.compile(r"[0-9a-f]{64}\Z")
_OWNED = None
_PHASE = "prerequisite"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def physical(p):
    require(p.is_absolute() and p == p.resolve(strict=True)
            and stat.S_ISREG(p.lstat().st_mode), "noncanonical actual input file")
    before = p.stat()
    h = hashlib.sha256()
    size = 0
    with p.open("rb") as file:
        for chunk in iter(lambda: file.read(1024 * 1024), b""):
            h.update(chunk)
            size += len(chunk)
    after = p.stat()
    require(size == before.st_size == after.st_size
            and before.st_ino == after.st_ino and before.st_mtime_ns == after.st_mtime_ns,
            "actual retained input file changed while hashing")
    return {"path": str(p), "bytes": size, "sha256": h.hexdigest()}


def canonical_dir(p):
    require(p.is_absolute() and p == p.resolve(strict=True)
            and stat.S_ISDIR(p.lstat().st_mode), "noncanonical actual input directory")
    return p


def relative(name):
    p = PurePosixPath(name)
    require(p.parts and p.as_posix() == name and not p.is_absolute()
            and all(x not in ("", ".", "..") for x in p.parts)
            and "\\" not in name and "\n" not in name and "\r" not in name,
            "noncanonical actual retained artifact member")
    return name


def emit(path, raw):
    with path.open("xb") as file:
        file.write(raw)
    require(path.read_bytes() == raw, "different actual retained output")


def emit_json(path, value):
    emit(path, (json.dumps(value, sort_keys=True, indent=2) + "\n").encode())


def run(proof, name, args, cwd, env):
    try:
        result = subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                                stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                                stderr=subprocess.PIPE, check=False, timeout=900)
    except subprocess.TimeoutExpired as exc:
        emit(proof / (name + ".stdout"), exc.stdout or b"")
        emit(proof / (name + ".stderr"), exc.stderr or b"")
        emit_json(proof / (name + ".status.json"), {"timed_out": True})
        raise
    emit(proof / (name + ".stdout"), result.stdout)
    emit(proof / (name + ".stderr"), result.stderr)
    emit_json(proof / (name + ".status.json"), {"exit": result.returncode})
    require(result.returncode == 0 and not result.stderr,
            f"source inventory tooling {name} did not finish silently and successfully")
    return result.stdout


def main():
    global _OWNED, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--artifact-zip", required=True, type=Path)
    p.add_argument("--artifact-sha256", required=True)
    p.add_argument("--selection-prefix", required=True)
    p.add_argument("--selection-sha256", required=True)
    p.add_argument("--go-list-sha256", required=True)
    p.add_argument("--toolchain-member", required=True)
    p.add_argument("--helper-source", required=True, type=Path)
    p.add_argument("--evidence", required=True, type=Path)
    a = p.parse_args()
    require(platform.system() == "Linux" and platform.machine() == "x86_64",
            "different fixed source inventory host")
    for value in (a.artifact_sha256, a.selection_sha256, a.go_list_sha256):
        require(SHA.fullmatch(value), "invalid actual independently measured artifact digest")
    # These exact independently measured pins and artifact member paths
    # must be supplied from a reviewed actual source-only job, not learned
    # from an arbitrary current artifact or fetched by this helper.
    prefix = relative(a.selection_prefix)
    tar_member = relative(a.toolchain_member)
    require(PurePosixPath(tar_member).name == "go1.26.3.linux-amd64.tar.gz",
            "not exact expected official toolchain archive member")
    require(a.artifact_zip.lstat().st_size <= MAX_ARTIFACT, "retained actual artifact size bound")
    original = physical(a.artifact_zip)
    helper = physical(a.helper_source)
    require(original["sha256"] == a.artifact_sha256 and original["bytes"] <= MAX_ARTIFACT
            and helper["sha256"] == HELPER_SHA,
            "different independently authenticated source artifact/helper")
    out = a.evidence
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not out.exists() and not out.is_symlink(), "nonexclusive source candidate output")
    out.mkdir(mode=0o700)
    _OWNED = out
    for name in ("selection", "toolchain", "home", "tmp", "gocache", "gopath", "modcache", "tool-source"):
        (out / name).mkdir(mode=0o700)
    selection = out / "selection"
    content = selection / "selected-content"
    content.mkdir(mode=0o700)
    tools = out / "toolchain"
    tar_path = tools / PurePosixPath(tar_member).name
    fixed = ("PAGE-LIBRARY-SELECTION-ONLY.json", "go-list-page.stdout",
             "go-list-page.stderr", "go-list-page.status.json", "known-source-prerequisites.json",
             "go-env-before.stdout", "go-env-after.stdout")
    with zipfile.ZipFile(a.artifact_zip) as archive:
        members = {}
        for entry in archive.infolist():
            name = entry.filename
            relative(name[:-1] if entry.is_dir() else name)
            require(name not in members, "duplicate retained actual artifact member")
            members[name] = entry
        requested = {prefix + "/" + leaf: selection / leaf for leaf in fixed}
        selected_name = prefix + "/PAGE-LIBRARY-SELECTION-ONLY.json"
        require(selected_name in members and members[selected_name].file_size < 32 * 1024 * 1024,
                "missing or oversized actual source selection receipt")
        raw_receipt = archive.read(members[selected_name])
        require(digest(raw_receipt) == a.selection_sha256, "different retained actual selection receipt")
        receipt = json.loads(raw_receipt)
        require(receipt["schema"] == "treedb-page-library-selection-only/result-v1"
                and receipt["original_commit"] == ORIGINAL_COMMIT and receipt["original_tree"] == ORIGINAL_TREE
                and not receipt["native_reader_source_selection"] and not receipt["program_execution"]
                and not receipt["rust_translation"] and not receipt["startup_effect_authority"],
                "not actual original source-only selection receipt")
        expected = {}
        for item in receipt["retained_content"]:
            sha, count, path = item["sha256"], item["bytes"], item["path"]
            require(SHA.fullmatch(sha) and path == "selected-content/" + sha
                    and isinstance(count, int) and count >= 0 and sha not in expected,
                    "different actual retained content address")
            expected[sha] = count
            requested[prefix + "/" + path] = content / sha
        require(expected and len(expected) == len(receipt["retained_content"]),
                "missing actual retained selected content")
        requested[tar_member] = tar_path
        require(len(set(requested.values())) == len(requested), "overlapping actual extraction outputs")
        total = 0
        for name, destination in requested.items():
            entry = members.get(name)
            require(entry is not None and not entry.is_dir()
                    and stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG),
                    "missing actual regular retained artifact file")
            total += entry.file_size
            require(entry.file_size <= 128 * 1024 * 1024 and total <= MAX_EXPANDED,
                    "retained source tooling input size bound")
            body = archive.read(entry)
            require(len(body) == entry.file_size, "different actual retained evidence size")
            if destination.parent == content:
                require(len(body) == expected[destination.name] and digest(body) == destination.name,
                        "different retained physical selected source/export/archive bytes")
            emit(destination, body)
    require(physical(selection / "go-list-page.stdout")["sha256"] == a.go_list_sha256
            and physical(selection / "PAGE-LIBRARY-SELECTION-ONLY.json")["sha256"] == a.selection_sha256
            and physical(tar_path)["sha256"] == GO_ARCHIVE_SHA,
            "different actual retained raw selection/toolchain bytes")
    require(physical(a.artifact_zip) == original, "actual retained artifact changed while reading")
    require(json.loads((selection / "go-env-before.stdout").read_bytes()) == receipt["effective_profile"]
            and json.loads((selection / "go-env-after.stdout").read_bytes()) == receipt["effective_profile"],
            "actual retained source selection profile differs from raw probes")
    # The official pinned archive is authorized toolchain material, not
    # arbitrary package source. Verify before any extraction or tool use.
    with tarfile.open(tar_path, "r:gz") as archive:
        archive.extractall(path=tools, filter="data")
    goroot = canonical_dir(tools / "go")
    go = goroot / "bin/go"
    require((goroot / "VERSION").read_text().splitlines()[0] == "go1.26.3",
            "different actual pinned toolchain version")
    go_custody = physical(go)
    require(go_custody["sha256"] == receipt["go"]["sha256"] and go_custody["bytes"] == receipt["go"]["bytes"],
            "different actual Go toolchain from retained source selection")
    source = out / "tool-source" / "main.go"
    emit(source, a.helper_source.read_bytes())
    require(physical(source)["sha256"] == HELPER_SHA, "different isolated helper source")
    env = {"PATH": f"{goroot}/bin:/usr/bin:/bin", "HOME": str(out / "home"),
           "TMPDIR": str(out / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GO111MODULE": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
           "GOROOT": str(goroot), "GOPATH": str(out / "gopath"), "GOMODCACHE": str(out / "modcache"),
           "GOCACHE": str(out / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off", "GOVCS": "*:off",
           "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    emit_json(out / "REQUEST.json", {"schema": "treedb-page-library-candidate-inventory/request-v1",
                                    "artifact": original, "selection_sha256": a.selection_sha256,
                                    "go_list_sha256": a.go_list_sha256, "helper": helper,
                                    "go": go_custody, "official_go_archive_sha256": GO_ARCHIVE_SHA,
                                    "source_effect_authority": False})
    _PHASE = "isolated_source_inventory_tool_build"
    version = run(out, "go-version", [go, "version"], out / "tool-source", env)
    require(version == b"go version go1.26.3 linux/amd64\n", "different actual Go toolchain")
    helper_binary = out / "candidate-inventory"
    run(out, "helper-build", [go, "build", "-trimpath", "-buildvcs=false", "-o", helper_binary, source],
        out / "tool-source", env)
    # Run only the exact authored source-selection inspection tool, never
    # a program from the selected original source/dependency archives.
    binary = physical(helper_binary)
    _PHASE = "policy_free_measured_candidate_inventory"
    raw = run(out, "candidate-inventory", [helper_binary,
              "--selection-dir", selection, "--go-list", selection / "go-list-page.stdout",
              "--go-list-sha256", a.go_list_sha256, "--selection", selection / "PAGE-LIBRARY-SELECTION-ONLY.json",
              "--selection-sha256", a.selection_sha256], out / "tool-source", env)
    candidate = json.loads(raw)
    require(candidate["schema"] == "go2rust-dependency-capsules/library-selected-candidates-v1"
            and candidate["original_commit"] == ORIGINAL_COMMIT and candidate["original_tree"] == ORIGINAL_TREE
            and candidate["go_version"] == "go1.26.3" and candidate["go_list_sha256"] == a.go_list_sha256
            and candidate["selection_receipt_sha256"] == a.selection_sha256
            and candidate["packages"], "different actual policy-free candidate output")
    require(physical(a.artifact_zip) == original and physical(a.helper_source) == helper
            and physical(source)["sha256"] == HELPER_SHA and physical(go) == go_custody
            and physical(helper_binary) == binary, "actual source inventory tooling/custody changed")
    emit_json(out / "CANDIDATE-INVENTORY-RECEIPT.json", {
        "schema": "treedb-page-library-candidate-inventory/result-v1",
        "artifact": original, "selection_sha256": a.selection_sha256, "go_list_sha256": a.go_list_sha256,
        "helper": helper, "helper_binary": binary, "actual_candidate_output": physical(out / "candidate-inventory.stdout"),
        "source_tool_execution": True, "original_program_execution": False,
        "native_reader_source_selection": False, "startup_effect_authority": False, "rust_translation": False,
    })


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, tarfile.TarError) as exc:
        stop = {"schema": "treedb-page-library-candidate-inventory/stop-v1", "phase": _PHASE,
                "reason": str(exc), "source_effect_authority": False}
        if _OWNED is not None:
            emit_json(_OWNED / "CANDIDATE-INVENTORY-STOP.json", stop)
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
