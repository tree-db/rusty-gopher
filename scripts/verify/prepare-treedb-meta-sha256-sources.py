#!/usr/bin/env python3
"""Exact source custody and offline metadata for the existing SHA256 Cargo pair.

First scope: only nine historically target-required pinned source archives.
Second explicit scope: reuse all nine from the actual first source artifact
and obtain only the measured locked inactive libc resolution input. Neither
scope admits arbitrary source/cache search, registry/credential fallback,
native build or application execution. The final target graph is still
exactly the same nine active packages; any other missing input is a STOP.
"""
import argparse
from contextlib import contextmanager
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import signal
import stat
import subprocess
import sys
import tarfile
import tomllib
import urllib.error
import urllib.request

DONOR_PATH = "internal/compiler/native_stock_sha256.go"
DONOR_SHA256 = "c2e723e31cc98208224e49de8db9bc7734ba637681c0004762ec6f506576fd2d"
CARGO_SHA256 = "45596ebde39f5dab77f1db775bdb3bf1eaa1f8082e93d4eb1f95a6846ca447a0"
LOCK_SHA256 = "6abccc9c6f2d991e7c6923c1e10133734626f02e5beb427711d53a9c9705d198"
TARGET = "x86_64-unknown-linux-gnu"
RUST_VERSION = "1.93.1"
REGISTRY = "registry+https://github.com/rust-lang/crates.io-index"
ORIGIN = "https://static.crates.io"
MAX_ARCHIVE = 4 * 1024 * 1024
MAX_MEMBER = 16 * 1024 * 1024
MAX_EXPANDED = 64 * 1024 * 1024
MAX_FILES = 10000
MAX_METADATA = 8 * 1024 * 1024
SOURCE_WALL_SECONDS = 300
# Exact historical Cargo.lock rows; libc is deliberately not in ACTIVE.
# File checksums below are original lock checksums, not new observations.
LOCK_ROWS = {
    "block-buffer": ("0.10.4",
        "3078c7629b62d3f0439517fa394996acacc5cbc91c5a20d8c658e77abd503a71", ("generic-array",)),
    "cfg-if": ("1.0.4",
        "9330f8b2ff13f34540b44e946ef35111825727b38d33286ef986142615121801", ()),
    "cpufeatures": ("0.2.17",
        "59ed5838eebb26a2bb2e58f6d5b5316989ae9d08bab10e0e6d103e656d1b0280", ("libc",)),
    "crypto-common": ("0.1.6",
        "1bfb12502f3fc46cca1bb51ac28df9d618d813cdc3d2f25b9fe775a34af26bb3", ("generic-array", "typenum")),
    "digest": ("0.10.7",
        "9ed9a281f7bc9b7576e61468ba615a66a5c8cfdff42420a70aa82701a3b1e292", ("block-buffer", "crypto-common")),
    "generic-array": ("0.14.7",
        "85649ca51fd72272d7821adaf274ad91c288277713d9c18820d8499a7ff69e9a", ("typenum", "version_check")),
    "libc": ("0.2.172",
        "d750af042f7ef4f724306de029d18836c26c1765a54a6a3f094cbd23a7267ffa", ()),
    "sha2": ("0.10.9",
        "a7507d819769d01a365ab707794a4084392c824f54a7a6a7862f8c3d0892b283", ("cfg-if", "cpufeatures", "digest")),
    "typenum": ("1.19.0",
        "562d481066bde0658276a35467c4af00bdc6ee726305698a55b86e61d7ad82bb", ()),
    "version_check": ("0.9.5",
        "0b928f33d975fc6ad9f86c8f283853ad26bdd5b10b7f1542aa2fa15e2289105a", ()),
}
ACTIVE = tuple(name for name in LOCK_ROWS if name != "libc")
# Actual first source-custody receipt and independent raw archive census.
# This required input cannot be replaced by a fresh acquisition of the nine.
RETAINED_SOURCE_BYTES = 87970
RETAINED_SOURCE_SHA256 = "7dd9ab6792800707f1c03c445dfb9e162afe9013103d0bc1d03dd41f6ffc85e4"
RETAINED_STOP_PROOF_SHA256 = "498f3acd478722610c6e5aa2d4199939bb28681de32c7bc349510de789a2d274"
RETAINED_ARCHIVES = {
    "block-buffer-0.10.4.crate": (10538, 10, 35038),
    "cfg-if-1.0.4.crate": (9360, 14, 25721),
    "cpufeatures-0.2.17.crate": (13466, 16, 44343),
    "crypto-common-0.1.6.crate": (8760, 8, 26342),
    "digest-0.10.7.crate": (19557, 21, 87395),
    "generic-array-0.14.7.crate": (15950, 16, 67822),
    "sha2-0.10.9.crate": (29271, 31, 114050),
    "typenum-1.19.0.crate": (76414, 26, 613167),
    "version_check-0.9.5.crate": (15554, 13, 60150),
}
RESOLUTION_ONLY = "libc"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def canonical(path, directory=False):
    p = Path(path)
    require(p.is_absolute() and p == p.resolve(strict=True),
            "noncanonical physical SHA custody input")
    mode = p.lstat().st_mode
    require(stat.S_ISDIR(mode) if directory else stat.S_ISREG(mode),
            "nonregular physical SHA custody input")
    return p


