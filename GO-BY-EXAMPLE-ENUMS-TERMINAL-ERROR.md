# Enums: narrow native stock text-error terminal packet

This source-only packet follows the proved private literal table lookup
and closed integer-value Stringer stdout commits. No native output or
passing lesson is claimed until the verifier runs.

- For opaque, exact stock `fmt.Errorf`, a literal with one bare `%s`
  and optional `%%` uses the existing total Stringer proof for the one
  operand, and returns the existing Go text-error ABI. The method
  proof rejects competing Format or Error, arbitrary or panicking
  String methods, pointers, test/external methods and dynamic dispatch.
  Other fmt directives and callers are unchanged.
- Only direct builtin `panic` of that exact non-wrapping Errorf can
  reach the new terminal route. It is a single emitted package named
  main importing only the pinned opaque fmt, with no Go compiler
  directives, test files, defer, goroutine launch, or builtin recover
  anywhere in the loaded source, including unused functions. Require
  the selected site to be an ordinary production expression statement.
  Unsupported graphs are refused rather than equating an error with a
  string. The original default branch is neither erased nor rewritten.
- Evaluate the normal text error before transferring a private
  `TerminalTextError` unwind marker through the binary, not the string
  panic path. Main handles that marker alone, preserving raw byte
  rendering and embedded newline indentation according to Go 1.26.3
  runtime `preprintpanics`/`printpanics`/`printindented`, and exiting
  with code 2. Other rethrows keep their previous Rust behavior. The
  boundary does not claim Go stack trace, GOTRACEBACK modes, named or
  wrapped panic values, panic(nil), arbitrary process modes, or
  recoverable error semantics. No Go code can observe errors' allocation
  identity or unwind defers in the admitted graph.

`verify-go-by-example-enums.sh EXACT_GO2RUST PINNED_ENUMS_GO`
checks the pinned unmodified upstream SHA/blob and Go/Rust versions.
The run design compares binary exit codes, stdout and stderr in Go and
Go-free Rust debug/release for both the actual lesson and a reachable
invalid-state-style panic with malformed byte/NUL/newline payload. The
Go oracle uses GOTRACEBACK=none (message and exit behavior only). The
retained Go catch witness establishes dynamic type error and then must
be refused by this compiler feature. Additional atomic refusal controls
cover ordinary defer, wrapping, nil error, and fmt precedence.
