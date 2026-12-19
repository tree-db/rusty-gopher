# Go by Example: six stock-default lessons, one compiler

The exact combined compiler source and tree are listed in
`compiled-source.txt`. Both the planned and actual compiler invocation
built only the compiler's package `main` against the verified warm Go
cache. The same executable (see `compiler.sha256`) then qualified all
six unchanged upstream lessons at the default profile:

- Interfaces and Struct Embedding, with an additional value snapshot,
  typed assertion, and raw-byte control, and five output-free refusals
  established against compiling, running Go inputs.
- Channel Buffering, Channel Directions, Range over Channels, and
  Non-Blocking Channel Operations, with three additional FIFO/alias/
  readiness controls and eleven atomic refusals of Go-build-valid inputs.
  This is bounded, single-threaded channel behavior, not goroutine support.

Each output matched Go in both native Rust debug and release with Go
absent from the native tool path. The original inputs are from
[Go by Example, 0383d41e](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421/examples).
Their checked provenance, all admitted emitted Rust files, comparison
outputs, and localized negative receipts are included. The original
Inputs themselves aren't needed after translation. Neighbor checks
replayed unchanged Enums, Arrays, and Maps and passed.

The harness-only follow-up omits an unused import in an assertion refusal
and accepts the normal one-bin Rust layout without a library target.
Neither fix changes the executable or widens admission.