def relative(name):
    p = PurePosixPath(name)
    require(name and p.parts and not p.is_absolute() and p.as_posix() == name
            and all(x not in ("", ".", "..") for x in p.parts)
            and not any(x in name for x in ("\\", "\0", "\n", "\r")),
            "noncanonical SHA archive relative member")
    return p


def checked_bytes(path, limit, expected=None):
    p = canonical(path)
    before = p.stat()
    require(0 <= before.st_size <= limit, "physical SHA custody byte bound")
    raw = p.read_bytes()
    after = p.stat()
    require(len(raw) == before.st_size == after.st_size
            and (before.st_ino, before.st_mtime_ns) == (after.st_ino, after.st_mtime_ns)
            and (expected is None or digest(raw) == expected),
            "different actual pinned SHA custody bytes")
    return raw


def record(path, raw):
    return {"path": str(path), "bytes": len(raw), "sha256": digest(raw)}


def emit(path, raw):
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("xb") as file:
        file.write(raw)
    require(checked_bytes(path, max(len(raw), 1)) == raw, "changed SHA custody output")


def emit_json(path, value):
    emit(path, (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=True) + "\n").encode())


def unique_object(raw):
    def pairs(rows):
        out = {}
        for key, value in rows:
            require(key not in out, "duplicate exact SHA metadata object key")
            out[key] = value
        return out
    r = json.loads(raw, object_pairs_hook=pairs)
    require(isinstance(r, dict), "different SHA metadata JSON object")
    return r


def legacy_pair(repository):
    raw = checked_bytes(repository / relative(DONOR_PATH), 128 * 1024, DONOR_SHA256)
    source = raw.decode("utf-8")
    cargo = re.findall(r"(?m)^const nativeSHA256Cargo = \x60([^\x60]*)\x60$", source)
    lock = re.findall(r"(?m)^const nativeSHA256Lock = \x60([^\x60]*)\x60$", source)
    require(len(cargo) == len(lock) == 1, "different exact legacy Cargo source literals")
    manifest, lock_bytes = cargo[0].encode(), lock[0].encode()
    require(digest(manifest) == CARGO_SHA256 and digest(lock_bytes) == LOCK_SHA256,
            "different exact existing SHA Cargo pair")
    m, l = tomllib.loads(manifest.decode()), tomllib.loads(lock_bytes.decode())
    require(m == {"package": {"name": "go2rust-output", "version": "0.0.0",
                              "edition": "2021", "publish": False},
                  "dependencies": {"sha2": "=0.10.9"}}
            and l.get("version") == 4,
            "different existing command SHA profile")
    packages = {row["name"]: row for row in l["package"]}
    require(len(l["package"]) == len(packages) == len(LOCK_ROWS) + 1
            and set(packages) == set(LOCK_ROWS) | {"go2rust-output"}
            and packages["go2rust-output"] == {"name": "go2rust-output", "version": "0.0.0",
                                               "dependencies": ["sha2"]},
            "different exact existing SHA Cargo.lock package roster")
    for name, (version, checksum, deps) in LOCK_ROWS.items():
        expected = {"name": name, "version": version, "source": REGISTRY, "checksum": checksum}
        if deps:
            expected["dependencies"] = list(deps)
        require(packages[name] == expected, "different exact locked SHA dependency row: " + name)
    return manifest, lock_bytes


@contextmanager
def source_deadline():
    def expired(signum, frame):
        raise TimeoutError("exact SHA source acquisition wall deadline")
    require(signal.getitimer(signal.ITIMER_REAL) == (0.0, 0.0),
            "unexpected existing SHA source deadline")
    previous = signal.signal(signal.SIGALRM, expired)
    signal.setitimer(signal.ITIMER_REAL, SOURCE_WALL_SECONDS)
    try:
        yield
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        signal.signal(signal.SIGALRM, previous)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise ValueError("unexpected redirect from exact official crate source")


