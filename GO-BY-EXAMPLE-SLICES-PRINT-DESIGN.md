# Slice printing frontier

The untouched Go by Example `examples/slices/slices.go` is pinned at
`0383d41ee84bd75e07cd5603944af1613477f421` and SHA-256
`8935053f17369f2769d93460588c725a0d44b0aa474cdf211f468681c16b3586`.

1. Lines 18 and 28: allow exact builtin `len/cap` on a proved stable,
   ordinary local slice header, nil comparisons with that header, and
   integer constant comparisons with one such header read. No optimizer,
   call-graph ordering, or capacity policy changes. Actual bounds and
   effects still go through the existing guards and emitter. The test's
   prefix command excludes the now-unused `slices` import.
2. Line 94: direct ordinary Println accepts exact `[][]int`. Reads the
   current outer and inner backing after all actual operands are staged.
   Both borrows are immutable, disjoint by storage type, and contain
   only integer rendering, never user callbacks. Supports nil/empty,
   ragged rows, duplicates/overlapping views and retained shared backing.
   The test separately extracts the unchanged original final fragment,
   plus uses independent alias/overwrite and raw output controls.
3. The unchanged whole program's default path is expected to stop at
   ordinary append at line 46. No default admission or allocation claim.
   `both+heap` separately attempts the original under Go1.26.3's existing
   explicit heap-append profile. It does not change the default audit.

No build or replay is claimed by this design. When authorized, run
`./verify-go-by-example-slice-print.sh {headers|both|both+heap} COMPILER PINNED_SLICES_GO [OUTPUT]`.
