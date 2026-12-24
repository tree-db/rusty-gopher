#!/usr/bin/env python3
"""Prepare only the eight original writer modules measured missing in #857.

Source custody only. The caller independently restores the exact original
tracked source and old page source/toolchain artifact. Never fetch an old
module, expand to an unapproved dependency, or run a source package,
generator, native build, writer, reader, database workload or translation.
The new module cache is a separate, exact authenticated projection.
"""
import argparse
import hashlib
import http.client
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import types
import urllib.error
import urllib.request
import zipfile

PREPARE_SHA256 = "60d491608e5b058bf3bf0a696e7e2c750cbabee0a6aa5b5c4fae7d41dc83fdab"
COLLECTOR_SHA256 = "f63b574638246bd2bf1286e52b453bbb435e3d27ceb6a12f0a44fff9afe535f5"
ORIGINAL_COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL_ROOT_FILES = {
    "go.mod": (1613, "01d10380cb96f256d108836a4a5dce102752068d",
               "679b967af91fa4bd4ddcbe4da953fb069c840d9d1abc07e39c4bdfaa13154bdd"),
    "go.sum": (10487, "fe7fef4db2959524b6e3cd89c721a31c540924ea",
               "ca4e8b410ea126783110158097733d1343d66c62de721501074d60849cdf1a35"),
}
GO_BIN_BYTES = 15434598
GO_BIN_SHA256 = "d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"
MEASURED_STOP_SHA256 = "cee5f7c30090a4a249d1093aa82af4d2bb61aff2ef419a7e2afde46ff5f75e4c"
OLD_ARCHIVES = (
    ("github.com/tree-db/go-crc32-asm", "v0.1.0", 20, 21363,
     "f55517e8e8ef800a3b0d1cf8608cd3044924bbd52f6488500e70110437fcf599"),
    ("golang.org/x/sys", "v0.48.0", 554, 2094772,
     "3a47e06431ba1e24d5b2aca3a7ce31fd13faff34df3e5d8e63f105ff9d0c1786"),
)
# The eight actual cache-only misses, each matching both immutable
# original go.sum rows. This is not a command-line module allowlist.
MISSING = (
    ("github.com/prince776/go-dst-kit", "v0.4.0",
     "h1:KIBnLBHhvc18ZRA94wG+U8QoatSJ1Tn0j//k0UZ4aJA=",
     "h1:tIPbnYTmMvBEICpHbzTam6GG5sPchDXstzGcGv+4v/c="),
    ("github.com/tree-db/compress", "v1.20.5-treedb.1",
     "h1:m36eC74Ni2AR4uHFuLq174Lyhky0diSI5bmoTyjyZyo=",
     "h1:BZ2FDgwaUDxyQjvZwvruTM6jxfCukyw+XVp+5h0O1ng="),
    ("github.com/cespare/xxhash/v2", "v2.3.0",
     "h1:UL815xU9SqsFlibzuggzjXhog7bL6oX9BbNZnL2UFvs=",
     "h1:VGX0DQ3Q6kWi7AoAeZDth3/j3BFtOZR5XLFGgcrjCOs="),
    ("github.com/pierrec/lz4/v4", "v4.1.36-0.20261212211254-8812da3e29e4",
     "h1:L1jUHkhDNeKXLcfCnmBw3GI4JsPU+r6lIacQOlDagTA=",
     "h1:R7aiqKav9M7+k1JW19D7y7rcavDvw9Te/YTdFJyNXBs="),
    ("github.com/tree-db/minlz", "v0.2.0",
     "h1:YUPFAGnMrzQOZ+uAro8sLXN+IIR53RwPngH2ERV9+Pc=",
     "h1:TMUh7YuyVaaCNSb9cPWvTVIJNiDAGIaDm81pxSnFMww="),
    ("github.com/zeebo/xxh3", "v1.2.0",
     "h1:J5D9epA3pBi041LR569/d9Adg8FoKMDlRPkipmnvPBg=",
     "h1:Ixz7D6573Znr/qeF4abgw0rLO/D2WsgAjKl9Z1IwJak="),
    ("github.com/tidwall/btree", "v1.8.1",
     "h1:27ehoXvm5AG/g+1VxLS1SD3vRhp/H7LuEfwNvddEdmA=",
     "h1:jBbTdUWhSZClZWoDg54VnvV7/54modSOzDN7VXftj1A="),
    ("github.com/klauspost/cpuid/v2", "v2.4.2",
     "h1:xRw7IZEsAgVCp6trS/DgWbTAqpixhmywgVgBjYGg1bQ=",
     "h1:19jmZ9mjzoF//ddRSUsv0zfBTJWh3QJh9FNxZTMrGxU="),
)
PROXY = "https://proxy.golang.org"
SUFFIXES = (".info", ".mod", ".zip")


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode("ascii") + b"\0" + raw).hexdigest()


