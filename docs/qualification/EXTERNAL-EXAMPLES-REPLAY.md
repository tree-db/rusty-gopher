# Ordered external Go examples

Rusty Gopher can run a supported `package name_test` example in its own
Rust test module. Expected output comes from Go's actual `Output:` comment.
The existing stdout recorder checks the ordered transcript with the same
outer whitespace trimming; the module and recorder are absent from normal
Rust builds. An example without an output comment remains documentation,
not a test. An empty output comment is a real assertion.

[The replay](../../scripts/verify/verify-external-examples.sh) runs two **unchanged Go toolchain
fixtures**, not a claim to port the `go/doc` or `cmd/go` standard packages:

- Go 1.26.3's [whole-file documentation example](../../upstream/go-external-examples/go-doc/whole_file.go).
  Its entire original file is staged under the required `whole_file_test.go`
  suffix in a tiny `foo` library. The original example prints
  `Hello, world!`; the methods whose names resemble test roots do not run.
  [Full generated Rust](../../generated/external-go-doc/).
- Go 1.26.3's [test-skip harness fixture](../../upstream/go-external-examples/cmd-go/test_skip.txt).
  The [embedded Go file](../../upstream/go-external-examples/cmd-go/skip_test.go)
  is processed byte-for-byte under its original name in a tiny `skip`
  library. Its empty-output example, two unit tests and a subtest run
  natively. [Full generated Rust](../../generated/external-go-skip/).

The only added source for those fixtures is a Go module declaration and
a one-line host library per external package. The verifier compares the
upstream bytes with the pinned toolchain, validates every source-to-Rust
mapping and file hash, regenerates both complete crates twice, and runs
debug and release without Go or the staged source files. Changing only
the example's expected comment makes both native harnesses fail.

A mixed-package control checks that the external example sees internal
test exports and that a production helper's stdout goes to the same
capture. Existing formatting, concurrency and benchmark boundaries still
apply. Unordered output comments and reachable map iteration are refused:
copying a fixed Rust map traversal cannot reproduce Go's randomized map
order, even if one Go execution happens to match the expected comment. The
check follows typed helper references, compatible full Go method sets,
and the implicit callbacks of the checked sort.Stable, io.ReadAll and
io.ReadFull adapters. A same-named method with the wrong signature or a
missing required method does not count as an interface implementation.
A deterministic sort, reader and interface Example run natively; unordered
map output reached through an actual callback still refuses. A nil or
directly empty io.ReadFull destination does not invoke Read. An otherwise
unsupported argument, format, or operation remains unsupported.

The call boundaries checked by this replay and the emitter audit are:

| Route | How it is covered |
|---|---|
| sort.Stable | Uses the lowering's exact Len/Less/Swap methods. |
| io.ReadAll and io.ReadFull | Follow Read on the actual typed first argument, including a boxed io.Reader. |
| sort.Search, slices.SortFunc and explicit callable methods | The predicate, comparator, helper or full typed method set is already visible to the AST walk. Builtin slices.Sort has no user callback. |
| ReadUvarint and SectionReader | The reader adapters admit only closed standard ByteReader/ReaderAt handles; local ReadByte or ReadAt implementations cannot be boxed. |
| Buffer.WriteTo | The supported operation requires a concrete standard buffer destination, not a user Writer. Ordinary Reader/Writer/WriteCloser methods use their explicit typed selectors. |
| fmt String/Error rendering | Only the proven total, side-effect-free Stringer and scalar-error shapes may invoke an implicit formatter method. Effectful methods are refused rather than called through fmt. |
| Local closures and defer | Their checked bodies or typed call targets are present in Go syntax. A runnable Example cannot obtain a synthetic testing.T handle. |

In a fixed 16-package stock Go trial, all nine prior external-example
gates advanced. Eight reached the separate benchmark policy; the ninth
reached an unsupported testing callback. All 16 original Go suites ran,
but none yet completes the whole Rust test-included translation. The
smallest broad next change is **explicit** non-benchmark test selection
that keeps unit tests, examples, and package initialization intact. It
should record skipped benchmark roots rather than change the default check.
