#!/usr/bin/env python3
"""Provision a sealed authored fixture in a new local file-only Go proxy.

This only constructs deterministic local archive/metadata bytes from the
explicit fixture layout. It never invokes Go, reads a real module cache, starts
a server, or accesses a network. Native, translator, and selected-source/export
verification remain independent steps in the normal qualification.
"""
import argparse
import base64
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import zipfile


def require(condition, message):
    if not condition:
        raise ValueError(message)


def no_duplicates(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "duplicate fixture layout field")
        result[key] = value
    return result


def fields(value, expected, description):
    require(isinstance(value, dict) and set(value) == set(expected),
            "different " + description + " fields")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def canonical_relative(text):
    if not isinstance(text, str) or not text or not text.isascii():
        return False
    p = PurePosixPath(text)
    return (not p.is_absolute() and p.as_posix() == text and
            all(part not in ("", ".", "..") and
                re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", part)
                for part in p.parts))


def read_canonical(root, relative):
    require(canonical_relative(relative), "noncanonical fixture input path")
    path = root.joinpath(*PurePosixPath(relative).parts)
    require(path.resolve(strict=True) == path and path.is_file() and
            stat.S_ISREG(path.lstat().st_mode), "nonregular fixture input")
    return path.read_bytes()


def check_source_pins(root, pairs):
    # Independently fence all authored fixture files before the caller can
    # even seed Go's isolated cache from its copied consumer go.mod/go.sum.
    expected = {}
    for relative, sha in pairs:
        require(canonical_relative(relative) and relative not in expected and
                re.fullmatch(r"[0-9a-f]{64}", sha) is not None,
                "invalid or repeated complete fixture pin")
        expected[relative] = sha

    def walk_error(error):
        raise error

    actual = set()
    for directory, dirs, files in os.walk(root, followlinks=False, onerror=walk_error):
        parent = Path(directory)
        for name in dirs:
            p = parent / name
            require(p.resolve(strict=True) == p and p.is_dir(),
                    "different complete fixture directory custody")
        for name in files:
            p = parent / name
            relative = p.relative_to(root).as_posix()
            require(relative in expected and relative not in actual,
                    "unsealed or repeated complete fixture input")
            actual.add(relative)
            require(digest(read_canonical(root, relative)) == expected[relative],
                    "different complete fixture input bytes")
    require(actual == set(expected), "missing complete fixture input")
    return expected


def hash1(files):
    # Go's dirhash.Hash1: sorted archive entry names and exact content
    # digest lines; the archive's compression/timestamps never define h1.
    lines = b"".join(
        (digest(files[name]) + "  " + name + "\n").encode("ascii")
        for name in sorted(files))
    return "h1:" + base64.b64encode(hashlib.sha256(lines).digest()).decode("ascii")


