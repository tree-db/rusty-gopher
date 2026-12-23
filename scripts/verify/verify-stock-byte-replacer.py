#!/usr/bin/env python3
"""Replay the unchanged stock ExampleNewReplacer and both distinct byte controls."""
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
    raise SystemExit("the byte Replacer proof requires enabled assertions")
HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-append-float.py"))
Capture, pin = BASE["Capture"], BASE["pin"]
base_snapshot, restore, linked_test = BASE["snapshot"], BASE["restore"], BASE["linked_test"]
PROFILE = BASE["PROFILE"]
PINS = {
    "src/strings/example_test.go": "75d45bef64d130ec3a784997b8cfbb641a6e59724a62ab5a1cde98ee578419d5",
    "src/strings/replace.go": "fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
    "src/strings/strings.go": "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
    "src/unsafe/unsafe.go": "139f79859cb2c690b63b56afe5c385b694ca418ce2dead0ab9d6b1568fad933c",
    "src/runtime/malloc.go": "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
    "src/runtime/slice.go": "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
STUB = b"package strings\n"
CONTROL = br"""package strings_test

import (
	"fmt"
	"strings"
)

func Example() {
	r := strings.NewReplacer("<", "&lt;", "<", "ignored", ">", "&gt;", "&", "@", "\x00", "", "\xff", "Z")
	fmt.Println(r.Replace("<&>\xff\x00"))
	fmt.Println(r.Replace("left>\x00<"))
	fmt.Println(r.Replace("keep"))
	// Output:
	// &lt;@&gt;Z
	// left&gt;&lt;
	// keep
}
"""
BYTE_TO_BYTE_CONTROL = br"""package strings_test

import (
	"fmt"
	"strings"
)

func Example() {
	r := strings.NewReplacer("a", "X", "a", "Y", "\xff", "Z", "!", "?")
	fmt.Println(r.Replace("a!\xffa keep"))
	// Output: X?ZX keep
}
"""
ROOT = {"stock": "ExampleNewReplacer", "authored": "Example", "authored-byte-to-byte": "Example"}
EXPECT = {"stock": b"This is &lt;b&gt;HTML&lt;/b&gt;!\n", "authored": b"&lt;@&gt;Z\nleft&gt;&lt;\nkeep\n",
          "authored-byte-to-byte": b"X?ZX keep\n"}
COUNTS = {"stock": 1, "authored": 3, "authored-byte-to-byte": 1}
NOTICE = ("GO-STOCK-STRING-REPLACER.txt",)


def snapshot(root):
    # The common crate snapshot deliberately ignores arbitrary root text.
    # Admit only this exact stable single-link regular provider notice.
    files = base_snapshot(root)
    assert NOTICE not in files
    notice = pin(root.joinpath(*NOTICE), PINS["LICENSE"])
    assert len(notice) == 1453
    files[NOTICE] = notice
    return files


def sha(data):
    return hashlib.sha256(data).hexdigest()


def json_receipt(cap, path, value):
    cap.keep(path, (json.dumps(value, indent=2, sort_keys=True) + "\n").encode())


def original_golden(raw, root, expected):
    [body] = re.findall(rb"(?m)^func " + root.encode() + rb"\(\) \{\n(.*?)^\}$", raw, re.S)
    [gold] = body.split(b"\t// Output:")[1:]
    lines = gold.splitlines()
    if lines and lines[0].startswith(b" "):
        assert len(lines) == 1 and lines[0][1:] + b"\n" == expected
    else:
        assert lines[0] == b"" and all(x.startswith(b"\t// ") for x in lines[1:])
        assert b"".join(x[4:] + b"\n" for x in lines[1:]) == expected


def selected_project(files, module, source, name, expected, sites, byte_to_byte=False):
    manifest = json.loads(files[("go2rust-manifest.json",)])
    external = module + "_test [" + module + ".test]"
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [external]
    by_source = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(by_source) == {"stock.go", "example_test.go"}
    decls, aliases = set(), {}
    required = {Path("src/lib.rs"), Path("src/go_example.rs"), Path("src/go_string.rs"),
                Path("src/go_native_string_replacer.rs")}
    for n, package, role, data in (("stock.go", module, "production", STUB),
                                    ("example_test.go", external, "test", source)):
        port = Path("src/ported", Path(n).stem + ".rs")
        assert by_source[n] == {"go": n, "rust": port.as_posix(), "package":package, "role":role, "sha256":sha(data)}
        group = "p_" + sha(package.encode())[:16]
        leaf = "f_" + sha(n.encode())[:16]
        gate = "#[cfg(test)] " if role == "test" else ""
        groupfile = Path("src/groups", group, "mod.rs")
        assert files[groupfile.parts] == (f'{gate}#[path="../../{port.relative_to("src").as_posix()}"] mod {leaf};\n').encode()
        decls.add(f'{gate}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode())
        aliases[groupfile.parent / "../.." / port.relative_to("src")] = port
        required.update((groupfile, port))
        if role == "test":
            test = f"{group}::{leaf}::g_{name}"
            leaf_data = files[port.parts]
            assert leaf_data.startswith(f"// Generated by go2rust. Do not edit.\n#[test]\nfn g_{name}() {{\n".encode())
            assert leaf_data.count(b"crate::go_native_string_replacer::Replacer::from_rules(") == 1
            if byte_to_byte:
                # Check the physical legacy table, in Go argument order.
                # All four destinations are one byte; duplicate 97's
                # distinct outputs must remain visible to the native method.
                assert leaf_data.count(
                    b"crate::go_native_string_replacer::Replacer::from_rules(&[(97u8, &[88,]), "
                    b"(97u8, &[89,]), (255u8, &[90,]), (33u8, &[63,])])"
                ) == 1
            assert leaf_data.count(b'.expect("proved bounded original byte replacement")') == leaf_data.count(b".replace(") == sites
            assert leaf_data.count(b"crate::go_example::run(|| {") == 1
            [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", leaf_data)
            assert bytes(int(x) for x in digits.split(b",") if x.strip()) == expected[:-1]
        else:
            assert files[port.parts] == b"// Generated by go2rust. Do not edit.\n"
    roots = json.loads(files[("go2rust-test-selection.json",)])["roots"]
    assert [(r["name"], r["go"], r["kind"]) for r in roots if r["selected"]] == [(name, "example_test.go", "example")]
    assert files[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    runtime = ("src", "go_native_string_replacer.rs")
    stock = HERE.parents[1] / "internal/compiler/runtime"
    assert files[runtime] == pin(stock / "go_native_string_replacer.rs")
    assert files[NOTICE] == pin(stock / "go_native_string_replacer.LICENSE", PINS["LICENSE"])
    top = files[("src", "lib.rs")]
    assert top.count(b"#[cfg(test)]\nmod go_native_string_replacer;\n") == 1
    assert b"pub mod go_string;" in top and b"#[cfg(test)] mod go_example;" in top
    assert decls <= set(top.splitlines())
    return required, aliases, test


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--binary", type=Path, required=True)
    ap.add_argument("--evidence", type=Path, required=True)
    opts = ap.parse_args()
    compiler, evidence = opts.binary.resolve(strict=True), opts.evidence.resolve()
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-byte-replacer-") as temp:
        work = Path(temp).resolve()
        cap = Capture(work)
        for n in ("home", "tmp", "tools", "empty"):
            (work / n).mkdir(mode=0o700)
        clean = dict(HOME=str(work/"home"), TMPDIR=str(work/"tmp"), LC_ALL="C")
        host = clean | {"PATH": os.environ["PATH"]}
        direct = clean | {"PATH": str(work/"empty")}
        go, git = (shutil.which(n, path=host["PATH"]) for n in ("go", "git"))
        assert go and git
        gover = host | dict(GOTOOLCHAIN="local", GOWORK="off", GOENV="off", GOFLAGS="", GOEXPERIMENT="",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
                           GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off",
                           GOCACHE=str(work/"go-cache"), GOMODCACHE=str(work/"go-modcache"))
        out, err = cap.run([go, "version"], work, gover, evidence/"go-version")
        assert out == b"go version go1.26.3 linux/amd64\n" and not err
        out, err = cap.run([go, "env", "GOROOT"], work, gover, evidence/"go-root")
        assert not err
        root = Path(os.fsdecode(out.strip())).resolve(strict=True)
        assert not root.is_relative_to(work)
        inputs = {n:pin(root/n, check) for n, check in PINS.items()}
        sdk = work/"go-sdk"
        shutil.copytree(root, sdk, symlinks=True)
        go = sdk/"bin/go"
        assert go.resolve(strict=True) == go and os.access(go, os.X_OK)
        gover |= {"GOROOT":str(sdk), "PATH":str(sdk/"bin") + os.pathsep + host["PATH"]}
        for n, check in PINS.items():
            assert pin(sdk/n, check) == inputs[n]
            cap.keep(evidence/("stock-"+Path(n).name+".source"), inputs[n])
        commit, tree = [cap.run([git, "--no-replace-objects", "rev-parse", rev], HERE.parents[1], host,
                     evidence/tag)[0].decode().strip() for rev, tag in (("HEAD", "commit"), ("HEAD^{tree}", "tree"))]
        assert commit == os.environ.get("GITHUB_SHA", commit)
        with compiler.open("rb") as handle:
            compiler_sha = hashlib.file_digest(handle, "sha256").hexdigest()
        json_receipt(cap, evidence/"provenance.json", {"commit":commit, "tree":tree,
                     "compiler_sha256":compiler_sha, "go_revision":BASE["GO_REVISION"],
                     "pinned_go_sources":PINS, "profile":PROFILE, "scope":"one untouched stock example and two separate authored controls"})
        pending = {}
        for label, raw in (("stock", inputs["src/strings/example_test.go"]), ("authored", CONTROL),
                           ("authored-byte-to-byte", BYTE_TO_BYTE_CONTROL)):
            proof = evidence/label
            proof.mkdir(mode=0o700)
            name, golden = ROOT[label], EXPECT[label]
            original_golden(raw, name, golden)
            cap.keep(proof/"example_test.go.source", raw)
            cap.keep(proof/"expected.stdout", golden)
            source, emitted, baseline = (work/(label+"-"+name) for name in ("source","emitted","go"))
            source.mkdir(mode=0o700)
            module = "example.invalid/stock-byte-replacer-" + label
            (source/"go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source/"stock.go").write_bytes(STUB)
            (source/"example_test.go").write_bytes(raw)
            cwd, target = (work, "strings") if label == "stock" else (source, ".")
            cap.run([go, "test", "-c", "-p=1", "-pgo=off", "-gcflags=all=-d=variablemakethreshold=0",
                     "-o", baseline, target], cwd, gover, proof/"go-build")
            stdout, stderr = cap.run([baseline, "-test.run", "^"+name+"$", "-test.v", "-test.count=1"],
                                      work, direct, proof/"go-original")
            assert not stderr and re.findall(rb"(?m)^=== RUN   (\w+)$", stdout) == [name.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ", stdout) == [name.encode()]
            baseline.unlink()
            cap.run([compiler, "translate", "--source", source, "--package", ".", "--tests", "examples", "--example-root", name,
                     "--append-profile", PROFILE, "--rust-layout", "legacy", "--postprocess", "none", "--out", emitted],
                     work, gover, proof/"translate")
            frozen = snapshot(emitted)
            chain, aliases, root_test = selected_project(frozen, module, raw, name, golden, COUNTS[label],
                                                         byte_to_byte=label == "authored-byte-to-byte")
            archive = proof/"generated"
            restore(archive, frozen)
            assert snapshot(archive) == frozen and (source/"example_test.go").read_bytes() == raw
            json_receipt(cap, proof/"generated.json", {"/".join(k):sha(v) for k,v in frozen.items()})
            for path in (source, emitted):
                shutil.rmtree(path)
                assert not path.exists()
            assert not baseline.exists()
            pending[label] = frozen, chain, aliases, root_test, archive, proof
        for n, check in PINS.items():
            assert pin(sdk/n, check) == inputs[n]
        for path in (sdk, work/"go-cache", work/"go-modcache"):
            if path.exists():
                shutil.rmtree(path)
            assert not path.exists()
        rustup = Path(os.environ.get("RUSTUP_HOME", str(Path(os.environ["HOME"])/".rustup")))
        assert rustup.is_absolute()
        sysroot = (rustup/"toolchains/1.93.1-x86_64-unknown-linux-gnu").resolve(strict=True)
        sysbin = (sysroot/"bin").resolve(strict=True)
        tools = work/"tools"
        for n in ("rustc", "cargo", "rustdoc"):
            actual = (sysbin/n).resolve(strict=True)
            assert actual == sysbin/n and actual.is_file() and os.access(actual, os.X_OK)
            (tools/n).symlink_to(actual)
        for n in ("cc", "gcc", "ar", "as", "ld"):
            actual = shutil.which(n,path=host["PATH"])
            assert actual
            (tools/n).symlink_to(Path(actual).resolve(strict=True))
        rust = clean | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        out, err = cap.run([tools/"rustc", "--print", "sysroot"], work, rust, evidence/"rust-sysroot")
        assert not err and Path(os.fsdecode(out.strip())).resolve(strict=True) == sysroot
        for n in ("cargo", "rustc"):
            out, err = cap.run([tools/n, "--version"], work, rust, evidence/(n+"-version"))
            assert not err and out.startswith((n+" 1.93.1 ").encode())
        for label, (frozen, chain, aliases, root_test, archive, proof) in pending.items():
            for mode in ("debug","release"):
                target, crate, cargo = (work/(label+"-"+mode+"-"+n) for n in ("target","crate","cargo"))
                cargo.mkdir(mode=0o700)
                restore(crate, frozen)
                assert snapshot(archive) == snapshot(crate) == frozen
                d = proof/mode
                d.mkdir(mode=0o700)
                flags = ["--release"] if mode == "release" else []
                out, _ = cap.run([tools/"cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                                 "--message-format=json", *flags], crate,
                                 rust|dict(CARGO_HOME=str(cargo), CARGO_TARGET_DIR=str(target)), d/"build")
                binary, dep, linked = linked_test(out, target, mode, crate, frozen, chain, aliases)
                cap.keep(d/"rustc-dep-info.txt", dep)
                out, err = cap.run([binary, "--list", "--format", "terse"], work, direct, d/"list")
                assert not err and out == (root_test+": test\n").encode()
                out, err = cap.run([binary, "--exact", root_test, "--test-threads", "1", "--nocapture"],
                                   work, direct, d/"rust-original")
                assert not err and b"1 passed; 0 failed" in out
                assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [root_test.encode()]
                assert snapshot(archive) == snapshot(crate) == frozen
                json_receipt(cap, d/"receipt.json", {"root":root_test, "mode":mode, "status":0, "go_free":True,
                             "private_go_tree_retired":True, "linked":linked, "dep_info_sha256":sha(dep)})
        json_receipt(cap, evidence/"result.json", {"original_example":ROOT["stock"], "original_rows":COUNTS["stock"],
                     "authored_control":ROOT["authored"], "authored_rows":COUNTS["authored"],
                     "authored_byte_to_byte_control":ROOT["authored-byte-to-byte"],
                     "authored_byte_to_byte_rows":COUNTS["authored-byte-to-byte"],
                     "native_go_and_go_free_rust_debug_release":True, "complete_stock_package_credit":False,
                     "fixed_testdir_credit":0, "whole_gojq_credit":False})


if __name__ == "__main__":
    main()
