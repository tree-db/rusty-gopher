# Verified recursive record pointers

Exact combined compiler source 15307708b5b1dced26ed8cfbc6abd3d923dc1d1a and compiler SHA-256 108550fbb950d3b865d2dbf6b4ff5cde8b9979696c6244a0cb565b8e2afc1bb5 (stripped linker symbols to bound scratch). Qualification matched an independently built compiler on the same prior merged scalar main without bufio, as well as the current merged ABI guard.

The controlled scalar-backed linked record translates twice to the same Rust and matches pinned Go 1.26.3 on six byte-identical topology observations in Go-free Rust 1.93.1 debug/release: pointer identity, retained field alias, nil, relink and visibility of scalar updates. A separate lifecycle probe covers cycles, independent allocations linked and split, arena generation, temporary-child allocation, nil and final-handle teardown. The arena retains slots until the last true handle drops; this is not general Go garbage collection. Five Go-positive cases (aliases, captures, grouped builtins and dynamic capacity) refuse atomically.

The unchanged container/ring passes 15 original Go unit/example roots, but neither Rust mode translates. Its exported any payload is outside the scalar-backed recursive shape, and the original test suite uses captured callbacks; the native witness does not establish an unchanged Ring port. From repository root, run ./verify-recursive-record.sh COMPILER NEW_DIRECTORY.
