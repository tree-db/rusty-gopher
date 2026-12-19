"""Fail closed unless one emitted rune call switches and owned runtime stays exact."""
import re
import sys
from pathlib import Path

def need(ok, message):
    if not ok:
        raise SystemExit(message)

def method(contents, function):
    found = re.findall(rb"(?ms)^    pub(?:\(crate\))? fn "+function+rb"\(.*?^    }\n", contents)
    need(len(found) == 1, f"not exactly one emitted method {function!r}")
    return found[0]

def body(contents, function):
    found = re.findall(rb"(?ms)^pub fn g_"+function+rb"\(.*?^}\n", contents)
    need(len(found) == 1, f"not exactly one emitted function {function!r}")
    return found[0]

before, after = map(Path, sys.argv[1:3])
a, b = [(r / "src/ported/operation.rs").read_bytes() for r in (before, after)]
single = body(a, b"One")
owned = b".append_values(vec!["
borrowed = b".append_borrowed_values(&["
need(single.count(owned) == 1 and borrowed not in single, "expected one old Vec call")
need(a.replace(single, b"#[inline]\n" + single.replace(owned, borrowed), 1) == b, "unexpected production lowering change")
for name in (b"Many", b"SmallMany"):
    function = body(b, name)
    need(owned in function and borrowed not in function, f"expected an existing Vec call for {name!r}")
old, new = [(r / "src/go_slice.rs").read_bytes() for r in (before, after)]
need(b"fn append_borrowed_values(" not in old, "negative unexpectedly has legacy borrowed activation")
need(method(old, b"append_values") == method(new, b"append_values"), "owned method changed bytes")
need(b"self.grow_borrowed_values(" in method(new, b"append_borrowed_values"),
     "candidate doesn't use actual borrowed runtime")
print("selected One is borrowed; Many and SmallMany stay Vec; old owned function byte-identical")
