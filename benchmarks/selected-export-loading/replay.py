#!/usr/bin/env python3
"""Pair compiler emission only, on the original selected Go package graph."""
import argparse
import csv
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import tempfile
import time

# Fingerprint only the added/removed lines, so rebases and merge/squash
# commits may reproduce the same isolated compiler change without old SHAs.
LOADER_MARKER = "those packages' own unrelated tests."
LOADER_PATCH_SHA256 = "6c75af92b554847d8aec9ce3924193f676119d1084fb1221bbe63274386f1bd2"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
REPO = Path(__file__).resolve().parents[2]


def digest(data):
    return hashlib.sha256(data).hexdigest()


def git(*args):
    return subprocess.check_output(["git", "-C", REPO, *args])


def commit(ref):
    return subprocess.check_output(
        ["git", "-C", REPO, "rev-parse", "--verify", "--end-of-options", f"{ref}^{{commit}}"],
        stderr=subprocess.DEVNULL, text=True,
    ).strip()


def isolated_loader_change(parent, selected):
    changed = git("diff", "--name-only", "-z", "--no-renames", parent, selected, "--",
                  ":(top,glob)*.go", "go.mod", "go.sum")
    if changed != b"main.go\0":
        return False
    patch = git("diff", "--no-ext-diff", "--no-textconv", "--no-color", "--unified=0",
                "--diff-algorithm=myers", "--no-indent-heuristic",
                parent, selected, "--", "main.go")
    lines = [line for line in patch.splitlines() if line.startswith((b"+", b"-"))
             and not line.startswith((b"+++ ", b"--- "))]
    return digest(b"\n".join(lines)) == LOADER_PATCH_SHA256


def comparison_refs(args, parser):
    if (args.parent is None) != (args.selected is None):
        parser.error("--parent and --selected must be supplied together")
    if args.parent is not None:
        try:
            parent, selected = commit(args.parent), commit(args.selected)
        except subprocess.CalledProcessError:
            parser.error("comparison refs are unavailable; fetch both before replaying")
        ancestry = subprocess.run(
            ["git", "-C", REPO, "merge-base", "--is-ancestor", parent, selected],
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
        )
        if ancestry.returncode or not isolated_loader_change(parent, selected):
            parser.error("refs must isolate the loading patch; use its parent and the loader/report branch")
        return parent, selected

    # Read the published branch's first-parent history. This works for an
    # ordinary loader commit, a merge commit, and a squashed loader/report.
    history = git("log", "--first-parent", "--reverse", "--format=%H", "--diff-merges=first-parent",
                  "--no-patch", "-S", LOADER_MARKER, "HEAD", "--", "main.go").decode().splitlines()
    for selected in history:
        try:
            parent = commit(selected + "^")
        except subprocess.CalledProcessError:
            continue
        if isolated_loader_change(parent, selected):
            return parent, selected
    parser.error("isolated loading change not in this history; fetch it or pass --parent and --selected")


def tsv(path, headers, rows):
    with path.open("w", encoding="utf-8", newline="") as f:
        w = csv.writer(f, delimiter="\t", lineterminator="\n")
        w.writerow(headers)
        w.writerows(rows)


