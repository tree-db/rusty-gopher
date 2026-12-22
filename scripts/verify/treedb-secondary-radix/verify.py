#!/usr/bin/env python3
"""Replay the pinned TreeDB radix sorter with stock Go and Go-free Rust."""
import argparse
import hashlib
import json
import os
import shutil
import subprocess
from pathlib import Path

from corpus import corpus, duplicate_fallback

HERE = Path(__file__).resolve().parent
PIN = "3e2e07c9f90c9d5b360c0f7ece75107b1ec13171"
FILE = "collections/planner_radix_sort.go"
BLOBS = {FILE: "0e93d47b4e097de2831f4f6cd812c0867cbdbc54",
         "go.mod": "640dbb401acefd1b2e25eeb6eabc5b65999ee06d",
         "LICENSE": "07cffb13c363a57d469614df63f9550342380416"}
SORT_DETAIL = "slices.SortFunc supports only builtin string or int elements or a checked lexical flat record"
EXPECTED = "416bd751b38fbe162e7271abe29e475ca1192526830300651dfb79f1bf5acddf"
BYTE_STAMP = "slices.SortFunc (exact Go 1.26.3, [][]byte and direct stock bytes.Compare)"
INLINE_STAMP = "slices.SortFunc (exact Go 1.26.3, inline string/int comparator)"
SORT_SOURCES = {
    "src/slices/sort.go": "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
    "src/slices/zsortanyfunc.go": "50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
}



