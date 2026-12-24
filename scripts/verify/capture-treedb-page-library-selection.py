#!/usr/bin/env python3
"""Selection-only inventory of the pinned original TreeDB page library.

No package program is run. go list -export may populate an isolated
compiler cache. An already authenticated original checkout, pinned Go
installation and preseeded module cache are mandatory inputs. The
original checkout must be an authorized disposable source snapshot,
not a production or developer working tree. This is
not a native reader selection, source/effect grant, ELF receipt, or
qualification of any emitted Rust.
"""
import argparse
import base64
import hashlib
import json
import lzma
import os
from pathlib import Path, PurePosixPath
import platform
import stat
import subprocess
import sys
import zipfile
import zlib

COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PAGE = "treedb.dev/engine/page"
MODULE = "treedb.dev"
PINNED_FILES = {
    "go.mod": ("01d10380cb96f256d108836a4a5dce102752068d", 1613),
    "go.sum": ("fe7fef4db2959524b6e3cd89c721a31c540924ea", 10487),
    "engine/page/child_ref.go": ("b67896ef0819271935013d5bd0bf0ca0c1935eeb", 4466),
    "engine/page/durable_meta_v1.go": ("fe9f182c629a283a81e75a254c4943c6be93ae37", 4649),
    "engine/page/freelist.go": ("12261534a504caff795eb36ae9e2e117250ee41d", 1334),
    "engine/page/layout_assert.go": ("0bb1f9842304e698e003d7e0c8d2dca0fdb677b7", 1446),
    "engine/page/meta.go": ("223268e9b3f0fc4a05efdb1152504c077996d31b", 2693),
    "engine/page/page.go": ("fa4c8cffe1867a3d27013114be62233a4c87cce7", 11054),
    "engine/page/value_log.go": ("ab4b274c28c386ede931f045b0a6dafb9d8bd70c", 513),
    "engine/page/value_ptr_flags.go": ("b0ae9af515fd01ba4c42b30161f87af6f26c7f83", 3420),
    "internal/crc/combine.go": ("b3e7e2fd16916ecc33d14949664844430c6b8728", 4232),
    "internal/crc/crc.go": ("4f8d062a4b6744524306d250d1af62c15fe0eae6", 3804),
}
MAX_MODULE_ARCHIVE = 64 * 1024 * 1024
MAX_MODULE_EXPANDED = 256 * 1024 * 1024
PINNED_MODULE = ("github.com/tree-db/go-crc32-asm", "v0.1.0",
                 "h1:E5SDZL6X4kDosvo+zV4kLtnxV6+Uc0j47wbcfWj/1pk=",
                 "h1:EpR2vvQOWOcIJAr5BhzfP6mFNkcoFwf5nE2vAKf/CQY=")
KNOWN_CACHE_MODULES = (PINNED_MODULE, (
    "golang.org/x/sys", "v0.48.0",
    "h1:bbX/i/6MgT9BVLM9RT1thmxL04yeTAhbEz4SyadbXoo=",
    "h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og="))
