# Unchanged Go by Example XML

The unchanged [XML lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/xml/xml.go)
and mechanical Rust adaptation are attributed to Mark McGranaghan
under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/)
as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The original and one differently named live tagged-record case match
actual stock Go 1.26.3 Linux/amd64-v1 byte for byte in Go-free Rust
1.93.1 debug and optimized opt-level 2. Controls cover stock escaping,
invalid UTF-8 and XML character replacement, signed bounds, repeated
tag paths, a live pointer update before nested marshal, automatic
formatting and decoding into a fresh record. Both use self-produced XML
bytes only. There is no claim of a general XML parser, arbitrary
decoding, reflection, filesystem, or network behavior.

Six Go-build-only unsupported cases refuse atomically; the old compiler
and unqualified explicit heap profile are separate (eight refusals).
Two native runtime unit tests passed. Complete unchanged input, typed
control source, emitted Rust, and byte-exact program stdout are included;
the test runner's trailing blank, if any, is omitted only from its own log.

With the pinned upstream tree and compiler SHA/tool identities from
provenance.json:

    python3 -I verify-closed-xml.py UPSTREAM OLD NEW NEW_SHA RECEIPT_OUT
