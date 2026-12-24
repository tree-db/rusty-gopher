#!/usr/bin/env python3
"""Ordinary dependency-free downstream Cargo check, using an existing fixture.

No native/application execution and no package source acquisition. The
translator emits one new crate and source map; the explicit diagnose-rust
command alone runs the actual Cargo metadata/check. Independently authenticate
the physical original and generated ownership/ranges and full Cargo JSON.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import stat
import subprocess
import shutil


FIXTURE = Path("internal/compiler/testdata/typed_ir_control")
PINS = {
    "go.mod": (41, "c50ac42331f66282c5461d4432f1436a76f31075562192435b6be62cbafe53d9"),
    "main.go": (910, "fb341525ab6aa908f3f65ca0b48b7923de328a9bf735ed24ecbecd425e855bce"),
}
DECLARATIONS = {
    "pair": (13, 56), "positive": (57, 96), "calculate": (97, 550),
    "jump": (551, 616), "change": (632, 668), "compound": (669, 728),
    "contextual": (729, 790), "main": (791, 908),
}
PREFIX = "go.func/v1:example/typed-ir-control#"
MAP = "go2rust-rust-source-map.json"
REPORT = "rust-check.json"
RUST = "src/go/main.rs"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def canonical(path, directory=False):
    p = Path(path)
    require(p.is_absolute() and p.resolve(strict=True) == p,
            "noncanonical actual diagnostic path")
    mode = p.lstat().st_mode
    require(stat.S_ISDIR(mode) if directory else stat.S_ISREG(mode),
            "nonregular actual diagnostic input")
    return p


def relative(name):
    p = PurePosixPath(name)
    require(name and p.parts and not p.is_absolute() and p.as_posix() == name
            and all(part not in ("", ".", "..") for part in p.parts)
            and not any(ch in name for ch in ("\\", "\x00", "\r", "\n")),
            "noncanonical generated diagnostic member")
    return p


def raw(path):
    p = canonical(path)
    before = p.stat()
    require(0 <= before.st_size <= 128 * 1024 * 1024, "diagnostic proof byte bound")
    data = p.read_bytes()
    after = p.stat()
    require(len(data) == before.st_size == after.st_size
            and (before.st_ino, before.st_mtime_ns) == (after.st_ino, after.st_mtime_ns),
            "changed actual diagnostic input during read")
    return data


def unique_json(data):
    def pairs(items):
        out = {}
        for key, value in items:
            require(key not in out, "duplicate actual diagnostic JSON key")
            out[key] = value
        return out
    return json.loads(data, object_pairs_hook=pairs)


def emit(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("xb") as f:
        f.write(data)
    require(raw(path) == data, "different actual diagnostic artifact bytes")


def write_json(path, value):
    emit(path, (json.dumps(value, indent=2, sort_keys=True) + "\n").encode())


def census(root):
    root = canonical(root, directory=True)
    files = {}
    for folder, dirs, names in os.walk(root, followlinks=False):
        folder = canonical(folder, directory=True)
        for name in dirs:
            canonical(folder / name, directory=True)
        for name in names:
            p = canonical(folder / name)
            key = p.relative_to(root).as_posix()
            relative(key)
            data = raw(p)
            files[key] = {"bytes": len(data), "sha256": digest(data),
                          "execute_mode": stat.S_IMODE(p.stat().st_mode) & 0o111}
    return files


def run(proof, label, argv, cwd, env, timeout):
    argv = [str(x) for x in argv]
    write_json(proof / (label + ".request.json"), {"argv": argv, "cwd": str(cwd)})
    result = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            timeout=timeout, check=False)
    emit(proof / (label + ".stdout"), result.stdout)
    emit(proof / (label + ".stderr"), result.stderr)
    write_json(proof / (label + ".status.json"), {"exit": result.returncode,
              "stdout_sha256": digest(result.stdout), "stderr_sha256": digest(result.stderr)})
    require(result.returncode == 0, label + " failed; actual raw process evidence retained")
    return result


def verify_map(generated, source):
    snap = census(generated)
    map_bytes = raw(generated / MAP)
    mapping = unique_json(map_bytes)
    require(mapping["schema"] == "go2rust-rust-source-map/v1"
            and mapping["scope"] == "emitted"
            and mapping["ownership"]["schema"] == "go2rust-generated-ownership/v1",
            "different exact ordinary emitted source-map profile")
    receipt = unique_json(raw(generated / "go2rust-typed-ir.json"))
    require(receipt["backend"] == "typed-ir" and receipt["legacy_fallback"] is False
            and receipt["files"] == 1 and receipt["functions"] == mapping["emitted_functions"],
            "different actual ordinary typed function census")
    owned = mapping["ownership"]["files"]
    owners = {r["path"]: r for r in owned}
    require(len(owners) == len(owned) and list(owners) == sorted(owners)
            and set(owners) | {MAP} == set(snap) and MAP not in owners,
            "different complete emitted source-map physical ownership roster")
    for name, owner in owners.items():
        relative(name)
        require(owner["bytes"] == snap[name]["bytes"] and owner["sha256"] == snap[name]["sha256"],
                "different source-map actual owned bytes: " + name)
        if name == RUST:
            require(owner["role"] == "go_counterpart" and owner["owner"] == "example/typed-ir-control"
                    and owner["input"] == "main.go" and owner["input_role"] == "production"
                    and owner["input_sha256"] == PINS["main.go"][1],
                    "different original Go counterpart ownership")
        else:
            require(owner["role"] == "generated" and owner["owner"] == "compiler",
                    "unexpected ownership in ordinary unadapted fixture")
    require(len(mapping["files"]) == 1 and mapping["files"][0]["path"] == RUST
            and mapping["files"][0]["sha256"] == owners[RUST]["sha256"],
            "different exact ordinary mapped Rust file roster")
    rows = mapping["files"][0]["ranges"]
    originals = raw(source / "main.go")
    rust = raw(generated / RUST)
    seen, intervals = {}, []
    for row in rows:
        ident = row["declaration_id"]
        require(ident.startswith(PREFIX) and ident[len(PREFIX):] in DECLARATIONS
                and ident not in seen and row["ownership"] == "generated_body"
                and row["go_file"] == "main.go" and row["go_sha256"] == digest(originals),
                "different actual checked ordinary body owner")
        name = ident[len(PREFIX):]
        start, end = DECLARATIONS[name]
        require((row["go_start"], row["go_end"]) == (start, end)
                and originals[start:end].startswith(("func " + name + "(").encode())
                and originals[start:end].endswith(b"}"),
                "different exact retained original declaration interval")
        lo, hi = row["rust_start"], row["rust_end"]
        require(0 <= lo < hi <= len(rust) and (lo == 0 or rust[lo-1:lo] == b"\n")
                and rust[lo:hi].startswith(b"pub fn ") and rust[lo:hi].endswith(b"}\n"),
                "different actual emitted Rust body interval")
        seen[ident] = row
        intervals.append((lo, hi))
    require(set(seen) == {PREFIX + name for name in DECLARATIONS},
            "missing exact checked original generated body")
    # Any genuine synthetic frame remains explicitly unmapped; do not
    # derive a declaration from its Rust symbol. This ordinary fixture
    # contains no closures. All original positive intervals above remain.
    for row in mapping["unmapped_intervals"]:
        lo, hi = row["rust_start"], row["rust_end"]
        require(row["path"] == RUST and row["reason"] in (
                    "synthetic_package_initializer", "synthetic_lexical_frame")
                and 0 <= lo < hi <= len(rust) and (lo == 0 or rust[lo-1:lo] == b"\n")
                and rust[lo:hi].startswith(b"pub fn ") and rust[lo:hi].endswith(b"}\n"),
                "different actual explicit unmapped synthetic frame")
        intervals.append((lo, hi))
    intervals.sort()
    physical_starts = [i for i in range(len(rust)) if (i == 0 or rust[i-1:i] == b"\n")
                       and rust.startswith(b"pub fn ", i)]
    require([lo for lo, _ in intervals] == physical_starts
            and len(intervals) == mapping["emitted_functions"]
            and all(a[1] == b[0] for a, b in zip(intervals, intervals[1:]))
            and intervals[-1][1] == len(rust),
            "different complete actual counterpart function boundaries")
    return mapping, map_bytes, snap, rust


def check_report(report, generated, mapping, map_bytes, snap, rust):
    r = unique_json(raw(report))
    require(r["schema"] == "go2rust-rust-check-diagnostics/v1" and r["status"] == "checked"
            and r["phase"] == "complete" and r["generated_project"] == str(generated)
            and r["map_scope"] == "emitted" and r["source_intact"] is True
            and r["checked_source_intact"] is True
            and r["source_map_sha256"] == digest(map_bytes) and r["source_map"] == mapping,
            "different actual positive immutable source map report")
    snapshot_hash = digest(json.dumps({k: v["sha256"] for k,v in snap.items()},
                                      sort_keys=True, separators=(",", ":")).encode())
    require(r["project_snapshot_sha256"] == r["checked_snapshot_sha256"] == snapshot_hash,
            "different original/private checked complete source snapshot digest")
    checked=Path(r["checked_project"])
    work=Path(r["check_cwd"])
    require(checked.is_absolute() and checked==work/"project" and work.is_absolute()
            and work.name.startswith("go2rust-rust-diagnostics-")
            and not work.is_relative_to(generated) and not generated.is_relative_to(work),
            "Cargo did not check a distinct private staged immutable project")
    meta = r["cargo_metadata"]
    require(meta["status"] == {"exited": True, "exit_code": 0}
            and meta["argv"][1:6] == ["metadata", "--offline", "--locked", "--no-deps", "--format-version"]
            and meta["argv"][6:] == ["1", "--manifest-path", str(checked / "Cargo.toml")],
            "different actual dependency-free offline Cargo metadata")
    metadata = unique_json(base64.b64decode(meta["stdout"], validate=True))
    require(len(metadata["packages"]) == 1 and metadata["workspace_root"] == str(checked)
            and metadata["packages"][0]["id"] == r["package_id"]
            and metadata["packages"][0]["manifest_path"] == str(checked / "Cargo.toml")
            and metadata["packages"][0]["dependencies"] == [],
            "different actual selected Cargo root package")
    target = Path(metadata["target_directory"])
    require(target.is_absolute() and not target.is_relative_to(generated) and target != generated,
            "Cargo target not isolated from generated source")
    expected_args = ["check","--locked","--offline","--message-format=json","--manifest-path",
                     str(checked / "Cargo.toml"),"--target","x86_64-unknown-linux-gnu",
                     "--target-dir",str(target),"--bin","go2rust-output"]
    require(r["check_argv"][1:] == expected_args and r["check_argv"][0] == meta["argv"][0]
            and work.is_absolute() and not work.is_relative_to(generated) and not generated.is_relative_to(work)
            and meta["cwd"]==str(work) and target==work/"target",
            "different actual isolated offline Cargo check")
    require(set(r["toolchain"])==set(r["tool_versions"])=={"cargo","rustc"},
            "different actual local Rust tool custody")
    for name in ("cargo","rustc"):
        tool=r["toolchain"][name]
        data=raw(Path(tool["path"]))
        version=r["tool_versions"][name]
        verbose=base64.b64decode(version["stdout"],validate=True)
        require(tool["bytes"]==len(data) and tool["sha256"]==digest(data)
                and version["status"]=={"exited":True,"exit_code":0}
                and version["argv"]==[tool["path"],"--version","--verbose"]
                and version["cwd"]==str(work) and base64.b64decode(version["stderr"],validate=True)==b""
                and verbose.startswith((name+" 1.93.1 ").encode())
                and b"\nhost: x86_64-unknown-linux-gnu\n" in verbose,
                "different actual pinned local Rust tool binary/identity")
    env=dict(row.split("=",1) for row in r["environment"])
    expected_env={"PATH":str(Path(r["toolchain"]["cargo"]["path"]).parent),
        "HOME":str(work/"cargo-home"),"CARGO_HOME":str(work/"cargo-home"),
        "CARGO_TARGET_DIR":str(target),"TMPDIR":str(work/"tmp"),
        "RUSTC":r["toolchain"]["rustc"]["path"],"CARGO_NET_OFFLINE":"true",
        "CARGO_TERM_COLOR":"never","LC_ALL":"C","TZ":"UTC"}
    require(len(r["environment"])==len(env) and env==expected_env
            and r["check_argv"][0]==r["toolchain"]["cargo"]["path"]
            and not shutil.which("go",path=env["PATH"]),
            "different actual isolated installed-tool check environment")
    c = r["cargo_check"]
    require(c["schema"] == "go2rust-cargo-diagnostics/v1"
            and c["process"] == {"exited": True, "exit_code": 0}
            and c["succeeded"] is True and c["build_finished"] is True
            and c["stream_issues"] == [] and c["source_map_issues"] == [],
            "different actual successful Cargo check status")
    stdout = base64.b64decode(c["stdout"], validate=True)
    stderr = base64.b64decode(c["stderr"], validate=True)
    events = [(i+1, unique_json(line)) for i,line in enumerate(stdout.split(b"\n")) if line.strip()]
    require(events and events[-1][1]["reason"] == "build-finished" and events[-1][1]["success"] is True
            and sum(e["reason"] == "build-finished" for _,e in events) == 1
            and c["events"] == [{"record":i,"reason":e["reason"]} for i,e in events],
            "different complete raw Cargo event stream")
    actual_messages = [(i,e) for i,e in events if e["reason"] == "compiler-message"]
    require(len(c["diagnostics"]) == len(actual_messages), "dropped actual compiler diagnostic")
    for d,(record,event) in zip(c["diagnostics"],actual_messages):
        msg=event["message"]
        require(d["record"]==record and d["compiler_message"]==event
                and d["level"]==msg["level"] and d["message"]==msg["message"]
                and d["package_id"]==event["package_id"]==r["package_id"]
                and msg["level"] not in ("error","failure-note","ice") and not msg["level"].startswith("error:"),
                "different complete actual compiler message")
        actual_spans=[]
        def visit(message,children):
            for i,span in enumerate(message["spans"]):actual_spans.append((children,i,span))
            for i,child in enumerate(message["children"]):visit(child,children+[i])
        visit(msg,[])
        require(len(d["span_mappings"])==len(actual_spans),"dropped actual diagnostic span")
        primary=[]
        for mapped,(children,i,span) in zip(d["span_mappings"],actual_spans):
            require(mapped["children"]==children and mapped["span_index"]==i
                    and mapped["primary"]==span["is_primary"] and mapped["file_name"]==span["file_name"]
                    and mapped["byte_start"]==span["byte_start"] and mapped["byte_end"]==span["byte_end"],
                    "different actual primary/child/source span")
            if mapped["status"]=="mapped":
                actual_row=mapped["range"]
                require(span["expansion"] is None and mapped["rust_path"]==RUST
                        and mapped["rust_sha256"]==digest(rust)
                        and span["file_name"] in (RUST,str(checked / RUST))
                        and actual_row in mapping["files"][0]["ranges"]
                        and actual_row["rust_start"]<=span["byte_start"]<span["byte_end"]<=actual_row["rust_end"],
                        "different independently verified positive physical diagnostic mapping")
                if not children and span["is_primary"]:primary.append(actual_row["declaration_id"])
            else:
                require("range" not in mapped, "unmapped diagnostic gained guessed ownership")
        require(d["primary_declarations"]==sorted(set(primary))
                and d["primary_owners"]==[{"declaration_id":i,"ownership":"generated_body"}
                                           for i in sorted(set(primary))],
                "different actual primary owner groups")
    return {"raw_stdout_sha256":digest(stdout), "raw_stderr_sha256":digest(stderr),
            "actual_compiler_messages":len(actual_messages), "actual_package_id":r["package_id"]}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "compiler", "out"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    repo = canonical(args.repository, directory=True)
    compiler = canonical(args.compiler)
    fixture = canonical(repo / FIXTURE, directory=True)
    out = Path(args.out)
    require(out.is_absolute() and out.parent.resolve(strict=True) == out.parent
            and not os.path.lexists(out) and not out.is_relative_to(repo)
            and not repo.is_relative_to(out) and not compiler.is_relative_to(out),
            "different fresh disjoint ordinary diagnostic evidence directory")
    source_before = census(fixture)
    require(set(source_before) == set(PINS), "different exact existing positive source roster")
    for name,pin in PINS.items():
        require((source_before[name]["bytes"],source_before[name]["sha256"]) == pin,
                "different immutable existing ordinary source")
    compiler_hash = digest(raw(compiler))
    out.mkdir(mode=0o700)
    source, generated = out / "source", out / "generated"
    for name in sorted(PINS):
        emit(source / name, raw(fixture / name))
    before = census(source)
    require(before == source_before, "different ordinary source snapshot")
    env = os.environ.copy()
    env.update(GOWORK="off",GOPROXY="off",GOSUMDB="off",GOTOOLCHAIN="local",
               GOENV="off",GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
               CGO_ENABLED="0",GOEXPERIMENT="",GODEBUG="",GOFIPS140="off",RUSTUP_TOOLCHAIN="1.93.1")
    run(out,"translate",[compiler,"translate","--backend","typed-ir","--source",source,
        "--package",".","--tests","omit","--postprocess","none","--rust-source-map","--out",generated],
        source,env,180)
    mapping,map_bytes,snapshot,rust = verify_map(generated,source)
    report=out / REPORT
    run(out,"diagnose-rust",[compiler,"diagnose-rust","--generated",generated,"--report",report],out,env,420)
    result=check_report(report,generated,mapping,map_bytes,snapshot,rust)
    require(census(generated)==snapshot and census(source)==before and census(fixture)==source_before
            and digest(raw(compiler))==compiler_hash,
            "same ordinary generated/original source or actual compiler changed")
    write_json(out / "RESULT.json",{"schema":"typed-ir-ordinary-cargo-diagnostics-positive/v1","status":"PASS",
        "compiler_sha256":compiler_hash,"source_map_sha256":digest(map_bytes),
        "report_sha256":digest(raw(report)),"original_generated_body_owners":len(DECLARATIONS),
        "actual_emitted_functions":mapping["emitted_functions"],"generated_files":len(snapshot),
        "original_source_intact":True,"generated_source_intact":True,"native_execution":False,
        "application_execution":False,"new_source_acquisition":False,"cargo_check":result})


if __name__ == "__main__":
    main()
