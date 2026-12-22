#!/usr/bin/env python3
"""Replay the authored GoJQ numeric seam; type-check intact original source separately."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
support = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, read_project, archive_project, pin_input, read_deps, sha, record = (
    support[k] for k in ("Capture", "read_project", "archive_project", "pin_input",
                         "read_deps", "sha", "write_json")
)

MODULE = "example.invalid/gojq-numbered-int64"
GOJQ = "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b"
GOJQ_PINS = {
    "normalize.go": "5618f4feeb8e7edc0ef004ea7db35d4fbe8c05f3fc7267ed4eb1582baebe6a7b",
    "LICENSE": "0a4f2b71cac1c72259e616f92e61537697b45834552c95393cb63fbcfea4e581",
}
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_GC = "-gcflags=all=-d=variablemakethreshold=0"
EXPECTED = (b"true\n9 2\ntrue\n0 1\ntrue 0 false\ntrue 9223372036854775807 false\n"
            b"true -9223372036854775808 false\ntrue 6 60 true 60 true\n", b"")
PROBE_OUT = b"normalize.go:11 encoding/json.Number.Int64 -> (int64, error); nil-only\n"

def verify_original(cap, out, work, go, native_env, checkout, probe_source):
    out.mkdir(mode=0o700)
    rev, err = cap.run(["git", "--no-replace-objects", "-C", checkout, "rev-parse", "HEAD"],
                       work, native_env, out / "revision")
    assert not err and rev.decode().strip() == GOJQ
    for name, digest in GOJQ_PINS.items():
        cap.keep(out / name, pin_input(checkout / name, digest))
    # Type-check the entire unchanged file (not executed or transpiled).
    # The gc importer reads the exact pinned standard package exports.
    raw, err = cap.run([go, "list", "-p", "1", "-export", "-deps", "-json=ImportPath,Export,Standard",
                        "encoding/json", "math", "math/big", "strings"],
                       work, native_env, out / "stdlib-exports")
    assert not err
    dec, data = json.JSONDecoder(), raw.decode()
    table = {}
    while data.strip():
        row, n = dec.raw_decode(data.lstrip())
        data = data.lstrip()[n:]
        assert row.get("Standard") is True
        if row.get("Export"):
            table[row["ImportPath"]] = row["Export"]
    assert {"encoding/json", "math", "math/big", "strings"} <= table.keys()
    proof_src, exports = work / "typed-probe.go", work / "exports.json"
    proof_src.write_bytes(probe_source)
    record(exports, table)
    cap.keep(out / "typed-probe.go.source", probe_source)
    results = cap.run([go, "run", "-p", "1", "-buildvcs=false", proof_src, exports, out / "normalize.go"],
                      work, native_env, out / "typed-normalize")
    assert results == (PROBE_OUT, b"")
    for name, digest in GOJQ_PINS.items():
        assert pin_input(checkout / name, digest) == pin_input(out / name, digest)

def source_chain(frozen, source):
    snapshot = {"/".join(p): data for p, data in frozen.items()}
    entry, leaf = "src/main.rs", "src/ported/main.rs"
    group, unit = "p_" + sha(MODULE.encode())[:16], "f_" + sha(b"main.go")[:16]
    package = "src/groups/" + group + "/mod.rs"
    manifest = json.loads(snapshot["go2rust-manifest.json"])
    [row] = manifest["files"]
    assert (row["go"], row["rust"], row["sha256"], row["package"], row["role"]) == (
        "main.go", leaf, sha(source), MODULE, "production")
    assert snapshot["Cargo.toml"] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    top = snapshot[entry].decode().splitlines()
    decl = f'#[path="groups/{group}/mod.rs"] pub mod {group};'
    assert top.count(decl) == 1 and f"fn main() {{ crate::{group}::g_main(); }}" in top
    lines = snapshot[package].decode().splitlines()
    assert lines.count(f'#[path="../../ported/main.rs"] mod {unit};') == 1
    assert len([x for x in lines if x.startswith(f"pub use {unit}::") and re.search(r"\bg_main\b", x)]) == 1
    modules = []
    for line in top:
        if line == decl or not re.search(r"\bmod\s", line):
            continue
        m = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert m, line
        modules.append("src/" + m[1] + ".rs")
    assert len(set(modules)) == len(modules)
    core = {"src/go_closed_any.rs", "src/go_json_v1_stream.rs", "src/go_map.rs", "src/go_slice.rs", "src/go_string.rs"}
    assert core <= set(modules)
    body = snapshot[leaf]
    assert body.count(b"pub fn g_main()") == 1
    assert body.count(b".set_use_number()") == 1 and body.count(b".decode_into(") == 5
    assert body.count(b".int64_result()") == 2
    assert b".into_text().get(" in body and b".concat_number(" in body and b".bytes() < " in body
    assert b"pub(crate) fn int64_result" in snapshot["src/go_closed_any.rs"]
    actual = {entry, package, leaf, *modules}
    assert actual == {name for name in snapshot if name.endswith(".rs")}
    return entry, actual, {str(Path(package).parent / "../../ported/main.rs"): leaf}

def linked(log, target, mode, crate, sources, entry, aliases):
    rows = [json.loads(line) for line in log.splitlines()]
    assert [r["success"] for r in rows if r["reason"] == "build-finished"] == [True]
    [obj] = [x for x in rows if x["reason"] == "compiler-artifact" and x.get("executable")]
    assert (obj["target"]["kind"], obj["target"]["name"], obj["profile"]["test"], obj["fresh"]) == (
        ["bin"], "go2rust-output", False, False)
    assert obj["profile"]["opt_level"] == ("3" if mode == "release" else "0")
    assert obj["target"]["src_path"] == str(crate / entry) and obj["manifest_path"] == str(crate / "Cargo.toml")
    binary = target / mode / "go2rust-output"
    assert Path(obj["executable"]) == binary and binary.is_file() and binary.resolve(strict=True) == binary
    deps = binary.parent / "deps"
    assert deps.resolve(strict=True) == deps
    actual = []
    for i, p in enumerate(deps.iterdir()):
        assert i < 64
        if re.fullmatch(r"go2rust_output-[0-9a-f]+", p.name) and p.is_file() and not p.is_symlink() and p.samefile(binary):
            actual.append(p)
    [bin_dep] = actual
    data = read_deps(bin_dep.with_suffix(".d"))
    def escape(name):
        return str(name).replace("\\", "\\\\").replace(" ", "\\ ")
    paths = {name: name for name in sources} | aliases
    allowed = {escape(name): dest for key, dest in paths.items() for name in (key, crate / key)}
    rule = escape(bin_dep) + ": "
    [items] = [line[len(rule):] for line in data.decode().splitlines() if line.startswith(rule)]
    tokens = re.findall(r"(?:\\[^\r\n]|[^\\\s])+", items)
    assert " ".join(tokens) == items and all(t in allowed for t in tokens)
    assert len(tokens) == len(sources) and {allowed[t] for t in tokens} == sources
    assert all((crate / name).resolve(strict=True) == crate / name for name in sources)
    return binary, data

def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "checkout", "evidence"):
        p.add_argument(name, type=Path)
    op = p.parse_args()
    cli, checkout = op.compiler.resolve(strict=True), op.checkout.resolve(strict=True)
    out = op.evidence.absolute()
    assert out.parent.resolve(strict=True) == out.parent and cli.is_file() and os.access(cli, os.X_OK)
    out.mkdir(mode=0o700)
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LANG": "C", "GOENV": "off",
            "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local", "GOEXPERIMENT": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off", "GOMAXPROCS": "2"}
    go, rustc = (shutil.which(tool, path=host["PATH"]) for tool in ("go", "rustc"))
    assert go and rustc
    source = pin_input(HERE / "gojq-numbered-int64-witness.go.txt", "0014d14e0e140328d2b6f430a095edefec7b21772502169005cbce4e732b9973")
    original_probe = pin_input(HERE / "gojq-numbered-int64-type-probe.go.txt", "4434c0bc999c585d6131e4a40d271c63238c78533535f7e810ba99a1501edba5")
    with tempfile.TemporaryDirectory(prefix="rg-gojq-numbered-int64-") as tmp:
        work = Path(tmp).resolve(strict=True)
        cap = Capture(work)
        host |= {"GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod-cache")}
        rev, err = cap.run(["git", "--no-replace-objects", "-C", HERE, "rev-parse", "HEAD"],
                           work, host, out / "revision")
        tree, terr = cap.run(["git", "--no-replace-objects", "-C", HERE, "rev-parse", "HEAD^{tree}"],
                             work, host, out / "tree")
        assert not err and not terr and os.environ.get("GITHUB_SHA", rev.decode().strip()) == rev.decode().strip()
        with cli.open("rb") as handle:
            compiler = hashlib.file_digest(handle, "sha256").hexdigest()
        record(out / "provenance.json", {"compiler_commit": rev.decode().strip(), "compiler_tree": tree.decode().strip(),
               "compiler_sha256": compiler, "native": "go1.26.3/linux/amd64/v1", "rust": "1.93.1", "heap": HEAP,
               "gojq_original_shape_only": GOJQ, "gojq_original_whole_app": "not replayed or counted", "witness": sha(source)})
        assert cap.run([go, "version"], work, host, out / "go-version") == (b"go version go1.26.3 linux/amd64\n", b"")
        goroot, err = cap.run([go, "env", "GOROOT"], work, host, out / "go-root")
        assert not err
        for n in ("LICENSE", "PATENTS"):
            cap.keep(out / (n + "-Go"), pin_input(Path(goroot.decode().strip()) / n, support["PINS"][n]))
        verify_original(cap, out / "original-typecheck", work, go, host, checkout, original_probe)

        provider = host | {k: os.environ[k] for k in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if k in os.environ}
        provider.setdefault("RUSTUP_TOOLCHAIN", "1.93.1")
        assert provider["RUSTUP_TOOLCHAIN"] == "1.93.1"
        sysroot, err = cap.run([rustc, "--print", "sysroot"], work, provider, out / "rust-sysroot")
        assert not err
        sysbin = Path(sysroot.decode().strip()).resolve(strict=True) / "bin"
        bins, home, empty = (work / n for n in ("tools", "home", "empty"))
        for x in (bins, home, empty):
            x.mkdir(mode=0o700)
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            p = sysbin / name if name.startswith(("rust", "cargo")) else shutil.which(name)
            assert p
            (bins / name).symlink_to(Path(p).resolve(strict=True))
        rust = {"PATH": str(bins), "HOME": str(home), "CARGO_HOME": str(home / "cargo"), "LANG": "C",
                "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = {"PATH": str(empty), "HOME": str(home), "LANG": "C"}
        assert all(shutil.which("go", path=e["PATH"]) is None for e in (rust, direct))
        for name in ("cargo", "rustc"):
            ver, err = cap.run([name, "--version"], work, rust, out / (name + "-version"))
            assert not err and ver.split()[1] == b"1.93.1"

        lab = out / "authored"
        lab.mkdir(mode=0o700)
        source_dir = work / "source"
        source_dir.mkdir(mode=0o700)
        mod = f"module {MODULE}\n\ngo 1.26.3\n".encode()
        for name, raw in (("main.go", source), ("go.mod", mod)):
            (source_dir / name).write_bytes(raw)
            cap.keep(lab / (name + ".source"), raw)
        native = work / "native-go"
        cap.run([go, "build", "-p", "1", "-buildvcs=false", GO_GC, "-o", native, "."],
                source_dir, host, lab / "go-build")
        assert cap.run([native], work, direct, lab / "go-runtime") == EXPECTED
        native.unlink()
        live = work / "live-generated"
        cap.run([cli, "translate", "--source", source_dir, "--package", ".", "--tests", "omit", "--rust-layout",
                 "legacy", "--append-profile", HEAP, "--postprocess", "none", "--out", live],
                work, host, lab / "translate")
        frozen = read_project(live)
        assert len(frozen) <= 48 and sum(map(len, frozen.values())) <= 1024 * 1024
        archive = lab / "generated"
        archive_project(archive, frozen)
        record(lab / "snapshot.json", {"/".join(path): sha(data) for path, data in sorted(frozen.items())})
        entry, chain, aliases = source_chain(frozen, source)
        assert pin_input(source_dir / "main.go") == source and pin_input(source_dir / "go.mod") == mod
        shutil.rmtree(live)
        shutil.rmtree(source_dir)
        assert not any(x.exists() for x in (live, source_dir, native))
        for mode in ("debug", "release"):
            r, crate, target = lab / mode, work / (mode + "-sealed"), work / (mode + "-target")
            r.mkdir(mode=0o700)
            assert not os.path.lexists(target)
            archive_project(crate, frozen)
            def stable():
                assert read_project(crate) == read_project(archive) == frozen
            stable()
            try:
                flags = ["--release"] if mode == "release" else []
                log, _ = cap.run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                                 crate, rust | {"CARGO_TARGET_DIR": str(target)}, r / "cargo")
                actual, deps = linked(log, target, mode, crate, chain, entry, aliases)
                cap.keep(r / "rustc-dep-info.txt", deps)
                assert cap.run([actual], work, direct, r / "rust-runtime") == EXPECTED
            finally:
                stable()
            record(r / "receipt.json", {"profile": mode, "exit_status": 0, "exact_native_streams": True,
                   "go_absent": True, "dep_info_sha256": sha(deps),
                   "physical_inputs": {name: sha(frozen[tuple(name.split("/"))]) for name in sorted(chain)}})
    print("Intact GoJQ shape type-checked; separate numbered witness matched native and Go-free Rust debug/release.")

if __name__ == "__main__":
    main()
