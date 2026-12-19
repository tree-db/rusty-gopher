# Closed duration suffix scanner

Reuses the existing backing for checked immutable string subviews only
inside a proved, closed one-package suffix scanner. Other string or
capture graphs keep their original storage. SplitSeq is explicitly
excluded when it would introduce independent retention, and Rust Debug
keeps its previous visible-bytes rendering. The existing scalar return,
error text, source checks, and Go test coverage are unchanged.

Pinned unchanged xhit/go-str2duration/v2 original tests and 2,802 raw
input comparisons per native Rust profile passed before and after.
The six mixed ownership and control variants keep baseline output
byte-for-byte. A separate renamed scanner activates at compiler emission.

Same CPU 7 and corpus, release wall medians: 250ms is 37.7 ns native Go,
125.1 ns old generated Rust, 63.7 ns improved Rust (six requests to
one). 32 repeated ns components: 664 ns, 3,961 ns, 1,600 ns
(223 requests to 32). The zero fast exit had no allocations and
took 4.52 ns in Go, 5.07 ns in old Rust, and 5.51 ns in new Rust.
Exact results, paired quantiles, and separate allocations are retained.
This is a finite parser/inputs benchmark, not broad Rust-Go parity.
The Rust emitted for the final commit's benchmark targets is identical
to actual timed emitted Rust.

Rebuild raw/bench.go against the pinned xhit module; native Go 1.26.3
Linux amd64-v1, GOMAXPROCS=1, -p 1 -buildvcs=false. Build the emitted
generated/{before,after}/src/lib.rs as crate go2rust_output with Rust
1.93.1 --edition=2021 -O. Compile raw/native.rs against each rlib, then
compile separate allocation endpoints with --cfg feature="count". Use
apps/go, apps/before, apps/after, apps/before-alloc, apps/after-alloc and
run python3 -I raw/matched.py RUN_DIR CPU_ID on a quiet CPU.
