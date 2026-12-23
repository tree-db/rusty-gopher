#!/usr/bin/env python3
"""Offline go-runewidth provider differential; not a GoJQ translation receipt."""

import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
BASELINE_SHA = "069786af55b002329106df8167549e49af479523342a00e6e89aa4364f784dfb"
NATIVE_ROOTS = {
    "R": {"TestStringWidth", "TestStringWidthInvalid", "TestZeroWidthJoiner"},
    "U": {"TestGraphemesClass"},
}
LOCALES = (
    {"LC_ALL": "C"},
    {"RUNEWIDTH_EASTASIAN": "1", "LC_ALL": "C"},
    {"RUNEWIDTH_EASTASIAN": "0", "LC_ALL": "ja_JP.UTF-8"},
    {"LC_ALL": "ja_JP.UTF-8"},
    {"LC_CTYPE": "C.UTF-8", "LANG": "ja_JP.UTF-8"},
    {"LANG": "ko_KR.UTF-8@cjk_narrow"},
    {"LC_ALL": "ja_JP.CP932@cjk"},
    {"LC_ALL": "pl_PL.GBK"},
    {"LC_ALL": "pl_PL.JİS"},
    {"LC_ALL": "C.UTF-8", "LANG": "ja_JP.UTF-8"},
    {"LC_ALL": "en_US.GBK\nnot-part-of-the-charset"},
    {"LC_CTYPE": "ja_JP.UTF-8", "LANG": "C"},
    {"LANG": "ja_JP.UTF-8"},
)
AUTHORED = (
    b"", b"ASCII\t\r\nlines", "❤\ufe0e❤\ufe0f".encode(),
    "🇦🇧🇨🇩🇪".encode(), "■㈱の世界①".encode(), "スター☆".encode(),
    "つのだ☆HIRO".encode(), "こんにちわ\x00世界".encode(),
    "👩".encode(), "👩\u200d".encode(), "👩\u200d🍳".encode(), "\u200d🍳".encode(),
    "👨\u200d👨".encode(), "👨\u200d👨\u200d👧".encode(), "🏳️\u200d🌈".encode(),
    "あ👩\u200d🍳い".encode(), "あ\u200d🍳い".encode(), "あ\u200dい".encode(),
    "a\u0301\u00b7界\ufffd".encode(), b"\xff\xfeabc\xc2", b"\xef\xbf\xbd\xa0\xef\xbc",
    b"\xf0\x9f\x92\x00\xed\xa0\x80\x0a",
)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def source(root, entry):
    rel = Path(entry["path"])
    assert rel.parts and not rel.is_absolute() and ".." not in rel.parts
    p = root / rel
    assert p.is_relative_to(root) and p.resolve(strict=True) == p and p.is_file() and p.stat().st_nlink == 1
    assert p.stat().st_size == entry["bytes"] <= 256 * 1024
    raw = p.read_bytes()
    assert sha(raw) == entry["sha256"]
    assert hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest() == entry["git_blob"]
    return raw.decode()


def read_exact(root, entry):
    return {row["path"]: source(root, row) for row in entry["files"]}


def enum_names(text, prefix):
    block, = re.findall(r"(?ms)^const \(\n(.*?)\n\)", text)[:1]
    return [row.split()[0] for row in block.splitlines() if row.strip().startswith(prefix)]


def ordered(rows):
    previous = -1
    for lo, hi, *_ in rows:
        assert previous < lo <= hi <= 0x10ffff
        previous = hi
    assert rows
    return rows


