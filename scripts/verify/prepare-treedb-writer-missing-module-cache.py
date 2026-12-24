#!/usr/bin/env python3
"""Prepare only the separately reviewed original writer module cohorts of #857.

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
# The single additional intent measured by the retained completed-eight replay.
# It is a distinct reviewed cohort; neither invocation accepts a user module list.
NEXT_STOP_SHA256 = "27e3b1dd92573502ba0cc1859bc3302c983091070faf446bab18dc0a6439642f"
RETAINED_EIGHT_RECEIPT_SHA256 = "9ebb2ddbf677b20f49556d4ea04c81c1070da49431b534a23cbdae8ce22fa31c"
NEXT_MISSING = (
    ("github.com/klauspost/compress", "v1.20.5",
     "h1:rJj5VjH4xQxbnLphg6eqUcDxRFCw1jpMdDY9qXlrwSs=",
     "h1:LUdAzn7YLVvxLpc7y3V1m40wESHTgc1422pwwBSKYuI="),
)
# Actual prior eight physical cache pins independently reviewed in the
# second STOP. Each ZIP hash binds its complete regular member bytes;
# check_cached_module repeats archive/extraction and original h1 proof.
RETAINED_EIGHT_CACHE = (
    (710, 8763840, (
        (3037374, "5c6b51996316ec5ed0390e15b4444da94c0cc935c9735a8f2fbfd276db8f7d99"),
        (143, "e78f03b4ceb7224ca9884c7052963064956638fb422a28ba1bb559a8f080da5b"),
        (196, "7a9a3212aec62522af62fb5b5df80b5b0ec11bff2e2570a470e22bafb9b5eb27"),
        (47, "c8b7ae46fef63842b007e8c340d56cb6309017a0f8538d0dfbc2491922360201"),
    )),
    (885, 53023054, (
        (42115528, "c0664a887118184fe5dfb19eeb22a2ae857fe0326565a47649dcc461f08375c6"),
        (199, "666ea87a270ad18b42c881ce4aed3859893b26b85cd08bdc3727bde6a0e450b5"),
        (212, "55c61bd63a614040ce51821db670d2f4fd97fb9385d5295194a6d133ce1f630c"),
        (47, "15367d87488a41c13f04864804bec8d24a0f0ff79b94dd49cae7ae195063ae7c"),
    )),
    (21, 32401, (
        (17573, "145a26cdc7c49db566017b807c4989ee7f7ddeb569423e9cb99f995fac3621d3"),
        (45, "a090f8eaaf59cc2adf163299ebefe797e1dca3f6add2c8e88a6a3b90ba538b02"),
        (190, "3430177c73d37fcd2771ca178514a2eb723c84430e275dd31f1cb116a5547c74"),
        (47, "10a9b34454c2ab44eaa0867ac35a2026bb155b738b9ace06f976ce92bc1654c9"),
    )),
    (256, 49316020, (
        (41853698, "e40a18d507c55c5c33715d757fa4132ea8e993bce17497f81d2506581f59d90c"),
        (323, "e5b0678a90e42b5640663acce8363048754fe65da89982f6b61b848557eae420"),
        (193, "ffb582e78852fd2c9a9adf35152560b96077249aef6ea5f6a12f25a9c8063718"),
        (47, "b5c7e40eb59e331c791b3f3d985e600852836d1f1d568ed64b7b84861a0aa780"),
    )),
    (203, 25445871, (
        (16273100, "fb166a8e6ef5cad22b093993454367a5cf5b02dd6e3d4b4f3659f729a9e8097a"),
        (209, "541b88aec304c038cf294408ab26fbd3f07e72ec334021b8eedbb848998572c6"),
        (189, "4ea744093e93d7e13ea88f151c08fb2a70574e004cea677bc121295abfb804ad"),
        (47, "5dea5532b6fd6ca0cc8f49ccee2c88f7c763d2b67979476f75b57aa989a6bcbd"),
    )),
    (34, 687420, (
        (292119, "7d7e4ad75d3bd646f861fe555110bded626cdfc8874dcfda56e014597ca86fef"),
        (116, "9bee4104d840c70abbc666f6f3f9a8e665ccb8149ec62f9673afc7f23d249114"),
        (186, "02cdb78b61d65803add6ff38c447463b91f351b43ee3ce0a3460af76b11fc7ec"),
        (47, "93a6e3e2b4c973ab49006bccb7939c534c6225bc9550ee796e598e222d0e0232"),
    )),
    (13, 180829, (
        (40057, "f0be94aae6cc3dcd394af929859a95b24c6f67874438d7d4b1661e346929eeb0"),
        (41, "6e4b45895d980825a0b6f8abbdb8889bef2eb8dcdb8676623af7fd59f406a819"),
        (189, "29c3535fa07417558f6225ee4e4313e34e5f5d3acb0e09d22aa3d6c85b8815ff"),
        (47, "d10058eaa85a689a00c788e3ea2e8264603082a4ada0c359d49272fbb695ae3a"),
    )),
    (42, 260807, (
        (88474, "4cd77a9cc99022734e2efdaaab8c1b6459c55490d75b954dc4d2560f50b178a3"),
        (82, "4bd71f7c099dbf6aa86987c62ab49004366200ace82b8cf557694ccb3ddbed2d"),
        (191, "98c0fe260f7b0586b3146787775dd938c0ec41b5598d45b17f209919dad22fde"),
        (47, "defa75001e66dfa5bd9143f9f36ff0b726f038f2b120faa56e9edd5209fdbbf4"),
    )),
)
RETAINED_EIGHT_FILE_COUNT = 2196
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


def fetch_exact_missing(c, old, path, version, suffix, output, cohort):
    require((cohort is MISSING or cohort is NEXT_MISSING)
            and (path, version) in {(row[0], row[1]) for row in cohort}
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


def validate_projection(c, cache, modules, label="eight"):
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
    require(actual == expected, "different complete exact " + label + "-only cache members")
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


def retained_eight_custody(c, cache, sums):
    require(len(MISSING) == len(RETAINED_EIGHT_CACHE) == 8,
            "different actual previous eight source roster")
    modules = []
    for (path, version, module_sum, mod_sum), (count, expanded, pins) in zip(
            MISSING, RETAINED_EIGHT_CACHE, strict=True):
        root = cache / (c.escape_module(path) + "@" + c.escape_module(version))
        rec = c.check_cached_module({
            "Path": path, "Version": version, "Sum": module_sum,
            "GoModSum": mod_sum, "Dir": str(root),
        }, cache, sums)
        require(len(rec["extracted"]) == count
                and sum(x["bytes"] for x in rec["extracted"].values()) == expanded
                and tuple((rec[key]["bytes"], rec[key]["sha256"])
                          for key in ("archive", "mod", "info", "ziphash")) == pins,
                "different actual retained eight module physical cache")
        modules.append({"cache": rec})
    require(validate_projection(c, cache, modules) == RETAINED_EIGHT_FILE_COUNT,
            "different actual retained eight complete physical cache")
    return modules


def prepare_exact_eight(repository, original_root, goroot, old_modcache, output):
    # Retain the exact prior API and schema. Later replay does not call this.
    return _prepare_measured_missing(repository, original_root, goroot, old_modcache,
                                     output, MISSING, None)


def prepare_exact_one(repository, original_root, goroot, old_modcache,
                      retained_eight_cache, output):
    # No prior module is fetched again; only the single current measured miss.
    return _prepare_measured_missing(repository, original_root, goroot, old_modcache,
                                     output, NEXT_MISSING, retained_eight_cache)


def _prepare_measured_missing(repository, original_root, goroot, old_modcache,
                              output, cohort, retained_eight_cache):
    """Return the separately reviewed cohort's exact clean source projection.

    The caller owns the original source and retained artifact proof. Both
    lanes independently recheck original module source, toolchain and old
    cache custody. The second lane additionally requires the exact actual
    eight successful cache projections before any new source request.
    """
    next_scope = cohort is NEXT_MISSING
    require((cohort is MISSING and retained_eight_cache is None)
            or (next_scope and retained_eight_cache is not None),
            "different fixed measured module cohort")
    label = "one" if next_scope else "eight"
    measured_stop = NEXT_STOP_SHA256 if next_scope else MEASURED_STOP_SHA256
    receipt_prefix = "treedb-writer-exact-" + label + "-module-preseed"
    receipt_name = ("WRITER-ONE-MISSING-MODULE-PRESEED.json" if next_scope
                    else "WRITER-MISSING-MODULES-PRESEED.json")
    stop_name = ("WRITER-ONE-MISSING-MODULE-PRESEED-STOP.json" if next_scope
                 else "WRITER-MISSING-MODULES-PRESEED-STOP.json")
    repository = canonical(repository, directory=True)
    original_root = canonical(original_root, directory=True)
    goroot = canonical(goroot, directory=True)
    old_modcache = canonical(old_modcache, directory=True)
    if next_scope:
        retained_eight_cache = canonical(retained_eight_cache, directory=True)
        require(retained_eight_cache != old_modcache
                and retained_eight_cache not in old_modcache.parents
                and old_modcache not in retained_eight_cache.parents,
                "overlapping prior source cache custody")
    old = load_reviewed(repository / "scripts/verify/prepare-treedb-page-module-cache.py",
                       PREPARE_SHA256, "page_previous_exact_preseed")
    collector_path = repository / "scripts/verify/capture-treedb-page-library-selection.py"
    require(sha(canonical(collector_path).read_bytes()) == COLLECTOR_SHA256,
            "different existing source/custody helper")
    c = old.load_collector(collector_path)
    require(old.PROXY == PROXY and old.COLLECTOR_SHA256 == COLLECTOR_SHA256
            and c.COMMIT == ORIGINAL_COMMIT and c.TREE == ORIGINAL_TREE
            and len(c.KNOWN_CACHE_MODULES) == 2
            and not ({m[:2] for m in cohort} & {m[:2] for m in c.KNOWN_CACHE_MODULES})
            and (not next_scope or not ({m[:2] for m in cohort} & {m[:2] for m in MISSING})),
            "different fixed new/old source custody scope")
    go = canonical(goroot / "bin/go")
    tool = c.physical(go)
    require(tool["bytes"] == GO_BIN_BYTES and tool["sha256"] == GO_BIN_SHA256
            and c.read_file(goroot / "VERSION").splitlines()[0] == b"go1.26.3",
            "different exact retained Go installation")
    old_sources, sums = original_module_files(c, original_root)
    old_proof = old_custody(c, goroot, old_modcache, sums)
    retained_proof = None
    if next_scope:
        require(len(NEXT_MISSING) == 1 and all(
            sums.get((path, version)) == module_sum
            and sums.get((path, version + "/go.mod")) == mod_sum
            for path, version, module_sum, mod_sum in NEXT_MISSING),
            "different single measured original go.sum module intent")
        retained_proof = retained_eight_custody(c, retained_eight_cache, sums)
    out = Path(output)
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not out.exists() and not out.is_symlink(),
            "nonexclusive exact-" + label + " source output")
    inputs = (repository, original_root, goroot, old_modcache)
    if next_scope:
        inputs += (retained_eight_cache,)
    for inp in inputs:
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
        request = {
            "schema": receipt_prefix + "/request-v1",
            "measured_stop_sha256": measured_stop,
            "original_commit": ORIGINAL_COMMIT, "original_tree": ORIGINAL_TREE,
            "original_module_files": old_sources,
            "go": tool, "effective_file_seed_profile": effective,
            "official_proxy": PROXY, "modules": cohort,
            "official_acquisition_wall_seconds": old.OFFICIAL_ACQUISITION_SECONDS,
            "application_execution": False, "new_transitive_acquisition": False,
        }
        if next_scope:
            request["retained_eight_receipt_sha256"] = RETAINED_EIGHT_RECEIPT_SHA256
        c.emit_json(out / "request.json", request)
        phase = "official_exact_" + label + "_module_source_acquisition"
        modules = []
        total_zip = total_expanded = 0
        # Same previous real signal deadline and bounded redirect/read.
        # A new missing module or any unavailable response is a stop.
        with old.official_acquisition_deadline():
            for path, version, module_sum, mod_sum in cohort:
                bodies, responses = {}, {}
                for suffix in SUFFIXES:
                    bodies[suffix], responses[suffix] = fetch_exact_missing(
                        c, old, path, version, suffix, proxy, cohort)
                # This verifier is immutable from the prior reviewed
                # helper. Its CRC special case applies only to the
                # old canonical CRC module, never to either new cohort.
                checked_info = exact_info(bodies[".info"], version)
                members, notices, info = old.verify_download(
                    c, path, version, module_sum, mod_sum, bodies)
                require(info == checked_info, "different actual checked module info")
                total_zip += len(bodies[".zip"])
                total_expanded += sum(r["bytes"] for r in members.values())
                require(total_zip <= len(cohort) * old.MAX_ARCHIVE
                        and total_expanded <= len(cohort) * old.MAX_EXPANDED,
                        "new exact-" + label + " source exceeds reviewed aggregate bound")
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
        phase = "local_file_only_" + label + "_module_seed"
        args = [go, "mod", "download", "-json"] + [
            path + "@" + version for path, version, _, _ in cohort]
        c.emit_json(out / "file-only-seed-request.json",
                    {"argv": [str(x) for x in args], "cwd": str(seed), "env": env})
        rows = c.decode_rows(c.run(logs, "file-only-module-seed", args, seed, env))
        by_module = {(r.get("Path"), r.get("Version")): r for r in rows}
        require(len(rows) == len(by_module) == len(cohort)
                and set(by_module) == {(m[0], m[1]) for m in cohort},
                "different exact " + label + "-only file seed module census")
        phase = "exact_" + label + "_member_projection"
        for module in modules:
            row = by_module[(module["path"], module["version"])]
            module["cache"] = project_exact_cache(c, stage, cache, row, module, sums)
        member_count = validate_projection(c, cache, modules, label)
        staging_metadata = validate_seed_stage(c, stage, cache, modules)
        require(original_module_files(c, original_root) == (old_sources, sums)
                and old_custody(c, goroot, old_modcache, sums) == old_proof
                and c.physical(go) == tool and probe("go-env-after") == effective
                and (not next_scope or retained_eight_custody(
                    c, retained_eight_cache, sums) == retained_proof),
                "different original module inputs/toolchain/retained cache during preseed")
        receipt = {
            "schema": receipt_prefix + "/result-v1",
            "measured_stop_sha256": measured_stop,
            "original_commit": ORIGINAL_COMMIT, "original_tree": ORIGINAL_TREE,
            "original_module_files": old_sources, "go": tool,
            "effective_file_seed_profile": effective,
            "actual_module_cache": str(cache), "cache_regular_files": member_count,
            "excluded_staging_metadata": staging_metadata,
            "modules": modules, "old_known_sources_unchanged": old_proof,
            "application_execution": False, "native_build": False,
            "startup_effect_authority": False, "new_transitive_acquisition": False,
        }
        if next_scope:
            receipt["retained_eight_receipt_sha256"] = RETAINED_EIGHT_RECEIPT_SHA256
            receipt["retained_eight_cache_unchanged"] = retained_proof
        c.emit_json(out / receipt_name, receipt)
        return receipt
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile, old.OfficialAcquisitionDeadline) as exc:
        stop = {"schema": receipt_prefix + "/stop-v1",
                "phase": phase, "reason": str(exc),
                "application_execution": False, "native_build": False,
                "startup_effect_authority": False,
                "new_transitive_acquisition": False,
                "post_failure_immutability_verified": False}
        c.emit_json(out / stop_name, stop)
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
