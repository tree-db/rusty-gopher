# JSON v2 buffer subgraph

This is the small writing subgraph used by the unchanged Go by Example JSON
lesson, not support for the whole lesson. The complete lesson also calls
`Marshal`, `Unmarshal`, and `UnmarshalRead`, and uses tagged records and
dynamic values. An import involving any of those calls still refuses. There
is no change to the JSON v1 adapters or default Go experiment settings.

## Admission

The compiler checks the standard-library `MarshalWrite` object, not the
import alias or a particular file name. Translation requires an explicit
`GOEXPERIMENT=jsonv2` and the matching effective settings for stock Go
1.26.3 on linux/amd64 v1. The Go loader runs normally; without that setting
it cannot load this package in the pinned toolchain. The profile checks the
same active dependency graph that supplied the imported types, before skipping
test variants. It records exact stock source inventories and digests for v2,
`jsontext` (the delegated streaming encoder), and their four internal JSON
packages (including flags, options and wire encoding). General standard-library
and toolchain internals remain trusted parts of the pinned Go installation;
this is not a hash of the whole Go toolchain or transitive dependency graph.

An admitted statement discards the error and passes no options. Its target
is a zero-initialized, private local `bytes.Buffer`; other uses must be
direct calls to its `Write` or `String` methods. The other operand is a
private `map[string]int`, initialized once by a bounded map literal and
used only by this call. Keys are printable ASCII, including quotes and
backslashes; values are checked Go integers. Refuse unsupported uses
instead of approximating a generic writer, failure or partial-output
semantics, arbitrary string encoding, or caller-observable errors.

The emitted Rust reads the actual translated map and appends to the
existing buffer runtime. It preserves any preexisting bytes and does not
append a newline. The adapter sorts keys for deterministic output; default
v2 map encoding does not fix the relative order of object members.

## Verification still required

Run `bash scripts/verify/verify-json-v2-buffer.sh <go2rust> <fresh-output>`
to qualify two distinct unchanged-source witnesses with a prefilled two-key
buffer and with a single key containing a quote, backslash, and `<>&`.
Check native Go and Go-free Rust debug and release; only the first case's
object member order may vary. Check that a same-shape map containing an
invalid UTF-8 key, and an admitted map next to a grouped builtin in a
separate function, both refuse before writing any output tree. The default
experiment-off v2 control must also refuse. Stock v1 `json.Valid` must still
match native Go without emitting a v2 profile or module; its old refusal with
the v2 experiment enabled must remain. Builds use the compiler-emitted lock
file in locked and offline mode and verify that both runs leave the full
emitted source tree and lock unchanged. This verifier pins Rust 1.93.1.
An optional explicit `RG_JSON_V2_BUFFER_CACHEPROG` selects a Go cache helper;
ambient cache hooks are not inherited.

No Go failure-output equivalence is claimed for refused inputs. Separately run
the original lesson only once all its statements are supported. No build or
runtime result is claimed for this source-only candidate.
