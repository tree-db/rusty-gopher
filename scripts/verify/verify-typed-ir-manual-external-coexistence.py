#!/usr/bin/env python3
"""Independent positive proof of explicit local-manual-v3 and external-state coexistence.

Only the sealed ordinary authored fixture below is eligible for execution.
The caller provisions the exact local-only cache/archive beforehand. This
driver never downloads or discovers arbitrary external modules. Actual Go
source checking/typed call and startup authority belong to the compiler;
physical source/metadata, owned startup, ABI, emitted sites, linkage and native differential
are checked here. Supplied Rust behavior is explicit trusted work, not a sandbox.
"""

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import stat
import sys
import zipfile


AUTHOR_SHA256 = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
V1_SHA256 = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
V2_SHA256 = "d258fd228dc6389243034820f0fa6fbe6172459b03f812b1985f5c11edb8b54a"
V3_SHA256 = "feec8c422bf4114fa640421b50462f34437e4a3bc9f29adee2564217406d3b6e"
SYNTAX_SHA256 = "00b217279a837e8830a47bcbf2697526d193008ce136c9804225689b127a7633"
JOINT_SHA256 = "14902a674df50d6acbf98bfdca710a3f2fd1e79952fd68c9dfb88df56539e5b6"
READONLY_SHA256 = "f9945ba29ed87976f5c772871eefbb68bd3b916cb2cb12f998baf58bf7381204"
FIXTURE = {
    "dependency/go.mod": "4ee2ae3253ad6d88cde2c83821fa4adcd1569ac242481e7493828456c6093e83",
    "dependency/values.go": "c5d9b78a33d1d6f8250eb612930b02ee1cee725f26f091f6ed1d003c386749ad",
    "consumer/go.mod": "20e1919105b21c7fdf4bba18c0587d02e399d26fd2ba5846a36032199411787b",
    "consumer/go.sum": "b7c522871317f8240b777fd00b68d658cf64e1b07f3774849fa815617962631d",
    "consumer/seed.rs": "e01bcb1473cfee4d45f10991d961ea2dba703591517c93b862a76b77f8989855",
    "consumer/value.rs": "7ad7a2f7fccfb36f486913defb58f630f1df1ee55ceaf782f8d498cb3b9b86f0",
    "consumer/external-manual.json": "ea3ed41fdcca9ff23d56556c8158f40afc542b722d07837d6ed90c70cfa40cfb",
    "consumer/main.go": "af11927aa6335326c2762b10866a50cc4f4ce078ace96dd4011b609e39952d52",
    "consumer/local_reader.rs": "0079ef64c85c6a5a9c69b8bb9186302d66f345d282111f7872a9b5330d805658",
    "consumer/local_target.rs": "2933ec3d916f30cb49f8291bd9a473618433355e03731e739be3b3a43f7aed3a",
    "consumer/manual-adapters.json": "35c054cfb5ad4e5705c5930fcfbd0c6ae6d97fa678d4311051c4cd627b9dd928",
    "offline-proxy-layout.json": "a95eb4ee2619708f1d1205ae760ea108ebecb47af2a8988ab9ac4b1c7a083b68",
}
CONSUMER = {k.removeprefix("consumer/"): v for k, v in FIXTURE.items()
            if k.startswith("consumer/")}
DEPENDENCY = {k.removeprefix("dependency/"): v for k, v in FIXTURE.items()
              if k.startswith("dependency/")}
MODULE = "example.invalid/extstate"
VERSION = "v1.0.0"
LOCAL = "example.invalid/manualstateconsumer"
MANIFEST = "external-manual.json"
LOCAL_MANIFEST = "manual-adapters.json"
MODULE_SUM = "h1:495GZopKuvYXd5Vj15S0BXHrxjucNL/ZjRxiZxlX7ok="
GOMOD_SUM = "h1:uG9XX+QlNmn4mzjTHgLl3eQf6qCciX8/aWyC6/HU/+4="
EXTERNAL_MODULE = "manual_external_1"


def need(ok, message):
    if not ok:
        raise RuntimeError(message)


def sha_bytes(data):
    return hashlib.sha256(data).hexdigest()


def digest(path):
    return sha_bytes(path.read_bytes())


def canonical(path, directory=False):
    need(path.is_absolute() and path.resolve(strict=True) == path and not path.is_symlink(),
         "noncanonical selected physical path")
    need(path.is_dir() if directory else path.is_file(), "missing selected physical path")
    if not directory:
        need(stat.S_ISREG(path.lstat().st_mode), "nonregular selected physical file")
    return path


def unique_json(pairs):
    result = {}
    for key, value in pairs:
        need(key not in result, "duplicate actual JSON object key")
        result[key] = value
    return result


def json_bytes(data):
    return json.loads(data, object_pairs_hook=unique_json)


def json_stream(data):
    text = data.decode("utf-8")
    decoder = json.JSONDecoder(object_pairs_hook=unique_json)
    at, rows = 0, []
    while at < len(text):
        while at < len(text) and text[at].isspace():
            at += 1
        if at == len(text):
            break
        row, at = decoder.raw_decode(text, at)
        need(isinstance(row, dict), "different actual Go package metadata object")
        rows.append(row)
    return rows


def exact_keys(row, fields, optional=()):
    need(isinstance(row, dict) and set(fields) <= set(row) <= set(fields) | set(optional),
         "different closed external receipt fields")


def positive_number(value):
    need(type(value) is int and value > 0, "missing positive checked identity")
    return value


def offset(value):
    need(type(value) is int and value >= 0, "invalid checked byte/instruction offset")
    return value


