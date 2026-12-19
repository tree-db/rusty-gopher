> Historical heap-profile milestone. [Default-mode Slices now passes via the scoped private append proof](PRIVATE-STRING-APPEND.md#verified-default-result).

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

## Qualified behavior

The [whole unchanged Go by Example lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/slices/slices.go) matches pinned Go in Go-free Rust debug and release **only under the existing opt-in heap append profile**. The Go oracle uses `-gcflags=all=-d=variablemakethreshold=0` to match that profile. The ordinary default run still atomically refuses `append` at line 46, so this is not a default-coverage gain. The [whole generated crate](generated/go-by-example-slices-heap) is archived verbatim.

Independent default-mode tests cover the original prefix and ragged fragment excerpts, plus nil vs empty, capacity-limited views, raw bytes, a sibling write and live outer/inner aliases. The two excerpts are not whole programs from upstream. Four separate unproved patterns and the whole command in default mode remain fail-closed. The neighboring Recursion generated crate is byte-identical.

```sh
bash verify-go-by-example-slice-print.sh both+heap /path/to/go2rust /path/to/pinned/examples/slices/slices.go
```

See the [exact qualification receipt](oracle/go-by-example-slices/proof/results.json), [raw stdout and refusals](oracle/go-by-example-slices/proof/receipts), and [checksums](oracle/go-by-example-slices/proof/SHA256SUMS). The original is attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
