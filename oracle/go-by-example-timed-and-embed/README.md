# Three unchanged Go by Example lessons in native Rust

One exact default-profile compiler translates stock Go 1.26.3 on
Linux/amd64 to native Rust debug and release. The original paths and
input byte/blob hashes are in `upstream-pins.json`. The emitted Rust and
per-case receipts are included; no binaries or private directories are
archived.

- **WaitGroups**: four Go runs and two per Rust profile each report all
  five workers exactly once starting and finishing, with each worker's
  own start before its finish. Other order is intentionally unconstrained.
- **Channel Synchronization**: four Go and two per Rust profile expose
  `working...` while the worker still runs, then the exact `done` line
  continuation. Both timed lessons were checked for a real one-second
  delay (0.98 s tolerance), not performance parity. Valid original-file
  basenames map file-for-file to the generated Rust. Four other timed
  controls were built with Go and refused without creating Rust output.
- **Embed Directive**: the unchanged program and its three unchanged
  assets, plus an independent malformed-byte synthetic asset case,
  match stderr byte-for-byte in Go and both Rust profiles. Four
  unsupported input patterns refuse without creating Rust output.

The single `GOCOMPILEDEBUG` mutation is explicitly recorded as **not
run** here: it changes standard-library cache keys, which are outside
this bounded stock run. The verifier includes it by default; this
replay opted out specifically. The alternative language flag case was
run after its compiler dry plan proved only package `main` was needed.
