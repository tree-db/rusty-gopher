#!/usr/bin/env python3
"""Replay static numeric calls: GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
LESSONS = {
    "number-parsing": ("63716370acb7e7d1e8814f43a7823e24a522ede8",
                       "75ada008e5d6cb389050ddeadb56a5465becd62da26a40a928fb301e27e3598e"),
    "constants": ("99370e564cecfa790211ff6c9d2bb1bbf461995d",
                  "d3b6ade3b908390119d598380867844f91805992b2b8285ba52043ac8cecf050"),
}
NUMBERS = b'1.234\n123\n456\n789\n135\nstrconv.Atoi: parsing "wat": invalid syntax\n'
FLOATS = [
    '"0x1." + "fp+2"', '"-0"', '"0x1p-1074"', '"NaN"', '"-Inf"', '"1e999"',
]
SINS = ["500000000", "-500000000", "0", "1e300"]


def program(body, imports='"fmt"; "strconv"', extras=""):
    return ("package main\nimport (" + imports + ")\nfunc main(){\n" + body + "\n}\n" + extras + "\n").encode()


def run(args, cwd, env, code=0):
    result = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=60)
    assert result.returncode == code, (args, result.returncode, result.stdout, result.stderr)
    return result


def main():
    if not __debug__ or len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    compiler, upstream = (Path(s).resolve(strict=True) for s in sys.argv[1:3])
    evidence = Path(sys.argv[3]).resolve() if len(sys.argv) == 4 else None
    if evidence is not None:
        evidence.mkdir()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0", GOTOOLCHAIN="local", GOPROXY="off",
               GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="1")
    for k in ("GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(k, None)
    bridge = env.pop("RG_LITERAL_NUMERIC_GOCACHEPROG", None)
    if bridge:
        env["GOCACHEPROG"] = bridge

    go = Path(shutil.which("go")).resolve(strict=True)
    headers = []
    checkout = (upstream / ".git").exists()
    if checkout:
        assert run(["git", "rev-parse", "HEAD"], upstream, env).stdout.strip().decode() == PIN
    positives = {}
    for lesson, (blob, sha) in LESSONS.items():
        rel = f"examples/{lesson}/{lesson}.go"
        src = (upstream / rel).read_bytes()
        assert hashlib.sha256(src).hexdigest() == sha
        assert hashlib.sha1(f"blob {len(src)}\0".encode() + src).hexdigest() == blob
        if checkout:
            assert run(["git", "rev-parse", "HEAD:" + rel], upstream, env).stdout.strip().decode() == blob
        positives[lesson] = (f"{lesson}.go", src)
        headers.append((rel, blob, sha))

    tests = [f'p{i}, _ := strconv.ParseFloat({q}, 64); fmt.Println(p{i})' for i, q in enumerate(FLOATS)]
    tests += [f'fmt.Println(math.Sin({x}))' for x in SINS]
    tests += [
        'v, _ := strconv.ParseInt("-0x8000000000000000", 0, 64); fmt.Println(v)',
        'v8, e8 := strconv.ParseInt("500", 10, 8); fmt.Println(v8, e8)',
        'u, _ := strconv.ParseUint("0b1111_1111", 0, 8); fmt.Println(u)',
        'ux, ex := strconv.ParseUint("0xffff_ffff_ffff_fffff", 0, 64); fmt.Println(ux, ex)',
        r'n, raw := strconv.Atoi("no"+"\xff\x00"); fmt.Println(n, raw)',
        'ordered, nilErr := strconv.Atoi("+41"); fmt.Println(ordered, nilErr)',
        '{ raw := errors.New("other binding"); fmt.Println(raw) }; fmt.Println(raw)',
    ]
    positives["edge-cases"] = ("main.go", program("\n".join(tests), '"errors"; "fmt"; "math"; "strconv"'))
    bit_lines = [f'p{i}, _ := strconv.ParseFloat({q},64); fmt.Printf("%016x\\n",math.Float64bits(p{i}))' for i, q in enumerate(FLOATS)]
    bit_lines += [f'fmt.Printf("%016x\\n",math.Float64bits(math.Sin({x})))' for x in SINS]
    negative = {
        "dynamic_parse": (program('fmt.Println(f("12"))', extras='func f(s string) float64 {n,_:=strconv.ParseFloat(s,64);return n}'), "nonlocal selector or field/method"),
        "dynamic_sin": (program('fmt.Println(f(1))', '"fmt"; "math"', 'func f(x float64) float64 {return math.Sin(x)}'), "requires --allow-host-trig"),
        "error_identity": (program('_,e:=strconv.Atoi("bad"); _,ok:=e.(*strconv.NumError); fmt.Println(ok)'), "nonlocal selector or field/method"),
        "error_escape": (program('_,e:=strconv.Atoi("bad"); q:=e; fmt.Println(q)'), "nonlocal selector or field/method"),
        "error_rebind": (program('_,e:=strconv.Atoi("bad"); e=nil; fmt.Println(e)'), "nonlocal selector or field/method"),
        "grouped": (program('n,_:=strconv.Atoi("17"); s:="ab"; fmt.Println(n,(len)(s))'), "parenthesized builtin is not lowered with pinned constant numeric calls"),
        "capacity": (program('n,_:=strconv.Atoi("17"); fmt.Println(n,f("abcd"))',
                             extras='//go:noinline\nfunc f(s string) byte {b:=[]byte(s); b[0]=7; return b[:4][3]}'),
                     "dynamic string-to-byte conversion may expose unmodeled slice capacity"),
    }

    with tempfile.TemporaryDirectory(prefix="literal-numeric-") as d:
        top = Path(d)
        target = dict(GOVERSION="go1.26.3", GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOEXPERIMENT="", GOFLAGS="")
        query = ["env", "-json", *target]
        assert json.loads(run([str(go), *query], top, env).stdout) == target
        meta = run([str(go), "version", "-m", str(compiler)], top, env).stdout.splitlines()
        assert meta[0].split()[-1] == b"go1.26.3"
        assert all(any(line.endswith(b"\t" + x) for line in meta) for x in (b"GOOS=linux", b"GOARCH=amd64", b"GOAMD64=v1"))
        assert not any(b"\tGOEXPERIMENT=" in line and line.split(b"GOEXPERIMENT=", 1)[1] for line in meta)
        assert run(["rustc", "--version"], top, env).stdout.split()[1] == b"1.93.1"
        sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], top, env).stdout.strip())) / "bin"
        tools = top / "tools"
        home = top / "home"
        tools.mkdir()
        home.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysroot / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ld", "ar"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"), CARGO_NET_OFFLINE="true",
                        CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0", CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")

        def source(label, name, raw):
            p = top / label
            p.mkdir()
            (p / "go.mod").write_text(f"module example.invalid/numeric/{label}\n\ngo 1.26.3\n")
            (p / name).write_bytes(raw)
            return p

        def emit(p, out, use_env=env, extra=(), code=0):
            return run([str(compiler), "translate", "--source", str(p), "--package", ".", "--tests", "omit",
                        "--postprocess", "none", "--out", str(out), *extra], p, use_env, code)

        oracle = source("bits-oracle", "main.go", program("\n".join(bit_lines), '"fmt"; "math"; "strconv"'))
        target_bits = run([str(go), "run", "-p", "1", "-buildvcs=false", "."], oracle, env).stdout.decode().splitlines()
        assert len(target_bits) == len(FLOATS) + len(SINS) and all(re.fullmatch("[0-9a-f]{16}", b) for b in target_bits)
        shutil.rmtree(oracle)
        for label, (name, raw) in positives.items():
            p = source(label, name, raw)
            out = top / (label + "-rust")
            outputs = run([str(go), "run", "-p", "1", "-buildvcs=false", "."], p, env)
            assert not outputs.stderr
            if label == "number-parsing":
                assert outputs.stdout == NUMBERS
            if label == "constants":
                assert outputs.stdout.startswith(b"constant\n6e+11\n600000000000\n")
                opt = top / "constants-host"
                emit(p, opt, extra=("--allow-host-trig",))
                assert ".sin()" in (opt / "src/ported/constants.rs").read_text()
                shutil.rmtree(opt)
            emit(p, out)
            m = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(m) == 1 and m[0]["go"] == name and m[0]["sha256"] == hashlib.sha256(raw).hexdigest()
            rs = (out / m[0]["rust"]).read_text()
            assert ".sin()" not in rs and "f64::from_bits(0x" in rs
            if label == "edge-cases":
                assert re.findall(r"f64::from_bits\(0x([0-9a-f]{16})u64\)", rs) == target_bits
            shutil.rmtree(p)
            assert not list(out.rglob("*.go")) and not os.path.lexists(p)
            proof = None if evidence is None else evidence / label
            if proof is not None:
                proof.mkdir()
                (proof / (name + ".in")).write_bytes(raw)
                (proof / "go.stdout").write_bytes(outputs.stdout)
            for profile in ("debug", "release"):
                flags = () if profile == "debug" else ("--release",)
                native = run(["cargo", "run", "--quiet", "--offline", "--locked", *flags], out, rust_env)
                assert native.stdout == outputs.stdout and not native.stderr, (label, profile, native)
                if proof is not None:
                    (proof / (profile + ".stdout")).write_bytes(native.stdout)
                shutil.rmtree(out / "target")
            if proof is not None:
                shutil.copytree(out, proof / "generated")
            shutil.rmtree(out)

        # This proxy handles only the pinned metadata query and delegates
        # actual package loading unchanged. It records the workspace
        # context for an integer-only case, which bypasses the float gate.
        shim = top / "profile-probe"
        shim.mkdir()
        trace = top / "profile-queries.jsonl"
        binary_trace = top / "compiler-queries.jsonl"
        proxy = shim / "go"
        proxy.write_text(
            f"#!{sys.executable}\n"
            "import json, os, subprocess, sys\n"
            f"if sys.argv[1:] == {query!r}:\n"
            "    work = os.environ.get('GOWORK')\n"
            "    updates = json.loads(os.environ.get('RG_LITERAL_TEST_METADATA', '{}'))\n"
            f"    with open({str(trace)!r}, 'a') as f:\n"
            "        print(json.dumps([work, updates]), file=f)\n"
            "    if work != 'off': sys.exit(86)\n"
            f"    doc = {target!r}\n"
            "    doc.update(updates)\n"
            "    print(json.dumps(doc))\n"
            "    sys.exit(0)\n"
            "if sys.argv[1:] == ['version', '-m', '/proc/self/fd/3']:\n"
            "    work = os.environ.get('GOWORK')\n"
            "    override = os.environ.get('RG_LITERAL_TEST_BUILD_EXPERIMENT')\n"
            f"    with open({str(binary_trace)!r}, 'a') as f:\n"
            "        print(json.dumps([work, override]), file=f)\n"
            "    if work != 'off': sys.exit(86)\n"
            f"    r = subprocess.run([{str(go)!r}, *sys.argv[1:]], capture_output=True, pass_fds=(3,))\n"
            "    sys.stdout.buffer.write(r.stdout)\n"
            "    sys.stderr.buffer.write(r.stderr)\n"
            "    if override: sys.stdout.buffer.write(('\\tbuild\\tGOEXPERIMENT=' + override + '\\n').encode())\n"
            "    sys.exit(r.returncode)\n"
            f"os.execv({str(go)!r}, [{str(go)!r}, *sys.argv[1:]])\n"
        )
        proxy.chmod(0o700)
        profile_raw = program('n,_:=strconv.Atoi("7"); fmt.Println(n)')
        p = source("workspace-parser", "main.go", profile_raw)
        outer = top / "go.work"
        outer.write_text("go 1.26.3\nuse ./workspace-parser\n")
        profile_env = dict(env, PATH=str(shim) + os.pathsep + env["PATH"], GOWORK=str(outer))
        out = top / "workspace-rust"
        emit(p, out, use_env=profile_env)
        assert re.search(r"\(7i64\)", (out / "src/ported/main.rs").read_text())
        shutil.rmtree(out)

        # Change only target metadata, never build extra stdlib profiles.
        targets = {"arch-level": {"GOAMD64": "v2"}, "flags": {"GOFLAGS": "-trimpath"},
                   "experiments": {"GOEXPERIMENT": "jsonv2"}}
        for name, updates in targets.items():
            reject_env = dict(profile_env, RG_LITERAL_TEST_METADATA=json.dumps(updates))
            out = top / (name + "-rust")
            reject = json.loads(emit(p, out, use_env=reject_env, code=2).stderr)
            assert reject["code"] == "unsupported" and "nonlocal selector or field/method" in reject["detail"], reject
            assert not os.path.lexists(out)
            if evidence is not None:
                (evidence / (name + "-profile-refusal.json")).write_text(json.dumps(reject, sort_keys=True, indent=2) + "\n")
        reject_env = dict(profile_env, RG_LITERAL_TEST_BUILD_EXPERIMENT="jsonv2")
        out = top / "compiler-experimental-rust"
        reject = json.loads(emit(p, out, use_env=reject_env, code=2).stderr)
        assert reject["code"] == "unsupported" and "nonlocal selector or field/method" in reject["detail"], reject
        assert not os.path.lexists(out)
        checks = [json.loads(v) for v in trace.read_text().splitlines()]
        assert checks == [["off", {}], *[["off", v] for v in targets.values()], ["off", {}]], checks
        checks = [json.loads(v) for v in binary_trace.read_text().splitlines()]
        assert checks == [["off", None], ["off", "jsonv2"]], checks
        if evidence is not None:
            (evidence / "workspace-profile-queries.jsonl").write_bytes(trace.read_bytes())
            (evidence / "compiler-profile-queries.jsonl").write_bytes(binary_trace.read_bytes())
            (evidence / "compiler-experimental-refusal.json").write_text(json.dumps(reject, sort_keys=True, indent=2) + "\n")
        shutil.rmtree(p)

        for label, (raw, expected) in negative.items():
            p = source(label, "main.go", raw)
            out = top / (label + "-rust")
            run([str(go), "build", "-p", "1", "-buildvcs=false", "-o", str(p / "valid-go"), "."], p, env)
            reject = json.loads(emit(p, out, code=2).stderr)
            assert reject["code"] == "unsupported" and reject["path"] == "main.go" and expected in reject["detail"], (label, reject)
            assert not os.path.lexists(out)
            if evidence is not None:
                (evidence / (label + "-refusal.json")).write_text(json.dumps(reject, sort_keys=True, indent=2) + "\n")
            shutil.rmtree(p)
        if evidence is not None:
            (evidence / "receipt.json").write_text(json.dumps({
                "compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest(), "go_version": "go1.26.3",
                "profile": "linux/amd64/v1", "rust_version": "1.93.1", "source_commit": PIN, "source_pins": headers,
                "binary64_oracle_bits": target_bits, "native_profiles": ["debug", "release"],
            }, indent=2, sort_keys=True) + "\n")
    print("PASS: unchanged Number Parsing + Constants, numeric edges and Go oracle bits, closed errors, workspace mirror and 11 atomic controls")


if __name__ == "__main__":
    main()
