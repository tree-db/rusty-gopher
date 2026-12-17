"""Record actual go list remappings, not just a failed compiler diagnostic."""
import collections
import json
from pathlib import Path
import sys

source = Path(sys.argv[1]).read_text()
decoder = json.JSONDecoder()
packages = {}
while source.strip():
    source = source.lstrip()
    row, end = decoder.raw_decode(source)
    source = source[end:]
    packages[row["ImportPath"]] = row
bits = "math/bits"
variant = bits + " [math/bits.test]"
external = "math/bits_test [math/bits.test]"
fmt = "fmt [math/bits.test]"
for key in (bits, variant, external, fmt):
    p = packages[key]
    print(key, "ForTest", p.get("ForTest"), "GoFiles", p.get("GoFiles"),
          "Imports", p.get("Imports"), "ImportMap", p.get("ImportMap"))
assert packages[variant]["GoFiles"] == packages[bits]["GoFiles"] + ["export_test.go"]
for name in ("math/bits", "fmt", "runtime", "testing"):
    assert packages[external]["ImportMap"][name] == name + " [math/bits.test]"

queue = collections.deque([[fmt]])
seen = set()
while queue:
    path = queue.popleft()
    name = path[-1]
    if name == variant:
        break
    if name not in seen:
        seen.add(name)
        queue.extend(path + [dep] for dep in packages[name].get("Imports", ()))
else:
    raise AssertionError("no path from rebuilt fmt to augmented math/bits")
assert path == [fmt, "math [math/bits.test]", variant], path
print("shortest tested-package backedge via fmt:", " -> ".join(path))
for package in packages.values():
    if package.get("ForTest"):
        print("rebuilt:", package["ImportPath"])
