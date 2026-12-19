# Typed readable Rust layout

```sh
go2rust translate --source /path/to/module --package . --tests omit \
  --rust-layout readable --out /new/rust-crate
```

This is an opt-in layout for ordinary builtin integer, boolean and string
functions, direct package calls, scalar control flow, and basic tests and
stdout. Reads and declarations use the same typed Go identity. An ordinary
same-file call such as `if isPrime(n)` emits `if is_prime(n)`; cross-file
and cross-package edges use the readable package module reexports.
Go-private package functions do not become public crate API.

The generated Go-to-Rust file paths remain unchanged (`src/ported/…`).
Human package modules occupy `src/<package>/mod.rs`, and their child
modules use the source file basenames. Snake conversion, Rust keywords,
reserved module names and package/file/function/local naming collisions
are deterministic; only collisions need a short suffix. Non-ASCII
identifier characters use stable ASCII scalar escapes, avoiding a
dependency on whether a Go code point is accepted by Rust or normalizes
to another Rust identifier.

`go2rust-rust-layout.json` records package and file modules, plus the
stable identity within the exact source revision, original physical Go
path/line/column and emitted Rust name of each planned source symbol.
The Rust test harness replaces Go’s `*testing.T` formal; that synthetic
handle is not advertised as a source-shaped Rust binding. Blank function
declarations are refused in readable mode. File-for-file and SHA-256
records continue to live in the original
`go2rust-manifest.json`.

This initial profile refuses unsupported graphs before writing an output
directory. Existing specialized lowerings are not silently renamed; they
still use the exact legacy output and ABI when `--rust-layout legacy`
(default) is selected. No generated Rust is reparsed or rewritten to
implement the layout. The compiler's regular formatting pipeline is
orthogonal; make source names first, then format.

```sh
./verify-readable-rust-layout.sh /path/to/go2rust /new/evidence-dir
```

The verifier checks deterministic file layout, explicit versus implicit
legacy bytes, collision-safe package/function/local mappings, external
and internal unchanged tests, byte-exact command output and clean
refusal of out-of-scope input.
