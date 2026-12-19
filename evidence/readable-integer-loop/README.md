# Native readable integer loop bindings

The original [Go by Example For](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/for/for.go)
maps to the complete generated crate here, with direct Rust bindings and
no synthetic bound or index locals for the fresh bindings. Source labels
needed by branches are preserved; unused range labels are not printed.
The existing-variable assignment path is unchanged.

The scoped verifier compares unchanged For (13 output lines) plus a
71-line evaluation, bound, scope, and branch oracle with Go in Rust debug
and release; legacy outputs match the exact prior compiler byte-for-byte.
The 85-case scoped contract replay archived here additionally proves:
77 legacy emissions byte-identical, 7 compiler refusals unchanged, and
1 pinned Go loader refusal unchanged. The 7 readable emissions are
deterministic and preserve the native file manifest. Three explicitly
allowlisted commands ran in applicable modes and matched Go. The
intentionally modified copy of For was rejected by the comparator.