EXTERNAL_PINS = {
    "crc32.go": (6369, "4b3ff2ac34726c962dfb8d8c3daa6a7fb181ae36dc8b2dbfe824a5808814f90d"),
    "crc32_amd64.go": (4896, "b5aaafe0faff5cb524c12700850224380ef5f02e4a13e6dcc16f8a3cf8586639"),
}
STOCK_PINS = {
    "src/hash/crc32/crc32.go": (7778, "85f9b1484d31d449fda4c70b6df4e8c78455b5384d06fecd5f7a359638de2f76"),
    "src/hash/crc32/crc32_amd64.go": (7101, "548dc603730f2b153b1568bacb155ac57568e8b474d5be371971e4f785ab2865"),
    "src/hash/crc32/crc32_amd64.s": (6895, "a72c2ee64b5035a506864ce6ecba6823ee7260862353970c05a96cadda053861"),
    "src/hash/crc32/crc32_arm64.go": (1210, "e3c97e14322a0dd605f21797bf1aff2cbfac580ed41b109cabab909d35b7f320"),
    "src/hash/crc32/crc32_arm64.s": (1640, "aedb6699f5f65086add1e0b86c8824fcf5f29cfb08c390c19b55441b01bac1b5"),
    "src/hash/crc32/crc32_generic.go": (2559, "ab955ded37b50660ad89f448fa2d6129e73cee97e4755770c0c695d666fb065d"),
    "src/hash/crc32/crc32_loong64.go": (1228, "f6958e680fad377b6e618ca69ab05f8fef1c7327e180146ef85fd49a5e6d8bc7"),
    "src/hash/crc32/crc32_loong64.s": (3016, "1a50f09bb7542fbf165332ef94fb7e3ec44929ad5fbae62021e494122084c2d3"),
    "src/hash/crc32/crc32_otherarch.go": (693, "d1ea13e0d46e3ed8ea97331f2c979f447a377a1dede1c585ff2454f500a5b38e"),
    "src/hash/crc32/crc32_ppc64le.go": (2294, "006fcb2fb762ee58cdb77ca4f39fd2c6cb6223de0f2ecc52949c677b50825ce1"),
    "src/hash/crc32/crc32_ppc64le.s": (13451, "3cf600801a7c60e8cd99689522cdceba91da134bb33cba13ff9a62cfeee8aed4"),
    "src/hash/crc32/crc32_s390x.go": (2137, "855e8cf7703666657defd462c18baf38654fea34d10677483a07196172deb416"),
    "src/hash/crc32/crc32_s390x.s": (7791, "11ee5daff62b2b6bf98c1bd322524952e30a32ba2f773ebbc597c706c52cb875"),
    "src/hash/crc32/crc32_table_ppc64le.s": (116029, "cda9c9ac5355861c300c83eedb26e36b75af9cceaba933ce6a7232831e342199"),
    "src/hash/crc32/gen.go": (217, "b6f5dd452079fe27e1789a41dee81b24b2b933a655fcaa4ca530be8bafb2fe63"),
    "src/hash/crc32/gen_const_ppc64le.go": (4613, "ef40db95946c0ab4d5b72b1cf8eeeac74cc7c66b93829ae7346d3ca5862e3498"),
    "src/sync/oncefunc.go": (2343, "0853c1ad885c593d2810e601c495f00abe197b10d12b679f94badf3efe5fa365"),
    "src/sync/once.go": (2525, "3bc00bab32acd134ddf50c87fdbd1dd70502f224b7684a801a077dfe0a05eb3f"),
    "src/encoding/binary/binary.go": (24909, "fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df"),
    "src/encoding/binary/native_endian_little.go": (504, "b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f"),
    "src/encoding/binary/native_endian_big.go": (466, "cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8"),
    "src/encoding/binary/varint.go": (4966, "8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726"),
    "src/errors/errors.go": (3091, "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"),
    "src/errors/join.go": (1397, "87da7c120f71d17e37f110ae1dc6af6493ec841a22ee825e13a6a8024a014dba"),
    "src/errors/wrap.go": (6124, "098116636610ae87dd80e49c4dbe6a2b6c37918d7e1af35ded005be621d68a40"),
}
FILE_ROLES = {
    "GoFiles": "go", "CompiledGoFiles": "compiled_go",
    "IgnoredGoFiles": "ignored_go", "SFiles": "assembly",
    "HFiles": "header", "CFiles": "c", "CXXFiles": "cxx",
    "MFiles": "objc", "FFiles": "fortran", "SwigFiles": "swig",
    "SwigCXXFiles": "swig_cxx", "SysoFiles": "object",
    "EmbedFiles": "embed", "IgnoredOtherFiles": "ignored_other",
}
FORBIDDEN_FOREIGN = ("CgoFiles", "CFiles", "CXXFiles", "MFiles",
                     "FFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles")


