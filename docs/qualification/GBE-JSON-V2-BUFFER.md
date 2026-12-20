# JSON v2 scoped primitive and integer-map encoding

These are the two integer-map operations and the first five value encodes
used by the unchanged Go by Example JSON lesson, not whole-lesson support.
The original also needs encoding pointers to records, dynamic and tagged
record `Unmarshal`, and full-stream `UnmarshalRead`. An import involving an
unsupported use still refuses. JSON v1 and default Go experiment settings
are unchanged.

## Admission

The compiler checks the standard-library `MarshalWrite` or `Marshal` object,
not the import alias or a particular file name. Translation requires an explicit
`GOEXPERIMENT=jsonv2` and the matching effective settings for stock Go
1.26.3 on linux/amd64 v1. The Go loader runs normally; without that setting
it cannot load this package in the pinned toolchain. The profile checks the
same active dependency graph that supplied the imported types, before skipping
test variants. It records exact stock source inventories and digests for v2,
`jsontext` (the delegated streaming encoder), and their four internal JSON
packages (including flags, options and wire encoding). General standard-library
and toolchain internals remain trusted parts of the pinned Go installation;
this is not a hash of the whole Go toolchain or transitive dependency graph.

Both operations discard the error and pass no options. In their int-map
form they read a private `map[string]int`, initialized once by a bounded map
literal and used only by the selected call. Map keys are printable ASCII,
including quotes and backslashes; values are checked Go integers.

- `MarshalWrite`: the target is a zero-initialized, private local
  `bytes.Buffer`; other uses can only be direct calls to its `Write` or
  `String` methods. The adapter appends without discarding the prefix or adding LF.
- `Marshal`: `result, _ := json.Marshal(values)` must introduce a fresh local.
  Its only use is direct `string(result)` conversions in the same ordinary
  function. In particular, aliasing and observing slice capacity refuse: this
  adapter does not promise the incidental capacity of Go's `bytes.Clone`.

`Marshal` also admits these value operands:
- Built-in `bool` and `int` by value, with no special input alias rule.
- Finite compile-time `float64` constants. The existing pinned Go shortest
  binary64 digits are reused without changing ordinary fmt output. JSON uses
  fixed notation from magnitude `1e-6` to below `1e21`, and lowercase
  signed exponent notation outside that interval (apart from zero).
  Dynamic floating-point operands, float32, and observable errors remain
  outside this profile.
- Valid UTF-8 string constants of at most 4096 bytes, and dense literal
  `[]string` of at most 64 such constants. A slice may be passed as its
  literal or as a fresh local with only that one use. A slice/payload exposing
  mutable backing, nonconstant strings, invalid UTF-8, unproved nil forms,
  or keyed literal elements refuses. Controls, quotes, and backslashes
  use Go's JSON escapes; valid UTF-8 and literal `<>&` are not escaped.

The emitted Rust encodes the actual translated map. Both map operations share the
same int-map encoder body. Keys are sorted for deterministic output; default
v2 map encoding does not fix the relative order of object members. General writers, other payload types, observable errors and partial output
are outside this scope.

## Verification still required

Run `bash scripts/verify/verify-json-v2-buffer.sh <go2rust> <fresh-output>`
to qualify six distinct v2 witnesses in native Go and Go-free Rust debug and
release: the four int-map cases, the first five GBE value shapes, and an
edge variant covering signed integers, binary64 layout thresholds and adjacent
values, subnormal and largest float, UTF-8/control escaping, and empty strings
and slices. Only a multi-key object's member order may vary. Atomic refusals
cover malformed UTF-8, grouped builtins, returned-slice capacity and aliasing,
nonconstant float, and aliasing of the string-slice input. The default
experiment-off v2 control must also refuse. Stock v1 `json.Valid` must still
match native Go without emitting a v2 profile or module; its old refusal with
the v2 experiment enabled must remain. Builds use the compiler-emitted lock
file in locked and offline mode and verify that both runs leave the full
emitted source tree and lock unchanged. This verifier pins Rust 1.93.1.
An optional explicit `RG_JSON_V2_BUFFER_CACHEPROG` selects a Go cache helper;
ambient cache hooks are not inherited.

No Go failure-output equivalence is claimed for refused inputs. The
unchanged lesson's 15 stdout rows still require: record pointer encoding
(rows 7–8); dynamic object decode, printing and concrete assertions (9–11);
tagged record byte decoding and display (12–13); and tagged record decoding
that consumes the entire reader (15). Row 14 is the private writer; rows
6 and 14 alone allow the two object orders. This is not a whole-lesson
runtime result.
