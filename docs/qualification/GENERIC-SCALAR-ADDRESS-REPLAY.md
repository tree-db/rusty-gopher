# Exported generic fresh scalar pointers

Rusty Gopher now translates the whole unchanged
[gookit/goutil/x/ptr](https://github.com/gookit/goutil/tree/571c72f9d53c355762a11b764d3a9befbca8fe9b/x/ptr)
selected package, including its two original tests. The Go body
`func Of[T any](v T) *T { return &v }` copies one scalar into a fresh
escaping slot. The compiler proves the complete direct return of the typed
parameter's address, not a function name or an expected return type. It
generates a real exported Rust generic constructor using the existing
`Ptr<T>` runtime and a sealed scalar set. Even a production-only crate
with no selected callers retains the API. Typed direct calls to that
function work both within its package and through an ordinary selected
package import, with inferred or explicit concrete primitive types.

Both newly admitted graph forms also enable the existing dynamic
`string`-to-byte-slice capacity guard. An immediate pointer dereference or
formatting expression does not bypass it: a reslice exposing converted
storage's spare capacity is refused before emission, while direct
contents-only conversions such as `len([]byte(s))` still work.

This does not admit exported container generics, generic method receivers,
arbitrary address-taking, constrained exported generics, first-class generic
function values, defined scalar types, or generic returns of aggregate/slice
pointers. The selected types are builtin bool, byte string, binary64 and
ordinary bounded integers already supported as scalar pointer targets; not
binary32 or uintptr. Neither TreeDB COW nor its full memtable is made runnable.

The original tests include failure-only bare `%v` on a builtin scalar
pointer. The narrowly scoped typed `testing.T.Fatalf` diagnostic prints
`<nil>` or the live process-local address of the actual Rust slot. The test
checks address shape, equal aliases and distinct simultaneously live slots;
it **does not** compare virtual address values across processes or claim
reproducible raw addresses. General pointer formatting is unchanged.

Run `./scripts/verify/verify-generic-scalar-address.sh` with Go 1.26.3 Linux/amd64 v1 and
Rust 1.93.1. It checks the original Git blob inventory, complete Go/Rust file
map and deterministic output; original test identities; production-only
Rust build; independent cross-package Go/Rust single-evaluation and
alias/fresh-cell oracle; the forced diagnostic; and a no-allocation mutant
which the original unit catches. Both native test and oracle profiles run
without Go on PATH. No performance equivalence is claimed.

Run `./scripts/verify/verify-generic-scalar-address-guards.sh` to fault-inject a dangling
archive destination, a directory created at the final rename, and a worker
returning the right refusal text with the wrong exit code.
