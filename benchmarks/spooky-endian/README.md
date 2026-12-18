# Repeated endian reads in stock Go SpookyHash

The benchmark calls unchanged Hash64Seed on 32 prebuilt, varying, offset-by-one
slices, with a varying seed. It exercises the common endian read helper in
a real, unrelated library. Compare stock Go to generated Rust before/after
the helper uses one bounded slice borrow per word; the hash and its public
entry point are unchanged.

| Input bytes | Go ns | Generated before ns | After ns | Median paired after / before | Rounds faster / 12 |
|---:|---:|---:|---:|---:|---:|
|8|18.26|95.39|85.04|0.955|9|
|32|34.54|194.38|145.32|0.740|12|
|128|105.27|609.89|346.77|0.573|12|
|256|130.23|1113.61|862.76|0.745|12|
|2048|748.31|6033.56|3946.72|0.617|12|

Go remains faster; this is a partial reduction of generated code's overhead.
Allocation counts did not move: neither shared backing semantics nor the
allocation strategy are changed. The original tests and bitwise outputs
are checked outside timed regions. Full process rows, checksums, order and
environment live in recorded/. Reproduce as for
[pgx](../pgio-reads/README.md), replacing the runner with
`benchmarks/spooky-endian/run.py`; same pinned compiler/toolchains, 12
counterbalanced timing rounds + 3 allocator rounds on one CPU, 225 process
measurements. verification-plan.json separately specifies required cases.
