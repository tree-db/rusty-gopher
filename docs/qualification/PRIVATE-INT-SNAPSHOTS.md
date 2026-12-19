# Short-borrow private integer snapshots

The default compiler may lower a zero-argument local closure with exactly
these three typed statements: make a fresh `[]int` of the current source
length, copy the current source, and append the row to an earlier fresh
`[][]int`. Each retained call must discard the result in a direct
standalone statement without either capture shadowed. The audited outer
header must come from `make([][]int, 0, constant)` and may only be used
elsewhere to read a single row header into a new local. Address taking,
outer views or stores, arbitrary nested closures, goroutines, defers and
goto are outside this proof. The explicit heap profile is unchanged.

There is no persistent Rust closure borrow: at each call the generated
helper snapshots the currently visible source values into a fresh separate
backing (including a non-nil empty slice) and then updates the exclusive
outer header. Its spare capacity is deliberately not observable. The
unmodified `kylelemons/godebug/diff` source contains this pattern, but
this packet alone does not qualify the package or its original tests.

    python3 -I scripts/verify/verify-private-int-snapshots.py EXISTING_COMPILER NEW_EVIDENCE

The replay exercises four rows with an initial capacity of one, source
mutations between capture calls, independent row writes, a later same-name
local outside all call scopes, and non-nil empty rows. Both Rust profiles
use no Go after the original source and Go executable are removed. Six
valid Go variants must refuse atomically before a crate is written.
