# Luno Workflow's published graph translated to Rust

The unchanged production package `github.com/luno/workflow/internal/graph`
and original module files are pinned at
[`97e3cbb22a87`](https://github.com/luno/workflow/tree/97e3cbb22a87d3573edff9b8bb0211b5c5a66a41/internal/graph),
selected tree `f6291c2f35a95a7c74ce503f9e83e54943c0c1dd`. The one
production Go file becomes one Rust counterpart. The original module declares
Go 1.24.2; the qualifying toolchain is Go 1.26.3/Linux amd64 v1, pinned heap
append profile, and Rust 1.93.1. The real module requires testify for its two
original test roots. With dependency lookup disabled those tests cannot be
loaded; they are archived unchanged but **not** claimed in native Rust.

The generally reusable check admits a stable `m[k] = append(m[k], v)` on a
translated map of ordinary scalar slices, including a direct map-valued field
on a local Go receiver. The two map places must resolve to the same local binding
and exact direct field object (if any). The keys must be the same local object
or equal Go constants, and the single appended value must be a plain local or
constant. No needed side effect may move across a map read. The previously
emitted map store and append runtime are unchanged. Different owners/keys,
rebind calls, competing traps and spreads do not enter the new check.

`./scripts/verify/verify-luno-map-self-append.sh` runs the whole unchanged production graph in
Go and Go-free native Rust debug and release, comparing all public operations
over 7,680 deterministic transitions per profile, including 2,232 reserved-node
panics and 2,020 nonempty slice growths. It exercises retained views after
append, signed boundaries, sorting, duplicate and cyclic transitions, and
observational capacity. It catches a dropped map write mutation and verifies
six atomic rejections. stdout records capture a stable checksum of each graph
and its observed aliases; no performance or original-unit-suite claim is made.
