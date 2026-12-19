# Pinned upstream Lo: open live-slice reversal qualification

- Upstream: `samber/lo@64e89e4766791d3c22b053a1b898afb3a100043d`, the full historical `mutable` production package. Its one Go file was untouched.
- `native/`: the complete default-profile library produced by the actual CLI. A repeat translation matched all bytes, with no discovered specializations.
- `generated-integer/` and `generated-words/`: complete translations of separate Go command consumers. Both call the same public Rust generic as the translated library.
- `observations/`: Go and Go-free Rust debug/release output from the translated and independently authored external Rust consumers, the no-swap mutant output, and six exact atomic diagnostics.
- [Machine-readable provenance and qualification](QUALIFICATION.json). `SHA256SUMS` binds the checked-in evidence. The comparison of frozen outputs does not depend on timing or on compiler build paths.

Go 1.26.3/Rust 1.93.1 on Linux amd64. Eight byte-identical output comparisons; the inputs include odd and even length, offsets, clipped capacity, overlapping views, nil and empty slice distinction, and malformed raw string bytes. Removing a swap changed output without crashing, and the verifier detected the mismatch.

The original `ExampleReverse` passed its Go named-file build, but no upstream original ran natively in Rust. The two consumers are newly authored independent evidence, not upstream tests. This qualifies the production package and one reusable generic shape, not the upstream suite or arbitrary generic slice mutation.

Reproduce with `scripts/verify/verify-open-live-slice.sh GO2RUST LO_GIT_CHECKOUT NEW_RESULTS` and the pinned tools on PATH. For a site-specific read-through Go cache, set the optional `RG_LIVE_SLICE_GOCACHEPROG`; ambient `GOCACHEPROG` is not reused.
