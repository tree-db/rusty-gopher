#!/usr/bin/env python3
"""Real Go-isatty Linux package tests and separate same-descriptor native providers."""

import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import runpy
import select
import signal
import stat
import subprocess


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
VERIFIER_SHA = "01e17ee11858a327341253847665f06fb1817c942f96eef69aed6047f2576482"
AUTHORED_OBSERVER = "audits/gojq-original/isatty-provider-file.rs"


def direct_probe(binary, kind, slot, status_path, runner):
    # An ordinary private inherited descriptor, never a user's actual terminal.
    side = None
    if kind == "pipe":
        side, fd = os.pipe2(os.O_CLOEXEC)
        assert stat.S_ISFIFO(os.fstat(fd).st_mode)
    elif kind == "pty":
        side, fd = os.openpty()
        assert stat.S_ISCHR(os.fstat(fd).st_mode)
    elif kind == "regular":
        fd = os.open(slot / "ordinary-output", os.O_RDWR | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
        assert stat.S_ISREG(os.fstat(fd).st_mode)
    else:
        raise AssertionError(kind)
    try:
        assert os.get_blocking(fd) and os.isatty(fd) == (kind == "pty")
        env = {"PATH": "", "HOME": str(slot), "LC_ALL": "C"}
        with subprocess.Popen([binary], cwd=slot, env=env, stdin=subprocess.DEVNULL, stdout=fd,
                              stderr=subprocess.PIPE, start_new_session=True) as child:
            try:
                _, raw = child.communicate(timeout=10)
                rc = child.returncode
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(child.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                _, raw = child.communicate()
                rc = 124
        assert os.get_blocking(fd)
        if kind == "regular":
            assert os.lseek(fd, 0, os.SEEK_SET) == 0
            output = os.read(fd, 4097)
        else:
            # Keep the ordinary pipe writer/PTY slave open while sampling:
            # an empty output doesn't masquerade as a readable end-of-file.
            output = os.read(side, 4097) if select.select([side], [], [], 0)[0] else b""
        # The authored provider writes one bounded status row to its separate
        # report pipe, so a live PTY is never used as a progress log.
        assert len(output) <= 4096 and len(raw) <= 4096
        runner.put(status_path.parent, status_path.name + ".stdout", output)
        runner.put(status_path.parent, status_path.name + ".stderr", raw)
        runner.record(status_path.parent, status_path.name + ".json",
                      {"mode": kind, "exit_status": rc, "stdout_sha256": runner.sha(output),
                       "report_sha256": runner.sha(raw)})
        assert rc == 0 and not output and raw == (b"true false\n" if kind == "pty" else b"false false\n")
        return raw
    finally:
        os.close(fd)
        if side is not None:
            os.close(side)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for option in ("gojq", "mod-cache", "go", "rustc", "work", "evidence"):
        p.add_argument("--" + option, required=True, type=Path)
    a = p.parse_args()
    assert __debug__ and os.confstr("CS_GNU_LIBC_VERSION") == "glibc 2.39"
    go, rustc = a.go.resolve(strict=True), a.rustc.absolute()
    assert rustc.resolve(strict=True) == rustc and rustc.is_file() and rustc.name == "rustc"
    donor, cache = a.gojq.resolve(strict=True), a.mod_cache.resolve(strict=True)
    work, ev = a.work.absolute(), a.evidence.absolute()
    roots = (REPO, donor, cache, work, ev)
    assert len(set(roots)) == len(roots)
    assert all(not x.is_relative_to(y) for x in roots for y in roots if x != y)
    for d in (work, ev):
        d.mkdir(mode=0o700)
        assert d.resolve(strict=True) == d
    for name in ("home", "tmp", "go-cache", "gopath", "neutral"):
        (work / name).mkdir(mode=0o700)
    helper = HERE / "verify-runewidth-provider.py"
    assert hashlib.sha256(helper.read_bytes()).hexdigest() == VERIFIER_SHA
    api = runpy.run_path(str(helper))
    runner = api["load_runner"]()
    env = {"PATH": os.environ["PATH"], "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
           "LC_ALL": "C", "TZ": "UTC"}
    genv = env | {"GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOFLAGS": "",
                  "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
                  "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                  "GOVCS": "*:off", "GOMODCACHE": str(cache), "GOPATH": str(work / "gopath"),
                  "GOCACHE": str(work / "go-cache")}

    def run(label, argv, *, cwd=donor, process_env=genv, limit=256 * 1024):
        return runner.success(runner.command(label, argv, cwd, process_env, work, ev, timeout=120, limit=limit), label)

    here = HERE.relative_to(REPO).as_posix()
    files = {
        AUTHORED_OBSERVER,
        *(f"{here}/{name}" for name in (
            "verify-runewidth-provider.py", "verify-baseline.py", "verify-isatty-provider.py",
            "isatty-source.json", "isatty-provider-main.rs", "isatty-native.go.txt",
        )),
    }
    build = api["checkout_inputs"](runner, env, files)
    build["tool_sha256"] = {"go": runner.digest(go), "rustc": runner.digest(rustc)}
    runner.record(ev, "provider-source-before.json", build)
    pin = json.loads((HERE / "isatty-source.json").read_bytes())
    original = runner.authentic_inputs(donor, env)
    api["read_exact"](donor, pin["app"])
    go_version, err = run("go-version", [go, "version"])
    assert not err and go_version == b"go version go1.26.3 linux/amd64\n"
    goroot, err = run("go-root", [go, "env", "GOROOT"])
    assert not err
    goroot = Path(goroot.decode().strip()).resolve(strict=True)
    stock_os = api["read_exact"](goroot, pin["stockGo"])
    stock_binary = api["read_exact"](goroot, pin["stockBinary"])
    rv, err = run("rust-version", [rustc, "-vV"], cwd=work / "neutral", process_env=env)
    assert not err and b"\nrelease: 1.93.1\n" in rv and b"\nhost: x86_64-unknown-linux-gnu\n" in rv
    sysroot, err = run("rust-sysroot", [rustc, "--print", "sysroot"], cwd=work / "neutral", process_env=env)
    assert not err and Path(sysroot.decode().strip()).resolve(strict=True) / "bin" / "rustc" == rustc
    modnames = [pin[k]["go_module"] for k in ("isatty", "xsys")]
    chosen, err = run("module-selection", [go, "list", "-m", "-json", "-mod=readonly", *modnames])
    assert not err
    modules = {row["Path"]: row for row in runner.json_records(chosen)}
    assert set(modules) == set(modnames)
    assert run("module-verify", [go, "mod", "verify"]) == (b"all modules verified\n", b"")
    roles = {}
    for k in ("isatty", "xsys"):
        expected = pin[k]
        m = modules[expected["go_module"]]
        assert (m["Version"], m["Sum"], m["GoModSum"]) == (
            expected["version"], expected["sum"], expected["go_mod_sum"])
        d = cache / (m["Path"] + "@" + m["Version"])
        assert "Replace" not in m and Path(m["Dir"]) == d
        roles[k] = (d, api["read_exact"](d, expected))
    cfg = pin["nativeCensus"]
    native, err = run("native-command-graph", [go, "list", "-deps", "-mod=readonly", "-json", "./cmd/gojq"],
                      limit=768 * 1024)
    assert not err
    packages = list(runner.json_records(native))
    graph = {row["ImportPath"]: row for row in packages}
    assert len(graph) == len(packages) == cfg["full_packages"] and cfg["root"] in graph
    provider, unix, binary = (graph[name] for name in (modnames[0], modnames[1] + "/unix", "encoding/binary"))
    assert sorted(provider["GoFiles"]) == pin["isatty"]["production"]
    metadata, err = run("native-package-metadata", [go, "list", "-mod=readonly", "-json", modnames[0]])
    assert not err
    original_package = json.loads(metadata)
    assert sorted(original_package["GoFiles"]) == pin["isatty"]["production"]
    assert original_package.get("TestGoFiles") == ["isatty_others_test.go"]
    assert original_package.get("XTestGoFiles") == ["example_test.go"]
    examples = roles["isatty"][1]["example_test.go"]
    documentation_only = re.findall(r"(?m)^func (Example\w*)\(\) \{", examples)
    assert documentation_only == pin["docOnly"]
    assert not re.search(r"(?mi)^\s*//\s*(?:unordered\s+)?output\s*:", examples)
    assert sorted(unix["GoFiles"]) == pin["xsys"]["selected_go_files"] and unix["SFiles"] == pin["xsys"]["selected_assembly"]
    assert sorted(binary["GoFiles"]) == pin["stockBinary"]["selected_go_files"] and binary["Standard"] and not binary.get("SFiles")
    assert not any(row.get("CgoFiles") or row.get("SysoFiles") for row in (provider, unix, binary))

    def reachable(removed):
        pending, seen = [cfg["root"]], set()
        while pending:
            name = pending.pop()
            if name in seen or name == removed:
                continue
            seen.add(name)
            row = graph[name]
            imports = row.get("ImportMap", {})
            pending.extend(imports.get(child, child) for child in row.get("Imports", ()))
        return seen

    keep = reachable(modnames[0])
    assert len(keep) == cfg["retaining_all_but_tty_provider"]
    assert sorted(reachable(None) - keep) == cfg["cut_only"]
    stdout, err = run("native-originals", [go, "test", "-mod=readonly", "-json", "-count=1",
                                          "-run", "^(TestCygwinPipeName|TestTerminal)$", modnames[0]])
    assert not err
    api["roots"](stdout, set(pin["selectedNativeRoots"]))
    for name, kind, file in [("go-isatty-MIT", "isatty", "LICENSE"),
                             ("xsys-BSD", "xsys", "LICENSE"), ("xsys-PATENTS", "xsys", "PATENTS")]:
        runner.put(ev, name, roles[kind][1][file].encode())

    go_src = (HERE / "isatty-native.go.txt").read_bytes()
    assert runner.sha(go_src) == build["files"][here + "/isatty-native.go.txt"]["sha256"]
    (work / "oracle.go").write_bytes(go_src)
    runner.put(ev, "oracle.go.source", go_src)
    gbin = work / "go-oracle"
    assert run("go-build", [go, "build", "-mod=readonly", "-o", gbin, work / "oracle.go"]) == (b"", b"")
    sources = {n: (REPO / p).read_bytes() for n, p in [
        ("isatty-provider-file.rs", AUTHORED_OBSERVER), ("isatty-provider-main.rs", here + "/isatty-provider-main.rs"),
    ]}
    for name, raw in sources.items():
        [row] = [q for p, q in build["files"].items() if Path(p).name == name]
        assert runner.sha(raw) == row["sha256"]
        runner.put(ev, name + ".source", raw)
    binaries = {"go": gbin}
    for profile, args in [("debug", ["-Copt-level=0", "-Cdebug-assertions=yes", "-Coverflow-checks=yes"]),
                          ("release", ["-Copt-level=3", "-Cdebug-assertions=no", "-Coverflow-checks=no"])]:
        src = work / profile
        src.mkdir()
        for name, raw in sources.items():
            (src / name).write_bytes(raw)
        assert run(profile + "-rust-build", [rustc, "--edition=2021", "--crate-name", "isatty_provider",
                                             "--emit=link=observer,dep-info=observer.d", *args,
                                             "isatty-provider-main.rs"], cwd=src, process_env=env) == (b"", b"")
        deps = (src / "observer.d").read_bytes()
        assert len(deps) <= 8192
        [physical] = [row.split(b": ", 1)[1].split() for row in deps.splitlines() if row.startswith(b"observer: ")]
        assert sorted(x.decode() for x in physical) == sorted(sources)
        runner.put(ev, profile + ".d", deps)
        assert all((src / name).read_bytes() == raw for name, raw in sources.items())
        binaries[profile] = src / "observer"

    results = {}
    for kind in ("pipe", "regular", "pty"):
        traces = {}
        for family, probe_binary in binaries.items():
            prefix = f"{kind}-{family}"
            slot = work / prefix
            slot.mkdir()
            traces[family] = direct_probe(probe_binary, kind, slot, ev / prefix, runner)
        assert traces["go"] == traces["debug"] == traces["release"]
        results[kind] = traces["go"].decode().strip()
    assert (work / "oracle.go").read_bytes() == go_src
    assert all((work / mode / n).read_bytes() == raw for mode in ("debug", "release") for n, raw in sources.items())
    assert runner.authentic_inputs(donor, env) == original
    assert all(api["read_exact"](d, pin[k]) == before for k, (d, before) in roles.items())
    assert api["read_exact"](goroot, pin["stockGo"]) == stock_os
    assert api["read_exact"](goroot, pin["stockBinary"]) == stock_binary
    after = api["checkout_inputs"](runner, env, files)
    after["tool_sha256"] = {"go": runner.digest(go), "rustc": runner.digest(rustc)}
    assert after == build
    runner.record(ev, "provider-source-after.json", after)
    def file_receipts(loaded):
        rows = {}
        for path, text in loaded.items():
            raw = text.encode()
            rows[path] = {"bytes": len(raw), "sha256": runner.sha(raw)}
        return rows

    role_rows = {"isatty": provider, "xsys": unix}
    verified_roles = {}
    for k, (_, loaded) in roles.items():
        selected = role_rows[k]
        m = modules[pin[k]["go_module"]]
        verified_roles[k] = {
            "module": {name: m[name] for name in ("Path", "Version", "Sum", "GoModSum")},
            "import_path": selected["ImportPath"], "go_files": selected["GoFiles"],
            "assembly": selected.get("SFiles", []), "files": file_receipts(loaded),
        }
    runner.record(ev, "terminal-receipt.json", {
        "reference_pins": pin, "checkout": build,
        "verified_inputs": {
            "gojq_original_files": original,
            "selected_module_roles": verified_roles,
            "stock_go_files": file_receipts(stock_os | stock_binary),
            "stock_binary_role": {"go_files": binary["GoFiles"], "assembly": binary.get("SFiles", [])},
            "observed_tool_versions": {"go": go_version.decode().strip(), "rustc": rv.decode().strip(),
                                       "libc": os.confstr("CS_GNU_LIBC_VERSION")},
            "actual_native_graph": {"root": cfg["root"], "packages": len(graph), "retained_packages": len(keep),
                                    "provider_cut_only": sorted(reachable(None) - keep)},
        },
        "native_go_roots": pin["selectedNativeRoots"],
        "native_documentation_only": documentation_only,
        "documentation_only_evidence": {"original_file": "example_test.go", "output_directive": False,
                                        "executed": False},
        "native_versus_authored_rust": results, "original_rust_or_gojq_runtime_claim": False,
    })


if __name__ == "__main__":
    main()