def archive_bytes(name, existing, resolution_only=False):
    require(len(ACTIVE) == 9 and (name in ACTIVE or
            resolution_only and name == RESOLUTION_ONLY), "unapproved SHA source archive")
    version, checksum, _ = LOCK_ROWS[name]
    filename = f"{name}-{version}.crate"
    candidate = existing / filename if existing is not None else None
    if candidate is not None and os.path.lexists(candidate):
        require(not resolution_only or name in ACTIVE,
                "different actual retained nine archive roster")
        raw = checked_bytes(candidate, MAX_ARCHIVE - 1, checksum)
        require(raw, "empty retained SHA archive")
        if resolution_only:
            require(len(raw) == RETAINED_ARCHIVES[filename][0],
                    "different actual retained nine archive size")
        return raw, {"kind": "existing_exact_archive", **record(candidate, raw)}
    # The second measured invocation must never acquire any of the
    # prior successful nine. A missing exact retained file is a STOP.
    require(not resolution_only or name == RESOLUTION_ONLY,
            "missing actual retained prior SHA source archive")
    # A fixed official direct HTTPS content address; no ambient proxy,
    # tokens, unreviewed redirect, registry index query or alternate source.
    url = ORIGIN + f"/crates/{name}/{filename}"
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    try:
        with opener.open(urllib.request.Request(url, method="GET", headers={
                "Accept-Encoding": "identity",
                "User-Agent": "rusty-gopher-exact-sha-source/1",
        }), timeout=45) as response:
            require(response.status == 200 and response.geturl() == url
                    and response.headers.get("Content-Encoding", "identity") == "identity",
                    "different exact official SHA crate response")
            raw = response.read(MAX_ARCHIVE)
    except (urllib.error.URLError, TimeoutError) as exc:
        raise ValueError("fixed official SHA source unavailable: " + filename) from None
    require(0 < len(raw) < MAX_ARCHIVE and digest(raw) == checksum,
            "different original locked SHA crate bytes: " + filename)
    return raw, {"kind": "official_exact_archive", "url": url,
                 "bytes": len(raw), "sha256": digest(raw)}


def archive_members(raw, name, version):
    root = f"{name}-{version}"
    members, modes, directory_names, seen = {}, {}, set(), set()
    expanded = 0
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz") as z:
        for item in z:
            n = item.name
            require(n not in seen and len(seen) < MAX_FILES,
                    "duplicate or excessive exact SHA archive members")
            seen.add(n)
            if n == root:
                require(item.isdir() and item.size == 0, "different SHA crate archive root")
                continue
            require(n.startswith(root + "/"), "different actual SHA crate archive owner")
            rel = n[len(root)+1:]
            relative(rel)
            if item.isdir():
                require(item.size == 0, "nonempty SHA archive directory")
                directory_names.add(rel)
                continue
            require(item.isreg() and not item.issparse() and 0 <= item.size <= MAX_MEMBER,
                    "nonregular or excessive exact SHA archive member")
            require(rel not in (".cargo-checksum.json", ".cargo-ok"),
                    "unexpected raw Cargo-generated custody metadata")
            expanded += item.size
            require(expanded <= MAX_EXPANDED, "excessive SHA expanded source archive")
            fp = z.extractfile(item)
            require(fp is not None, "missing actual SHA archive source member")
            with fp:
                data = fp.read(item.size + 1)
            require(len(data) == item.size and rel not in members, "different actual regular SHA archive member")
            members[rel] = data
            modes[rel] = stat.S_IMODE(item.mode)
            require(not modes[rel] & 0o7000, "unexpected privileged SHA archive member mode")
    require("Cargo.toml" in members and members, "missing crate Cargo manifest")
    return members, modes, directory_names


def package_inputs(members, name, version):
    manifest = tomllib.loads(members["Cargo.toml"].decode("utf-8"))
    package = manifest.get("package")
    require(isinstance(package, dict) and package.get("name") == name
            and package.get("version") == version, "different actual crate Cargo manifest identity")
    expression, license_file = package.get("license"), package.get("license-file")
    require((isinstance(expression, str) and expression.strip())
            or (isinstance(license_file, str) and license_file.strip()),
            "missing actual SHA crate license declaration")
    notices = []
    for rel in members:
        leaf = relative(rel).name.casefold()
        if leaf.startswith(("license", "licence", "copying", "notice", "copyright")):
            notices.append(rel)
    if license_file is not None:
        require(isinstance(license_file, str) and license_file.strip(),
                "noncanonical actual license-file")
        chosen = relative(license_file).as_posix()
        require(chosen in members, "missing actual declared license file")
        notices.append(chosen)
    notices = sorted(set(notices))
    require(notices and all(members[rel] for rel in notices), "missing actual physical crate notices")
    # Preserve actual compile-time declarations, not guessed enabled
    # flags from the lock. No build script/proc-macro is executed here.
    declared = {key: manifest.get(key, {}) for key in
                ("features", "dependencies", "build-dependencies", "dev-dependencies", "target", "lib")}
    build = package.get("build")
    script = (build if isinstance(build, str) else
              "build.rs" if build is not False and "build.rs" in members else None)
    if build is True:
        require(script is not None, "explicit crate build script absent")
    if script is not None:
        relative(script)
        require(script in members, "missing actual declared crate build script")
    return {"manifest": {"bytes": len(members["Cargo.toml"]), "sha256": digest(members["Cargo.toml"])},
            "manifest_original": ({"bytes": len(members["Cargo.toml.orig"]),
                                    "sha256": digest(members["Cargo.toml.orig"])}
                                   if "Cargo.toml.orig" in members else None),
            "license": expression, "license_file": license_file,
            "notices": [{"relative": r, "bytes": len(members[r]), "sha256": digest(members[r])}
                        for r in notices],
            "declared": declared, "edition": package.get("edition"),
            "rust_version": package.get("rust-version"), "links": package.get("links"),
            "build_script": ({"relative": script, "bytes": len(members[script]),
                              "sha256": digest(members[script])} if script is not None else None)}