def put_json(path, row):
    need(not path.exists(), "duplicate proof artifact")
    path.write_text(json.dumps(row, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def go_h1(named):
    lines = b"".join(sha_bytes(named[name]).encode("ascii") + b"  " +
                     name.encode("utf-8") + b"\n" for name in sorted(named))
    return "h1:" + base64.b64encode(hashlib.sha256(lines).digest()).decode("ascii")


class SelectedInput:
    """Authenticate the complete sealed positive input and already local cache."""

    def __init__(self, fixture, module_cache, go_cache, archive, archive_sha256, snapshot):
        self.fixture = canonical(fixture, True)
        self.module_cache = canonical(module_cache, True)
        self.go_cache = canonical(go_cache, True)
        self.archive = canonical(archive)
        self.snapshot = snapshot
        self.consumer = self.fixture / "consumer"
        self.extracted = self.module_cache / (MODULE + "@" + VERSION)
        self.download = self.module_cache / "cache/download" / MODULE / "@v"
        need(not self.module_cache.is_relative_to(self.fixture)
             and not self.go_cache.is_relative_to(self.fixture)
             and not self.module_cache.is_relative_to(self.go_cache)
             and not self.go_cache.is_relative_to(self.module_cache),
             "external cache must be isolated from fixture and build cache")
        need(isinstance(archive_sha256, str) and re.fullmatch("[0-9a-f]{64}", archive_sha256) is not None
             and digest(self.archive) == archive_sha256,
             "different actual local proxy preparer archive receipt")
        self.archive_sha = archive_sha256
        self.info_sha = None
        self.check()

    def check(self):
        need(self.snapshot(self.fixture) == FIXTURE, "sealed ordinary authored fixture differs")
        canonical(self.extracted, True)
        need(self.snapshot(self.extracted) == DEPENDENCY,
             "actual extracted module differs from the sealed authored dependency")
        canonical(self.download, True)
        names = {MODULE + "@" + VERSION + "/" + name:
                 (self.fixture / "dependency" / name).read_bytes()
                 for name in DEPENDENCY}
        # Only the exact known, tiny two-file archive is ever read here.
        # No extraction or cache provisioning occurs in this driver.
        need(canonical(self.archive).stat().st_size <= 1_000_000
             and digest(self.archive) == self.archive_sha, "different authored module archive")
        with zipfile.ZipFile(self.archive) as zipped:
            entries = zipped.infolist()
            need(len(entries) == len(names) and {x.filename for x in entries} == set(names),
                 "different exact authored module ZIP members")
            for info in entries:
                mode = info.external_attr >> 16
                need(not info.is_dir() and not (info.flag_bits & 1)
                     and (stat.S_IFMT(mode) in (0, stat.S_IFREG))
                     and info.file_size == len(names[info.filename])
                     and zipped.read(info) == names[info.filename],
                     "different exact authored module ZIP member bytes")
        need(go_h1(names) == MODULE_SUM
             and go_h1({"go.mod": (self.extracted / "go.mod").read_bytes()}) == GOMOD_SUM,
             "independent authored Go module checksums differ")
        cached_zip = canonical(self.download / (VERSION + ".zip"))
        cached_mod = canonical(self.download / (VERSION + ".mod"))
        cached_sum = canonical(self.download / (VERSION + ".ziphash"))
        cached_info = canonical(self.download / (VERSION + ".info"))
        need(digest(cached_zip) == self.archive_sha and cached_zip.read_bytes() == self.archive.read_bytes()
             and cached_mod.read_bytes() == (self.extracted / "go.mod").read_bytes()
             and cached_sum.read_text(encoding="ascii").strip() == MODULE_SUM,
             "preseeded local module archive/go.mod/Go checksum custody differs")
        info = json_bytes(cached_info.read_bytes())
        need(info == {"Version": VERSION, "Time": "2020-01-01T00:00:00Z"},
             "different sealed local module version metadata")
        current = digest(cached_info)
        if self.info_sha is None:
            self.info_sha = current
        need(current == self.info_sha, "actual selected module info changed")
        need((self.consumer / "go.sum").read_text(encoding="ascii").splitlines() ==
             [MODULE + " " + VERSION + " " + MODULE_SUM,
              MODULE + " " + VERSION + "/go.mod " + GOMOD_SUM],
             "different actual consumer dependency checksums")
        manifest = json_bytes((self.consumer / MANIFEST).read_bytes())
        need(manifest["schema"] == "go2rust-external-manual/v2"
             and manifest["dependency"]["module_path"] == MODULE
             and manifest["dependency"]["version"] == VERSION
             and manifest["dependency"]["module_sum"] == MODULE_SUM
             and manifest["dependency"]["go_mod_sum"] == GOMOD_SUM,
             "different actual explicit external manifest input")
        return manifest

    def env(self, original):
        # Preserve the immutable author's actual pinned Go/Rust selection
        # and Go-free build/run PATH. No ambient proxy, VCS, alternate
        # toolchain, private-module bypass or network dependency resolution.
        need(all(original.get(k) == v for k, v in {
            "GOWORK": "off", "GOPROXY": "off", "GOSUMDB": "off",
            "GOTOOLCHAIN": "local", "GOENV": "off", "GOFLAGS": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
            "CGO_ENABLED": "0", "RUSTUP_TOOLCHAIN": "1.93.1",
        }.items()), "different immutable author target/environment")
        out = dict(original)
        out.update(GOMODCACHE=str(self.module_cache), GOCACHE=str(self.go_cache),
                   GO111MODULE="on", GOEXPERIMENT="", GOPRIVATE="", GOINSECURE="",
                   GONOPROXY="none", GONOSUMDB="none", GOVCS="*:off",
                   GIT_TERMINAL_PROMPT="0")
        return out

    def physical_selection(self, raw, source):
        rows = json_stream(raw)
        table = {}
        for row in rows:
            path = row.get("ImportPath")
            need(isinstance(path, str) and path and path not in table
                 and not row.get("Error") and not row.get("Incomplete"),
                 "different actual selected Go list package census")
            table[path] = row
        external = table.get(MODULE)
        local = table.get(LOCAL)
        unsafe_row = table.get("unsafe")
        need(isinstance(unsafe_row, dict) and unsafe_row.get("Name") == "unsafe"
             and unsafe_row.get("Standard") is True and unsafe_row.get("Goroot") is True,
             "different actual selected canonical unsafe source metadata")
        need(isinstance(external, dict) and isinstance(local, dict)
             and {name for name, row in table.items()
                  if not (row.get("Standard") and row.get("Goroot"))} == {MODULE, LOCAL},
             "unexpected selected nonstandard dependency or missing local source owner")
        module = external.get("Module")
        need(external.get("Name") == "extstate" and external.get("DepOnly") is True
             and not external.get("Standard") and not external.get("Goroot")
             and not external.get("ForTest") and not external.get("Match")
             and isinstance(module, dict) and not module.get("Main") and not module.get("Replace")
             and all(module.get(k) == v for k, v in {
                 "Path": MODULE, "Version": VERSION, "Sum": MODULE_SUM,
                 "GoModSum": GOMOD_SUM, "GoVersion": "1.26.3"}.items()),
             "different selected independent source module and actual metadata")
        need(not any(external.get(k) for k in (
            "Imports", "ImportMap", "EmbedFiles", "EmbedPatterns",
            "CgoFiles", "SFiles", "CFiles", "CXXFiles", "MFiles", "HFiles",
            "FFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles",
            "IgnoredGoFiles", "IgnoredOtherFiles")),
            "unexpected actual external source dependency, linkage or selection")
        module_dir = canonical(Path(module["Dir"]), True)
        package_dir = canonical(Path(external["Dir"]), True)
        module_mod = canonical(Path(module["GoMod"]))
        need(module_dir == self.extracted and package_dir == self.extracted
             and module_mod in (self.extracted / "go.mod", self.download / (VERSION + ".mod"))
             and module_mod.read_bytes() == (self.extracted / "go.mod").read_bytes(),
             "different actual external module/selection physical path")
        need(external.get("GoFiles") == ["values.go"], "different actual selected external Go files")
        compiled = external.get("CompiledGoFiles")
        need(isinstance(compiled, list) and len(compiled) == 1, "different actual external compiled set")
        actual_compiled = Path(compiled[0])
        if not actual_compiled.is_absolute():
            actual_compiled = package_dir / actual_compiled
        need(canonical(actual_compiled) == self.extracted / "values.go"
             and digest(actual_compiled) == DEPENDENCY["values.go"],
             "different actual external compiled physical source")
        export = canonical(Path(external["Export"]))
        need(export.is_relative_to(self.go_cache), "selected export not in the isolated Go build cache")
        # The real local package's direct Imports is independent of
        # recognizing a callable; no substitute ImportMap or extra owner.
        local_module = local.get("Module")
        local_compiled = local.get("CompiledGoFiles")
        need(isinstance(local_compiled, list) and len(local_compiled) == 1,
             "different actual local compiled source set")
        local_file = Path(local_compiled[0])
        if not local_file.is_absolute():
            local_file = source / local_file
        need(canonical(local_file) == source / "main.go",
             "different actual local compiled physical source")
        need(local.get("Name") == "main" and not local.get("DepOnly")
             and not local.get("ForTest") and not local.get("ImportMap")
             and local.get("Imports") == [MODULE, "unsafe"] and local.get("GoFiles") == ["main.go"]
             and not any(local.get(k) for k in ("CgoFiles", "SFiles", "CFiles", "CXXFiles",
                 "MFiles", "HFiles", "FFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles",
                 "EmbedFiles", "EmbedPatterns", "IgnoredGoFiles", "IgnoredOtherFiles"))
             and canonical(Path(local["Dir"]), True) == source
             and isinstance(local_module, dict) and local_module.get("Main") is True
             and local_module.get("Path") == LOCAL and not local_module.get("Replace")
             and canonical(Path(local_module["Dir"]), True) == source,
             "different actual local direct-import/source metadata")
        need(self.snapshot(source) == CONSUMER, "actual native/translation source snapshot differs")
        return {
            "module_dir": str(module_dir), "package_dir": str(package_dir),
            "module_go_mod": str(module_mod), "go_mod_sha256": digest(module_mod),
            "source_path": str(actual_compiled), "source_sha256": digest(actual_compiled),
            "export_path": str(export), "export_sha256": digest(export),
            "local_package": LOCAL, "local_imports": local["Imports"],
            "local_source_sha256": digest(source / "main.go"),
        }


class ExternalProof:
    def __init__(self, input_, proof, binary, v1, v2, v3, joint, syntax_helper, author):
        self.input = input_
        self.proof = proof
        self.binary = binary
        self.v1, self.v2, self.v3, self.joint = v1, v2, v3, joint
        self.syntax_helper = syntax_helper
        self.author = author
        self.source = proof / "source"
        self.generated = proof / "generated"
        self.original_run = author["main"].__globals__["run"]
        self.go = None
        self.metadata = {}
        self.selection = None
        self.selected = None
        self.selected_sizes = None
        self.prerequisites = {}
        self.translated = False
        self.typed_receipt = None

    def check_selected(self):
        self.input.check()
        if self.selected is not None:
            need(self.selected_sizes is not None and self.v1["generated_snapshot"](self.generated) == self.selected
                 and all((self.generated / rel).stat().st_size == self.selected_sizes[rel] for rel in self.selected),
                 "different actual generated source during combined proof")
        if self.selection is not None:
            path = canonical(Path(self.selection["export_path"]))
            need(digest(path) == self.selection["export_sha256"],
                 "actual selected export data changed")

    def capture_metadata(self, stage, env):
        need(self.go is not None and stage not in self.metadata
             and self.input.snapshot(self.source) == CONSUMER, "different actual external selector")
        label = "external-go-list-" + stage
        command = [self.go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", "."]
        result = self.original_run(label, command, self.source, env, self.proof)
        need(result.returncode == 0, "actual closed external metadata selection failed")
        selected = self.input.physical_selection(result.stdout, self.source)
        if self.selection is None:
            self.selection = selected
            retained = self.proof / "external-selected"
            retained.mkdir()
            files = {
                "module.zip": self.input.archive,
                "go.mod": self.input.extracted / "go.mod",
                "values.go": self.input.extracted / "values.go",
                "export.a": Path(selected["export_path"]),
                "module.info": self.input.download / (VERSION + ".info"),
                "module.ziphash": self.input.download / (VERSION + ".ziphash"),
                "module-cache.mod": self.input.download / (VERSION + ".mod"),
            }
            self.retained = {}
            for name, path in files.items():
                canonical(path)
                data = path.read_bytes()
                dst = retained / name
                dst.write_bytes(data)
                need(dst.read_bytes() == data and path.read_bytes() == data,
                     "selected dependency bytes changed during physical evidence copy")
                self.retained[name] = {"physical": str(path), "sha256": sha_bytes(data),
                                       "bytes": len(data)}
            need(self.retained["export.a"]["sha256"] == selected["export_sha256"],
                 "selected export receipt differs from retained source evidence")
        else:
            need(selected == self.selection,
                 "different actual selected dependency/source/export across native and translation")
        effective = {key: env[key] for key in ("GOMODCACHE", "GOCACHE", "GOPROXY", "GOSUMDB",
            "GOWORK", "GOENV", "GOTOOLCHAIN", "GOFLAGS", "GOOS", "GOARCH", "GOAMD64",
            "CGO_ENABLED", "GO111MODULE", "GOEXPERIMENT", "GOPRIVATE", "GONOPROXY",
            "GONOSUMDB", "GOINSECURE", "GOVCS")}
        if self.metadata:
            need(all(item["environment"] == effective for item in self.metadata.values()),
                 "different actual offline selection environment")
        self.metadata[stage] = {"command": [str(x) for x in command], "environment": effective,
                                "stdout": label + ".stdout", "stdout_sha256": sha_bytes(result.stdout),
                                "status": result.returncode, "selection": selected}
        self.input.check()

    def run(self, label, command, directory, env, proof, timeout=180):
        need(proof == self.proof, "different actual immutable author proof directory")
        self.check_selected()
        effective = self.input.env(env)
        if label == "go-version":
            need(len(command) == 2 and command[1] == "version" and self.go is None,
                 "different actual selected Go tool")
            self.go = canonical(Path(command[0]))
        if label == "native-build":
            need(directory == self.source and self.go is not None
                 and [str(x) for x in command] == [str(self.go), "build", "-mod=readonly",
                    "-trimpath", "-buildvcs=false", "-o", str(self.proof / "native"), "."],
                 "different actual sealed ordinary native build")
            self.capture_metadata("before-native", effective)
        if label == "translate":
            expected = [self.binary, "translate", "--backend", "typed-ir", "--source", self.source,
                        "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", self.generated]
            need(not self.translated and directory == self.source
                 and [str(x) for x in command] == [str(x) for x in expected]
                 and set(self.metadata) == {"before-native", "after-native"},
                 "different actual immutable author external translation command")
            manifest = self.v1["physical"](self.source, MANIFEST, ".json")
            need(digest(manifest) == CONSUMER[MANIFEST], "different actual external adapter manifest")
            local_manifest = self.v1["physical"](self.source, LOCAL_MANIFEST, ".json")
            need(digest(local_manifest) == CONSUMER[LOCAL_MANIFEST], "different actual local manual-v3 manifest")
            self.v3["manifest_rows"](self.v1["checked_json"](local_manifest))
            self.capture_metadata("before-translate", effective)
            command = [*command, "--manual-adapters", local_manifest,
                       "--external-manual-adapters", manifest]
        result = self.original_run(label, command, directory, effective, proof, timeout=timeout)
        if label == "native-run" and result.returncode == 0:
            self.capture_metadata("after-native", effective)
        if label == "translate" and result.returncode == 0:
            self.capture_metadata("after-translate", effective)
            self.selected = self.v1["generated_snapshot"](self.generated)
            self.selected_sizes = {rel: (self.generated / rel).stat().st_size for rel in self.selected}
            self.translated = True
        if label in ("debug-build", "release-build") and result.returncode == 0:
            mode = label.removesuffix("-build")
            need(self.translated and self.selected is not None and mode not in self.prerequisites
                 and directory == self.generated and self.v1["generated_snapshot"](self.generated) == self.selected,
                 "different actual generated crate at external Cargo build")
            exe = canonical(self.proof / "target" / mode / "go2rust-output")
            dep = canonical(exe.with_suffix(".d"))
            parser = self.author["main"].__globals__
            _, receipt = self.v1["exact_prerequisites"](
                dep.read_bytes(), dep, exe, self.generated, self.selected,
                parser["bound_dependency_sources"], parser["cargo_dependency_words"])
            self.prerequisites[mode] = receipt
        self.check_selected()
        return result

    def generated_file(self, relative, suffix):
        need(self.selected is not None and relative in self.selected, "missing selected generated external artifact")
        path = self.v1["physical"](self.generated, relative, suffix)
        need(digest(path) == self.selected[relative], "different actual generated artifact bytes")
        return path

    def source_span(self, file, span):
        exact_keys(span, ("File", "Start", "End"))
        need(positive_number(span["File"]) == 1, "different actual local source file ID")
        start, end = offset(span["Start"]), offset(span["End"])
        data = file.read_bytes()
        need(start < end <= len(data), "different actual physical local source span")
        return data[start:end]

    def verify_external(self):
        self.check_selected()
        need(self.translated and set(self.metadata) == {"before-native", "after-native",
                                                       "before-translate", "after-translate"}
             and set(self.prerequisites) == {"debug", "release"},
             "missing actual external metadata or native/Rust proof phase")
        need(self.input.snapshot(self.source) == CONSUMER, "different retained local source snapshot")
        check_json = self.v1["checked_json"]
        gd = self.generated_file
        manifest = check_json(gd("go2rust-manifest.json", ".json"))
        need(manifest.get("schema") == "go2rust-manifest/v1" and manifest.get("backend") == "typed-ir"
             and manifest.get("not_selected") == [] and manifest.get("files") == [{
                 "go": "main.go", "rust": "src/go/main.rs", "package": LOCAL,
                 "role": "production", "sha256": CONSUMER["main.go"]}],
             "different actual generated local source counterpart; external source must not be counted")
        common = check_json(gd("go2rust-typed-ir.json", ".json"))
        need(common.get("backend") == "typed-ir" and common.get("legacy_fallback") is False
             and positive_number(common.get("files")) == 1 and positive_number(common.get("packages")) == 1,
             "different actual ordinary typed program/source count")
        need({name for name in self.selected if name.startswith("src/go/")} == {"src/go/main.rs"}
             and {name for name in self.selected if name.startswith("src/manual_external_")} ==
                 {"src/manual_external_1.rs", "src/manual_external_1_source.rs",
                  "src/manual_external_startup.rs", "src/manual_external_startup_source.rs"},
             "different actual generated/manual source ownership set")
        need("go2rust-manual-adapters.json" in self.selected
             and "go2rust-manual-unsafe-regions.json" in self.selected
             and "go2rust-append-profile.json" not in self.selected
             and "go2rust-original-test-roots.json" not in self.selected,
             "different explicit combined ordinary source profile")
        receipt = check_json(gd("go2rust-external-manual-adapters.json", ".json"))
        exact_keys(receipt, ("schema", "manifest_path", "manifest_sha256",
            "manual_external_function_count", "manual_external_call_site_count",
            "source_checked_external_files", "generated_local_source_files", "startup_receipt_path",
            "manual_external_initializer_count", "startup",
            "manual_external_functions", "readonly_runtime_needed"))
        need(receipt["schema"] == "go2rust-external-manual-adapters/receipt-v2"
             and receipt["manifest_path"] == MANIFEST and receipt["manifest_sha256"] == CONSUMER[MANIFEST]
             and positive_number(receipt["manual_external_function_count"]) == 1
             and positive_number(receipt["manual_external_call_site_count"]) == 3
             and positive_number(receipt["manual_external_initializer_count"]) == 1
             and receipt["readonly_runtime_needed"] is False
             and positive_number(receipt["source_checked_external_files"]) == 1
             and positive_number(receipt["generated_local_source_files"]) == 1
             and receipt["startup_receipt_path"] == "go2rust-external-source-startup.json",
             "different actual separate external/manual/generated custody counts")
        startup = receipt["startup"]
        exact_keys(startup, ("schema", "module_path", "version", "module_sum", "go_mod_sum",
            "go_mod_sha256", "go_version", "package_path", "package_name", "export_sha256",
            "selected_sources", "compiled_sources", "direct_dependencies", "local_init_rows",
            "local_explicit_inits", "actual_local_imports", "role", "initialized_value",
            "due_package", "due_package_path", "root_rust", "rust_start", "rust_end", "rust_sha256"))
        need(startup == check_json(gd(receipt["startup_receipt_path"], ".json"))
             and all(startup[k] == v for k, v in {
                 "schema": "go2rust-external-source-startup/v2",
                 "module_path": MODULE, "version": VERSION, "module_sum": MODULE_SUM,
                 "go_mod_sum": GOMOD_SUM, "go_mod_sha256": DEPENDENCY["go.mod"],
                 "go_version": "1.26.3", "package_path": MODULE, "package_name": "extstate",
                 "export_sha256": self.selection["export_sha256"],
                 "selected_sources": [{"go_file": "values.go", "sha256": DEPENDENCY["values.go"],
                                       "bytes": (self.input.extracted / "values.go").stat().st_size}],
                 "compiled_sources": ["values.go"], "direct_dependencies": [],
                 "local_init_rows": 1, "local_explicit_inits": 0,
                 "role": "source_checked_manual_owned_value_initialization",
                 "due_package_path": LOCAL, "root_rust": "src/main.rs"}.items())
             and offset(startup["local_init_rows"]) == 1
             and offset(startup["local_explicit_inits"]) == 0,
             "different actual independently selected real-state source/startup proof")
        imports = startup["actual_local_imports"]
        need(isinstance(imports, list) and len(imports) == 1
             and self.selection["local_imports"] == [MODULE, "unsafe"], "actual direct import census differs")
        edge = imports[0]
        exact_keys(edge, ("go_package", "package_id", "go_file", "go_sha256", "span", "name", "mode"))
        go_file = self.v1["physical"](self.source, "main.go", ".go")
        package_id = positive_number(edge["package_id"])
        need(edge["go_package"] == LOCAL and package_id == 1
             and positive_number(startup["due_package"]) == package_id
             and edge["go_file"] == "main.go" and edge["go_sha256"] == digest(go_file)
             and edge["name"] == "extstate" and edge["mode"] == "qualified"
             and self.source_span(go_file, edge["span"]) == ('"' + MODULE + '"').encode("ascii"),
             "different actual physical source import edge or real startup due owner")

        actual_external = (self.input.extracted / "values.go").read_bytes()
        init = startup["initialized_value"]
        exact_keys(init, ("go_package", "go_file", "go_sha256", "variable", "variable_start",
            "variable_end", "initializer_start", "initializer_end", "init_order_index",
            "go_type", "rust_carrier", "source_path", "wrapper_path", "input_rust_file",
            "rust_sha256", "wrapper_sha256", "root_reads", "unsupported_observers",
            "unrepresented_startup_effects", "role"))
        variable_start = actual_external.index(b"var values = ") + len(b"var ")
        initializer_start = actual_external.index(b"func() [3]uint32 {")
        initializer_end = actual_external.index(b"\n\nfunc Value(")
        need(init["go_package"] == MODULE and init["go_file"] == "values.go"
             and init["go_sha256"] == DEPENDENCY["values.go"] and init["variable"] == "values"
             and offset(init["variable_start"]) == variable_start
             and offset(init["variable_end"]) == variable_start + len(b"values")
             and offset(init["initializer_start"]) == initializer_start
             and offset(init["initializer_end"]) == initializer_end
             and offset(init["init_order_index"]) == 0 and init["go_type"] == "[3]uint32"
             and init["rust_carrier"] == "crate::go_memory::Array<u32, 3>"
             and init["role"] == "manual_external_owned_value_startup"
             and init["unrepresented_startup_effects"] == [],
             "different actual original initialized source root/ordinal/carrier")
        need(actual_external[variable_start:variable_start + len(b"values")] == b"values"
             and actual_external[initializer_start:initializer_end].endswith(b"}()"),
             "different actual original initialized source selection")
        value_start = actual_external.index(b"func Value(")
        value_end = actual_external.index(b"\n}\n", value_start) + len(b"\n}")
        unsupported_start = actual_external.index(b"func Snapshot(")
        unsupported_end = actual_external.index(b"\n}\n", unsupported_start) + len(b"\n}")
        wanted_reads = []
        for function, role, start in (
                ("Value", "supported_owned_observer", value_start),
                ("Snapshot", "unsupported_observer_not_implemented", unsupported_start)):
            read_start = actual_external.index(b"return values", start) + len(b"return ")
            wanted_reads.append({"go_file": "values.go", "go_sha256": DEPENDENCY["values.go"],
                                 "start": read_start, "end": read_start + len(b"values"),
                                 "function": function, "role": role})
        need(init["root_reads"] == wanted_reads,
             "different actual supported/unsupported original root-read census")
        original_manifest = self.input.check()
        reason = original_manifest["unsupported_observers"][0]["reason"]
        need(init["unsupported_observers"] == [{
                 "go_package": MODULE, "go_file": "values.go", "go_sha256": DEPENDENCY["values.go"],
                 "source_start": unsupported_start, "source_end": unsupported_end,
                 "function": "Snapshot", "go_signature": "func() [3]uint32",
                 "reason": reason, "role": "unsupported_observer_not_implemented"}],
             "different actual unsupported original public observer inventory")

        state_wrapper_rel = "src/manual_external_startup.rs"
        state_hand_rel = "src/manual_external_startup_source.rs"
        need(init["wrapper_path"] == state_wrapper_rel and init["source_path"] == state_hand_rel
             and init["input_rust_file"] == "seed.rs" and init["rust_sha256"] == CONSUMER["seed.rs"],
             "different actual manually owned startup artifact roles")
        state_wrapper, state_hand = gd(state_wrapper_rel, ".rs"), gd(state_hand_rel, ".rs")
        need(digest(state_wrapper) == init["wrapper_sha256"]
             and state_hand.read_bytes() == (self.source / "seed.rs").read_bytes(),
             "different actual initialized root wrapper/source bytes")
        expected_state_wrapper = (
            "// Explicit external value startup; generated actual typed state owner.\n"
            "#[forbid(unsafe_code)]\n"
            '#[path = "manual_external_startup_source.rs"]\nmod source;\n'
            "pub(crate) type RootValue = crate::go_memory::Array<u32, 3>;\n"
            "use std::cell::RefCell;\nuse std::rc::Rc;\n"
            "const INITIALIZER: fn() -> RootValue = source::initialize;\n"
            "enum State { Empty, Initializing, Ready(Rc<RootValue>) }\n"
            "thread_local! { static ROOT: RefCell<State> = RefCell::new(State::Empty); }\n"
            "pub(crate) fn initialize() {\n"
            "    ROOT.with(|root| { let mut slot = root.borrow_mut(); assert!(matches!(&*slot, State::Empty)); *slot = State::Initializing; });\n"
            "    let value = Rc::new(INITIALIZER());\n"
            "    ROOT.with(|root| { let mut slot = root.borrow_mut(); assert!(matches!(&*slot, State::Initializing)); *slot = State::Ready(value); });\n}\n"
            "pub(crate) fn with_value<R>(observe: impl for<'a> FnOnce(&'a RootValue) -> R) -> R {\n"
            '    let value = ROOT.with(|root| match &*root.borrow() { State::Ready(value) => Rc::clone(value), _ => panic!("external value root is not initialized") });\n'
            "    observe(value.as_ref())\n}\n"
        )
        need(state_wrapper.read_bytes() == expected_state_wrapper.encode("utf-8"),
             "different actual typed initialized-root owner/observer lifetime ABI")

        functions = receipt["manual_external_functions"]
        need(isinstance(functions, list) and len(functions) == 1, "different actual explicit callable count")
        function = functions[0]
        exact_keys(function, ("module", "go_package", "go_file", "go_sha256", "source_start",
            "source_end", "function", "go_signature", "instance", "symbol", "param_types",
            "result_types", "call_sites", "wrapper_path", "source_path", "input_rust_file",
            "rust_sha256", "wrapper_sha256", "argument_modes", "role", "readonly_bytes"))
        need(function["module"] == EXTERNAL_MODULE and function["go_package"] == MODULE
             and function["go_file"] == "values.go" and function["go_sha256"] == DEPENDENCY["values.go"]
             and offset(function["source_start"]) == value_start
             and offset(function["source_end"]) == value_end
             and function["function"] == "Value" and function["go_signature"] == "func(index int) uint32"
             and positive_number(function["instance"]) > 0 and positive_number(function["symbol"]) > 0
             and function["role"] == "manual_external"
             and function["argument_modes"] == ["value"] and function["readonly_bytes"] is False,
             "different actual checked external declaration/ABI identity")
        params, results = function["param_types"], function["result_types"]
        need(isinstance(params, list) and isinstance(results, list) and len(params) == len(results) == 1
             and positive_number(params[0]) != positive_number(results[0]),
             "different actual checked distinct external call ABI slots")
        wrapper_rel = "src/" + EXTERNAL_MODULE + ".rs"
        hand_rel = "src/" + EXTERNAL_MODULE + "_source.rs"
        need(function["wrapper_path"] == wrapper_rel and function["source_path"] == hand_rel
             and function["input_rust_file"] == "value.rs" and function["rust_sha256"] == CONSUMER["value.rs"],
             "different manual external source/path role")
        wrapper, hand = gd(wrapper_rel, ".rs"), gd(hand_rel, ".rs")
        need(digest(wrapper) == function["wrapper_sha256"]
             and hand.read_bytes() == (self.source / "value.rs").read_bytes(),
             "different actual manually owned Rust source or generated wrapper")
        expected_wrapper = (
            "// Explicit manually owned external callable; generated ABI only.\n"
            "#[forbid(unsafe_code)]\n"
            '#[path = "manual_external_1_source.rs"]\nmod source;\n'
            "pub(crate) type Arg0 = i64;\n"
            "pub(crate) type Result0 = u32;\n"
            "const IMPLEMENTATION: for<'a> fn(&'a crate::manual_external_startup::RootValue, Arg0) -> Result0 = source::invoke;\n"
            "pub(crate) fn call(a0: i64) -> Result0 {\n"
            "    crate::manual_external_startup::with_value(|state| IMPLEMENTATION(state, a0))\n}\n"
        )
        need(wrapper.read_bytes() == expected_wrapper.encode("utf-8"),
             "different actual typed external wrapper/hidden state ABI")
        # Local v3 owns the one actual readonly runtime. The external
        # scalar Value callback does not claim or use that runtime.
        need("src/go_manual_readonly.rs" in self.selected
             and digest(gd("src/go_manual_readonly.rs", ".rs")) == READONLY_SHA256,
             "combined actual local readonly runtime absent or changed")

        root_raw = gd("src/main.rs", ".rs").read_bytes()
        root = root_raw.decode("utf-8")
        tokenize = self.v1["rust_tokens"]
        root_tokens = tokenize(root)
        top_positions = self.v2["top_positions"]
        positions = self.v2["positions"]
        balanced_end = self.v2["balanced_end"]
        for module in (EXTERNAL_MODULE, "manual_external_startup"):
            need(root.count("mod " + module + ";\n") == 1
                 and len(top_positions(root_tokens, ["mod", module, ";"])) == 1,
                 "different actual linked external wrapper/root declarations")
        need(len(top_positions(root_tokens, ["mod", "go_manual_readonly", ";"])) == 1,
             "different shared local readonly runtime root declaration")
        action_start, action_end = offset(startup["rust_start"]), offset(startup["rust_end"])
        action_bytes = b"    crate::manual_external_startup::initialize();\n"
        need(action_start < action_end <= len(root_raw)
             and root_raw[action_start:action_end] == action_bytes
             and sha_bytes(action_bytes) == startup["rust_sha256"],
             "different actual emitted initialized-root action range/hash")
        root_first = len(tokenize(root_raw[:action_start].decode("utf-8")))
        action_tokens = tokenize(action_bytes.decode("utf-8"))
        root_last = root_first + len(action_tokens)
        need(root_tokens[:root_first] == tokenize(root_raw[:action_start].decode("utf-8"))
             and root_tokens[root_first:root_last] == action_tokens
             and root_tokens[root_last:] == tokenize(root_raw[action_end:].decode("utf-8"))
             and positions(root_tokens, action_tokens) == [root_first],
             "different actual physical once-only initialized-root action token location")

        sites = function["call_sites"]
        need(isinstance(sites, list) and len(sites) == 3, "different complete external callable site census")
        caller_path = gd("src/go/main.rs", ".rs")
        raw = caller_path.read_bytes()
        tokens = tokenize(raw.decode("utf-8"))
        bridge = ["crate", "::", EXTERNAL_MODULE, "::", "call", "("]
        all_bridges = positions(tokens, bridge)
        observed, source_sites = set(), set()
        identities = {}
        site_orders = {}
        package = self.v2["package_module"](package_id, "main")
        # Actual row/source/Store joins for the two original initialized
        # globals are independently checked by the exact joint companion.
        for site in sites:
            exact_keys(site, ("go_package", "go_file", "go_sha256", "span", "caller_symbol",
                "caller_instance", "caller_closure", "caller_rust", "caller_rust_symbol", "caller_file_id",
                "rust_start", "rust_end", "rust_sha256", "block", "instruction", "discarded"))
            symbol = positive_number(site["caller_symbol"])
            instance = positive_number(site["caller_instance"])
            original_call = self.source_span(go_file, site["span"])
            need(original_call in (b"extstate.Value(1)", b"extstate.Value(0)", b"extstate.Value(2)")
                 and original_call not in source_sites, "different actual physical ordinary callable source site")
            source_sites.add(original_call)
            role = "init" if original_call in (b"extstate.Value(0)", b"extstate.Value(1)") else "main"
            go_name = "init_vars_" + str(package_id) if role == "init" else "main"
            caller_name = self.v2["rust_symbol"](symbol, go_name)
            need(site["go_package"] == LOCAL and site["go_file"] == "main.go"
                 and site["go_sha256"] == digest(go_file) and offset(site["caller_closure"]) == 0
                 and site["caller_rust"] == "src/go/main.rs" and positive_number(site["caller_file_id"]) == 1
                 and site["caller_rust_symbol"] == caller_name
                 and symbol != function["symbol"] and instance != function["instance"]
                 and site["discarded"] is False, "different actual local caller identity/role")
            ident = (symbol, instance, caller_name)
            need(role not in identities or identities[role] == ident,
                 "different actual external caller body")
            identities[role] = ident
            block = positive_number(site["block"])
            instruction = offset(site["instruction"])
            lo, hi = offset(site["rust_start"]), offset(site["rust_end"])
            need(lo < hi <= len(raw) and sha_bytes(raw[lo:hi]) == site["rust_sha256"],
                 "different actual emitted external call range")
            site_orders[original_call] = (block, instruction, lo, hi)
            first = len(tokenize(raw[:lo].decode("utf-8")))
            piece = tokenize(raw[lo:hi].decode("utf-8"))
            last = first + len(piece)
            need(tokens[:first] == tokenize(raw[:lo].decode("utf-8"))
                 and tokens[first:last] == piece and tokens[last:] == tokenize(raw[hi:].decode("utf-8")),
                 "external range not actual lexical statement boundaries")
            header = ["pub", "fn", caller_name, "(", ")", "-", ">", "(", ")"]
            _, body_start, body_end = self.v2["function_extent"](tokens, header)
            body = tokens[body_start:body_end]
            pc = top_positions(body, ["loop", "{", "match", "pc", "{"])
            need(len(pc) == 1, "different actual external caller CFG")
            arm_start = pc[0] + 4
            arm_end = balanced_end(body, arm_start)
            arms = body[arm_start + 1:arm_end]
            branch = top_positions(arms, [str(block), "=", ">", "{"])
            need(len(branch) == 1, "different actual caller block")
            branch_open = branch[0] + 3
            branch_end = balanced_end(arms, branch_open)
            base = body_start + arm_start + 1
            need(base + branch_open < first < last <= base + branch_end,
                 "emitted external invocation not in its actual caller block")
            call_positions = positions(piece, bridge)
            match = re.fullmatch(
                rb"(t_[1-9][0-9]*) = crate::manual_external_1::call\(\(t_[1-9][0-9]*\)\.clone\(\)\);\n\n",
                raw[lo:hi])
            need(len(call_positions) == 1 and match is not None,
                 "actual external invocation is not one sampled input and result assignment")
            call_pos = first + call_positions[0]
            need(call_pos in all_bridges and call_pos not in observed, "different external invocation token census")
            observed.add(call_pos)
        need(len(all_bridges) == len(observed) == 3 and set(all_bridges) == observed
             and len(source_sites) == 3 and set(identities) == {"init", "main"}
             and identities["init"][0] != identities["main"][0]
             and identities["init"][1] != identities["main"][1]
             and identities["init"][2] != identities["main"][2],
             "missing or extra actual generated external call/caller")
        before_init, after_init = (site_orders[b"extstate.Value(0)"], site_orders[b"extstate.Value(1)"])
        need(before_init[0] == after_init[0] and before_init[1] < after_init[1]
             and before_init[3] <= after_init[2], "different actual ordinary mixed InitOrder call evaluation order")
        init_name, entry_name = identities["init"][2], identities["main"][2]
        package_rel = "src/" + package + ".rs"
        package_source = gd(package_rel, ".rs").read_text(encoding="utf-8")
        package_tokens = tokenize(package_source)
        source_module = ["#", "[", "path", "=", "<literal>", "]", "mod", "source_1", ";"]
        need(package_source.count('#[path = "go/main.rs"]\nmod source_1;\n') == 1
             and len(top_positions(package_tokens, source_module)) == 1
             and root.count("pub mod " + package + ";\n") == 1
             and len(top_positions(root_tokens, ["pub", "mod", package, ";"])) == 1,
             "different actual local caller physical counterpart/root module link")
        for name in (init_name, entry_name):
            reexport = ["pub", "use", "self", "::", "source_1", "::", name, ";"]
            need(package_source.count("pub use self::source_1::" + name + ";\n") == 1
                 and len(top_positions(package_tokens, reexport)) == 1,
                 "missing original generated package/initializer reexport")
        _, entry_start, entry_end = self.v2["function_extent"](root_tokens, ["fn", "main", "(", ")"])
        init_call = ["crate", "::", package, "::", init_name, "(", ")", ";"]
        entry_call = ["crate", "::", package, "::", entry_name, "(", ")", ";"]
        need(root_first == entry_start
             and root_tokens[entry_start:entry_end] == action_tokens + init_call + entry_call
             and not positions(root_tokens, bridge) and not positions(package_tokens, bridge),
             "real external state must initialize before original importing-package InitOrder and main")
        # The sole unsupported declaration is present as original checked
        # source evidence, not an emitted provider or reachable Go wrapper.
        for actual_tokens in (tokens, root_tokens, package_tokens):
            need("Snapshot" not in actual_tokens and
                 not any(re.fullmatch(r"s_[1-9][0-9]*_g_Snapshot", token) for token in actual_tokens),
                 "unsupported actual source observer unexpectedly emitted")
        required = {"src/main.rs", "src/go/main.rs", package_rel, wrapper_rel, hand_rel,
                    state_wrapper_rel, state_hand_rel, "src/go_memory.rs"}
        for mode, pr in self.prerequisites.items():
            dep = canonical(self.proof / (mode + "-sources.d"))
            need(digest(dep) == pr["dependency_sha256"] and
                 required <= {item["path"] for item in pr["files"]} and
                 all(self.selected.get(item["path"]) == item["sha256"] for item in pr["files"]),
                 "actual external build omitted or changed physical linked source")
        result = check_json(canonical(self.proof / "RESULT.json"))
        need(result.get("status") == "PASS" and result.get("scope") == "ordinary-command-differential"
             and result.get("append_profile") is None and result.get("file_counterparts") == 1
             and all(type(result.get(k)) is int and result[k] == 0 for k in ("native", "debug", "release")),
             "missing actual sealed ordinary native/Go-free Rust differential")
        for kind in ("stdout", "stderr"):
            paths = [canonical(self.proof / (m + "-run." + kind)) for m in ("native", "debug", "release")]
            data = paths[0].read_bytes()
            expected = b"" if kind == "stdout" else b"17 true 34 51 8\n13330 9 22034 9 86 51\n"
            need(data == expected and all(path.read_bytes() == data for path in paths) and
                 result[kind + "_sha256"] == sha_bytes(data), "different actual ordinary process outputs")
        for stage, item in self.metadata.items():
            actual = canonical(self.proof / item["stdout"])
            need(digest(actual) == item["stdout_sha256"] and
                 canonical(self.proof / ("external-go-list-" + stage + ".status")).read_text() == "0\n",
                 "different retained actual Go-list metadata/status bytes")
        for name, item in self.retained.items():
            retained = canonical(self.proof / "external-selected" / name)
            need(retained.stat().st_size == item["bytes"] and digest(retained) == item["sha256"],
                 "different retained actual external module/source/export custody")
        tools = check_json(canonical(self.proof / "tool-custody.json"))
        need(tools["compiler_sha256"] == digest(self.binary) and tools["go_on_rust_path"] is False
             and tools["go"] == str(self.go), "different actual compiler or Go-free proof tool custody")
        for mode in ("native", "debug", "release"):
            need(canonical(self.proof / (mode + "-run.status")).read_text() == "0\n"
                 and re.fullmatch("[0-9a-f]{64}", result["binaries_sha256"][mode]) is not None,
                 "different actual ordinary process status/binary custody")
        return receipt, {
            "schema": "go2rust-independent-external-coexistence-component/v1",
            "scope": "sealed-authored-combined-state-source-abi-link-differential",
            "status": "PASS", "compiler_sha256": tools["compiler_sha256"],
            "fixture_sha256": FIXTURE, "source_checked_external_files": 1,
            "generated_local_source_files": 1, "manual_external_functions": 1,
            "manual_external_call_sites": 3, "manual_external_initializers": 1, "module_sum": MODULE_SUM, "go_mod_sum": GOMOD_SUM,
            "archive_sha256": self.input.archive_sha, "actual_metadata": self.metadata,
            "retained_external": self.retained, "generated_snapshot": self.selected,
            "startup_receipt_sha256": self.selected[receipt["startup_receipt_path"]],
            "external_receipt_sha256": self.selected["go2rust-external-manual-adapters.json"],
            "build_prerequisites": self.prerequisites, "actual_result": result,
        }


    def verify_local(self):
        self.check_selected()
        author = self.author["main"].__globals__
        original_snapshot = author["physical_source_manifest"](self.input.consumer)
        need(author["physical_source_manifest"](self.source) == original_snapshot,
             "different actual captured local source snapshot")
        tool = self.v1["checked_json"](canonical(self.proof / "tool-custody.json"))
        need(tool["compiler_sha256"] == digest(self.binary) and tool["go_on_rust_path"] is False
             and tool["go"] == str(self.go), "different actual combined pinned tools")
        proof = self.v2["Proof"](self.proof, LOCAL_MANIFEST, CONSUMER[LOCAL_MANIFEST],
                                 self.v1, author, self.selected, self.selected_sizes, self.prerequisites)
        v3 = self.v3
        manifest = proof.physical(proof.source, proof.manifest_rel, ".json")
        need(digest(manifest) == proof.manifest_sha and proof.snapshot.get(proof.manifest_rel) ==
             {"sha256": proof.manifest_sha, "bytes": manifest.stat().st_size},
             "different original local v3 input snapshot")
        bodies, initializers, omitted = v3["manifest_rows"](proof.check_json(manifest))
        v3["keys"](proof.receipt, ("schema", "manifest_path", "manifest_sha256", "manual_bodies",
                         "generated_concrete_instances", "generated_closure_bodies",
                         "generated_package_initializers", "generated_operations", "manual_wrapper_operations",
                         "adapters", "initializers", "initializer_owners", "startup",
                         "manual_initializer_actions", "mixed_package_initializer_owners",
                         "fully_generated_package_initializer_owners", "manual_initializer_bridge_operations"),
         ("readonly_runtime_path", "readonly_runtime_sha256"))
        need(proof.receipt["schema"] == "go2rust-manual-adapters/receipt-v2"
             and proof.receipt["manifest_path"] == proof.manifest_rel
             and v3["sha"](proof.receipt["manifest_sha256"]) == proof.manifest_sha,
             "different actual existing local body/initializer bridge receipt for the v3 manifest")
        proof.root = proof.selected_file(proof.generated, "src/main.rs", ".rs")
        proof.linked.add(proof.root)
        proof.check_source_counterparts()
        body_result, body_ops = proof.bodies(dict(bodies))
        initializer_result, owners = proof.initializer_rows(dict(initializers))
        # Exact bounded local readonly/owned Mark ABI; bind the actual
        # generated nominal Record ID to its physical generated fields,
        # not to a replacement hand-owned Rust struct.
        body_wrapper = proof.selected_file(proof.generated, "src/manual_adapter_1.rs", ".rs")
        body_bytes = body_wrapper.read_bytes()
        mark = re.fullmatch(
            rb"// Explicit manually owned Rust callable; generated ABI only\.\n"
            rb"#\[forbid\(unsafe_code\)\]\n#\[path = \"manual_adapter_1_source\.rs\"\]\nmod source;\n"
            rb"pub\(crate\) type Arg0<'a> = crate::go_manual_readonly::ReadOnlyBytes<'a>;\n"
            rb"pub\(crate\) type Result0 = crate::go_memory_types::(Record_[1-9][0-9]*);\n"
            rb"const IMPLEMENTATION: for<'a> fn\(Arg0<'a>\) -> Result0 = source::invoke;\n"
            rb"pub\(crate\) fn call\(a0: crate::go_memory::Slice<u8>\) -> Result0 \{\n"
            rb"    IMPLEMENTATION\(crate::go_manual_readonly::ReadOnlyBytes::from_slice\(&a0\)\)\n\}\n",
            body_bytes)
        need(mark is not None, "different actual generated local readonly/owned Mark ABI")
        record_file = proof.selected_file(proof.generated, "src/go_memory_types.rs", ".rs")
        mark_name = mark[1].decode("ascii")
        declaration = ["pub", "struct", mark_name, "{", "pub", "f_0_g_Number", ":", "u32", ",",
                       "pub", "f_1_g_Tag", ":", "u8", ",", "}"]
        need(len(self.v2["top_positions"](proof.tokens(record_file), declaration)) == 1,
             "different actual generated nominal Mark field carrier")
        proof.linked.add(record_file)
        startup = proof.startup(owners)
        proof.generated_occurrences(initializer_result, owners)
        accounting = proof.accounting(body_result, body_ops, initializer_result, owners)
        for row in [*proof.receipt["adapters"], *proof.receipt["initializers"]]:
            wrapper = proof.selected_file(proof.generated, row["wrapper_path"], ".rs")
            source = proof.selected_file(proof.generated, row["source_path"], ".rs")
            need(wrapper.read_text(encoding="utf-8").count(
                "#[forbid(unsafe_code)]\n#[path = " + self.v2["rust_quote"](Path(row["source_path"]).name) +
                "]\nmod source;\n") == 1 and "unsafe" not in proof.tokens(source),
                "different bounded actual safe local manual implementation source")
        # The existing v3 syntax parser only reads the exact selected
        # original Go files. Keep even its standard-library-only Go
        # invocation in the same isolated local-only cache/profile.
        overrides = {"GOMODCACHE": str(self.input.module_cache), "GOCACHE": str(self.input.go_cache),
                     "GOEXPERIMENT": "", "GOPRIVATE": "", "GONOPROXY": "none",
                     "GONOSUMDB": "none", "GOINSECURE": "", "GOVCS": "*:off",
                     "GIT_TERMINAL_PROMPT": "0"}
        prior_env = {key: os.environ.get(key) for key in overrides}
        os.environ.update(overrides)
        try:
            parsed, syntax = v3["parse_source_regions"](
                proof, self.syntax_helper, manifest, tool, self.v1, author, original_snapshot)
        finally:
            for key, prior in prior_env.items():
                if prior is None:
                    os.environ.pop(key, None)
                else:
                    os.environ[key] = prior
        by_file = v3["bind_files"](proof, parsed, self.v2)
        regions = v3["region_ledger"](proof, parsed, by_file, bodies, initializers, omitted, self.v2)
        source_deps = proof.source_and_dep_receipt()
        native = proof.differential()
        self.check_selected()
        need(author["physical_source_manifest"](self.input.consumer) == original_snapshot
             and author["physical_source_manifest"](self.source) == original_snapshot,
             "different actual local v3 source during independent combined proof")
        return proof, owners, startup, regions, {
            "schema": "go2rust-independent-local-coexistence-component/v1",
            "status": "PASS", "scope": "ordinary-explicit-local-v3-in-combined-source-hybrid",
            "manifest_sha256": proof.manifest_sha,
            "source_disposition_authority": "compiler actual checked object/graph/IR proof; independent original qualified source syntax spans and emitted absence/link checks",
            "source_init_order_authority": "compiler actual Go checker InitOrder; independent emitted ordered row proof and native differential",
            "adapters": body_result, "initializers": initializer_result,
            "initializer_owners": proof.receipt["initializer_owners"], "startup": startup,
            "accounting": accounting, "manual_unsafe_regions": regions, "independent_syntax": syntax,
            "native_differential": native, **source_deps,
        }

    def verify(self):
        external_receipt, external_summary = self.verify_external()
        proof, owners, startup, regions, local_summary = self.verify_local()
        joined = self.joint["verify_joint_coexistence"](
            proof, owners, startup, regions, external_receipt, self.v2)
        self.check_selected()
        need(self.input.snapshot(self.source) == CONSUMER
             and proof.generated_snapshot(proof.generated) == self.selected
             and external_summary["build_prerequisites"] == local_summary["build_prerequisites"]
             == self.prerequisites, "different actual combined selected source/physical link proof")
        return {
            "schema": "go2rust-independent-manual-external-coexistence/v1",
            "scope": "sealed-authored-ordinary-actual-local-v3-and-external-state-v2-source-abi-startup-link-differential",
            "status": "PASS", "fixture_sha256": FIXTURE,
            "compiler_sha256": digest(self.binary),
            "external_component": external_summary, "local_component": local_summary,
            "physical_join": joined,
        }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--fixture", type=Path, required=True)
    parser.add_argument("--module-cache", type=Path, required=True)
    parser.add_argument("--go-cache", type=Path, required=True)
    parser.add_argument("--module-archive", type=Path, required=True)
    parser.add_argument("--archive-sha256", required=True,
                        help="actual sealed local-only proxy preparer archive receipt")
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    base = Path(__file__).resolve(strict=True).parent
    author_file = canonical(base / "verify-typed-ir.py")
    v1_file = canonical(base / "verify-typed-ir-manual.py")
    v2_file = canonical(base / "verify-typed-ir-manual-initializer.py")
    v3_file = canonical(base / "verify-typed-ir-manual-unsafe-regions.py")
    syntax_helper = canonical(base / "typed-ir-manual-regions-source.go")
    joint_file = canonical(base / "verify-typed-ir-manual-coexistence-join.py")

    def immutable_helpers():
        return (digest(author_file) == AUTHOR_SHA256 and digest(v1_file) == V1_SHA256
                and digest(v2_file) == V2_SHA256 and digest(v3_file) == V3_SHA256
                and digest(syntax_helper) == SYNTAX_SHA256 and digest(joint_file) == JOINT_SHA256)

    need(immutable_helpers(), "immutable ordinary combined proof helpers differ")
    author = runpy.run_path(str(author_file), run_name="go2rust_coexistence_author")
    v1 = runpy.run_path(str(v1_file), run_name="go2rust_coexistence_v1_helpers")
    v2 = runpy.run_path(str(v2_file), run_name="go2rust_coexistence_v2_helpers")
    v3 = runpy.run_path(str(v3_file), run_name="go2rust_coexistence_v3_helpers")
    joint = runpy.run_path(str(joint_file), run_name="go2rust_coexistence_join_helpers")
    binary = canonical(args.binary.absolute())
    compiler_sha = digest(binary)
    fixture = canonical(args.fixture.absolute(), True)
    proof = args.evidence.absolute()
    canonical(proof.parent, True)
    need(not proof.exists() and not proof.is_relative_to(fixture),
         "combined evidence path must be new and outside the sealed source")
    input_ = SelectedInput(fixture, args.module_cache.absolute(), args.go_cache.absolute(),
                           args.module_archive.absolute(), args.archive_sha256, v1["generated_snapshot"])
    need(not proof.is_relative_to(input_.module_cache) and not proof.is_relative_to(input_.go_cache),
         "combined proof path must be outside isolated caches")
    driver = ExternalProof(input_, proof, binary, v1, v2, v3, joint, syntax_helper, author)
    main_ = author["main"]
    globals_ = main_.__globals__
    original_snapshot = globals_["physical_source_manifest"](input_.consumer)
    argv = sys.argv
    globals_["run"] = driver.run
    sys.argv = [str(author_file), "--binary", str(binary), "--source", str(input_.consumer),
                "--package", ".", "--tests", "omit", "--evidence", str(proof)]
    try:
        main_()
    finally:
        globals_["run"] = driver.original_run
        sys.argv = argv
    need(immutable_helpers() and compiler_sha == digest(binary)
         and globals_["physical_source_manifest"](input_.consumer) == original_snapshot
         and globals_["physical_source_manifest"](driver.source) == original_snapshot,
         "immutable combined proof helper, compiler or native source changed")
    joined = driver.verify()
    driver.check_selected()
    need(immutable_helpers() and compiler_sha == digest(binary)
         and globals_["physical_source_manifest"](input_.consumer) == original_snapshot
         and globals_["physical_source_manifest"](driver.source) == original_snapshot,
         "immutable combined proof helper, compiler or source changed during verification")
    put_json(proof / "MANUAL-EXTERNAL-COEXISTENCE-PROOF.json", joined)


if __name__ == "__main__":
    main()
