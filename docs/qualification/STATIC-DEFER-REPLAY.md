# Checked ordinary defer: Go compiler regression #19710

Rusty Gopher translates and runs the whole unchanged [Go 1.26.3 compiler
regression for deferred map deletion](https://github.com/golang/go/blob/go1.26.3/test/fixedbugs/issue19710.go).
The source is an official standalone // run test. It returns a map that
its loop has populated: at return, each registered deletion must already
have run against that same map, leaving it empty. No assertion, error branch
or source line was removed. The previous compiler refused this file first
at the diagnostic builtin println; it had no ordinary defer path.

- [Pinned untouched Go source](../../upstream/go-issue19710/issue19710/issue19710.go)
- [Full generated Rust](../../generated/go-issue19710/src/ported/issue19710/issue19710.rs)
- [Generated checked defer runtime](../../generated/go-issue19710/src/go_defer.rs)
- [Mapping and input SHA-256](../../generated/go-issue19710/go2rust-manifest.json)

## Reproduce

On Linux x86-64, with Go 1.26.3 and Rust 1.93.1, run
**bash scripts/verify/verify-static-defer.sh**. For only the archived native program,
run **cargo run --offline --locked** in generated/go-issue19710.
Success produces no output. Neither Go nor a copy of the original Go sources
is needed to build or run that archived Rust crate.

The verifier compares two deterministic regeneration passes with the
archived Rust (ignoring only the archive crate's root Cargo target directory),
executes the official original regression in Go and both Rust modes, and
checks that disabling stack actions makes the original translated test fail with **got 3 want 0**. Independent Go/Rust controls
assert return expression and cleanup order, fallthrough, LIFO through loop
iterations, capture of earlier receiver and argument values, preserved map
aliasing after rebinding, nil map deletion, and byte-accurate builtin
println. Two negative-exit controls show the same user cleanup sequence
after a body panic and a panic while evaluating a later registration.
There is also a cfg(test)-only defer compiled and run in both Rust profiles,
including an evaluated argument to t.Log on a root, a forwarded local
closure, and a t.Run child. Each verified test handle has no receiver load.
The checker still examines its arguments and ordinary method receivers.
Constant nonzero division and explicitly staged operands still run; an
unrelated package's shadowed println and ordinary fmt.Println do not opt
into the new ordering limitation.

Sixteen valid-Go programs are refused without creating a translated output
directory: named results, indirect or pointer calls, a potentially panicking
cleanup, recursive cleanup, ambiguous argument ordering, nonmatching inline
recover, observable dynamic byte capacity (on each independent feature),
unsupported builtin float printing, and three live divide-by-zero programs
whose earlier effects reach static cleanup (directly or through io.ReadAll)
or builtin println. Three additional Go tests exercise the same effect
ordering for real diagnostic arguments, including in a t.Run child, and an
ordinary nil method receiver.
Native Go runs those effects before it traps; emitting Rust that traps first
is not supported. Rust panic=abort is rejected.
Setting STATIC_DEFER_REPLAY_OUT to a new directory saves full generated
Rust sources and manifests for the original and positive control programs.

## What is and is not implemented

Each registration stages its already-evaluated operands into an owned
thunk. Only a checked delete or a direct cleanup proved non-trapping is
registered. Source graphs with recognized static cleanup or the actual Go
builtin println check potentially trapping operands before emission, even
in plain helpers. Operand groups without a proven common order are refused,
not silently run in Rust order. Rust drops the per-function stack in reverse registration order
on ordinary exits and on panic unwind. There is no Rust code that tries to
replace an in-flight panic, model Go's panic chain, run arbitrary callbacks,
or mutate named result slots. The existing separate, typed string-error
recovery path is unchanged. Runtime panic/stack diagnostic wording and
placement are not mapped; the verifier compares source-program marker
order and failure/success status instead.

The dynamic stack allocates for registrations rather than trying to replicate
Go's open-coded-defer optimizer. There is no speed or allocation parity
claim. A function that never reaches a registration allocates no stack
storage.
