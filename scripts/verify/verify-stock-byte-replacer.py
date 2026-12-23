#!/usr/bin/env python3
"""Replay separately selected original stock byte Replacer or string replacement roots."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shlex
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
REPLACE = {
    "replace": ("ExampleReplace", b"oinky oinky oink\nmoo moo moo\n", 2),
    "replace-all": ("ExampleReplaceAll", b"moo moo moo\n", 1),
    "map": ("ExampleMap", b"'Gjnf oevyyvt naq gur fyvgul tbcure...\n", 1),
}
ASCII_MAP_CONTROL = """package strings_test

import (
	"fmt"
	"strings"
)

func Example() {
	rot13 := func(r rune) rune {
		switch {
		case 'A' <= r && r <= 'Z':
			return 'A' + (r-'A'+13)%26
		case r >= 'a' && r <= 'z':
			return 'a' + (r-'a'+13)%26
		}
		return r
	}
	fmt.Println(strings.Map(rot13, "\\xffA\\xef\\xbf\\xbd\\xce\\xb1\\xe2\\x82"))
	// Output: �N�α��
}
""".encode("utf-8")
ASCII_MAP_EXPECT = "�N�α��\n".encode("utf-8")
ASCII_MAP_UTF8_PIN = {"src/unicode/utf8/utf8.go": "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"}
REPLACE_SIZE_PINS = {
    "src/strings/builder.go": "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
    "src/internal/stringslite/strings.go": "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985",
}
PRODUCTION = br"""package main

import (
    "fmt"
    "strings"
)

func rewrite(input, old, newText string) string {
    return strings.ReplaceAll(input, old, newText)
}

func rewriteFirst(input, old, newText string, count int) string {
    return strings.Replace(input, old, newText, count)
}