def directory_census(root):
    out = {}
    for folder, dirs, files in os.walk(root, followlinks=False):
        folder = canonical(folder, directory=True)
        for name in dirs:
            canonical(folder / name, directory=True)
        for name in files:
            p = canonical(folder / name)
            raw = checked_bytes(p, MAX_MEMBER)
            out[p.relative_to(root).as_posix()] = {"bytes": len(raw), "sha256": digest(raw),
                                                 "execute_mode": stat.S_IMODE(p.stat().st_mode) & 0o111}
    return out


def freeze_directory(root):
    for p in root.rglob("*"):
        mode = p.lstat().st_mode
        require(stat.S_ISDIR(mode) or stat.S_ISREG(mode), "nonregular SHA custody output tree")
        p.chmod(stat.S_IMODE(mode) & ~0o222)
    root.chmod(stat.S_IMODE(root.stat().st_mode) & ~0o222)


def subprocess_metadata(argv, cwd, env, evidence, label):
    try:
        r = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=120, check=False)
    except subprocess.TimeoutExpired as exc:
        emit(evidence / (label + ".stdout"), exc.stdout or b"")
        emit(evidence / (label + ".stderr"), exc.stderr or b"")
        emit_json(evidence / (label + ".status.json"), {"timed_out": True})
        raise
    require(len(r.stdout) <= MAX_METADATA and len(r.stderr) <= MAX_METADATA,
            "excessive exact source-only metadata output")
    emit(evidence / (label + ".stdout"), r.stdout)
    emit(evidence / (label + ".stderr"), r.stderr)
    emit_json(evidence / (label + ".status.json"),
              {"exit": r.returncode, "stdout_sha256": digest(r.stdout),
               "stderr_sha256": digest(r.stderr)})
    require(r.returncode == 0 and not r.stderr,
            "offline exact SHA metadata refused; preserve source artifacts, no additional acquisition")
    return r.stdout


