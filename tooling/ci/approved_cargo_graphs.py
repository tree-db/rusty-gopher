#!/usr/bin/env python3
"""Pinned Cargo graph and private offline cache for the tutorial audits.

The only network-acquired graph here is the existing exact SHA256 pair.
The generated project never supplies acquisition arguments. Unknown
dependency graphs stop before Cargo is started.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import subprocess
import tarfile
import tempfile
import tomllib

CARGO_SHA = "45596ebde39f5dab77f1db775bdb3bf1eaa1f8082e93d4eb1f95a6846ca447a0"
LOCK_SHA = "6abccc9c6f2d991e7c6923c1e10133734626f02e5beb427711d53a9c9705d198"
CRATES = {
    "block-buffer": ("0.10.4", "3078c7629b62d3f0439517fa394996acacc5cbc91c5a20d8c658e77abd503a71"),
    "cfg-if": ("1.0.4", "9330f8b2ff13f34540b44e946ef35111825727b38d33286ef986142615121801"),
    "cpufeatures": ("0.2.17", "59ed5838eebb26a2bb2e58f6d5b5316989ae9d08bab10e0e6d103e656d1b0280"),
    "crypto-common": ("0.1.6", "1bfb12502f3fc46cca1bb51ac28df9d618d813cdc3d2f25b9fe775a34af26bb3"),
    "digest": ("0.10.7", "9ed9a281f7bc9b7576e61468ba615a66a5c8cfdff42420a70aa82701a3b1e292"),
    "generic-array": ("0.14.7", "85649ca51fd72272d7821adaf274ad91c288277713d9c18820d8499a7ff69e9a"),
    "libc": ("0.2.172", "d750af042f7ef4f724306de029d18836c26c1765a54a6a3f094cbd23a7267ffa"),
    "sha2": ("0.10.9", "a7507d819769d01a365ab707794a4084392c824f54a7a6a7862f8c3d0892b283"),
    "typenum": ("1.19.0", "562d481066bde0658276a35467c4af00bdc6ee726305698a55b86e61d7ad82bb"),
    "version_check": ("0.9.5", "0b928f33d975fc6ad9f86c8f283853ad26bdd5b10b7f1542aa2fa15e2289105a"),
}
REGISTRY = "registry+https://github.com/rust-lang/crates.io-index"
GRAPH = "rustcrypto-sha256-locked-v1"
# Actual pinned Cargo 1.93.1 vendor diagnostic (run 161915874715)
# observed exactly these two package-root metadata names omitted.
# No nested basename or other upstream filter gains permission here.
VENDOR_FILTER_SOURCE = "083ac5135f967fd9dc906ab057a2315861c7a80d"
VENDOR_ROOT_OMISSIONS = frozenset((".gitignore", ".gitattributes"))
MEASURED_VENDOR_OMISSIONS = {
    "cfg-if-1.0.4":{".gitignore":"f9b1ca6ae27d1c18215265024629a8960c31379f206d9ed20f64e0b2dcf79805"},
    "libc-0.2.172":{".gitignore":"7150ee9391a955b2ef7e0762fc61c0c1aab167620ca36d88d78062d93b8334ba"},
    "typenum-1.19.0":{
        ".gitattributes":"8e894eddd812173b4c4d7254a80d6403e87c51187b45c76da0996d4451134df4",
        ".gitignore":"65e81e6e23e687ca48278db919585d232c7d7f3c453d240c5c2bc655e86593a8",
    },
    "version_check-0.9.5":{".gitignore":"f9b1ca6ae27d1c18215265024629a8960c31379f206d9ed20f64e0b2dcf79805"},
}
CACHE_ENV = "RG_GBE_APPROVED_CARGO_CACHE"
MODULE_ENV = "RG_GBE_APPROVED_CARGO_MODULE"
MAX_CARGO_INPUT_BYTES = 64*1024*1024


class CargoGraphError(ValueError):
    pass


def require(ok, detail):
    if not ok:
        raise CargoGraphError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def resolved_path(path):
    # Python 3.11/3.12 Path.resolve may raise RuntimeError on a
    # symlink cycle. Normalize only this path-resolution boundary;
    # the row handler already reports CargoGraphError/ValueError.
    try:
        return path.resolve(strict=True)
    except RuntimeError as exc:
        raise CargoGraphError("noncanonical Cargo path resolution") from exc


def exact_bytes(path):
    path = Path(path)
    require(path.is_absolute() and resolved_path(path) == path and
            stat.S_ISREG(path.lstat().st_mode) and path.stat().st_size <= MAX_CARGO_INPUT_BYTES,
            f"noncanonical or overlarge regular Cargo input: {path}")
    with path.open("rb") as stream:
        raw = stream.read(MAX_CARGO_INPUT_BYTES+1)
    require(len(raw)<=MAX_CARGO_INPUT_BYTES, f"overlarge regular Cargo input: {path}")
    return raw


def parse_metadata(raw):
    if raw is None:
        return {}
    try:
        return tomllib.loads(raw.decode("utf-8"))
    except RecursionError as exc:
        raise CargoGraphError("overdeep generated Cargo TOML metadata") from exc


def actual_directory(path):
    path = Path(path)
    require(path.is_absolute() and resolved_path(path) == path and
            stat.S_ISDIR(path.lstat().st_mode), f"noncanonical Cargo directory: {path}")
    return path


def unique_json(raw):
    # Checksum metadata has only a shallow object and a file-map
    # object. Reject obviously overdeep untrusted JSON before decoding;
    # quoted/escaped brackets are data, not container nesting.
    depth=0
    quoted=escaped=False
    for ch in raw:
        if quoted:
            if escaped:
                escaped=False
            elif ch==92:
                escaped=True
            elif ch==34:
                quoted=False
        elif ch==34:
            quoted=True
        elif ch in (91,123):
            depth+=1
            require(depth<=32, "overdeep Cargo checksum metadata")
        elif ch in (93,125):
            depth-=1
    def pairs(items):
        result = {}
        for key, value in items:
            require(key not in result, "duplicate Cargo checksum member")
            result[key] = value
        return result
    try:
        return json.loads(raw, object_pairs_hook=pairs)
    except RecursionError as exc:
        raise CargoGraphError("overdeep Cargo checksum metadata") from exc


def validate_pair(manifest, lock):
    require(sha(manifest) == CARGO_SHA and sha(lock) == LOCK_SHA,
            "unapproved Cargo manifest or lock bytes")
    rows = tomllib.loads(lock.decode())["package"]
    packages = {row["name"]: row for row in rows}
    require(len(rows) == len(packages) == len(CRATES)+1 and
            set(packages) == {*CRATES, "go2rust-output"}, "different locked Cargo package roster")
    for name, (version, checksum) in CRATES.items():
        row = packages[name]
        require((row["version"], row["checksum"], row["source"]) ==
                (version, checksum, REGISTRY), f"different locked package: {name}")
    root = packages["go2rust-output"]
    require(root["version"] == "0.0.0" and root["dependencies"] == ["sha2"] and
            "source" not in root and "checksum" not in root, "different Cargo root package")
    return GRAPH


def approved_pair(repo):
    # Reuse the exact compiler-owned literals, independently joined to
    # the established verifier hashes. No translation result can alter
    # this network acquisition request or introduce a dependency.
    repo = actual_directory(Path(repo))
    raw = exact_bytes(repo / "internal/compiler/native_stock_sha256.go")
    result = []
    for name in (b"nativeSHA256Cargo", b"nativeSHA256Lock"):
        matches = re.findall(rb"(?m)^const " + name + rb" = `([^`]*)`$", raw)
        require(len(matches) == 1, f"missing unique compiler-owned Cargo literal: {name!r}")
        result.append(matches[0])
    validate_pair(*result)
    return tuple(result)


def dependency_manifest(doc):
    # Check the complete root/target dependency declaration shape before
    # choosing a raw or approved route. A false/empty scalar is not an
    # empty table. Iterate the selected tables rather than recurse.
    declared=False
    pending=[doc]
    while pending:
        table=pending.pop()
        require(isinstance(table,dict), "malformed Cargo target table")
        for key in ("dependencies", "dev-dependencies", "build-dependencies", "dev_dependencies", "build_dependencies", "workspace", "patch", "replace"):
            if key in table:
                value=table[key]
                require(isinstance(value,dict), f"malformed Cargo {key} table")
                declared=declared or bool(value)
        if "target" in table:
            targets=table["target"]
            require(isinstance(targets,dict), "malformed Cargo target table")
            pending.extend(targets.values())
    return declared


def locked_dependencies(doc):
    rows=doc.get("package",[])
    require(isinstance(rows,list) and all(isinstance(row,dict) for row in rows),
            "malformed Cargo lock package array")
    external=len(rows)>1
    for row in rows:
        for field in ("source","checksum"):
            if field in row:
                require(isinstance(row[field],str) and bool(row[field]),
                        f"malformed Cargo lock package {field}")
                external=True
        dependencies=row.get("dependencies",[])
        require(isinstance(dependencies,list) and all(isinstance(item,str) for item in dependencies),
                "malformed Cargo lock package dependencies")
        external=external or bool(dependencies)
    return external


def project_graph(project):
    project = actual_directory(Path(project))
    manifest_path, lock_path = project / "Cargo.toml", project / "Cargo.lock"
    # The existing raw-rustc route has no dependence on Cargo assets.
    # It stays that route if there is no manifest dependency and no
    # actual locked external package, including an absent Cargo pair.
    manifest = exact_bytes(manifest_path) if os.path.lexists(manifest_path) else None
    lock = exact_bytes(lock_path) if os.path.lexists(lock_path) else None
    doc = parse_metadata(manifest)
    locked = parse_metadata(lock)
    declared=dependency_manifest(doc)
    external=locked_dependencies(locked)
    if not declared and not external:
        return None
    require(manifest is not None and lock is not None, "dependency project is missing a locked Cargo pair")
    return validate_pair(manifest, lock)


def relative_file(name):
    path = PurePosixPath(name)
    require(name and path.as_posix() == name and not path.is_absolute() and
            all(part not in ("", ".", "..") for part in path.parts), f"invalid Cargo relative file: {name}")
    return path


def physical_files(directory):
    directory = actual_directory(directory)
    files = {}
    for base, dirs, names in os.walk(directory, followlinks=False):
        for name in sorted(dirs):
            actual_directory(Path(base) / name)
        for name in sorted(names):
            path = Path(base) / name
            rel = path.relative_to(directory).as_posix()
            relative_file(rel)
            require(len(files) < 50000, "overlarge Cargo file roster")
            files[rel] = sha(exact_bytes(path))
    return files


def archive_files(path, package):
    # Authenticate both the registry archive and its actual shipped
    # regular-file member contents, not a self-reported vendor hash.
    files = {}
    total = 0
    with tarfile.open(path, "r:gz") as tar:
        for member in tar:
            name = relative_file(member.name.rstrip("/") if member.isdir() else member.name)
            require(name.parts and name.parts[0] == package, "wrong locked crate archive root")
            if member.isdir():
                continue
            require(member.isfile() and len(name.parts)>1, "nonregular locked crate archive member")
            key = PurePosixPath(*name.parts[1:]).as_posix()
            require(key not in files and len(files)<50000 and 0 <= member.size <= 64*1024*1024,
                    "invalid locked crate archive member")
            total += member.size
            require(total <= 256*1024*1024, "overlarge locked crate archive")
            stream = tar.extractfile(member)
            require(stream is not None, "missing locked crate archive member")
            with stream:
                raw = stream.read(member.size+1)
            require(len(raw) == member.size, "different locked crate archive member size")
            files[key] = sha(raw)
    return files


def checked_vendor_projection(shipped, physical):
    # Actual Cargo vendor_this compares exact paths relative to the
    # package root. This scope uses only the two observed exclusions,
    # never a basename test or an arbitrary prefix omission.
    omitted = {path: digest for path, digest in shipped.items() if path in VENDOR_ROOT_OMISSIONS}
    expected = {path: digest for path,digest in shipped.items() if path not in VENDOR_ROOT_OMISSIONS}
    require(physical == expected, "vendor retained files differ from pinned archive")
    return omitted


def validate_vendor(vendor, archives, receipt=None):
    vendor, archives = actual_directory(vendor), actual_directory(archives)
    names = {f"{name}-{version}" for name, (version, _) in CRATES.items()}
    require({p.name for p in vendor.iterdir()} == names, "different approved Cargo vendor roster")
    require({p.name for p in archives.iterdir()} == {name+".crate" for name in names},
            "different approved Cargo archive roster")
    omissions = {}
    shipped_count, retained_count = 0, 0
    for name, (version, checksum) in CRATES.items():
        package = name+"-"+version
        directory = actual_directory(vendor / package)
        archive = archives / (package+".crate")
        require(sha(exact_bytes(archive)) == checksum, f"different locked registry archive: {package}")
        row = unique_json(exact_bytes(directory / ".cargo-checksum.json"))
        require(set(row) == {"files", "package"} and row["package"] == checksum,
                f"different vendored package checksum: {package}")
        files = physical_files(directory)
        del files[".cargo-checksum.json"]
        require(files == row["files"], f"different physical vendor files: {package}")
        shipped = archive_files(archive, package)
        try:
            omitted = checked_vendor_projection(shipped, files)
        except CargoGraphError as exc:
            raise CargoGraphError(f"{exc}: {package}") from exc
        if omitted:
            omissions[package] = omitted
        shipped_count += len(shipped)
        retained_count += len(files)
    require(omissions==MEASURED_VENDOR_OMISSIONS and shipped_count==350 and retained_count==345,
            "different measured approved vendor omission roster")
    if receipt is not None:
        receipt.update({"pinned_cargo_vendor_filter_source":VENDOR_FILTER_SOURCE,
                        "archive_files":shipped_count,"vendor_files":retained_count,
                        "omissions":omissions})
    return GRAPH


def validate_cache(cache, receipt=None):
    cache = actual_directory(Path(cache))
    require({p.name for p in cache.iterdir()} == {"vendor", "archives"}, "different approved cache contents")
    return validate_vendor(cache / "vendor", cache / "archives", receipt)


def vendor_config(vendor):
    vendor = actual_directory(vendor)
    # JSON basic-string escaping is TOML-compatible for Unicode scalar
    # values when emitted directly, except raw DEL also needs escaping.
    # A filesystem surrogate is not a valid TOML Unicode scalar.
    try:
        quoted=json.dumps(str(vendor),ensure_ascii=False).replace("\x7f","\\u007f")
        return ('[source.crates-io]\nreplace-with = "private-vendor"\n\n'
                '[source.private-vendor]\ndirectory = ' + quoted + '\n').encode("utf-8")
    except UnicodeEncodeError as exc:
        raise CargoGraphError("Cargo vendor path is not Unicode scalar text") from exc


def copy_archives(cargo_home, archives):
    caches = actual_directory(cargo_home / "registry" / "cache")
    archives.mkdir(mode=0o700)
    acquired = [path for index in caches.iterdir() for path in actual_directory(index).iterdir() if path.name.endswith(".crate")]
    require(len(acquired)==len(CRATES) and {path.name for path in acquired}=={f"{name}-{version}.crate" for name,(version,_) in CRATES.items()},
            "different acquired Cargo registry archive roster")
    for name, (version, checksum) in CRATES.items():
        filename = f"{name}-{version}.crate"
        found = [entry / filename for entry in caches.iterdir()
                 if os.path.lexists(entry / filename)]
        require(len(found) == 1, f"missing or duplicate locked registry archive: {filename}")
        raw = exact_bytes(found[0])
        require(sha(raw) == checksum, f"different acquired registry archive: {filename}")
        (archives / filename).write_bytes(raw)


def reject_ancestor_cargo_config(directory, *, project_manifest=False):
    directory = actual_directory(directory)
    for parent in (directory,*directory.parents):
        # Cargo can discover an enclosing workspace and resolve against
        # its manifest/lock despite a checked package-local pair. This
        # standalone approved graph never grants an enclosing manifest.
        if parent!=directory or not project_manifest:
            require(not os.path.lexists(parent/"Cargo.toml"), "enclosing Cargo manifest is not approved")
        for filename in ("config","config.toml"):
            require(not os.path.lexists(parent/".cargo"/filename), "ambient Cargo configuration is not approved")


def prepare_cache(repo, destination):
    # Acquires only this checked graph; no arbitrary project or
    # registry settings accepted. Existing online toolchain staging
    # precedes this step. All tutorial execution is offline.
    manifest, lock = approved_pair(repo)
    destination = Path(destination)
    require(destination.is_absolute() and not os.path.lexists(destination), "cache must be a fresh absolute directory")
    reject_ancestor_cargo_config(destination.parent)
    destination.mkdir(mode=0o700)
    env = {key: os.environ[key] for key in ("PATH", "LD_LIBRARY_PATH") if key in os.environ}
    with tempfile.TemporaryDirectory(prefix=".approved-cargo-", dir=destination.parent) as temporary:
        work = Path(temporary)
        project, home, cargo_home = work/"project", work/"home", work/"cargo-home"
        for path in (project, home, cargo_home):
            path.mkdir(mode=0o700)
        (project/"src").mkdir()
        (project/"src/main.rs").write_text("fn main() {}\n")
        (project/"Cargo.toml").write_bytes(manifest)
        (project/"Cargo.lock").write_bytes(lock)
        # The normal toolchain is already pinned by the enclosing job.
        wrapper = shutil.which("rustc")
        require(wrapper is not None, "missing pinned Rust compiler")
        sysroot = Path(subprocess.check_output([wrapper,"--print","sysroot"],text=True,
                  env={**os.environ,"RUSTUP_AUTO_INSTALL":"0"}).strip())
        cargo, rustc = sysroot/"bin/cargo", sysroot/"bin/rustc"
        require(cargo.is_file() and rustc.is_file(), "missing actual pinned Rust tools")
        rust_version = subprocess.check_output([rustc,"-vV"],text=True,env=env).splitlines()
        require("release: 1.93.1" in rust_version and "host: x86_64-unknown-linux-gnu" in rust_version,
                "different pinned Rust host toolchain")
        version = subprocess.check_output([cargo,"--version"],text=True,env=env).split()
        require(len(version)>1 and version[1]=="1.93.1", "different pinned Cargo toolchain")
        acquisition = env | {"HOME":str(home),"CARGO_HOME":str(cargo_home),
            "CARGO_REGISTRIES_CRATES_IO_PROTOCOL":"sparse","CARGO_NET_RETRY":"1","CARGO_HTTP_TIMEOUT":"20",
            "RUSTC":str(rustc)}
        reject_ancestor_cargo_config(project, project_manifest=True)
        subprocess.run([cargo,"vendor","--locked","--versioned-dirs",destination/"vendor"],
                       cwd=project,env=acquisition,check=True,timeout=180)
        require(exact_bytes(project/"Cargo.toml")==manifest and exact_bytes(project/"Cargo.lock")==lock,
                "approved acquisition mutated Cargo pair")
        copy_archives(cargo_home, destination/"archives")
        receipt = {}
        validate_cache(destination, receipt)
        print(json.dumps({"approved_vendor_omissions":receipt},sort_keys=True),flush=True)


def generated_snapshot(project):
    project = actual_directory(project)
    files = physical_files(project)
    # A generated command with the exact manifest must not add Cargo
    # configuration, build scripts, or extra automatic binary targets.
    require("src/main.rs" in files and not os.path.lexists(project/".cargo") and "build.rs" not in files and
            not any(PurePosixPath(p).parts[0] in (".cargo","target","examples","benches","tests") or
                    p.startswith("src/bin/") for p in files), "unexpected approved Cargo project entry")
    return files


def linked_cargo(log, target, profile, project, snapshot, vendor):
    rows = [json.loads(line) for line in log.splitlines()]
    require([r["success"] for r in rows if r["reason"] == "build-finished"] == [True],
            "different actual Cargo completion")
    artifacts = [r for r in rows if r["reason"] == "compiler-artifact"]
    executable = [r for r in artifacts if r.get("executable")]
    require(len(executable)==1, "different actual sole Cargo executable")
    root = executable[0]
    require(root["target"]["kind"]==["bin"] and root["target"]["name"]=="go2rust-output" and
            root["profile"]["test"] is False and root["fresh"] is False and
            root["profile"]["opt_level"]==("3" if profile=="release" else "0") and
            root["target"]["src_path"]==str(project/"src/main.rs") and
            root["manifest_path"]==str(project/"Cargo.toml"), "different actual Cargo root artifact")
    active = set()
    for row in artifacts:
        require(row["fresh"] is False, "stale Cargo artifact in fresh target")
        if row is root:
            continue
        matched = [name for name,(version,_) in CRATES.items()
                   if row["package_id"].endswith(f"#{name}@{version}")]
        require(len(matched)==1, "unapproved linked Cargo package")
        name=matched[0]
        require(row["manifest_path"]==str(vendor/f"{name}-{CRATES[name][0]}"/"Cargo.toml"),
                "different actual vendored Cargo package path")
        active.add(name)
    require(active==set(CRATES)-{"libc"}, "different active Linux Cargo dependency graph")
    binary = target/profile/"go2rust-output"
    require(Path(root["executable"])==binary and resolved_path(binary)==binary and
            stat.S_ISREG(binary.lstat().st_mode), "different actual Cargo executable path")
    dependencies = actual_directory(binary.parent/"deps")
    candidates = [p for p in dependencies.iterdir() if
                  re.fullmatch(r"go2rust_output-[0-9a-f]+",p.name) and p.is_file()
                  and not p.is_symlink() and p.samefile(binary)]
    require(len(candidates)==1, "different actual linked root dep-info binary")
    dep = exact_bytes(candidates[0].with_suffix(".d"))
    def escape(value):
        return str(value).replace("\\","\\\\").replace(" ","\\ ")
    rule=escape(candidates[0])+": "
    found=[line[len(rule):] for line in dep.decode().splitlines() if line.startswith(rule)]
    require(len(found)==1, "missing actual root dep-info rule")
    tokens=re.findall(r"(?:\\[^\r\n]|[^\\\s])+",found[0])
    require(" ".join(tokens)==found[0], "unparseable actual root dep-info")
    actual=[]
    for token in tokens:
        # Rustc paths can contain escaped spaces or relative module
        # aliases with parent components. Resolve every supplied path
        # onto the original generated project, never outside it.
        path=Path(re.sub(r"\\([\\ ])",r"\1",token))
        if not path.is_absolute():
            path=project/path
        resolved=resolved_path(path)
        require(resolved.is_relative_to(project), "unexpected dependency of actual Cargo root")
        actual.append(resolved.relative_to(project).as_posix())
    sources={name for name in snapshot if name.endswith(".rs")}
    require(len(actual)==len(sources) and set(actual)==sources, "different mapped Rust source dep-info closure")
    return binary, {"profile":profile,"dep_info_sha256":sha(dep),"active_packages":sorted(active)}


def cargo_build(project, scratch, cargo, rustc, env, invoke, profile):
    """Use only a caller's explicit verified cache; no registry acquisition."""
    project, scratch = actual_directory(project), actual_directory(scratch)
    require(project_graph(project) == GRAPH, "no approved Cargo dependency graph")
    require(profile in ("debug","release"), "different Cargo profile")
    reject_ancestor_cargo_config(project, project_manifest=True)
    cache = Path(os.environ.get(CACHE_ENV, ""))
    require(cache.is_absolute(), "approved Cargo cache is not explicitly configured")
    cache_receipt = {}
    validate_cache(cache, cache_receipt)
    snapshot = generated_snapshot(project)
    with tempfile.TemporaryDirectory(prefix=".cargo-home-", dir=scratch) as temp:
        home = Path(temp)
        (home/"config.toml").write_bytes(vendor_config(cache/"vendor"))
        target = scratch / ("cargo-target-"+profile)
        require(not os.path.lexists(target), "Cargo target already exists")
        build_env = env | {"CARGO_HOME":str(home),"CARGO_TARGET_DIR":str(target),
                           "CARGO_NET_OFFLINE":"true","CARGO_BUILD_JOBS":"1",
                           "CARGO_INCREMENTAL":"0","RUSTC":str(rustc)}
        args = [cargo,"build","--locked","--offline","--message-format=json","--bin","go2rust-output"]
        if profile == "release":
            args.append("--release")
        rc,o,e,seconds = invoke(args,build_env,project,timeout=120)
        require(generated_snapshot(project)==snapshot, "approved Cargo build mutated generated source")
        after_cache = {}
        validate_cache(cache, after_cache)
        require(cache_receipt==after_cache, "approved Cargo build mutated vendor omission receipt")
        if rc:
            return rc,o,e,seconds,None,None
        binary,receipt=linked_cargo(o,target,profile,project,snapshot,cache/"vendor")
        receipt["vendor_omission_receipt"]=cache_receipt
        return rc,o,e,seconds,binary,receipt


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("cache", type=Path)
    args = parser.parse_args()
    if not __debug__:
        parser.error("do not run optimized Python")
    prepare_cache(args.root, args.cache)
