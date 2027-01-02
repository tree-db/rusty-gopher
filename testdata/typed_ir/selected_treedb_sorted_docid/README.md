# Selected TreeDB SortedDocIDSet parity fixture

This fixture preserves the contiguous declarations at lines 61–147 of
`collections/indexed_row_query.go` from TreeDB revision
`aaa0cb37b027b9ab7d8d1cc6106a349b8e8f8a30` (tree
`22990a8287040901376840e01200799d6416ad04`).
The whole donor is 80,301 bytes, SHA-256
`780339e1bd42b45f7630909212d2759cc7f0b9a0180cf019478831d3416f7e34`,
Git blob `9e35242e7190355711a16c10d6dc81caa79a73e9`.
Only a package-main shell and the donor's actual bytes/sort imports
are added to those unchanged declarations. The driver is authored
for valid binary ID sets; it is not the complete collections package.
The original donor's LICENSE is retained unchanged.

The native observation from Go 1.26.3 linux/amd64 exited zero with
empty stdout and exactly 957 bytes of stderr (76 rows; SHA-256
`956857e853c03ddf55f839d8f743c0d9a34fca24561383a918a7fbc0d42e7c30`).
The driver observes sorted deduplication, empty and duplicate IDs,
binary ordering, AND intersections, OR unions and preservation of
copied outer slice descriptors after input reassignment.

An independent later ordinary typed-IR source qualification used
the exact frozen native observation, not a native replay, on
compiler parent `f07a9d7949e3eaa9ea752695af91fe494c7a4450`, private
candidate tree `de6e7edb304d9a54f65aebc285fd7a35b59c6575`.
The default and readable layouts each emitted 23 files (16 Rust).
The exact source-pair archive was 150,038 bytes, SHA-256
`c7182391facb29872693929be1fa28de4ec1e4b929f2ef983faf196b7ad9bb79`
(55 regular files and 9 directories). All four retained Go-free Rust
debug/release modes matched the full native stream with zero exit
status and empty stdout. Each actual Cargo dep-info included all 16
Rust source files and both actual mapped Go counterparts.

The ordinary CLI parity test is a durable regression specification
for later qualified fresh CI on the relevant compiler support.
It uses default ordinary profiles; it verifies the two inline
sampled sort sites, bounded intersection append and scanned union
spread growth in the actual generated counterparts. The evidence
above is a historical selected-source observation, not universal
coverage of TreeDB collections or a performance claim.
