#!/usr/bin/env python3
"""Qualify the unchanged Mapset stdout Example and Of unit with actual x/exp/maps source."""

import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import selectors
import shutil
import subprocess
import sys
import tempfile
import time

if not __debug__:
    raise SystemExit("qualification requires assertions")

ROOT = Path(__file__).resolve().parents[2]
DONOR = "fa8e3265198be8ef21f42badd2a087cb042f82f9"
DONOR_TREE = "ed26913c3cedf3869c0bc92ba3e4ac9ee5fe1590"
SET_TREE = "4fb49de64a816d1fb8b43f3d8663a7ed1396ca16"
PACKAGE = "github.com/zyedidia/generic/mapset"
EXTERNAL = PACKAGE + "_test [" + PACKAGE + ".test]"
PIN = ROOT / "audits/zyedidia-mapset-exp-maps-v1.json"
PINS = {
    "LICENSE": ("356e2699305191964d1989bacd5dce66c0680398", 1074),
    "go.mod": ("90e6b35f9ca9435c0028c092d4d3df836807107e", 148),
    "go.sum": ("7a864c0b31e3418bcae414901c9933594aa27e82", 384),
    "mapset/README.md": ("b0b1c7e9e125852382db454a87b6ff02b870da0e", 3013),
    "mapset/set.go": ("3005b69ebf6c8ff3dd831cf21c7a9f44bfa05d9c", 1169),
    "mapset/set_test.go": ("d1bfdf362d9782c72a3dfb4dfdc98082cbd315de", 1751),
}
TRACKED_HELPERS = (
    "verify-mds-original-value.py", "verify-stock-slices-index.py",
    "verify-gbe-original-builtins.py", "verify-zero-channel.py",
    "private-replay-sessions.py", "read-carried-source-notices.py",
)
SOURCE_NOTICE = ("licenses", "external", "github.com", "zyedidia", "generic@fa8e3265198be8ef21f42badd2a087cb042f82f9", "LICENSE")
SOURCE_NOTICE_SHA256 = "86fd50a69f26f949b9bf0a840c0c60f167a0aa8c8b8d27fa37724d47f0413d70"
CARRIED_NOTICE_READER = "read-carried-source-notices.py"
CARRIED_NOTICE_READER_SHA256 = "0cf781e365f150e21041df4d26b0a03fe5e69e60ebdc88434f0c99e6b911110c"
PRIVATE_REPLAY_SHA256 = "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6"
CAP = 2 * 1024 * 1024
RUST_TOOLCHAIN = "1.93.1-x86_64-unknown-linux-gnu"
TYPED_PROBES = (
    "TestPinnedZyedidiaMapsetSharesTheOriginalExpMapBacking",
    "TestPinnedMapsetOriginalExampleLoaderAndPhysicalDependency",
    "TestPinnedMapsetOriginalOfUnitLoader",
)
ORIGINAL_ROOTS = ("Example","TestOf")
OF_CASES = ("init with several items","init without values")
GO_OF_CHILDREN = tuple("TestOf/"+x.replace(" ","_") for x in OF_CASES)
OF_TRACE = b"".join(b"GO2RUST_SUBTEST_PASS_V1\t" + x.encode().hex().encode() + b"\n" for x in OF_CASES)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def put(base, name, data):
    path = base / name
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with path.open("xb") as out:
        out.write(data)


def dump(base, name, x):
    put(base, name, (json.dumps(x, sort_keys=True, indent=2) + "\n").encode())


def go_pin():
    pin = json.loads(PIN.read_bytes())
    assert pin["module"] == "golang.org/x/exp" and pin["package"] == "golang.org/x/exp/maps"
    assert pin["version"] == "v0.0.0-20220218215828-6cf2b201936e"
    return pin


class UnconfirmedCleanup(Exception):
    pass


def checked_private_stop():
    path = ROOT / "scripts/verify/private-replay-sessions.py"
    assert path.is_file() and path.resolve(strict=True) == path
    assert sha(path.read_bytes()) == PRIVATE_REPLAY_SHA256
    return runpy.run_path(str(path))["ProcessSessions"]().stop_group


stop_private_group = checked_private_stop()


