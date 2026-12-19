# Verified native byte trimming

Exact compiler source 33bfb69e5837e244b725cc599b348355d97e0f9b and compiler SHA-256 fea78015c16ace02ed6ef2ba9a961c74e170fe83a59828b7528fb1b848936d20. Native replay: from repository root run ./verify-native-byte-trim.sh COMPILER NEW_DIRECTORY with Go 1.26.3 and Rust 1.93.1.

The generated program matched Go byte-for-byte for 24 named rows, hash e948a377bc1ff1becb0a89b41c591ab86c7167b79a3014cfd70de0777efaad9f, in both Go-free Rust profiles. Includes checked local predicate invocation order across malformed UTF-8, nil/empty/all-trim, slice capacity and live retained aliases. A separate runtime-only comparison mutates raw bytes inside the predicate and observes the exact Go width reread; that test does not confer compiler support for arbitrary callback mutation. The deliberate predicate mutant is detected. Dynamic cutsets and other currently unsupported cases refuse atomically.

The unchanged stock mime/quotedprintable gets past bytes.TrimRightFunc. Both production and original-test translate modes stop at reader.go:96:62 because the package passes a global variable to bytes.TrimLeft rather than a literal or named constant. Neither mode produced a crate.
