# Go by Example: Maps, unchanged unprofiled native command

The complete [upstream Maps lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/maps/maps.go)
translates as an unchanged standalone default-profile command. Go 1.26.3
Linux/amd64 v1 and Go-free Rust 1.93.1 debug/release returned the same
stdout bytes and empty stderr. The full original Go text, full generated
Rust crates, and exact outputs remain in this directory. No Go source
remained in the staging directory or generated crate during the native runs.

Two defined semantics reuse the existing map backing:

- Standard direct `maps.Equal` compares matching exact unnamed maps of
  builtin integer, bool, or string types. Nil equals empty, missing
  zero-valued keys are not present keys, and byte strings compare by
  visible bytes. Named map types, floating point, callbacks and functions
  used as values are not admitted by this adapter.
- Direct `fmt.Println` of an ordinary `map[string]int` plus supported
  scalar siblings uses BTree iteration, already ordered by raw Go string
  bytes. It captures the argument value before formatting, but reads live
  entries only after all arguments run. It claims neither arbitrary map
  formatting nor custom fmt method dispatch.

[Combined controls](controls/) cover raw-byte substrings, Nil and empty,
presence of zero-valued keys, bool and uint64, and mutation by later
arguments. The independently isolated [baseline](hint_baseline/),
[Equal-only](hint_equal_only/), and [Println-only](hint_print_only/)
controls each perform eligible `make(map[string]int,len(localSlice))` and
insert 12 distinct string keys in reverse order. The baseline retains the
HashMap-capable hint backend; either new consumer alone selects BTree
and still matches Go. No performance win or unchanged hint allocation
inside a newly admitted graph is claimed. Nine valid-Go excluded cases
refuse before producing any output directory.

The [Range regression](adjacent/range-receipt.json) checked 96 independently
legal Go/native runs and all [19 emitted files](adjacent/range-generated.sha256)
were byte-identical to the prior Range proof. The existing reserve-hint
verifier passed 5,760 exact output rows per layout/profile in its five
layouts and two Rust profiles (its disposable Cargo targets were removed
after each run; its test conditions were otherwise unchanged).

Source commit `ba2bbc82c9d105e63c0d8a7e65eb4749fa4e3405`, exact compiler
source tree `de65871494ba2ac4a5f8d30689b87ae1174085ec`, binary SHA-256
`200187e3ea4e231345df3a913483549aa0ee26438d94addbf8fd5b1137da77e6`.
The warm compiler and Go oracle preflight both planned only package main.
The actual compiler execution compiled only package main.
The verified Range base tree is
`73723c8c14f8bb08d53e35509fd0903f08324d41`, hosted at
`7fdbfb52ccc7847733a272e59f43eddd79f19aca`.

Replay:

    python3 verify-map-value-consumers.py /path/to/go2rust /path/to/pinned/gobyexample /new/evidence/dir

## Attribution

“Go by Example: Maps” is part of Go by Example by Mark McGranaghan and
Eli Bendersky, licensed under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
See the [pinned upstream license and attribution](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).
The original Go file is unmodified; the Rust crate is a generated adaptation.
