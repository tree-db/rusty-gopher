#!/usr/bin/env python3
"""Independent exact graph and archive-boundary refusal controls."""
import importlib.util
from pathlib import Path
import tempfile
import unittest
import re


spec=importlib.util.spec_from_file_location("approved_regexp_cargo",Path(__file__).resolve().with_name("approved_regexp_cargo.py"))
graph=importlib.util.module_from_spec(spec);spec.loader.exec_module(graph)


def compiler_literals():
    path=Path(__file__).resolve().parents[2]/"internal/compiler/typed_ir_stock_regexp.go"
    raw=graph.exact_bytes(path)
    out=[]
    for name in (b"typedIRRegexpCargoManifest",b"typedIRRegexpCargoLock"):
        values=re.findall(rb"(?m)^const "+name+rb" = `([^`]*)`$",raw)
        if len(values)!=1:raise ValueError("missing exact compiler-owned regexp Cargo literal")
        out.append(values[0])
    return out


class ExactRegexpGraph(unittest.TestCase):
    def test_actual_compiler_cargo_pair(self):
        manifest,lock=compiler_literals()
        self.assertEqual(graph.approved_pair(manifest,lock),graph.GRAPH)
        self.assertEqual(sum(row[2] for row in graph.CRATES.values()),1419404)
        self.assertEqual(sum(row[3] for row in graph.CRATES.values()),323)
        self.assertEqual(sum(row[4] for row in graph.CRATES.values()),6566364)
        for a,b in [(manifest+b"\n",lock),(manifest,lock.replace(b'1.12.4',b'1.12.5',1)),
                    (manifest.replace(b'regex',b'sha2',1),lock),(manifest,lock+b"\n")]:
            with self.assertRaises(ValueError):graph.approved_pair(a,b)

    def test_adjacent_wrong_archive_and_roster(self):
        with tempfile.TemporaryDirectory(prefix="regexp-cache-control-") as temp:
            root=Path(temp).resolve()
            source=root/"source";source.mkdir()
            name=graph.package_id("regex")+".crate"
            (source/name).write_bytes(b"unproved bytes")
            with self.assertRaises(ValueError):graph.check_archive("regex",source/name)
            destination=root/"fresh"
            with self.assertRaises(ValueError):graph.prepare_cache(destination,source)
            self.assertFalse(destination.exists())


if __name__=="__main__":
    unittest.main()