def resolve_features(raw, probe, vendor, resolution_only=False):
    doc = unique_object(raw)
    packages = {p["id"]: p for p in doc["packages"]}
    nodes = {n["id"]: n for n in doc["resolve"]["nodes"]}
    require(len(packages) == len(doc["packages"]) and len(nodes) == len(doc["resolve"]["nodes"]),
            "duplicate actual Cargo selected package/node")
    root_id = doc["resolve"]["root"]
    require(root_id in packages and root_id in nodes, "missing actual Cargo metadata root")
    names = {}
    for key, pkg in packages.items():
        name = pkg["name"]
        require(name not in names.values(), "duplicate exact selected SHA package name")
        names[key] = name
        if key == root_id:
            require(name == "go2rust-output" and pkg["version"] == "0.0.0"
                    and pkg.get("source") is None
                    and canonical(pkg["manifest_path"]) == probe / "Cargo.toml",
                    "different exact metadata-only root")
        else:
            require((name in ACTIVE or resolution_only and name == RESOLUTION_ONLY)
                    and pkg["version"] == LOCK_ROWS[name][0]
                    and pkg.get("source") == REGISTRY
                    and canonical(pkg["manifest_path"]) == vendor / f"{name}-{LOCK_ROWS[name][0]}" / "Cargo.toml",
                    "different active exact SHA source identity")
    active_names = set(ACTIVE) | {"go2rust-output"}
    all_names = set(names.values())
    allowed_names = active_names | ({RESOLUTION_ONLY} if resolution_only else set())
    active_ids = {key for key,name in names.items() if name in active_names}
    require(active_names <= all_names <= allowed_names
            and active_ids <= set(nodes) <= set(packages),
            "different exact active target SHA package roster")
    reached, stack = set(), [root_id]
    while stack:
        key = stack.pop()
        if key in reached:
            continue
        reached.add(key)
        require(key in nodes, "missing actual resolved Cargo node")
        stack.extend(dep["pkg"] for dep in nodes[key]["deps"])
    require(reached == active_ids, "different actual reachable target SHA packages")
    inactive = {}
    for key, name in names.items():
        if name in active_names:
            continue
        require(resolution_only and name == RESOLUTION_ONLY and key not in reached,
                "unapproved inactive resolution-only package")
        pkg=packages[key]
        node=nodes.get(key)
        # This crate exists to satisfy Cargo package resolution, not
        # an active target dependency. Do not authorize any active
        # feature or edge for it, even if its declaration is retained.
        require(node is None or (not node["dependencies"] and not node["deps"] and not node["features"]),
                "unproved active edge/feature in resolution-only package")
        inactive[name]={"id":key,"version":pkg["version"],"manifest_path":pkg["manifest_path"],
                        "source":pkg.get("source"),"declared_features":pkg["features"],
                        "resolve_node_present":node is not None,
                        "active_target_reachable":False, "active_target_features":[]}
    records = {}
    for key, node in nodes.items():
        if key not in reached:
            continue
        name, pkg = names[key], packages[key]
        expected = {"sha2"} if key == root_id else set(LOCK_ROWS[name][2]) - {"libc"}
        actual = {names.get(dep["pkg"]) for dep in node["deps"]}
        require(actual == expected and len(actual) == len(node["deps"])
                and set(node["dependencies"]) == {dep["pkg"] for dep in node["deps"]},
                "different exact selected Cargo dependency edge")
        features = node["features"]
        require(len(set(features)) == len(features)
                and all(f in pkg["features"] for f in features),
                "different actual selected Cargo feature node")
        edges = []
        for dep in node["deps"]:
            kinds = dep["dep_kinds"]
            require(kinds and all(k.get("kind") in (None, "build")
                                  for k in kinds),
                    "unapproved selected test/dependency edge")
            edges.append({"name": dep["name"], "package": names[dep["pkg"]],
                          "actual_kinds": kinds})
        targets = [{"name": t["name"], "kind": t["kind"], "crate_types": t["crate_types"],
                    "src_path": t["src_path"]} for t in pkg["targets"]]
        # Actual source target/proc-macro/build-script declarations are
        # evidence for later review, not authorization to execute here.
        owner = probe if key == root_id else vendor / f"{name}-{pkg['version']}"
        for target in targets:
            path = Path(target["src_path"])
            require(path.is_absolute() and Path(os.path.normpath(path)) == path
                    and owner in path.parents, "different actual Cargo source target path")
            if any(kind in ("lib","rlib","dylib","cdylib","staticlib","proc-macro","custom-build")
                   for kind in target["kind"]) or key == root_id or os.path.lexists(path):
                canonical(path)
            # Preserve lexical inactive example/test/bench declarations
            # without pretending this normal command builds them.
            target["physical_source_present"] = os.path.lexists(path)
        records[name] = {"id": key, "version": pkg["version"],
                         "enabled_features": sorted(features), "declared_features": pkg["features"],
                         "dependencies": edges, "targets": targets}
    require(not records["go2rust-output"]["enabled_features"]
            and ("default" not in records["sha2"]["declared_features"]
                 or "default" in records["sha2"]["enabled_features"]),
            "different actual direct default feature profile")
    return (records,inactive) if resolution_only else records


def retained_sha_sources(existing):
    # The actual first nine SOURCE success was archived before Cargo's
    # distinct target metadata STOP. Rebind that exact receipt and all
    # raw archive bytes; the second invocation cannot acquire them.
    receipt_path=canonical(existing.parent / "SHA256-LOCKED-SOURCES.json")
    require(receipt_path.stat().st_size==RETAINED_SOURCE_BYTES,
            "different actual retained SHA source receipt size")
    raw=checked_bytes(receipt_path,RETAINED_SOURCE_BYTES,RETAINED_SOURCE_SHA256)
    prior=unique_object(raw)
    require(prior.get("schema")=="treedb-meta-sha256-source/result-v1"
            and prior.get("target")==TARGET and prior.get("manifest_sha256")==CARGO_SHA256
            and prior.get("lock_sha256")==LOCK_SHA256
            and prior.get("application_execution") is False and prior.get("compilation") is False
            and prior.get("locked_inactive_archive_not_requested")==RESOLUTION_ONLY
            and prior.get("target_features_resolved") is False
            and len(prior["vendor"])==164 and len(prior["archives"])==len(ACTIVE)==9,
            "different actual retained nine SHA source receipt")
    rows={x["name"]:x for x in prior["packages"]}
    require(len(prior["packages"])==len(rows)==len(ACTIVE) and set(rows)==set(ACTIVE),
            "different actual retained SHA package roster")
    for name in ACTIVE:
        version,checksum,_=LOCK_ROWS[name]
        row=rows[name];filename=f"{name}-{version}.crate"
        size,count,expanded=RETAINED_ARCHIVES[filename]
        require(row["version"]==version and row["checksum"]==checksum
                and row["archive"]["bytes"]==size and row["archive"]["sha256"]==checksum
                and len(row["members"])==count and sum(x["bytes"] for x in row["members"].values())==expanded
                and prior["archives"][filename]=={"bytes":size,"sha256":checksum,"execute_mode":0},
                "different actual retained SHA archive/member pins")
    require(directory_census(existing)==prior["archives"],
            "different exact retained nine SHA archive directory")
    return raw,prior,rows


