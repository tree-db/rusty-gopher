# Variable-shadowing repair

The reviewed first candidate allowed the range index itself as the supposed
accumulator. The repaired guard requires a distinct accumulator already live
at loop entry, with ordinary unremapped lexical names. Index-as-accumulator
keeps the prior fallback rather than updating an outer variable of the same name.

Replayed the four nested-scope lines against real Go 1.26.3 and both Rust
compilers in Go-free debug/release. The newly rejected wrappers remain byte
identical to the baseline, while an independently scoped valid accumulator
still receives the fast path. The 372 production observations and ASCII-guard
mutation test also passed again.

The full production crates for the previously paired timed workload are
byte-identical before and after this scope repair on their corresponding
lanes; the recorded timings are retained, not remeasured. The exact repaired
compiler source is ff85948910a1fec05634095597cffa5abaafff4c
(tree b6c27295798f7013ba992bf7a1b63ef9d9ea9fff).