def execute(evidence, name, args, cwd, env, timeout=90):
    args = list(map(str, args))
    deadline = time.monotonic() + timeout
    cwd = os.fspath(cwd)
    try:
        proc = subprocess.Popen(args, cwd=cwd, env=env, start_new_session=True, bufsize=0,
                                stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    except Exception as launch:
        # CPython's POSIX start_new_session path reports an exact
        # exec/chdir error with its path only after the failed child
        # has been waited on. A parent-side ambiguity is not evidence.
        if (isinstance(launch, OSError) and launch.errno is not None
                and launch.filename in (args[0], cwd)):
            raise
        raise UnconfirmedCleanup(f"{name}: launch custody not confirmed") from launch
    buffers = {"stdout": bytearray(), "stderr": bytearray()}

    def remaining():
        left = deadline - time.monotonic()
        if left <= 0:
            raise subprocess.TimeoutExpired(args, timeout)
        return left

    try:
        with selectors.DefaultSelector() as ready:
            for label, stream in (("stdout", proc.stdout), ("stderr", proc.stderr)):
                os.set_blocking(stream.fileno(), False)
                ready.register(stream, selectors.EVENT_READ, label)
            while ready.get_map():
                for key, _ in ready.select(timeout=remaining()):
                    remaining()
                    buf = buffers[key.data]
                    try:
                        # A one-byte read at the cap distinguishes exact
                        # cap followed by EOF from an oversized stream.
                        raw = os.read(key.fd, min(65536, CAP - len(buf) + 1))
                    except BlockingIOError:
                        continue
                    if not raw:
                        ready.unregister(key.fileobj)
                    elif len(buf) + len(raw) > CAP:
                        raise RuntimeError(f"{name}: {key.data} exceeded {CAP} bytes")
                    else:
                        buf.extend(raw)
        # Drain both ordinary streams, then observe the leader without
        # reaping it. A descendant may still have closed or redirected
        # its pipes; the group ID remains ours until the checked wait.
        while True:
            left = remaining()
            if os.waitid(os.P_PID, proc.pid, os.WEXITED | os.WNOHANG | os.WNOWAIT) is not None:
                remaining()
                break
            time.sleep(min(0.025, left))
    finally:
        try:
            # A waitable leader cannot have had its ID recycled. If
            # Linux cannot confirm our original child, do not signal.
            os.waitid(os.P_PID, proc.pid, os.WEXITED | os.WNOHANG | os.WNOWAIT)
            stop_private_group(proc)
        except BaseException as cleanup:
            raise UnconfirmedCleanup(f"{name}: process group not confirmed stopped") from cleanup
        finally:
            try:
                try:
                    proc.stdout.close()
                finally:
                    proc.stderr.close()
            except BaseException as close_error:
                raise UnconfirmedCleanup(f"{name}: capture pipe closure not confirmed") from close_error
    out, err = bytes(buffers["stdout"]), bytes(buffers["stderr"])
    if evidence is not None:
        put(evidence, name + ".exit-status", (str(proc.returncode) + "\n").encode())
        put(evidence, name + ".stdout", out)
        put(evidence, name + ".stderr", err)
    if proc.returncode:
        raise RuntimeError(f"{name}: exit {proc.returncode}, {err.decode(errors='replace')[:1500]}")
    return out, err


def donor_sources(root, env):
    def git(*args):
        return execute(None, "git", ["git", "--no-replace-objects", *args], root, env, 15)[0]
    assert git("rev-parse", "HEAD").strip().decode() == DONOR
    assert git("rev-parse", "HEAD^{tree}").strip().decode() == DONOR_TREE
    assert git("rev-parse", "HEAD:mapset").strip().decode() == SET_TREE
    assert git("ls-tree", "-r", "-z", "HEAD", "--", "mapset") == b"".join(
        f"100644 blob {PINS[p][0]}\t{p}\0".encode() for p in PINS if p.startswith("mapset/"))
    src = {}
    for path, (blob, size) in PINS.items():
        assert git("ls-tree", "-z", "HEAD", "--", path) == f"100644 blob {blob}\t{path}\0".encode()
        raw = git("cat-file", "blob", blob)
        assert len(raw) == size and hashlib.sha1(f"blob {size}\0".encode() + raw).hexdigest() == blob
        src[path] = raw
    return src


def bind(frozen, src, pin):
    dep = "@modules/" + pin["module"] + "@" + pin["version"] + "/maps/maps.go"
    expected = {
        "mapset/set.go": (PACKAGE, "production", sha(src["mapset/set.go"])),
        "mapset/set_test.go": (EXTERNAL, "test", sha(src["mapset/set_test.go"])),
        dep: (pin["package"], "production", pin["package_files_sha256"]["maps.go"]),
    }
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [EXTERNAL]
    assert selection["schema"] == "go2rust-test-selection/v1" and selection["mode"] == "unit-examples"
    assert selection["package"] == PACKAGE
    assert [(r["name"], r["kind"], r["selected"], r["go"], r["package"]) for r in selection["roots"]] == [
        ("TestCrossCheck", "unit", False, "mapset/set_test.go", EXTERNAL),
        ("TestOf", "unit", True, "mapset/set_test.go", EXTERNAL),
        ("Example", "example", True, "mapset/set_test.go", EXTERNAL),
    ]
    [helper] = selection["omitted_unit_helpers"]
    assert (helper["kind"], helper["name"], helper["package"]) == ("unit-helper", "checkeq", EXTERNAL)
    assert not selection.get("omitted_example_helpers")
    rows = {x["go"]: x for x in manifest["files"]}
    assert len(rows) == len(manifest["files"]) == 3 and set(rows) == set(expected)
    paths = {Path("src", name + ".rs") for name in ("lib", "go_example", "go_map", "go_slice", "go_string","go_records","go_subtest")}
    aliases = {}
    for go, (package, role, digest) in expected.items():
        row = rows[go]
        path = Path("src/ported", go.removesuffix(".go") + ".rs")
        assert (row["package"], row["role"], row["rust"], row["sha256"]) == (package, role, path.as_posix(), digest)
        group, leaf = "p_" + sha(package.encode())[:16], "f_" + sha(go.encode())[:16]
        facade = Path("src/groups", group, "mod.rs")
        relative = "../../" + path.relative_to("src").as_posix()
        attr = "#[cfg(test)] " if role == "test" else ""
        assert frozen[("src", "lib.rs")].splitlines().count(
            f'{attr}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1
        assert frozen[facade.parts].splitlines().count(f'{attr}#[path="{relative}"] mod {leaf};'.encode()) == 1
        paths.update((path, facade))
        aliases[(facade.parent / relative).as_posix()] = path
        physical = frozen[path.parts]
        if go == dep:
            assert b"fn g_Clear_closed" in physical and b"keys_at_range_start()" in physical and b".delete(&_g_key)" in physical
        if go == "mapset/set.go":
            call = f'crate::p_{sha(pin["package"].encode())[:16]}::g_Clear_closed(_g_owner.g_m.clone())'
            assert call.encode() in physical
        if go == "mapset/set_test.go":
            observed = re.findall(rb"(?m)^#\[test\]\nfn (\w+)\(\)", physical)
            assert sorted(observed) == [b"g_Example",b"g_TestOf"]
            assert physical.count(b"::g_Clear(") == 1
            assert physical.count(b"::g_Of_closed(")==1
            assert b".g_input" in physical and b"::g_Size(" in physical and b"::g_Has(" in physical
            assert b"crate::go_subtest::run(" in physical and b"crate::go_example::run(" in physical
            symbols = sorted(f"{group}::{leaf}::{n.decode()}" for n in observed)
    return [Path("src/lib.rs")] + sorted(paths - {Path("src/lib.rs")}), aliases, symbols


def replay(comp, donor, evidence):
    pin = go_pin()
    helpers = runpy.run_path(str(ROOT / "scripts/verify/verify-mds-original-value.py"))
    read_project, archive_project, linked_test = (helpers[x] for x in ("read_project", "archive_project", "linked_test"))
    notice_reader = ROOT / "scripts/verify" / CARRIED_NOTICE_READER
    assert notice_reader.is_file() and notice_reader.resolve(strict=True) == notice_reader
    assert sha(notice_reader.read_bytes()) == CARRIED_NOTICE_READER_SHA256
    read_carried_notices = runpy.run_path(str(notice_reader))["read_carried_notices"]
    dump(evidence, "source-configuration.json", {"donor": DONOR, "tree": DONOR_TREE, "package": PACKAGE, "external": pin,
         "compiler_sha256": sha(comp.read_bytes()), "driver_sha256": sha(Path(__file__).read_bytes()),
         "helpers": {f: sha((Path(__file__).parent / f).read_bytes()) for f in TRACKED_HELPERS}})
    with tempfile.TemporaryDirectory(prefix="rg-original-mapset-") as tmp:
        wrk = Path(tmp).resolve()
        source, tools, clean, modcache = (wrk / p for p in ("source", "tools", "clean", "module-cache"))
        for path in (source, tools, clean, modcache, wrk/"go-cache", wrk/"tmp"):
            path.mkdir(mode=0o700)
        # Resolve the already-installed hosted toolchain from the runner's
        # original home before running any tools under the private HOME.
        rustup_home = Path(os.environ.get("RUSTUP_HOME") or (Path(os.environ["HOME"]) / ".rustup"))
        rustroot = (rustup_home / "toolchains" / RUST_TOOLCHAIN).resolve(strict=True)
        assert rustroot.is_dir() and rustroot.name == RUST_TOOLCHAIN
        env = dict(HOME=str(clean), PATH=os.environ["PATH"], TMPDIR=str(wrk/"tmp"), TZ="UTC", LC_ALL="C",
                   GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux", GOARCH="amd64",
                   GOAMD64="v1", GOTOOLCHAIN="local", GOTELEMETRY="off", CGO_ENABLED="0", GOPROXY="off",
                   GOSUMDB="off", GOVCS="*:off", GOCACHE=str(wrk/"go-cache"), GOMODCACHE=str(modcache),
                   GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull)
        src = donor_sources(donor, env)
        assert sha(src["go.mod"]) == pin["consumer_go_mod_sha256"]
        assert sha(src["go.sum"]) == pin["consumer_go_sum_sha256"]
        for name, raw in src.items():
            put(source, name, raw)
            put(evidence / "original", name, raw)
        stream = evidence / "commands"
        def command(name, ars, cwd=source, settings=env, timeout=90):
            return execute(stream, name, ars, cwd, settings, timeout)
        assert command("go-tool", ["go", "version"])[0] == b"go version go1.26.3 linux/amd64\n"
        for exe in ("rustc", "rustdoc", "cargo"):
            p = rustroot / "bin" / exe
            assert p.is_file() and not p.is_symlink() and p.resolve(strict=True) == p
            (tools / exe).symlink_to(p)
        for exe in ("cc", "gcc", "as", "ar", "ld"):
            if p := shutil.which(exe):
                (tools / exe).symlink_to(Path(p).resolve(strict=True))
        rust = env | {"PATH": str(tools), "RUSTC": str(tools/"rustc"),
                      "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0", "CARGO_TERM_COLOR": "never"}
        direct = {"PATH": "", "HOME": str(clean), "LC_ALL": "C", "TZ": "UTC"}
        assert shutil.which("go", path=rust["PATH"]) is None
        sysroot, err = command("rust-sysroot", [rustroot/"bin"/"rustc", "--print", "sysroot"], settings=rust)
        assert sysroot == os.fsencode(rustroot) + b"\n" and not err
        for name in ("rustc", "cargo"):
            assert command("pin-"+name, [tools/name, "--version"], settings=rust)[0].split()[1] == b"1.93.1"
        # This is the sole module acquisition, before all workloads. The
        # authentic go.sum verifies its exact version and the compiler
        # independently recomputes the original whole archive checksum.
        download_env = env | {"GOPROXY": "https://proxy.golang.org", "GOSUMDB": "sum.golang.org"}
        download, err = command("download-pinned-module", ["go", "mod", "download", "-json",
                                pin["module"] + "@" + pin["version"]], settings=download_env, timeout=100)
        got = json.loads(download)
        assert not err and (got["Path"], got["Version"], got["Sum"], got["GoModSum"]) == (
            pin["module"], pin["version"], pin["module_sum"], pin["go_mod_sum"])
        dependency_dir = Path(got["Dir"])
        physical = modcache / (pin["module"] + "@" + pin["version"])
        dynamic = modcache / "cache/download" / pin["module"] / "@v"
        assert dependency_dir == dependency_dir.resolve(strict=True) == physical
        cache_records = {}
        for key, suffix in (("Info", ".info"), ("GoMod", ".mod"), ("Zip", ".zip")):
            key_path = Path(got[key])
            assert key_path == key_path.resolve(strict=True) == dynamic / (pin["version"] + suffix)
            assert key_path.is_file() and not key_path.is_symlink() and key_path.stat().st_size <= 64 * 1024 * 1024
            raw = key_path.read_bytes()
            cache_records[key] = {"bytes": len(raw), "sha256": sha(raw)}
            if key != "Zip":
                put(evidence / "dependency-cache", key + suffix, raw)
        checksum = (dynamic / (pin["version"] + ".ziphash")).read_bytes()
        assert checksum.strip().decode() == pin["module_sum"]
        assert json.loads((dynamic / (pin["version"] + ".info")).read_bytes())["Version"] == pin["version"]
        put(evidence / "dependency-cache", "Zip.ziphash", checksum)
        dump(evidence, "dependency-cache/custody.json", cache_records)
        for leaf, expected in pin["package_files_sha256"].items():
            raw = (dependency_dir / "maps" / leaf).read_bytes()
            assert sha(raw) == expected
            put(evidence / "original-dependency", "maps/" + leaf, raw)
        assert all((source / name).read_bytes() == raw for name, raw in src.items())
        data, err = command("go-original-graph", ["go", "list", "-mod=readonly", "-deps", "-test", "-json", "./mapset"])
        assert not err
        text = data.decode()
        dec, scan = json.JSONDecoder(), 0
        graph = []
        while text[scan:].strip():
            row, end = dec.raw_decode(text, scan + len(text[scan:]) - len(text[scan:].lstrip()))
            graph.append(row)
            scan = end
        [actual_mapset] = [r for r in graph if r["ImportPath"] == PACKAGE and not r.get("ForTest")]
        [actual_maps] = [r for r in graph if r["ImportPath"] == pin["package"] and not r.get("ForTest")]
        assert actual_mapset["Imports"] == [pin["package"]] and actual_mapset["GoFiles"] == ["set.go"]
        assert actual_mapset["XTestGoFiles"] == ["set_test.go"]
        assert actual_maps["GoFiles"] == ["maps.go"] and not actual_maps.get("Imports")
        module = actual_maps["Module"]
        assert (module["Path"], module["Version"], module["Sum"], module["GoModSum"]) == (
            pin["module"], pin["version"], pin["module_sum"], pin["go_mod_sum"])
        assert not module.get("Replace")
        native, err = command("go-original-selected-roots", ["go", "test", "-mod=readonly", "-count=1",
                              "-json", "-run", "^(Example|TestOf)$", "./mapset"])
        rows = [json.loads(line) for line in native.splitlines()]
        assert not err and not [r for r in rows if r["Action"] in ("fail", "skip")]
        assert sum(r["Action"]=="pass" and "Test" not in r for r in rows)==1
        for action in ("run", "pass"):
            assert sorted((r["Package"],r["Test"]) for r in rows if r["Action"]==action and "Test" in r) == sorted(
                (PACKAGE,t) for t in ORIGINAL_ROOTS+GO_OF_CHILDREN)
        assert [r["Test"] for r in rows if r["Action"]=="pass" and r.get("Test") in GO_OF_CHILDREN] == list(GO_OF_CHILDREN)

        generated = wrk / "generated"
        command("translate-original", [comp, "translate", "--source", source, "--package", "./mapset",
                "--tests", "unit-examples", "--omit-unit-root", "TestCrossCheck", "--test-subtest-completion-trace",
                "--rust-layout", "legacy",
                "--postprocess", "none", "--closed-marker-map-source", PIN, "--out", generated])
        dependency_notice = ("licenses", "external", *(pin["module"] + "@" + pin["version"]).split("/"))
        notice_pins = {SOURCE_NOTICE: SOURCE_NOTICE_SHA256}
        notice_pins.update({(*dependency_notice, leaf): digest for leaf, digest in pin["notice_files_sha256"].items()})

        def frozen_project(crate):
            files = read_project(crate)
            notices = read_carried_notices(crate, notice_pins)
            assert not files.keys() & notices.keys()
            return files | notices

        frozen = frozen_project(generated)
        paths, aliases, names = bind(frozen, src, pin)
        assert frozen[SOURCE_NOTICE] == src["LICENSE"] and sha(src["LICENSE"]) == SOURCE_NOTICE_SHA256
        put(evidence / "donor-notices", "LICENSE", frozen[SOURCE_NOTICE])
        for leaf in pin["notice_files_sha256"]:
            put(evidence / "external-notices", leaf, frozen[(*dependency_notice, leaf)])
        assert all((source / name).read_bytes() == raw for name, raw in src.items())
        archive_project(evidence/"generated", frozen)
        assert frozen_project(evidence/"generated") == frozen
        # These are separate tagged compiler/type checks, not additional
        # original upstream tests. Reuse the exact authenticated Go inputs
        # and private offline cache before removing them.
        maps_source = dependency_dir / "maps" / "maps.go"
        probe_env = env | {
            "GO2RUST_PINNED_ZYEDIDIA_MAPSET_GO": str(source/"mapset/set.go"),
            "GO2RUST_PINNED_ZYEDIDIA_MAPSET_TEST": str(source/"mapset/set_test.go"),
            "GO2RUST_PINNED_EXP_MAPS_GO": str(maps_source),
            "GO2RUST_PINNED_ZYEDIDIA_GENERIC_ROOT": str(source),
            "GO2RUST_PINNED_EXP_MAPS_MODULE_RECEIPT": str(PIN),
        }
        probes, err = command("tagged-compiler-probes", ["go", "test", "-mod=readonly", "-count=1",
                              "-tags=rg_original_marker_mapset", "-run", "^(" + "|".join(TYPED_PROBES) + ")$",
                              "-json", "./internal/compiler"], ROOT, probe_env, timeout=120)
        events = [json.loads(line) for line in probes.splitlines()]
        assert not err and not any(e["Action"] in ("fail", "skip") for e in events)
        for action in ("run", "pass"):
            assert sorted(e["Test"] for e in events if e["Action"] == action and "Test" in e) == sorted(TYPED_PROBES)
        assert all((source/name).read_bytes() == raw for name, raw in src.items())
        assert sha(maps_source.read_bytes()) == pin["package_files_sha256"]["maps.go"]
        # Go extracts modules into read-only directories. The pinned Go
        # clean command knows how to remove those; scope it to this private
        # cache without altering the real checkout or the module inputs.
        assert modcache.is_dir() and modcache.resolve(strict=True) == wrk/"module-cache"
        assert env["GOMODCACHE"] == str(modcache)
        cleaned, err = command("clear-private-module-cache", ["go", "clean", "-modcache"], clean, env, timeout=25)
        assert not cleaned and not err and not os.path.lexists(modcache)
        # Remove the remaining verifier-owned Go inputs before either Rust build.
        for directory in (source, generated, wrk/"go-cache"):
            shutil.rmtree(directory)
        rust_rows = {}
        for profile in ("debug", "release"):
            crate, target, home = (wrk / f"{profile}-{kind}" for kind in ("crate", "target", "cargo"))
            home.mkdir(mode=0o700)
            archive_project(crate, frozen)
            assert frozen_project(crate) == frozen
            env_rust = rust | {"CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(home)}
            build, _ = command(profile+"-compile", [tools/"cargo", "test", "--lib", "--no-run", "--offline", "--locked",
                             "--message-format=json", *(["--release"] if profile == "release" else [])],
                             crate, env_rust, timeout=125)
            exe, dep = linked_test(build, target, crate, profile, paths, aliases, frozen)
            put(evidence, profile+".rustc-dep-info", dep)
            listed, err = command(profile+"-list", [exe, "--list", "--format", "terse"], clean, direct)
            assert not err and sorted(listed.decode().splitlines()) == [name+": test" for name in names]
            out, err = command(profile+"-original-selected-roots", [exe, "--nocapture", "--test-threads", "1"],
                               clean, direct | {"GO2RUST_TEST_SUBTEST_TRACE":"completion-v1"})
            assert sorted(x.decode() for x in re.findall(rb"(?m)^test (\S+) \.\.\. ok$", out)) == names
            assert b"2 passed; 0 failed; 0 ignored" in out and err==OF_TRACE
            assert frozen_project(crate) == frozen and frozen_project(evidence/"generated") == frozen
            assert not source.exists() and not modcache.exists()
            rust_rows[profile] = {"tests": names, "exe_sha256": sha(exe.read_bytes()), "dep_info_sha256": sha(dep),
                                  "physically_linked": [x.as_posix() for x in paths],
                                  "actual_of_children":list(OF_CASES),"trace_sha256":sha(err)}
        dump(evidence, "receipt.json", {"scope": "native normalized original Mapset Example and actual original Of unit; same selected linked Go-free Rust roots",
             "original": list(ORIGINAL_ROOTS), "original_native_children":list(GO_OF_CHILDREN),
             "other_original_tests_not_run": ["TestCrossCheck"],
             "tagged_compiler_checks": list(TYPED_PROBES),
             "rust": rust_rows, "external_maps_source_emitted": True,
             "frozen_crate_notices": {"/".join(path): digest for path, digest in notice_pins.items()}})


if __name__ == "__main__":
    assert len(sys.argv) == 4, "need prebuilt compiler, authentic donor commit checkout, new evidence directory"
    compiler, donor, ev = map(Path, sys.argv[1:])
    ev.mkdir(mode=0o700)
    try:
        replay(compiler.resolve(strict=True), donor.resolve(strict=True), ev)
    except UnconfirmedCleanup:
        raise
    except Exception as e:
        dump(ev, "failure.json", {"detail": str(e)[:4096], "kind": type(e).__name__})
        put(ev, "safe-to-retain", b"confirmed\n")
        raise
    else:
        put(ev, "safe-to-retain", b"confirmed\n")
