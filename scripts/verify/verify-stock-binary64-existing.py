#!/usr/bin/env python3
"""Replay the original stock Remainder Example and separately audit five emitted binary64 operations."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import signal
import stat
import sys
import tempfile
import time

if not __debug__:
    raise SystemExit("native binary64 verification requires assertions")

HERE = Path(__file__).resolve().parent
HELPER = HERE / "verify-stock-append-float.py"
HELPER_PINS = {
    "private-replay-sessions.py": "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6",
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "verify-stock-append-float.py": "0f793f3d2867053edefdf8c53ea47433a4529fba08a519a8bbf409d470be99fa",
    "verify-stock-immediate-fresh-receiver.py": "9507669c772c0201b00a08506b61579b58c9701664a4c416ebbed833394a5889",
    "verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}
PROFILE = "go1.26.3-linux-amd64-v1-heap"
GOREV = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ROOT = "ExampleRemainder"
ORIGINAL = "src/math/example_test.go"
PINS = {
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    "src/math/abs.go": "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96",
    "src/math/bits.go": "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
    "src/math/const.go": "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
    "src/math/copysign.go": "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda",
    "src/math/dim.go": "d9861a32bf027b42a280c161ef764794c8437ec028706e8db316bcf56cd023e0",
    "src/math/dim_amd64.s": "5569939ae83d71a6edd1503908f46b4480d7cca4069a59a9eb620ded1d724e90",
    "src/math/dim_asm.go": "15b346a46f5926bb90b54de6c6c3de73c55b4ad462ab69ed168f23ae1c1470f0",
    "src/math/example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
    "src/math/frexp.go": "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7",
    "src/math/hypot.go": "0118c2cfefb7f3085b6267439fff271843a06eed5445289c260b504c4954d6ed",
    "src/math/hypot_amd64.s": "47046a6828e174a9b0d6fa4607d64602215123f2304b1592fd28635722ae5bf6",
    "src/math/hypot_asm.go": "bb10755f29d0625ee52cbe056320a5fbc9a819f5b6e6f9462259cc9cd28bb96e",
    "src/math/ldexp.go": "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4",
    "src/math/mod.go": "2ee912a367bbaeab29dbcf76f1112804b7eb543e8838e76bf869aab7eb5157d2",
    "src/math/nextafter.go": "f52cd1442fadfca48ff5f3ea8620293655180486e3ad1f88288568c797f29e15",
    "src/math/remainder.go": "b86740c9a71e4144feec5e728c13f18b157744151d55eeaada90c9c9f26cefef",
    "src/math/signbit.go": "4680ea79d079fdf40773678c72027558ba6af61d649fe51e73d1214bb905783f",
    "src/math/stubs.go": "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015",
    "src/math/unsafe.go": "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
}
OPS = (("Minimum", "Min"), ("Maximum", "Max"), ("Length", "Hypot"),
       ("Neighbor", "Nextafter"), ("Remainder", "Remainder"))
STUB = b"package math\n"
RUSTC_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
GRID_BASE = (0, 1, 2, 3, 5, 7, 0x000fffffffffffff, 0x0010000000000000,
             0x001fffffffffffff, 0x0020000000000000, 0x3fe0000000000000,
             0x3ff0000000000000, 0x3ff0000000000001, 0x4008000000000000,
             0x4014000000000000, 0x7fdfffffffffffff, 0x7fefffffffffffff,
             0x7ff0000000000000, 0x7ff0000000000001, 0x7ff8000000000001, 0x7ff8000000000102)


def sha(data):
    return hashlib.sha256(data).hexdigest()


for _name, _sha in HELPER_PINS.items():
    _path = HERE / _name
    assert not _path.is_symlink() and _path.is_file() and _path.stat().st_nlink == 1
    assert sha(_path.read_bytes()) == _sha
base = runpy.run_path(str(HELPER))
LegacyCapture, pin, snapshot, restore = (base[n] for n in ("Capture", "pin", "snapshot", "restore"))
linked_test = base["linked_test"]
custody = runpy.run_path(str(HERE / "private-replay-sessions.py"))
ProcessSessions = custody["ProcessSessions"]
CHILD_SESSIONS_REAPED = custody["CHILD_SESSIONS_REAPED"]


class Capture(LegacyCapture):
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


def require_root(files, module, source, examples):
    manifest = json.loads(files["go2rust-manifest.json",])
    leaf = "example_test.go" if examples else "carrier.go"
    variant = module + "_test [" + module + ".test]" if examples else module
    items = {r["go"]: r for r in manifest["files"]}
    assert set(items) == ({"stock.go", leaf} if examples else {leaf})
    assert manifest.get("test_only_packages", []) == ([variant] if examples else [])
    rust = Path("src/ported", leaf.removesuffix(".go") + ".rs")
    assert items[leaf] == dict(go=leaf, rust=rust.as_posix(), package=variant,
                               role="test" if examples else "production", sha256=sha(source))
    group_key, unit = "p_" + sha(variant.encode())[:16], "f_" + sha(leaf.encode())[:16]
    group = Path("src/groups", group_key, "mod.rs")
    directive = f'#[path="../../ported/{rust.name}"] mod {unit};'.encode()
    assert sum(line.endswith(directive) for line in files[group.parts].splitlines()) == 1
    root = files["src", "lib.rs"]
    assert root.count(f'#[path="groups/{group_key}/mod.rs"] pub mod {group_key};'.encode()) == 1
    leaf_text = files[rust.parts]
    assert leaf_text.startswith(b"// Generated by go2rust. Do not edit.\n")
    assert leaf_text.count(b"f64::from_bits(0x7ff8000000000001u64)") == (1 if examples else len(OPS))
    required = {Path("src/lib.rs"), group, rust}
    alias = {group.parent / "../.." / rust.relative_to("src"): rust}
    if examples:
        assert items["stock.go"]["sha256"] == sha(STUB)
        stock_key = "p_" + sha(module.encode())[:16]
        stock_group, stock_rust = Path("src/groups", stock_key, "mod.rs"), Path("src/ported/stock.rs")
        required.update((Path("src/go_example.rs"), stock_group, stock_rust))
        alias[stock_group.parent / "../../ported/stock.rs"] = stock_rust
        sel = json.loads(files["go2rust-test-selection.json",])["roots"]
        assert [(x["name"], x["go"]) for x in sel if x["selected"]] == [(ROOT, leaf)]
        assert leaf_text.count(b"crate::go_example::run(|| {") == 1
        [golden] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", leaf_text)
        assert bytes(int(x) for x in golden.split(b",") if x.strip()) == b"10.0"
        assert b"r=r%(y+y)" in leaf_text
    else:
        for name, _ in OPS:
            assert f"pub fn g_{name}(".encode() in leaf_text
            assert f"g_{name}".encode() in files[group.parts]
    return group_key, unit, required, alias


def direct_dep_rule(raw, dep_path):
    # An explicit --emit=dep-info=PATH gets its own rule in rustc 1.93.1.
    # The rlib rule may instead name the default crate artifact (no -o).
    assert dep_path.is_absolute() and dep_path.suffix == ".d"
    prefix = str(dep_path) + ": "
    rules = [x.removeprefix(prefix) for x in raw.decode().replace("\\\n", " ").splitlines()
             if x.startswith(prefix)]
    assert len(rules) == 1 and rules[0].strip(), "missing/ambiguous explicit rustc dep-info target"
    return rules[0]


def direct_deps(raw, dep_path, crate, frozen, required, aliases):
    rule = direct_dep_rule(raw, dep_path)
    linked = {}
    for token in shlex.split(rule):
        item = Path(token)
        relative = item.relative_to(crate) if item.is_absolute() else item
        mapped = aliases.get(relative, relative)
        assert mapped.parts in frozen and mapped not in linked and item.suffix == ".rs"
        assert (crate / relative).resolve(strict=True) == crate / mapped
        assert pin(crate / mapped) == frozen[mapped.parts]
        linked[mapped] = sha(frozen[mapped.parts])
    assert required <= linked.keys()
    return {p.as_posix(): h for p, h in linked.items()}


def linked_rlib_sha(path):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as file:
        before = os.fstat(file.fileno())
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 8 < before.st_size <= 16 * 1024 * 1024
        assert file.read(8) == b"!<arch>\n"
        file.seek(0)
        digest = hashlib.file_digest(file, "sha256").hexdigest()
        after = os.fstat(file.fileno())
        assert (before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns) == (
            after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns)
        return digest


def write_json(capture, path, body):
    capture.keep(path, (json.dumps(body, indent=2, sort_keys=True) + "\n").encode())


def create_input(root, module, rows):
    root.mkdir(mode=0o700)
    (root / "go.mod").write_text("module " + module + "\n\ngo 1.26.3\n")
    for name, raw in rows.items():
        (root / name).write_bytes(raw)


def stock_environment(cap, work, evidence):
    clean = dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"), LC_ALL="C", TZ="UTC")
    host = clean | {"PATH": os.environ["PATH"]}
    go, git = (shutil.which(n, path=host["PATH"]) for n in ("go", "git"))
    assert go and git
    go_env = host | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
                         GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                         GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2",
                         GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "go-modcache"))
    clean_run = clean | {"PATH": str(work / "empty")}
    assert cap.run([go, "version"], work, go_env, evidence / "go-version") == (
        b"go version go1.26.3 linux/amd64\n", b"")
    gout, err = cap.run([go, "env", "GOROOT"], work, go_env, evidence / "go-root")
    assert not err
    stock = Path(gout.decode().strip()).resolve(strict=True)
    sysroot = Path(os.environ.get("RUSTUP_HOME", str(Path(os.environ["HOME"]) / ".rustup"))) / "toolchains" / "1.93.1-x86_64-unknown-linux-gnu"
    sysroot = sysroot.resolve(strict=True)
    for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "ar", "as", "ld"):
        real = sysroot / "bin" / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name, path=host["PATH"])
        assert real and os.access(real, os.X_OK)
        (work / "tools" / name).symlink_to(Path(real).resolve(strict=True))
    rust = clean | dict(PATH=str(work / "tools"), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
    assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=clean_run["PATH"])
    with (sysroot / "bin/rustc").open("rb") as file:
        assert hashlib.file_digest(file, "sha256").hexdigest() == RUSTC_SHA
    for name in ("cargo", "rustc"):
        out, err = cap.run([work / "tools" / name, "--version"], work, rust, evidence / (name + "-version"))
        assert not err and out.startswith((name + " 1.93.1 ").encode())
    identity = [cap.run([git, "--no-replace-objects", "rev-parse", name], HERE.parents[1],
                        host, evidence / tag)[0].decode().strip()
                for name, tag in (("HEAD", "head"), ("HEAD^{tree}", "tree"))]
    assert os.environ.get("GITHUB_SHA", identity[0]) == identity[0]
    return go, go_env, stock, rust, clean_run, identity


def bits_rows():
    carriers = tuple(b | sign for b in GRID_BASE for sign in (0, 1 << 63))
    rows = [(a, b) for a in carriers for b in carriers]
    mask = (1 << 64) - 1
    x = 0xA0761D6478BD642F
    def sample():
        nonlocal x
        x ^= (x << 13) & mask
        x ^= x >> 7
        x ^= (x << 17) & mask
        return x
    rows.extend((sample(), sample()) for _ in range(128))
    assert len(rows) == 1892
    return rows, "".join(f"{x:016x} {y:016x}\n" for x, y in rows).encode()


def qualify(opt, sessions):
    compiler, evidence = opt.binary.resolve(strict=True), opt.evidence.absolute()
    with compiler.open("rb") as file:
        assert hashlib.file_digest(file, "sha256").hexdigest() == opt.compiler_sha
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-binary64-") as tmp:
        work = Path(tmp).resolve()
        cap = Capture(work, sessions)
        for name in ("home", "tmp", "tools", "empty"):
            (work / name).mkdir(mode=0o700)
        go, go_env, stock, rust, clean, identity = stock_environment(cap, work, evidence)
        sourced = {n: pin(stock / n, h) for n, h in PINS.items()}
        for n, raw in sourced.items():
            cap.keep(evidence / ("stock-" + Path(n).name + ".source"), raw)
        original = sourced[ORIGINAL]
        [body] = re.findall(rb"(?m)^func ExampleRemainder\(\) \{\n(.*?)^\}$", original, re.S)
        assert body.endswith(b"\t// Output: 10.0\n")
        proof = evidence / "original"
        proof.mkdir(mode=0o700)
        stock_exe = work / "stock-math-native"
        cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1", "-c",
                 "-o", stock_exe, "math"], work, go_env, proof / "go-build")
        stdout, stderr = cap.run([stock_exe, "-test.run", "^" + ROOT + "$", "-test.v", "-test.count=1"],
                                 work, clean, proof / "go")
        assert not stderr and re.findall(rb"(?m)^=== RUN   (\w+)$", stdout) == [ROOT.encode()]
        assert re.findall(rb"(?m)^--- PASS: (\w+) ", stdout) == [ROOT.encode()]
        stock_exe.unlink()

        authored = evidence / "authored"
        authored.mkdir(mode=0o700)
        rows, grid = bits_rows()
        cap.keep(authored / "inputs.tsv", grid)
        carrier = ("package bridge\n\nimport \"math\"\n\n" +
                   "".join(f"func {public}(x, y float64) float64 {{ return math.{op}(x, y) }}\n"
                           for public, op in OPS)).encode()
        # The positive Go numerical oracle calls the untouched stock package,
        # not a rewritten isolated implementation or a copy of the Rust body.
        go_code = ("package main\nimport (\"bufio\";\"fmt\";\"math\";\"os\")\n"
                   "func main(){s:=bufio.NewReader(os.Stdin);for{var a,b uint64;"
                   "if n,e:=fmt.Fscanf(s,\"%x %x\\n\",&a,&b);e!=nil||n!=2{break};"
                   "x,y:=math.Float64frombits(a),math.Float64frombits(b);"
                   "fmt.Printf(\"%016x %016x"+ " %016x"*len(OPS) +"\\n\",a,b," +
                   ",".join(f"math.Float64bits(math.{op}(x,y))" for _, op in OPS) + ")}}\n").encode()
        g = work / "raw.go"
        g.write_bytes(go_code)
        cap.keep(authored / "raw.go.source", go_code)
        cap.keep(authored / "carrier.go.source", carrier)
        native = work / "raw-stock"
        cap.run([go, "build", "-p=1", "-buildvcs=false", "-o", native, g], work, go_env, authored / "go-build")
        # Use the helper's bounded capture without shell input redirection.
        # The rows file is an ordinary, digest-checked positional source for all profiles.
        expected = bytecode_replay(cap, work, authored, native, clean, grid, "stock-go")
        assert len(expected.splitlines()) == len(rows)
        for line, (a, b) in zip(expected.splitlines(), rows):
            cols = line.split()
            assert len(cols) == 7 and all(re.fullmatch(rb"[0-9a-f]{16}", col) for col in cols)
            assert (int(cols[0], 16), int(cols[1], 16)) == (a, b)
        native.unlink()
        g.unlink()

        frozen = {}
        for mode, module, files in (
            ("original", "example.invalid/stock-binary64-original", {"stock.go": STUB, "example_test.go": original}),
            ("authored", "example.invalid/stock-binary64-direct", {"carrier.go": carrier}),
        ):
            src, gen, rows_out = work / (mode + "-source"), work / (mode + "-emitted"), evidence / mode
            create_input(src, module, files)
            select = ["--tests", "examples", "--example-root", ROOT] if mode == "original" else ["--tests", "omit"]
            cap.run([compiler, "translate", "--source", src, "--package", ".", *select,
                     "--append-profile", PROFILE, "--rust-layout", "legacy", "--postprocess", "none",
                     "--out", gen], work, go_env, rows_out / "translate")
            body = snapshot(gen)
            restore(rows_out / "generated", body)
            assert snapshot(rows_out / "generated") == body
            frozen[mode] = body, require_root(body, module, original if mode == "original" else carrier, mode == "original")
            for name, raw in files.items():
                assert pin(src / name, sha(raw)) == raw
            shutil.rmtree(src)
            shutil.rmtree(gen)
        for d in ("go-cache", "go-modcache"):
            if (work / d).exists():
                shutil.rmtree(work / d)

        for profile in ("debug", "release"):
            release = profile == "release"
            proof = evidence / "original" / profile
            proof.mkdir(mode=0o700)
            crate, target = work / ("stock-" + profile), work / ("target-" + profile)
            cargo_home = work / ("home-" + profile)
            cargo_home.mkdir(mode=0o700)
            body, (package, unit, required, aliases) = frozen["original"]
            restore(crate, body)
            env = rust | dict(CARGO_HOME=str(cargo_home), CARGO_TARGET_DIR=str(target))
            build, _ = cap.run([work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                                "--message-format=json", *(["--release"] if release else [])], crate,
                               env, proof / "build")
            binary, dep, links = linked_test(build, target, profile, crate, body, required, aliases)
            cap.keep(proof / "rustc-dep-info.txt", dep)
            test = f"{package}::{unit}::g_{ROOT}"
            assert cap.run([binary, "--list", "--format", "terse"], work, clean, proof / "list") == (
                (test + ": test\n").encode(), b"")
            out, err = cap.run([binary, "--exact", test, "--test-threads", "1"], work, clean, proof / "rust")
            assert not err and re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [test.encode()]
            assert snapshot(crate) == snapshot(evidence / "original/generated") == body
            write_json(cap, proof / "receipt.json", dict(root=test, linked=links, go_free=True))

            proof = evidence / "authored" / profile
            proof.mkdir(mode=0o700)
            crate = work / ("direct-" + profile)
            body, (package, _, required, aliases) = frozen["authored"]
            restore(crate, body)
            lib, deppath = work / ("lib" + profile + ".rlib"), work / ("library-" + profile + ".d")
            level = "3" if release else "0"
            command = [work / "tools/rustc", "--edition=2021", "-Awarnings", "-C", "opt-level=" + level]
            cap.run([*command, "--crate-name", "go2rust_output", "--crate-type=rlib",
                     f"--emit=dep-info={deppath},link={lib}", crate / "src/lib.rs"], crate, rust, proof / "library")
            dep = pin(deppath)
            cap.keep(proof / "rustc-library-dep-info.txt", dep)
            links = direct_deps(dep, deppath, crate, body, required, aliases)
            rlib_sha = linked_rlib_sha(lib)
            values = ",".join(f"go2rust_output::{package}::g_{name}(x,y).to_bits()" for name, _ in OPS)
            witness = ("use std::io::{self, BufRead};\n"
                       "fn main(){for line in io::stdin().lock().lines(){let line=line.unwrap();"
                       "let mut a=line.split_whitespace().map(|s|u64::from_str_radix(s,16).unwrap());"
                       "let (l,r)=(a.next().unwrap(),a.next().unwrap());assert!(a.next().is_none());"
                       "let(x,y)=(f64::from_bits(l),f64::from_bits(r));"
                       "println!(\"{:016x} {:016x}"+" {:016x}"*len(OPS)+"\",l,r,"+values+");}}\n").encode()
            source, binary = work / ("witness-" + profile + ".rs"), work / ("witness-" + profile)
            source.write_bytes(witness)
            cap.keep(proof / "witness.rs.source", witness)
            cap.run([*command, "--crate-name", "stock_bin64_witness", "--extern", f"go2rust_output={lib}", source, "-o", binary],
                    work, rust, proof / "witness-build")
            assert linked_rlib_sha(lib) == rlib_sha
            got = bytecode_replay(cap, work, proof, binary, clean, grid, "rust-bits")
            assert got == expected and snapshot(crate) == snapshot(evidence / "authored/generated") == body
            write_json(cap, proof / "receipt.json", dict(rows=len(rows), operations=[v for _, v in OPS],
                       linked=links, dep_info_target=str(deppath), rlib_sha256=rlib_sha,
                       exact_stdout_sha256=sha(got), go_free=True))
        write_json(cap, evidence / "result.json", dict(head=identity[0], tree=identity[1],
                   compiler_sha256=opt.compiler_sha, stock_revision=GOREV, source_pins=PINS,
                   original=[ROOT], authored_rows=len(rows), authored_operations=[v for _, v in OPS],
                   whole_math=False, app_runtime=False))


def bytecode_replay(cap, work, proof, binary, env, grid, label):
    # ProcessSessions owns the one bounded child group; exec in its leader
    # to feed the exact checked input without a shell or a second session.
    input_path = work / "this-exact-grid.tsv"
    if not input_path.exists():
        input_path.write_bytes(grid)
    assert pin(input_path, sha(grid)) == grid
    command = ("import os,sys; f=os.open(sys.argv[1],os.O_RDONLY); "
               "os.dup2(f,0); os.close(f); os.execve(sys.argv[2],[sys.argv[2]],os.environ)")
    out, err = cap.run([Path(sys.executable), "-IB", "-c", command, input_path, binary],
                       work, env, proof / label)
    assert not err
    return out


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--binary", required=True, type=Path)
    cli.add_argument("--compiler-sha", required=True)
    cli.add_argument("--evidence", required=True, type=Path)
    cli.add_argument("--cleanup-marker", required=True, type=Path)
    opt = cli.parse_args()
    marker = opt.cleanup_marker.absolute()
    assert marker.parent.resolve(strict=True) == marker.parent
    assert marker.parent != opt.evidence.absolute() and opt.evidence.absolute() not in marker.parents
    assert not marker.exists() and not marker.is_symlink()
    sessions = ProcessSessions()
    # The workflow gives the driver 390 seconds, including group cleanup
    # after TERM; commands cannot start or continue past 330 seconds.
    sessions.deadline = min(sessions.deadline, time.monotonic() + 330)
    previous = signal.signal(signal.SIGTERM, sessions.request_stop)
    try:
        qualify(opt, sessions)
    finally:
        signal.signal(signal.SIGTERM, previous)
        if not sessions.active and not sessions.interrupted:
            custody["put"](marker.parent, marker.name, CHILD_SESSIONS_REAPED)


if __name__ == "__main__":
    main()
