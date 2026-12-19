# Direct, proved ordinary io.Copy

Direct stock Go 1.26.3 `io.Copy(dst,src)` implements the same buffered loop
as `io.CopyBuffer(dst,src,nil)` after proving that the source does not
offer `WriterTo` and the destination does not offer `ReaderFrom`. This
adapter reuses the existing checked stream endpoints, optional-method
masking proof, and live backing and error semantics of that loop. It
does not treat an opaque io.Reader/io.Writer as knowing its dynamic
method set. `LimitedReader` is outside this scope: it can change the
implicit scratch size. No file or process adapters are involved.

Run `./scripts/verify/verify-plain-io-copy.sh COMPILER FRESH_OUTPUT` with pinned Go
1.26.3/linux-amd64 and Rust 1.93.1. Compare 32 output rows in each Go-free
Rust profile, including the implicit scratch length/capacity visible
to callbacks, partial and invalid writes, identical-message non-EOF
errors, deliberate masking of two real optional methods, and a proved
direct interface constructor. The scratch-size mutant must change
the observed capacity. Unsafe intersections refuse before emitting
a crate. `./scripts/verify/verify-copybuffer.sh COMPILER` remains the separate
regression test for explicit scratch and the empty-buffer panic.

This is one prerequisite for the unchanged stock `mime/quotedprintable`
`TestReader`; its entire source and retained siblings still have separate
test selection, initialization and interface-row requirements. No original
tests of that package are claimed by this adapter.