def canonical(path, directory=False):
    p = Path(path)
    require(p.is_absolute() and p == p.resolve(strict=True),
            "noncanonical exact custody input")
    mode = p.lstat().st_mode
    require(stat.S_ISDIR(mode) if directory else stat.S_ISREG(mode),
            "nonregular exact custody input")
    return p


def load_reviewed(path, digest, name):
    path = canonical(path)
    raw = path.read_bytes()
    require(sha(raw) == digest, "different actual reviewed source helper")
    sys.dont_write_bytecode = True
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), module.__dict__)
    return module


def original_module_files(c, root):
    rows = []
    for name, (size, blob, digest) in ORIGINAL_ROOT_FILES.items():
        path = c.inside(root, canonical(root / name))
        raw = path.read_bytes()
        require(len(raw) == size and git_blob(raw) == blob and sha(raw) == digest,
                "different exact original module source input: " + name)
        rows.append({"path": name, "bytes": size, "git": blob, "sha256": digest})
    sums = c.module_sums(root)
    require(len(MISSING) == 8 and len({(m[0], m[1]) for m in MISSING}) == 8
            and all(sums.get((path, version)) == module_sum
                    and sums.get((path, version + "/go.mod")) == mod_sum
                    for path, version, module_sum, mod_sum in MISSING),
            "different exact eight measured original go.sum module intents")
    return rows, sums


def old_custody(c, goroot, old_modcache, sums):
    # Reuse the prior independent full archive/member/checksum and
    # selected stock pin check. No writes to this retained cache.
    result = c.check_known_sources(goroot, old_modcache, sums)
    modules = result["known_cache_modules"]
    require(len(modules) == len(OLD_ARCHIVES) == 2, "different retained two-module cache")
    expected = set()
    for rec, (path, version, count, size, digest) in zip(modules, OLD_ARCHIVES, strict=True):
        require(rec["path"] == path and rec["version"] == version
                and len(rec["extracted"]) == count
                and rec["archive"]["bytes"] == size and rec["archive"]["sha256"] == digest,
                "different exact retained original module archive")
        root = canonical(rec["root"], directory=True)
        for key in ("archive", "mod", "info", "ziphash"):
            expected.add(c.inside(old_modcache, canonical(rec[key]["path"])))
        for name in rec["extracted"]:
            expected.add(c.inside(old_modcache, canonical(root / c.relative_name(name))))
    # The retained source artifact is the clean projection, not a
    # writable Go download staging cache with extra module versions.
    actual = set()
    for directory, dirs, files in os.walk(old_modcache, followlinks=False):
        directory = canonical(directory, directory=True)
        for name in dirs:
            c.inside(old_modcache, canonical(directory / name, directory=True))
        for name in files:
            actual.add(c.inside(old_modcache, canonical(directory / name)))
    require(actual == expected, "different complete retained two-module physical cache census")
    return result


