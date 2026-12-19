# Transparent aliases for plain named records

A Go `type Alias = Record` is not a new type. For an admitted flat,
non-generic named record, the Rust output keeps the public alias while
using the same type, fields, methods, and pointer slot as the original
name. It emits no alias wrapper, extra copy, or extra allocation.
An exact identity conversion to that alias does not run a conversion.
An alias of an anonymous type, an unsupported record, or a generic type
still fails before any output crate is published.

```sh
bash scripts/verify/verify-plain-type-alias.sh
```

The pinned Go 1.26.3 verifier copies the entire unchanged [Go type-checker
regression for issue #26390](https://github.com/golang/go/blob/go1.26.3/src/internal/types/testdata/fixedbugs/issue26390.go)
into a module wrapper. The original record-alias pointer return builds in
Go, and its generated counterpart builds in native Rust debug and release.
This official Go regression has no runtime assertions: its pass is a
compilation check, not an additional executed test.

A separate two-package test exercises public re-exports and chained aliases,
typed zeroes, literals, equality, method dispatch (including a pointer method
declared on an alias), and a copied value that remains independent after an
alias receives a mutation. The two original fixture units pass in Go and in
Go-free Rust debug and release. Both native profiles match all 4,096 independent
multi-field observations. The default Go type-checker mode and explicit
`GODEBUG=gotypesalias=1` give byte-identical output. If an alias declaration is present in the
checked graph, the CLI rejects `gotypesalias=0` with an actionable diagnostic
before type checking it; it does not change the environment. A graph
without Go alias declarations is unaffected. The flat slice and value
receiver cases use the canonical record at typed gates. Five independently
compiled Go witnesses must still be refused atomically in the qualified
profile, including one scope control for aliases as generic-record type
arguments. Another observes a side effect before a divide trap in Go,
so it cannot silently
inherit Rust's different unsequenced operand behavior.

## TreeDB checkpoint

At TreeDB `22da88099fea4148bbf2580222b52508132bce8b`, both
`engine/page` and `internal/mvccadmission` formerly stopped on
`engine/page/child_ref.go:37:6`, the actual declaration
`type LeafLogPtr = LogRecordRef`. They now reach the existing checked-order
guard at `child_ref.go:76:48`: the multi-field decoder mixes endian calls
with several potentially trapping slice operands. This does not claim either
package translates. A local diagnostic-only probe that bypassed just those
four slice sites reached the next independent gate,
`engine/page/durable_meta_v1.go:5:2` (`crypto/sha256`), rather than producing
either package. No endian exception or crypto adapter is installed by
this change.
