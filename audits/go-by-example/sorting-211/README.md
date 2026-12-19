# Go by Example coverage: exact Rusty Gopher #211

The unchanged pinned suite is **14/85 admitted and verified by default**, up
from **6/85** on the prior #187 replay. No prior admission was lost. This is
coverage of this corpus, not a percentage of the Go language.

* **13 runnable programs:** Arrays, Base64 Encoding, Closures, File Paths,
  For, Functions, Hello World, If/Else, Methods, Multiple Return Values,
  Sorting, Values, and Variables. All exit 0 with byte-identical stdout
  and stderr versus Go. Generated Rust ran with Go absent from PATH.
* **1 test-only lesson:** Testing and Benchmarking admitted both original
  units, `TestIntMinBasic` and `TestIntMinTableDriven`. Go and Rust both
  passed. `BenchmarkIntMin` was deliberately excluded, not run.
* **71 atomic default refusals:** 70 compiler unsupported diagnostics and
  one stock Go toolchain build-constraint refusal for JSON v2. No timeouts,
  infrastructure results, partial outputs, or native mismatches.
* **Constants is separate:** the unchanged program matches stdout and
  stderr with `--allow-host-trig`. The default remains a no-output refusal
  because host `math.Sin` is not generally bit-identical to Go.
* **New since #187:** Arrays, Base64 Encoding, Closures, File Paths,
  Methods, Sorting, Testing and Benchmarking, and Values.

## Current blockers, not coverage claims

* **Pointers, line 41:** the original prints `&i`. The compiler reports
  unsupported `*int` formatting at that line, not a refusal at the
  earlier pointer mutation. An address is run-dependent, so the lesson
  was not executed and exact raw stdout is not a useful oracle for it.
* **Slices, line 18:** the first failure is slice `Println` with sibling
  nil/length comparisons. The lesson still also constructs and prints
  a genuinely ragged `[][]int` (lines 86–94); neither its runtime behavior
  nor its formatting is qualified here. A moved first error is not a pass.
* **Variadic Functions, line 13:** `fmt.Print(nums, " ")` is the first
  unmapped call. Finishing the lesson still requires verifying the exact
  non-newline spacing followed by `Println(total)`, and both the direct
  variadic calls and the `nums...` spread.

Go by Example input `0383d41ee84bd75e07cd5603944af1613477f421`; compiler
source `60bf8c93ac59e948cb8c6fef23c415f62f34fc02`, tree
`0cf79935e9c57f03e6d288ef3ea6e54c06a428d6`; compiler SHA-256
`dbea8b02e7da12e1877ab6ef4137e90c7d2f84ac20d5a37ba061f15caae621ae`.
Stock Go 1.26.3 linux/amd64 v1, Rust 1.93.1, `--postprocess none`.
Only the individually reviewed deterministic originals were executed.
See [qualification.json](qualification.json), the [full 85 admission rows](admission.jsonl),
[14 native results](native.jsonl), [test selection](test-selection.json)
and [hashes](SHA256SUMS). Go and Rust test-harness stdout formats differ;
the two root names and zero exits match.

## Later heap-profile result, not part of this count

[PR #213's Generics evidence](../../../evidence/go-by-example/generics-linked-list/README.md)
qualifies the complete unchanged lesson under the explicit
`go1.26.3-linux-amd64-v1-heap` profile. This full audit measured the
earlier #211 binary only. It did not include the linked-list implementation
or run all 85 lessons under the heap profile. Generics is not counted in 14,
and no claim is made for default coverage on the later tree.

## Reproduce without fetching or building the transpiler

From a checkout of Rusty Gopher, use a **local** Go by Example checkout
containing the pinned Git commit and the existing #211 executable:

```sh
python3 -I audits/go-by-example/sorting-211/replay.py /path/to/gobyexample /path/to/go2rust /new/scratch/audit
```

Use Go 1.26.3 and Rust 1.93.1 on Linux/amd64 and a warm Go cache. The replay
verifies the pinned Git tree and every copied blob, reuses the unchanged
[#188 audit driver](../audit.py) and source inventory, and rejects a
different compiler digest unless `--allow-different-binary` is explicit.
It needs a new scratch directory and Python assertions enabled (no
`-O` or `-OO`). Dependency downloads and inherited `GOCACHEPROG` helpers are
disabled. The pinned audit driver attempts a finite 85 admissions and
runs only the reviewed allowlist, with per-workload deadlines and cleanup
of each timed-out process group. The wrapper waits for the driver to reap
its work rather than imposing a separate timer on the driver. Constants
is the only additional, explicit run. It compares refusal diagnostics with the Go root
normalized, excludes timing and test-report stdout hashes from comparison,
and does not build or install the transpiler itself. The historical
[#188 report](../README.md) and its receipts are unchanged.
