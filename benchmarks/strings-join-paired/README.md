# Paired `strings.Join` / stock `quoted.Flag.String` benchmark

Source-only harness. No results are asserted here. Run it with the *already
verified* exact adjacent Rusty Gopher compilers: before from the same source
stack without the Join change and after with only the approved Join change.
Do not substitute an unrelated hosted main, a hand-patched generated kernel,
or an old tracked snapshot.

```sh
python3 -I benchmarks/strings-join-paired/run.py \
  --before /absolute/before-go2rust --before-sha256 OLD_COMPILER_SHA256 \
  --after /absolute/after-go2rust --after-sha256 NEW_COMPILER_SHA256 \
  --cpu 7 --out /fresh/tmp/output
```

Go 1.26.3 linux/amd64/v1, Rust 1.93.1 x86_64-unknown-linux-gnu.
`--cpu` must be in the process's allowed affinity. Use an otherwise quiet
physical core; the runner records the governor without trying to change it
or claiming exclusive access. Default is 18 rounds each for time and
allocations, every permutation of Go/old/new repeated three times. Workload
order rotates. `--rounds` can increase in multiples of six; `--scale` changes
calls per timing sample, not the input sizes, and lower scales are smoke runs,
not representative benchmarks. The build runs offline. Pass the optional
`--go-cache-prog` explicitly only to reuse an approved local cache helper; an
inherited helper is ignored. No change to the generated implementation is
allowed (only a driver bin and a Cargo feature are added to the copied crate).
The harness refuses unless exactly the two expected runtime-helper files are
the *only places where generated source or manifests can differ*; the
`go_std.rs` Join adapter must differ and `go_string.rs` may differ by ABI.

## Workloads and scope

- The raw benchmark calls real Go stdlib `strings.Join` via a frozen, one-line
  Go package wrapper. Each Rust compiler translates that same wrapper
  with the normal stock adapter, under the qualified Go heap profile. A
  separate `Trim` export selects the shared-string ABI; it is never timed.
- Separate cases: nil, nonnil empty, one offset-view member, two tiny strings,
  eight empty/nonempty strings and separators, eight malformed/Unicode/NUL
  byte strings in a bounded nonzero-start view, and 64 short or 64 long
  pieces with spare backing capacity. The offset and capacity sentinels do
  not appear in outputs.
- The Flag benchmark calls actual Go `(*quoted.Flag).String` and the exact
  emitted method from unchanged stock `cmd/internal/quoted/quoted.go`
  (pinned). External-linker-style flags include spaces, realistic long
  search paths, single/double quoted flags, and raw bytes. Early and late
  fallback have identical multiset/byte volume with the first mixed-quote
  argument moved from first to last. Successful quote changes the two
  troublesome quote bytes but keeps widths and count. All three are
  different rows; never average them or label all Flag calls fallback.
- These are single-threaded prebuilt-input microbenchmarks, not end-to-end
  transpiler or command-line flag parsing benchmarks. Inputs, offset/view
  construction, and one warm pass are outside the in-driver timer. The
  current stable quoted ABI may copy prebuilt byte views; that preparation
  is outside measurement and does not make its inner Join path the same
  implementation as the separately reported raw wrapper. Stratify by case.

## Validation and receipts

The Python tape generator computes the expected exact bytes independently.
Each uninstrumented binary must match the canonical output and actual Go or
translated quote/fallback branch classification for each of the 16 records
of every case, with empty stderr, before any timed sample is admitted. Each
measurement repeats these exact inputs and verifies a checksum based on
length and first/middle/last output bytes. It does not time a full-output hash.
Pin the Go/Rust/compiler build versions and archive the binary, tape,
expected-output, emitted module, and driver SHA-256 receipts. Staged Go files
are removed before offline Rust builds; executable runs use an empty PATH/HOME
and an empty working directory.

Allocation measurements use distinct binaries, Go `runtime.ReadMemStats`
and Rust's forwarding global allocator observer. Both must see zero events
and bytes for the immutable header clone/control, and exactly 128 allocation
events for the known 13-byte heap control. Rust must see exactly 1664
requested bytes; Go may report allocator rounding. Rust realloc accounting
uses the full new requested size, while Go TotalAlloc counts allocator-rounded
bytes; do not frame those bytes as equal memory units or resident usage.
Go disables GC **only** for bounded allocation measurements, not timing.
Small Go and Rust output ownership differences are part of shipped API cost.

Use `raw.csv` for all sample times/events/bytes/checksums and order,
`summary.json` for per-shape medians/IQR/ranges and paired ratios,
`environment.json` for exact setup and source identity, and
`allocator-controls.json` for observer controls. `validated.json` seals these
only after all checks succeed. Process child CPU time includes startup,
parsing, prewarm and stdout, unlike in-driver wall time; do not compare them
as if they covered the same interval. Report Go, old Rust, and new Rust side
by side, including no-win rows. No timing-based merge gate.
