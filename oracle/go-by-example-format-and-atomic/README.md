# String Formatting and Atomic Counters in native Rust

The two unchanged examples are from
[Go by Example at 0383d41e](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421/examples).
They pass against stock Go 1.26.3 and Go-free Rust debug/release on
one exact compiler. Source IDs and hashes for both originals are in
`upstream-pins.json`. The compiler built package `main` only;
`compiler-source.txt` and `compiler.sha256` identify the tested artifact.
All generated Rust and verification receipts are included; no compiled
binaries are archived.

- **String Formatting** compares exact stdout, stderr and status,
  except that virtual addresses are replaced with consistent per-process
  slot names. The unchanged lesson and typed witness each pass eight
  native Go invocations and both Rust profiles, including alias identity,
  distinct slots and a nil pointer, byte/rune types, malformed UTF-8,
  and floating/string formatting. Only the stable normalized texts and
  SHA-256 values for raw stdout are archived, never the addresses.
  The same check passes escaped and raw Go import spellings for the
  restricted stderr form. Scoped float-metadata emission and eight
  output-free refusals pass, including escaped-import stderr rebinding.
- **Atomic Counters** uses real Rust scoped threads and sequentially
  consistent atomic operations for this bounded WaitGroup pattern.
  The unchanged `atomic-counters.go` maps to `src/ported/atomic-counters.rs`;
  its original output and zero-worker and wrapping-counter controls
  match Go exactly. Valid-Go programs outside the bounded pattern
  refuse atomically (see the proof summary). No general goroutine or
  WaitGroup model is claimed.