func main() {
    fmt.Println(rewrite("banana", "ana", "X"))
    fmt.Println(rewrite("\xff\xe7\x95\x8c", "", "\x00"))
    fmt.Println(rewrite("x \x00 x", "\x00", "C"))
    fmt.Println(rewrite("aaa", "aa", "aa"))
    fmt.Println(rewrite("", "", "-"))
    fmt.Println(rewrite("unchanged", "xx", "X"))
    fmt.Println(rewrite("aba", "a", "aaa"))
    fmt.Println(rewriteFirst("aaaaa", "aa", "b", 1))
    fmt.Println(rewriteFirst("\xff\xe7\x95\x8c\xfe", "", "/", 3))
    fmt.Println(rewriteFirst("abc", "", "-", 0))
    fmt.Println("[" + rewrite("aaaa", "aa", "") + "]")
}
"""
PRODUCTION_EXPECT = (b"bXna\n\x00\xff\x00" + "界".encode() +
                     b"\x00\nx C x\naaa\n-\nunchanged\naaabaaa\nbaaa\n/\xff/" + "界".encode() +
                     b"/\xfe\nabc\n[]\n")


def snapshot(root, family="byte-replacer"):
    # The common crate snapshot deliberately ignores arbitrary root text.
    # Admit only this exact stable single-link regular provider notice.
    files = base_snapshot(root)
    assert NOTICE not in files
    if family == "replace":
        assert not os.path.lexists(root.joinpath(*NOTICE))
        return files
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


def selected_project(files, module, source, name, expected, sites, family, label):
    manifest = json.loads(files[("go2rust-manifest.json",)])
    external = module + "_test [" + module + ".test]"
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [external]
    by_source = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(by_source) == {"stock.go", "example_test.go"}
    decls, aliases = set(), {}
    required = {Path("src/lib.rs"), Path("src/go_example.rs"), Path("src/go_string.rs")}
    ascii_map = label in ("map", "authored-ascii-map")
    if family == "byte-replacer":
        required.add(Path("src/go_native_string_replacer.rs"))
    elif ascii_map:
        required.add(Path("src/go_native_ascii_rune_map.rs"))
    else:
        required.update((Path("src/go_std.rs"), Path("src/go_slice.rs")))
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
            if family == "byte-replacer":
                assert leaf_data.count(b"crate::go_native_string_replacer::Replacer::from_rules(") == 1
                if label == "authored-byte-to-byte":
                    assert leaf_data.count(
                        b"crate::go_native_string_replacer::Replacer::from_rules(&[(97u8, &[88,]), "
                        b"(97u8, &[89,]), (255u8, &[90,]), (33u8, &[63,])])"
                    ) == 1
                assert leaf_data.count(b'.expect("proved bounded original byte replacement")') == leaf_data.count(b".replace(") == sites
            elif ascii_map:
                assert leaf_data.count(b"crate::go_native_ascii_rune_map::map(") == sites
                assert leaf_data.count(b", g_rot13).expect(") == sites
                [table] = re.findall(rb"let g_rot13: &\[u8; 128\] = &\[([0-9,\s]+)\];", leaf_data)
                physical = bytes(int(i) for i in table.split(b",") if i.strip())
                expected_map = bytes(65 + (i-65+13)%26 if 65 <= i <= 90 else
                                     97 + (i-97+13)%26 if 97 <= i <= 122 else i for i in range(128))
                assert physical == expected_map
            else:
                assert leaf_data.count(b"crate::go_std::strings_replace(") == sites
                if name == "ExampleReplace":
                    assert leaf_data.count(b"let _g_sr_limit = (2i64);") == 1
                    assert leaf_data.count(b"let _g_sr_limit = (-1i64);") == 1
                else:
                    assert leaf_data.count(b"let _g_sr_limit = -1i64;") == 1
            assert leaf_data.count(b"crate::go_example::run(|| {") == 1
            [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", leaf_data)
            assert bytes(int(x) for x in digits.split(b",") if x.strip()) == expected[:-1]
        else:
            assert files[port.parts] == b"// Generated by go2rust. Do not edit.\n"
    roots = json.loads(files[("go2rust-test-selection.json",)])["roots"]
    assert [(r["name"], r["go"], r["kind"]) for r in roots if r["selected"]] == [(name, "example_test.go", "example")]
    assert files[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    top = files[("src", "lib.rs")]
    runtime = ("src", "go_native_string_replacer.rs")
    if family == "byte-replacer":
        stock = HERE.parents[1] / "internal/compiler/runtime"
        assert files[runtime] == pin(stock / "go_native_string_replacer.rs")
        assert files[NOTICE] == pin(stock / "go_native_string_replacer.LICENSE", PINS["LICENSE"])
        assert top.count(b"#[cfg(test)]\nmod go_native_string_replacer;\n") == 1
    else:
        assert runtime not in files and NOTICE not in files
        if ascii_map:
            assert top.count(b"#[cfg(test)]\nmod go_native_ascii_rune_map;\n") == 1
            stock = HERE.parents[1] / "internal/compiler/runtime"
            assert files[("src","go_native_ascii_rune_map.rs")] == pin(stock/"go_native_ascii_rune_map.rs")
            string_source = files[("src", "go_string.rs")]
            assert string_source.count(b"pub(crate) fn from_vec(") == 1
            if label == "map":
                assert b"pub struct Str(Rc<Vec<u8>>);" in string_source
            assert sha(files[("LICENSE-Go",)]) == PINS["LICENSE"]
        else:
            check_scalar_runtime(files, top)
    assert b"pub mod go_string;" in top and b"#[cfg(test)] mod go_example;" in top
    assert decls <= set(top.splitlines())
    return required, aliases, test


def check_scalar_runtime(files, top):
    assert b"pub mod go_std;" in top and b"pub mod go_slice;" in top
    assert files[("LICENSE-Go",)] and sha(files[("LICENSE-Go",)]) == PINS["LICENSE"]
    std = files[("src", "go_std.rs")]
    assert std.count(b"pub fn strings_replace(") == 1
    assert std.count(b"const fn strings_replace_output_len(") == 1
    assert std.count(b"const GO_STRING_REPLACE_MAX: u64 = 1u64 << 48;") == 1
    assert std.count(b"let Some(size) = strings_replace_output_len(") == 1
    assert std.count(b"Vec::with_capacity(usize::try_from(size)") == 1
    assert std.index(b"let Some(size) = strings_replace_output_len(") < std.index(b"Vec::with_capacity(usize::try_from(size)")
    assert b"crate::go_string::raw_rune(&raw[at..])" in std
    pins = (PINS | ASCII_MAP_UTF8_PIN | REPLACE_SIZE_PINS)
    source_names = (
        "strings/strings.go", "strings/builder.go", "internal/stringslite/strings.go",
        "unicode/utf8/utf8.go", "runtime/malloc.go", "runtime/slice.go",
    )
    assert json.loads(files[("go2rust-string-transforms.json",)]) == (
        {"go_profile": "go1.26.3-linux-amd64-v1"} | {n:pins["src/" + n] for n in source_names})


def production_project(files, module):
    manifest = json.loads(files[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    [row] = manifest["files"]
    port = Path("src/ported/main.rs")
    assert row == {"go":"main.go", "rust":port.as_posix(), "package":module,
                   "role":"production", "sha256":sha(PRODUCTION)}
    group = "p_" + sha(module.encode())[:16]
    leaf = "f_" + sha(b"main.go")[:16]
    groupfile = Path("src/groups", group, "mod.rs")
    group_source = files[groupfile.parts]
    assert group_source.count(f'#[path="../../{port.relative_to("src").as_posix()}"] mod {leaf};\n'.encode()) == 1
    assert b"#[cfg(test)]" not in group_source
    top = files[("src", "main.rs")]
    assert f'#[path="groups/{group}/mod.rs"] pub mod {group};'.encode() in top
    assert b"fn main()" in top and b"#[cfg(test)]" not in files[port.parts]
    check_scalar_runtime(files, top)
    raw = files[port.parts]
    assert raw.count(b"crate::go_std::strings_replace(") == 2
    assert raw.count(b"let _g_sr_limit = -1i64;") == 1
    assert files[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    required = {Path("src/main.rs"), Path("src/go_std.rs"), Path("src/go_slice.rs"),
                Path("src/go_string.rs"), groupfile, port}
    aliases = {groupfile.parent / "../.." / port.relative_to("src"): port}
    return required, aliases


def linked_command(log, target, mode, crate, frozen, required, alias):
    events = [json.loads(x) for x in log.splitlines()]
    assert [a["success"] for a in events if a["reason"] == "build-finished"] == [True]
    [a] = [x for x in events if x["reason"] == "compiler-artifact" and x.get("executable")]
    assert (a["manifest_path"], a["target"]["kind"], a["target"]["name"], a["profile"]["test"], a["fresh"]) == (
        str(crate/"Cargo.toml"), ["bin"], "go2rust-output", False, False)
    assert Path(a["target"]["src_path"]) == crate/"src/main.rs"
    dest = target/mode/"go2rust-output"
    assert Path(a["executable"]) == dest and dest.is_file() and dest.resolve(strict=True) == dest
    deps = dest.parent/"deps"
    assert deps.resolve(strict=True) == deps
    names = list(deps.iterdir())
    assert len(names) < 64
    [binary] = [p for p in names if re.fullmatch(r"go2rust_output-[0-9a-f]{16}", p.name)
                and p.is_file() and not p.is_symlink() and p.samefile(dest)]
    dep = binary.with_suffix(".d")
    assert dep.resolve(strict=True) == dep
    raw = pin(dep)
    prefix = str(binary) + ": "
    [rule] = [x[len(prefix):] for x in raw.decode().replace("\\\n"," ").splitlines() if x.startswith(prefix)]
    linked = {}
    for part in shlex.split(rule):
        p = Path(part)
        assert p.suffix == ".rs"
        spell = p.relative_to(crate) if p.is_absolute() else p
        rel = alias.get(spell, spell)
        assert (".." not in spell.parts or spell in alias) and rel.parts in frozen
        source = crate/rel
        assert rel not in linked and source.resolve(strict=True) == source
        assert (crate/spell).resolve(strict=True) == source and pin(source) == frozen[rel.parts]
        linked[rel] = sha(frozen[rel.parts])
    assert required <= set(linked)
    return dest, raw, {p.as_posix():v for p,v in linked.items()}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--binary", type=Path, required=True)
    ap.add_argument("--evidence", type=Path, required=True)
    ap.add_argument("--family", choices=("byte-replacer", "replace"), default="byte-replacer")
    opts = ap.parse_args()
    family = opts.family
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
        pins = PINS | ASCII_MAP_UTF8_PIN | REPLACE_SIZE_PINS if family == "replace" else PINS
        inputs = {n:pin(root/n, check) for n, check in pins.items()}
        sdk = work/"go-sdk"
        shutil.copytree(root, sdk, symlinks=True)
        go = sdk/"bin/go"
        assert go.resolve(strict=True) == go and os.access(go, os.X_OK)
        gover |= {"GOROOT":str(sdk), "PATH":str(sdk/"bin") + os.pathsep + host["PATH"]}
        for n, check in pins.items():
            assert pin(sdk/n, check) == inputs[n]
            stock_name = "stringslite-strings.go" if n == "src/internal/stringslite/strings.go" else Path(n).name
            cap.keep(evidence/("stock-"+stock_name+".source"), inputs[n])
        commit, tree = [cap.run([git, "--no-replace-objects", "rev-parse", rev], HERE.parents[1], host,
                     evidence/tag)[0].decode().strip() for rev, tag in (("HEAD", "commit"), ("HEAD^{tree}", "tree"))]
        assert commit == os.environ.get("GITHUB_SHA", commit)
        with compiler.open("rb") as handle:
            compiler_sha = hashlib.file_digest(handle, "sha256").hexdigest()
        json_receipt(cap, evidence/"provenance.json", {"commit":commit, "tree":tree,
                     "compiler_sha256":compiler_sha, "go_revision":BASE["GO_REVISION"],
                     "pinned_go_sources":pins, "profile":PROFILE, "family":family,
                     "scope":"selected untouched stock examples and a separate authored control"})
        original = inputs["src/strings/example_test.go"]
        if family == "byte-replacer":
            roots = [(label, raw, ROOT[label], EXPECT[label], COUNTS[label], label == "stock")
                     for label, raw in (("stock", original), ("authored", CONTROL),
                                        ("authored-byte-to-byte", BYTE_TO_BYTE_CONTROL))]
        else:
            roots = [(label, original, name, golden, count, True)
                     for label, (name, golden, count) in REPLACE.items()]
            roots.append(("authored-ascii-map", ASCII_MAP_CONTROL, "Example", ASCII_MAP_EXPECT, 1, False))
        pending = {}
        stock_baseline = None
        for label, raw, name, golden, count, stock in roots:
            proof = evidence/label
            proof.mkdir(mode=0o700)
            original_golden(raw, name, golden)
            cap.keep(proof/"example_test.go.source", raw)
            cap.keep(proof/"expected.stdout", golden)
            source, emitted, baseline = (work/(label+"-"+name) for name in ("source","emitted","go"))
            source.mkdir(mode=0o700)
            module = "example.invalid/stock-byte-replacer-" + label
            (source/"go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source/"stock.go").write_bytes(STUB)
            (source/"example_test.go").write_bytes(raw)
            cwd, target = (work, "strings") if stock else (source, ".")
            if stock_baseline is not None and stock:
                baseline = stock_baseline
            else:
                cap.run([go, "test", "-c", "-p=1", "-pgo=off", "-gcflags=all=-d=variablemakethreshold=0",
                         "-o", baseline, target], cwd, gover, proof/"go-build")
                if stock:
                    stock_baseline = baseline
            stdout, stderr = cap.run([baseline, "-test.run", "^"+name+"$", "-test.v", "-test.count=1"],
                                      work, direct, proof/"go-original")
            assert not stderr and re.findall(rb"(?m)^=== RUN   (\w+)$", stdout) == [name.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ", stdout) == [name.encode()]
            if not stock:
                baseline.unlink()
            cap.run([compiler, "translate", "--source", source, "--package", ".", "--tests", "examples", "--example-root", name,
                     "--append-profile", PROFILE, "--rust-layout", "legacy", "--postprocess", "none", "--out", emitted],
                     work, gover, proof/"translate")
            frozen = snapshot(emitted, family)
            chain, aliases, root_test = selected_project(frozen, module, raw, name, golden, count, family, label)
            archive = proof/"generated"
            restore(archive, frozen)
            assert snapshot(archive, family) == frozen and (source/"example_test.go").read_bytes() == raw
            json_receipt(cap, proof/"generated.json", {"/".join(k):sha(v) for k,v in frozen.items()})
            for path in (source, emitted):
                shutil.rmtree(path)
                assert not path.exists()
            if not stock:
                assert not baseline.exists()
            pending[label] = frozen, chain, aliases, root_test, archive, proof
        assert stock_baseline is not None
        stock_baseline.unlink()
        assert not stock_baseline.exists()
        if family == "replace":
            proof = evidence/"authored-production"
            proof.mkdir(mode=0o700)
            source, emitted, baseline = (work/("production-"+n) for n in ("source","emitted","go"))
            source.mkdir(mode=0o700)
            module = "example.invalid/stock-native-replace-production"
            (source/"go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source/"main.go").write_bytes(PRODUCTION)
            cap.keep(proof/"main.go.source", PRODUCTION)
            cap.keep(proof/"expected.stdout", PRODUCTION_EXPECT)
            cap.run([go, "build", "-p=1", "-pgo=off", "-buildvcs=false", "-gcflags=all=-d=variablemakethreshold=0",
                     "-o", baseline, "."], source, gover, proof/"go-build")
            out, err = cap.run([baseline], work, direct, proof/"go-production")
            assert not err and out == PRODUCTION_EXPECT
            baseline.unlink()
            assert not baseline.exists()
            cap.run([compiler, "translate", "--source", source, "--package", ".", "--tests", "omit",
                     "--append-profile", PROFILE, "--rust-layout", "legacy", "--postprocess", "none", "--out", emitted],
                    work, gover, proof/"translate")
            frozen = snapshot(emitted, family)
            chain, aliases = production_project(frozen, module)
            archive = proof/"generated"
            restore(archive, frozen)
            assert snapshot(archive, family) == frozen and (source/"main.go").read_bytes() == PRODUCTION
            json_receipt(cap, proof/"generated.json", {"/".join(k):sha(v) for k,v in frozen.items()})
            for path in (source, emitted):
                shutil.rmtree(path)
                assert not path.exists()
            pending["production"] = frozen, chain, aliases, None, archive, proof
        for n, check in pins.items():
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
                assert snapshot(archive, family) == snapshot(crate, family) == frozen
                d = proof/mode
                d.mkdir(mode=0o700)
                flags = ["--release"] if mode == "release" else []
                command = ["build"] if root_test is None else ["test", "--no-run", "--lib"]
                out, _ = cap.run([tools/"cargo", *command, "--offline", "--locked", "--message-format=json", *flags],
                                 crate, rust|dict(CARGO_HOME=str(cargo), CARGO_TARGET_DIR=str(target)), d/"build")
                link = linked_command if root_test is None else linked_test
                binary, dep, linked = link(out, target, mode, crate, frozen, chain, aliases)
                cap.keep(d/"rustc-dep-info.txt", dep)
                if root_test is None:
                    out, err = cap.run([binary], work, direct, d/"rust-production")
                    assert not err and out == PRODUCTION_EXPECT
                else:
                    out, err = cap.run([binary, "--list", "--format", "terse"], work, direct, d/"list")
                    assert not err and out == (root_test+": test\n").encode()
                    out, err = cap.run([binary, "--exact", root_test, "--test-threads", "1", "--nocapture"],
                                       work, direct, d/"rust-original")
                    assert not err and b"1 passed; 0 failed" in out
                    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [root_test.encode()]
                assert snapshot(archive, family) == snapshot(crate, family) == frozen
                json_receipt(cap, d/"receipt.json", {"root":root_test, "mode":mode, "status":0, "go_free":True,
                             "private_go_tree_retired":True, "linked":linked, "dep_info_sha256":sha(dep)})
        result = {"native_go_and_go_free_rust_debug_release":True, "complete_stock_package_credit":False,
                  "fixed_testdir_credit":0, "whole_gojq_credit":False}
        if family == "byte-replacer":
            result |= {"original_example":ROOT["stock"], "original_rows":COUNTS["stock"],
                       "authored_control":ROOT["authored"], "authored_rows":COUNTS["authored"],
                       "authored_byte_to_byte_control":ROOT["authored-byte-to-byte"],
                       "authored_byte_to_byte_rows":COUNTS["authored-byte-to-byte"]}
        else:
            result |= {"original_examples":[{"name":n, "rows":c} for n, _, c in REPLACE.values()],
                       "authored_production_rows":11, "authored_ascii_map_malformed_rows":1}
        json_receipt(cap, evidence/"result.json", result)


if __name__ == "__main__":
    main()
