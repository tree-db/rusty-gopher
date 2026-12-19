# Stock Go UTF-16 production replay

This is the original Go 1.26.3 Linux/amd64 v1 unicode/utf16 package, not a handwritten codec. All seven exported functions and the private decode helper are generated from the complete, unmodified utf16.go into one Rust counterpart. The generated Cargo project runs without Go or an LLM.

Run `./scripts/verify/verify-stock-utf16.sh` from a checkout with Go 1.26.3 and Rust 1.93.1 on PATH. An optional argument supplies a built Rusty Gopher compiler. Set `STOCK_UTF16_ARCHIVE` to keep full generated Rust and receipts. The verifier regenerates twice and checks the archived source byte for byte.

The pinned heap profile compares ordinary Go with `-gcflags=all=-d=variablemakethreshold=0`. This qualifies observable slice length/capacity and alias behavior for this profile; it is not an allocation-count or speed claim. The production source SHA-256 is `6b8b3037015f41351d4a323513b57b8ac90caa69f69be31eaf02ca2a4632d0cd`.

The Go oracle and the Go-free Rust debug and release executables agree on exactly 86,105 records per profile:

| Cases | Count | What is checked |
|---|---:|---|
| Scalar rune | 73,753 | IsSurrogate, RuneLen, EncodeRune across all 65,536 BMP inputs, supplementary code points, and invalid signed inputs |
| Surrogate pair | 8,817 | DecodeRune on valid pairs and malformed values on either side of each surrogate boundary |
| Encode and Decode | 110 | Nil/empty slices, invalid replacements, exact values and capacities across the 64-rune decode growth boundary |
| AppendRune | 3,425 | Nonzero offsets, capped windows, nil and empty cases, spare capacity vs growth, raw backing values, and alias propagation |

The reference transcript SHA-256 is `19c679673d9d6ab493fa0910e560174efc45d598ded698a8c90113cebc064715`. A wrong replacement-rune mutant is detected on malformed input.

All nine unchanged original unit tests pass in Go, including Go's own allocation assertion. Rusty Gopher does not yet replay those files. The untouched `--tests include` reaches the explicit benchmark policy at `BenchmarkDecodeValidASCII`; `--tests unit-examples` then refuses the `internal/testenv` import in `utf16_test.go:8`. In particular, Go's `testing.AllocsPerRun` result is not claimed for Rust. This work adds a stock production package and evidence, not a new Go language feature.