def require(ok, message):
    if not ok:
        raise ValueError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def gitblob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode("ascii") + b"\0" + raw).hexdigest()


def canonical(path, kind):
    p = Path(path)
    require(p.is_absolute() and p == p.resolve(strict=True),
            f"noncanonical {kind}: {p}")
    mode = p.lstat().st_mode
    require(stat.S_ISDIR(mode) if kind == "directory" else stat.S_ISREG(mode),
            f"nonregular {kind}: {p}")
    return p


def inside(root, path):
    require(path == root or root in path.parents,
            f"physical path outside selected root: {path}")
    return path


def relative_name(name):
    p = PurePosixPath(name)
    require(name and not p.is_absolute() and p.as_posix() == name
            and p.parts and all(part not in (".", "..", "") for part in p.parts)
            and "\\" not in name and "\n" not in name and "\r" not in name,
            f"noncanonical relative member {name!r}")
    return p


def read_file(path):
    return canonical(path, "file").read_bytes()


def physical(path):
    raw = read_file(path)
    return {"path": str(path), "bytes": len(raw), "sha256": sha(raw)}


def emit(path, raw):
    with path.open("xb") as f:
        f.write(raw)
    require(path.read_bytes() == raw, f"written receipt changed: {path}")


def emit_json(path, doc):
    emit(path, (json.dumps(doc, sort_keys=True, indent=2, ensure_ascii=True) + "\n").encode())


def run(evidence, tag, args, cwd, env):
    # Retain measured process outcome before making a success assertion.
    try:
        result = subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                                stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                timeout=900, check=False)
    except subprocess.TimeoutExpired as e:
        emit(evidence / (tag + ".stdout"), e.stdout or b"")
        emit(evidence / (tag + ".stderr"), e.stderr or b"")
        emit_json(evidence / (tag + ".status.json"), {"timed_out": True})
        raise
    emit(evidence / (tag + ".stdout"), result.stdout)
    emit(evidence / (tag + ".stderr"), result.stderr)
    emit_json(evidence / (tag + ".status.json"), {"exit": result.returncode})
    require(result.returncode == 0 and not result.stderr,
            f"selection subprocess {tag} did not finish silently and successfully")
    return result.stdout


def git_rows(raw):
    result = {}
    for record in raw.split(b"\0"):
        if not record:
            continue
        head, name = record.split(b"\t", 1)
        mode, kind, oid = head.decode("ascii").split()
        name = name.decode("utf-8")
        relative_name(name)
        require(name not in result, f"duplicate original tree path {name}")
        result[name] = (mode, kind, oid)
    return result


def check_original(root, git_paths):
    result = []
    for name, (oid, size) in PINNED_FILES.items():
        path = inside(root, canonical(root / name, "file"))
        raw = path.read_bytes()
        require(git_paths.get(name) == ("100644", "blob", oid)
                and gitblob(raw) == oid and len(raw) == size,
                f"different original selected source {name}")
        result.append({"path": name, "git": oid, "bytes": size, "sha256": sha(raw)})
    require(result[0]["sha256"] == "679b967af91fa4bd4ddcbe4da953fb069c840d9d1abc07e39c4bdfaa13154bdd"
            and result[1]["sha256"] == "ca4e8b410ea126783110158097733d1343d66c62de721501074d60849cdf1a35",
            "different original module inputs")
    return result


def decode_rows(raw):
    content = raw.decode("utf-8")
    decoder = json.JSONDecoder()
    rows = []
    i = 0
    while i < len(content):
        while i < len(content) and content[i].isspace():
            i += 1
        if i == len(content):
            break
        row, i = decoder.raw_decode(content, i)
        require(isinstance(row, dict), "nonobject selected Go row")
        rows.append(row)
    require(rows, "empty original package selection")
    return rows


def escape_module(x):
    require("!" not in x and not x.startswith("/") and ".." not in x.split("/"),
            f"unsupported noncanonical module/cache identity {x}")
    return "".join("!" + c.lower() if "A" <= c <= "Z" else c for c in x)


