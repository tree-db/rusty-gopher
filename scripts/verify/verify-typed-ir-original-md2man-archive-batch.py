#!/usr/bin/env python3
"""Collect actual archive-aware compiler failure batches from unchanged go-md2man.

The original source and pinned module bytes are restored from the independent
#908 actual artifact. No original native executable is rebuilt or run.
"""
from __future__ import annotations
import hashlib
import io
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile
import time
import zipfile

COMMIT = "441631534462b74c098953dbd8d5f6210994b0bf"
TREE = "aeb579a09debc72a140260668864895c521aa0fc"
MODULE = "github.com/cpuguy83/go-md2man/v2"
DEP = "github.com/russross/blackfriday/v2"
VERSION = "v2.1.0"
SUM = "h1:JIOH55/0cWyOuilr9/qlrm0BSXldqnqwMsf35Ld67mk="
MODSUM = "h1:+Rmxgy9KzJVeS9/2gXHxylqXiyQDYRxCVz55jmeOWTM="
PINNED = {
    "md2man.go": "4ff873b8e7676988af2f0373df0a7cb275bf70ca",
    "md2man/debug.go": "0ec4b12c75d07021b534456c86566c9293af6576",
    "md2man/md2man.go": "62d91b77d5823d3bfa8118bb255e5d2a4c714fc8",
    "md2man/roff.go": "96a80c99b8a63897e15f9e8e99324d7e583731ca",
    "md2man/roff_test.go": "acde9948c3ba1cb005c3a41e14adb58da1d41358",
    "LICENSE.md": "1cade6cef6a1cb8efdf8549d709a99734c454630",
    "go.mod": "12e550d6ce514304d6990b307363106234a73328",
    "go.sum": "502a072c0ab7c14b338aad69a07f349b358f0fc9",
}
RETAINED_ARTIFACT = 17841914456
RETAINED_SHA = "863a5ba76978a0e42ed402b2a64e9d44e2aeb7bc42b9f8bf31762f82bb4edfa2"
RETAINED_MEMBERS = {
    "git-archive.stdout": "01ffa223e23093dbd2e72a5e09c10ce361c3e76552a3874f870d02ecb637b35e",
    "blackfriday-source.zip": "7852750d58a053ce38b01f2c203208817564f552ebf371b2b630081d7004c6ae",
    "blackfriday.go.mod": "c39547cce6e866e8cfa395d2937bce30801cd07f0b901c2133248f1fba12f58d",
    "native-stdin.stdout": "833360a7a2d5debeab50f2cce7f3db8f2b122e9ee6e4909187233c86acec0834",
    "native-file-output.roff": "5703ccd9ea00c1995c806a0f0e9e122a479519a865fc7731924a14e958955ec8",
    "sample-stdin.md": "5682eef26860a99bb0f2ea98a7c1d32b1dfdf1de71b9545f56cf3e5a70d96783",
    "sample-file.md": "69d907f5ce2e4981654af87134d3651ee05d039bad1ee14cd9894fcb69dd6927",
    "result.json": "a94310ddffd172f46ed1ae7a4db58571403b078b35b92c2c4a883f5d7f4ec59c",
    "selected-original.json": "416fb3a06bf8c65a2a8681f389b44e5d85d58d8132e4a4cef033b15ac67f1e7a",
    "dependency-members.json": "e2a4fc9f508dc96a03caac663f7476b1d1e40bc3a296bf214534738ffd151e73",
    "original-tracked.json": "21961cf8a666b3f0e61c6953afa36b1d3ae9f19d5b4a9eba27c8677fc511df8a",
}
STDIN = b"# SAMPLE(1)\n\n## NAME\n\nsample - convert Markdown\n\n## DESCRIPTION\n\nA **bold** word and a [link](https://example.invalid).\n"
FILE = b"# SIMPLE(1)\n\n## OPTIONS\n\n* First\n* Second\n\n    code block\n"

def need(condition, detail):
    if not condition:
        raise RuntimeError(detail)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def git_hash(kind, data):
    return hashlib.sha1(f"{kind} {len(data)}\0".encode("ascii") + data).hexdigest()

