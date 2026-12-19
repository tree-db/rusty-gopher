# Terminal byte append: matched pgio experiment

**Result:** Rust-to-Rust improvement with spare capacity and in 16-append
growth batches. No consistent single-append growth benefit. Go remains
faster in all 12 matched cells. This is the opt-in heap profile, not a new
coverage claim.

CPU 0, Intel Xeon Platinum 8573C; Go 1.26.3 linux/amd64/v1 and Rust 1.93.1.
The checked-in runner was reproduced with its Go executable build flag
`-trimpath` omitted, the only variation. All 12 cells, 18 time blocks
(six process orders, three times each) and three separate allocation-count
blocks per cell were unchanged. All 252 matched Go/old/new checksum blocks
passed. Compare results within this run only, not historic absolute results.

Time is median **ns per batch**. Cells with batch 16 divide by 16 for
ns per append. Events are Go runtime Mallocs or Rust allocation/zeroed/
reallocation requests, not bytes copied. The speedup below is the median
paired old/new time ratio; its observed min and max are in `paired-check.json`.

| Bytes | Batch | Spare cap | Go ns | Old Rust ns | New Rust ns | Events Go/old/new | Paired speedup | New faster |
|------:|------:|----------:|------:|------------:|------------:|:-----------------:|---------------:|:----------:|
| 2 | 1 | 0 | 32.72 | 94.50 | 83.81 | 1/2/2 | 1.10× | 12/18 |
| 2 | 1 | 2 | 4.84 | 42.10 | 19.43 | 0/0/0 | 2.28× | 18/18 |
| 2 | 16 | 0 | 168.16 | 526.95 | 336.26 | 3/6/4 | 1.55× | 16/18 |
| 2 | 16 | 32 | 35.62 | 365.58 | 216.20 | 0/0/0 | 1.64× | 18/18 |
| 4 | 1 | 0 | 31.46 | 83.08 | 86.34 | 1/2/2 | 1.01× | 9/18 |
| 4 | 1 | 4 | 6.58 | 42.45 | 18.55 | 0/0/0 | 2.24× | 18/18 |
| 4 | 16 | 0 | 259.74 | 631.08 | 394.17 | 4/8/5 | 1.71× | 16/18 |
| 4 | 16 | 64 | 39.54 | 361.12 | 239.70 | 0/0/0 | 1.54× | 18/18 |
| 8 | 1 | 0 | 34.58 | 84.66 | 88.41 | 1/2/2 | 0.96× | 7/18 |
| 8 | 1 | 8 | 6.62 | 41.35 | 18.77 | 0/0/0 | 2.24× | 18/18 |
| 8 | 16 | 0 | 353.06 | 653.87 | 421.94 | 5/10/6 | 1.54× | 18/18 |
| 8 | 16 | 128 | 39.63 | 361.50 | 251.28 | 0/0/0 | 1.49× | 18/18 |

All five 27-row backing/capacity traces are byte-identical. The
23 original pgio tests pass in actual Go and in old and new native Rust
debug/release. Full emitted crates differ only in `write.rs` and
`go_slice.rs`; production checks restrict the writer difference to
unsigned fixed-width `AppendUint16/32/64`. Neither the cold compiler
unit-test profile nor the frozen `-trimpath` timing build was run in
this bounded environment. The optional 285-row adjacent verifier was
not part of this qualification.

The Rust benchmark transfers slice headers between appends. Its first
growth from a zero-capacity seed is shared; later growth in a batch can
reach uniquely owned backing. Ordinary translated callers that hold a
live alias may keep taking the fallback.

To reproduce, build the old and new tested compiler sources identified
in `tested-compiler-source.txt` and `tested-compiler.sha256`; the old
source is `b25f26f68e383f49796a8e4a96dde90ec2b6bded` (source-equivalent
parent tree at `bfd751cf`). Run `verify-terminal-byte-append.sh OLD NEW`.
Invoke `python3 prepare-warm-runner.py` from this proof folder, then run
the emitted benchmark beside the canonical runner with
`--before OLD --after NEW --out NEW_DIR --rounds 18 --calls 300000 --cpu PIN --check-spare`.
Validate raw blocks with `python3 validate-paired.py NEW_DIR`.
No elapsed-time cutoff gates correctness.

`tested-source.patch` is the exact original source delta that produced the
measured candidate compiler. Its base is the verified Formatting repair
proof tree `cc8746da8503e62f0d674cd46c5d10b1168755e3`. Applying it yields
tested tree `7f6e380d52bea1924b91e76a106b7e5b5fd5c50d`.
`integrated-source-unbuilt.txt` instead identifies the restack onto the
later timed/Embed precursor. No fresh compiler was built from that restack
for this receipt. The canonical checked-in pgio output was refreshed from
the actual tested compiler, not synthesized by editing emitted Rust.
