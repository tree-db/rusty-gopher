#!/usr/bin/env python3
"""Fresh pinned original nativewire source-only reachability observation."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL = "protocol/nativewire/read.go"
ORIGINAL_BLOB = "a83e49b03cb8150f682fe7637d3095ef34467882"
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
DECL_START, DECL_END = 16771, 16885
DECL_BLOB = "e96d46a681480debd0e6fba6c7b68a6e727ed78e"
WRAPPER = "protocol/nativewire/zz_rg_nativewire_source_probe.go"
COMMAND = "cmd/rg-nativewire-source-probe/main.go"
WRAPPER_BYTES = b"""package nativewire

// RustyGopherSourceProbeUvarintLen is an isolated source-reachability
// wrapper for the pinned original declaration; it is not a product API.
func RustyGopherSourceProbeUvarintLen(v uint64) int {
    return uvarintEncodedLen(v)
}
"""
COMMAND_BYTES = b"""package main

import "treedb.dev/protocol/nativewire"

func main() {
    println(nativewire.RustyGopherSourceProbeUvarintLen(300))
}
"""
COMPILER_PARENT = "c52de06ac537f5e580a4cb4fdeb9d30d7ea7bc4b"

class ProbeError(RuntimeError):
    pass

def need(condition, message):
    if not condition:
        raise ProbeError(message)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode("ascii") + b"\0" + data).hexdigest()

def physical(path, *, directory=False):
    path = Path(path)
    need(path.is_absolute(), f"not an absolute input: {path}")
    need(path.resolve(strict=True) == path, f"nonphysical input: {path}")
    need(path.is_dir() if directory else path.is_file(), f"different input kind: {path}")
    return path

def under(root, relative):
    relative = Path(relative)
    need(not relative.is_absolute() and ".." not in relative.parts, f"invalid generated relative path: {relative}")
    path = physical(root / relative)
    need(path.is_relative_to(root), f"generated path outside output: {relative}")
    return path

def call(args, cwd, env, timeout):
    # Fixed argv; no shell, no native application/Cargo invocations.
    return subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                          capture_output=True, check=False, timeout=timeout)

def git(source, *args):
    result = call(["git", *args], source, None, 120)
    need(result.returncode == 0, f"git source custody failed: {args[0]}: {result.stderr.decode(errors='replace')}")
    return result.stdout

def original_receipt(source):
    need(git(source, "rev-parse", "HEAD").strip().decode() == PIN, "wrong original commit")
    need(git(source, "rev-parse", "HEAD^{tree}").strip().decode() == TREE, "wrong original tree")
    data = physical(source / ORIGINAL).read_bytes()
    mod = physical(source / "go.mod").read_bytes()
    summ = physical(source / "go.sum").read_bytes()
    need(len(data) == 21573 and git_blob(data) == ORIGINAL_BLOB, "different original read.go bytes")
    need(git_blob(mod) == MOD_BLOB and git_blob(summ) == SUM_BLOB, "different pinned Go module manifests")
    need(git_blob(data[DECL_START:DECL_END]) == DECL_BLOB, "different original declaration bytes")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") in (
        b"", b"?? cmd/rg-nativewire-source-probe/main.go\n?? protocol/nativewire/zz_rg_nativewire_source_probe.go\n"
    ), "unexpected original checkout changes")
    return {"commit": PIN, "tree": TREE, "go_file": ORIGINAL, "go_blob": ORIGINAL_BLOB,
            "go_sha256": sha(data), "go_start": DECL_START, "go_end": DECL_END,
            "declaration_sha256": sha(data[DECL_START:DECL_END]),
            "go_mod_sha256": sha(mod), "go_sum_sha256": sha(summ)}

def full_custody(source, receipt):
    need(original_receipt(source) == receipt, "original custody changed")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") ==
         b"?? cmd/rg-nativewire-source-probe/main.go\n?? protocol/nativewire/zz_rg_nativewire_source_probe.go\n",
         "different declared reachability-only additions")
    for path, want in ((WRAPPER, WRAPPER_BYTES), (COMMAND, COMMAND_BYTES)):
        need(physical(source / path).read_bytes() == want, f"different reachability wrapper bytes: {path}")

def save(result, root, label):
    (root / (label + ".stdout")).write_bytes(result.stdout)
    (root / (label + ".stderr")).write_bytes(result.stderr)
    return {"status": result.returncode, "stdout_sha256": sha(result.stdout),
            "stderr_sha256": sha(result.stderr), "stdout_bytes": len(result.stdout),
            "stderr_bytes": len(result.stderr)}

def stream_json(data):
    text = data.decode("utf-8")
    decoder = json.JSONDecoder()
    pos = 0
    rows = []
    while pos < len(text):
        while pos < len(text) and text[pos].isspace():
            pos += 1
        if pos == len(text):
            break
        row, pos = decoder.raw_decode(text, pos)
        need(isinstance(row, dict), "invalid go-list row")
        rows.append(row)
    return rows

def selected_package(rows, source):
    by = {}
    for row in rows:
        path = row.get("ImportPath")
        need(isinstance(path, str) and path not in by, "nonunique selected package row")
        by[path] = row
    native = by.get("treedb.dev/protocol/nativewire")
    entry = by.get("treedb.dev/cmd/rg-nativewire-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "protocol/nativewire"), (entry, "cmd/rg-nativewire-source-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    go_files = native.get("GoFiles") or []
    need("read.go" in go_files and Path(WRAPPER).name in go_files, "original declaration/wrapper not both selected")
    need(entry.get("Name") == "main" and entry.get("GoFiles") == ["main.go"], "different selected command source")
    need("treedb.dev/protocol/nativewire" in (entry.get("Imports") or []), "missing actual wrapper import")
    roster = []
    for path, row in sorted(by.items()):
        module = row.get("Module") or {}
        roster.append({"import": path, "standard": bool(row.get("Standard")),
                       "module": module.get("Path", ""), "version": module.get("Version", ""),
                       "main_module": bool(module.get("Main"))})
    return {"package_count": len(by), "nativewire_go_files": go_files, "roster": roster}

def first_reject(result):
    try:
        row = json.loads(result.stderr)
    except (ValueError, UnicodeDecodeError):
        return None
    return row if isinstance(row, dict) and isinstance(row.get("code"), str) else None

def matched_original_map(source, project, receipt, proof):
    map_file = under(project, "go2rust-rust-source-map.json")
    mapping = json.loads(map_file.read_bytes())
    need(mapping.get("schema") == "go2rust-rust-source-map/v1", "different ordinary source-map schema")
    original = physical(source / ORIGINAL)
    wrapper = physical(source / WRAPPER)
    matches = {"original": [], "wrapper": []}
    for file in mapping.get("files", []):
        data = None
        for row in file.get("ranges", []):
            raw_go = Path(row["go_file"])
            candidate = raw_go if raw_go.is_absolute() else source / raw_go
            if candidate not in (original, wrapper):
                continue
            go_path = physical(candidate)
            if data is None:
                path = under(project, file["path"])
                data = path.read_bytes()
                need(sha(data) == file["sha256"], "physical Rust source-map file digest mismatch")
            if row.get("ownership") != "generated_body":
                continue
            if go_path == original and (row.get("go_start"), row.get("go_end")) != (DECL_START, DECL_END):
                continue
            if go_path == original:
                need(row.get("go_sha256") == receipt["go_sha256"], "wrong original Go source-map digest")
                key = "original"
            else:
                need(row.get("go_sha256") == sha(WRAPPER_BYTES), "wrong wrapper Go source-map digest")
                key = "wrapper"
            a, b = row["rust_start"], row["rust_end"]
            need(isinstance(a, int) and isinstance(b, int) and 0 <= a < b <= len(data),
                 "invalid physical generated Rust function interval")
            need(isinstance(row.get("declaration_id"), str) and row["declaration_id"], "missing actual declaration ID")
            matches[key].append((row, file["path"], data[a:b]))
    need(len(matches["original"]) == 1 and len(matches["wrapper"]) == 1,
         "missing/nonunique actual original and wrapper emitted function ranges")
    row, path, body = matches["original"][0]
    wr, wp, wrapper_body = matches["wrapper"][0]
    symbol = re.findall(rb"\bpub fn (s_[0-9]+_g_uvarintEncodedLen)\(", body)
    need(len(symbol) == 1 and b"Slice::from_array(&(" in body and
         b"__rg_put_buf.set(__rg_put_i," in body and b"__rg_put_x >>= 7" in body,
         "missing actual original fixed-array Put Rust body")
    need(wrapper_body.count(symbol[0] + b"(") == 1, "missing actual wrapper-to-original generated call")
    (proof / "original-body.rs").write_bytes(body)
    (proof / "wrapper-body.rs").write_bytes(wrapper_body)
    (proof / "source-map.json").write_bytes(map_file.read_bytes())
    return {"original": row, "original_rust_path": path, "original_rust_sha256": sha(body),
            "wrapper": wr, "wrapper_rust_path": wp, "wrapper_rust_sha256": sha(wrapper_body)}

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-nativewire-source-probe/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        report["original"] = receipt
        report["reachability_additions"] = {WRAPPER: sha(WRAPPER_BYTES), COMMAND: sha(COMMAND_BYTES)}
        need(not (source / WRAPPER).exists() and not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        (source / COMMAND).parent.mkdir(mode=0o700)
        for path, data in ((WRAPPER, WRAPPER_BYTES), (COMMAND, COMMAND_BYTES)):
            with (source / path).open("xb") as handle:
                handle.write(data)
        full_custody(source, receipt)
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        env = {
            "PATH": os.environ["PATH"],
            "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
            "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
            "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOTOOLCHAIN": "local", "GOTELEMETRY": "off",
            "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
            "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": "",
            "LC_ALL": "C", "TZ": "UTC",
        }
        chosen_go = shutil.which("go", path=env["PATH"])
        need(chosen_go is not None and Path(chosen_go).resolve(strict=True) == go, "compiler Go path differs from checked tool")
        keys = ["GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "GOTOOLCHAIN",
                "GOPROXY", "GOSUMDB", "GOWORK", "GOENV"]
        version = call([go, "env", "-json", *keys], source, env, 120)
        report["profile_command"] = save(version, out, "profile")
        need(version.returncode == 0, "actual Go profile unavailable")
        profile = json.loads(version.stdout)
        # Go 1.26.3 envcmd reports cfg.EnvFile() as an empty path when
        # the process GOENV is explicitly off; the launch env above stays off.
        expected_profile = {"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64",
                            "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "local",
                            "GOPROXY": "off", "GOSUMDB": "off", "GOWORK": "off", "GOENV": ""}
        need(isinstance(profile, dict), "different actual profile JSON shape")
        # Measurement-only: preserve strict equality and the exact
        # requested configuration. Expose only the fixed public profile
        # fields; never print an unexpected path, URL, or other value.
        def public_profile_value(key, value):
            if value is None:
                return None
            if key in {"GOPROXY", "GOSUMDB", "GOWORK", "GOENV"}:
                return value if value in ("", "off") else "<non-off-value>"
            if not isinstance(value, str) or not re.fullmatch(r"[A-Za-z0-9_.+-]{0,40}", value):
                return "<noncanonical-value>"
            return value
        observed = {key: public_profile_value(key, profile.get(key)) for key in expected_profile}
        report["profile_observed"] = observed
        report["profile_expected"] = expected_profile
        report["profile_unexpected_key_count"] = len(set(profile) - set(expected_profile))
        need(profile == expected_profile, "different actual ordinary cache-only profile: " +
             json.dumps({"expected": expected_profile, "observed": observed,
                         "unexpected_key_count": report["profile_unexpected_key_count"]}, sort_keys=True))
        report["profile"] = profile
        # The compiler always keeps its cache-only policy. Only this
        # separately authorized setup obtains pinned module source from
        # the ordinary public Go proxy/checksum service, no direct VCS.
        setup = dict(env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
        downloaded = call([go, "mod", "download", "-json"], source, setup, 900)
        report["cache_setup"] = save(downloaded, out, "cache")
        full_custody(source, receipt)
        if downloaded.returncode != 0:
            # A failed setup has no verified pinned checksum receipt. Never
            # classify it as an ordinary checked-source blocker, regardless
            # of the text of a downloader or checksum error.
            reason = downloaded.stderr.decode(errors="replace")
            if not reason:
                try:
                    reason = next((row["Error"] for row in stream_json(downloaded.stdout) if row.get("Error")), "")
                except (ProbeError, ValueError, UnicodeDecodeError):
                    reason = downloaded.stdout.decode(errors="replace")
            report["cache_setup_failure_detail"] = reason
            raise ProbeError("module cache setup failed before verified pinned checksum receipts")
        pins = {tuple(line.split()) for line in (source / "go.sum").read_text().splitlines()}
        need(all(len(pin) == 3 for pin in pins), "invalid pinned Go checksum rows")
        cache_rows = []
        for row in stream_json(downloaded.stdout):
            path, version = row.get("Path"), row.get("Version")
            need(isinstance(path, str) and isinstance(version, str) and not row.get("Error"),
                 "invalid actual module cache receipt")
            for file_key, sum_key, pinned_version in (
                ("Zip", "Sum", version), ("GoMod", "GoModSum", version + "/go.mod")
            ):
                digest = row.get(sum_key)
                if row.get(file_key) or digest:
                    need(isinstance(digest, str) and (path, pinned_version, digest) in pins,
                         f"downloaded module receipt is absent from pinned go.sum: {path}@{pinned_version}")
            cache_rows.append({"path": path, "version": version,
                               "sum": row.get("Sum", ""), "go_mod_sum": row.get("GoModSum", "")})
        report["cache_modules"] = cache_rows
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-nativewire-source-probe"],
                      source, env, 900)
        report["go_list"] = save(listed, out, "go-list")
        full_custody(source, receipt)
        if listed.returncode != 0:
            report["outcome"] = "go_list_blocked"
            report["first_reason"] = listed.stderr.decode(errors="replace")
            exit_code = 0
            return exit_code
        report["selection"] = selected_package(stream_json(listed.stdout), source)
        project, diagnostics = out / "generated", out / "diagnostics.json"
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-nativewire-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        if translated.returncode != 0:
            reject = first_reject(translated)
            report["first_reject"] = reject
            report["first_reason"] = translated.stderr.decode(errors="replace")
            if diagnostics.is_file() and not diagnostics.is_symlink():
                report["diagnostics_sha256"] = sha(diagnostics.read_bytes())
            need(translated.returncode == 2 and reject is not None and not project.exists(),
                 "unexpected source probe failure or partial output")
            # This evidence run specifically investigates the measured
            # typed-ir-source admission boundary. Other rejection codes
            # (including publication failure) are not qualified outcomes.
            need(reject["code"] == "typed-ir-source",
                 "structured compiler rejection is outside the measured source boundary")
            report["outcome"] = "ordinary_source_blocked"
            exit_code = 0
            return exit_code
        physical(project, directory=True)
        under(project, "Cargo.toml")
        report["generated_original"] = matched_original_map(source, project, receipt, out)
        report["outcome"] = "ordinary_generated_original_source"
        exit_code = 0
        return exit_code
    except (ProbeError, OSError, ValueError, KeyError, subprocess.TimeoutExpired) as error:
        report["outcome"] = "probe_integrity_or_operation_failure"
        report["first_reason"] = str(error)
        return exit_code
    finally:
        (out / "RESULT.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
        print(json.dumps({"outcome": report["outcome"], "native_original_executed": False,
                          "rust_application_built_or_executed": False,
                          "first_reason": report.get("first_reason", "")}, sort_keys=True))

if __name__ == "__main__":
    sys.exit(main())
