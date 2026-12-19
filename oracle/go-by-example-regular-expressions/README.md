# Regular Expressions on stock-default Go and native Rust

The unchanged [Regular Expressions lesson at 0383d41e](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/regular-expressions/regular-expressions.go)
and two independent witness programs matched Go 1.26.3 Linux/amd64
stdout, stderr and exit in native Rust debug and release. The exact
compiler (source and binary identities here) built only package
`main`, and the preceding compiler refused the original unsupported
import. The original Git blob ID and raw SHA-256 are checked by the
replay script. The complete emitted Rust, exact output bytes and
comparison receipts are included.

The witnesses cover capture indexes and missing subgroups, embedded
NUL and malformed UTF-8, plus typed nil versus matched slice lengths
and nested slice lengths. Five compiling Go programs refuse
translation atomically outside the bounded graph. This adds checked
literal regexp calls, not arbitrary runtime regex portability.
No internal synthetic Go emitter unit is claimed in this replay.

Separate unchanged Maps and Values examples passed exact comparisons
on the same compiler.
