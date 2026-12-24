#!/usr/bin/env python3
"""Positive native metadata verification for an already successful ordinary
typed-IR author replay. Keep the pinned historical author verifier itself
byte-identical. No Go or Rust program execution is repeated.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat

AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def ordinary_physical(path):
    if path.resolve(strict=True) != path or not stat.S_ISREG(path.lstat().st_mode):
        raise RuntimeError("nonphysical existing author evidence file: " + str(path))
    return path


def existing_author():
    # Only the exact checked historical source is used for common
    # snapshot and bounded metadata process custody. Do not rerun main.
    path = Path(__file__).resolve().with_name("verify-typed-ir.py")
    raw = ordinary_physical(path).read_bytes()
    if hashlib.sha256(raw).hexdigest() != AUTHOR_SHA:
        raise RuntimeError("different historical typed-IR author verifier")
    scope = {"__name__": "typed_ir_author_receipt_custody", "__file__": str(path)}
    exec(compile(raw, str(path), "exec"), scope)
    return scope


def verify_stock_noop_init_receipt(raw, listed, env_raw, manifest, source, package_count, required_stocks):
    """Validate a positive ordinary-command receipt against independent
    native selected physical source and direct-import metadata."""
    def need(ok, why):
        if not ok:
            raise RuntimeError("stock no-work startup proof: " + why)

    def unique(pairs):
        out = {}
        for k, v in pairs:
            need(k not in out, "duplicate JSON field")
            out[k] = v
        return out

    def strings(row, key):
        val = row.get(key, [])
        need(isinstance(val, list) and all(isinstance(x, str) and x for x in val),
             "invalid native metadata list " + key)
        return val

    def physical(path):
        need(path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode),
             "nonphysical selected file " + str(path))
        return path

    def filenames(directory, values, compiled=False):
        out = []
        for label in values:
            p = Path(label)
            if p.is_absolute():
                need(compiled and p.parent == directory and str(p) == label,
                     "noncanonical stock compiled source path")
                name = p.name
            else:
                need(p.name == label, "noncanonical Go filename")
                name = label
            need(name.endswith(".go") and not name.endswith("_test.go") and name not in out,
                 "invalid or duplicate ordinary Go filename")
            out.append(name)
        return out

    info = json.loads(raw.decode("utf-8", "strict"), object_pairs_hook=unique)
    env = json.loads(env_raw.decode("utf-8", "strict"), object_pairs_hook=unique)
    need(isinstance(info, dict) and set(info) == {"schema", "go_version", "goos",
         "goarch", "effective_goflags", "packages", "direct_import_edges"}
         and info["schema"] == "go2rust-stock-noop-init/v1",
         "unexpected receipt schema")
    need(isinstance(env, dict) and info["go_version"] == env.get("GOVERSION") == "go1.26.3"
         and info["goos"] == env.get("GOOS") == "linux"
         and info["goarch"] == env.get("GOARCH") == "amd64"
         and info["effective_goflags"] == env.get("GOFLAGS") == "",
         "different frozen actual target profile")
    goroot = Path(env["GOROOT"]).resolve(strict=True)
    need(goroot.is_dir(), "missing physical Go root")
    data = listed.decode("utf-8", "strict")
    decoder = json.JSONDecoder(object_pairs_hook=unique)
    rows, at = {}, 0
    while at < len(data):
        while at < len(data) and data[at].isspace():
            at += 1
        if at == len(data):
            break
        row, at = decoder.raw_decode(data, at)
        path = row.get("ImportPath") if isinstance(row, dict) else None
        need(isinstance(path, str) and path and path not in rows,
             "different actual go list package identity")
        rows[path] = row

    # The ordinary command compiler assigns IR package IDs by sorted
    # actual local metadata keys. Reconstruct the local census, including
    # every physical mapped source file, without using claimed receipt IDs.
    local, files = {}, {}
    for path, row in rows.items():
        if row.get("Standard") is True and row.get("Goroot") is True:
            continue
        module = row.get("Module")
        need(not row.get("ForTest") and isinstance(module, dict) and module.get("Main") is True
             and Path(module["Dir"]).resolve(strict=True) == source,
             "unexpected nonlocal or test package")
        directory = Path(row["Dir"]).resolve(strict=True)
        need(directory.is_relative_to(source), "source package escapes snapshot")
        selected = filenames(directory, strings(row, "GoFiles"))
        need(bool(selected), "empty selected source package")
        local[path] = row
        for name in selected:
            p = physical(directory / name)
            rel = p.relative_to(source).as_posix()
            need(rel not in files, "duplicate selected local source")
            files[rel] = (path, sha(p))
    mapped = {}
    for row in manifest["files"]:
        name = row["go"]
        need(name not in mapped and row.get("role") == "production", "invalid ordinary manifest row")
        mapped[name] = (row["package"], row["sha256"])
    need(bool(local) and len(local) == package_count and mapped == files,
         "native selected local source census differs from generated manifest")

    packages, edges = info["packages"], info["direct_import_edges"]
    need(isinstance(packages, list) and packages and isinstance(edges, list) and edges,
         "empty positive no-work receipt")
    checked = {}
    for row in packages:
        need(isinstance(row, dict) and set(row) == {"path", "name", "selected_go_files",
             "compiled_go_files", "ignored_go_files", "production_sha256"},
             "invalid generated package row")
        path = row["path"]
        need(isinstance(path, str) and path and path not in checked
             and not Path(path).is_absolute() and Path(path).as_posix() == path
             and all(x not in ("", ".", "..") for x in path.split("/")),
             "invalid canonical stock path")
        actual = rows.get(path)
        need(actual is not None and actual.get("Standard") is True and actual.get("Goroot") is True
             and not actual.get("ForTest") and bool(actual.get("Export"))
             and actual.get("Name") == row["name"]
             and not strings(actual, "Imports") and not actual.get("ImportMap"),
             "different actual selected no-work stock package")
        need(not any(strings(actual, key) for key in ("CgoFiles", "SFiles", "CFiles", "CXXFiles",
                 "MFiles", "HFiles", "FFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles",
                 "EmbedFiles", "EmbedPatterns")), "foreign/generated/embedded selected source")
        directory = goroot / "src" / path
        need(directory.resolve(strict=True) == directory and directory.is_dir()
             and Path(actual["Dir"]).resolve(strict=True) == directory,
             "different canonical stock source directory")
        selected = filenames(directory, strings(actual, "GoFiles"))
        compiled = filenames(directory, strings(actual, "CompiledGoFiles"), compiled=True)
        ignored = filenames(directory, [n for n in strings(actual, "IgnoredGoFiles")
                                        if not n.endswith("_test.go")])
        need(bool(selected) and set(selected) == set(compiled) and not (set(selected) & set(ignored))
             and row["selected_go_files"] == selected and row["compiled_go_files"] == compiled
             and row["ignored_go_files"] == ignored,
             "different actual selected/compiled/ignored stock files")
        hashes = {p.name: sha(physical(p)) for p in directory.iterdir()
                  if not stat.S_ISDIR(p.lstat().st_mode) and p.name.endswith(".go") and not p.name.endswith("_test.go")}
        need(set(hashes) == set(selected) | set(ignored) and hashes == row["production_sha256"],
             "different complete physical stock source hashes")
        checked[path] = {"name": row["name"], "selected_go_files": selected,
                         "compiled_go_files": compiled, "ignored_go_files": ignored,
                         "production_sha256": hashes}
    need(list(checked) == sorted(checked), "noncanonical stock package ordering")
    if required_stocks:
        need(len(required_stocks) == len(set(required_stocks)) and set(checked) == set(required_stocks),
             "missing or extra expected positive stock startup package")

    # Actual native selected direct import edges for every reported
    # receipt package, including type-only imports and non-entry owners.
    expected = []
    for identifier, path in enumerate(sorted(local), 1):
        row = local[path]
        aliases = row.get("ImportMap", {})
        need(isinstance(aliases, dict) and all(isinstance(k, str) and isinstance(v, str)
                                              for k, v in aliases.items()),
             "invalid actual direct-import mapping")
        imports = {aliases.get(name, name) for name in strings(row, "Imports")}
        for dep in sorted(imports & set(checked)):
            expected.append({"source_package_id": identifier, "source_path": path,
                             "stock_dependency": dep})
    need(all(isinstance(edge, dict)
             and set(edge) == {"source_package_id", "source_path", "stock_dependency"}
             and type(edge["source_package_id"]) is int for edge in edges), "invalid generated edge row")
    need(edges == expected and {e["stock_dependency"] for e in expected} == set(checked),
         "different exact checked direct-import source edges")
    return {"schema": "go2rust-stock-noop-init-verification/v1",
            "generated_receipt_sha256": hashlib.sha256(raw).hexdigest(),
            "native_go_list_sha256": hashlib.sha256(listed).hexdigest(),
            "native_go_profile_sha256": hashlib.sha256(env_raw).hexdigest(),
            "selected_local_packages": len(local),
            "physical_source_files": len(files), "packages": checked,
            "direct_import_edges": expected}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--package", default=".")
    parser.add_argument("--expect-stock-noop-init-package", action="append", required=True)
    args = parser.parse_args()
    if len(args.expect_stock_noop_init_package) != len(set(args.expect_stock_noop_init_package)):
        raise RuntimeError("duplicate explicit positive expected stock package")
    proof = args.proof.resolve(strict=True)
    source = proof / "source"
    generated = proof / "generated"
    if (not proof.is_dir() or source.resolve(strict=True) != source or not source.is_dir()
            or generated.resolve(strict=True) != generated or not generated.is_dir()):
        raise RuntimeError("missing original physical author source and generated directories")
    def read(name):
        return ordinary_physical(proof / name).read_bytes()
    result = json.loads(read("RESULT.json"))
    if (result.get("status") != "PASS" or result.get("scope") != "ordinary-command-differential"
            or any(type(result.get(k)) is not int or result[k] != 0 for k in ("native", "debug", "release"))):
        raise RuntimeError("positive stock receipt requires an already successful ordinary author replay")
    snapshot = json.loads(read("SOURCE-SNAPSHOT.json"))
    author = existing_author()
    author["require_source_snapshot"](source, snapshot)
    custody = json.loads(read("tool-custody.json"))
    go = Path(custody["go"])
    if not go.is_absolute() or not ordinary_physical(go).is_file() or not os.access(go, os.X_OK):
        raise RuntimeError("missing actual original pinned Go metadata tool")
    if read("go-version.stdout").strip() != b"go version go1.26.3 linux/amd64":
        raise RuntimeError("different original pinned Go toolchain")
    env = os.environ.copy()
    env.update(GOWORK="off", GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local",
               GOENV="off", GOFLAGS="", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", RUSTUP_TOOLCHAIN="1.93.1")
    selector = args.package
    directory = (source / selector).resolve(strict=True)
    if not directory.is_relative_to(source) or not directory.is_dir():
        raise RuntimeError("selected native command outside original source snapshot")
    package_manifest = json.loads(read("generated/go2rust-manifest.json"))
    ir = json.loads(read("generated/go2rust-typed-ir.json"))
    if (package_manifest.get("backend") != "typed-ir" or ir.get("backend") != "typed-ir"
            or ir.get("legacy_fallback") is not False or type(ir.get("packages")) is not int
            or ir["packages"] < 1 or ir.get("files") != len(package_manifest["files"])):
        raise RuntimeError("different original typed-IR source/IR receipt")
    raw = read("generated/go2rust-stock-noop-init.json")
    # These two metadata queries do not build/run a second ordinary
    # command or any Rust executable. The original proof's PATH and
    # Go/runtime result evidence remain untouched.
    successful = author["successful"]
    actual_profile = successful("native-stock-noop-profile", [go, "env", "-json", "GOOS",
                                 "GOARCH", "GOFLAGS", "GOVERSION", "GOROOT"], source, env, proof)
    actual_list = successful("native-stock-noop-list", [go, "list", "-mod=readonly", "-deps",
                              "-export", "-compiled", "-json", selector], source, env, proof)
    checked = verify_stock_noop_init_receipt(raw, actual_list.stdout, actual_profile.stdout,
                                            package_manifest, source, ir["packages"],
                                            args.expect_stock_noop_init_package)
    author["require_source_snapshot"](source, snapshot)
    if read("generated/go2rust-stock-noop-init.json") != raw:
        raise RuntimeError("generated stock startup receipt changed before positive metadata proof")
    with (proof / "stock-noop-init-verification.json").open("x") as out:
        out.write(json.dumps(checked, indent=2) + "\n")


if __name__ == "__main__":
    main()
