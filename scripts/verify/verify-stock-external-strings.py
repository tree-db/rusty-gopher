#!/usr/bin/env python3
"""Replay one unchanged bounded stock strings test in Go and Go-free Rust."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import signal
import tempfile
import time

if not __debug__:
    raise SystemExit("external stock strings proof requires assertions")

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-native-exp-examples.py"))
PriorCapture, pin = BASE["Capture"], BASE["pin"]
snapshot, restore, linked_test = BASE["snapshot"], BASE["restore"], BASE["linked_test"]
PROFILE = BASE["PROFILE"]
STOCK = {
    "builder_test.go": "b325ecb13a03f946eee2c2e46990758bc3697f7a2a1310e00971ffbefb0ebdd2",
    "clone_test.go": "974930c61c00da0896a3fe4b563e09150f5c22ddd70d76abb0d39e19a1e71298",
    "compare_test.go": "8a5cc3d3a670760bda2b47e821aab253c72da8462478c7371f56c85452c4c78d",
    "example_test.go": "75d45bef64d130ec3a784997b8cfbb641a6e59724a62ab5a1cde98ee578419d5",
    "export_test.go": "d3474203bb67151bdb8de2295ea4a62be740060230cff9461719911d7e904ecd",
    "iter_test.go": "6f9ea520a69cd1f0dba8f740a3f2261066911f2347b0cdc2e9cb903e24716f09",
    "reader_test.go": "3f98462cae0c77b47d3d1fe0a17a5437ad05246e41f904af935adc5f9ca0a070",
    "replace_test.go": "704176ae713bedeffd0ee6082baf75066a4170b32a6f96694b48a2ec8fdb6e35",
    "search_test.go": "7107333dfa89c3be8ab7ad2f76d6542aecff25b745e326a7a44c82f7cea0b9c8",
    "strings_test.go": "809f0f0981453e4c10a187a8147ced2182aab375e60cb39a03379f3d9657c6af",
}
PROVIDERS = {
    "bytes/buffer.go": "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
    "fmt/format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
    "fmt/print.go": "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
    "internal/asan/doc.go": "dfd59da21a8923944fe984eb6d64ae87ccc9eb3b9bc895240c20ec7db6115e81",
    "internal/asan/noasan.go": "7de9002b9b667f10f43cab22616ad65348a8e35d0a1c29ef871f817c27211143",
    "internal/testenv/exec.go": "2a28104799ef67877aed3e920c7603cc91745e556a11fd023720789e7b55192e",
    "internal/testenv/opt.go": "20bdac693b9960c00e972f1b85b9e770c6158f194d44e396df05b2d62e314268",
    "internal/testenv/testenv.go": "724ba6bc973d0ff254091960d5a741d970b2388b33b03f6617e4a457243ff41a",
    "internal/testenv/testenv_notwin.go": "d01bb51ccc0613200303308fcbc6653b363731b4b17f3517d6e4ed0cace24bdd",
    "internal/testenv/testenv_unix.go": "f96204a1c588770736dbea71cd8b9e62d6c8bf4e997859f732a9ca84d982670d",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
    "math/rand/rand.go": "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39",
    "math/rand/rng.go": "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab",
    "strings/replace.go": "fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
    "testing/testing.go": "bb48f8fd36ad46a7d67dfe720dd367a25cdac91739f568830d1b0863ae0255ce",
}
RUNTIME_HASH = "c34a4cb343019bb8f1129fcedf7bee07f5b2226c5125bd21503ac8b6704bc201"
ROOT = "TestReplacer"
TRIM = "TestTrim"
TRIM_PROVIDERS = {
    "strings/strings.go": "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
    "internal/stringslite/strings.go": "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985",
    "unicode/utf8/utf8.go": "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",
}
TRIM_RUNTIME_HASH = "5b06e7a8024e6460fe0625a7273c4bea64fa6e4dc916f2913a530f433f400bde"
SPLIT = {
    "TestSplit": ("splittests", 20, b"strings_split_n", b"new"),
    "TestSplitAfter": ("splitaftertests", 13, b"strings_split_after_n", b"new_after"),
}
SPLIT_PROVIDERS = {
    "strings/iter.go": "067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
    "slices/iter.go": "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
    "slices/slices.go": "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
    "math/const.go": "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
    "runtime/malloc.go": "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
    "runtime/slice.go": "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
}
SPLIT_RUNTIME_HASH = "7d5c692438860d678203ba1aa44764568efba4812d0c1d5479880087f4890c53"
PACKAGE = "strings_test [strings.test]"


class ScopedCapture(PriorCapture):
    """Inherit only the stable file receipt budget, never legacy child capture."""

    def __init__(self, scratch, sessions):
        super().__init__(scratch)
        self.sessions = sessions

    def run(self, argv, cwd, env, stem):
        assert not stem.suffix and stem.parent.is_dir()
        # Both streams have a strict live-byte cap. Budget for two streams,
        # and retain space for the existing exact per-stage receipt.
        limit = min(256 * 1024, max(0, self.remaining - 2048) // 2)
        status, out, err = self.sessions.command(stem.name, argv, cwd, env, stem.parent,
                                                 limit=limit, timeout=90)
        spent = len(out) + len(err) + (stem.with_suffix(".receipt.json")).stat().st_size
        assert spent <= self.remaining
        self.remaining -= spent
        self.keep(stem.with_suffix(".exit-status"), (str(status) + "\n").encode())
        if status:
            raise SystemExit(status if status > 0 else 128 - status)
        return out, err



def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def record(cap, path, data):
    cap.keep(path, (json.dumps(data, indent=2, sort_keys=True) + "\n").encode())


def check_generated(project, originals):
    manifest = json.loads(project[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    assert manifest["test_only_packages"] == [PACKAGE]
    external = {n:r for n,r in originals.items() if n != "export_test.go"}
    files = {r["go"]:r for r in manifest["files"]}
    assert len(files) == len(manifest["files"]) == 9
    assert set(files) == {"strings/" + n for n in external}
    typed = json.loads(project[("go2rust-stock-external-strings.json",)])
    assert typed["schema"] == "go2rust-stock-external-strings/v1"
    assert tuple((r["go"], r["name"], r["package"], r["kind"]) for r in typed["roots"] if r["selected"]) == (
        ("strings/replace_test.go", ROOT, PACKAGE, "unit"),
    )
    assert typed["checked_external_initializers"] == 53
    assert typed["retained_eager_replacers"] == ["htmlEscaper", "htmlUnescaper", "capitalLetters"]
    assert typed["live_table_rows"] == 75
    assert typed["checked_variadic_copy_sites"] == 2 and typed["original_report_calls"] == 4
    assert typed["ordinary_stock_dependency_sources_sha256"] == "39dd74a51e2c8849478b761adbb6c002881f90fd81c56ab57fd8ce1954c31d85"
    assert project[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                        b'edition = "2021"\npublish = false\n')
    top = project[("src","lib.rs")]
    group = "p_" + sha(PACKAGE.encode())[:16]
    glue = Path("src", "groups", group, "mod.rs")
    chain = {Path("src/lib.rs"), glue} | {
        Path(*p) for p in project if len(p)==2 and p[0]=="src" and p[1].endswith(".rs")
    }
    assert {Path("src/go_native_replacer_general.rs"),Path("src/go_io.rs"),
            Path("src/go_slice.rs"),Path("src/go_string.rs")} <= chain
    assert sha(project[("src","go_native_replacer_general.rs")]) == RUNTIME_HASH
    assert b"#[cfg(test)]\nmod go_native_replacer_general;\n" in top
    assert project[("src","go_string.rs")].count(b"pub(crate) fn from_vec(") == 1
    assert top.count(f'#[cfg(test)] #[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
    aliases = {}
    for n, original in external.items():
        rel = "strings/" + n
        target = Path("src", "ported", Path(rel).with_suffix(".rs"))
        assert files[rel] == dict(go=rel, rust=target.as_posix(), package=PACKAGE, role="test", sha256=sha(original))
        leaf = "f_" + sha(rel.encode())[:16]
        directive = f'#[cfg(test)] #[path="../../{target.relative_to("src").as_posix()}"] mod {leaf};\n'
        assert project[glue.parts].count(directive.encode()) == 1
        chain.add(target)
        aliases[glue.parent/"../.."/target.relative_to("src")] = target
        raw = project[target.parts]
        if n != "replace_test.go":
            assert raw == b"// Generated by go2rust. Do not edit.\n"
            continue
        marker = b"#[test]\nfn g_TestReplacer() {\n"
        assert raw.count(marker) == 1 and raw.count(b"#[test]") == 1
        prefix, body = raw.split(marker, 1)
        eager = re.findall(rb"pub\(crate\) static _g_stock_external_replacer_(g_\w+):", prefix)
        assert eager == [b"g_htmlEscaper", b"g_htmlUnescaper", b"g_capitalLetters"]
        [layout] = re.findall(rb"(?m)^struct (_g_test_record_\d+) \{", body)
        assert len(re.findall(rb"\b" + layout + rb"\s*\{", body)) == 76
        physical_ctor = b"crate::go_native_replacer_general::ReplacerHandle::new"
        assert raw.count(physical_ctor) == typed["native_constructors"]
        assert body.count(b".with_values(" + physical_ctor) == 2
        assert body.count(b"crate::go_string::repeat(") == typed["native_repeat_calls"]
        init_refs = [b"::" + name + b".with(|_| ());" for name in eager]
        assert all(body.count(n)==1 for n in init_refs)
        table_range = re.search(rb"(?m)^let _grange = \(?g_testCases\)?\.clone\(\);\n[^\n]+: for _gri in 0\.\._grange\.len\(\) \{\nlet _grvalue = _grange\.get\(_gri as usize\);\n", body)
        assert table_range is not None
        assert [body.index(n) for n in init_refs] == sorted(body.index(n) for n in init_refs)
        assert all(body.index(n) < table_range.start() for n in init_refs)
        loop = body[table_range.end():]
        for op in (b"_g_replacer_owner.replace(_g_replacer_input)",
                   b"crate::go_io::BytesBuffer::new();",
                   b"_g_replacer_owner.write_string(&_g_replacer_input",
                   b"g_buf.string()"):
            assert loop.count(op)==1
        assert loop.count(b".write_all(&_g_error_line)") == typed["original_report_calls"]
        selected = group + "::" + leaf + "::g_" + ROOT
    return chain, aliases, selected


def pinned_trim_rows(source):
    # Only the exact pinned original trim table is in this scope. Parse
    # its four literal byte fields; never use Unicode unescaping on
    # \xNN (which represents one possibly malformed Go string byte).
    assert sha(source) == STOCK["strings_test.go"]
    marker = b"var trimTests = []struct {\n"
    assert source.count(marker) == 1
    decl = source.split(marker, 1)[1].split(b"\n}\n", 1)[0]
    layout, rows = decl.split(b"\n}{\n", 1)
    assert re.fullmatch(rb"\tf[ \t]+string\n\tin, arg, out string", layout)
    literal = rb'("(?:[^"\\\r\n]|\\[^\r\n])*"|' + b"\x60[^\x60\r\n]*\x60)"
    row_pattern = rb"\t\{" + b", ".join([literal] * 4) + rb"\},"

    def value(token):
        if token[0] == 96:
            # A raw Go string in this pinned table contains no CR.
            assert token[-1] == 96 and b"\r" not in token
            return token[1:-1]
        assert token[0] == token[-1] == 34
        raw = token[1:-1]
        out = bytearray()
        i = 0
        while i < len(raw):
            if raw[i] != 92:
                out.append(raw[i])
                i += 1
                continue
            i += 1
            assert i < len(raw)
            escape = raw[i]
            i += 1
            if escape == ord("x"):
                code = raw[i:i+2]
                assert re.fullmatch(rb"[0-9a-fA-F]{2}", code)
                out.append(int(code, 16))
                i += 2
            elif escape == ord("u"):
                code = raw[i:i+4]
                assert re.fullmatch(rb"[0-9a-fA-F]{4}", code)
                scalar = int(code, 16)
                assert not 0xD800 <= scalar <= 0xDFFF
                out.extend(chr(scalar).encode("utf-8"))
                i += 4
            else:
                assert escape in (34, 92)
                out.append(escape)
        return bytes(out)

    selected = []
    for line in rows.splitlines():
        if line == b"\t//empty string tests":
            continue
        row = re.fullmatch(row_pattern, line)
        assert row is not None, "unexpected original trim table literal"
        selected.append(tuple(value(x) for x in row.groups()))
    assert len(selected) == 29
    assert {row[0] for row in selected} == {b"Trim", b"TrimLeft", b"TrimRight", b"TrimPrefix", b"TrimSuffix"}
    return selected


def check_trim_row_values(code, record_type, source):
    # The scoped translation uses --rust-layout legacy. Its canonical
    # Str::new(&[...]) representation is a decimal list of exact bytes
    # (including an empty list and every trailing comma).
    def legacy_str(raw):
        return b"crate::go_string::Str::new(&[" + b"".join(str(b).encode() + b"," for b in raw) + b"])"

    fields = (b"g_f", b"g_in", b"g_arg", b"g_out")
    rows = [
        record_type + b" { " + b", ".join(field + b": " + legacy_str(v) for field, v in zip(fields, row)) + b" }"
        for row in pinned_trim_rows(source)
    ]
    typ = b"crate::go_slice::Slice<" + record_type + b">"
    prefix = b"std::thread_local! { pub(crate) static _g_anon_test_table_g_trimTests: " + typ + b" = "
    [actual] = [line for line in code.splitlines() if line.startswith(prefix)]
    expected = prefix + b"<" + typ + b">::literal(vec![" + b", ".join(rows) + b"]); }"
    # Whole actual physical initializer, in source order. A duplicated
    # or dropped row of the same total length, any changed field or a
    # reordered row cannot satisfy this equality.
    assert actual == expected, "original Trim rows differ from pinned source bytes/order"


def check_trim_generated(project, originals):
    manifest = json.loads(project[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [PACKAGE]
    external = {n:raw for n,raw in originals.items() if n!="export_test.go"}
    files = {r["go"]:r for r in manifest["files"]}
    assert len(files)==len(manifest["files"])==9 and set(files)=={"strings/"+n for n in external}
    typed = json.loads(project[("go2rust-stock-external-strings.json",)])
    assert typed["schema"] == "go2rust-stock-external-strings/v1"
    assert [(r["go"],r["name"],r["package"],r["kind"]) for r in typed["roots"] if r["selected"]] == [
        ("strings/strings_test.go",TRIM,PACKAGE,"unit"),
    ]
    assert typed["checked_external_initializers"] == 53
    assert typed["retained_eager_trim_tables"] == ["trimTests"]
    assert not typed["retained_eager_replacers"]
    assert typed["live_table_rows"] == 29
    assert typed["native_trim_function_items"] == 5 and typed["original_report_calls"] == 2
    assert typed["ordinary_stock_dependency_sources_sha256"] == "39dd74a51e2c8849478b761adbb6c002881f90fd81c56ab57fd8ce1954c31d85"
    assert project[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                        b'edition = "2021"\npublish = false\n')
    top = project[("src","lib.rs")]
    group = "p_" + sha(PACKAGE.encode())[:16]
    glue = Path("src","groups",group,"mod.rs")
    chain = {Path("src/lib.rs"),glue} | {
        Path(*p) for p in project if len(p)==2 and p[0]=="src" and p[1].endswith(".rs")
    }
    assert Path("src/go_native_strings_trim.rs") in chain and Path("src/go_slice.rs") in chain
    assert Path("src/go_native_replacer_general.rs") not in chain
    assert sha(project[("src","go_native_strings_trim.rs")])==TRIM_RUNTIME_HASH
    assert top.count(b"#[cfg(test)]\nmod go_native_strings_trim;\n")==1
    assert b"pub struct Str(Rc<Vec<u8>>, usize, usize);" in project[("src","go_string.rs")]
    assert top.count(f'#[cfg(test)] #[path="groups/{group}/mod.rs"] pub mod {group};'.encode())==1
    aliases = {}
    for n,source in external.items():
        rel = "strings/"+n
        target = Path("src","ported",Path(rel).with_suffix(".rs"))
        assert files[rel] == dict(go=rel,rust=target.as_posix(),package=PACKAGE,role="test",sha256=sha(source))
        leaf = "f_"+sha(rel.encode())[:16]
        directive=f'#[cfg(test)] #[path="../../{target.relative_to("src").as_posix()}"] mod {leaf};\n'
        assert project[glue.parts].count(directive.encode())==1
        chain.add(target)
        aliases[glue.parent/"../.."/target.relative_to("src")] = target
        raw=project[target.parts]
        if n!="strings_test.go":
            assert raw==b"// Generated by go2rust. Do not edit.\n"
            continue
        marker=b"#[test]\nfn g_TestTrim() {\n"
        assert raw.count(marker)==1 and raw.count(b"#[test]")==1
        code,body=raw.split(marker,1)
        table = re.findall(
            rb"pub\(crate\) static _g_anon_test_table_g_trimTests: crate::go_slice::Slice<(crate::go_records::[A-Za-z0-9_]+)> = ",
            code,
        )
        assert len(table)==1 and code.count(table[0]+b" { ")==29
        check_trim_row_values(code,table[0],source)
        assert body.count(b"::g_trimTests.with(|_| ());")==1
        material=body.index(b"::g_trimTests.with(|_| ());")
        [use] = re.findall(rb"(?m)^let _grange = crate::" + group.encode() + rb"::g_trimTests\.with\(\|_g_global\| _g_global\.clone\(\)\);\n[^\n]+: for _gri in 0\.\._grange\.len\(\) \{\nlet _grvalue = _grange\.get\(_gri as usize\);\nlet mut g_tc = _grvalue;\n",body)
        assert material < body.index(use)
        assert body.count(b"Option<fn(crate::go_string::Str, crate::go_string::Str) -> crate::go_string::Str> = None;")==1
        assigned=set(re.findall(rb"Some\(crate::go_native_strings_trim::([a-z_]+)\)",body))
        assert assigned == {b"trim",b"trim_left",b"trim_right",b"trim_prefix",b"trim_suffix"}
        assert body.count(b"Some(crate::go_native_strings_trim::")==5
        # The result, comparison and failure report must be contiguous
        # and refer to the same ranged row; success alone is insufficient.
        call_and_check = (
            b"let mut g_actual: crate::go_string::Str = { let _g_trim_fn = g_f; "
            b"let _g_trim_src = (((g_tc).clone()).g_in).clone(); "
            b"let _g_trim_arg = (((g_tc).clone()).g_arg).clone(); "
            b'_g_trim_fn.expect("Go call to nil trim function")(_g_trim_src, _g_trim_arg) };\n'
            b"{\nif ((g_actual).clone() != (((g_tc).clone()).g_out).clone()) {\n"
        )
        assert body.count(call_and_check)==1
        start = body.index(call_and_check) + len(call_and_check)
        diagnostic, tail = body[start:].split(b"\n", 1)
        assert diagnostic.startswith(b"{ let mut _g_error_line = { let _g_format_arg_2 = (g_name).clone(); ")
        assert b"let _g_format_arg_5 = (g_actual).clone(); let _g_format_arg_6 = (((g_tc).clone()).g_out).clone();" in diagnostic
        assert diagnostic.endswith(b"_g_failed = true; _g_error_line.push(10); { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(&_g_error_line); } };")
        assert tail == b'}\n}\n}\n}\n})();\nassert!(!_g_failed, "Go test reported one or more errors");\n}\n'
        assert body.count(b".write_all(&_g_error_line)")==typed["original_report_calls"]
        selected=group+"::"+leaf+"::g_"+TRIM
    return chain,aliases,selected


def check_split_generated(project, originals, root):
    table, rows, native, iter_start = SPLIT[root]
    manifest = json.loads(project[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [PACKAGE]
    external = {n:raw for n,raw in originals.items() if n != "export_test.go"}
    files = {r["go"]:r for r in manifest["files"]}
    assert len(files) == len(manifest["files"]) == 9 and set(files) == {"strings/" + n for n in external}
    typed = json.loads(project[("go2rust-stock-external-strings.json",)])
    assert typed["schema"] == "go2rust-stock-external-strings/v1"
    assert [(r["go"], r["name"], r["package"], r["kind"]) for r in typed["roots"] if r["selected"]] == [
        ("strings/strings_test.go", root, PACKAGE, "unit"),
    ]
    assert typed["checked_external_initializers"] == 53
    assert typed["live_table_rows"] == rows and typed["original_report_calls"] == 4
    assert typed["native_split_calls"] == 7
    assert not typed["retained_eager_replacers"]
    elected = typed["retained_eager_split_inputs"]
    assert elected[-1] == table and set(elected[:-1]) == {"abcd", "faces", "commas", "dots"} and len(elected) == 5
    assert typed["ordinary_stock_dependency_sources_sha256"] == "39dd74a51e2c8849478b761adbb6c002881f90fd81c56ab57fd8ce1954c31d85"
    assert project[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                        b'edition = "2021"\npublish = false\n')
    top = project[("src", "lib.rs")]
    group = "p_" + sha(PACKAGE.encode())[:16]
    glue = Path("src", "groups", group, "mod.rs")
    chain = {Path("src/lib.rs"), glue} | {
        Path(*p) for p in project if len(p) == 2 and p[0] == "src" and p[1].endswith(".rs")
    }
    assert {Path("src/" + f + ".rs") for f in ("go_std", "go_split_seq", "go_slice", "go_string")} <= chain
    assert not ({"go_native_strings_trim.rs", "go_native_replacer_general.rs"} &
                {entry.name for entry in chain})
    stock = HERE.parents[1] / "internal/compiler/runtime/go_native_strings_split_n.rs"
    module = pin(stock, SPLIT_RUNTIME_HASH)
    std = project[("src", "go_std.rs")]
    assert std.count(module) == 1
    assert b"pub struct Str(Rc<Vec<u8>>, usize, usize);" in project[("src", "go_string.rs")]
    assert top.count(f'#[cfg(test)] #[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
    aliases = {}
    for n, source in external.items():
        rel = "strings/" + n
        target = Path("src", "ported", Path(rel).with_suffix(".rs"))
        assert files[rel] == dict(go=rel,rust=target.as_posix(),package=PACKAGE,role="test",sha256=sha(source))
        leaf = "f_" + sha(rel.encode())[:16]
        directive = f'#[cfg(test)] #[path="../../{target.relative_to("src").as_posix()}"] mod {leaf};\n'
        assert project[glue.parts].count(directive.encode()) == 1
        chain.add(target)
        aliases[glue.parent / "../.." / target.relative_to("src")] = target
        raw = project[target.parts]
        if n != "strings_test.go":
            assert raw == b"// Generated by go2rust. Do not edit.\n"
            continue
        marker = b"#[test]\nfn g_" + root.encode() + b"() {\n"
        assert raw.count(marker) == 1 and raw.count(b"#[test]") == 1
        code, body = raw.split(marker, 1)
        table_name = b"g_" + table.encode()
        initializer = b"pub(crate) static _g_stock_external_split_" + table_name + b": "
        [line] = [l for l in code.splitlines() if initializer in l]
        [ty] = re.findall(rb"Slice<([A-Za-z0-9_:]*g_SplitTest)> = ", line)
        assert line.count(ty + b" { ") == rows
        if root == "TestSplit":
            assert line.count(b"2305843009213693951i64") == 1
        touched = [body.index(b"::g_" + n.encode() + b".with(|_| ());") for n in elected]
        assert touched == sorted(set(touched)) and touched[-1] < body.index(b"let _grange = ")
        capture = re.escape(table_name)
        assert re.search(rb"(?m)^let _grange = [^\n]*::" + capture +
                         rb"\.with\([^\n]+\);\n[^\n]+: for _gri in 0\.\._grange\.len\(\) \{\n"
                         rb"let _grvalue = _grange\.get\(_gri as usize\);\n", body)
        assert body.count(b"crate::go_std::" + native + b"(") == 2
        assert body.count(b"_g_nsp_n = -1i64;") == 1
        assert body.count(b"crate::go_split_seq::SplitSeq::" + iter_start + b"(") == 1
        assert body.count(b"_g_nsp_dst.append_values(vec![_g_nsp_part], 16, true)") == 1
        assert body.count(b"crate::go_std::strings_join(") == 1
        assert body.count(b"_g_nsp_a.with_values(|a| _g_nsp_b.with_values(|b| a == b))") == 3
        assert body.count(b".write_all(&_g_error_line)") == 4
        selected = group + "::" + leaf + "::g_" + root
    return chain, aliases, selected


def qualify(args, sessions):
    root = args.root
    provider_pins = PROVIDERS | TRIM_PROVIDERS if root == TRIM or root in SPLIT else PROVIDERS
    if root in SPLIT:
        provider_pins = provider_pins | SPLIT_PROVIDERS
    evidence = args.evidence.absolute()
    compiler = args.binary.resolve(strict=True)
    assert compiler.is_file() and re.fullmatch(r"[0-9a-f]{64}", args.compiler_sha)
    with compiler.open("rb") as saved:
        assert args.compiler_sha == hashlib.file_digest(saved,"sha256").hexdigest()
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-strings-external-") as tmp:
        work = Path(tmp).resolve()
        cap = ScopedCapture(work, sessions)
        for name in ("home","tmp","empty","tools"):
            (work/name).mkdir(mode=0o700)
        clean = dict(HOME=str(work/"home"), TMPDIR=str(work/"tmp"), LC_ALL="C")
        host = clean | {"PATH":os.environ["PATH"]}
        go, git = (shutil.which(n, path=host["PATH"]) for n in ("go","git"))
        assert go and git
        isolated = clean | {"PATH":str(work/"empty")}
        go_env = host | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off",
            GOSUMDB="off", GOVCS="*:off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
            GOFLAGS="", GOEXPERIMENT="", GOMAXPROCS="2", GOTELEMETRY="off",
            GOCACHE=str(work/"go-cache"), GOMODCACHE=str(work/"go-modcache"))
        version, err = cap.run([go,"version"],work,go_env,evidence/"go-version")
        assert version == b"go version go1.26.3 linux/amd64\n" and not err
        goroot, err = cap.run([go,"env","GOROOT"],work,go_env,evidence/"go-root")
        assert not err and goroot.endswith(b"\n")
        original = Path(os.fsdecode(goroot[:-1])).resolve(strict=True)
        assert original.is_dir() and not original.is_relative_to(work)
        sources = {n:pin(original/"src"/"strings"/n,d) for n,d in STOCK.items()}
        providers = {n:pin(original/"src"/n,d) for n,d in provider_pins.items()}
        for n, data in sources.items():
            cap.keep(evidence/(n+".source"),data)
        for n, data in providers.items():
            cap.keep(evidence/(n.replace("/","-")+".provider"),data)
        sdk = work/"go-sdk"
        shutil.copytree(original,sdk,symlinks=True)
        go_env |= {"GOROOT":str(sdk), "PATH":str(sdk/"bin")+os.pathsep+host["PATH"]}
        go = sdk/"bin"/"go"
        assert go.resolve(strict=True) == go and os.access(go,os.X_OK)
        def check_sdk():
            for n,h in STOCK.items():
                assert pin(sdk/"src"/"strings"/n,h) == sources[n]
            for n,h in provider_pins.items():
                assert pin(sdk/"src"/n,h) == providers[n]
        check_sdk()
        repo = HERE.parents[1]
        head,tree = [cap.run([git,"--no-replace-objects","rev-parse",r],repo,host,evidence/k)[0].decode().strip()
                     for r,k in (("HEAD","commit"),("HEAD^{tree}","tree"))]
        assert head == os.environ.get("GITHUB_SHA",head)
        assert all(re.fullmatch(r"[0-9a-f]{40}", x) for x in (head,tree))
        record(cap,evidence/"provenance.json",dict(head=head,tree=tree,compiler_sha256=args.compiler_sha,
            original_test_inputs=STOCK, provider_inputs=provider_pins, Go_profile=PROFILE))
        native, emitted = work/"strings-native-test",work/"translated"
        cap.run([go,"test","-p=1","-pgo=off","-gcflags=all=-d=variablemakethreshold=0","-c","-o",native,"strings"],
                work,go_env,evidence/"native-build")
        out,err = cap.run([native,"-test.run","^"+root+"$","-test.v","-test.count=1"],work,isolated,evidence/"go-run")
        assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$",out) == [root.encode()]
        assert re.findall(rb"(?m)^--- PASS: (\w+) ",out) == [root.encode()]
        cap.run([compiler,"translate","--source",sdk/"src","--stock-stdlib","--package","./strings",
                 "--tests","stock-external-unit","--stock-external-root",root,"--append-profile",PROFILE,
                 "--rust-layout","legacy","--postprocess","none","--out",emitted],work,go_env,evidence/"translate")
        frozen = snapshot(emitted)
        checked = evidence/"generated"
        restore(checked,frozen)
        assert snapshot(checked) == frozen
        if root in SPLIT:
            chain, aliases, test = check_split_generated(frozen, sources, root)
        else:
            chain, aliases, test = (check_generated if root == ROOT else check_trim_generated)(frozen,sources)
        check_sdk()
        for name in ("go-sdk","go-cache","go-modcache","translated"):
            path = work/name
            if path.exists():
                shutil.rmtree(path)
            assert not path.exists()
        native.unlink()
        assert not native.exists()
        home = Path(os.environ.get("RUSTUP_HOME",str(Path(os.environ["HOME"])/".rustup")))
        assert home.is_absolute()
        sysroot = (home/"toolchains"/"1.93.1-x86_64-unknown-linux-gnu").resolve(strict=True)
        sysbin = (sysroot/"bin").resolve(strict=True)
        tools = work/"tools"
        for name in ("cargo","rustc","rustdoc"):
            real = (sysbin/name).resolve(strict=True)
            assert real == sysbin/name and real.is_file() and os.access(real,os.X_OK)
            (tools/name).symlink_to(real)
        for name in ("cc","gcc","ar","as","ld"):
            tool = shutil.which(name,path=host["PATH"])
            assert tool
            (tools/name).symlink_to(Path(tool).resolve(strict=True))
        rust = clean | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
        assert not shutil.which("go",path=rust["PATH"]) and not shutil.which("go",path=isolated["PATH"])
        out,err = cap.run([tools/"rustc","--print","sysroot"],work,rust,evidence/"rust-sysroot")
        assert not err and Path(out.decode().strip()).resolve(strict=True) == sysroot
        for n in ("cargo","rustc"):
            out,err = cap.run([tools/n,"--version"],work,rust,evidence/(n+"-version"))
            assert not err and out.startswith((n+" 1.93.1 ").encode())
        for level in ("debug","release"):
            crate,target,cargo_home = (work/(level+"-"+n) for n in ("crate","target","cargo"))
            cargo_home.mkdir(mode=0o700)
            restore(crate,frozen)
            proof = evidence/level
            proof.mkdir(mode=0o700)
            flags = ["--release"] if level == "release" else []
            out,_ = cap.run([tools/"cargo","test","--no-run","--lib","--offline","--locked",
                              "--message-format=json",*flags],crate,rust | {
                                 "CARGO_HOME":str(cargo_home),"CARGO_TARGET_DIR":str(target),
                              },proof/"build")
            binary,deps,linked = linked_test(out,target,level,crate,frozen,chain,aliases)
            cap.keep(proof/"rustc-dep-info.txt",deps)
            out,err = cap.run([binary,"--list","--format","terse"],work,isolated,proof/"list")
            assert not err and out == (test+": test\n").encode()
            out,err = cap.run([binary,"--exact",test,"--test-threads","1","--nocapture"],work,isolated,proof/"run")
            assert not err and b"1 passed; 0 failed" in out
            assert re.findall(rb"(?m)^test (.+) \.\.\. ok$",out)==[test.encode()]
            assert snapshot(crate) == snapshot(checked) == frozen
            record(cap,proof/"receipt.json",dict(exact_root=test,linked=linked,dep_sha256=sha(deps),
                private_GOROOT_and_Go_cache_retired=True, direct_path_has_no_Go=True))
        record(cap,evidence/"result.json",dict(unchanged_original=[root], table_rows=SPLIT[root][1] if root in SPLIT else 75 if root == ROOT else 29,
            native_debug_release_pass=True, original_package_whole=False,
            authored_coverage_credit=0, fixed_go_testdir_credit=0))


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--binary", required=True, type=Path)
    cli.add_argument("--compiler-sha", required=True)
    cli.add_argument("--evidence", required=True, type=Path)
    cli.add_argument("--cleanup-marker", required=True, type=Path)
    cli.add_argument("--root", choices=(ROOT, TRIM, *SPLIT), default=ROOT)
    args = cli.parse_args()
    marker = args.cleanup_marker.absolute()
    assert marker.parent.resolve(strict=True) == marker.parent
    assert marker.parent != args.evidence.absolute() and args.evidence.absolute() not in marker.parents
    assert not marker.exists() and not marker.is_symlink()
    custody = runpy.run_path(str(HERE/"private-replay-sessions.py"))
    sessions = custody["ProcessSessions"]()
    sessions.deadline = min(sessions.deadline, time.monotonic() + (185 if args.root in SPLIT else 330))
    previous = signal.signal(signal.SIGTERM,sessions.request_stop)
    try:
        qualify(args,sessions)
    finally:
        signal.signal(signal.SIGTERM,previous)
        if not sessions.active and not sessions.interrupted:
            custody["put"](marker.parent,marker.name,custody["CHILD_SESSIONS_REAPED"])


if __name__ == "__main__":
    main()
