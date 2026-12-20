#!/usr/bin/env python3
"""Verify actual native Go / emitted Rust reusable worker jobs. No timing claim."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
DATA = ROOT / "internal/compiler/testdata/fixed-cpu-pool"
ORIGINAL = {
    "recurrence": "cf2a42161c0fb44b4b4cd6bc7d5bdea8c7f466c91cd7255253e6107989e39670",
    "parity": "b97f0f98d22d6adc2603b2908563a21c667ec87e242942fcb9b863f7a74fabb5",
}
GO_ENV = {
    "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOOS": "linux",
    "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOFLAGS": "",
    "GOEXPERIMENT": "", "GOCOMPILEDEBUG": "", "GOMAXPROCS": "4",
    "GOTELEMETRY": "off", "GOPROXY": "off", "GOSUMDB": "off",
}
MOD = "example.invalid/fixedcpupool"
REPEATS = 32
MASK = (1 << 64) - 1


def sha(data):
    return hashlib.sha256(data).hexdigest()


def run(argv, env, *, where=None, status=0, timeout=120):
    p = subprocess.run(argv, cwd=where, env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=timeout)
    assert p.returncode == status, (argv, p.returncode, p.stdout, p.stderr)
    return p


def replace(source, old, new):
    assert source.count(old) == 1, old
    return source.replace(old, new, 1)


def checked_source(base, name):
    raw = (DATA / (name + ".go.in")).read_bytes()
    assert sha(raw) == base
    return raw.decode()


def module(folder, source):
    folder.mkdir(parents=True)
    (folder / "go.mod").write_text(f"module {MOD}\n\ngo 1.26.3\n")
    (folder / "worker.go").write_text(source)
    return folder


def translate(compiler, source, target, env, *, status=0):
    assert not os.path.lexists(target), ("translation target already exists", target)
    result = run(
        [compiler, "translate", "--source", source, "--package", ".", "--tests", "omit",
         "--postprocess", "none", "--out", target],
        env, status=status,
    )
    if status != 0:
        assert not os.path.lexists(target), ("refusal published a path", target)
    return result


def compare_tree(folder):
    return {p.relative_to(folder).as_posix(): sha(p.read_bytes())
            for p in folder.rglob("*") if p.is_file()}


def model(kernel, seed):
    if kernel == "recurrence":
        x = (seed + 1) & MASK
        for i in range(7):
            x = ((x*5 + i + 1) & MASK) ^ (x >> 1)
        return x | 1
    a, b = (seed + 11) & MASK, 1
    for i in range(5):
        b = ((b + a) if (seed ^ i)&1 == 0 else b*3+1) & MASK
        a = ((a + i) & MASK) ^ (a >> 2)
    return ((b << 1) & MASK) | 1


def transcript(values):
    return (str(len(values)) + ":" + ",".join(map(str, values)) + "\n").encode() * REPEATS


def original_driver(entry):
    return f'''package main
import ("fmt"; p "{MOD}")
func main() {{
    for range {REPEATS} {{
        v := p.{entry}()
        fmt.Printf("%d:", len(v))
        for i, n := range v {{
            if i != 0 {{ fmt.Print(",") }}
            fmt.Print(n)
        }}
        fmt.Println()
    }}
}}
'''


def rust_driver(entry):
    symbol = hashlib.sha256(MOD.encode()).hexdigest()[:16]
    return f'''fn main() {{
    for _ in 0..{REPEATS} {{
        let v = go2rust_output::p_{symbol}::g_{entry}();
        print!("{{}}:", v.len());
        for (i, n) in v.into_iter().enumerate() {{
            if i != 0 {{ print!(","); }}
            print!("{{n}}");
        }}
        println!();
    }}
}}
'''


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path, help="exact built go2rust compiler")
    ap.add_argument("--before", type=Path, help="optional built pre-adapter compiler")
    ap.add_argument("--receipt", type=Path, help="optional new JSON receipt path")
    ap.add_argument("--allow-go-cache-prog", action="store_true",
                    help="explicitly authorize inherited GOCACHEPROG execution by Go")
    args = ap.parse_args()
    if not __debug__:
        raise SystemExit("run without Python -O")
    compiler = args.compiler.resolve(strict=True)
    before = args.before.resolve(strict=True) if args.before else None
    if args.receipt:
        assert not args.receipt.exists() and not args.receipt.is_symlink()

    gov = os.environ.copy()
    custom_cache = bool(gov.get("GOCACHEPROG"))
    if custom_cache and not args.allow_go_cache_prog:
        ap.error("GOCACHEPROG executes a separate program; unset it or explicitly pass --allow-go-cache-prog")
    gov.update(GO_ENV)
    go_version = run(["go", "version"], gov).stdout.decode().strip()
    rust_version = run(["rustc", "--version"], gov).stdout.decode().strip()
    assert go_version == "go version go1.26.3 linux/amd64", go_version
    assert rust_version.split()[1] == "1.93.1", rust_version
    sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], gov).stdout.strip())) / "bin"

    recurrence = checked_source(ORIGINAL["recurrence"], "recurrence")
    parity = checked_source(ORIGINAL["parity"], "parity")
    renamed = replace(parity, "func Run()", "func Gather()")
    renamed = replace(renamed, 'import "sync"', 'import stdsync "sync"')
    renamed = replace(renamed, "sync.WaitGroup", "stdsync.WaitGroup")
    renamed = replace(renamed, "batch*jobsPerBatch + k", "(k + (jobsPerBatch * batch))")
    renamed = replace(
        renamed, "result{id: id, value: work(uint64(id))}",
        "result{value: work(uint64(id)), id: id}",
    )
    idle = replace(recurrence, "jobsPerBatch = 3", "jobsPerBatch = 0")
    one = replace(replace(parity, "workers      = 2", "workers      = 1"),
                  "batches      = 2", "batches      = 1")
    one = replace(one, "jobsPerBatch = 3", "jobsPerBatch = 1")
    one_worker_batches = replace(parity, "workers      = 2", "workers      = 1")
    multi = replace(recurrence, "workers      = 2", "workers      = 4")
    multi = replace(multi, "batches      = 2", "batches      = 8")
    multi = replace(multi, "make(chan int, jobsPerBatch)", "make(chan int, jobsPerBatch+1)")
    multi = replace(multi, "make(chan result, jobsPerBatch)", "make(chan result, jobsPerBatch+2)")
    positives = {
        "recurrence": (recurrence, "recurrence", "Run", 6),
        "parity": (parity, "parity", "Run", 6),
        "renamed-parity": (renamed, "parity", "Gather", 6),
        "idle-close-and-join": (idle, "recurrence", "Run", 0),
        "one-worker-one-phase-one-job": (one, "parity", "Run", 1),
        "one-worker-two-batched-phases": (one_worker_batches, "parity", "Run", 6),
        "four-workers-eight-phases": (multi, "recurrence", "Run", 24),
    }
    # Cross-check independent model against the precomputed proof witnesses.
    model_lines = (DATA / "expected-model.tsv").read_text().strip().splitlines()
    for key in ("recurrence", "parity"):
        line = [r for r in model_lines if r.startswith(key + "\t")]
        assert len(line) == 1
        assert list(map(int, line[0].split("\t")[1:])) == [model(key, i) for i in range(6)]

    recipes = json.loads((DATA / "mutants.json").read_bytes())
    assert recipes["base"] == "recurrence.go.in"
    assert recipes["base_sha256"] == ORIGINAL["recurrence"] and len(recipes["mutants"]) == 12
    negatives = {}
    for m in recipes["mutants"]:
        text = replace(recurrence, m["old"], m["new"])
        assert sha(text.encode()) == m["mutated_sha256"]
        negatives[m["case"]] = text
    negatives["public-constant"] = replace(recurrence, "const (", "const Public = 2\nconst (")
    negatives["public-record"] = replace(recurrence, "type result struct", "type Result struct")
    for old, new in (
        ("results chan<- result", "results chan<- Result"),
        ("results <- result{", "results <- Result{"),
        ("make(chan result,", "make(chan Result,"),
    ):
        negatives["public-record"] = replace(negatives["public-record"], old, new)
    negatives["large-value-expression"] = replace(
        recurrence, "return x | 1", "return x | (0" + " | 0"*520 + ")",
    )
    negatives["large-static-shift-expression"] = replace(
        recurrence, "x >> 1", "x >> (1" + " + 0"*520 + ")",
    )
    negatives["over-total-work-budget"] = replace(
        replace(recurrence, "jobsPerBatch = 3", "jobsPerBatch = 128"),
        "range 7 {", "range 1024 {",
    )

    with tempfile.TemporaryDirectory(prefix="go2rust-fixed-cpu-pool-") as td:
        temp = Path(td)
        tools, home = temp / "tools", temp / "home"
        tools.mkdir()
        home.mkdir()
        for binary in ("cargo", "rustc", "rustdoc"):
            (tools / binary).symlink_to((sysroot / binary).resolve(strict=True))
        for binary in ("cc", "gcc", "as", "ar", "ld"):
            system = shutil.which(binary)
            assert system is not None, binary
            (tools / binary).symlink_to(Path(system).resolve(strict=True))
        rust_env = {
            "PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
            "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
            "RUSTFLAGS": "-Awarnings",
        }
        assert shutil.which("go", path=rust_env["PATH"]) is None
        evidence = {
            "scope": "native-value-only reusable worker pool, no throughput comparison",
            "compiler_sha256": sha(compiler.read_bytes()),
            "before_sha256": sha(before.read_bytes()) if before else None,
            "go_version": go_version, "rust_version": rust_version,
            "rust_go_free": True, "repeats_per_binary": REPEATS,
            "custom_go_cache_program": custom_cache,
            "positives": {}, "refusals": {},
        }
        for key, (text, kernel, entry, n) in positives.items():
            folder = temp / key
            src = module(folder / "go", text)
            crate, go_bin = folder / "rust", folder / "go-probe"
            translate(compiler, src, crate, gov)
            first = compare_tree(crate)
            entries = json.loads((crate / "go2rust-manifest.json").read_text())["files"]
            assert entries == [{"go": "worker.go", "rust": "src/ported/worker.rs",
                                "package": MOD, "role": "production", "sha256": sha(text.encode())}]
            leaf = (crate / "src/ported/worker.rs").read_text()
            spawn = "std::thread::Builder::new().spawn_scoped(_g_scope,"
            failure = 'if let Err(_g_err) = _g_spawn {\n                _g_jobs.close();\n                panic!('
            assert leaf.count("std::thread::scope(") == leaf.count(spawn) == leaf.count(failure) == 1
            assert leaf.index(spawn) < leaf.index(failure) < leaf.index("for _g_batch")
            assert leaf.index("for _g_batch") < leaf.index("_g_results.recv()") < leaf.rindex("_g_jobs.close()")
            assert leaf.count("_g_jobs.close()") == 2
            assert "g_work(_g_id as u64)" in leaf and "pub fn g_work(" in leaf
            assert "fn g_worker(" not in leaf and f"pub fn g_{entry}() -> [u64; {n}]" in leaf
            runtime = ROOT / "internal/compiler/runtime"
            base = (runtime / "native_worker_queue.rs").read_bytes()
            batch = key not in {"idle-close-and-join", "one-worker-one-phase-one-job"}
            if key.startswith("one-worker-"):
                assert "for _ in 0usize..1 {" in leaf
            if key == "four-workers-eight-phases":
                assert "for _ in 0usize..4 {" in leaf
            if batch:
                assert leaf.count("_g_jobs.enqueue_fixed_cpu_range(") == 1
                assert leaf.index("for _g_batch") < leaf.index("_g_jobs.enqueue_fixed_cpu_range(") < leaf.index("_g_results.recv()")
                assert "_g_jobs.send_with_proved_room(" not in leaf
                base += (runtime / "fixed_cpu_range_enqueue.rs").read_bytes()
            else:
                assert "_g_jobs.enqueue_fixed_cpu_range(" not in leaf
                assert "_g_jobs.send_with_proved_room(" in leaf
            assert (crate / "src/go_worker_queue.rs").read_bytes() == base, "unexpected checked queue runtime"

            if key in ORIGINAL:
                repeat = folder / "repeat"
                translate(compiler, src, repeat, gov)
                assert compare_tree(repeat) == first
                shutil.rmtree(repeat)
                if before:
                    out_before = folder / "before"
                    old = translate(before, src, out_before, gov, status=2)
                    assert b"unsupported import sync" in old.stderr
            go_main = src / "cmd" / "probe"
            go_main.mkdir(parents=True)
            (go_main / "main.go").write_text(original_driver(entry))
            run(["go", "build", "-p", "1", "-buildvcs=false", "-o", go_bin, "./cmd/probe"], gov, where=src)
            go_result = run([go_bin], gov, where=folder, timeout=20)
            expected = transcript([model(kernel, i) for i in range(n)])
            assert go_result.stdout == expected and go_result.stderr == b""
            shutil.rmtree(src)  # Native Rust must not require the Go source or executable.

            rust_main = crate / "src" / "bin"
            rust_main.mkdir()
            (rust_main / "probe.rs").write_text(rust_driver(entry))
            row = {"manifest_source_sha256": sha(text.encode()), "generated_sha256": first,
                   "output_sha256": sha(expected), "go_binary_sha256": sha(go_bin.read_bytes()),
                   "jobs_per_call": n, "batched_input": batch, "native_status": {"go": go_result.returncode}, "rust": {}}
            for profile in ("debug", "release"):
                extra = ["--release"] if profile == "release" else []
                run([tools / "cargo", "build", "--offline", "--locked", "--quiet",
                     "--bin", "probe", *extra], rust_env, where=crate)
                exe = crate / "target" / profile / "probe"
                result = run([exe], rust_env, where=folder, timeout=20)
                assert result.stdout == expected and result.stderr == b""
                row["native_status"][profile] = result.returncode
                row["rust"][profile] = sha(exe.read_bytes())
            evidence["positives"][key] = row
            shutil.rmtree(crate / "target")
        for key, mut in negatives.items():
            base = temp / ("reject-" + key)
            src, out = module(base / "go", mut), base / "must-not-publish"
            result = translate(compiler, src, out, gov, status=2)
            # These inputs are syntactically/semantically valid Go; exercise
            # actual translation refusal, not a parse/type mismatch or timeout.
            # They are never executed (some deadlock or panic in Go).
            assert b"unsupported import sync" in result.stderr, (key, result.stderr)
            evidence["refusals"][key] = {"source_sha256": sha(mut.encode()), "status": 2}
        profile_src = module(temp / "bad-profile" / "go", recurrence)
        profile_out = temp / "bad-profile" / "must-not-publish"
        bad = translate(compiler, profile_src, profile_out, dict(gov, GOFLAGS="-trimpath"), status=2)
        assert b"fixed CPU worker pool requires stock Go" in bad.stderr
        evidence["refusals"]["non-default-effective-GOFLAGS"] = {"status": 2}
        if args.receipt:
            with args.receipt.open("x") as f:
                json.dump(evidence, f, indent=2, sort_keys=True)
                f.write("\n")
    print(f"fixed reusable CPU pool: {len(positives)} actual Go/Rust workloads, "
          f"{len(negatives)+1} atomic refusals; Rust debug/release without Go")


if __name__ == "__main__":
    main()