def property_table(u, props):
    block, = re.findall(r"(?s)var graphemeCodePoints = \[\]\[3\]int\{\n(.*?)\n}", u["graphemeproperties.go"])
    rows = []
    for row in block.splitlines():
        m = re.fullmatch(r"\s*\{(0x[\da-fA-F]+), (0x[\da-fA-F]+), (\w+)\},\s*(?://.*)?", row)
        assert m
        lo, hi, prop = m.groups()
        rows.append((int(lo, 16), int(hi, 16), props.index(prop)))
    ordered(rows)
    expected = []
    for i in range(0xac00, 0xd7a4, 28):
        expected.extend(((i, i, props.index("prLV")), (i + 1, i + 27, props.index("prLVT"))))
    assert len(rows) == 1902 and [r for r in rows if r[1] >= 0xac00 and r[0] <= 0xd7a3] == expected
    compact = []
    for lo, hi, p in rows:
        if lo <= 0xd7a3 and hi >= 0xac00:
            continue
        if compact and compact[-1][1] + 1 == lo and compact[-1][2] == p:
            compact[-1] = (compact[-1][0], hi, p)
        else:
            compact.append((lo, hi, p))
    assert len(compact) == 651
    return compact


def packed_transitions(u, props):
    rules = u["graphemerules.go"]
    states = enum_names(rules, "gr")
    assert len(states) == 11 and states[0] == "grAny"
    transitions = {}
    for st, prop, next_st, boundary, rank in re.findall(
            r"case (gr\w+) \| (pr\w+)<<32:\n\s+return (gr\w+), (gr\w+), (\d+)", rules):
        assert st in states and prop in props
        assert boundary in ("grBoundary", "grNoBoundary") and (st, prop) not in transitions
        transitions[st, prop] = states.index(next_st), boundary == "grBoundary", int(rank)
    assert len(transitions) == 30

    def edge(st, prop):
        flag = transitions.get((st, prop))
        if flag is not None:
            return flag[0] + 16 * flag[1]
        a, b = transitions.get((st, "prAny")), transitions.get(("grAny", prop))
        if a is not None and b is not None:
            return b[0] + 16 * (a[1] if a[2] < b[2] else b[1])
        flag = a or b
        return flag[0] + 16 * flag[1] if flag is not None else 16

    return [[edge(st, p) for p in props] for st in states]


def widths(r):
    named = {}
    for name in ("narrow", "nonprint", "combining", "doublewidth", "ambiguous"):
        field = "runewidth.go" if name == "nonprint" else "runewidth_table.go"
        block, = re.findall(r"(?s)var " + name + r" = table\{(.*?)\n}", r[field])
        rx = r"\{(0x[0-9A-F]+), (0x[0-9A-F]+)\},"
        assert not re.sub(rx, "", block).strip()
        named[name] = ordered([(int(lo, 16), int(hi, 16)) for lo, hi in re.findall(rx, block)])
    return named


def ascii_lower_exceptions(go_tables):
    block, = re.findall(r"(?s)var _CaseRanges = \[\]CaseRange\{\n(.*?)\n}", go_tables)
    out = []
    for line in block.splitlines():
        m = re.fullmatch(
            r"\s*\{(0x[0-9A-F]+), (0x[0-9A-F]+), d\{(?:UpperLower|-?\d+), "
            r"(UpperLower|-?\d+), (?:UpperLower|-?\d+)\}\},", line)
        assert m
        lo, hi, lower = m.groups()
        lo, hi = int(lo, 16), int(hi, 16)
        for cp in range(max(128, lo), hi + 1):
            n = lo + (((cp - lo) & ~1) | 1) if lower == "UpperLower" else cp + int(lower)
            if n < 128:
                out.append((cp, n))
    assert out == [(0x130, 105), (0x212a, 107)]
    return out


