# Stock path.Clean already-owned dot return

Reuses the canonical one-byte input only at the existing late dot-return
branch. Clipped ranges and larger backing retain the original literal
fallback. No string layout change, no Rust TestCleanMallocs parity claim.

Same CPU and owned-dot input: 7.79 ns native Go, 35.43 ns old generated
Rust, 14.13 ns new generated Rust. Rust separately dropped from two
allocations to zero. See controls and paired spread in raw/summary.json.

18 balanced rounds, six shapes, independent allocations. Go 1.26.3
uses -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 (no
-trimpath); native Rust 1.93.1 uses edition 2021 and -O. The standalone
emitter reproduces the exact timed candidate Rust bytes. The 8,270-case differential
matched native Go and both optimized Rust endpoints. Native owned/offset
dot and raw controls passed. Stock Go and Rust in debug and release passed
the 16 semantic tests and the separately selected eight Examples. Go alone also ran
TestCleanMallocs.

Compile the two emitted src/lib.rs files as crate go2rust_output,
crate type rlib. Compile native-rust.rs twice for each with that
rlib, one build using --cfg 'feature="count-alloc"' and one without.
Do not enable the historic literal arm. Use app names apps/go,
apps/before, apps/before-alloc, apps/after, apps/after-alloc. Match
check mode to expected/differential.txt before using run-paired.py.
