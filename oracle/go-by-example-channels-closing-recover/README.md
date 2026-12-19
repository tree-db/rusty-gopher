# Three Go by Example originals on one compiler

Unchanged Channels, Closing Channels, and Recover from
[Go by Example at 0383d41e](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421/examples)
passed the stock Go 1.26.3 Linux/amd64 oracle and Go-free native Rust
debug/release on the exact compiler recorded here. All three original
files match their pinned Git blob IDs and raw SHA-256 values. The
compiler's planned and actual Go build compiled only package `main`.

- **Channels** sends one message through a real Rust scoped worker and
  a synchronous channel. Exact stdout, stderr, and exit match Go.
- **Closing Channels** verifies the event multiset and actual causal
  send/receive order, not the scheduling order of independent prints.
  It passed 12 stock-Go replays and both Rust builds. A companion
  changes both data and ACK buffering and passes the same check on
  12 more Go replays and both Rust builds.
- **Recover** verifies exact stdout, stderr, and exit for the
  unchanged caught-string case and three additional panic/recover
  controls; three valid Go programs correctly refuse translation
  without output.

The four previously supported FIFO lessons still pass. The full
Channels verifier admits eleven programs including its controls and
refuses fifteen Go-build-valid scope negatives. All emitted Rust and
the oracle receipts are included. The only post-build harness edit
labels the alternative Closing control by the causal check it already
used; no test logic or compiler source changed.
