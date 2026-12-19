# GoMetro production replay

This is a deterministic file-for-file port of the complete **pure Go
production package** at [dgryski/go-metro
`5059e0b1da032295aa5b417ce83a3c11473ce40e`](https://github.com/dgryski/go-metro/tree/5059e0b1da032295aa5b417ce83a3c11473ce40e).
It uses the package's original `purego` build tag on Go 1.26.3
Linux/amd64/v1 (no CGO). Every selected source has its own Rust
counterpart, including `gen.go`. The MIT notice, unchanged upstream
files, source hashes and both excluded assembly inputs are in
[`upstream/go-metro-5059e0b`](../../upstream/go-metro-5059e0b/SOURCE.md).
The generated crate is checked in
at [`generated/go-metro-purego`](../../generated/go-metro-purego).

Run with the pinned Go and Rust 1.93.1 toolchains:

```sh
./scripts/verify/verify-go-metro-production.sh
```

The script can reuse a verified compiler via `METRO_COMPILER`. An
optional positional pre-feature compiler must refuse the exact
upstream indexed compound assignment at `metro128.go:30:4`.
For just generation (no Go runtime is required after generation):

```sh
GOFLAGS=-tags=purego ./go2rust translate \
  --source upstream/go-metro-5059e0b --package . --tests omit \
  --postprocess none --out /tmp/go-metro-rust
```

No append-capacity profile is needed. The Rust crate uses the existing
checked little-endian byte reads and one exact typed mapping of
`math/bits.RotateLeft64` to Rust's native `u64.rotate_left`. Its
arguments are staged once, with negative and wide signed counts
reduced modulo 64. Neither standard-library package's Go implementation
is translated. GoMetro still has its own source-defined right-rotate
function; it is translated in place, not replaced by a named exception.

The array update admission is limited to compile-checked constant
indices of direct local arrays with builtin unsigned elements. Only
wrapping addition and exclusive-or are new there. Closure capture,
address-taking, shared slice backing, runtime index, global owner,
and signed arrays stay outside the new route. No aliasable load or
unknown call/trap order is silently approximated.

The replay includes:

- Four **original Go tests**, run in Go. Their native translation and
  upstream assembly are **not** claimed.
- Go-free Rust debug and release production results from all three
  source APIs `Hash64`, `Hash64Str`, and `Hash128`: 7,992 nominal,
  2,048 disjoint held-out inputs per profile. Inputs include every short
  boundary, long blocks, nonzero offsets, nil and empty slices, high
  seed bits and invalid UTF-8 byte strings. Pinned reference results
  and repeat generation are checked; inputs must remain unchanged.
- 84 additional arithmetic and side-effect results per Rust profile,
  correct negative/maximum rotation counts, a same-signature local
  function that must not call the standard adapter, and nine atomic
  refusal controls. Actual Go prints before all three tested
  ambiguously ordered divides, including a rotate call hidden in
  a later-file helper. The same helper works next to division in
  separately ordered statements. The captured array alias
  witness reads the modified old value in Go and is outside the
  supported local-store proof.

No speed parity or other platform qualification is implied.
