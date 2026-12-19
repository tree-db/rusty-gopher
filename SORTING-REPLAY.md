# Go by Example Sorting: direct plain slice output

The unchanged [Sorting example](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/sorting/sorting.go) is pinned at blob `f022982a69eca6e9edfcdf146becc334830602f1`. Go by Example is by Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/), as declared in the [upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). The verifier copies its original bytes and supplies a local `go.mod`. No lesson edits or package-name exceptions are used. Earlier `slices.Sort` and `slices.IsSorted` adapters already handle the actual operations in the command; this patch adds output of their slice values.

The new path is a production direct `fmt.Println` statement with ignored results, builtin scalar arguments, and one or more exact `[]int` or `[]string` arguments. The emitter stages argument values before formatting and then borrows each existing live slice window read-only. A slice header is a different value from its shared backing: a later argument may mutate the backing, but it cannot silently reorder a rebind. A sibling call therefore needs an ordinarily compiled direct package function over stable local operands, without reading an escaped header or captured local at the print site. There is no pre-call copy of the elements, lossy UTF-8 conversion, generic-interface formatting, support for defined slice/element types, or change to other `fmt` calls. Both nil and empty slices print as `[]`.

```sh
bash verify-go-by-example-sorting.sh /path/to/go2rust /path/to/pinned/examples/sorting/sorting.go
```

The verifier checks the source and output manifests, repeated deterministic Rust emission, byte-exact Go and Go-free Cargo debug/release stdout, string spaces/high bytes, integer bounds, stable header versus mutable backing, and source-order call effects. It also checks Go-valid atomic refusals for scope, result use, unsupported formatting, grouped builtins, and sibling order hazards. An optional third argument preserves generated Rust and receipts in a fresh directory.
