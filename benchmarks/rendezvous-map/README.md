# Respect a Go map capacity hint when real keys justify it

The unchanged [go-rendezvous constructor](../../upstream/dgryski-rendezvous-9f7001d/rdv.go)
already requests `make(map[string]int, len(nodes))`. Generated Rust evaluated
the hint and discarded it, then filled a BTreeMap. A 1,024-node router
therefore needed 165 allocation events to construct and use once.

This change retains the ordered map for tiny maps, skipped reservations,
and ordinary map literals. An eligible hinted map starts ordered too. On
the ninth distinct key it tries to reserve a Rust HashMap, moving the actual
entries into it, capped at an initial 4,096 slots. It keeps the tree if the
reservation fails; repeated updates to two keys never promote. Merely
requesting a million slots doesn't preallocate them. String hashes use the
visible bytes, including invalid UTF-8 and shared windows, not the backing
pointer or offset.

Eligibility is deliberately narrow: `map[string]int` built with the
length of a plain local slice; not test/generic emitter contexts. If the
generated program uses a different key type, map iteration, a sorted-key
adapter, or `maps.Clone`, the existing ordered backend is used instead.
Go's randomized iteration is not being substituted for the compiler's
documented ascending-order adapter.

| Workload | Go µs | Original Rust µs | Adaptive Rust µs | Paired time ratio, after/before | Rust events, before → after |
|---|---:|---:|---:|---:|---:|
| Build + lookup, 8 distinct | 0.674 | 1.171 | 1.089 | 0.876 | 8 → 8 |
| Build + lookup, 128 distinct | 14.47 | 36.46 | 22.13 | 0.594 | 27 → 9 |
| Build + lookup, 1,024 distinct | 80.84 | 325.14 | 97.91 | 0.316 | 165 → 9 |
| Build + lookup, 128 slots repeating two keys | 11.14 | 9.41 | 8.85 | 0.911 | 8 → 8 |

All 12 paired timing rounds favored adaptive on both larger distinct builds.
A longer 24-round control using **the same binaries** found paired ratios
1.011/1.004 for 8/128-node already-built router lookups. No claim of faster
hot lookup; it still allocates zero. The duplicate-key control's longer
paired ratio was 0.951 (17/24 faster, modest and noisy).

**We rejected the obvious eager implementation.** Reserving the full hint
immediately on every map sped up distinct construction but made the two-key
case slower (7.43 → 11.51 µs on its own run) and raised its allocated bytes
from 2,528 to 6,728. The adaptive map only raises that to 2,552 bytes.
At 1,024 distinct nodes it reduces allocation events, **not** total byte
traffic: 49,120 → 51,720 bytes requested per build. Those separate allocator
measurements count requested sizes, including replacement allocation sizes;
they are not peak RSS, retained bytes, or a guarantee for arbitrary maps.

## Reproduce

With Go 1.26.3 linux/amd64 and Rust 1.93.1, build separate baseline and
candidate go2rust binaries from the parent and the candidate:

```sh
python3 -IB benchmarks/rendezvous-map/run.py --before /absolute/go2rust-before \
  --after /absolute/go2rust-after --out /new/paired --rounds 12
python3 -IB benchmarks/rendezvous-map/repeat_controls.py --run /new/paired --out /new/controls
python3 -IB benchmarks/rendezvous-map/allocated_bytes.py --run /new/paired --out /new/bytes
./verify-go-rendezvous.sh /absolute/go2rust-after
./verify-reserved-string-map.sh /absolute/go2rust-after
```

The harness builds and times native Go and the two transpiled Rust versions
from one hash-checked snapshot. Each [receipt](recorded/) has full raw data.
The paired main runs comprise 270 measurements each, the longer controls
243, and the two byte-count runs 108 each. Same workload checksums per
condition; native build and Rust use different language allocators. Raw
Go event counts can include a small fraction of runtime allocations. To
repeat the rejected alternative, run `gzip -dc benchmarks/rendezvous-map/eager-control.diff.gz | git apply -`
in a disposable copy of this candidate and use the resulting compiler as the after lane.

The original upstream unit passed in Go and generated Rust. Routing
replay adds 4,136 original routing cases, five store cases, and six append
cases per profile; separate tests cover aliases and capacity boundaries
at 8/9/10 and 4,096/4,097, duplicate keys, deletes, clear and equal substrings
from different backing buffers in ordinary, shared-string, and fallback
layouts.
