# Native Reader to ByteReader capability replay

Source compiler `27272689e24f017aacfda1f2985c927dbe1eadce` (tree
`44bd92cf72e0790c096efb767f4ba14278dc6b48`), binary SHA256
`6f8e874c6a2dfe356dd74181ff8ad53100ea525f3deff268467547918fb6e895`.
Run `bash verify-reader-byte-capability.sh COMPILER FRESH_OUTPUT` with
Go 1.26.3 and Rust 1.93.1 (Linux amd64 pinned heap profile).

This complete generated crate is an independent synthetic capability oracle,
not a port of original LZW/Bzip2 production. The exact original package
probes advance beyond the previously refused stored ByteReader field, but
LZW still refuses its real method function field (reader.go:52) and Bzip2
still refuses its unsigned pointer field shift (bit_reader.go:46).
The verifier's optional `--stock` mode is an exact named-file follow-up
target and is **not** a pass with this compiler.

Eight observations matched Go in Go-free Rust debug/release, covering zero
progress, short changing reads, partial+EOF, callback precedence, live
aliases of bytes/Buffer/string/buffered readers, existing buffer identity,
and typed nil vs nil interface. A callback mutation visibly corrupts the
capable route without changing the fallback and two valid-Go graphs
(single-result assertion and retaining a non-leaf callback) still refuse
atomically.