def rebuild_data(r, u, go_tables):
    props = enum_names(u["properties.go"], "pr")[:16]
    assert props[:6] == ["prXX", "prAny", "prPrepend", "prCR", "prLF", "prControl"]
    assert len(props) == 16 and props[-1] == "prExtendedPictographic"
    graphemes = property_table(u, props)
    tabs = widths(r)
    lines = [
        "// @generated from exact mattn/go-runewidth v0.0.15 and rivo/uniseg v0.4.7.",
        "// See audits/gojq-original/runewidth-source.json and licenses/gojq-runewidth.",
        "",
        "const GRAPHEME: &[(i32, i32, usize)] = &[",
        *(f"    ({lo:#06x}, {hi:#06x}, {p})," for lo, hi, p in graphemes),
        "];", "", "const TRANSITION: [[u8; 16]; 11] = [",
        *("    [" + ", ".join(map(str, row)) + "]," for row in packed_transitions(u, props)),
        "];", "",
        f"const HANGUL_LV: usize = {props.index('prLV')};",
        f"const HANGUL_LVT: usize = {props.index('prLVT')};",
        "",
    ]
    for name, rows in tabs.items():
        lines.extend([f"const {name.upper()}: &[(i32, i32)] = &[",
                      *(f"    ({lo:#06x}, {hi:#06x})," for lo, hi in rows), "];", ""])
    lines.extend(["const NON_ASCII_LOWER_TO_ASCII: &[(i32, u8)] = &[",
                  *(f"    ({rune:#06x}, {mapped})," for rune, mapped in ascii_lower_exceptions(go_tables)),
                  "];", ""])
    return "\n".join(lines).encode(), (graphemes, *tabs.values())


def corpus(u, tables):
    rows, expected = [], {}
    for line in u["graphemebreak_test.go"].splitlines():
        if not line.lstrip().startswith("{original:"):
            continue
        m = re.match(r'\s*\{original: "((?:\\(?:u[0-9A-F]{4}|U[0-9A-F]{8}))*)", '
                     r'expected: \[\]\[\]rune\{(.+?)\}\},', line)
        assert m
        encoded, clusters = m.groups()
        raw = "".join(chr(int(cp, 16)) for cp in re.findall(r"\\(?:u|U)([0-9A-F]+)", encoded)).encode()
        parts = ["".join(chr(int(n, 16)) for n in group.split(", ")).encode()
                 for group in re.findall(r"\{(.*?)\}", clusters)]
        assert parts and all(parts) and b"".join(parts) == raw
        offsets, end = [], 0
        for part in parts:
            offsets.append(end)
            end += len(part)
        expected[len(rows)] = offsets
        rows.append(raw)
    assert len(rows) == 602
    rows.extend(AUTHORED)
    cp = set()
    for entries in tables:
        for lo, hi, *_ in entries:
            cp.update((lo - 1, lo, hi, hi + 1))
    cp.update((0xac00, 0xac01, 0xd7a2, 0xd7a3, 0xd7a4))
    rows.extend(chr(x).encode() for x in sorted(cp) if 0 <= x <= 0x10ffff and not 0xd800 <= x <= 0xdfff)
    return ("\n".join(row.hex() for row in rows) + "\n").encode(), expected, len(rows)


def load_runner():
    helper = HERE / "verify-baseline.py"
    assert sha(helper.read_bytes()) == BASELINE_SHA
    spec = importlib.util.spec_from_file_location("gojq_pinned_runner", helper)
    runner = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(runner)
    return runner


