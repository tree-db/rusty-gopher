# Original Hebi conformance case: selected two-result receive

The original source is copied without edits from
[Hebi's standalone conformance fixture](https://github.com/tamnd/hebi/blob/30455d79d47677578b444310f2ce3426d1e26353/pkg/conformance/testdata/fixtures/1080-select-recv-ok.go)
at commit `30455d79d47677578b444310f2ce3426d1e26353`. Its Git blob is
`8d0377519c87580992df9be05bcbd26a1a975722` and its SHA-256 is
`0184d2c0b740740ea0462d1cf17e05de9f4dd050edfe387b354f4e91bc0685e5`.

The accompanying MIT license is copied from the same commit and has SHA-256
`8df9b8dd06ee548233252efd1c417ae4daaea4afefaed96fdf1b440c278424be`.
The original closes an empty int channel before selecting a receive with both a
value and a status; the expected native Go stdout is `0 false\n`. The verifier
compares native Go and Go-free Rust debug/release from the same original bytes.
It also runs two separately authored, finite positive controls for a default
arm followed by closed readiness and for buffered zero versus closed zero
through both original and aliased handles. This is external conformance
evidence, not a Go official testdir or Go by Example count.
