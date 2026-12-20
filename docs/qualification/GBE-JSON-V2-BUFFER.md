# JSON v2 finite integer-map subgraphs

These are the two integer-map subgraphs used by the unchanged Go by Example
JSON lesson, not support for the whole lesson. It also needs primitive/slice
and record `Marshal`, dynamic and record `Unmarshal`, and `UnmarshalRead`.
An import involving an unsupported use still refuses. JSON v1 and default Go
experiment settings are unchanged.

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

Both operations discard the error, pass no options, and read a private
`map[string]int`, initialized once by a bounded map literal and used only
by the selected call. Keys are printable ASCII, including quotes and
backslashes; values are checked Go integers.

- `MarshalWrite`: the target is a zero-initialized, private local
  `bytes.Buffer`; other uses can only be direct calls to its `Write` or
  `String` methods. The adapter appends without discarding the prefix or adding LF.
- `Marshal`: `result, _ := json.Marshal(values)` must introduce a fresh local.
  Its only use is direct `string(result)` conversions in the same ordinary
  function. In particular, aliasing and observing slice capacity refuse: this
  adapter does not promise the incidental capacity of Go's `bytes.Clone`.

The emitted Rust encodes the actual translated map. Both operations share the
same int-map encoder body. Keys are sorted for deterministic output; default
v2 map encoding does not fix the relative order of object members. General
writers, payload types, observable errors and partial output are outside this
scope.

## Verification still required

Run `bash scripts/verify/verify-json-v2-buffer.sh <go2rust> <fresh-output>`
to qualify four distinct witnesses in native Go and Go-free Rust debug and
release: the two existing writer cases (preserved prefix and escaped key),
a return-only integer map, and both forms in one import. Only a multi-key
object's member order may vary. Check atomic refusals for same-shape invalid
UTF-8, an unrelated grouped builtin, returned-slice capacity, and aliasing. The default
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
