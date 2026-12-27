#!/usr/bin/env python3
"""Runtime-only continuation of an already authenticated original fragment.
No source compiler invocation or original TreeDB package/startup replay.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import sys
import zipfile

ARTIFACT_ID = 17975100440
RUN_ID = 52105191309
ARTIFACT_BYTES = 6701061
ARTIFACT_SHA = "6dfe30803a501a120e4325832303021c0760e7dedb1ec1731f32569161d9191a"
SOURCE_PROOF_HEAD = "ee5812e8d5a8c7327fea24c799865dd1c3a156e4"
SOURCE_COMPILER_PARENT = "caf5a5547e78b0f27095f3190465a0b2773ab301"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
ROOT_ID = "go.func/v1:treedb.dev/protocol/nativewire#uvarintEncodedLen"
DECL = b"func uvarintEncodedLen(v uint64) int {\n\tvar buf [binary.MaxVarintLen64]byte\n\treturn binary.PutUvarint(buf[:], v)\n}"
DECL_SHA = "5c0e9f5b90dd2c05135e8ff59ec62f19ae411e6cd2d07cd8910849e20b65d9eb"
DECL_BLOB = "e96d46a681480debd0e6fba6c7b68a6e727ed78e"
FRAGMENT_SHA = "520021c7551cc63d24f43941ea5b4a9a1043b2658411ef8fec5c72e02d1240ed"
MEMORY_SHA = "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
MEMORY_BLOB = "9a2453b43cde07f10468294e8a01f75e20b13665"
SYMBOL = "s_1_g_uvarintEncodedLen"
DIAGNOSTIC_SHA = "7cee997a825ef4979d511d144c3a050b7f2e349b291bc01314800eec6ffa318a"
LOCAL_ROSTER_SHA = "c28a6b3b728b0774487f63e7e96f0f9642dbc33f2d35f7ebf217e2ae2a92fcd8"


class ProofError(RuntimeError):
    pass


def need(ok, reason):
    if not ok:
        raise ProofError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()


def physical(path, executable=False):
    path = Path(path)
    need(path.is_absolute() and path.resolve(strict=True) == path and path.is_file() and
         stat.S_ISREG(path.lstat().st_mode), "different physical proof file")
    if executable:
        need(os.access(path, os.X_OK), "missing actual executable tool")
    return path


def digest_file(path, limit=256 * 1024 * 1024):
    path = physical(path)
    size = path.stat().st_size
    need(0 < size <= limit, "unexpected proof file extent")
    h = hashlib.sha256()
    total = 0
    with path.open("rb") as handle:
        while True:
            chunk = handle.read(1 << 20)
            if not chunk:
                break
            total += len(chunk)
            need(total <= size, "proof file changed while reading")
            h.update(chunk)
    need(total == size and path.stat().st_size == size, "different exact proof file size")
    return {"sha256": h.hexdigest(), "bytes": size}


def run(argv, cwd, env, timeout):
    return subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                          capture_output=True, timeout=timeout, check=False)


def saved(result, root, label):
    (root / (label + ".stdout")).write_bytes(result.stdout)
    (root / (label + ".stderr")).write_bytes(result.stderr)
    return {"status": result.returncode, "stdout_sha256": sha(result.stdout),
            "stderr_sha256": sha(result.stderr), "stdout_bytes": len(result.stdout),
            "stderr_bytes": len(result.stderr)}


def read_artifact(path):
    need(digest_file(path) == {"sha256": ARTIFACT_SHA, "bytes": ARTIFACT_BYTES},
         "different exact prior finalized artifact")
    wanted = {"RESULT.json": 8 << 20, "isolated-fragment/native.go": 64 << 10,
              "isolated-fragment/original_fragment.rs": 64 << 10,
              "isolated-fragment/go_memory.rs": 64 << 10,
              "isolated-fragment/main.rs": 64 << 10}
    with zipfile.ZipFile(path, "r") as archive:
        info = archive.infolist()
        need(0 < len(info) <= 128, "unexpected prior artifact inventory extent")
        names = {}
        total = 0
        for item in info:
            name = item.filename
            p = PurePosixPath(name)
            need(name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and
                 name not in names and not item.flag_bits & 1 and item.file_size >= 0,
                 "invalid exact finalized artifact member identity")
            mode = item.external_attr >> 16
            need(item.is_dir() or stat.S_IFMT(mode) in (0, stat.S_IFREG),
                 "nonregular finalized artifact member")
            total += item.file_size
            need(total <= 128 * 1024 * 1024, "prior artifact expanded inventory exceeds bound")
            names[name] = item
        out = {}
        for name, limit in wanted.items():
            item = names.get(name)
            need(item is not None and not item.is_dir() and 0 < item.file_size <= limit,
                 "missing bounded exact prior source/runtime artifact member")
            raw = archive.read(item)
            need(len(raw) == item.file_size, "different finalized proof member size")
            out[name] = raw
    return out


def expected_sources(rows):
    prior = json.loads(rows["RESULT.json"])
    need(prior.get("schema") == "rg-fresh-original-nativewire-fragment-parity/v1" and
         prior.get("compiler_parent") == SOURCE_COMPILER_PARENT and
         prior.get("outcome") == "probe_integrity_or_operation_failure" and
         prior.get("first_reason") == "isolated Rust compiler/runtime require a Go-free PATH with actual linker tools" and
         prior.get("isolated_fragment_runtime") is None and
         prior.get("native_original_application_executed") is False and
         prior.get("rust_application_built_or_executed") is False and
         prior.get("diagnostics_sha256") == DIAGNOSTIC_SHA,
         "different prior source proof or runtime-not-started status")
    original = prior["original"]
    need(original.get("commit") == PIN and original.get("tree") == TREE and
         original.get("go_file") == "protocol/nativewire/read.go" and original.get("go_start") == 16771 and
         original.get("go_end") == 16885 and original.get("declaration_sha256") == DECL_SHA and
         sha(DECL) == DECL_SHA and git_blob(DECL) == DECL_BLOB,
         "different exact original native declaration")
    roster = prior["selected_local_tree"]
    need(roster == {"selected_local_files": 1421, "tracked_files": 1419, "tracked_source_bytes": 35531003,
                    "roster_sha256": LOCAL_ROSTER_SHA},
         "different independently authenticated prior selected source roster")
    a = prior["archive_admission"]
    local = a["focused_local_ir"]
    fragment = a["focused_local_fragment"]
    need(a.get("diagnostic_roster_complete") is True and a.get("diagnostic_typechecked_packages") == 222 and
         a.get("diagnostic_checked_declarations") == 47060 and
         a.get("module_status_counts") == {"manifest_authenticated": 24} and
         a.get("package_status_counts") == {"refused": 92, "source_preflight_checked": 130} and
         a.get("typecheck_started") is False and local.get("root") == ROOT_ID and local.get("checked") is True and
         local.get("blocks") == 1 and local.get("instructions") == 6 and local.get("values") == 4 and
         local.get("places") == 4 and local.get("array_length") == 10 and
         local.get("formal", {}).get("name") == "v" and local.get("formal", {}).get("symbol") == 2 and
         local.get("array_symbol") == 4 and local.get("view_value") == 2 and local.get("call_return_value") == 4 and
         local.get("operations") == {"call": 1, "declare": 1, "load": 1, "slice_view": 1, "store": 1, "zero": 1},
         "different prior actual verified local IR")
    raw = rows["isolated-fragment/original_fragment.rs"]
    memory = rows["isolated-fragment/go_memory.rs"]
    need(fragment.get("declaration", {}).get("id") == ROOT_ID and
         fragment["declaration"].get("declaration_sha256") == DECL_SHA and
         fragment.get("rust_symbol") == SYMBOL and fragment.get("rust_sha256") == FRAGMENT_SHA and
         fragment.get("rust_fragment", "").encode() == raw and sha(raw) == FRAGMENT_SHA and
         fragment.get("compiler_memory_runtime_sha256") == MEMORY_SHA and sha(memory) == MEMORY_SHA and
         git_blob(memory) == MEMORY_BLOB and fragment.get("startup_authority") is False and
         fragment.get("application_authority") is False and
         fragment.get("stock_function") == "encoding/binary.PutUvarint" and
         fragment.get("stock_signature") == "func(buf []byte, x uint64) int" and
         fragment.get("stock_call_span") == {"File":1, "Start":16855, "End":16883} and
         fragment.get("source_call_sha256") == "f5c5c6cc525378ca231f6f23baa557980b30559625d2df10c66204e882ae5b62",
         "different exact retained generated fragment or memory runtime")
    values = {0, 1, (1 << 64) - 1}
    for bit in range(7, 64, 7):
        threshold = 1 << bit
        values.update((threshold-1, threshold, threshold+1))
    values = sorted(values)
    expected = "".join(f"{v} {max(1, (v.bit_length()+6)//7)}\n" for v in values).encode()
    native = b'package main\nimport ("encoding/binary"; "fmt")\n' + DECL + b"\n" + (
        "func main(){for _, v:=range []uint64{" + ",".join(str(v) for v in values) +
        '}{fmt.Printf("%d %d\\n",v,uvarintEncodedLen(v))}}\n').encode()
    harness = ("mod go_memory;\nmod original_fragment;\nfn main(){for &v in &[" +
               ",".join(str(v)+"u64" for v in values) +
               "]{println!(\"{} {}\",v,original_fragment::"+SYMBOL+"(v));}}\n").encode()
    need(len(values) == 30 and len(expected) == 412 and rows["isolated-fragment/native.go"] == native and
         rows["isolated-fragment/main.rs"] == harness,
         "different exact retained isolated native or Rust harness bytes")
    return {"native.go": native, "main.rs": harness, "original_fragment.rs": raw, "go_memory.rs": memory}, expected


def linker_path(root):
    tools = {}
    private = root / "linker-tools"
    private.mkdir(mode=0o700)
    for name in ("cc", "ld", "as", "gcc", "ar", "nm", "ranlib", "strip", "objcopy"):
        found = shutil.which(name)
        if found is None and name not in ("cc", "ld", "as"):
            continue
        need(found is not None, "missing actual required linker tool: " + name)
        actual = physical(Path(found).resolve(strict=True), executable=True)
        (private / name).symlink_to(actual)
        tools[name] = {"path": str(actual), **digest_file(actual)}
    need(shutil.which("go", path=str(private)) is None and
         all(shutil.which(name, path=str(private)) == str(private / name) for name in ("cc", "ld", "as")),
         "private exact linker PATH is not Go-free")
    return private, tools


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--rustc", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    artifact = physical(args.artifact)
    go = physical(args.go, executable=True)
    rustc = physical(args.rustc, executable=True)
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and not out.exists(), "proof output not fresh")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-original-nativewire-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        sources, expected = expected_sources(rows)
        report["source_receipts"] = {name: {"sha256": sha(raw), "bytes": len(raw)} for name, raw in sources.items()}
        report["prior_result_sha256"] = sha(rows["RESULT.json"])
        report["expected"] = {"rows": 30, "bytes": len(expected), "sha256": sha(expected)}
        for name, raw in sources.items():
            with (out / name).open("xb") as handle:
                handle.write(raw)
        private, linker = linker_path(out)
        report["linker_tools"] = linker
        rust_env = dict(os.environ, PATH=str(private), LC_ALL="C", TZ="UTC")
        need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust path unexpectedly contains Go")
        rust_version = run([rustc, "--version"], out, rust_env, 30)
        report["rust_profile"] = saved(rust_version, out, "rust-version")
        need(rust_version.returncode == 0 and rust_version.stdout.startswith(b"rustc 1.93.1 ") and not rust_version.stderr,
             "different actual pinned Rust toolchain")
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        go_env = {"PATH": os.environ["PATH"], "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
                  "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
                  "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
                  "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
                  "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                  "GOTOOLCHAIN": "local", "GOTELEMETRY": "off", "GOPROXY": "off", "GONOPROXY": "none",
                  "GOSUMDB": "off", "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none",
                  "GOINSECURE": "", "LC_ALL": "C", "TZ": "UTC"}
        go_version = run([go, "env", "GOVERSION"], out, go_env, 30)
        report["go_profile"] = saved(go_version, out, "go-version")
        need(go_version.returncode == 0 and go_version.stdout == b"go1.26.3\n" and not go_version.stderr,
             "different actual pinned Go toolchain")
        builds, bins, results = {}, {}, {}
        native_bin = out / "native"
        build = run([go, "build", "-trimpath", "-buildvcs=false", "-o", native_bin, out / "native.go"], out, go_env, 180)
        builds["native"] = saved(build, out, "build-native")
        report["builds"] = builds
        need(build.returncode == 0, "isolated exact native declaration build failed")
        bins["native"] = digest_file(native_bin)
        for label, opt in (("debug", "0"), ("release", "3")):
            binary = out / ("rust-" + label)
            build = run([rustc, "--edition=2021", "-C", "opt-level="+opt, "-C",
                         "linker="+linker["cc"]["path"], "-o", binary, out / "main.rs"], out, rust_env, 180)
            builds[label] = saved(build, out, "build-"+label)
            need(build.returncode == 0, "isolated generated original Rust fragment build failed: "+label)
            bins[label] = digest_file(binary)
        report["binaries"] = bins
        report["runs"] = results
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            result = run([binary], out, go_env if label == "native" else rust_env, 60)
            results[label] = saved(result, out, label)
            need(result.returncode == 0 and result.stdout == expected and not result.stderr,
                 "isolated exact original fragment parity differs: "+label)
        for name, raw in sources.items():
            need(physical(out / name).read_bytes() == raw, "isolated source custody changed")
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            need(digest_file(binary) == bins[label], "isolated executable custody changed")
        for name, row in linker.items():
            actual = physical(Path(row["path"]), executable=True)
            need((private / name).resolve(strict=True) == actual and digest_file(actual) ==
                 {"sha256": row["sha256"], "bytes": row["bytes"]}, "exact linker custody changed")
        need(digest_file(artifact) == {"sha256": ARTIFACT_SHA, "bytes": ARTIFACT_BYTES},
             "prior finalized artifact custody changed")
        report["rust_build_and_run_go_free_path"] = True
        report["outcome"] = "actual_original_fragment_isolated_native_rust_parity"
        return 0
    except (ProofError, OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired, zipfile.BadZipFile) as error:
        report["outcome"] = "runtime_only_proof_failure"
        report["reason"] = str(error)
        return 1
    finally:
        (out / "RESULT.json").write_text(json.dumps(report, sort_keys=True, indent=2)+"\n")
        print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
