#!/usr/bin/env python3
"""Resolve generated source and readable names without guessing p_ or g_."""

import argparse
import hashlib
import json
import re
from pathlib import Path, PurePosixPath


def require(condition, detail):
    if not condition:
        raise ValueError(detail)


def load(path, schema):
    data = json.loads(path.read_text(encoding="utf-8"))
    require(isinstance(data, dict) and data.get("schema") == schema,
            f"unexpected schema: {path.name}")
    return data


def index(rows, key, label):
    found = {}
    for row in rows:
        k = key(row)
        require(k not in found, f"ambiguous {label}: {k!r}")
        found[k] = row
    return found


def relative(text, suffix):
    p = PurePosixPath(text)
    require(bool(p.parts) and not p.is_absolute() and ".." not in p.parts
            and p.as_posix() == text and "\\" not in text and p.suffix == suffix,
            f"noncanonical {suffix} path: {text!r}")
    return p


def checked_file(root, rel):
    path = root / rel
    require(path.resolve().is_relative_to(root) and path.is_file(),
            f"missing/outside declared source file: {rel}")
    return path


def identifier(text):
    require(isinstance(text, str) and re.fullmatch(r"(?:r#)?[a-zA-Z_][a-zA-Z_0-9]*", text)
            and text != "_", f"unexpected Rust identifier: {text!r}")
    return text


class Manifest:
    """Read-only index. v1 file map is valid for old or new output."""

    def __init__(self, root, source=None, readable=False):
        self.root = Path(root).resolve(strict=True)
        self.source = Path(source).resolve(strict=True) if source is not None else None
        self.data = load(self.root / "go2rust-manifest.json", "go2rust-manifest/v1")
        self.files = index(self.data["files"], lambda r: r["go"], "Go counterpart")
        index(self.files.values(), lambda r: r["rust"], "Rust counterpart")
        for go, row in self.files.items():
            relative(go, ".go")
            checked_file(self.root, relative(row["rust"], ".rs"))
            require(row["role"] == ("test" if go.endswith("_test.go") else "production"),
                    f"wrong or missing role: {go}")
            require(bool(row["package"]) and bool(re.fullmatch(r"[a-f0-9]{64}", row["sha256"])),
                    f"missing package or SHA-256: {go}")
            if self.source is not None:
                raw = checked_file(self.source, relative(go, ".go")).read_bytes()
                require(hashlib.sha256(raw).hexdigest() == row["sha256"],
                        f"Go bytes differ from compiler input: {go}")
        self.packages, self.layout_files, self.symbols = {}, {}, []
        if readable:
            self.read_layout()

    def read_layout(self):
        data = load(self.root / "go2rust-rust-layout.json", "go2rust-rust-layout/v1")
        require(data.get("layout") == "readable", "not a readable layout")
        self.packages = index(data["packages"], lambda r: r["go_package"], "Go package")
        index(self.packages.values(), lambda r: identifier(r["rust_module"]).removeprefix("r#"),
              "Rust package module")
        self.layout_files = index(data["files"], lambda r: r["go"], "layout Go file")
        index(self.layout_files.values(),
              lambda r: tuple(identifier(n).removeprefix("r#")
                              for n in r["rust_module"].split("::")),
              "Rust leaf module")
        require(self.layout_files.keys() == self.files.keys(), "layout/file manifest key mismatch")
        require(self.packages.keys() == {r["package"] for r in self.files.values()},
                "layout missing/extra package")
        for go, row in self.layout_files.items():
            parts = row["rust_module"].split("::")
            require(len(parts) == 2 and parts[0] == self.packages[row["go_package"]]["rust_module"],
                    f"leaf module is not a child of the declared package: {go}")
            require((row["rust"], row["go_package"]) ==
                    (self.files[go]["rust"], self.files[go]["package"]),
                    f"layout contradicts canonical file map: {go}")
        self.symbols = data["symbols"] or []
        index(self.symbols,
              lambda r: (r["go"], r["line"], r["column"], r["go_name"], r["kind"]),
              "physical Go declaration")
        for row in self.symbols:
            go = row["go"]
            require(go in self.files and self.files[go]["package"] == row["go_package"],
                    f"symbol is outside its declared source package: {go}")
            require(row["line"] > 0 and row["column"] > 0 and bool(row["go_name"])
                    and bool(row["kind"]), f"nonphysical symbol: {row!r}")
            identifier(row["rust_name"])
            if self.source is not None:
                lines = (self.source / go).read_bytes().split(b"\n")
                token = row["go_name"].encode()
                offset = row["column"] - 1
                require(row["line"] <= len(lines) and
                        lines[row["line"] - 1][offset:offset + len(token)] == token,
                        f"symbol does not point to its original Go name: {row!r}")

    def rust_file(self, go):
        return checked_file(self.root, relative(self.files[go]["rust"], ".rs"))

    def declared(self, go, name, line=None, column=None):
        rows = [r for r in self.symbols if r["go"] == go and r["go_name"] == name
                and (line is None or r["line"] == line)
                and (column is None or r["column"] == column)]
        require(len(rows) == 1, f"expected one declaration: {go}:{line}:{column} {name!r}")
        return rows[0]


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("generated", type=Path)
    cli.add_argument("--source", type=Path)
    cmds = cli.add_subparsers(dest="command", required=True)
    cmds.add_parser("validate")
    file = cmds.add_parser("file")
    file.add_argument("go_path")
    pkg = cmds.add_parser("package")
    pkg.add_argument("go_import")
    leaf = cmds.add_parser("module")
    leaf.add_argument("go_path")
    symbol = cmds.add_parser("symbol")
    symbol.add_argument("go_path")
    symbol.add_argument("go_name")
    symbol.add_argument("--line", type=int)
    symbol.add_argument("--column", type=int)
    args = cli.parse_args()
    m = Manifest(args.generated, args.source, readable=args.command != "file")
    if args.command == "file":
        print(m.rust_file(args.go_path).relative_to(m.root).as_posix())
    elif args.command == "package":
        print(m.packages[args.go_import]["rust_module"])
    elif args.command == "module":
        print(m.layout_files[args.go_path]["rust_module"])
    elif args.command == "symbol":
        print(m.declared(args.go_path, args.go_name, args.line, args.column)["rust_name"])
    else:
        print(f"{len(m.packages)} packages, {len(m.files)} source counterparts, {len(m.symbols)} declarations")


if __name__ == "__main__":
    main()
