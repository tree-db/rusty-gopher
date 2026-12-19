# Verified direct SplitSeq adapter

One targeted command matches Go 1.26.3 Linux/amd64 and Go-free native
Rust debug and release byte for byte: argument side effects keep their
order, early break and loop control work without an eager split, empty
fields survive, and an empty separator yields original UTF-8 or invalid
bytes with Go's widths. Four compiling Go controls refuse atomically
rather than guessing at grouped builtins, exposed string-to-byte
capacity and reslicing, or first-class iterator storage.

This is a reusable standard-library adapter proof, not a pass of the
unchanged Go by Example Range over Iterators chapter. That chapter's
custom iterator body remains outside this feature. The compiler's
planned and actual build both compiled package `main` only. Full
emitted Rust, raw stdout/stderr and scoped refusal receipts are included.
