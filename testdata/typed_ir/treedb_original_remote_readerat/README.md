# Original TreeDB remoteReaderAt method differential

This is a reduced ordinary command fixture, not a TreeDB checkout or database.
The original declaration is preserved byte-for-byte from
[readonly/vlog.go](https://github.com/tree-db/treedb/blob/2981ed978647a4c197912596e2581eec663cd9fd/readonly/vlog.go)
at revision `2981ed978647a4c197912596e2581eec663cd9fd`, bytes
`[2720,2937)`. The only projection is the enclosing original package name
and import; the 217-byte declaration is unchanged (SHA-256
`93708a6e0ab1dae6547c5f0c440bfdadda87cedf665a4b84e68efb81b3a59f7b`).
The MIT license is included verbatim in LICENSE-TreeDB. The root module and
neutral qualification driver are authored fixture code, not the original
TreeDB module or original production I/O implementation.

The neutral local ReaderAt records the requested offset and call count,
writes into the same destination view, and exposes native nil, canonical
EOF, partial counts, and a distinct error with equal text. The original
method alone decides whether to normalize a full EOF to nil. The eight
native rows in native.stderr are the actual measured output, not a
substituted oracle.

The historical Rusty Gopher revision `fdc558422c8afbac8d09417cf1318b221d7501b9`
emitted all three Go counterparts in both ordinary layouts and all four
fresh linked Rust executions (default/readable × debug/release) matched the
same native status 0, empty stdout, and exact 448-byte stderr. All linked
dependency receipts contained exactly 16 Rust sources per layout, and the
ELF dependency check found no Go runtime. actual-evidence.json records the
historical actual mode and byte receipts, including independent source
provenance. Historical executable/dependency hashes are evidence, not
portable expected build hashes; dependency paths originally contained
private temporary directories, so only their relative Rust roster is
recorded here.

The ordinary typed-IR foundation verifier replays the fixture in default
and explicitly selected readable layouts with fresh native and Rust
processes. This is an ordinary compiler/program differential, not a
recursive distribution toolchain provenance proof, a full TreeDB reader,
or an OS/poll startup or stock provider grant.