def plan(root, layout_sha256):
    raw = read_canonical(root, "offline-proxy-layout.json")
    require(re.fullmatch(r"[0-9a-f]{64}", layout_sha256) is not None and
            digest(raw) == layout_sha256, "different sealed fixture layout")
    doc = json.loads(raw, object_pairs_hook=no_duplicates)
    fields(doc, ("scope", "module", "version", "module_sum", "go_mod_sum",
                 "zip_prefix", "zip_entries", "file_proxy", "future_scope",
                 "predicted_native"), "fixture layout")
    module, version = doc["module"], doc["version"]
    # First authored scope deliberately excludes case-escaped proxy paths,
    # non-semver versions, arbitrary remotes, and module replacement paths.
    require(isinstance(module, str) and canonical_relative(module) and
            re.fullmatch(r"[a-z0-9][a-z0-9.-]*\.invalid(?:/[a-z0-9][a-z0-9._-]*)+", module) is not None and
            isinstance(version, str) and re.fullmatch(r"v1\.[0-9]+\.[0-9]+", version) is not None,
            "fixture requires a closed synthetic lowercase module/version")
    prefix = module + "@" + version + "/"
    require(doc["zip_prefix"] == prefix, "different archive prefix")
    require(isinstance(doc["zip_entries"], list) and doc["zip_entries"],
            "missing sealed archive entries")
    archive_files = {}
    inputs = {}
    for row in doc["zip_entries"]:
        fields(row, ("input", "archive", "sha256", "bytes"), "archive entry")
        member = row["archive"]
        require(isinstance(member, str) and member.startswith(prefix) and
                canonical_relative(member[len(prefix):]) and
                member not in archive_files and row["input"] not in inputs,
                "noncanonical or repeated module entry")
        data = read_canonical(root, row["input"])
        require(type(row["bytes"]) is int and row["bytes"] == len(data) and
                row["sha256"] == digest(data), "different sealed module member")
        archive_files[member] = data
        inputs[row["input"]] = member
    require(hash1(archive_files) == doc["module_sum"], "different fixture module h1")
    proxy = doc["file_proxy"]
    fields(proxy, ("module_mod_input", "info", "versions"), "local proxy layout")
    mod_input = proxy["module_mod_input"]
    require(inputs.get(mod_input) == prefix + "go.mod" and
            proxy["versions"] == [version], "different module metadata")
    mod = archive_files[prefix + "go.mod"]
    require(hash1({"go.mod": mod}) == doc["go_mod_sum"], "different fixture go.mod h1")
    info = proxy["info"]
    fields(info, ("Version", "Time"), "version info")
    require(info["Version"] == version and isinstance(info["Time"], str) and
            re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z", info["Time"]) is not None,
            "different fixture version info")
    info_bytes = (json.dumps(info, sort_keys=True, separators=(",", ":")) + "\n").encode("ascii")
    archive = io.BytesIO()
    with zipfile.ZipFile(archive, "w", compression=zipfile.ZIP_STORED) as z:
        for member, data in sorted(archive_files.items()):
            entry = zipfile.ZipInfo(member, date_time=(2020, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = (stat.S_IFREG | 0o644) << 16
            entry.compress_type = zipfile.ZIP_STORED
            z.writestr(entry, data)
    zip_bytes = archive.getvalue()
    # Read the generated archive back before ever writing it into the proxy.
    with zipfile.ZipFile(io.BytesIO(zip_bytes), "r") as z:
        require(z.namelist() == sorted(archive_files) and
                all(not entry.is_dir() and z.read(entry) == archive_files[entry.filename]
                    for entry in z.infolist()) and
                hash1({entry.filename: z.read(entry) for entry in z.infolist()}) == doc["module_sum"],
                "generated archive differs from sealed fixture")
    return doc, zip_bytes, mod, info_bytes


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture", type=Path, required=True)
    parser.add_argument("--layout-sha256", required=True)
    parser.add_argument("--source-pin", nargs=2, action="append", required=True,
                        metavar=("RELATIVE_PATH", "SHA256"))
    parser.add_argument("--proxy-dir", type=Path, required=True)
    args = parser.parse_args()
    root = args.fixture.absolute()
    require(root.resolve(strict=True) == root and root.is_dir(),
            "fixture directory must be canonical")
    out = args.proxy_dir.absolute()
    require(out.parent.resolve(strict=True) == out.parent and not os.path.lexists(out),
            "proxy output must be a new path below a canonical existing directory")
    expected = check_source_pins(root, args.source_pin)
    require(expected.get("offline-proxy-layout.json") == args.layout_sha256,
            "different complete fixture layout pin")
    doc, archive, mod, info = plan(root, args.layout_sha256)
    module, version = doc["module"], doc["version"]
    target = out.joinpath(*PurePosixPath(module).parts, "@v")
    target.mkdir(parents=True, exist_ok=False)
    files = {version + ".zip": archive, version + ".mod": mod,
             version + ".info": info, "list": (version + "\n").encode("ascii")}
    for name, data in files.items():
        path = target / name
        with path.open("xb") as stream:
            stream.write(data)
        require(path.read_bytes() == data, "different retained local proxy bytes")
    print(json.dumps({"proxy_url": out.as_uri(), "archive": str(target / (version + ".zip")),
                      "archive_sha256": digest(archive), "module": module,
                      "version": version, "module_sum": doc["module_sum"],
                      "go_mod_sum": doc["go_mod_sum"],
                      "layout_sha256": args.layout_sha256,
                      "fixture_pins": expected}, sort_keys=True))


if __name__ == "__main__":
    main()
