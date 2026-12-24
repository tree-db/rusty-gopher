#!/usr/bin/env python3
"""Acquire only the two reviewed original TreeDB page dependency module
archives from the official Go module proxy, authenticate each against
the immutable original go.sum, seed only an isolated file-only cache.

This is source custody, not program, test, benchmark, compiler
translation, native reader or startup-effect qualification.
"""
import argparse
import contextlib
import hashlib
import http.client
import io
import json
from pathlib import Path
import signal
import stat
import subprocess
import sys
import types
import urllib.error
import urllib.parse
import urllib.request
import zipfile

COLLECTOR_SHA256 = "f1fa1a15c22a4b2b6956f348169f58709196bb1a4824dc4e1464548827d0d658"
PROXY = "https://proxy.golang.org"
MODULES = (
    ("github.com/tree-db/go-crc32-asm", "v0.1.0",
     "h1:E5SDZL6X4kDosvo+zV4kLtnxV6+Uc0j47wbcfWj/1pk=",
     "h1:EpR2vvQOWOcIJAr5BhzfP6mFNkcoFwf5nE2vAKf/CQY="),
    ("golang.org/x/sys", "v0.48.0",
     "h1:bbX/i/6MgT9BVLM9RT1thmxL04yeTAhbEz4SyadbXoo=",
     "h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og="),
)
MAX_ARCHIVE = 64 * 1024 * 1024
MAX_EXPANDED = 256 * 1024 * 1024
MAX_META = 1024 * 1024
OFFICIAL_ACQUISITION_SECONDS = 300
_OWNED = None
_PHASE = "prerequisite"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


class OfficialAcquisitionDeadline(RuntimeError):
    pass


@contextlib.contextmanager
def official_acquisition_deadline():
    # The pinned Linux/Python main process uses an actual real-time
    # interrupt, not a timestamp checked only after a blocking read.
    # Raising in the signal handler interrupts a trickling socket read.
    # All six requests and their receipt validation share one budget.
    require(signal.getitimer(signal.ITIMER_REAL) == (0.0, 0.0),
            "unexpected existing official source acquisition timer")
    def expired(signum, frame):
        raise OfficialAcquisitionDeadline("official fixed module source acquisition exceeded its 300-second wall deadline")
    previous = signal.signal(signal.SIGALRM, expired)
    try:
        signal.setitimer(signal.ITIMER_REAL, OFFICIAL_ACQUISITION_SECONDS)
        yield
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        signal.signal(signal.SIGALRM, previous)


def load_collector(path):
    path = Path(path)
    require(path.is_absolute() and path == path.resolve(strict=True)
            and stat.S_ISREG(path.lstat().st_mode),
            "different exact reviewed selection collector path")
    raw = path.read_bytes()
    require(digest(raw) == COLLECTOR_SHA256,
            "different exact reviewed selection collector")
    sys.dont_write_bytecode = True
    module = types.ModuleType("page_selection_custody")
    module.__file__ = str(path)
    # Execute the same authenticated raw buffer, never re-read source
    # through an import loader or pre-existing bytecode cache.
    exec(compile(raw, str(path), "exec"), module.__dict__)
    require(tuple(module.KNOWN_CACHE_MODULES) == MODULES,
            "different exact reviewed module pin agreement")
    return module


def https_identity(url):
    parsed = urllib.parse.urlsplit(url)
    require(parsed.scheme == "https" and parsed.hostname
            and parsed.username is None and parsed.password is None
            and parsed.port in (None, 443) and not parsed.fragment,
            "refused noncanonical official source transport")
    return parsed