def fetch_exact_missing(c, old, path, version, suffix, output):
    require((path, version) in {(row[0], row[1]) for row in MISSING}
            and suffix in SUFFIXES, "unapproved measured writer module source request")
    relative = c.escape_module(path) + "/@v/" + c.escape_module(version) + suffix
    url = PROXY + "/" + relative
    require(old.https_identity(url).hostname == "proxy.golang.org",
            "different exact official module transport")
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({}), old.OfficialArchiveRedirect())
    maximum = old.MAX_ARCHIVE if suffix == ".zip" else old.MAX_META
    try:
        with opener.open(urllib.request.Request(url, method="GET", headers={
                "Accept-Encoding": "identity",
                "User-Agent": "treedb-writer-source-custody/1",
        }), timeout=90) as response:
            final = old.https_identity(response.geturl())
            require(response.status == 200 and
                    ((final.hostname == "proxy.golang.org" and response.geturl() == url)
                     or (final.hostname == "storage.googleapis.com"
                         and final.path.startswith("/proxy-golang-org-prod/"))),
                    "different exact official module response")
            require(response.headers.get("Content-Encoding", "identity") == "identity",
                    "unexpected encoded official module source")
            raw = response.read(maximum + 1)
            require(0 < len(raw) <= maximum, "module source outside reviewed byte bound")
    except old.OfficialAcquisitionDeadline:
        raise
    except (urllib.error.URLError, TimeoutError, http.client.IncompleteRead) as exc:
        # Never print ambient credentials or signed redirect query strings.
        raise ValueError("official fixed module source acquisition failed for "
                         + path + "@" + version + suffix + ": " + type(exc).__name__) from None
    destination = output / c.relative_name(relative)
    destination.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    c.emit(destination, raw)
    return raw, {"requested": url, "final_host": final.hostname,
                 "final_path": final.path, "bytes": len(raw), "sha256": sha(raw),
                 "file": relative}


def exact_info(raw, version):
    def unique(pairs):
        value = {}
        for key, member in pairs:
            require(key not in value, "duplicate actual module info field")
            value[key] = member
        return value
    value = json.loads(raw, object_pairs_hook=unique)
    require(isinstance(value, dict) and value.get("Version") == version
            and isinstance(value.get("Time"), str) and value["Time"],
            "different exact actual official module info")
    return value


def project_exact_cache(c, source, target, row, verified, sums):
    """Copy only the actual authenticated module source/cache member set."""
    path, version = verified["path"], verified["version"]
    require(row.get("Path") == path and row.get("Version") == version
            and not row.get("Error") and row.get("Replace") is None
            and row.get("Sum") == verified["sum"]
            and row.get("GoModSum") == verified["go_mod_sum"],
            "different actual selected file-only module seed row")
    escaped = c.escape_module(path) + "/@v/" + c.escape_module(version)
    prefix = source / "cache" / "download" / c.relative_name(escaped)
    for field, suffix in (("Info", ".info"), ("GoMod", ".mod"), ("Zip", ".zip")):
        require(row.get(field) == str(prefix) + suffix,
                "different actual file-only cache metadata path")
    cached = c.check_cached_module(row, source, sums)
    require(cached["archive"]["sha256"] == verified["official_responses"][".zip"]["sha256"]
            and cached["mod"]["sha256"] == verified["official_responses"][".mod"]["sha256"]
            and cached["extracted"] == verified["members"],
            "different actual cached module source from verified official archive")
    actual_info = c.object_json(c.read_file(cached["info"]["path"]), "actual module cache info")
    require(actual_info.get("Version") == verified["info_version"]
            and actual_info.get("Time") == verified["info_time"],
            "different actual selected cache version/time")

    def copy_record(record):
        src = c.inside(source, canonical(record["path"]))
        relative = src.relative_to(source)
        dst = target / relative
        dst.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        raw = src.read_bytes()
        require(len(raw) == record["bytes"] and sha(raw) == record["sha256"],
                "different physical authenticated module cache member")
        c.emit(dst, raw)

    for key in ("archive", "mod", "info", "ziphash"):
        copy_record(cached[key])
    extracted = canonical(cached["root"], directory=True)
    for name, rec in sorted(cached["extracted"].items()):
        member = c.inside(extracted, canonical(extracted / c.relative_name(name)))
        copy_record(dict(rec, path=str(member)))
    root = target / (c.escape_module(verified["path"]) + "@" +
                     c.escape_module(verified["version"]))
    metadata = dict(row, Dir=str(root))
    projected = c.check_cached_module(metadata, target, sums)
    require(projected["extracted"] == cached["extracted"]
            and all(projected[key]["sha256"] == cached[key]["sha256"]
                    and projected[key]["bytes"] == cached[key]["bytes"]
                    for key in ("archive", "mod", "info", "ziphash")),
            "different complete exact new module cache projection")
    return projected