def prepare_sha256_sources(repository, rust_bin, output, existing_archives=None):
    return _prepare_sha256_sources(repository,rust_bin,output,existing_archives,False)


def prepare_sha256_metadata_extension(repository, rust_bin, output, retained_archives):
    return _prepare_sha256_sources(repository,rust_bin,output,retained_archives,True)


def _prepare_sha256_sources(repository, rust_bin, output, existing_archives, resolution_only):
    repository = canonical(repository, directory=True)
    rust_bin = canonical(rust_bin, directory=True)
    existing = canonical(existing_archives, directory=True) if existing_archives is not None else None
    require(not resolution_only or existing is not None,"missing required retained nine source archive directory")
    prior_raw,prior,prior_rows=(retained_sha_sources(existing) if resolution_only else (None,None,None))
    cohort=ACTIVE+((RESOLUTION_ONLY,) if resolution_only else ())
    scope="treedb-meta-sha256-resolution" if resolution_only else "treedb-meta-sha256"
    out = Path(output)
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not os.path.lexists(out), "nonexclusive SHA source custody output")
    inputs=(repository,rust_bin)+((existing,) if existing is not None else ())
    if resolution_only:inputs+=(existing.parent,)
    for inp in inputs:
        require(out != inp and out not in inp.parents and inp not in out.parents,
                "SHA source custody output intersects immutable input")
    out.mkdir(mode=0o700)
    phase = "prerequisites"
    try:
        require(sys.platform == "linux" and os.uname().machine == "x86_64",
                "different exact SHA metadata host")
        manifest, lock = legacy_pair(repository)
        require(len(ACTIVE) == 9 and "libc" not in ACTIVE,
                "different reviewed target archive roster")
        cargo = canonical(rust_bin / "cargo")
        rustc = canonical(rust_bin / "rustc")
        for leaf in ("archives", "vendor", "cargo-home", "home", "tmp", "probe", "logs"):
            (out / leaf).mkdir(mode=0o700)
        archives, vendor, home, probe, logs = (out / n for n in
                                              ("archives", "vendor", "cargo-home", "probe", "logs"))
        env = {"PATH": str(rust_bin) + ":/usr/bin:/bin", "HOME": str(out / "home"),
               "TMPDIR": str(out / "tmp"), "LC_ALL": "C", "TZ": "UTC",
               "CARGO_HOME": str(home), "CARGO_NET_OFFLINE": "true",
               "CARGO_NET_RETRY": "0", "CARGO_TARGET_DIR": str(out / "metadata-target"),
               "RUSTC": str(rustc)}
        request={"schema": scope+"-source/request-v1",
                 "target":TARGET,"rust_version":RUST_VERSION,
                 "cargo_sha256":CARGO_SHA256,"lock_sha256":LOCK_SHA256,
                 "target_source_archives":list(ACTIVE),
                 "official_source_wall_seconds":SOURCE_WALL_SECONDS,
                 "existing_archive_directory":str(existing) if existing is not None else None,
                 "environment":env,"application_execution":False,"compilation":False}
        if resolution_only:
            request.update(retained_source_sha256=RETAINED_SOURCE_SHA256,
                retained_stop_proof_sha256=RETAINED_STOP_PROOF_SHA256,
                resolution_only_archive_requested=RESOLUTION_ONLY)
            emit(out / "prior-SHA256-LOCKED-SOURCES.json",prior_raw)
        else:
            request["locked_inactive_archive_not_requested"]=RESOLUTION_ONLY
        emit_json(out / "request.json",request)
        cv = subprocess_metadata([str(cargo), "--version", "--verbose"], out, env, logs, "cargo-version")
        rv = subprocess_metadata([str(rustc), "--version", "--verbose"], out, env, logs, "rustc-version")
        require(cv.startswith(("cargo " + RUST_VERSION + " ").encode())
                and rv.startswith(("rustc " + RUST_VERSION + " ").encode())
                and ("host: " + TARGET + "\n").encode() in rv,
                "different pinned actual Rust toolchain target")
        tool = {"cargo": record(cargo, checked_bytes(cargo, 128 * 1024 * 1024)),
                "rustc": record(rustc, checked_bytes(rustc, 128 * 1024 * 1024)),
                "cargo_version_sha256": digest(cv), "rustc_version_sha256": digest(rv)}
        phase = "exact_retained_nine_plus_resolution_archive" if resolution_only else "exact_nine_source_archives"
        result, expected_vendor, expected_archives = [], {}, {}
        with source_deadline():
            for name in cohort:
                if resolution_only and name==RESOLUTION_ONLY:
                    # All nine original source members, executable
                    # bits, manifest/license declarations and vendor
                    # checksums must already reproduce the exact old
                    # success before the sole new official request.
                    require(expected_vendor==prior["vendor"] and expected_archives==prior["archives"]
                            and len(result)==len(ACTIVE),
                            "different actual retained nine SHA source projection")
                version, checksum, _ = LOCK_ROWS[name]
                filename = f"{name}-{version}.crate"
                raw, provenance = archive_bytes(name, existing, resolution_only)
                require(digest(raw) == checksum, "different source archive lock checksum")
                emit(archives / filename, raw)
                expected_archives[filename] = {"bytes": len(raw), "sha256": checksum, "execute_mode": 0}
                members, modes, directory_names = archive_members(raw, name, version)
                properties = package_inputs(members, name, version)
                root = vendor / f"{name}-{version}"
                root.mkdir()
                rec = {}
                for rel in sorted(directory_names):
                    (root / relative(rel)).mkdir(parents=True, exist_ok=True)
                for rel, value in sorted(members.items()):
                    member = root / relative(rel)
                    emit(member, value)
                    # Preserve executable bits of the actual archive member.
                    # Never install privilege bits or writable source for Cargo.
                    member.chmod(0o644 | (modes[rel] & 0o111))
                    rec[rel] = {"bytes": len(value), "sha256": digest(value),
                                "execute_mode": modes[rel] & 0o111, "archive_mode": modes[rel]}
                # Cargo directory-source checksum file derived only from
                # actual immutable archive bytes, not a new lock/index.
                checksum_bytes = (json.dumps({"files": {k: v["sha256"] for k, v in rec.items()},
                                              "package": checksum}, sort_keys=True) + "\n").encode()
                emit(root / ".cargo-checksum.json", checksum_bytes)
                for rel, value in rec.items():
                    expected_vendor[f"{root.name}/{rel}"] = {
                        key: value[key] for key in ("bytes", "sha256", "execute_mode")}
                expected_vendor[f"{root.name}/.cargo-checksum.json"] = {
                    "bytes": len(checksum_bytes), "sha256": digest(checksum_bytes), "execute_mode": 0}
                package_row={"name":name,"version":version,"checksum":checksum,
                             "archive":record(archives / filename,raw),"provenance":provenance,
                             "members":rec,"explicit_archive_directories":sorted(directory_names),
                             "directory_source_checksum_sha256":digest(checksum_bytes),
                             "source_inputs":properties}
                if resolution_only:
                    if name in ACTIVE:
                        old=prior_rows[name]
                        for key in ("name","version","checksum","members","explicit_archive_directories",
                                    "directory_source_checksum_sha256","source_inputs"):
                            require(package_row[key]==old[key],
                                    "different actual retained original SHA source member/license receipt")
                    package_row["role"]="resolution_only" if name==RESOLUTION_ONLY else "target_source"
                result.append(package_row)
        require(directory_census(archives) == expected_archives
                and directory_census(vendor) == expected_vendor,
                "different complete SHA source/archive projection")
        freeze_directory(archives)
        freeze_directory(vendor)
        emit(probe / "Cargo.toml", manifest)
        emit(probe / "Cargo.lock", lock)
        # Sole parser target anchor for Cargo metadata. Never built,
        # translated or used as an application/generated reader.
        emit(probe / "src/main.rs", b"// Metadata-only target anchor; never compiled.\n")
        freeze_directory(probe)
        config = ('[source.crates-io]\nreplace-with = "exact-sha256-vendor"\n\n'
                  '[source.exact-sha256-vendor]\ndirectory = ' + json.dumps(str(vendor)) +
                  '\n\n[net]\noffline = true\n\n[build]\ntarget = ' + json.dumps(TARGET) + '\n').encode()
        emit(home / "config.toml", config)
        if resolution_only:
            require(retained_sha_sources(existing)[0]==prior_raw,
                    "different retained original SHA source receipt/archive after acquisition")
        source = {"schema": scope+"-source/result-v1",
                  "target": TARGET, "toolchain": tool,
                  "manifest_sha256": digest(manifest), "lock_sha256": digest(lock),
                  "packages": result, "archives": expected_archives, "vendor": expected_vendor,
                  "directory_source_config_sha256": digest(config),
                  "application_execution": False, "compilation": False,
                  "target_features_resolved": False}
        if resolution_only:
            source.update(retained_source_sha256=RETAINED_SOURCE_SHA256,
                retained_stop_proof_sha256=RETAINED_STOP_PROOF_SHA256,
                resolution_only_archive_requested=RESOLUTION_ONLY, target_runtime_grant=False)
        else:source["locked_inactive_archive_not_requested"]=RESOLUTION_ONLY
        emit_json(out / "SHA256-LOCKED-SOURCES.json", source)
        phase = "offline_target_metadata"
        argv = [str(cargo), "metadata", "--offline", "--locked", "--format-version", "1",
                "--filter-platform", TARGET, "--manifest-path", str(probe / "Cargo.toml")]
        emit_json(out / "metadata-request.json", {"argv": argv, "cwd": str(probe), "environment": env})
        raw = subprocess_metadata(argv, probe, env, logs, "cargo-metadata")
        resolved = resolve_features(raw, probe, vendor, resolution_only)
        if resolution_only:features,inactive_metadata=resolved
        else:features,inactive_metadata=resolved,None
        require(directory_census(archives) == expected_archives
                and directory_census(vendor) == expected_vendor
                and checked_bytes(probe / "Cargo.toml", MAX_METADATA, CARGO_SHA256) == manifest
                and checked_bytes(probe / "Cargo.lock", MAX_METADATA, LOCK_SHA256) == lock
                and checked_bytes(home / "config.toml", MAX_METADATA) == config
                and legacy_pair(repository) == (manifest, lock)
                and checked_bytes(cargo, 128 * 1024 * 1024, tool["cargo"]["sha256"])
                and checked_bytes(rustc, 128 * 1024 * 1024, tool["rustc"]["sha256"]),
                "different actual immutable SHA dependency source during metadata")
        for row in result:
            origin = row["provenance"]
            if origin["kind"] == "existing_exact_archive":
                require(record(Path(origin["path"]), checked_bytes(
                    origin["path"], MAX_ARCHIVE - 1, row["checksum"])) ==
                    {key: origin[key] for key in ("path", "bytes", "sha256")},
                    "changed existing exact SHA source archive")
        target_dir = out / "metadata-target"
        require(not target_dir.exists() or (target_dir.is_dir() and not any(target_dir.iterdir())),
                "unexpected compiler output from source-only metadata")
        if resolution_only:
            require(retained_sha_sources(existing)[0]==prior_raw,
                    "different retained original SHA source receipt/archive after metadata")
        receipt = {"schema": scope+"-target/result-v1",
                   "source_receipt": record(out / "SHA256-LOCKED-SOURCES.json",
                                            checked_bytes(out / "SHA256-LOCKED-SOURCES.json", 32 * 1024 * 1024)),
                   "metadata_sha256": digest(raw), "target": TARGET, "features": features,
                   "application_execution": False, "compilation": False,
                   "dependency_source_and_features_verified": True,
                   "actual_meta_translation_or_runtime_grant": False}
        if resolution_only:
            receipt.update(resolution_only_archive=RESOLUTION_ONLY,
                resolution_only_metadata=inactive_metadata, resolution_only_active_target=False,
                retained_source_sha256=RETAINED_SOURCE_SHA256,
                target_runtime_grant=False)
        emit_json(out / "SHA256-LOCKED-TARGET.json", receipt)
        return receipt
    except (OSError, ValueError, KeyError, TypeError, RuntimeError,
            subprocess.TimeoutExpired, tarfile.TarError) as exc:
        stop = {"schema": scope+"-source/stop-v1", "phase": phase,
                "reason": str(exc), "additional_acquisition_authorized": False,
                "application_execution": False, "compilation": False}
        emit_json(out / "STOP.json", stop)
        raise


if __name__ == "__main__":
    a = argparse.ArgumentParser(description=__doc__)
    a.add_argument("--repository", type=Path, required=True)
    a.add_argument("--rust-bin", type=Path, required=True)
    a.add_argument("--out", type=Path, required=True)
    group=a.add_mutually_exclusive_group()
    group.add_argument("--existing-archives", type=Path)
    group.add_argument("--retained-archives", type=Path)
    p = a.parse_args()
    if p.retained_archives is None:
        prepare_sha256_sources(p.repository, p.rust_bin, p.out, p.existing_archives)
    else:
        prepare_sha256_metadata_extension(p.repository,p.rust_bin,p.out,p.retained_archives)