def archive_member_bytes(archive, member):
    require(not member.flag_bits & 1, "encrypted module archive member")
    try:
        return archive.read(member)
    except (zipfile.BadZipFile, zipfile.LargeZipFile, NotImplementedError,
            EOFError, OSError, zlib.error, lzma.LZMAError) as exc:
        raise ValueError(f"actual module archive member read failed: {type(exc).__name__}") from None
    except RuntimeError as exc:
        # zipfile may raise plain RuntimeError for unavailable compression
        # support. Never intercept a caller's distinct wall-deadline
        # RuntimeError subclass or another propagated application error.
        if type(exc) is not RuntimeError:
            raise
        raise ValueError("actual module archive member read failed: RuntimeError") from None


def object_json(raw, label):
    value = json.loads(raw)
    require(isinstance(value, dict), f"{label} is not a JSON object")
    return value


def hash1(entries):
    raw = b"".join(entries[name].encode("ascii") + b"  " + name.encode() + b"\n"
                   for name in sorted(entries))
    return "h1:" + base64.b64encode(hashlib.sha256(raw).digest()).decode("ascii")


def module_sums(root):
    rows = {}
    for line in read_file(root / "go.sum").decode("ascii").splitlines():
        path, version, digest = line.split()
        require((path, version) not in rows, "duplicate original go.sum")
        rows[path, version] = digest
    return rows


def check_cached_module(meta, modcache, sums):
    path, version = meta["Path"], meta["Version"]
    module_sum, mod_sum = meta["Sum"], meta["GoModSum"]
    require(meta.get("Replace") is None and sums.get((path, version)) == module_sum
            and sums.get((path, version + "/go.mod")) == mod_sum,
            f"module {path}@{version} differs from original go.sum")
    escaped_path, escaped_version = escape_module(path), escape_module(version)
    prefix = modcache / "cache" / "download" / escaped_path / "@v" / escaped_version
    zip_path = inside(modcache, canonical(str(prefix) + ".zip", "file"))
    mod_path = inside(modcache, canonical(str(prefix) + ".mod", "file"))
    info_path = inside(modcache, canonical(str(prefix) + ".info", "file"))
    hash_path = inside(modcache, canonical(str(prefix) + ".ziphash", "file"))
    root = inside(modcache, canonical(meta["Dir"], "directory"))
    require(root == modcache / (escaped_path + "@" + escaped_version),
            "different actual selected extracted module identity")
    mod_body = mod_path.read_bytes()
    info = object_json(info_path.read_bytes(), "actual selected module cache info")
    require(hash1({"go.mod": sha(mod_body)}) == mod_sum
            and hash_path.read_bytes().decode("ascii").strip() == module_sum
            and info.get("Version") == version,
            "selected module cache checksums or version mismatch")
    entries = {}
    extracted = {}
    archive_prefix = path + "@" + version + "/"
    require(zip_path.stat().st_size <= MAX_MODULE_ARCHIVE, "selected module archive exceeds fixed byte bound")
    with zipfile.ZipFile(zip_path) as archive:
        all_names = set()
        total = 0
        for member in archive.infolist():
            name = member.filename
            require(name.startswith(archive_prefix) and name not in all_names,
                    f"different or duplicate cached archive member {name!r}")
            all_names.add(name)
            rel = name[len(archive_prefix):]
            if member.is_dir():
                if rel:
                    relative_name(rel.rstrip("/"))
                # Go dirhash.HashZip includes every central directory
                # entry name (even an explicit empty directory). The
                # extracted regular-file census excludes directories.
                require(member.file_size == 0, f"nonempty declared module archive directory {name}")
                raw = archive_member_bytes(archive, member)
                require(not raw, f"nonempty module archive directory {name}")
                entries[name] = sha(raw)
                continue
            relative_name(rel)
            mode = member.external_attr >> 16
            require(stat.S_IFMT(mode) in (0, stat.S_IFREG),
                    f"nonregular module ZIP member {name}")
            total += member.file_size
            require(total <= MAX_MODULE_EXPANDED, "selected module archive exceeds fixed expanded byte bound")
            raw = archive_member_bytes(archive, member)
            member_path = inside(root, canonical(root / rel, "file"))
            require(member_path.read_bytes() == raw, f"changed extracted module member {name}")
            entries[name] = sha(raw)
            extracted[rel] = {"bytes": len(raw), "sha256": entries[name]}
    actual = set()
    for folder, dirs, files in os.walk(root, followlinks=False):
        folder = canonical(folder, "directory")
        for d in dirs:
            inside(root, canonical(folder / d, "directory"))
        for f in files:
            p = inside(root, canonical(folder / f, "file"))
            actual.add(p.relative_to(root).as_posix())
    require(actual == set(extracted) and hash1(entries) == module_sum,
            f"actual archive/extracted census or module h1 differs: {path}@{version}")
    require(extracted.get("go.mod", {}).get("sha256") == sha(mod_body),
            "selected extracted module go.mod differs from actual cached mod")
    return {"path": path, "version": version, "sum": module_sum, "go_mod_sum": mod_sum,
            "root": str(root), "archive": physical(zip_path), "mod": physical(mod_path),
            "info": physical(info_path), "ziphash": physical(hash_path),
            "extracted": extracted}


