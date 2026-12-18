The GoMetro root package files are unmodified Git blobs of
[dgryski/go-metro at 5059e0b1da032295aa5b417ce83a3c11473ce40e](https://github.com/dgryski/go-metro/tree/5059e0b1da032295aa5b417ce83a3c11473ce40e).
The root MIT license and README are preserved with their source.
`GIT-BLOBS` and `SHA256SUMS` verify exact input provenance. The omitted
upstream `_avo/` directory is an ignored source generator, not a
GoMetro root-package input; code generation is not run for this replay.

Go 1.26.3/Linux/amd64 selects the original upstream
`GOFLAGS=-tags=purego` alternative. The original three selected
production source files and two original Go test files are present.
The archived assembly and stub are real but excluded by that tag.
No claim about translating their assembly or the original Go test
files into Rust is made. The replay uses the latter unchanged as a
Go oracle and validates separately generated Rust for the whole
selected production API.
