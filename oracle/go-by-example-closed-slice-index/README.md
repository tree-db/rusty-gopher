# Closed slice-index specialization (Go by Example)

The first generic function in the [pinned Generics lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/generics/generics.go)
now works unchanged as one declaration in a separate, closed command.
The verifier uses that exact declaration and a separately named,
structurally equivalent function with reversed equality operands.
Explicit, partial and inferred uses produce three deterministic typed
instances across five Go files. The complete, unmodified
[generated Rust crate](../../generated/go-by-example-closed-slice-index)
preserves individual file counterparts. No generic Rust export is implied.

The seven output lines match exact Go, Rust debug and Rust release bytes.
The command exercises nil and empty headers, duplicate first matches,
subviews, minimum signed integer, raw invalid UTF-8, NUL, composed and
decomposed inputs, and arguments whose left-to-right effects change the
backing array. Subview bounds checks are staged in separate statements
to respect the compiler's existing order fence. All fourteen excluded
graphs build in Go and then refuse atomically in the compiler, including
unsupported types, first-class function values, effect/order hazards,
and a matching declaration without a selected concrete direct call.

**Historical scope of this receipt: the original entire lesson did not translate.** Pinned Go runs all of
it. The compiler proceeds from the prior generic function refusal at
line 17 to the exported generic linked list at line 28. The identical
refusal was observed under default and explicit heap append profiles.
This historical slice-index receipt was not a new pass in the fixed 85-program scorecard.
The [subsequent linked-list receipt](../../evidence/go-by-example/generics-linked-list)
qualifies the entire unchanged lesson with the explicit pinned heap profile only.

Replay on Linux/amd64 with Go 1.26.3 and Rust 1.93.1:

    ./verify-closed-slice-index.sh /path/to/go2rust /path/to/pinned/generics.go

The optional third argument exports the whole crate and exact receipts
to a new directory. The [receipt](evidence.json) records identities.

## Attribution

“Go by Example: Generics” is part of Go by Example by Mark McGranaghan
and Eli Bendersky. The [pinned upstream notice](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license)
attributes copyright to Mark McGranaghan and licenses the work under
[CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
The checked-in Rust includes one declaration translated from the
lesson; no original Go source is redistributed here.
