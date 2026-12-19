# Clear an existing Go slice in place

The typed predeclared `clear(s)` evaluates its sole slice expression once.
Rust resets `len(s)` existing backing elements to their Go zero values,
without replacing the slice header or zeroing capacity-only elements.
Other views of the same backing therefore see the writes. A nil or
non-nil empty slice is unchanged. Live pointers to supported named slice
headers and addressable local array views retain their existing semantics.
Clearing a nested slice element replaces that header with nil; it does not
mutate data still reachable by another slice header.

Only existing slice and element representations are used. This does not
add arbitrary `[]*T`, mutable global tables, or unchecked observable
string-to-byte conversion capacity. Map `clear` and an ordinary function
named `clear` retain their prior lowering.

`./scripts/verify/verify-slice-clear.sh` compares independent expected results, Go, and
Go-free Rust debug/release for 256 windows and six typed controls. It checks
full backing bytes beyond the view, length and capacity, nil handling,
shared live pointers and nested backing, strings and both float widths,
and effects before a failing bound. It detects a mutant that clears up to
capacity and checks four fail-closed cases.

In untouched TreeDB RaBitQ and BRQ, this advances the compiler to the
indexed `|=` update after `clear`; neither package emits a complete crate
yet. The pinned [Go compiler regression](https://github.com/golang/go/blob/go1.26.3/test/clear.go)
also advances past slice clear to its separate NaN-map-key case. No NaN-map
handling or complete upstream test translation is claimed by this step.