def validate_projection(c, cache, modules):
    expected = set()
    for module in modules:
        rec = module["cache"]
        root = canonical(rec["root"], directory=True)
        for key in ("archive", "mod", "info", "ziphash"):
            expected.add(c.inside(cache, canonical(rec[key]["path"])))
        for name in rec["extracted"]:
            expected.add(c.inside(cache, canonical(root / c.relative_name(name))))
    actual = set()
    for directory, dirs, files in os.walk(cache, followlinks=False):
        directory = canonical(directory, directory=True)
        for name in dirs:
            c.inside(cache, canonical(directory / name, directory=True))
        for name in files:
            actual.add(c.inside(cache, canonical(directory / name)))
    require(actual == expected, "different complete exact eight-only cache members")
    return len(actual)


def validate_seed_stage(c, stage, clean, modules):
    # Go's private staging cache can contain bounded lock/index files.
    # Never include those in the clean output or accept another module
    # source/version. Verify the staged source again against the projection.
    expected = set()
    for directory, dirs, files in os.walk(clean, followlinks=False):
        directory = canonical(directory, directory=True)
        for name in dirs:
            c.inside(clean, canonical(directory / name, directory=True))
        for name in files:
            path = c.inside(clean, canonical(directory / name))
            relative = path.relative_to(clean)
            other = c.inside(stage, canonical(stage / relative))
            require(other.read_bytes() == path.read_bytes(),
                    "different staged source from clean module projection")
            expected.add(other)
    metadata = {stage / "cache/lock"}
    for module in modules:
        prefix = stage / "cache/download" / c.escape_module(module["path"]) / "@v"
        metadata.add(prefix / "list")
        metadata.add(prefix / (c.escape_module(module["version"]) + ".lock"))
    actual = set()
    for directory, dirs, files in os.walk(stage, followlinks=False):
        directory = canonical(directory, directory=True)
        for name in dirs:
            c.inside(stage, canonical(directory / name, directory=True))
        for name in files:
            actual.add(c.inside(stage, canonical(directory / name)))
    require(expected <= actual <= (expected | metadata),
            "unrepresented source or module version in file-only staging cache")
    return sorted(str(path.relative_to(stage)) for path in actual - expected)