def check_known_sources(goroot, modcache, sums):
    stock = []
    for name, (size, digest) in STOCK_PINS.items():
        path = inside(goroot, canonical(goroot / name, "file"))
        rec = physical(path)
        require(rec["bytes"] == size and rec["sha256"] == digest,
                f"different known pinned stock source {name}")
        stock.append(rec)
    modules = []
    for path, version, digest, mod_digest in KNOWN_CACHE_MODULES:
        extracted_root = modcache / (escape_module(path) + "@" + escape_module(version))
        metadata = {"Path": path, "Version": version, "Dir": str(extracted_root),
                    "Sum": digest, "GoModSum": mod_digest}
        rec = check_cached_module(metadata, modcache, sums)
        if path == PINNED_MODULE[0]:
            for name, (size, checksum) in EXTERNAL_PINS.items():
                require(rec["extracted"].get(name) == {"bytes": size, "sha256": checksum},
                        f"different known pinned external CRC source {name}")
        modules.append(rec)
    return {"stock_sources": stock, "known_cache_modules": modules}


def package_inventory(rows, root, goroot, modcache, gocache, git_paths, sums):
    by_path = {}
    for row in rows:
        key = row.get("ImportPath")
        require(key and key not in by_path and row.get("Name")
                and not row.get("Error") and not row.get("DepsErrors")
                and not row.get("Incomplete") and not row.get("ForTest")
                and not row.get("CgoFiles"), f"incomplete or different selected row {key}")
        require(not any(row.get(k) for k in FORBIDDEN_FOREIGN),
                f"unsupported nonpure-Go selected compile source {key}")
        by_path[key] = row
    roots = [row for row in rows if not row.get("DepOnly")]
    require(len(roots) == 1 and roots[0]["ImportPath"] == PAGE
            and roots[0]["Name"] == "page" and roots[0]["Dir"] == str(root / "engine/page"),
            "selection is not exactly the original page library")
    packages, modules = [], {}
    for row in rows:
        key = row["ImportPath"]
        names = row.get("Imports", [])
        route = row.get("ImportMap", {})
        require(isinstance(names, list) and all(isinstance(name, str) for name in names)
                and isinstance(route, dict)
                and all(isinstance(k, str) and isinstance(v, str) for k, v in route.items()),
                f"different actual typed selected import metadata {key}")
        imports = [route.get(name, name) for name in names]
        require(len(set(imports)) == len(imports) and key not in imports
                and all(name in by_path for name in imports)
                and all(name in by_path for name in route.values()),
                f"incomplete selected direct import routing {key}")
        directory = canonical(row["Dir"], "directory")
        local = False
        if row.get("Standard"):
            require(row.get("Goroot") and not row.get("Module"), f"unexpected std module {key}")
            inside(goroot / "src", directory)
        else:
            meta = row.get("Module")
            require(isinstance(meta, dict) and meta and not row.get("Goroot") and not meta.get("Replace"),
                    f"no original canonical module identity {key}")
            if meta.get("Main"):
                require(meta["Path"] == MODULE and meta["Dir"] == str(root),
                        f"different selected original module {key}")
                inside(root, directory)
                local = True
            else:
                identity = (meta["Path"], meta.get("Version"))
                require(identity in {(p, v) for p, v, _, _ in KNOWN_CACHE_MODULES},
                        f"additional actual selected module needs separate source authorization: {identity}")
                if identity not in modules:
                    modules[identity] = check_cached_module(meta, modcache, sums)
                else:
                    cached = modules[identity]
                    require(meta["Dir"] == cached["root"] and meta["Sum"] == cached["sum"]
                            and meta["GoModSum"] == cached["go_mod_sum"],
                            "different repeated actual selected module metadata")
                inside(Path(modules[identity]["root"]), directory)
        files = []
        for field, role in FILE_ROLES.items():
            seen = set()
            names = row.get(field, [])
            require(isinstance(names, list) and all(isinstance(name, str) for name in names),
                    f"different actual typed selected file metadata {key}/{field}")
            for name in names:
                path = Path(name)
                if not path.is_absolute():
                    relative_name(name)
                    path = directory / path
                path = inside(directory, canonical(path, "file"))
                require(path not in seen, f"duplicate actual {role} physical file {path}")
                seen.add(path)
                rec = physical(path)
                rec["role"] = role
                rec["relative"] = path.relative_to(directory).as_posix()
                if local:
                    git_name = path.relative_to(root).as_posix()
                    tree_row = git_paths.get(git_name)
                    require(tree_row and tree_row[0] in ("100644", "100755")
                            and tree_row[1] == "blob" and gitblob(path.read_bytes()) == tree_row[2],
                            f"selected local file not exact original tracked blob: {git_name}")
                    rec["git"] = tree_row[2]
                files.append(rec)
        require(row.get("GoFiles"), f"missing actual selected Go source {key}")
        export = None
        if row.get("Export"):
            require(row.get("CompiledGoFiles") and isinstance(row.get("BuildID"), str)
                    and row["BuildID"], f"missing actual compiled source/export build identity {key}")
            export = physical(inside(gocache, canonical(row["Export"], "file")))
        else:
            require(key == "unsafe" and row.get("Standard"),
                    f"missing actual selected export archive {key}")
        packages.append({"path": key, "name": row["Name"], "dir": str(directory),
                         "imports": imports, "import_map": route, "files": files,
                         "go_files": row["GoFiles"], "compiled_go_files": row.get("CompiledGoFiles", []),
                         "build_id": row.get("BuildID", ""), "export": export})
    expected = {
        "treedb.dev/engine/page": {name.rsplit("/", 1)[1] for name in PINNED_FILES if name.startswith("engine/page/")},
        "treedb.dev/internal/crc": {name.rsplit("/", 1)[1] for name in PINNED_FILES if name.startswith("internal/crc/")},
    }
    for package, names in expected.items():
        require(package in by_path and set(by_path[package]["GoFiles"]) == names,
                f"different original selected production source census {package}")
    path, version, digest, mod_digest = PINNED_MODULE
    require((path, version) in modules and modules[path, version]["sum"] == digest
            and modules[path, version]["go_mod_sum"] == mod_digest,
            "missing actual pinned external CRC source/cache")
    known = {(p, v) for p, v, _, _ in KNOWN_CACHE_MODULES}
    require(set(modules).issubset(known), "additional external selected module needs separate source authorization")
    crc_row = by_path.get("hash/crc32", {})
    # Actual fixed Go1.26.3 linux/amd64 selection contains gen.go
    # (217 pinned source bytes; a go:generate directive, not execution).
    crc_selected_go = ["crc32.go", "crc32_amd64.go", "crc32_generic.go", "gen.go"]
    require(crc_row.get("GoFiles") == crc_selected_go
            and crc_row.get("CompiledGoFiles") == crc_selected_go
            and crc_row.get("SFiles") == ["crc32_amd64.s"],
            "different actual pinned stock CRC selected profile")
    return {"packages": packages, "modules": [modules[k] for k in sorted(modules)]}


