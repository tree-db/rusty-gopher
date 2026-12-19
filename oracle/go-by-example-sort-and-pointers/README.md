# Go by Example: Sorting by Functions and Pointers

One Go 1.26.3 Linux/amd64 compiler build (compiler package `main` only)
qualified both original [Go by Example lessons at 0383d41e](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421/examples),
on the default profile. See the compiler source and binary identities
in this directory. The complete emitted Rust, receipts, and targeted
negative diagnostics are checked in.

- Sorting by Functions matches exact stdout, stderr and exit with
  Go-free Rust debug and release. Its 72-record seam/control checks 364
  actual comparator calls, including IDs and live observations as the
  slice moves. Five valid-Go controls refuse without publishing a crate.
- Pointers validates exact text except virtual addresses, together with
  the address equality and distinctness that the Go program exposes.
  Two programs, the unchanged lesson and an identity/nil witness, each
  passed eight Go runs and Rust debug/release. 3 Go-build-only
  negatives also refuse atomically. No address value is compared across
  processes. The archived transcript substitutes consistent per-run
  slot names only after the unmodified transcript passes its shape
  check; SHA-256 values for those raw originals are retained, not the
  virtual addresses themselves.
