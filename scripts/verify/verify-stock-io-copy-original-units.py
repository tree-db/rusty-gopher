#!/usr/bin/env python3
"""Replay a selected set of unchanged stock external io copy units, never a full-suite claim."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil

HERE = Path(__file__).resolve().parent
SHARED = runpy.run_path(str(HERE / "verify-stock-io-original-read-at-least-unit.py"))
KEEP = runpy.run_path(str(HERE / "retain-stock-io-string-reader-seek.py"))
require, run, sha, capture, rust_env = (SHARED[k] for k in ("require", "run", "sha", "capture", "rust_env"))
read_project, archive_project, exact_linked_test, write_json = (
    SHARED[k] for k in ("read_project", "archive_project", "exact_linked_test", "write_json")
)
directory, names, exact_read, need = (KEEP[k] for k in ("directory", "names", "exact_read", "need"))
PINS, FILES, INPUT = (SHARED[k] for k in ("PINS", "FILES", "INPUT"))
EXTERNAL, BSD, HEADER = (SHARED[k] for k in ("EXTERNAL", "BSD", "HEADER"))
BLOB = "38bec8243e7baa5e76a6fb128ba204785b082cab"
CASES = {
    "TestCopy": ("plain", (b"crate::go_io::copy_buffer(",)),
    "TestCopyBuffer": ("plain", (b"crate::go_io::copy_buffer(",)),
    "TestCopyBufferNil": ("plain", (b"crate::go_io::copy_buffer(",)),
    "TestCopyReadFrom": ("reader-from", (b".read_from_private_copy_source(",)),
    "TestCopyWriteTo": ("writer-to", (b".write_to_private_copy_dest(",)),
}
LIMITED_CASES = {
    "TestCopyNegative": ("plain-limited", (b"crate::go_io::copy_from_private_limited_reader(",
                                            b"crate::go_io::copy_n_from_private_limited_reader(")),
    "TestCopyN": ("plain-limited", (b"crate::go_io::copy_n_from_private_limited_reader(",)),
    "TestCopyNReadFrom": ("reader-from-limited", (b".copy_n_from_private_limited_reader(",)),
    "TestCopyNWriteTo": ("plain-limited", (b"crate::go_io::copy_n_from_private_limited_reader(",)),
}
PRIORITY_CASES = {"TestCopyPriority": ("writer-to-priority", (b".g_WriteTo(",))}
VALUE_ERROR_CASES = {"TestCopyReadErrWriteErr": ("value-error-precedence", (b"crate::go_io::copy_buffer(",))}
INVALID_COUNT_CASES = {"TestCopyLargeWriter": ("value-invalid-write-count", (b"crate::go_io::copy_buffer(",) * 2)}
COPY_ERROR_PROVIDER = "errors/errors.go"
COPY_ERROR_SOURCE = "errors.go.source"
COPY_ERROR_GIT = "8b926cfe148c448696750baa12b4ce175d4dc033"
COPY_ERROR_SHA = "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"
SECTION_OUTER_CASES = {"TestSectionReader_Max": ("section-outer", (b"::StockStringSectionOuter::new(",)),
                       "TestCopyWriteTo": CASES["TestCopyWriteTo"]}
SECTION_READ_AT_CASES = {"TestSectionReader_ReadAt": ("section-read-at", (b"::StockStringSectionOuter::new(",))}
SECTION_SEEK_SIZE_CASES = {"TestSectionReader_Seek": ("section-seek", ()),
                           "TestSectionReader_Size": ("section-size", ())}
READ_DATA_ERROR_CASES = {"TestReadAtLeastWithDataAndEOF": ("canonical-eof", ()),
                         "TestReadAtLeastWithDataAndError": ("format-error", ())}
SUITES = {"read-data-error": (READ_DATA_ERROR_CASES, "two original stock ReadAtLeast positive-data EOF and custom error tests only"),
          "section-seek-size": (SECTION_SEEK_SIZE_CASES, "two original stock io.SectionReader Seek and Size tests only"),
          "section-read-at": (SECTION_READ_AT_CASES, "one original stock io.SectionReader.ReadAt table test only"),
          "section-outer": (SECTION_OUTER_CASES, "original stock SectionReader Max and historical direct WriteTo requalification"),
          "copy": (CASES, "five original stock external io Copy tests only"),
          "limited": (LIMITED_CASES, "four original stock external io CopyN and LimitedReader tests only"),
          "priority": (PRIORITY_CASES, "one original stock io.Copy WriterTo priority test only"),
          "value-error": (VALUE_ERROR_CASES, "one original stock io.Copy value Reader and Writer error precedence test only"),
          "invalid-count": (INVALID_COUNT_CASES, "one original stock io.Copy invalid write count and original error precedence test only")}
ALL_COPY_CALLS = re.compile(b"|".join(re.escape(x) for x in sorted({
    token for table in (CASES, LIMITED_CASES, PRIORITY_CASES, VALUE_ERROR_CASES) for _, dispatches in table.values() for token in dispatches
})))
SOURCES = {Path(path).name + ".source": PINS[path] for path in FILES}
SUFFIX = ("stdout", "stderr", "exit-status")
DRIVER = {f"verifier.{suffix}" for suffix in SUFFIX}
NATIVE = {f"go-compile.{suffix}" for suffix in SUFFIX}
CASE_STAGES = {"go-direct", "translate"} | {
    f"{profile}-{stage}" for profile in ("debug", "release") for stage in ("compile", "listing", "direct")
}
CASE_OUTPUT = {f"{label}.{suffix}" for label in CASE_STAGES for suffix in SUFFIX} | {
    "generated.json", "physical.json", "receipt.json", "debug.rustc-dep-info", "release.rustc-dep-info"
}


def pinned_source_files(goroot):
    source = goroot / "src"
    data = {name: (source / name).read_bytes() for name in PINS}
    require({path: sha(raw) for path, raw in data.items()} == PINS, "wrong canonical Go source bytes")
    original = data[INPUT]
    require(len(original) == 19192 and
            hashlib.sha1(f"blob {len(original)}\0".encode() + original).hexdigest() == BLOB,
            "full Go io_test.go has wrong physical identity")
    notice = (goroot / "LICENSE").read_bytes()
    require(sha(notice) == BSD, "Go BSD provider notice differs")
    return source, data, notice


def copy_error_provider(source):
    root = source / "errors"
    require(root.resolve(strict=True) == root, "Go errors directory is not physical")
    with directory(root) as fd:
        return validate_copy_error_source(exact_read(fd, "errors.go"))


def validate_copy_error_source(data):
    require(len(data) == 3091 and sha(data) == COPY_ERROR_SHA and
            hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest() == COPY_ERROR_GIT,
            "wrong physical Go errors.New provider")
    return data


def assert_value_error_chain(code, test_header, runtime, dispatches):
    methods, selected, body = code.partition(test_header)
    require(methods.startswith(HEADER) and bool(selected), "the two original value methods were not retained")
    _, read_found, after_read = methods.partition(b"fn g_Read(")
    read, write_found, write = after_read.partition(b"fn g_Write(")
    require(bool(read_found) and bool(write_found) and
            methods.count(b"fn g_Read(") == methods.count(b"fn g_Write(") == 1 and
            read.count(b".copy_from(") == 1 and read.count(b".g_err") == write.count(b".g_err") == 1 and
            b"return (" in read and b"return (" in write,
            "the selected native closures lost either original Go method body or its stored error")
    require(tuple(ALL_COPY_CALLS.findall(body)) == dispatches and
            body.count(b"crate::go_io::Reader::from_fn(") == body.count(b"crate::go_io::Writer::from_fn(") == 1 and
            body.count(b"::g_Read(_g_reader_value.clone(), p)") ==
            body.count(b"::g_Write(_g_writer_value.clone(), p)") == 1 and
            body.count(b"Some(std::rc::Rc::new(") == 2 and body.count(b"std::rc::Rc::ptr_eq(") == 1 and
            b"if " in body and b" || " in body and body.count(b"_g_error_line.push(67);") == 1 and
            body.count(b"_g_error_line.extend_from_slice(e.bytes())") == 1,
            "the original zero count, same writer error or preserved failing diagnostic was lost")
    _, own, impl = runtime.partition(b"pub fn copy_buffer(")
    require(bool(own), "the checked physical native Copy body is missing")
    edges = [impl.find(k) for k in (b"src.read(buf.clone())", b"if nr > 0 {", b"dst.write(buf.view(",
                                    b"if write_err.is_some() {", b"return (written, write_err);",
                                    b"if read_err.is_some() {")]
    require(edges[0] >= 0 and all(x < y for x, y in zip(edges, edges[1:])),
            "the native dispatcher failed to resolve a positive read before either original error")


def assert_invalid_count_chain(code, test_header, runtime, dispatches):
    methods, selected, body = code.partition(test_header)
    _, write_found, write = methods.partition(b"fn g_Write(")
    require(methods.startswith(HEADER) and bool(selected) and bool(write_found) and
            methods.count(b"fn g_Write(") == 1 and b"return (" in write and
            b".len()" in write and write.count(b".g_err") == 1,
            "the original live count expression and writer error field were not both retained")
    require(tuple(ALL_COPY_CALLS.findall(body)) == dispatches and
            body.count(b"crate::go_io::Writer::from_fn(") ==
            body.count(b"::g_Write(_g_writer_value.clone(), p)") == 2 and
            body.count(b"crate::go_io::BytesBuffer::new()") == body.count(b".write_copy_text(") == 2 and
            body.count(b"crate::go_io::stock_external_copy_invalid_write()") ==
            body.count(b"Some(std::rc::Rc::new(") == 1 and
            body.count(b"std::rc::Rc::ptr_eq(") == body.count(b"_g_error_line.push(67);") == 2,
            "one of the original buffer instances, Writer calls, sentinel comparisons or diagnostics disappeared")
    _, copy, loop = runtime.partition(b"pub fn copy_buffer(")
    proc, getter, sentinel = loop.partition(b"pub(crate) fn stock_external_copy_invalid_write(")
    edges = [proc.find(k) for k in (b"dst.write(buf.view(", b"if nw < 0 || nr < nw {",
                                    b"if write_err.is_none() {", b"write_err = INVALID_WRITE.with(",
                                    b"if write_err.is_some() {", b"return (written, write_err);")]
    require(bool(copy) and bool(getter) and edges[0] >= 0 and all(x < y for x, y in zip(edges, edges[1:])) and
            b"INVALID_WRITE.with(|e| Some(e.clone()))" in sentinel,
            "native Copy lost invalid-count status precedence or singleton identity")


def assert_original_section_seek(code, root, runtime):
    headline = f"#[test]\nfn g_{root}() {{\n".encode()
    require(code.startswith(HEADER + headline) and code.count(b"#[test]") == 1 and
            code.count(b"crate::go_io::new_bytes_reader(") == 1 and
            code.count(b"crate::go_io::new_section_reader(") == 1 and
            code.count(b".seek(") == 1 and code.count(b".seek_stock(") == 2 and
            code.count(b".read(") == 1 and b"crate::go_io::eof()" in code and
            b"100i64" in code and
            len(re.findall(rb"\b(?:for|loop|while)\b", code)) >= 2 and
            b"g_offset" in code and b"g_whence" in code and
            all(f"_g_error_line.push({n});".encode() in code for n in (70, 82, 83)),
            "wrong original bytes/section Seek loop, past-end cursor or real failure diagnostics")
    _, signature, body = runtime.partition(b"fn seek_stock(")
    require(signature and b"offset.wrapping_add(anchor)" in body and
            b"if next < s.base" in body and b"s.pos = next;" in body and
            b"next.wrapping_sub(s.base)" in body,
            "the linked section seek no longer owns the exact Go cursor")


def assert_original_section_size(code, root, frozen, entry_lines):
    headline = f"#[test]\nfn g_{root}() {{\n".encode()
    rows = re.findall(rb"crate::go_records::(Anon_[a-f0-9]{64}) \x7b", code)
    require(code.startswith(HEADER + headline) and code.count(b"#[test]") == 1 and
            len(rows) == 2 and len(set(rows)) == 1 and
            code.count(b"crate::go_io::new_string_reader(") == 1 and
            code.count(b"crate::go_io::new_section_reader(") == 1 and
            code.count(b".size()") == 1 and code.count(b".g_data") >= 2 and
            b".g_want" in code and b"_g_error_line.push(83);" in code and
            entry_lines.count(b"pub mod go_records;") == 1 and
            b"pub struct " + rows[0] + b" {" in frozen[("src", "go_records.rs")],
            "wrong live native Section Size, original row members or retained comparison")
    runtime = frozen[("src", "go_io.rs")]
    require(b"pub fn size(&self) -> i64" in runtime and
            b"self.0.with(|s| s.limit.wrapping_sub(s.base))" in runtime,
            "linked SectionReader Size no longer uses the declared range")


def assert_augmented_read_at_least(code, test_header, runtime, mode, require, header):
    before, marker, rest = code.partition(test_header)
    root, support, helper = rest.partition(b"fn g_testReadAtLeast(")
    require(before.startswith(header) and marker and support and code.count(b"#[test]") == 1 and
            before.count(b"pub struct g_dataAndErrorBuffer {") == 1 and
            before.count(b"fn g_Read(") == 1,
            "missing exact original test root, support or retained Read override")
    method = before.split(b"fn g_Read(", 1)[1]
    require(method.count(b".with(|s| s.g_Buffer.clone()).read(") == 1 and
            method.count(b".with(|s| s.g_Buffer.clone()).len()") == 1 and
            method.count(b".with(|s| s.g_err.clone())") == 1 and
            b"if " in method and method.count(b" && ") >= 2 and b"return (" in method,
            "same embedded Buffer cursor, named result or live positive-read override was dropped")
    require(root.count(b"crate::go_io::BytesBuffer::new()") == 1 and
            root.count(b"g_testReadAtLeast(") == 1 and
            root.count(b"s.g_err = _g_original_status") == 1,
            "original zero root and its one concrete status initializer were not retained")
    if mode == "canonical-eof":
        require(root.count(b"let _g_original_status = crate::go_io::eof();") == 1,
                "the EOF root must keep the exact original sentinel")
    else:
        require(mode == "format-error" and
                root.count(b"let _g_original_status = Some(std::rc::Rc::new(") == 1,
                "the custom root must construct one live distinguishable error")
    require(helper.count(b"crate::go_io::read_at_least(") == 5 and
            helper.count(b"::g_Read(_g_read_owner.clone(), p)") == 5 and
            helper.count(b".as_writer().write(") == 2 and
            helper.count(b"let g_ok = true;") == 1 and
            helper.count(b"let g_rb = g_rb.clone();") == 1 and
            helper.count(b".with(|s| s.g_err.clone())") == 2 and
            b"crate::go_io::unexpected_eof()" in helper and b"crate::go_io::short_buffer()" in helper and
            b"std::rc::Rc::ptr_eq(" in helper,
            "the original true type test, live non-EOF branch or exact native visits disappeared")
    _, own, native = runtime.partition(b"fn read_until_minimum(")
    _, ordinary, impl = native.partition(b"while n < min && err.is_none()")
    ordinary_steps = [impl.find(k) for k in (b"r.read(window)", b"err = failure", b"if n >= min",
                                             b"err = None", b"else if n > 0 && is_eof(&err)",
                                             b"err = unexpected_eof()", b"(n, err)")]
    require(own and ordinary and ordinary_steps[0] >= 0 and all(x < y for x, y in zip(ordinary_steps, ordinary_steps[1:])),
            "wrong linked ordinary ReadAtLeast accumulation/error precedence")


def active_chain(frozen, root, cases=CASES):
    mode, dispatches = cases[root]
    read_data_error = cases is READ_DATA_ERROR_CASES
    section_outer = mode in {"section-outer", "section-read-at"}
    section_read_at = mode == "section-read-at"
    section_seek = mode == "section-seek"
    section_size = mode == "section-size"
    cargo = b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n'
    if mode in {"reader-from", "writer-to"}:
        cargo += b"\n[features]\nstock-copy-fast-path-witness = []\n"
    require(("src", "main.rs") not in frozen and frozen[("Cargo.toml",)] == cargo,
            "expected one genuine generated Rust library crate")
    plan = json.loads(frozen[("go2rust-stock-external-unit.json",)])
    roots = plan["roots"]
    if read_data_error:
        selected_adapter = (plan.get("native_read_data_error_endpoint") == mode and
                            "native_copy_dispatch" not in plan and "native_section_outer" not in plan)
    elif section_size:
        selected_adapter = (plan.get("native_section_size_table_rows") == 2 and
                            "native_copy_dispatch" not in plan and "native_section_outer" not in plan)
    elif section_seek:
        selected_adapter = (plan.get("native_section_seek_sites") == 2 and
                            "native_copy_dispatch" not in plan and "native_section_outer" not in plan)
    else:
        selected_adapter = (plan.get("native_section_outer") is True and "native_copy_dispatch" not in plan
                            if section_outer else plan["native_copy_dispatch"] == mode)
    require(len(roots) == 74 and
            {k: sum(x["kind"] == k for x in roots) for k in ("unit", "example", "benchmark")}
            == {"unit": 54, "example": 18, "benchmark": 2} and
            [(x["kind"], x["name"], x["go"], x["package"]) for x in roots if x["selected"]]
            == [("unit", root, INPUT, EXTERNAL)] and
            plan["schema"] == "go2rust-stock-external-unit/v1" and selected_adapter and
            plan["native_read_sites"] == (5 if read_data_error else 1 if section_read_at or section_seek else 2 if section_outer else 0) and
            (not section_read_at or plan.get("native_section_read_at_table_rows") == 12) and
            plan["native_write_sites"] == (2 if read_data_error else 0) and plan["nonmatching_assertion_line"] == 0 and
            sorted(plan["omitted_private_inert_initializers"]) == ["pipeTests", "rSink", "wSink"] and
            re.fullmatch(r"[a-f0-9]{64}", plan["ordinary_stock_dependency_sources_sha256"]),
            f"{root}: concrete native dispatch selection or full original census differs")
    expected_values = {"value-error-precedence": 2, "value-invalid-write-count": 1}.get(mode, 0)
    require(plan.get("native_copy_value_endpoints", 0) == expected_values,
            "wrong original value receiver ownership census")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    mapped = {m["go"]: m for m in manifest["files"]}
    require(len(manifest["files"]) == len(FILES) and set(mapped) == FILES and
            manifest.get("test_only_packages") == [EXTERNAL], "wrong original external package")
    suffix = "p_" + sha(EXTERNAL.encode())[:16]
    group, entry = Path("src/groups", suffix, "mod.rs"), Path("src/lib.rs")
    start = f'#[cfg(test)] #[path="groups/{suffix}/mod.rs"] pub mod {suffix};'.encode()
    entry_lines = frozen[entry.parts].splitlines()
    require(entry_lines.count(start) == 1 and entry_lines.count(b"pub mod go_io;") == 1 and
            len([line for line in entry_lines if b'#[path="groups/' in line]) == 1, "wrong linked source group")
    chain, aliases = [entry, group], {}
    group_lines = frozen[group.parts].splitlines()
    for name in sorted(FILES):
        r = mapped[name]
        leaf = Path("src/ported", name.removesuffix(".go") + ".rs")
        ident = "f_" + sha(name.encode())[:16]
        rel = leaf.relative_to("src").as_posix()
        module = f'#[cfg(test)] #[path="../../{rel}"] mod {ident};'.encode()
        require(r["package"] == EXTERNAL and r["role"] == "test" and r["rust"] == leaf.as_posix() and
                r["sha256"] == PINS[name] and leaf.parts in frozen and group_lines.count(module) == 1,
                f"wrong actual generated original counterpart: {name}")
        aliases[f"{group.parent.as_posix()}/../../{rel}"] = leaf.parts
        chain.append(leaf)
        code = frozen[leaf.parts]
        if name != INPUT:
            require(code == HEADER, "unselected original counterpart is not inert")
            continue
        qualified = f"{suffix}::{ident}::g_{root}"
        if section_size:
            assert_original_section_size(code, root, frozen, entry_lines)
            continue
        if section_seek:
            assert_original_section_seek(code, root, frozen[("src", "go_io.rs")])
            continue
        if section_outer:
            require(code.startswith(HEADER + f"#[test]\nfn g_{root}() {{\n".encode()) and
                    code.count(b"#[test]") == 1 and all(code.count(marker) == 1 for marker in dispatches) and
                    code.count(b".outer()") == 1 and
                    code.count(b".same_stock_section_reader(") == 1 and
                    code.count(b".append_stock_section_test_value(") == 2 and
                    b"_g_error_line.push(79);" in code,
                    "the original live ReaderAt identity, requested constructor data or diagnostic vanished")
            if section_read_at:
                rows = re.findall(rb"crate::go_records::(Anon_[a-f0-9]{64}) \x7b", code)
                require(code.count(b".read_at(") == 1 and code.count(b"if ") >= 2 and
                        code.count(b"for _gri in 0.._grange.len()") == 1 and
                        code.count(b"_grange.get(_gri as usize)") == 1 and
                        code.count(b"::literal(vec![") == 1 and len(rows) == 12 and len(set(rows)) == 1 and
                        b"_g_error_line.push(82);" in code and
                        entry_lines.count(b"pub mod go_records;") == 1 and
                        b"pub struct " + rows[0] + b" {" in frozen[("src", "go_records.rs")],
                        "the original 12 live ReadAt table rows, range or retained failure branch vanished")
            else:
                require(code.count(b".read(") == 2 and b"9223372036854775807" in code and
                        code.count(b"if ") >= 3 and code.count(b"_g_error_line.push(82);") >= 2,
                        "the original MaxInt64 window, two reads or diagnostics vanished")
            continue
        test_header = f"#[test]\nfn g_{root}() {{\n".encode()
        if read_data_error:
            assert_augmented_read_at_least(code, test_header, frozen[("src", "go_io.rs")], mode, require, HEADER)
            continue
        if mode == "value-error-precedence":
            require(code.count(b"#[test]") == 1, "alternative original Copy test was emitted")
            assert_value_error_chain(code, test_header, frozen[("src", "go_io.rs")], dispatches)
            continue
        if mode == "value-invalid-write-count":
            require(code.count(b"#[test]") == 1, "alternative original Copy test was emitted")
            assert_invalid_count_chain(code, test_header, frozen[("src", "go_io.rs")], dispatches)
            continue
        if mode == "writer-to-priority":
            methods, delimiter, body = code.partition(test_header)
            write = methods.find(b".write_to_private_copy_dest(w)")
            observed = methods.find(b".set(true);")
            require(methods.startswith(HEADER) and bool(delimiter) and
                    methods.count(b".set(true);") == methods.count(b".write_to_private_copy_dest(w)") == 1 and
                    0 <= observed < write and body.count(b".get()") == 1 and
                    body.count(b"_g_error_line.push(87);") == 1 and body.count(b"if ") >= 2,
                    "the original promoted source method, live dispatch flag or its failure branch disappeared")
        else:
            require(code.startswith(HEADER + test_header), f"{root}: selected original root moved")
            body = code
        require(code.count(b"#[test]") == 1 and tuple(ALL_COPY_CALLS.findall(body)) == dispatches and
                body.count(b".write_copy_text(") == 1 and body.count(b".string()") == len(dispatches) and
                body.count(b"if ") >= len(dispatches) and body.count(b"_g_error_line.push(67);") == len(dispatches),
                f"{root}: original root, failing assertion or selected physical dispatcher disappeared")
    if read_data_error:
        expected_group = []
        for name in sorted(FILES):
            nick = "f_" + sha(name.encode())[:16]
            rel = "ported/" + name.removesuffix(".go") + ".rs"
            expected_group.append(f'#[cfg(test)] #[path="../../{rel}"] mod {nick};'.encode())
            if name == INPUT:
                expected_group.extend((f"#[cfg(test)] pub use {nick}::{{g_dataAndErrorBuffer}};".encode(),
                                       f"#[cfg(test)] pub(crate) use {nick}::{{g_testReadAtLeast}};".encode()))
        require(group_lines == expected_group, "unexpected original data/error module alias or work entry")
    elif mode in {"value-error-precedence", "value-invalid-write-count"}:
        exports = "g_zeroErrReader,g_errWriter" if mode == "value-error-precedence" else "g_largeWriter"
        expected_group = []
        for name in sorted(FILES):
            nick = "f_" + sha(name.encode())[:16]
            rel = "ported/" + name.removesuffix(".go") + ".rs"
            expected_group.append(f'#[cfg(test)] #[path="../../{rel}"] mod {nick};'.encode())
            if name == INPUT:
                expected_group.append(f"#[cfg(test)] pub use {nick}::{{{exports}}};".encode())
        require(group_lines == expected_group, "wrong original Read/Write type re-export or executable group")
    else:
        require(all(line.startswith((b'#[cfg(test)] #[path=', b'#[cfg(test)] pub(crate) use ')) for line in group_lines),
                "alternative executable group declaration")
    chain.extend(Path(n) for n in ("src/go_io.rs", "src/go_slice.rs", "src/go_string.rs"))
    if section_read_at or section_size:
        chain.append(Path("src/go_records.rs"))
    return tuple(chain), qualified, aliases


def snapshot_rows(frozen):
    return [{"path": "/".join(name), "bytes": len(data), "sha256": sha(data)}
            for name, data in sorted(frozen.items())]


def assert_native(data, root, stderr):
    target = root.encode()
    require(re.findall(rb"(?m)^=== RUN   (\S+)$", data) == [target] and
            re.findall(rb"(?m)^--- PASS: (\S+) \(", data) == [target] and stderr == b"",
            f"the sole unchanged native Go test {root} did not pass")


def assert_rust(report, listing, stderr, qualified):
    require(listing.splitlines() == [f"{qualified}: test".encode()] and
            f"test {qualified} ... ok\n".encode() in report and b"1 passed; 0 failed" in report and stderr == b"",
            "the sole linked Go-free Rust test did not pass")


def replay_one(root, source, cli, work, proof, go, rust, runner, compiler, cases):
    local = work / root
    local.mkdir()
    out = local / "emitted"
    cap_root = proof / root
    capture([cli, "translate", "--source", source, "--package", "./io", "--stock-stdlib",
             "--tests", "stock-external-unit", "--stock-external-root", root, "--rust-layout", "legacy",
             "--postprocess", "none", "--out", out], work, go, cap_root, "translate")
    frozen = read_project(out)
    snapshot = cap_root / "generated"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, "frozen generated source differs")
    write_json(cap_root / "generated.json", snapshot_rows(frozen))
    chain, qualified, aliases = active_chain(frozen, root, cases)
    write_json(cap_root / "physical.json", {"root": qualified, "source": INPUT,
               "chain": {p.as_posix(): sha(frozen[p.parts]) for p in chain}})
    shutil.rmtree(out)
    statuses = {}
    for profile in ("debug", "release"):
        crate, target = local / f"{profile}-crate", local / f"{profile}-target"
        require(not target.exists() and not target.is_symlink(), "nonfresh Rust target")
        archive_project(crate, frozen)
        require(read_project(crate) == frozen and read_project(snapshot) == frozen,
                "generated source changed before native Rust build")
        env = rust | {"CARGO_TARGET_DIR": str(target)}
        flags = ["--release"] if profile == "release" else []
        try:
            log = capture([work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                           "--message-format=json", *flags], crate, env, cap_root, f"{profile}-compile")
            binary, dep = exact_linked_test(log, target, profile, crate, frozen, chain, aliases)
            (cap_root / f"{profile}.rustc-dep-info").write_bytes(dep)
            listing = capture([binary, "--list", "--format", "terse"], work / "run", runner,
                              cap_root, f"{profile}-listing", direct=True)
            result = capture([binary, "--exact", qualified, "--test-threads", "1", "--nocapture"],
                             work / "run", runner, cap_root, f"{profile}-direct", direct=True)
            assert_rust(result, listing, (cap_root / f"{profile}-direct.stderr").read_bytes(), qualified)
            statuses[profile] = {"root": qualified, "status": 0, "stderr_bytes": 0, "dep_info_sha256": sha(dep)}
        finally:
            require(read_project(crate) == frozen and read_project(snapshot) == frozen,
                    "linked generated source changed")
    write_json(cap_root / "receipt.json", {"compiler_sha256": compiler, "original_root": root,
               "dispatch": cases[root][0], "source_git_blob": BLOB, "rust": statuses})


def needs_writer_error_source(cases):
    return cases is VALUE_ERROR_CASES or cases is INVALID_COUNT_CASES


def replay(cli, work, proof, cases, scope):
    require(cli == cli.resolve(strict=True) and cli.is_file() and not cli.is_symlink(),
            "the translator is not the exact physical selected binary")
    require(work.parent == proof.parent and work != proof, "scratch/evidence roots must be separate siblings")
    work.mkdir()
    proof.mkdir()
    for n in ("tools", "empty-path", "tmp", "run", "cargo-home", "go-cache", "go-mod"):
        (work / n).mkdir()
    go = {"PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
          "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "2",
          "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
          "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
          "GOTMPDIR": str(work / "tmp"), "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod")}
    provider = go | {"HOME": os.environ.get("HOME", str(work / "run")), "RUSTUP_TOOLCHAIN": "1.93.1"}
    if actual_home := os.environ.get("RUSTUP_HOME"):
        provider["RUSTUP_HOME"] = actual_home
    versions = {"go": run(["go", "version"], work, go).stdout.decode().strip(),
                "rustc": run(["rustc", "--version"], work, provider).stdout.decode().strip()}
    require(versions["go"] == "go version go1.26.3 linux/amd64" and versions["rustc"].startswith("rustc 1.93.1 "),
            "wrong Go/Rust provider")
    rust, runner = rust_env(work, provider)
    versions["cargo"] = run([work / "tools/cargo", "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "wrong Cargo provider")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    source, original, notice = pinned_source_files(goroot)
    value_error_source = copy_error_provider(source) if needs_writer_error_source(cases) else None
    if value_error_source is not None:
        (proof / COPY_ERROR_SOURCE).write_bytes(value_error_source)
    (proof / "LICENSE-Go-Website").write_bytes(notice)
    for file in sorted(FILES):
        (proof / (Path(file).name + ".source")).write_bytes(original[file])
    for root in cases:
        (proof / root).mkdir()
    compiler = sha(cli.read_bytes())
    binary = work / "run" / "original-io-copy.test"
    capture(["go", "test", "-c", "-p", "2", "-o", binary, "io"], work, go, proof, "go-compile")
    require(binary == binary.resolve(strict=True) and binary.is_file() and not binary.is_symlink(),
            "native Go executable missing")
    try:
        for root in cases:
            cap_root = proof / root
            output = capture([binary, "-test.count=1", f"-test.run=^{root}$", "-test.v"],
                             work / "run", go, cap_root, "go-direct", direct=True)
            assert_native(output, root, (cap_root / "go-direct.stderr").read_bytes())
    finally:
        binary.unlink()
    for root in cases:
        replay_one(root, source, cli, work, proof, go, rust, runner, compiler, cases)
    require(pinned_source_files(goroot)[1:] == (original, notice) and sha(cli.read_bytes()) == compiler,
            "original input or compiler used for proof changed")
    if value_error_source is not None:
        require(copy_error_provider(source) == value_error_source, "the live errors.New provider changed")
    extra = {"value_endpoint_error_provider": {COPY_ERROR_PROVIDER: COPY_ERROR_SHA}} if value_error_source else {}
    write_json(proof / "receipt.json", {"scope": scope, **extra,
               "selected": {k: v[0] for k, v in cases.items()}, "compiler_sha256": compiler,
               "source_git_blob": BLOB, "source_pins": PINS, "versions": versions,
               "excluded": {"other_units": 54 - len(cases), "examples": 18, "benchmarks": 2}})


def freeze(proof, driver, destination, compiler, cases, scope, retain_root=None):
    need(re.fullmatch(r"[a-f0-9]{64}", compiler), "wrong compiler checksum")
    kept = {}
    snapshots = {}
    partial = []
    total = 0

    def take(parts, value):
        nonlocal total
        total += len(value)
        need(parts not in kept and len(kept) < 420 and len(value) <= 1024 * 1024 and total <= 12 * 1024 * 1024,
             "copy proof exceeded regular named evidence bounds")
        kept[parts] = value

    with directory(driver) as fd:
        need(names(fd) == DRIVER, "missing exact driver state")
        for name in sorted(DRIVER):
            take(("driver", name), exact_read(fd, name))
    driver_status = kept["driver", "verifier.exit-status"]
    need(re.fullmatch(rb"[0-9]{1,3}\n", driver_status), "invalid driver exit status")
    complete = driver_status == b"0\n"
    originals = SOURCES | ({COPY_ERROR_SOURCE: COPY_ERROR_SHA} if needs_writer_error_source(cases) else {})
    top = set(originals) | {"LICENSE-Go-Website", "receipt.json"} | NATIVE
    found = set()
    if os.path.lexists(proof):
        with directory(proof) as fd:
            found = names(fd)
            need(found <= top | set(cases), "unexpected copy archive root member")
            for name in sorted(found & top):
                take(("replay", name), exact_read(fd, name))

        for root in sorted(found & set(cases)):
            path = proof / root
            with directory(path) as fd:
                leaf = names(fd)
                need(leaf <= CASE_OUTPUT | {"generated"}, "unexpected copy case archive member")
                for name in sorted(leaf & CASE_OUTPUT):
                    take(("replay", root, name), exact_read(fd, name))
            if "generated" in leaf:
                if "generated.json" not in leaf:
                    partial.append(root)
                else:
                    frozen = read_project(path / "generated")
                    inv = json.loads(kept["replay", root, "generated.json"])
                    need(inv == snapshot_rows(frozen), "copy Rust source archive differs")
                    snapshots[root] = frozen
                    for parts, data in sorted(frozen.items()):
                        take(("replay", root, "generated", *parts), data)
            if complete:
                need(leaf == CASE_OUTPUT | {"generated"} and root in snapshots,
                     "missing successful case evidence")
                raw = lambda label: kept["replay", root, label]
                chain, qualified, _ = active_chain(snapshots[root], root, cases)
                need(json.loads(raw("physical.json")) ==
                     {"root": qualified, "source": INPUT,
                      "chain": {p.as_posix(): sha(snapshots[root][p.parts]) for p in chain}},
                     "lost linked physical original source")
                case = json.loads(raw("receipt.json"))
                need(case["compiler_sha256"] == compiler and case["original_root"] == root and
                     case["dispatch"] == cases[root][0] and case["source_git_blob"] == BLOB,
                     "wrong exact native copy case receipt")
                need(all(raw(f"{n}.exit-status") == b"0\n" for n in CASE_STAGES), "nonzero successful case status")
                assert_native(raw("go-direct.stdout"), root, raw("go-direct.stderr"))
                for profile in ("debug", "release"):
                    need(case["rust"][profile] == {"root": qualified, "status": 0, "stderr_bytes": 0,
                         "dep_info_sha256": sha(raw(f"{profile}.rustc-dep-info"))}, "stale compiled Rust case")
                    assert_rust(raw(f"{profile}-direct.stdout"), raw(f"{profile}-listing.stdout"),
                                raw(f"{profile}-direct.stderr"), qualified)
    for name, digest in (originals | {"LICENSE-Go-Website": BSD}).items():
        key = ("replay", name)
        if key in kept:
            need(sha(kept[key]) == digest, "original provider input differs")
            if name == COPY_ERROR_SOURCE:
                validate_copy_error_source(kept[key])
    if complete:
        need(found == top | set(cases) and set(snapshots) == set(cases) and
             kept["replay", "go-compile.exit-status"] == b"0\n", "missing successful original scope")
        receipt = json.loads(kept["replay", "receipt.json"])
        if needs_writer_error_source(cases):
            need(receipt.get("value_endpoint_error_provider") == {COPY_ERROR_PROVIDER: COPY_ERROR_SHA},
                 "value endpoint errors.New provider missing from the executed receipt")
        need(receipt["selected"] == {k: v[0] for k, v in cases.items()} and
             receipt["compiler_sha256"] == compiler and receipt["source_git_blob"] == BLOB and
             receipt["scope"] == scope and receipt["source_pins"] == PINS and
             receipt["excluded"] == {"other_units": 54 - len(cases), "examples": 18, "benchmarks": 2},
             "wrong exact selected-scope custody")
    archive_scope = {} if retain_root is None else {"independently_retained_original_root": retain_root}
    if retain_root is not None:
        need(retain_root in cases, "unknown restricted archive root")
        kept = {parts: data for parts, data in kept.items()
                if parts[0] != "replay" or parts[1] not in cases or parts[1] == retain_root}
        total = sum(map(len, kept.values()))
    archive = destination / "proof"
    archive.mkdir(mode=0o700)
    for parts, data in sorted(kept.items()):
        dest = archive.joinpath(*parts)
        dest.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with dest.open("xb") as stream:
            need(stream.write(data) == len(data), "incomplete evidence write")
    print(json.dumps({"complete": complete, "bytes": total, "partial": partial, **archive_scope,
                      "files": [{"path": "proof/" + "/".join(parts), "bytes": len(data), "sha256": sha(data)}
                                for parts, data in sorted(kept.items())]}, sort_keys=True, indent=2))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    stages = parser.add_subparsers(dest="action", required=True)
    run_cmd = stages.add_parser("replay")
    for arg in ("compiler", "work", "proof"):
        run_cmd.add_argument(arg, type=Path)
    keep_cmd = stages.add_parser("freeze")
    for arg in ("proof", "driver", "destination"):
        keep_cmd.add_argument(arg, type=Path)
    keep_cmd.add_argument("compiler")
    keep_cmd.add_argument("--retain-root")
    for stage in (run_cmd, keep_cmd):
        stage.add_argument("--suite", choices=sorted(SUITES), default="copy")
    a = parser.parse_args()
    cases, scope = SUITES[a.suite]
    if a.action == "replay":
        replay(a.compiler.absolute(), a.work.absolute(), a.proof.absolute(), cases, scope)
    else:
        freeze(a.proof.absolute(), a.driver.absolute(), a.destination.absolute(), a.compiler, cases, scope, a.retain_root)


if __name__ == "__main__":
    main()