class OfficialArchiveRedirect(urllib.request.HTTPRedirectHandler):
    # Go's public module proxy can serve .zip via its own Google Cloud
    # Storage bucket. No unrelated host, protocol, method or module URL.
    max_redirections = 3
    max_repeats = 1

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        source, target = https_identity(req.full_url), https_identity(newurl)
        require(source.hostname in ("proxy.golang.org", "storage.googleapis.com")
                and target.hostname == "storage.googleapis.com"
                and target.path.startswith("/proxy-golang-org-prod/")
                and req.get_method() == "GET",
                "refused redirect outside official Go module archive storage")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def fetch_exact(c, path, version, suffix, output):
    require(suffix in (".info", ".mod", ".zip")
            and any((path, version) == row[:2] for row in MODULES),
            "unapproved module proxy source request")
    relative = c.escape_module(path) + "/@v/" + c.escape_module(version) + suffix
    url = PROXY + "/" + relative
    require(https_identity(url).hostname == "proxy.golang.org", "different fixed module proxy")
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), OfficialArchiveRedirect())
    maximum = MAX_ARCHIVE if suffix == ".zip" else MAX_META
    try:
        with opener.open(urllib.request.Request(url, method="GET",
                                                headers={"Accept-Encoding": "identity",
                                                         "User-Agent": "treedb-page-source-custody/1"}),
                         timeout=90) as response:
            final = https_identity(response.geturl())
            require(response.status == 200 and
                    ((final.hostname == "proxy.golang.org" and response.geturl() == url)
                     or (final.hostname == "storage.googleapis.com"
                         and final.path.startswith("/proxy-golang-org-prod/"))),
                    "different actual official module response")
            require(response.headers.get("Content-Encoding", "identity") == "identity",
                    "different encoded module proxy content")
            content = response.read(maximum + 1)
            require(0 < len(content) <= maximum, "module proxy content outside fixed source byte bound")
    except OfficialAcquisitionDeadline:
        raise
    except (urllib.error.URLError, TimeoutError, http.client.IncompleteRead) as e:
        # Do not retain signed redirect query strings or ambient proxy credentials.
        raise ValueError(f"official fixed module source acquisition failed for {path}@{version}{suffix}: {type(e).__name__}") from None
    destination = output / relative
    destination.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    c.emit(destination, content)
    return content, {"requested": url, "final_host": final.hostname,
                     "final_path": final.path, "sha256": digest(content), "bytes": len(content),
                     "file": destination.relative_to(output).as_posix()}


def verify_download(c, path, version, module_sum, mod_sum, raw):
    info = c.object_json(raw[".info"], "official module version info")
    require(info.get("Version") == version and isinstance(info.get("Time"), str)
            and info["Time"], "different actual module proxy version metadata")
    require(c.hash1({"go.mod": digest(raw[".mod"])}) == mod_sum,
            "different original go.mod h1")
    prefix = path + "@" + version + "/"
    hash_entries, regular, license_bytes = {}, {}, {}
    total = 0
    with zipfile.ZipFile(io.BytesIO(raw[".zip"])) as archive:
        for member in archive.infolist():
            name = member.filename
            require(name.startswith(prefix) and name not in hash_entries,
                    "different or duplicate original module archive member")
            relative = name[len(prefix):]
            if member.is_dir():
                if relative:
                    c.relative_name(relative.rstrip("/"))
                require(member.file_size == 0, "nonempty declared module archive directory")
                data = c.archive_member_bytes(archive, member)
                require(not data, "nonempty module archive directory")
            else:
                c.relative_name(relative)
                typ = stat.S_IFMT(member.external_attr >> 16)
                require(typ in (0, stat.S_IFREG), "nonregular module archive member")
                total += member.file_size
                require(total <= MAX_EXPANDED, "module archive expanded beyond fixed source bound")
                data = c.archive_member_bytes(archive, member)
                regular[relative] = {"sha256": digest(data), "bytes": len(data)}
                if "/" not in relative and relative in ("LICENSE", "LICENSE.txt", "LICENSE.md",
                                                         "PATENTS", "NOTICE", "COPYING"):
                    require(data, "empty module license or notice")
                    license_bytes[relative] = data
            hash_entries[name] = digest(data)
    require(c.hash1(hash_entries) == module_sum
            and regular.get("go.mod", {}).get("sha256") == digest(raw[".mod"]),
            "different actual module archive original go.sum h1 or module definition")
    require(any(name.startswith("LICENSE") or name == "COPYING" for name in license_bytes),
            "missing selected module license custody")
    if path == MODULES[0][0]:
        for name, (size, checksum) in c.EXTERNAL_PINS.items():
            require(regular.get(name) == {"bytes": size, "sha256": checksum},
                    f"different known original external CRC source {name}")
    return regular, license_bytes, info


