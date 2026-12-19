# Private integral snapshot closures

A narrowly typed, direct-only local closure copies the current source
integer row into independent storage on each call and appends it with
a short mutable borrow of the private collection. A non-nil empty row
remains non-nil. Only audited call sites referencing the original
captures and no observable outer capacity qualify.

Go and native Rust debug and optimized output agree for repeated live
source changes, subsequent mutation independence, non-nil empty rows,
ordinary internal shadowing after a call, and multiple outer capacity
growths. Six Go-valid negative inputs refuse atomically. Replay the
original native verifier with the exact compiler named in receipt.json.

This also advances the untouched pinned kylelemons/godebug/diff
production and native test attempt from diff.go:92 to the next
unimplemented case at diff.go:177. Neither whole package profile
is claimed yet. Its unchanged TestDiff and ExampleDiff pass in Go.
