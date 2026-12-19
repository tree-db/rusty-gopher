# Terminal UTF-16 word append qualification

This is a plan and runnable driver, not a recorded speed result. It uses the
entire unchanged stock unicode/utf16 package, not a hand-authored encoder.

Generate two crates with the original and candidate transpilers using the exact
stock source, Go heap profile, target, and unchanged settings. Record the two
compiler digests and both language toolchain versions:

    go2rust translate --source "$(go env GOROOT)/src" --package ./unicode/utf16 \
      --stock-stdlib --append-profile go1.26.3-linux-amd64-v1-heap \
      --tests omit --postprocess none --out /fresh/crate

Before adding the driver, compare complete raw generated trees: only the three
terminal AppendRune expressions and the appended word runtime should change.
Keep the existing exact native Go reference over all 86,105 cases described
in STOCK-UTF16-REPLAY.md. Put its existing probe into the old/new scratch
crates and run Go-free debug and release before timing. Do not weaken the
checked-in golden script or claim the nine original test roots pass in Rust.

Copy main.go.in to an isolated main.go. Build once using Go 1.26.3,
Linux/amd64 v1, CGO_ENABLED=0, and:

    go build -p 1 -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0' -o /fresh/go-app main.go

Copy main.rs.in to src/bin/utf16_append_bench.rs inside both scratch Rust
exports. For each, build release with Rust 1.93.1 and Cargo offline+locked,
once with COUNT_ALLOC unset and once with COUNT_ALLOC=1 under a distinct
target directory. The timed Rust binaries have no active allocator counters.

Pin one idle allowed CPU with no competing builds/timings, then:

    python3 -I run.py GO BEFORE AFTER BEFORE_ALLOC AFTER_ALLOC OUT --cpu 0

The same-run report includes native-Go medians, emitted Rust before/after,
paired timing spread and wins, plus separately measured allocation counts
and sizes. It verifies lengths, Go-profile capacities, representative words
and retained aliases by common checksum across modes. Workloads are
preallocated BMP, surrogate and replacement; nil growth; shared growth;
clipped offset growth; and 8/256-append mixed batches from nil. Use the
existing 86,105-case oracle for exact value, capacity and alias parity.
Report batch versus individual-call units separately. Rust counts successful
allocator events including realloc; Go counts runtime mallocs. Requested
sizes are not peak live space or a claim for all Rusty Gopher.

Before timing, run the independent source-scope check with
python3 -I check-scope.py OLD_COMPILER NEW_COMPILER /fresh/scope.
It expects actual mixed one/two-writes terminal emission while a retained
local header, an int64 conversion, an unproved word-producing call, and an
isolated single-width writer stay byte-identical to baseline.

The stock input tape retains the backing on its append cases; it does not
prove the unique-full-backing route. The driver has a separate hidden-tail
check (arguments: hidden-tail 1 check) for a sole full backing with length
cap minus one and a nonzero hidden sentinel. Two-word growth must give
identical capacity, values and a zeroed spare tail. With a retained alias,
growth must also leave the old hidden sentinel unchanged. The paired runner
saves all three raw check outputs before measuring. Replay the same control
in both Rust debug and release along with the full stock oracle.