def save_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="utf-8")

def parse_stream(raw):
    text = raw.decode("utf-8")
    decoder = json.JSONDecoder()
    rows = []
    at = 0
    while at < len(text):
        while at < len(text) and text[at].isspace():
            at += 1
        if at == len(text):
            break
        row, at = decoder.raw_decode(text, at)
        rows.append(row)
    return rows

def read_regular(path, owner):
    path = Path(path)
    need(path.resolve(strict=True) == path and path.is_relative_to(owner), f"noncanonical source {path}")
    need(stat.S_ISREG(path.stat().st_mode), f"not regular source {path}")
    return path.read_bytes()

def main():
    need(len(sys.argv) == 4, "usage: retry ... <compiler> <fresh-evidence> <retained-artifact.zip>")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    evidence = Path(sys.argv[2])
    need(evidence.is_absolute() and not evidence.exists(), "fresh absolute evidence path required")
    evidence.mkdir()
    prior = Path(sys.argv[3]).resolve(strict=True).read_bytes()
    need(len(prior) == 166311 and sha(prior) == RETAINED_SHA, "different retained original proof")
    with zipfile.ZipFile(io.BytesIO(prior)) as archive:
        names = archive.namelist()
        need(len(names) == 59 and len(set(names)) == 59, "different retained original proof inventory")
        retained = {name: archive.read("evidence/" + name) for name in RETAINED_MEMBERS}
        for name, expected in RETAINED_MEMBERS.items():
            need(sha(retained[name]) == expected, "different retained proof member " + name)
        for name in ("native-stdin.stderr", "native-file.stdout", "native-file.stderr"):
            need(archive.read("evidence/" + name) == b"", "different retained native empty stream")
        commit_raw = archive.read("evidence/git-commit-object.stdout")
        need(git_hash("commit", commit_raw) == COMMIT and commit_raw.startswith(f"tree {TREE}\n".encode()),
             "different retained original commit object")
    old_result = json.loads(retained["result.json"])
    need(old_result.get("stage") == "measured-explicit-translation-refusal" and not old_result.get("application_parity"),
         "different prior native/reference stage")
    for name in ("native-build", "native-stdin", "native-file"):
        need(old_result["processes"][name]["status"] == 0, "different retained native process outcome")
    need(retained["sample-stdin.md"] == STDIN and retained["sample-file.md"] == FILE, "different frozen retained workload")
    need(sha(STDIN) == "5682eef26860a99bb0f2ea98a7c1d32b1dfdf1de71b9545f56cf3e5a70d96783" and
         sha(FILE) == "69d907f5ce2e4981654af87134d3651ee05d039bad1ee14cd9894fcb69dd6927",
         "different frozen CLI inputs")
    state = {"schema": "rg-original-md2man-baseline/v1", "upstream_commit": COMMIT,
             "upstream_tree": TREE, "compiler_sha256": sha(compiler.read_bytes()),
             "inputs": {"stdin_sha256": sha(STDIN), "file_sha256": sha(FILE)},
             "retained_artifact": RETAINED_ARTIFACT, "retained_sha256": RETAINED_SHA,
             "native_reexecution": False, "stage": "setup", "processes": {}}
    save_json(evidence / "result.json", state)
    def stage(name):
        state["stage"] = name
        save_json(evidence / "result.json", state)
    def run(label, args, cwd, env, wanted=None, data=None, limit=90):
        started = time.monotonic()
        try:
            p = subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                               input=data, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                               timeout=limit, check=False)
        except subprocess.TimeoutExpired as exc:
            (evidence / (label + ".stdout")).write_bytes(exc.stdout or b"")
            (evidence / (label + ".stderr")).write_bytes(exc.stderr or b"")
            state["processes"][label] = {"status": "timeout", "elapsed_seconds": time.monotonic() - started}
            save_json(evidence / "result.json", state)
            raise
        result = {"status": p.returncode, "elapsed_seconds": time.monotonic() - started,
                  "stdout_sha256": sha(p.stdout), "stderr_sha256": sha(p.stderr)}
        (evidence / (label + ".stdout")).write_bytes(p.stdout)
        (evidence / (label + ".stderr")).write_bytes(p.stderr)
        state["processes"][label] = result
        save_json(evidence / "result.json", state)
        if wanted is not None:
            need(p.returncode == wanted, f"{label} returned {p.returncode}, expected {wanted}")
        return p
    with tempfile.TemporaryDirectory(prefix="rg-md2man-") as tmp:
        root = Path(tmp).resolve()
        upstream, cache, home, empty = (root / n for n in ("upstream", "modcache", "home", "empty"))
        for p in (upstream, cache, home, empty):
            p.mkdir()
        go = shutil.which("go")
        rustup = shutil.which("rustup")
        need(go and rustup, "required local tools unavailable")
        go_env = dict(os.environ)
        go_env.update({"GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off", "GOFLAGS": "",
                       "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                       "GOMAXPROCS": "2", "GOEXPERIMENT": "", "GODEBUG": "", "GOFIPS140": "off",
                       "GOCACHEPROG": "", "GO111MODULE": "on", "GOMODCACHE": str(cache),
                       "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
                       "GONOSUMDB": "none", "GOPRIVATE": "", "GOVCS": "*:off",
                       "GOTELEMETRY": "off"})
        bare_env = {"PATH": "", "HOME": str(home), "LANG": "C", "LC_ALL": "C"}
        version = run("go-version", [go, "version"], root, go_env, 0).stdout
        need(version == b"go version go1.26.3 linux/amd64\n", "wrong Go version")
        stage("retained-original-source")
        tracked = json.loads(retained["original-tracked.json"])
        file_rows = tracked["files"]
        need(tracked["trees"]["."] == TREE, "different retained root")
        for name, oid in PINNED.items():
            need(file_rows.get(name, {}).get("git_blob") == oid, f"missing frozen original source {name}")
        restored = set()
        with tarfile.open(fileobj=io.BytesIO(retained["git-archive.stdout"]), mode="r:") as original:
            for member in original.getmembers():
                name = member.name
                need(name and not name.startswith("/") and ".." not in Path(name).parts, "invalid retained original path")
                dst = upstream / name
                if member.isdir():
                    dst.mkdir(parents=True, exist_ok=True)
                    continue
                need(member.isfile() and name in file_rows and name not in restored, "unexpected retained original member")
                body = original.extractfile(member).read()
                row = file_rows[name]
                need(sha(body) == row["sha256"] and git_hash("blob", body) == row["git_blob"] and len(body) == row["bytes"],
                     "different retained original blob " + name)
                dst.parent.mkdir(parents=True, exist_ok=True)
                dst.write_bytes(body)
                os.chmod(dst, 0o755 if row["mode"] == "100755" else 0o644)
                restored.add(name)
        need(restored == set(file_rows), "incomplete retained source restoration")
        def verify_source():
            actual=set()
            for file in upstream.rglob("*"):
                need(not file.is_symlink(), "unexpected changed source symlink")
                if file.is_dir():
                    continue
                name=file.relative_to(upstream).as_posix()
                need(name in file_rows, "unexpected changed original input "+name)
                body=read_regular(file,upstream)
                need(sha(body)==file_rows[name]["sha256"],"changed original input "+name)
                actual.add(name)
            need(actual==set(file_rows),"incomplete actual original source")
        verify_source()
        original_sum=(upstream/"go.sum").read_bytes()
        need(original_sum==(f"{DEP} {VERSION} {SUM}\n{DEP} {VERSION}/go.mod {MODSUM}\n").encode(),
             "different retained original dependency roster")
        save_json(evidence/"restored-original.json", {"source_archive_sha256": RETAINED_MEMBERS["git-archive.stdout"],
                  "source_inventory_sha256": RETAINED_MEMBERS["original-tracked.json"], "upstream_tree": TREE,
                  "upstream_commit":COMMIT, "files":file_rows})
        stage("one-pinned-module")
        local_proxy=root/"retained-proxy"
        proxy_dir=local_proxy/DEP/"@v"
        proxy_dir.mkdir(parents=True)
        (proxy_dir/(VERSION+".zip")).write_bytes(retained["blackfriday-source.zip"])
        (proxy_dir/(VERSION+".mod")).write_bytes(retained["blackfriday.go.mod"])
        # Prior raw .info bytes were not retained. The exact actual selected
        # Module version and Time are retained. Reconstruct only this metadata,
        # not source or module contents. The archive/mod hashes are original.
        prior_selected=json.loads(retained["selected-original.json"])
        prior_module=prior_selected[DEP]["Module"]
        need(prior_module.get("Version")==VERSION and prior_module.get("Time")=="2020-10-27T03:47:54Z",
             "different retained dependency metadata")
        info=(json.dumps({"Version":VERSION,"Time":prior_module["Time"]},separators=(",",":"))+"\n").encode()
        (proxy_dir/(VERSION+".info")).write_bytes(info)
        save_json(evidence/"local-proxy-info.json", {"reconstructed":True,"source":"retained actual Go-list Module metadata",
                  "Version":VERSION,"Time":prior_module["Time"],"sha256":sha(info)})
        download_env=dict(go_env,GOPROXY="file://"+str(local_proxy))
        dl=run("module-restore", [go,"mod","download","-json",f"{DEP}@{VERSION}"],
               upstream,download_env,0)
        dep = json.loads(dl.stdout)
        need(dep.get("Path") == DEP and dep.get("Version") == VERSION and
             dep.get("Sum") == SUM and dep.get("GoModSum") == MODSUM and not dep.get("Error"),
             "different downloaded dependency identity")
        zraw = read_regular(Path(dep["Zip"]), cache)
        mraw = read_regular(Path(dep["GoMod"]), cache)
        need(zraw==retained["blackfriday-source.zip"] and mraw==retained["blackfriday.go.mod"],"different restored module bytes")
        dep_root = Path(dep["Dir"])
        need(dep_root.resolve(strict=True) == dep_root and dep_root.is_relative_to(cache), "different dep cache directory")
        prefix = f"{DEP}@{VERSION}/"
        archive = {}
        with zipfile.ZipFile(io.BytesIO(zraw)) as z:
            for f in z.infolist():
                need(not f.is_dir() and f.filename.startswith(prefix), "unexpected archive member")
                name = f.filename[len(prefix):]
                need(name and not name.startswith("/") and ".." not in Path(name).parts and name not in archive,
                     "invalid archive path")
                body = z.read(f)
                need(read_regular(dep_root / name, dep_root) == body, f"dependency extract mismatch {name}")
                archive[name] = {"sha256": sha(body), "bytes": len(body)}
            need(z.read(prefix + "go.mod") == mraw, "different original module manifest")
        need(archive==json.loads(retained["dependency-members.json"]),"different restored archive member inventory")
        save_json(evidence / "dependency-members.json", archive)
        run("module-verify", [go, "mod", "verify"], upstream, go_env, 0)
        need((upstream / "go.sum").read_bytes() == original_sum, "go.sum changed during dependency acquisition")
        stage("actual-package-selection")
        run("go-env", [go, "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED",
                       "GOENV", "GOMODCACHE", "GOPROXY", "GODEBUG"], upstream, go_env, 0)
        listed = run("go-list", [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", "."],
                     upstream, go_env, 0, limit=180)
        rows = parse_stream(listed.stdout)
        need(rows and all(not r.get("Error") and not r.get("DepsErrors") and not r.get("Incomplete") for r in rows),
             "incomplete actual original Go package graph")
        selected = {}
        for row in rows:
            if row.get("Standard") and row.get("Goroot"):
                continue
            path = row["ImportPath"]
            owner = row.get("Module", {})
            need(path not in selected and not owner.get("Replace"), f"unexpected package identity {path}")
            if owner.get("Main"):
                need(owner["Path"] == MODULE, f"different actual main module {path}")
                source_root, roster = upstream, file_rows
            else:
                # Go-list fields can be absent for an older module. The exact downloaded
                # archive and original go.sum already authenticate these bytes independently.
                # Preserve the actual metadata as-is so any compiler-specific refusal is observed,
                # rather than imposing the compiler's narrower admission policy in the oracle.
                need(owner.get("Path") == DEP and owner.get("Version") == VERSION and
                     owner.get("Sum", "") in {"", SUM} and owner.get("GoModSum", "") in {"", MODSUM} and
                     owner.get("Dir") == str(dep_root), f"unapproved dependency {path}")
                source_root, roster = dep_root, archive
            current = []
            for file in row.get("GoFiles", []):
                physical = Path(row["Dir"]) / file
                raw = read_regular(physical, source_root)
                rel = physical.relative_to(source_root).as_posix()
                need(rel in roster and roster[rel]["sha256"] == sha(raw), f"unbound original selected file {path}/{rel}")
                current.append({"path": rel, "sha256": sha(raw)})
            need(current, f"missing actual source for {path}")
            selected[path] = {"owner": owner["Path"], "source": current, "GoVersion": owner.get("GoVersion"),
                              "DefaultGODEBUG": row.get("DefaultGODEBUG", ""), "Imports": row.get("Imports", []),
                              "Module": owner}
        need(set(selected) == {MODULE, MODULE + "/md2man", DEP}, "selected original command graph differed")
        def semantic_selection(selection):
            result={}
            for name,row in selection.items():
                module=dict(row["Module"])
                # Physical source restoration and transport files have new
                # paths. Preserve actual selected package identities, language,
                # versions, hashes, imports and defaults independently.
                for field in ("Dir","GoMod"):
                    module.pop(field,None)
                result[name]={**row,"Module":module}
            return result
        need(semantic_selection(selected)==semantic_selection(prior_selected),
             "different actual selected original package metadata after restoration")
        save_json(evidence / "selected-original.json", selected)
        verify_source()
        stage("retained-native-reference")
        native = root / "native-md2man"
        (evidence / "sample-stdin.md").write_bytes(STDIN)
        (evidence / "sample-file.md").write_bytes(FILE)
        def jobs(kind, exe):
            stdin = run(kind + "-stdin", [exe], empty, bare_env, 0, data=STDIN)
            in_path, out_path = root / (kind + "-input.md"), root / (kind + "-output.roff")
            need(not in_path.exists() and not out_path.exists(), "expected fresh file workload")
            in_path.write_bytes(FILE)
            file = run(kind + "-file", [exe, "-in", in_path, "-out", out_path], empty, bare_env, 0)
            need(out_path.is_file(), f"{kind} missing actual output file")
            raw = out_path.read_bytes()
            need(stdin.stdout and raw, f"{kind} empty actual roff output")
            (evidence / (kind + "-file-output.roff")).write_bytes(raw)
            return stdin.stdout, stdin.stderr, file.stdout, file.stderr, raw
        oracle=(retained["native-stdin.stdout"],b"",b"",b"",retained["native-file-output.roff"])
        (evidence/"retained-native-stdin.stdout").write_bytes(oracle[0])
        (evidence/"retained-native-file-output.roff").write_bytes(oracle[4])
        save_json(evidence/"retained-native-reference.json", {"artifact":RETAINED_ARTIFACT,"artifact_sha256":RETAINED_SHA,
                  "processes":{name:old_result["processes"][name] for name in ("native-build","native-stdin","native-file")},
                  "native_reexecution":False})
        stage("actual-archive-batch-translation")
        crate = root / "rust-crate"
        report_path = evidence / "actual-batch-diagnostics.json"
        need(not report_path.exists() and not report_path.is_symlink(), "batch report not fresh")
        tr = run("translate", [compiler, "translate", "--backend", "typed-ir", "--source", upstream,
                               "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", crate,
                               "--diagnostics", report_path, "--diagnostic-scope", "selected"],
                 root, go_env, limit=600)
        verify_source()
        if tr.returncode != 0:
            need(tr.returncode == 2 and not crate.exists() and not crate.is_symlink(),
                 "unexpected or non-atomic compiler failure")
            refusal = json.loads(tr.stderr)
            need(isinstance(refusal, dict) and refusal.get("code") and refusal.get("detail"),
                 "no explicit compiler diagnostic")
            state["translation_refusal"] = refusal
            state["application_parity"] = False
            stage("measured-explicit-translation-refusal")
            # Retain the actual structured stdout and raw report. A checked
            # declaration/body probe is not successful whole-program Rust.
            raw_report = read_regular(report_path, evidence)
            report = json.loads(raw_report)
            need(report["schema"] == "go2rust-typed-ir-diagnostics/v1" and report["status"] == "failed" and
                 report["scope"] == "selected" and report["normal_failure"] == refusal,
                 "different actual archive failure batch or original normal diagnostic")
            pin = report.get("archived_source_input")
            functions = report["functions"]
            need(isinstance(functions, list) and not report.get("override_candidates") and
                 not report.get("override_batch_risks"), "invalid actual original inventory or archive manual grant")
            state["diagnostic_report_sha256"] = sha(raw_report)
            state["diagnostic_graph_state"] = report["graph_state"]
            state["diagnostic_summary"] = report["summary"]
            state["diagnostic_scope"] = "selected"
            state["diagnostic_emission_evidence_present"] = report.get("emission") is not None
            if pin is not None:
                need(isinstance(pin, dict) and pin["GoModSHA"] == sha(read_regular(upstream/"go.mod",upstream)) and
                     pin["GoSumSHA"] == sha(read_regular(upstream/"go.sum",upstream)),
                     "different actual authenticated archive diagnostic source receipt")
            expected = {}
            local_pins = {}
            for package, owner in selected.items():
                for leaf in owner["source"]:
                    logical = leaf["path"] if owner["owner"] == MODULE else f"@modules/{DEP}@{VERSION}/" + leaf["path"]
                    need(logical not in expected, "duplicate expected original diagnostic path")
                    expected[logical] = (package, leaf["sha256"])
                    if owner["owner"] == MODULE:
                        local_pins[logical] = leaf["sha256"]
            if pin is not None:
                need(pin["LocalSourceSHA"] == local_pins and pin["Modules"] == [{
                     "Path": DEP, "Version": VERSION, "Sum": SUM, "GoModSum": MODSUM,
                     "Language": "", "Packages": [DEP]}],
                     "different actual archive diagnostic local/module source identity")
            if not functions:
                need(all(v == 0 for v in report["summary"].values()),
                     "empty actual inventory has nonzero declaration counts")
                # An actual source/setup/global failure can legitimately
                # preclude an independent declaration inventory. Preserve
                # it as a measured normal refusal, not as a useful batch.
                state["diagnostic_inventory_available"] = False
                stage("measured-global-or-incomplete-batch-refusal")
                print("MEASURED_TRANSLATION_REFUSAL", json.dumps(refusal, sort_keys=True))
                print("MEASURED_DIAGNOSTIC_INVENTORY_UNAVAILABLE")
                return
            need(pin is not None, "declaration inventory has no authenticated archive source receipt")
            state["diagnostic_inventory_available"] = True
            counts = {}
            seen_ids = set()
            grouped = {}
            for row in functions:
                logical, identity = row["go_file"], row["id"]
                need(identity and identity not in seen_ids and logical in expected and
                     (row["package"], row["go_sha256"]) == expected[logical],
                     "different source identity in original diagnostic declaration")
                seen_ids.add(identity)
                need(not row.get("manual_contract") and row["function"] and row["go_signature"] and
                     row["line"] > 0 and row["column"] > 0 and
                     re.fullmatch(r"[0-9a-f]{64}", row["declaration_sha256"]),
                     "invalid checked declaration/provenance or archive manual authority")
                status = row["status"]
                counts[status] = counts.get(status, 0) + 1
                if isinstance(row.get("failure"), dict):
                    failure = row["failure"]
                    key = (failure.get("stage",""), failure.get("code",""), failure.get("detail",""))
                    grouped.setdefault(key, []).append({"id":identity, "package":row["package"],
                        "function":row["function"], "go_file":logical, "line":row["line"],
                        "column":row["column"], "reachability":row["reachability"]})
            need(all(report["summary"].get(k) == v for k,v in counts.items()) and
                 all(v == counts.get(k,0) for k,v in report["summary"].items()),
                 "different actual diagnostic row count summary")
            groups = [{"stage":k[0],"code":k[1],"detail":k[2],"declarations":v}
                      for k,v in sorted(grouped.items())]
            save_json(evidence/"diagnostic-groups.json",groups)
            state["diagnostic_group_count"] = len(groups)
            stage("measured-archive-batch-refusal")
            print("MEASURED_TRANSLATION_REFUSAL", json.dumps(refusal, sort_keys=True))
            print("MEASURED_DIAGNOSTIC_SUMMARY", json.dumps(report["summary"], sort_keys=True))
            return
        need(crate.is_dir() and not tr.stderr and not report_path.exists(), "unexpected successful translator output")
        source_manifest = read_regular(crate / "go2rust-manifest.json", crate)
        (evidence / "generated-manifest.json").write_bytes(source_manifest)
        manifest = json.loads(source_manifest)
        expected_go = {}
        for path, owner in selected.items():
            for leaf in owner["source"]:
                logical = leaf["path"] if owner["owner"] == MODULE else f"@modules/{DEP}@{VERSION}/" + leaf["path"]
                expected_go[logical] = (path, leaf["sha256"])
        mapped = {}
        for f in manifest["files"]:
            logical = f["go"]
            need(logical in expected_go and logical not in mapped, "wrong generated original mapping")
            package, digest = expected_go[logical]
            rust = "src/go/" + logical.removesuffix(".go") + ".rs"
            need(f["rust"] == rust and f["package"] == package and f["sha256"] == digest and
                 f["role"] == "production", f"wrong physical Rust counterpart: {logical}")
            read_regular(crate / rust, crate)
            mapped[logical] = rust
        need(set(mapped) == set(expected_go), "missing compiled original counterparts")
        # Only current dependency-free ordinary typed-IR crates are qualified by
        # this isolated Cargo runner. Nothing is fetched for Rust.
        need((crate / "Cargo.toml").read_text() == '[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n',
             "unexpected Rust dependency/build topology")
        need((crate / "Cargo.lock").read_text() == '# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',
             "unexpected Rust lock topology")
        for ancestor in [crate, *crate.parents]:
            need(not (ancestor / ".cargo").exists(), "unexpected Cargo ancestor config")
        retained = evidence / "translated-crate"
        retained.mkdir()
        generated = {}
        rust_leaves = []
        for p in sorted(crate.rglob("*")):
            rel = p.relative_to(crate).as_posix()
            need(not p.is_symlink() and p.resolve(strict=True) == p, f"noncanonical generated input {rel}")
            if p.is_dir():
                need(rel == "src" or rel.startswith("src/"), f"unexpected generated directory {rel}")
                continue
            body = read_regular(p, crate)
            if rel.startswith("src/"):
                need(rel.endswith(".rs") and not any(c in rel for c in " \t\r\n\\:"), f"unexpected Rust input {rel}")
                rust_leaves.append(rel)
            else:
                need("/" not in rel and (rel in {"Cargo.toml", "Cargo.lock", "LICENSE-Go", "PATENTS-Go"} or
                     rel.startswith("go2rust-") and rel.endswith(".json")), f"unexpected generated root input {rel}")
            target = retained / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(body)
            generated[rel] = {"sha256": sha(body), "bytes": len(body)}
        rust_leaves.sort()
        need(set(mapped.values()).issubset(rust_leaves) and "src/main.rs" in rust_leaves, "missing Rust source leaf")
        save_json(evidence / "generated-inventory.json", generated)
        need(not native.exists(), "unexpected historical native executable")
        upstream.rename(root / "detached-source")
        cache.rename(root / "detached-cache")
        rustbin = Path(run("rustc-path", [rustup, "which", "rustc"], root, go_env, 0).stdout.decode().strip()).parent
        tools, cargo_home = root / "rust-tools", root / "cargo-home"
        tools.mkdir()
        cargo_home.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            tool = rustbin / name if name in {"cargo", "rustc", "rustdoc"} else Path(shutil.which(name) or "")
            need(tool.is_absolute() and tool.is_file(), f"missing Rust build tool {name}")
            (tools / name).symlink_to(tool.resolve())
        need(not (tools / "go").exists(), "Go absent check failed")
        rust_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(cargo_home),
                    "LANG": "C", "CARGO_BUILD_JOBS": "1", "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0"}
        rust_version = run("rustc-version", [tools / "rustc", "-vV"], root, rust_env, 0).stdout
        need(b"release: 1.93.1\n" in rust_version and b"host: x86_64-unknown-linux-gnu\n" in rust_version, "wrong Rust toolchain")
        stage("actual-rust-qualification")
        for profile in ("debug", "release"):
            target = root / ("target-" + profile)
            need(not target.exists() and not target.is_symlink(),"Rust target not fresh")
            args = [tools / "cargo", "build", "--offline", "--locked", "--target-dir", target, "--message-format=json"]
            if profile == "release":
                args.append("--release")
            rust = run(profile + "-cargo", args, crate, rust_env, limit=180)
            if rust.returncode != 0:
                state["application_parity"] = False
                stage("measured-rust-compile-failure")
                return
            msgs = [json.loads(line) for line in rust.stdout.splitlines()]
            need([m["success"] for m in msgs if m.get("reason")=="build-finished"]==[True],
                 "missing actual successful Rust build record")
            records=[m for m in msgs if m.get("reason")=="compiler-artifact" and m.get("executable")]
            need(len(records)==1,"ambiguous actual Rust executable record")
            row=records[0]
            exe=target/profile/"go2rust-output"
            need(row["target"]["kind"]==["bin"] and row["target"]["name"]=="go2rust-output" and
                 row["profile"]["test"] is False and row["fresh"] is False and
                 Path(row["manifest_path"])==crate/"Cargo.toml" and Path(row["target"]["src_path"])==crate/"src/main.rs" and
                 Path(row["executable"])==exe and exe.is_file() and exe.resolve(strict=True)==exe,
                 "different fresh actual Rust executable")
            deps=exe.parent/"deps"
            need(deps.resolve(strict=True)==deps,"noncanonical actual Rust deps path")
            linked=[p for p in deps.iterdir() if re.fullmatch(r"go2rust_output-[0-9a-f]+",p.name)
                    and not p.is_symlink() and p.is_file() and p.samefile(exe)]
            need(len(linked)==1,"no unique linked compiler executable")
            depfile=linked[0].with_suffix(".d")
            depraw=read_regular(depfile,deps)
            (evidence/(profile+"-rustc-dep-info")).write_bytes(depraw)
            prefix=str(linked[0]).replace("\\","\\\\").replace(" ","\\ ")+": "
            rules=[line[len(prefix):] for line in depraw.decode().splitlines() if line.startswith(prefix)]
            need(len(rules)==1,"no unique actual executable dependency rule")
            found=[]
            for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+",rules[0]):
                path=crate/re.sub(r"\\(.)",r"\1",token)
                need(path.resolve(strict=True)==path and path.is_relative_to(crate),"unbound actual Rust source dependency")
                found.append(path.relative_to(crate).as_posix())
            need(sorted(found)==rust_leaves,"different linked original counterpart inventory")
            actual_inventory={}
            for p in crate.rglob("*"):
                need(not p.is_symlink(),"changed generated source symlink")
                if p.is_dir():
                    continue
                body=read_regular(p,crate)
                actual_inventory[p.relative_to(crate).as_posix()]={"sha256":sha(body),"bytes":len(body)}
            need(actual_inventory==generated,"generated source changed during actual Cargo build")
            got=jobs(profile,exe)
            need(got==oracle,f"different actual native/Rust outcomes: {profile}")
        state["application_parity"] = True
        stage("measured-native-rust-parity")
        print("MEASURED_NATIVE_RUST_PARITY")

if __name__ == "__main__":
    main()
