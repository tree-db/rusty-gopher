# Closed slices.SortFunc sites

The unchanged Go by Example Sorting by Functions lesson is pinned to
mmcgrana/gobyexample 0383d41ee84bd75e07cd5603944af1613477f421. It is the only
lesson in this cohort that calls SortFunc or SortSlice. Sorting and
IsSorted already have their own scope and evidence.

Stage the Go slice header before using a short borrow of the same
compiled local Rust closure as FnMut. Use the existing checked closure
capture and ownership rules. A synchronous authenticated stock SortFunc
statement does not make the comparator a general function value. No
scope is added for escape, rebinding, a comparator captured by an
additional local closure, unknown parameters, generic callback ABI, or
arbitrary runtime call dispatch. The additional closure is a typed
refusal: its longer-lived borrow could conflict with SortFunc's short
mutable borrow, even though the same Go program runs normally.

The exact Go 1.26.3 Linux/amd64 pdqSort runtime remains byte-unchanged.
Both input records are loaded before each actual callback and no
backing-store borrow crosses it. Full unstable order, ties, comparator
order, and effects are checked against Go, not a stable-sort substitute.
A typed slice of an ordinary flat method-free lexical value record has
a block-local Rust struct and direct unary stdout matching Go's default
record value display. Retain the graph trap, grouped builtin, and byte
capacity guards. Alias-aware swaps preserve the visible window.

The single paired replay checks the actual original under default Go,
a wider >50-row tie-heavy callback trace (including aliased in-progress
reads, repeated use and a direct call of the same comparator, raw
strings, and nil/singleton cases), and five Go-valid atomic refusals.
It repeats the emitted Rust tree, verifies that the SortFunc profile
query mirrors selected package loading under an explicit outer Go
workspace, and removes Go sources/tools before Rust debug/release runs. This source stage has not been compiled.
