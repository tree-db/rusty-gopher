"""Build and validate a workload for the two stored Go string-to-byte copies."""
from pathlib import Path
import sys


# Just below, exactly at, and just above several Go heap size classes.
SIZES = (0, 1, 7, 8, 9, 15, 16, 17, 23, 24, 25, 31, 32, 33,
         47, 48, 49, 63, 64, 65, 127, 128, 129, 255, 256, 257)
# The size classes that contain lengths in this fixture (not the full table).
CLASSES = (0, 8, 16, 24, 32, 48, 64, 80, 128, 144, 256, 288)


def payload(n):
    # Raw bytes, including NUL and bytes that are not valid UTF-8. Exclude
    # the chosen Split separator except in deliberately placed positions.
    alphabet = b"A\x00\xff\x80z\x01"
    return (alphabet * ((n + len(alphabet) - 1) // len(alphabet)))[:n]


def csv(n):
    if n in (9, 25, 65):
        # An empty final view still exposes spare capacity after this separator.
        return payload(n - 1) + b",", n
    if n >= 4 and n not in (17, 33):
        return b"A,," + payload(n - 3), 3
    return payload(n), 0


def literal(data):
    return '"' + "".join(f"\\x{value:02x}" for value in data) + '"'


def source():
    """The translator must see the original admitted AST at both call sites."""
    print('''package main
import ("bytes"; "fmt")

func show(kind string, original, offset int, b []byte) {
    n, c := len(b), cap(b)
    fmt.Println(kind, original, offset, n, c, b == nil)
    wide := b[:c]
    for _, v := range wide { fmt.Println(v) }
}

func indexed(in []string) {
    dst := make([][]byte, len(in))
    for i := range in {
        dst[i] = []byte(in[i])
        original := len(in[i])
        b := dst[i]
        show("store", original, 0, b)
    }
}

func finalSplit(original, offset int, rows [][]byte) {
    last := len(rows) - 1
    tail := rows[last]
    show("split", original, offset, tail)
}
''')
    # Independent direct global reads, not a different allocation route
    # through a table lookup or a string parameter.
    for n in SIZES:
        raw, _ = csv(n)
        print(f"var split{n} = {literal(raw)}")
    print("func main() {")
    print(" indexed([]string{" + ", ".join(literal(payload(n)) for n in SIZES) + "})")
    for n in SIZES:
        _, offset = csv(n)
        print(f' finalSplit({n}, {offset}, bytes.Split([]byte(split{n}), []byte(",")))')
    print("}")


def observations(file):
    records = {}
    for line in Path(file).read_text().splitlines():
        parts = line.split()
        if len(parts) == 6:
            kind, n, off, length, capacity, is_nil = parts
            key = kind, int(n)
            assert key not in records, key
            records[key] = (int(off), int(length), int(capacity), is_nil, bytearray())
        else:
            assert len(parts) == 1, line
            records[key][-1].append(int(parts[0]))
    assert set(records) == {(kind, n) for kind in ("store", "split") for n in SIZES}
    assert all(len(raw) == cap for _, _, cap, _, raw in records.values())
    return records


def verify(gold_path, clamped_path, dirty_path):
    gold = observations(gold_path)
    clamped = observations(clamped_path)
    dirty = observations(dirty_path)
    hits = {"store": 0, "split": 0}
    for key, (offset, length, capacity, is_nil, raw) in gold.items():
        kind, n = key
        data, want_offset = ((payload(n), 0) if kind == "store" else csv(n))
        want_cap = next(size for size in CLASSES if size >= n) - want_offset
        assert (offset, length, capacity, is_nil) == (want_offset, n - offset, want_cap, "false"), (key, gold[key])
        assert raw == data[offset:] + b"\0" * (capacity - length), key
        assert clamped[key] == (offset, length, length, is_nil, raw[:length]), key
        assert dirty[key] == (offset, length, capacity, is_nil, raw[:length] + b"\xa5" * (capacity - length)), key
        if capacity > length:
            hits[kind] += 1
    assert all(count >= 12 for count in hits.values()), hits
    print(f"Verified {len(gold)} store/Split views; both mutants detected across "
          f"{hits['store']} padded indexed stores and {hits['split']} padded Split tails")


if sys.argv[1:] == ["source"]:
    source()
else:
    verify(*sys.argv[1:])
