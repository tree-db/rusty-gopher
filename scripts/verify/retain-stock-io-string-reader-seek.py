#!/usr/bin/env python3
"""Copy only bounded named proof members from the independent stock strings.Reader.Seek replay."""

import argparse
from contextlib import contextmanager
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import runpy
import stat

SHARED = runpy.run_path(str(Path(__file__).resolve().with_name("verify-gbe-original-builtins.py")))
read_project = SHARED["readable_project_files"]
CASES = {"stock": "ExampleSeeker_Seek", "control": "Example_closedStringSeekCursor"}
SOURCE_PINS = {
    "stock": (5668, "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf"),
    "control": (2548, "b88a0755041a7b0337ff782d383e1f73010c5b71e3929b9d7395beb926845d18"),
}
CAPTURE_PINS = {
    "stock": "cffbfb41d5f3b8c94287d3c7a1d7778151fe1abd943face0db8c283d8b1acec5",
    "control": "78b83ff54fba18d1db4811ff02191a9eb233af9b4037d0c11daffba77d00c9eb",
}
HELPER_ORDER_PINS = {
    "transitive": "47ef255d4e60a0dc33d95d821a7cef78e838b6918449e3e60f2d988cb9a08d9b",
    "recursive": "6b754c072d11bb8c208c07fabad2de0334a27e1b0bd0acae5e3c6db9d2757170",
    "opaque": "90a0d2aed29521e4805b17c476f57841a839e56edae01451c367cd333c1775c2",
    "detached": "9f5816ebe94a5b0ab398ba9eddebd989fc13f30aade02a9a3793c16e50f60c71",
    "unrelated-stock": "06bdd8258c805142ad6bebb1fff8f24e102d19a672df0ca827b2e659829dedd8",
}
STARTUP_ORDER_PINS = {
    "trap": "b35bd86caec6552362d5c09f1e144509688b8bd0c746f3601506cac3527e9825",
    "tuple": "5b246dcafed1393f9c0813483768a7ce8209a9e47004677ef287fe81239d5b13",
    "receiver": "f05af5208efcf898160754857dfc958f8fd5cc77034f6795bb13c5c22286ed10",
    "safe": "f247c92f189e18468afa4cc0caae5cc58464d29555dfc01733dade2ba4c4860a",
    "ordered": "e766430e3e99728e0face8c2baf719441757d1e831ca3770b98651b7112ce265",
}
NOTICE = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
MAX_FILES, MAX_ONE, MAX_TOTAL = 160, 1024 * 1024, 6 * 1024 * 1024
RAW = ("stdout", "stderr", "exit-status")


def need(value, message):
    if not value:
        raise ValueError(message)


def digest(data):
    return sha256(data).hexdigest()


@contextmanager
def directory(path):
    fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        yield fd
    finally:
        os.close(fd)


def names(fd):
    result = set()
    with os.scandir(fd) as listing:
        for entry in listing:
            result.add(entry.name)
            need(len(result) <= MAX_FILES, "unbounded stock Seeker proof output entries")
    return result


def exact_read(parent, name):
    def identity(s):
        return (s.st_dev, s.st_ino, s.st_mode, s.st_size, s.st_nlink, s.st_mtime_ns, s.st_ctime_ns)

    before = os.stat(name, dir_fd=parent, follow_symlinks=False)
    need(stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 <= before.st_size <= MAX_ONE,
         f"not a bounded single-link named proof member: {name!r}")
    fd = os.open(name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=parent)
    with os.fdopen(fd, "rb") as stream:
        opened = os.fstat(stream.fileno())
        need(identity(opened) == identity(before), f"named proof member changed before read: {name!r}")
        data = stream.read(opened.st_size + 1)
        need(len(data) == opened.st_size and identity(os.fstat(stream.fileno())) == identity(opened),
             f"named proof member changed during read: {name!r}")
    return data


def proof_names():
    top = {"LICENSE-Go-Website", "receipt.json", "order-main.go.source"}
    top |= {f"helper-{label}.go.source" for label in HELPER_ORDER_PINS}
    dirs = {f"{case}-generated" for case in CASES}
    stages = {"go-stock-canonical", "go-stock-canonical-compile", "go-order-compile", "go-order", "translate-order"}
    for label in HELPER_ORDER_PINS:
        runs = ("go", "debug", "release") if label in ("detached", "unrelated-stock") else ("go", "translate")
        stages |= {f"helper-{label}-{run}" for run in runs}
    for case in CASES:
        top |= {f"{case}-example_test.go.source", f"{case}-generated.json", f"{case}-source-chain.json"}
        stages |= {f"go-{case}-compile", f"go-{case}-selected", f"translate-{case}"}
        for profile in ("debug", "release"):
            tag = f"rust-{case}-{profile}"
            top.add(tag + ".rustc-dep-info")
            stages |= {tag, tag + "-listing", tag + "-compile"}
    return top | {f"{tag}.{kind}" for tag in stages for kind in RAW}, dirs