def choose_cpu():
    allowed = os.sched_getaffinity(0)

    def sample():
        totals = {}
        with open("/proc/stat", encoding="utf-8") as f:
            for line in f:
                label, *values = line.split()
                if label.startswith("cpu") and label[3:].isdigit():
                    cpu = int(label[3:])
                    if cpu in allowed:
                        cycles = list(map(int, values[:8]))
                        totals[cpu] = (sum(cycles), cycles[3] + cycles[4])
        return totals

    a = sample()
    time.sleep(0.3)
    b = sample()
    return min(allowed, key=lambda p: (1 - (b[p][1] - a[p][1]) / max(1, b[p][0] - a[p][0]), p))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("out", type=Path, help="receipt output directory (must be empty)")
    parser.add_argument("--cpu", type=int, help="pin both variants to this permitted CPU")
    parser.add_argument("--pairs", type=int, default=8)
    parser.add_argument("--parent", help="ref before the isolated loader change")
    parser.add_argument("--selected", help="ref with the loader change (report-only commits are fine)")
    args = parser.parse_args()
    if args.pairs < 5:
        parser.error("need at least five interleaved pairs")
    parent, selected = comparison_refs(args, parser)
    args.out.mkdir(parents=True, exist_ok=True)
    if any(args.out.iterdir()):
        parser.error("receipt output directory is not empty")
    cpu = args.cpu if args.cpu is not None else choose_cpu()
    os.sched_setaffinity(0, {cpu})
    env = dict(os.environ, GOAMD64="v1", GOOS="linux", GOARCH="amd64", GOFLAGS="",
               GOMAXPROCS="1", GOTOOLCHAIN="local", GOPROXY="off", GOWORK="off",
               CGO_ENABLED="0")
    for name in ("GOEXPERIMENT", "GOGC", "GOMEMLIMIT", "GOROOT", "GODEBUG"):
        env.pop(name, None)
    go = shutil.which("go", path=env["PATH"])
    if go is None:
        parser.error("put stock Go 1.26.3 on PATH")
    ver, goos, arch, goroot = subprocess.check_output(
        [go, "env", "GOVERSION", "GOOS", "GOARCH", "GOROOT"], env=env, text=True,
    ).splitlines()
    if (ver, goos, arch, platform.machine(), platform.system()) != ("go1.26.3", "linux", "amd64", "x86_64", "Linux"):
        parser.error("requires stock Go 1.26.3 on Linux amd64")
    env["GOROOT"] = goroot
    stock = Path(goroot)
    rows, sources, emitted, outputs = [], [], [], {}
    with tempfile.TemporaryDirectory(prefix="warm-selected-export-") as directory:
        tmp = Path(directory)
        env["TMPDIR"] = str(tmp)
        binaries = {}
        for name, rev in (("parent", parent), ("selected", selected)):
            src = tmp / name
            src.mkdir()
            for key in git("ls-tree", "--name-only", "-z", rev).decode().split("\0"):
                if key == "go.mod" or key.endswith(".go"):
                    (src / key).write_bytes(git("show", f"{rev}:{key}"))
            binaries[name] = tmp / (name + "-gopher")
            subprocess.run([go, "build", "-trimpath", "-buildvcs=false", "-o", binaries[name], "."],
                           cwd=src, env=env, check=True)

        specs = {
            "dag": (tmp / "dag", "./internal/dag", ()),
            "go-varint": (tmp / "go-varint", ".", ()),
            "go-version": (stock / "src", "./go/version", ("--stock-stdlib", "--stdlib-dependency", "internal/gover")),
            "http-ascii": (tmp / "http-ascii", ".", ()),
        }
        input_hashes = {case: {} for case in specs}

        def source_file(case, relative, vendored, stock_relative=None, expected_sha=None):
            data = git("show", f"{selected}:{vendored}")
            if stock_relative is not None:
                assert data == (stock / stock_relative).read_bytes(), stock_relative
            sha = digest(data)
            if expected_sha is not None:
                assert sha == expected_sha, vendored
            if case != "go-version":
                dst = specs[case][0] / relative
                dst.parent.mkdir(parents=True, exist_ok=True)
                dst.write_bytes(data)
            input_hashes[case][relative] = sha
            sources.append((case, relative, sha, stock_relative or vendored))

        for case, module in (("dag", "example.org/dag-replay"), ("http-ascii", "example.org/scout-go1263")):
            dest = specs[case][0]
            dest.mkdir()
            data = f"module {module}\ngo 1.26.0\n".encode()
            (dest / "go.mod").write_bytes(data)
            sources.append((case, "go.mod", digest(data), "replay module wrapper"))
        for n in ("alg.go", "alg_test.go", "parse.go", "parse_test.go"):
            source_file("dag", f"internal/dag/{n}", f"upstream/go-dag/{n}", f"src/internal/dag/{n}")
        for n in ("print.go", "print_test.go"):
            source_file("http-ascii", n, f"upstream/go-http-ascii/{n}", f"src/net/http/internal/ascii/{n}")
        pins = {row.split()[1]: row.split()[0] for row in
                git("show", f"{selected}:upstream/go-varint/SHA256SUMS").decode().splitlines()}
        for n in ("go.mod", "varint.go", "varint_test.go"):
            source_file("go-varint", n, f"upstream/go-varint/{n}", expected_sha=pins[n])
        for n in ("version.go", "version_test.go"):
            source_file("go-version", f"go/version/{n}", f"upstream/go-version/{n}", f"src/go/version/{n}")
        source_file("go-version", "internal/gover/gover.go", "upstream/go-gover/gover.go", "src/internal/gover/gover.go")

        def emit(case, name, pair=None, order=None):
            out = tmp / "emit"
            source, target, extra = specs[case]
            cmd = [binaries[name], "translate", "--source", source, "--out", out,
                   "--postprocess", "none", "--package", target,
                   "--tests", "include", "--append-profile", PROFILE, *extra]
            started = time.monotonic_ns()
            with tempfile.TemporaryFile() as log:
                p = subprocess.Popen(cmd, env=env, stdout=log, stderr=subprocess.STDOUT)
                _, status, usage = os.wait4(p.pid, 0)
                elapsed = (time.monotonic_ns() - started) / 1e6
                p.returncode = os.waitstatus_to_exitcode(status)
                if p.returncode:
                    log.seek(0)
                    raise RuntimeError(f"{case}/{name}/{pair}: {log.read().decode(errors='replace')}")
            manifest = json.loads((out / "go2rust-manifest.json").read_bytes())["files"]
            expected = {k: v for k, v in input_hashes[case].items() if k.endswith(".go")}
            assert {f["go"]: f["sha256"] for f in manifest} == expected
            assert len(manifest) == len(expected) and all((out / f["rust"]).is_file() for f in manifest)
            hashes = {p.relative_to(out).as_posix(): digest(p.read_bytes())
                      for p in sorted(out.rglob("*")) if p.is_file()}
            header = "".join(f"{v}  {k}\n" for k, v in hashes.items()).encode()
            if case not in outputs:
                outputs[case] = hashes
                emitted.extend((case, key, hv) for key, hv in hashes.items())
            if hashes != outputs[case]:
                drift = sorted(k for k in hashes.keys() | outputs[case].keys()
                               if hashes.get(k) != outputs[case].get(k))
                raise ValueError(f"emission drift in {case}/{name}/{pair}: {drift}")
            if pair is not None:
                rows.append((case, pair, order, name, f"{elapsed:.3f}", f"{usage.ru_utime*1e3:.3f}",
                             f"{usage.ru_stime*1e3:.3f}", usage.ru_maxrss, len(hashes), digest(header)))
            shutil.rmtree(out)

        emit("http-ascii", "parent")
        emit("http-ascii", "selected")
        suites = ["dag", "go-varint", "go-version"]
        for case in suites:
            for _ in range(2):
                for name in ("parent", "selected"):
                    emit(case, name)
        for n in range(args.pairs):
            # Contiguous AB/BA per package; rotate package order between rounds.
            for case in suites[n % len(suites):] + suites[:n % len(suites)]:
                order = ("parent", "selected") if (n + suites.index(case)) % 2 == 0 else ("selected", "parent")
                for i, name in enumerate(order, 1):
                    emit(case, name, n + 1, i)
        metadata = {
            "parent": parent, "selected": selected, "go": ver, "target": f"{goos}/{arch}/v1",
            "append_profile": PROFILE, "postprocess": "none", "tests": "include",
            "worker_logical_cpu": cpu, "pairs_per_package": args.pairs, "goprocs": 1, "cgo": False,
            "system": platform.system(), "machine": platform.machine(), "kernel": platform.release(),
            "executable_sha256": {name: digest(path.read_bytes()) for name, path in binaries.items()},
        }
    tsv(args.out / "paired-warm.tsv", ["suite", "pair", "in_pair", "compiler", "elapsed_ms", "user_ms",
                                      "sys_ms", "peak_rss_kib", "output_file_count", "output_set_sha256"], rows)
    tsv(args.out / "input-files.tsv", ["suite", "path", "sha256", "stock_source"], sources)
    tsv(args.out / "output-files.tsv", ["suite", "path", "sha256"], emitted)
    (args.out / "environment.json").write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")
    print(f"PASS: {len(rows)} timed emissions across {len(suites)} suites; HTTP ASCII checked separately; all outputs match")


if __name__ == "__main__":
    main()
