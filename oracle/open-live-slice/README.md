# Open live-slice generics: pinned lo/mutable

The production witness is the entire one-file `github.com/samber/lo/mutable`
package at `64e89e4766791d3c22b053a1b898afb3a100043d` (historical upstream
commit before a separate Shuffle facility was added). The original source is
loaded unchanged from the exact Git object. No Rust dependencies beyond the
emitted crate. The emitted API is a single reusable public Rust function
generic in the element, independent of observed call sites or input types.

The typed recognizer admits an exported free function with linked
`T any, S ~[]T`, one by-value slice, no results, and a fully checked,
bounded, in-place mirror-swap body. It does not certify arbitrary generic
mutation. Initial direct Go calls require supported builtin scalar elements
and an already-represented slice header (plain or selected package-level
nominal slice). The Rust function uses the same slice backing and its
visible offset/length, never snapshots the data or reaches into spare
capacity. No callbacks, element clones on the mutation path, header
normalization, captured state, or function values.

`scripts/verify/verify-open-live-slice.sh GO2RUST LO_GIT_CHECKOUT NEW_RESULTS`
checks two fresh emissions and compares two unchanged qualification clients
against both generated Rust commands and a separate Rust consumer crate's use of the
generic export. Inputs exercise even/odd length, overlapping views, clipped
capacity, nil versus empty, shared updates, raw string bytes, and untouched
outer guards; a no-swap mutant must produce a different complete output.
The clients in this directory are independent controls, not upstream tests.

The checked-in qualification contains three complete generated crates and eight byte-exact Go/Rust comparisons (two consumers × two Rust profiles × translated or direct use of the Rust API). It also checks six fail-closed cases. See [archive and receipt](../../evidence/lo-open-live-slice/README.md).

The original ExampleReverse is checked **only with Go** via the actual
named-file test build as a separate oracle. No Rust result for it, no
complete upstream test-suite claim, and no reinterpretation of file or root
selection. Normal examples mode retains package-init dependencies on
Testify from the untargeted unit file; its own unchanged companion file also
has exported generic Fill (a different signature) and uses captured
`fmt.Printf("%v", []int)` (a separate formatting gap). None is silently
deleted or faked to count an original root.
