# Correctness requalification on merged #331

Merged base: `48c836e42bc2209f42bbf79a3c2ef818eb6b4a1e`, tree `4b132eab07213025766a87388e08e9eca6e44183`. This is byte-identical to the original #331 head `ab18a46bd4f69d14f4f913b15c98a6d4fe24d1dc`; the reviewed candidate was built once after applying the byte proof to that tree. The typed emitter and receiver helper sources also matched the staged #331 source before application. Go 1.26.3 / Rust 1.93.1 on Linux amd64; exact composed compiler SHA-256 `0119e51dc1619a18db8155daf05edde44ebbca21b4aa614a76e9fd0795407c2c`.

- `go vet .` and `go test .` pass.
- `verify-jackc-pgx-store.sh` passes all **23 original** pgx tests, 4,096 wire/read rows and 61 staged-order rows per profile.
- `verify-receiver-byte-index-read.sh` matches **110,593** Go/old/new observations in Go-free debug and release (prior `a61588e1` baseline compiler vs the recomposed compiler); independently emitted store/compound fallbacks and failed effect ordering are unchanged.
- Regeneration changes just the one `Reader.Byte` scalar-read line in the full pinned pgx qualification tree, not signatures, cursor updates, error processing or names.

This is a correctness-only recheck. All paired CPU timings and allocation measurements remain those originally obtained on base `a61588e175f3cce2fb29ec57329ffb2deae94239`; there is no claim of remeasurement on #331.