def require(cond, msg):
    if not cond:
        raise SystemExit(msg)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def observer_streams(output, rows, *, stock=False):
    lines = output.splitlines(keepends=True)
    if stock:
        lines = [line for line in lines if line.startswith((b"OBS ", b"TAGS ", b"TAGS\n"))]
    require(len(lines) == 2*rows and all(
        x.startswith(b"OBS ") and y.startswith((b"TAGS ", b"TAGS\n"))
        for x, y in zip(lines[::2], lines[1::2])), "wrong observer record shape")
    return b"".join(line[4:] for line in lines[::2]), b"".join(lines[1::2])


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    for name in ("binary", "treedb", "out"):
        ap.add_argument("--" + name, type=Path, required=True)
    ap.add_argument("--base-binary", type=Path)
    a = ap.parse_args()
    work, compiler = a.out.resolve(), a.binary.resolve(strict=True)
    work.mkdir(mode=0o700, exist_ok=False)
    goenv = {"PATH": os.environ["PATH"], "HOME": str(work/"go-home"), "GOFLAGS": "-tags=purego",
             "GOWORK": "off", "GOENV": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off",
             "GOAMD64": "v1", "CGO_ENABLED": "0", "GOMAXPROCS": "2"}
    if "GOROOT" in os.environ:
        goenv["GOROOT"] = os.environ["GOROOT"]

    def run(tag, cmd, *, cwd=work, env=goenv, stdin=None, code=0):
        p = subprocess.run(cmd, cwd=cwd, env=env, input=stdin, capture_output=True, timeout=300)
        for suffix, data in (("out", p.stdout), ("err", p.stderr)):
            (work/(tag+"."+suffix)).write_bytes(data)
        require(p.returncode == code, f"{tag}: exit {p.returncode} wanted {code}; see {work}")
        return p

    require(run("go-version", ["go", "version"]).stdout.strip() == b"go version go1.26.3 linux/amd64",
            "wrong Go")
    run("compiler-build-info", ["go", "version", "-m", compiler])
    src, generated = work/"source", work/"generated"
    for rel, oid in BLOBS.items():
        blob = (a.treedb/rel).read_bytes()
        actual = hashlib.sha1(f"blob {len(blob)}\0".encode()+blob).hexdigest()
        require(actual == oid, f"{rel}: wrong Git blob at {PIN}")
        (src/rel).parent.mkdir(parents=True, exist_ok=True)
        (src/rel).write_bytes(blob)
    args = ["translate", "--package", "./collections", "--append-profile",
            "go1.26.3-linux-amd64-v1-heap-purego", "--tests", "omit", "--postprocess", "none"]

    def refuse(tag, binary, source, path, line, column, detail, command_args=args):
        dest = work/(tag+"-output")
        p = run(tag, [binary, *command_args, "--source", source, "--out", dest], code=2)
        expected = {"code":"unsupported", "path":path, "line":line, "column":column, "detail":detail}
        require(not p.stdout and json.loads(p.stderr) == expected and not os.path.lexists(dest),
                f"{tag}: changed refusal")
        return expected

    if a.base_binary is not None:
        refuse("base", a.base_binary.resolve(strict=True), src, FILE, 45, 3, SORT_DETAIL)
    run("translate", [compiler, *args, "--source", src, "--out", generated])
    manifest = json.loads((generated/"go2rust-manifest.json").read_bytes())["files"]
    require(len(manifest) == 1 and all(row["go"] == FILE and row["package"] == "treedb.dev/collections"
            and row["role"] == "production" and row["sha256"] == sha((src/FILE).read_bytes())
            and row["rust"] == "src/ported/collections/planner_radix_sort.rs"
            for row in manifest) and not list(generated.rglob("*.go")), "wrong production counterpart")
    profile = json.loads((generated/"go2rust-slices-sort-profile.json").read_bytes())
    require(profile["go_version"] == "go1.26.3" and profile["go_source_sha256"] == SORT_SOURCES,
            "wrong pdqSort profile")

    def sorter_stamps(crate, want):
        stamps = json.loads((crate/"go2rust-stdlib-adapters.json").read_bytes())["provided"]
        actual = [stamp for stamp in stamps if stamp.startswith("slices.SortFunc (")]
        require(sorted(actual) == sorted(want), f"{crate.name}: incorrect SortFunc modes {actual}")
        return actual

    byte_modes = sorter_stamps(generated, [BYTE_STAMP])
    refusals = {}
    for tag, line, column, detail in (("local",4,27,SORT_DETAIL), ("named",4,23,SORT_DETAIL),
                                     ("bound",3,34,"nonlocal selector or field/method"),
                                     ("explicit-named",11,2,SORT_DETAIL)):
        guard = work/(tag+"-source")
        (guard/"collections").mkdir(parents=True)
        shutil.copyfile(src/"go.mod", guard/"go.mod")
        shutil.copyfile(HERE/"guards"/(tag+".go.in"), guard/"collections/control.go")
        run(tag+"-go-valid", ["go", "build", "-p", "1", "./collections"], cwd=guard)
        refusals[tag] = refuse(tag, compiler, guard, "collections/control.go", line, column, detail)

    root_args = [*args[:2], ".", *args[3:]]
    order_refusals = {}
    for case, line, column, event, panic in (
        ("inline", 16, 27, b"next", b"index out of range"),
        ("divide", 15, 39, b"next", b"integer divide by zero"),
        ("helper-divide", 13, 12, b"sorted", b"integer divide by zero"),
    ):
        tag = "order-" + case
        command = work/(tag+"-source")
        command.mkdir()
        shutil.copyfile(src/"go.mod", command/"go.mod")
        shutil.copyfile(HERE/"guards"/(tag+".go.in"), command/"main.go")
        run(tag+"-build", ["go","build","-p","1","-o",command/"stock","."], cwd=command)
        p = run(tag+"-go", [command/"stock"], code=2)
        require(p.stdout == event+b"\n" and panic in p.stderr, f"{tag}: stock Go behavior changed")
        order_refusals[tag] = refuse(tag, compiler, command, "main.go", line, column,
                                     "byte-slice SortFunc graph mixes calls with potentially trapping operands",
                                     command_args=root_args)

    tape, expected = corpus()
    require(tape.count(b"\n") == 124 and sha(expected) == EXPECTED and
            sha(tape) == "6030de7cbe5aa4deee74c03ce6494a4de0bbb67e21c419dc285f743891f07b4d",
            "frozen corpus changed")
    (work/"inputs").write_bytes(tape)
    (work/"oracle").write_bytes(expected)
    go = work/"go-observer"
    shutil.copytree(src, go)
    shutil.copyfile(HERE/"probe_test.go.in", go/"collections/probe_test.go")
    def stock_observer(tag, input_file, want, rows):
        out = run(tag, ["go", "test", "-p", "1", "-run", "^TestRadixObserver$", "-count=1", "-v",
                        "./collections"], cwd=go, env={**goenv, "TAPE": str(input_file)}).stdout
        values, tags = observer_streams(out, rows, stock=True)
        require(values == want, f"{tag}: native Go differs from independent byte/scratch oracle")
        return values, tags

    stock, stock_tags = stock_observer("stock-go", work/"inputs", expected, 124)
    (work/"go-results").write_bytes(stock)
    (work/"go-tags").write_bytes(stock_tags)
    tie_tape, tie_expected, tie_keys, stable_tags = duplicate_fallback()
    require(sha(tie_tape) == "20b097007d67caec1ad09ca6374545156e024a810178640fb9bb7192d22374f9" and
            sha(tie_expected) == "53e523a33fd63757291b87f3eaa591b65bac2c704c810752b0a0505c1e3b25e6",
            "duplicate fallback witness changed")
    (work/"duplicate-input").write_bytes(tie_tape)
    (work/"duplicate-oracle").write_bytes(tie_expected)
    _, tie_tags = stock_observer("duplicate-go", work/"duplicate-input", tie_expected, 1)
    tie_order = [int(tag) for tag in tie_tags.split()[1:]]
    require(sorted(tie_order) == list(range(len(tie_keys))) and
            [tie_keys[i] for i in tie_order] == sorted(tie_keys) and tie_order != stable_tags,
            "duplicate case no longer witnesses the pinned unstable permutation")
    (work/"duplicate-go-tags").write_bytes(tie_tags)

    nativebin, home, empty = (work/name for name in ("native-bin", "native-home", "empty-path"))
    for d in (nativebin, home, empty):
        d.mkdir()
    sysroot = Path(run("rust-sysroot", ["rustc", "--print", "sysroot"], env=os.environ).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (nativebin/name).symlink_to((sysroot/"bin"/name).resolve(strict=True))
    for name in ("cc", "gcc", "ld", "as", "ar"):
        path = shutil.which(name)
        require(path, f"missing linker tool: {name}")
        (nativebin/name).symlink_to(Path(path).resolve(strict=True))
    native = {"PATH": str(nativebin), "HOME": str(home), "CARGO_HOME": str(home/"cargo"),
              "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
    require(shutil.which("go", path=native["PATH"]) is None, "Go on native build PATH")
    version = run("rust-version", ["rustc", "-vV"], env=native).stdout.decode()
    require("release: 1.93.1\n" in version and "host: x86_64-unknown-linux-gnu\n" in version, "wrong Rust")

    # An explicit unnamed type argument is valid only when the actual slice
    # also has that identity. The inline scalar call must keep its own marker.
    mixed, mixed_crate = work/"mixed", work/"mixed-native"
    mixed.mkdir()
    shutil.copyfile(src/"go.mod", mixed/"go.mod")
    shutil.copyfile(HERE/"guards/mixed.go.in", mixed/"main.go")
    expected_mixed = b"a az z -2 1 7\n"
    require(run("mixed-go", ["go","run","-p","1","."], cwd=mixed).stdout == expected_mixed,
            "stock mixed sort differs")
    run("mixed-translate", [compiler, *root_args, "--source", mixed, "--out", mixed_crate])
    mixed_modes = sorter_stamps(mixed_crate, [INLINE_STAMP, BYTE_STAMP])
    def native_command(tag, crate, expected):
        for is_release in (False, True):
            mode = "release" if is_release else "debug"
            run(f"{tag}-{mode}-build", ["cargo","build","--offline","--locked",
                *(["--release"] if is_release else [])], cwd=crate, env=native)
            p = run(f"{tag}-{mode}", [crate/"target"/mode/"go2rust-output"],
                    env={"PATH":str(empty)})
            require(not p.stderr and p.stdout == expected, f"{tag} {mode} differs")

    native_command("mixed", mixed_crate, expected_mixed)
    # The unused byte-sort function must not change sibling admission in a
    # separate caller of stock cmp.Compare (directly or through a known helper).
    for variant in ("main", "helper"):
        tag = "detached-" + variant
        command, crate = work/(tag+"-source"), work/(tag+"-native")
        command.mkdir()
        shutil.copyfile(src/"go.mod", command/"go.mod")
        shutil.copyfile(HERE/"guards"/(tag+".go.in"), command/"main.go")
        shutil.copyfile(HERE/"guards/detached-sort.go.in", command/"sort.go")
        expected_detached = b"4\n"
        p = run(tag+"-go", ["go","run","-p","1","."], cwd=command)
        require(not p.stderr and p.stdout == expected_detached, f"{tag}: stock Go differs")
        run(tag+"-translate", [compiler, *root_args, "--source", command, "--out", crate])
        sorter_stamps(crate, [BYTE_STAMP])
        native_command(tag, crate, expected_detached)

    (generated/"examples").mkdir()
    shutil.copyfile(HERE/"probe.rs.in", generated/"examples/probe.rs")
    fallback, scratch, detach, key_detach, tie_swap = (work/tag for tag in (
        "fallback-mutant", "scratch-mutant", "detach-mutant", "key-123-detach-mutant", "fallback-tie-swap-mutant",
    ))
    scratch_return = ('return {let _g_view_host = &((g_scratch).clone()); let _g_view_bound1 = (0i64); '
                      '_g_view_host.view(None, Some(usize::try_from(_g_view_bound1).expect("slice bound out of range")), None)};')
    detached_return = ('return { let _g_detached = crate::go_slice::Slice::literal('
                       'g_scratch.view(None, Some(g_scratch.cap() as usize), None).to_vec()); '
                       '_g_detached.view(None, Some(0), None) };')
    clear = "((g_scratch).clone()).clear_elements();"
    # Detach only the key with original slot tag 123. A constant marker 123
    # can miss precisely this same-content detached allocation.
    detached_key = """for i in 0..g_keys.len() as usize {
        let key = g_keys.get(i);
        let len = key.len() as usize;
        let value = key.view(None, Some(len+4), None).to_vec();
        if value[len..] == [123, 0, 0, 0] {
            let detached = crate::go_slice::Slice::literal(value).view(None, Some(len), None);
            g_keys.set(i, detached);
        }
    }
    """+clear
    sort_site = "crate::go_slices::sort_func(_g_sort_slice, crate::go_std::compare_bytes);"
    swapped_tie = """crate::go_slices::sort_func(_g_sort_slice.clone(), crate::go_std::compare_bytes);
    for i in 1.._g_sort_slice.len() as usize {
        let a = _g_sort_slice.get(i-1);
        let b = _g_sort_slice.get(i);
        if crate::go_std::compare_bytes(a.clone(), b.clone()) == 0 {
            _g_sort_slice.set(i-1, b);
            _g_sort_slice.set(i, a);
            break;
        }
    }"""
    for where, old, new in (
        (fallback, sort_site, "let _ = _g_sort_slice;"),
        (scratch, clear,
         "((g_scratch).clone()).view(None,Some((g_n-1) as usize),None).clear_elements();"),
        (detach, scratch_return, detached_return),
        (key_detach, clear, detached_key),
        (tie_swap, sort_site, swapped_tie),
    ):
        shutil.copytree(generated, where)
        path = where/"src/ported/collections/planner_radix_sort.rs"
        text = path.read_text()
        require(text.count(old) == 1, f"{where.name}: mutation site changed")
        path.write_text(text.replace(old, new))

    def probe(tag, crate, release, code=0, *, input_tape=tape):
        run(tag+"-build", ["cargo", "build", "--offline", "--locked", "--example", "probe",
                         *(["--release"] if release else [])], cwd=crate, env=native)
        binpath = crate/"target"/("release" if release else "debug")/"examples/probe"
        return run_probe(tag, binpath, code, input_tape)

    def run_probe(tag, binpath, code, input_tape):
        p = run(tag, [binpath], env={"PATH": str(empty)}, stdin=input_tape, code=code)
        require(code != 0 or not p.stderr, f"{tag}: unexpected stderr")
        return p

    for release in (False, True):
        mode = "release" if release else "debug"
        values, tags = observer_streams(probe(mode, generated, release).stdout, 124)
        require(values == expected and tags == stock_tags, f"{mode}: byte/scratch or tag order differs")
        (work/(mode+"-values")).write_bytes(values)
        (work/(mode+"-tags")).write_bytes(tags)
        binpath = generated/"target"/mode/"examples/probe"
        p = run_probe("duplicate-"+mode, binpath, 0, tie_tape)
        values, tags = observer_streams(p.stdout, 1)
        require(values == tie_expected and tags == tie_tags, f"duplicate {mode}: pinned tag order differs")
        (work/("duplicate-"+mode+"-tags")).write_bytes(tags)

    mutant = probe("fallback-tie-swap-mutant", tie_swap, True, input_tape=tie_tape)
    values, mutant_tags = observer_streams(mutant.stdout, 1)
    mutant_order = [int(tag) for tag in mutant_tags.split()[1:]]
    delta = [i for i, (a,b) in enumerate(zip(tie_order, mutant_order)) if a != b]
    require(values == tie_expected and len(mutant_order) == len(tie_order) and len(delta) == 2
            and delta[1] == delta[0]+1 and tie_keys[tie_order[delta[0]]] == tie_keys[tie_order[delta[1]]]
            and [mutant_order[i] for i in delta] == [tie_order[i] for i in reversed(delta)],
            "permutation mutation must swap only equal keys without changing byte/scratch output")
    (work/"duplicate-mutant-tags").write_bytes(mutant_tags)
    wrong, _ = observer_streams(probe("fallback-mutant", fallback, True).stdout, 124)
    rows = [i for i, (a,b) in enumerate(zip(wrong.splitlines(), expected.splitlines()), 1) if a != b]
    require(len(wrong.splitlines()) == 124 and rows == [122], "wrong fallback witness")
    p = probe("scratch-mutant", scratch, True, code=101)
    require(b"assertion `left == right` failed" in p.stderr and b"left: [24]" in p.stderr
            and b"right: [99]" in p.stderr, "expected retained scratch poison witness")
    p = probe("detach-mutant", detach, True, code=101)
    require(b"returned scratch lost caller backing" in p.stderr,
            "expected rejection of detached scratch with matching length, capacity and contents")
    p = probe("key-123-detach-mutant", key_detach, True, code=101)
    require(b"lost backing identity" in p.stderr and b"left: 123" in p.stderr
            and b"right: 132" in p.stderr, "expected rejection of same-content detached key at slot 123")
    result = {"upstream": PIN, "compiler_sha256": sha(compiler.read_bytes()), "files": BLOBS,
              "toolchains": {"go": "1.26.3 linux/amd64", "rust": "1.93.1 x86_64-unknown-linux-gnu"},
              "native_profiles": ["debug", "release"], "cases": 124, "inputs_sha256": sha(tape),
               "outputs_sha256": sha(expected), "fallback_mutation_rows": rows,
              "pinned_tag_order_sha256": sha(stock_tags),
              "duplicate_fallback": {"cases": 1, "inputs_sha256": sha(tie_tape),
                  "outputs_sha256": sha(tie_expected), "pinned_tags_sha256": sha(tie_tags),
                  "swapped_ties_sha256": sha(mutant_tags), "swapped_positions_zero_based": delta},
              "fallback_mutated_sha256": sha(wrong), "scratch_mutation": "retained [24] in live scratch",
               "sorter_manifest": {"byte_only": byte_modes, "mixed": mixed_modes},
              "explicit_mixed_output": expected_mixed.decode().strip(),
              "detached_stock_and_helper": "4 in Go and both Rust profiles",
               "scratch_detach_mutation": "returned scratch lost caller backing",
              "key_detach_mutation": "slot 123 fails to change through detached key (123 vs 132)",
              "original_package_tests": "not run", "refusals": refusals, "order_refusals": order_refusals}
    (work/"result.json").write_text(json.dumps(result, indent=2)+"\n")
    print(json.dumps(result))

if __name__ == "__main__":
    main()
