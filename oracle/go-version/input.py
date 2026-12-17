import pathlib, struct, sys
fixed = [b"", b"bad", b"v1", b"go", b"go0", b"go0.0", b"go01.0",
         b" go1.18", b"go222", b"go222.0", b"go1.21.0-bigcorp",
         b"go1.21-branch-y", b"GO1.23", b"go000.01", b"go1.99999999999999998",
         b"go1.99999999999999999", b"go1.20+build", b"\x80", b"go\xff\x00",
         b"go\x00", b"go1.2\xe2", b"go1.20.0--", b"\xe6\x97\xa5-go1.20"]
suffixes = [b"", b".0", b".0001", b".456", b"alpha12", b"beta2", b"rc1",
            b"-dev", b"testmod", b".", b"\xff-tag"]
versions = fixed + [f"go1.{minor}".encode() + s for minor in range(128) for s in suffixes]
seps = [b"", b"-", b"\x00", b".", b"go", b"\xff", b"\xe6\x97", b"01"]
out = bytearray()
count = 0
for i, first in enumerate(versions):
    for k, sep in enumerate(seps):
        j = (i * 17 + k * 61) % len(versions)
        for v in (first, versions[j], sep):
            out.extend(struct.pack("<H", len(v)))
            out.extend(v)
        count += 1
pathlib.Path(sys.argv[1]).write_bytes(out)
print(count)