def main():
    global _OWNED, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--collector", required=True, type=Path)
    p.add_argument("--original", required=True, type=Path)
    p.add_argument("--go", required=True, type=Path)
    p.add_argument("--git", required=True, type=Path)
    p.add_argument("--out", required=True, type=Path)
    a = p.parse_args()
    c = load_collector(a.collector)
    root = c.canonical(a.original, "directory")
    go = c.canonical(a.go, "file")
    git = c.canonical(a.git, "file")
    goroot = c.canonical(go.parent.parent, "directory")
    require(go == goroot / "bin/go", "different actual Go binary installation")
    out = a.out
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not out.exists() and not out.is_symlink(), "nonexclusive preseed output")
    for inp in (root, goroot):
        require(out != inp and out not in inp.parents and inp not in out.parents,
                "preseed output intersects authenticated input")
    out.mkdir(mode=0o700)
    _OWNED = (c, out)
    for name in ("home", "tmp", "gopath", "gocache", "modcache", "file-proxy", "seed", "logs", "licenses"):
        (out / name).mkdir(mode=0o700)
    home, tmp, seed, logs = [out / key for key in ("home", "tmp", "seed", "logs")]
    proxy, modcache = out / "file-proxy", out / "modcache"
    env = {"PATH": f"{goroot}/bin:/usr/bin:/bin", "HOME": str(home), "TMPDIR": str(tmp),
           "LC_ALL": "C", "TZ": "UTC", "GOENV": "off", "GO111MODULE": "on",
           "GOWORK": "off", "GOTOOLCHAIN": "local", "GOROOT": str(goroot),
           "GOPATH": str(out / "gopath"), "GOCACHE": str(out / "gocache"),
           "GOCACHEPROG": "", "GOMODCACHE": str(modcache), "GOOS": "linux",
           "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOFLAGS": "",
           "GOEXPERIMENT": "", "GOFIPS140": "off", "GODEBUG": "",
           "GOPROXY": proxy.as_uri(), "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    git_env = {k: env[k] for k in ("PATH", "HOME", "TMPDIR", "LC_ALL", "TZ")}
    git_env.update({"GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null",
                    "GIT_OPTIONAL_LOCKS": "0", "GIT_NO_REPLACE_OBJECTS": "1",
                    "GIT_NO_LAZY_FETCH": "1", "GIT_TERMINAL_PROMPT": "0"})
    git_args = [git, "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
                "-c", "core.hooksPath=/dev/null", "-C", root]
    def original(phase):
        commit = c.run(logs, phase + "-original-commit", git_args + ["rev-parse", "HEAD"], root, git_env)
        tree = c.run(logs, phase + "-original-tree", git_args + ["rev-parse", "HEAD^{tree}"], root, git_env)
        require(commit == (c.COMMIT + "\n").encode() and tree == (c.TREE + "\n").encode(),
                "different exact original commit/tree")
        status = c.run(logs, phase + "-original-status", git_args + ["status", "--porcelain=v1",
                       "-z", "--untracked-files=all", "--ignore-submodules=none"], root, git_env)
        require(not status, "different original source working snapshot")
        raw = c.run(logs, phase + "-original-tracked", git_args + ["ls-tree", "-r", "-z", "HEAD"], root, git_env)
        rows = c.git_rows(raw)
        return rows, c.check_original(root, rows)
    check = original("before")
    sums = c.module_sums(root)
    require(all(sums.get((path, version)) == module_sum and
                sums.get((path, version + "/go.mod")) == mod_sum
                for path, version, module_sum, mod_sum in MODULES),
            "known module pins differ from original go.sum before any source acquisition")
    tool = c.physical(go)
    keys = ["GOVERSION", "GOMOD"] + sorted(k for k in env if k.startswith("GO") or k == "CGO_ENABLED")
    def probe(tag):
        actual = c.object_json(c.run(logs, tag, [go, "env", "-json", *keys], seed, env),
                               "actual effective file-only Go seed profile")
        for key in keys:
            required = ("go1.26.3" if key == "GOVERSION" else "/dev/null" if key == "GOMOD"
                        else "" if key == "GOENV" else env[key])
            require(actual.get(key) == required, f"different exact preseed Go environment {key}")
        return actual
    effective = probe("go-env-before")
    c.emit_json(out / "request.json", {"schema": "treedb-page-module-preseed/request-v1",
                 "original_commit": c.COMMIT, "original_tree": c.TREE,
                 "go": tool, "effective_file_seed_profile": effective,
                 "official_proxy": PROXY, "modules": MODULES,
                 "official_acquisition_wall_seconds": OFFICIAL_ACQUISITION_SECONDS,
                 "application_execution": False})
    _PHASE = "official_exact_module_source_acquisition"
    modules = []
    with official_acquisition_deadline():
        for path, version, module_sum, mod_sum in MODULES:
            bodies, response_receipts = {}, {}
            for suffix in (".info", ".mod", ".zip"):
                raw, rec = fetch_exact(c, path, version, suffix, proxy)
                bodies[suffix] = raw
                response_receipts[suffix] = rec
            files, notices, info = verify_download(c, path, version, module_sum, mod_sum, bodies)
            notice_records = []
            notice_dir = out / "licenses" / str(len(modules) + 1)
            notice_dir.mkdir(mode=0o700)
            for name, content in sorted(notices.items()):
                file = notice_dir / name
                c.emit(file, content)
                notice_records.append(c.physical(file))
            modules.append({"path": path, "version": version, "sum": module_sum, "go_mod_sum": mod_sum,
                            "official_responses": response_receipts, "members": files, "notices": notice_records,
                            "info_version": info["Version"], "info_time": info["Time"]})
    c.emit_json(out / "verified-official-source-archives.json", modules)
    # The only Go download process is strictly local to the authenticated
    # file proxy. No network proxy, no VCS, no parent main module, no
    # installed source/application execution, and only two explicit args.
    _PHASE = "local_file_only_cache_seed"
    args = [go, "mod", "download", "-json"] + [path + "@" + version for path, version, _, _ in MODULES]
    raw = c.run(logs, "file-only-module-seed", args, seed, env)
    rows = c.decode_rows(raw)
    by_module = {(row.get("Path"), row.get("Version")): row for row in rows}
    require(len(rows) == len(MODULES) == len(by_module), "different file-only seed module census")
    for module in modules:
        path, version = module["path"], module["version"]
        row = by_module.get((path, version))
        require(row and not row.get("Error") and row.get("Sum") == module["sum"]
                and row.get("GoModSum") == module["go_mod_sum"],
                f"different actual file-only module seed {path}@{version}")
        cache = c.check_cached_module(row, modcache, sums)
        require(cache["archive"]["sha256"] == module["official_responses"][".zip"]["sha256"]
                and cache["mod"]["sha256"] == module["official_responses"][".mod"]["sha256"]
                and cache["extracted"] == module["members"],
                "different actual local module cache vs authenticated source response")
        cached_info = c.object_json(c.read_file(cache["info"]["path"]),
                                    "actual local seeded module info")
        require(cached_info["Version"] == module["info_version"] and cached_info["Time"] == module["info_time"],
                "different selected cache metadata time/version")
        module["cache"] = cache
    require(original("after") == check and c.physical(go) == tool
            and probe("go-env-after") == effective, "original preseed source/profile changed")
    c.emit_json(out / "PAGE-MODULE-PRESEED.json", {
        "schema": "treedb-page-module-preseed/result-v1", "original_commit": c.COMMIT,
        "original_tree": c.TREE, "go": tool, "effective_file_seed_profile": effective,
        "actual_module_cache": str(modcache), "modules": modules,
        "application_execution": False, "startup_effect_authority": False,
    })


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile, OfficialAcquisitionDeadline) as exc:
        stop = {"schema": "treedb-page-module-preseed/stop-v1", "phase": _PHASE,
                "reason": str(exc), "application_execution": False, "post_failure_immutability_verified": False}
        if _OWNED is not None:
            c, out = _OWNED
            c.emit_json(out / "PAGE-MODULE-PRESEED-STOP.json", stop)
        print(json.dumps(stop, ensure_ascii=True, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