def verify_completed(proof, snapshots, compiler_sha256):
    result = json.loads(proof["receipt.json"])
    need(result["compiler_sha256"] == compiler_sha256,
         "raw proof does not belong to the exact compiler recorded by Core")
    need(result["append_profile"] == "go1.26.3-linux-amd64-v1-heap"
         and result["go_gcflags"] == "-gcflags=all=-d=variablemakethreshold=0"
         and result["control_sha256"] == SOURCE_PINS["control"][1]
         and result["go_bsd_notice_sha256"] == NOTICE, "wrong replay/version, witness or notice receipt")
    need(set(result["examples"]) == set(CASES), "stock and independent witness must be separate")
    order = result["separate_order_refusal"]
    diag = {"code": "unsupported", "path": "main.go", "line": 12, "column": 7,
            "detail": "separate buffered I/O or Unicode adapter operands that mix calls with a possible trap"}
    need(digest(proof["order-main.go.source"]) == order["source_sha256"] == "f3868e81a8e9e2980afb77fe6adbe5d4911577663d2f39454692a9a1b65d0a57"
         and order == {"source_sha256": order["source_sha256"], "go_exit": 2, "translate_exit": 2,
                       "generated": False, "diagnostic": diag}
         and proof["go-order-compile.exit-status"] == b"0\n"
         and proof["go-order.exit-status"] == proof["translate-order.exit-status"] == b"2\n"
         and proof["go-order.stderr"].startswith(b"panic: seek-side\n")
         and not proof["go-order.stdout"] and not proof["translate-order.stdout"]
         and json.loads(proof["translate-order.stderr"]) == diag, "independent Seek order refusal changed")
    helpers = result["helper_order"]
    need(set(helpers) == set(HELPER_ORDER_PINS), "missing a typed call-graph control")
    for label, expected_sha in HELPER_ORDER_PINS.items():
        stem = "helper-" + label
        source = proof[stem + ".go.source"]
        need(helpers[label]["source_sha256"] == digest(source) == expected_sha,
             stem + ": wrong source provenance")
        if label in ("detached", "unrelated-stock"):
            stderr = b"2\n" if label == "detached" else b""
            for stage in ("go", "debug", "release"):
                tag = stem + "-" + stage
                need(proof[tag + ".exit-status"] == b"0\n" and not proof[tag + ".stdout"]
                     and proof[tag + ".stderr"] == stderr, tag + ": wrong observed result")
            continue
        [line] = [i for i, row in enumerate(source.splitlines(), 1) if b"sink(1/z" in row]
        expected = diag | {"line": line}
        need(helpers[label]["generated"] is False and helpers[label]["diagnostic"] == expected
             and proof[stem + "-go.exit-status"] == proof[stem + "-translate.exit-status"] == b"2\n"
             and not proof[stem + "-go.stdout"] and not proof[stem + "-translate.stdout"]
             and proof[stem + "-go.stderr"].startswith(b"panic: seek-side\n")
             and json.loads(proof[stem + "-translate.stderr"]) == expected,
             stem + ": wrong call-graph refusal")
    startup = result["closed_init_order"]
    need(set(startup) == set(STARTUP_ORDER_PINS), "missing a closed-init order control")
    for label, expected_sha in STARTUP_ORDER_PINS.items():
        row = startup[label]
        need(row["source_sha256"] == expected_sha, label + ": wrong startup source")
        if label in ("safe", "ordered"):
            want = "7 2 1\n" if label == "safe" else "first-call\nseek-call\n7 5\n"
            need(row["go_exit"] == 0 and row["stderr"] == want and row["profiles"] == ["debug", "release"],
                 label + ": wrong positive startup receipt")
            continue
        need(row["go_exit"] == row["translate_exit"] == 2 and row["generated"] is False
             and row["go_first_line"] == "seek-call" and row["diagnostic"]["code"] == "unsupported"
             and row["diagnostic"]["detail"] == diag["detail"], label + ": wrong startup order refusal")
    need(proof["go-stock-canonical.exit-status"] == b"0\n" and not proof["go-stock-canonical.stderr"],
         "canonical original Go receipt did not exit normally")
    for case, root in CASES.items():
        row = result["examples"][case]
        expected_size, expected_digest = SOURCE_PINS[case]
        source = proof[f"{case}-example_test.go.source"]
        need(len(source) == expected_size and digest(source) == expected_digest and row["root"] == root
             and row["original"] is (case == "stock") and row["source_sha256"] == expected_digest,
             f"{case}: wrong scope or source bytes")
        need(proof[f"go-{case}-selected.exit-status"] == b"0\n" and not proof[f"go-{case}-selected.stderr"],
             f"{case}: selected native Go receipt did not exit normally")
        snapshot = snapshots[case]
        inventory = [{"path": "/".join(parts), "bytes": len(data), "sha256": digest(data)}
                     for parts, data in sorted(snapshot.items())]
        need(inventory == row["generated_snapshot"] == json.loads(proof[f"{case}-generated.json"]),
             f"{case}: archive differs from the original frozen Rust project")
        chain = json.loads(proof[f"{case}-source-chain.json"])
        need(chain == row["required_source_chain"], f"{case}: exact qualified test chain changed")
        paths = chain["source_sha256"]
        required = {"src/lib.rs", "src/go_io.rs", "src/go_example.rs", "src/go_slice.rs", "src/go_string.rs"}
        if case == "control":
            required.add("src/go_error.rs")
        need(len(paths) == (8 if case == "control" else 7) and required <= paths.keys()
             and digest(row["expected_capture"].encode()) == CAPTURE_PINS[case] == row["expected_capture_sha256"]
             and bool(re.fullmatch(r"p_[a-f0-9]{16}::f_[a-f0-9]{16}::g_" + re.escape(root),
                                   chain["qualified_root"])),
             f"{case}: wrong library/group/test/runtime chain in receipt")
        for key, value in paths.items():
            need(digest(snapshot[tuple(key.split("/"))]) == value, f"{case}: source-chain pin changed: {key}")
        for profile in ("debug", "release"):
            tag = f"rust-{case}-{profile}"
            entry = row["native"][profile]
            need(entry["root"] == chain["qualified_root"]
                 and entry["rustc_dep_info_file"] == tag + ".rustc-dep-info"
                 and digest(proof[tag + ".rustc-dep-info"]) == entry["rustc_dep_info_sha256"]
                 and proof[tag + ".exit-status"] == b"0\n" and not proof[tag + ".stderr"],
                 f"{case}/{profile}: linked binary, root or direct status receipt changed")


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("proof", type=Path)
    arg.add_argument("driver", type=Path)
    arg.add_argument("destination", type=Path)
    arg.add_argument("compiler_sha256")
    p = arg.parse_args()
    need(bool(re.fullmatch(r"[a-f0-9]{64}", p.compiler_sha256)), "invalid tested compiler identity")
    raw, frozen = {}, {}
    omitted_unsealed = []
    kept = {}
    total = 0

    def take(parts, data):
        nonlocal total
        total += len(data)
        need(parts not in kept and len(kept) < MAX_FILES and len(data) <= MAX_ONE and total <= MAX_TOTAL,
             "stock Seeker retention bounds exceeded")
        kept[parts] = data

    driver_expected = {f"verifier.{kind}" for kind in RAW}
    with directory(p.driver) as fd:
        need(names(fd) == driver_expected, "unexpected or missing driver receipts")
        for name in sorted(driver_expected):
            take(("driver", name), exact_read(fd, name))
    status = kept[("driver", "verifier.exit-status")]
    need(bool(re.fullmatch(rb"[0-9]{1,3}\n", status)), "invalid replay driver status")
    completed = status == b"0\n"
    allowed, allowed_dirs = proof_names()
    if os.path.lexists(p.proof):
        with directory(p.proof) as fd:
            found = names(fd)
            need(found <= (allowed | allowed_dirs), "unexpected proof entry (no scratch or tool artifacts)")
            if completed:
                need(found == (allowed | allowed_dirs), "successful replay omitted named proof members")
            for name in sorted(found & allowed):
                raw[name] = exact_read(fd, name)
                take(("replay", name), raw[name])
        for case in CASES:
            folder = f"{case}-generated"
            if folder not in found:
                continue
            if not completed and f"{case}-generated.json" not in raw:
                omitted_unsealed.append(folder)
                continue
            snapshot = read_project(p.proof / folder)
            for parts, data in sorted(snapshot.items()):
                take(("replay", folder, *parts), data)
            frozen[case] = snapshot
    else:
        need(not completed, "successful replay has no bounded evidence root")
    if "LICENSE-Go-Website" in raw:
        need(digest(raw["LICENSE-Go-Website"]) == NOTICE, "invalid Go BSD notice in proof")
    for case in CASES:
        name = f"{case}-example_test.go.source"
        if name in raw:
            n, pin = SOURCE_PINS[case]
            need((len(raw[name]), digest(raw[name])) == (n, pin), f"unexpected {case} source")
    if completed:
        verify_completed(raw, frozen, p.compiler_sha256)
    # All bytes were already independently bounded before copying. Never
    # archive the working tree, tool paths, test executables or Cargo targets.
    archive = p.destination / "proof"
    archive.mkdir(mode=0o700)
    for parts, data in sorted(kept.items()):
        leaf = archive.joinpath(*parts)
        leaf.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with leaf.open("xb") as stream:
            need(stream.write(data) == len(data), f"incomplete bounded copy: {leaf.name}")
    print(json.dumps({
        "completed": completed, "total_bytes": total, "omitted_unsealed": omitted_unsealed,
        "limits": {"count": MAX_FILES, "one_member": MAX_ONE, "total": MAX_TOTAL},
        "files": [{"path": "proof/" + "/".join(parts), "bytes": len(data), "sha256": digest(data)}
                  for parts, data in sorted(kept.items())],
    }, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