def retain_actual_content(out, inventory):
    directory = out / "selected-content"
    directory.mkdir(mode=0o700)
    sources = []
    for package in inventory["packages"]:
        sources.extend(package["files"])
        if package["export"] is not None:
            sources.append(package["export"])
    for module in inventory["modules"]:
        sources.extend(module[key] for key in ("archive", "mod", "info", "ziphash"))
    records = {}
    for source in sources:
        raw = read_file(source["path"])
        digest = sha(raw)
        require(digest == source["sha256"] and len(raw) == source["bytes"],
                "actual selected content changed before evidence retention")
        if digest not in records:
            retained = directory / digest
            emit(retained, raw)
            records[digest] = {"path": retained.relative_to(out).as_posix(),
                               "sha256": digest, "bytes": len(raw)}
    return [records[key] for key in sorted(records)]


_EVIDENCE = None
_PHASE = "prerequisite"


def main():
    global _EVIDENCE, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--original", required=True, type=Path)
    p.add_argument("--go", required=True, type=Path)
    p.add_argument("--git", required=True, type=Path)
    p.add_argument("--module-cache", required=True, type=Path)
    p.add_argument("--evidence", required=True, type=Path)
    a = p.parse_args()
    require(platform.system() == "Linux" and platform.machine() == "x86_64",
            "unsupported fixed selection host")
    root = canonical(a.original, "directory")
    go = canonical(a.go, "file")
    git = canonical(a.git, "file")
    goroot = canonical(go.parent.parent, "directory")
    require(go == goroot / "bin/go", "different actual Go installation binary")
    modcache = canonical(a.module_cache, "directory")
    out = a.evidence
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not out.exists() and not out.is_symlink(), "evidence must be an exclusive output")
    for left, right in ((out, root), (out, modcache), (out, goroot), (root, modcache),
                        (root, goroot), (modcache, goroot)):
        require(left != right and left not in right.parents and right not in left.parents,
                "input and output custody roots must be disjoint")
    out.mkdir(mode=0o700)
    _EVIDENCE = out
    for name in ("home", "tmp", "gocache", "gopath"):
        (out / name).mkdir(mode=0o700)
    gocache = out / "gocache"
    env = {
        "PATH": f"{goroot}/bin:/usr/bin:/bin", "HOME": str(out / "home"),
        "TMPDIR": str(out / "tmp"), "LC_ALL": "C", "TZ": "UTC",
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
        "GOROOT": str(goroot), "GOPATH": str(out / "gopath"),
        "GOMODCACHE": str(modcache), "GOCACHE": str(gocache), "GOCACHEPROG": "",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off", "GODEBUG": "",
        "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": "",
    }
    git_env = {k: env[k] for k in ("PATH", "HOME", "TMPDIR", "LC_ALL", "TZ")}
    git_env.update({"GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null",
                    "GIT_OPTIONAL_LOCKS": "0", "GIT_NO_REPLACE_OBJECTS": "1", "GIT_NO_LAZY_FETCH": "1",
                    "GIT_TERMINAL_PROMPT": "0"})
    git_args = [git, "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
                "-c", "core.hooksPath=/dev/null", "-C", root]
    def original_phase(tag):
        head = run(out, tag + "-commit", git_args + ["rev-parse", "HEAD"], root, git_env)
        tree = run(out, tag + "-tree", git_args + ["rev-parse", "HEAD^{tree}"], root, git_env)
        require(head == (COMMIT + "\n").encode() and tree == (TREE + "\n").encode(),
                "different original Git commit/tree")
        status = run(out, tag + "-status", git_args + ["status", "--porcelain=v1",
                     "-z", "--untracked-files=all", "--ignore-submodules=none"], root, git_env)
        require(not status, "original pinned checkout contains changed or untracked source")
        raw = run(out, tag + "-tracked", git_args + ["ls-tree", "-r", "-z", "HEAD"], root, git_env)
        paths = git_rows(raw)
        return paths, check_original(root, paths)
    git_paths, originals = original_phase("before")
    toolchain = physical(go)
    keys = sorted(k for k in env if k.startswith("GO") or k == "CGO_ENABLED")
    keys.append("GOVERSION")
    profile = object_json(run(out, "go-env-before", [go, "env", "-json", *keys], root, env),
                          "actual effective source selection profile")
    for key in keys:
        # Go1.26.3 envcmd reports cfg.EnvFile's empty filename when
        # the process setting GOENV=off disables saved Go config.
        required = "go1.26.3" if key == "GOVERSION" else "" if key == "GOENV" else env[key]
        require(profile.get(key) == required, f"different effective Go setting {key}")
    version = run(out, "go-version-before", [go, "version"], root, env)
    require(version == b"go version go1.26.3 linux/amd64\n", "different actual Go release")
    sums = module_sums(root)
    known_sources = check_known_sources(goroot, modcache, sums)
    emit_json(out / "known-source-prerequisites.json", known_sources)
    argv = [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", "./engine/page"]
    emit_json(out / "selection-request.json", {
        "schema": "treedb-page-library-selection-only/request-v1", "original": str(root),
        "original_commit": COMMIT, "original_tree": TREE, "toolchain": toolchain,
        "effective_profile": profile, "command": [str(v) for v in argv],
        "program_execution": False,
    })
    _PHASE = "source_selection"
    raw = run(out, "go-list-page", argv, root, env)
    rows = decode_rows(raw)
    inventory = package_inventory(rows, root, goroot, modcache, gocache, git_paths, sums)
    paths_after, originals_after = original_phase("after")
    require(paths_after == git_paths and originals_after == originals
            and physical(go) == toolchain, "original checkout/toolchain changed during selection")
    profile_after = object_json(run(out, "go-env-after", [go, "env", "-json", *keys], root, env),
                                "actual rechecked source selection profile")
    require(profile_after == profile, "actual effective selection profile changed")
    require(inventory == package_inventory(rows, root, goroot, modcache, gocache, paths_after, sums)
            and known_sources == check_known_sources(goroot, modcache, module_sums(root)),
            "selected physical source/export/archive changed after original source recheck")
    retained = retain_actual_content(out, inventory)
    emit_json(out / "PAGE-LIBRARY-SELECTION-ONLY.json", {
        "schema": "treedb-page-library-selection-only/result-v1",
        "original_commit": COMMIT, "original_tree": TREE, "original_files": originals,
        "go": toolchain, "effective_profile": profile,
        "raw_go_list": physical(out / "go-list-page.stdout"),
        "inventory": inventory, "retained_content": retained,
        "known_source_prerequisites": physical(out / "known-source-prerequisites.json"),
        "native_reader_source_selection": False,
        "program_execution": False, "rust_translation": False, "startup_effect_authority": False,
    })


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile) as exc:
        stop = {"schema": "treedb-page-library-selection-only/stop-v1",
                "phase": _PHASE, "reason": str(exc),
                "post_failure_immutability_verified": False,
                "program_execution": False, "rust_translation": False,
                "startup_effect_authority": False}
        if _EVIDENCE is not None:
            emit_json(_EVIDENCE / "PAGE-LIBRARY-SELECTION-STOP.json", stop)
        print(json.dumps(stop, ensure_ascii=True, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
