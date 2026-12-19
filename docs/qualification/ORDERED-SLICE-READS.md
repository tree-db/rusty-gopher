# Read-only ordered slice adapters

Direct, typed Go slices.BinarySearch and slices.IsSorted calls on unnamed
slices of supported builtin integers, strings or float64 translate to
small Rust helpers borrowing the current slice view. An import alias or
explicit type arguments do not change the actual package identity.
There is no generated Go slices implementation, copied backing array,
or new Rust dependency. Sortedness uses Rust slice window iteration;
search uses a Rust lower-bound loop over the borrowed slice. Both use
Go-compatible ordering. Stock Go source serves as conformance input for
the targeted probes, not as translated adapter dependencies.
The search captures the slice header, evaluates
the target exactly once, then opens the read borrow. A target expression
can mutate storage shared by the header before the search reads it.

Search returns the first duplicate or the insertion index and a separate
found flag. Strings compare their original bytes, including invalid UTF-8
and NUL. For float64, all NaNs precede non-NaNs and compare equal for
search purposes, and negative and positive zero compare equal. These are
Go ordering semantics, not Rust total_cmp. Nil and zero-length slices are
both empty to these read operations without changing their headers.

No new admission for defined slice or element types, float32, function
values, custom comparator callbacks, or sorting/mutating inputs. Actual
ambiguous call/trap ordering still refuses before generating a crate.
The extra check follows relevant direct calls through selected function
bodies and remains conservative for opaque and unresolved dispatch. A
separate standalone read must not change otherwise disjoint translated
ordinary helper expressions.

## Qualification
Run ./scripts/verify/verify-ordered-slice-reads.sh against Go 1.26.3 Linux/amd64 and
Rust 1.93.1. Both original tests of the in-repo fixture run in Go and
in Go-free Rust debug and release, alongside 13,110 differential
records/profile. These include raw byte strings, extreme signed and
unsigned integers, duplicates, nonzero slice offsets and capped
windows, an aliased target write, NaN payloads, both signed zeros and
infinities. Comparisons on unsorted inputs reproduce the pinned Go
implementation; they are not a new portable guarantee of its API.
Eight Go-valid control families must refuse atomically, including two
inputs whose actual Go output precedes a divide trap and one observing
dynamic string-to-byte capacity (both Go runs give 32; the unguarded
Rust gave 3). An exact
fresh string-to-byte conversion passed directly as the admitted byte-slice
argument remains a checked contents-only use; no reslice or alias gets
that proof. No speed claim is made.
The compatibility control adds a standalone read and verifies unchanged
Rust bytes for formerly accepted fixed-array indexing and counted-loop
helpers, plus matching output in both Go-free profiles. A typed graph
unit also checks function values and interface dispatch stay guarded.

The optional historical pre-feature compiler argument enables targeted
first-stop comparisons on the untouched stock packages:

| Go package | First stop before | First stop after |
| --- | --- | --- |
| sort | sort.go:186, direct slices.IsSorted | search.go:58, function-valued Search parameter |
| go/doc/comment | parse.go:263, direct slices.BinarySearch | html.go:15, embedded field |
| expvar | expvar.go:181, direct slices.BinarySearch | expvar.go:185, slices.Insert |
| testing/fstest (control) | testfs.go:78, slices.Sorted/maps.Keys | same earlier stop |

The targeted probes do not qualify a complete stock package. They are
separate from the frozen breadth panel and are not fresh blind coverage.
