#!/usr/bin/env python3
"""Regenerate the one-flag warm derivative from the pinned checked-in benchmark."""
import hashlib
from pathlib import Path
import sys

root=Path(__file__).resolve().parent.parent
actual=root/'run.py'
out=root/'run-warm-no-trimpath.py'
before=b"'go','build','-p','1','-trimpath','-buildvcs=false'"
after=b"'go','build','-p','1','-buildvcs=false'"
raw=actual.read_bytes()
assert hashlib.sha256(raw).hexdigest()=='47e9ac986ecc18105a6bd7f68b152c4494126f37e0463189ace566b6fc9bf7f8'
assert raw.count(before)==1
warm=raw.replace(before,after,1)
assert hashlib.sha256(warm).hexdigest()=='4d3e000fc18302eb1621bd205ea72ca7327e5e59212bbd934d95be596d198498'
with out.open('xb') as f:
    f.write(warm)
print(out)
