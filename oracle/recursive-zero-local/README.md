# Address-stable lexical zero-value recursive records

A singleton local declaration `var x T` can allocate one zero-initialized
entry for a recognized recursive record. Typed uses of the exact variable
are limited to address-taking and direct implicit pointer-method calls.
Each operation clones the same arena handle, never the underlying record.
Copies, method values and closure capture of the record are refused.
Already modeled address flows may outlive the lexical binding because
the arena handle retains its owner; plain nil pointers still allocate
nothing. This does not add whole-record assignment, copy or comparison,
asynchronous captures, or arbitrary record value support.

In pinned Go 1.26.3 stock `container/ring`, unchanged `TestCornerCases`
and `TestMoveEmptyRing` join the four previously admitted original units.
All six run together in native Go and in Go-free Rust debug and release;
the other two original units remain explicitly excluded. The independent
command matches raw stdout for zero versus nil, repeated address and
implicit-method aliases, independent local allocations, returned live
pointers, and per-iteration allocations. Replacing the emitted nonnil
allocation with a nil handle triggers the original TestMoveEmptyRing.

```sh
./verify-recursive-zero-local.sh /path/to/go2rust /new/evidence-dir
```
