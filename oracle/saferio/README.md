# Independent `internal/saferio` qualification

The real Go 1.26.3 source and tests are checked in byte-for-byte under
`upstream/go-saferio/`. The compiled Rust is checked in under
`generated/saferio/`, with no handwritten replacements for either input.
Run `bash verify-saferio.sh` from the compiler root:

1. Pin both upstream file hashes against the installed Go 1.26.3
   Linux/amd64 v1 SDK. Go's heap-profile behavior is selected explicitly.
2. Run the original Go tests and regenerate the Rust crate twice. Compare
   all generated paths/roles/hashes and require exactly both counterpart files.
3. Replay 6,644 independent API cases and 267 cases for a separately compiled
   Go ABI-layout fixture. Build Rust with no Go on PATH and run the binaries
   with an empty environment from a clean working directory, in both profiles.
4. Run all three unmodified test roots and prove all 14 subtest bodies execute
   via matched visitation markers in a separate intentionally failing copy.
   Verify the oracle catches deliberately discarded buffer writes and an
   unrelated error mistakenly treated as the `io.EOF` sentinel.

The API corpus covers exact output or per-byte large-read validation, nil vs
empty, lengths/capacities, error identity and error text, caller-buffer writes
and truncation, partial `n+error` handling, multi-chunk reads, cursor aliasing,
offset wrapping/saturation, typed-nil readers vs nil interfaces, and invalid
size fail-before-read behavior. The independent Go driver uses the unchanged
SDK's `bytes.Reader`, `io.SectionReader` and `io.ReadFull`. Its scripted readers
are independent of how those calls are lowered; the Rust driver uses only the
Rust crate's emitted API for those behaviors. Both deliberately test a new
error named "EOF" instead of using the actual sentinel.

The extra ABI fixture calls the original generic `SliceCap` on 19 concrete
Go layouts, including empty and padded structs, a trailing zero-size field,
zero-length and ordinary arrays, and string/slice/pointer/complex descriptors.
It is compiled in a separate crate and changes neither stock file nor the
checked-in two-file translation. These are finite tests, not a claim that
arbitrary Go interfaces, generic bodies or unsafe operations now work.