def checkout_inputs(runner, env, paths):
    commit, tree = runner.git(REPO, env, "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines()
    assert re.fullmatch(r"[a-f0-9]{40}", commit) and re.fullmatch(r"[a-f0-9]{40}", tree)
    if os.environ.get("GITHUB_ACTIONS") == "true":
        assert os.environ["GITHUB_SHA"] == commit
    actual = {}
    for name in sorted(paths):
        rel = Path(name)
        assert rel.parts and not rel.is_absolute() and ".." not in rel.parts
        leaf = REPO / rel
        assert leaf.resolve(strict=True) == leaf and leaf.is_file() and leaf.stat().st_nlink == 1
        assert leaf.stat().st_size <= 256 * 1024
        raw = leaf.read_bytes()
        blob = hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()
        expected = f"100644 blob {blob}\t{name}\n".encode()
        assert runner.git(REPO, env, "ls-tree", "HEAD", "--", name) == expected
        actual[name] = {"git_blob": blob, "sha256": sha(raw), "bytes": len(raw)}
    return {"git_commit": commit, "git_tree": tree, "files": actual}


def roots(stdout, expected):
    rows = [json.loads(line) for line in stdout.splitlines()]
    assert {r["Test"] for r in rows if r["Action"] == "run"} == expected
    assert {r["Test"] for r in rows if r["Action"] == "pass" and "Test" in r} == expected
    assert not any(r["Action"] in ("fail", "skip") for r in rows)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--gojq", required=True, type=Path)
    p.add_argument("--mod-cache", required=True, type=Path)
    p.add_argument("--go", required=True, type=Path)
    p.add_argument("--rustc", required=True, type=Path)
    p.add_argument("--work", required=True, type=Path)
    p.add_argument("--evidence", required=True, type=Path)
    a = p.parse_args()
    assert __debug__
    donor, cache = a.gojq.resolve(strict=True), a.mod_cache.resolve(strict=True)
    go, rustc = a.go.resolve(strict=True), a.rustc.absolute()
    # Pass rustup which --toolchain 1.93.1 rustc, not ~/.cargo/bin/rustc.
    assert rustc.resolve(strict=True) == rustc and rustc.is_file() and rustc.name == "rustc" and go.is_file()
    work, ev = a.work.absolute(), a.evidence.absolute()
    directories = (REPO, donor, cache, work, ev)
    assert all(not x.is_relative_to(y) for x in directories for y in directories if x != y)
    assert len(set(directories)) == len(directories)
    work.mkdir(mode=0o700)
    ev.mkdir(mode=0o700)
    assert work.resolve(strict=True) == work and ev.resolve(strict=True) == ev
    for folder in ("home", "tmp", "gopath", "go-cache", "neutral"):
        (work / folder).mkdir()
    runner = load_runner()
    pin = json.loads((HERE / "runewidth-source.json").read_bytes())
    provider = pin["nativeProvider"]
    assert provider["path"] == "internal/compiler/runtime/go_runewidth.rs"
    assert provider["table_path"] == "internal/compiler/runtime/go_runewidth_data.rs"
    tool_env = {"PATH": os.environ["PATH"], "HOME": str(work / "home"),
                "TMPDIR": str(work / "tmp"), "LC_ALL": "C", "TZ": "UTC"}
    here = HERE.relative_to(REPO).as_posix()
    proof_paths = {
        pin["nativeProvider"]["path"], pin["nativeProvider"]["table_path"],
        *(f"{here}/{name}" for name in (
            "verify-baseline.py", "verify-runewidth-provider.py", "runewidth-source.json",
            "runewidth-provider-main.rs", "runewidth-provider-native.go.txt",
        )),
        *(f"licenses/gojq-runewidth/{name}" for name in (
            "go-runewidth-MIT", "uniseg-MIT", "Unicode-13-notice", "Unicode-15-notice",
        )),
        "licenses/go-1.26.3/LICENSE", "licenses/go-1.26.3/PATENTS",
    }
    build = checkout_inputs(runner, tool_env, proof_paths)
    for field, hash_key in [("path", "runtime_sha256"), ("table_path", "table_sha256")]:
        assert build["files"][pin["nativeProvider"][field]]["sha256"] == pin["nativeProvider"][hash_key]
    build["tool_sha256"] = {k: runner.digest(tool) for k, tool in [("go", go), ("rustc", rustc)]}
    runner.record(ev, "provider-source-before.json", build)
    genv = tool_env | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "GOVCS": "*:off",
        "GOMODCACHE": str(cache), "GOPATH": str(work / "gopath"), "GOCACHE": str(work / "go-cache"),
    }

    def run(label, argv, *, cwd=donor, env=genv, **kwargs):
        return runner.success(runner.command(label, argv, cwd, env, work, ev, **kwargs), label)

    original = runner.authentic_inputs(donor, tool_env)
    read_exact(donor, pin["G"])
    go_version, err = run("go-version", [go, "version"])
    assert not err and go_version == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run("go-root", [go, "env", "GOROOT"])[0].decode().strip()).resolve(strict=True)
    go_tables = source(goroot, pin["goStock"])
    rust_version, err = run("rust-version", [rustc, "-vV"], cwd=work / "neutral", env=tool_env)
    assert not err and b"\nrelease: 1.93.1\n" in rust_version and b"\nhost: x86_64-unknown-linux-gnu\n" in rust_version
    sysroot, err = run("rust-sysroot", [rustc, "--print", "sysroot"], cwd=work / "neutral", env=tool_env)
    assert not err and Path(sysroot.decode().strip()).resolve(strict=True) / "bin" / "rustc" == rustc
    selected, err = run("go-selected-modules", [go, "list", "-mod=readonly", "-m", "-json",
                                              pin["R"]["module"], pin["U"]["module"]])
    assert not err
    modules = {m["Path"]: m for m in runner.json_records(selected)}
    assert set(modules) == {pin["R"]["module"], pin["U"]["module"]}
    assert run("go-mod-verify", [go, "mod", "verify"]) == (b"all modules verified\n", b"")
    native = {}
    for k in ("R", "U"):
        role = pin[k]
        mod = modules[role["module"]]
        assert mod["Version"] == role["version"] and "Replace" not in mod
        assert mod["Sum"] == role["sum"] and mod["GoModSum"] == role["go_mod_sum"]
        directory = Path(mod["Dir"])
        assert directory == cache / (role["module"] + "@" + role["version"])
        native[k] = (directory, read_exact(directory, role))
        select = "^(" + "|".join(sorted(NATIVE_ROOTS[k])) + ")$"
        stdout, stderr = run(k + "-native-original", [go, "test", "-mod=readonly", "-json", "-count=1",
                                                       "-run", select, role["module"]])
        assert not stderr
        roots(stdout, NATIVE_ROOTS[k])

    source_bytes = {p.name: p.read_bytes() for p in [
        REPO / pin["nativeProvider"]["path"], REPO / pin["nativeProvider"]["table_path"],
        HERE / "runewidth-provider-main.rs",
    ]}
    for n, raw in source_bytes.items():
        rows = [entry for path, entry in build["files"].items() if Path(path).name == n]
        assert len(rows) == 1 and sha(raw) == rows[0]["sha256"]
    rebuilt, tables = rebuild_data(native["R"][1], native["U"][1], go_tables)
    assert source_bytes["go_runewidth_data.rs"] == rebuilt
    samples, expected, count = corpus(native["U"][1], tables)
    assert count == pin["nativeProvider"]["probe_rows"] and len(LOCALES) == pin["nativeProvider"]["probe_envs"]
    runner.put(ev, "rows.hex", samples)
    for n, raw in source_bytes.items():
        assert len(raw) <= 32 * 1024
        runner.put(ev, n + ".source", raw)
    notices = REPO / "licenses" / "gojq-runewidth"
    for k, file in [("R", "go-runewidth-MIT"), ("U", "uniseg-MIT")]:
        original_notice = native[k][1]["LICENSE" if k == "R" else "LICENSE.txt"].encode()
        assert (notices / file).read_bytes() == original_notice
        runner.put(ev, file, original_notice)
    for k, f in [("release13", "Unicode-13-notice"), ("release15", "Unicode-15-notice")]:
        raw = (notices / f).read_bytes()
        assert sha(raw) == pin["unicodeNotice"][k]["notice_sha256"]
        runner.put(ev, f, raw)
    for f in ("LICENSE", "PATENTS"):
        raw = (REPO / "licenses" / "go-1.26.3" / f).read_bytes()
        assert len(raw) <= 8192 and (goroot / f).read_bytes() == raw
        runner.put(ev, "Go-" + f, raw)

    oracle = (HERE / "runewidth-provider-native.go.txt").read_bytes()
    assert sha(oracle) == build["files"][f"{here}/runewidth-provider-native.go.txt"]["sha256"]
    runner.put(ev, "oracle.go.source", oracle)
    (work / "oracle.go").write_bytes(oracle)
    native_bin = work / "go-width"
    assert run("go-probe-build", [go, "build", "-mod=readonly", "-o", native_bin, work / "oracle.go"]) == (b"", b"")
    rust_bins = {}
    for profile, opts in [
        ("debug", ["-Copt-level=0", "-Cdebug-assertions=yes", "-Coverflow-checks=yes"]),
        ("release", ["-Copt-level=3", "-Cdebug-assertions=no", "-Coverflow-checks=no"]),
    ]:
        src = work / profile
        src.mkdir()
        for n, raw in source_bytes.items():
            (src / n).write_bytes(raw)
        assert all((src / n).read_bytes() == raw for n, raw in source_bytes.items())
        bin_path = src / "width"
        assert run(profile + "-build", [
            rustc, "--edition=2021", "--crate-name", "runewidth_provider",
            "--emit=link=width,dep-info=width.d", *opts, "runewidth-provider-main.rs",
        ], cwd=src, env=tool_env) == (b"", b"")
        assert all((src / n).read_bytes() == raw for n, raw in source_bytes.items())
        deps = (src / "width.d").read_bytes()
        assert len(deps) <= 8192
        linked = [line.split(b": ", 1)[1].split() for line in deps.splitlines() if line.startswith(b"width: ")]
        assert len(linked) == 1 and sorted(x.decode() for x in linked[0]) == sorted(source_bytes)
        runner.put(ev, profile + ".d", deps)
        rust_bins[profile] = bin_path
    results, marker = {}, []
    for i, fields in enumerate(LOCALES):
        # The direct candidate and native binaries get the same hostile-free
        # minimal environment. No Go, Cargo, source or cache in PATH.
        label = f"locale-{i}"
        fixed = {"TZ": "UTC", "PATH": "", "HOME": str(work / "home")} | fields
        def execute(mode, bin_path):
            out, err = run(label + "-" + mode, [bin_path], cwd=work / "neutral",
                           env=fixed, input_bytes=samples, limit=128 * 1024)
            assert not err
            return out
        oracle_out = execute("go", native_bin)
        lines = oracle_out.decode().splitlines()
        assert len(lines) == count
        for ix, line in enumerate(lines):
            row, width, cuts = line.split("\t")
            assert int(row) == ix and 0 <= int(width) <= 256
            if ix in expected:
                assert [int(c) for c in cuts.split(",") if c] == expected[ix]
        # The original ambiguous-width marker follows the variation/RI rows.
        # It has intentionally distinct 10/12 results.
        marker.append(int(lines[602 + AUTHORED.index("■㈱の世界①".encode())].split("\t")[1]))
        for mode, bin_path in rust_bins.items():
            assert execute(mode, bin_path) == oracle_out
        results[label] = {"env": fields, "rows": count, "stdout_sha256": sha(oracle_out)}
    assert marker == [10, 12, 10, 12, 10, 10, 12, 12, 12, 10, 12, 12, 12]
    for profile in rust_bins:
        assert all((work / profile / n).read_bytes() == raw for n, raw in source_bytes.items())
    assert (work / "oracle.go").read_bytes() == oracle
    assert runner.authentic_inputs(donor, tool_env) == original
    assert all(read_exact(d, pin[k]) == before for k, (d, before) in native.items())
    after = checkout_inputs(runner, tool_env, proof_paths)
    after["tool_sha256"] = {k: runner.digest(tool) for k, tool in [("go", go), ("rustc", rustc)]}
    assert after == build
    runner.record(ev, "provider-source-after.json", after)
    runner.record(ev, "recognized-provider.json", {
        "source_pins": pin, "exact_checkout_and_source_hashes": build,
        "native_roots": {k: sorted(v) for k, v in NATIVE_ROOTS.items()},
        "go_oracle": "separately authored direct caller", "rust": "separately authored provider caller",
        "go_version": go_version.decode().strip(), "rust_version": rust_version.decode().strip(),
        "linked_rust_source_leaves": sorted(source_bytes), "results": results,
        "original_gojq_or_rust_test_credit": False,
    })


if __name__ == "__main__":
    main()