def prepare_exact_eight(repository, original_root, goroot, old_modcache, output):
    """Return the new exact-eight module source receipt and clean cache path.

    The caller owns the complete original source/retained artifact proof.
    This helper independently rechecks pinned root module files, toolchain
    binary and selected stock/two old module custody before and after.
    It never writes the old cache or combines caches.
    """
    repository = canonical(repository, directory=True)
    original_root = canonical(original_root, directory=True)
    goroot = canonical(goroot, directory=True)
    old_modcache = canonical(old_modcache, directory=True)
    old = load_reviewed(repository / "scripts/verify/prepare-treedb-page-module-cache.py",
                       PREPARE_SHA256, "page_previous_exact_preseed")
    collector_path = repository / "scripts/verify/capture-treedb-page-library-selection.py"
    require(sha(canonical(collector_path).read_bytes()) == COLLECTOR_SHA256,
            "different existing source/custody helper")
    c = old.load_collector(collector_path)
    require(old.PROXY == PROXY and old.COLLECTOR_SHA256 == COLLECTOR_SHA256
            and c.COMMIT == ORIGINAL_COMMIT and c.TREE == ORIGINAL_TREE
            and len(c.KNOWN_CACHE_MODULES) == 2
            and not ({m[:2] for m in MISSING} & {m[:2] for m in c.KNOWN_CACHE_MODULES}),
            "different fixed new/old source custody scope")
    go = canonical(goroot / "bin/go")
    tool = c.physical(go)
    require(tool["bytes"] == GO_BIN_BYTES and tool["sha256"] == GO_BIN_SHA256
            and c.read_file(goroot / "VERSION").splitlines()[0] == b"go1.26.3",
            "different exact retained Go installation")
    old_sources, sums = original_module_files(c, original_root)
    old_proof = old_custody(c, goroot, old_modcache, sums)
    out = Path(output)
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not out.exists() and not out.is_symlink(),
            "nonexclusive exact-eight source output")
    for inp in (repository, original_root, goroot, old_modcache):
        require(out != inp and out not in inp.parents and inp not in out.parents,
                "new source custody output intersects immutable input")
    out.mkdir(mode=0o700)
    phase = "prerequisite"
    try:
        for name in ("home", "tmp", "gopath", "gocache", "seed-cache",
                     "modcache", "file-proxy", "seed", "logs", "licenses"):
            (out / name).mkdir(mode=0o700)
        proxy, stage, cache = [out / x for x in ("file-proxy", "seed-cache", "modcache")]
        seed, logs = out / "seed", out / "logs"
        env = {"PATH": f"{goroot}/bin:/usr/bin:/bin",
               "HOME": str(out / "home"), "TMPDIR": str(out / "tmp"),
               "LC_ALL": "C", "TZ": "UTC", "GOENV": "off",
               "GO111MODULE": "on", "GOWORK": "off", "GOTOOLCHAIN": "local",
               "GOROOT": str(goroot), "GOPATH": str(out / "gopath"),
               "GOCACHE": str(out / "gocache"), "GOCACHEPROG": "",
               "GOMODCACHE": str(stage), "GOOS": "linux", "GOARCH": "amd64",
               "GOAMD64": "v1", "CGO_ENABLED": "0", "GOFLAGS": "",
               "GOEXPERIMENT": "", "GOFIPS140": "off", "GODEBUG": "",
               "GOPROXY": proxy.as_uri(), "GONOPROXY": "none", "GOSUMDB": "off",
               "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none",
               "GOINSECURE": ""}
        keys = ["GOVERSION", "GOMOD"] + sorted(
            k for k in env if k.startswith("GO") or k == "CGO_ENABLED")
        def probe(tag):
            actual = c.object_json(c.run(logs, tag, [go, "env", "-json", *keys], seed, env),
                                   "exact file-only writer module seed profile")
            for key in keys:
                want = ("go1.26.3" if key == "GOVERSION" else "/dev/null" if key == "GOMOD"
                        else "" if key == "GOENV" else env[key])
                require(actual.get(key) == want, "different exact file-only profile: " + key)
            return actual
        effective = probe("go-env-before")
        c.emit_json(out / "request.json", {
            "schema": "treedb-writer-exact-eight-module-preseed/request-v1",
            "measured_stop_sha256": MEASURED_STOP_SHA256,
            "original_commit": ORIGINAL_COMMIT, "original_tree": ORIGINAL_TREE,
            "original_module_files": old_sources,
            "go": tool, "effective_file_seed_profile": effective,
            "official_proxy": PROXY, "modules": MISSING,
            "official_acquisition_wall_seconds": old.OFFICIAL_ACQUISITION_SECONDS,
            "application_execution": False, "new_transitive_acquisition": False,
        })
        phase = "official_exact_eight_module_source_acquisition"
        modules = []
        total_zip = total_expanded = 0
        # Same previous real signal deadline and bounded redirect/read.
        # A new missing module or any unavailable response is a stop.
        with old.official_acquisition_deadline():
            for path, version, module_sum, mod_sum in MISSING:
                bodies, responses = {}, {}
                for suffix in SUFFIXES:
                    bodies[suffix], responses[suffix] = fetch_exact_missing(
                        c, old, path, version, suffix, proxy)
                # This verifier is immutable from the prior reviewed
                # helper. Its CRC special case applies only to the
                # old canonical CRC module, never to these eight.
                checked_info = exact_info(bodies[".info"], version)
                members, notices, info = old.verify_download(
                    c, path, version, module_sum, mod_sum, bodies)
                require(info == checked_info, "different actual checked module info")
                total_zip += len(bodies[".zip"])
                total_expanded += sum(r["bytes"] for r in members.values())
                require(total_zip <= 8 * old.MAX_ARCHIVE
                        and total_expanded <= 8 * old.MAX_EXPANDED,
                        "new exact-eight source exceeds reviewed aggregate bound")
                nd = out / "licenses" / str(len(modules) + 1)
                nd.mkdir(mode=0o700)
                notice_rows = []
                for name, raw in sorted(notices.items()):
                    notice = nd / c.relative_name(name)
                    c.emit(notice, raw)
                    notice_rows.append(c.physical(notice))
                modules.append({"path": path, "version": version, "sum": module_sum,
                                "go_mod_sum": mod_sum, "official_responses": responses,
                                "members": members, "notices": notice_rows,
                                "info_version": info["Version"], "info_time": info["Time"]})
        c.emit_json(out / "verified-official-source-archives.json", modules)
        phase = "local_file_only_eight_module_seed"
        args = [go, "mod", "download", "-json"] + [
            path + "@" + version for path, version, _, _ in MISSING]
        c.emit_json(out / "file-only-seed-request.json",
                    {"argv": [str(x) for x in args], "cwd": str(seed), "env": env})
        rows = c.decode_rows(c.run(logs, "file-only-module-seed", args, seed, env))
        by_module = {(r.get("Path"), r.get("Version")): r for r in rows}
        require(len(rows) == len(by_module) == len(MISSING) == 8
                and set(by_module) == {(m[0], m[1]) for m in MISSING},
                "different exact eight-only file seed module census")
        phase = "exact_eight_member_projection"
        for module in modules:
            row = by_module[(module["path"], module["version"])]
            module["cache"] = project_exact_cache(c, stage, cache, row, module, sums)
        member_count = validate_projection(c, cache, modules)
        staging_metadata = validate_seed_stage(c, stage, cache, modules)
        require(original_module_files(c, original_root) == (old_sources, sums)
                and old_custody(c, goroot, old_modcache, sums) == old_proof
                and c.physical(go) == tool and probe("go-env-after") == effective,
                "different original module inputs/toolchain/retained cache during preseed")
        receipt = {
            "schema": "treedb-writer-exact-eight-module-preseed/result-v1",
            "measured_stop_sha256": MEASURED_STOP_SHA256,
            "original_commit": ORIGINAL_COMMIT, "original_tree": ORIGINAL_TREE,
            "original_module_files": old_sources, "go": tool,
            "effective_file_seed_profile": effective,
            "actual_module_cache": str(cache), "cache_regular_files": member_count,
            "excluded_staging_metadata": staging_metadata,
            "modules": modules, "old_known_sources_unchanged": old_proof,
            "application_execution": False, "native_build": False,
            "startup_effect_authority": False, "new_transitive_acquisition": False,
        }
        c.emit_json(out / "WRITER-MISSING-MODULES-PRESEED.json", receipt)
        return receipt
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile, old.OfficialAcquisitionDeadline) as exc:
        stop = {"schema": "treedb-writer-exact-eight-module-preseed/stop-v1",
                "phase": phase, "reason": str(exc),
                "application_execution": False, "native_build": False,
                "startup_effect_authority": False,
                "new_transitive_acquisition": False,
                "post_failure_immutability_verified": False}
        c.emit_json(out / "WRITER-MISSING-MODULES-PRESEED-STOP.json", stop)
        raise


if __name__ == "__main__":
    a = argparse.ArgumentParser(description=__doc__)
    a.add_argument("--repository", type=Path, required=True)
    a.add_argument("--original", type=Path, required=True)
    a.add_argument("--goroot", type=Path, required=True)
    a.add_argument("--old-modcache", type=Path, required=True)
    a.add_argument("--out", type=Path, required=True)
    p = a.parse_args()
    prepare_exact_eight(p.repository, p.original, p.goroot, p.old_modcache, p.out)
