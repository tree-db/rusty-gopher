# Single-cause Go error wrapping

The selected typed graph recognizes direct calls to standard `fmt.Errorf` with
a constant format containing exactly one unescaped, bare `%w`. That argument
must have Go's builtin `error` type. Other arguments use the existing exact
formatter subset for builtin scalars or `%v` on a builtin `error`. All
arguments are evaluated once before any rendering. The wrapper stores both
its formatted byte string and the original cause; it is a distinct error even
when the message equals the cause's message. A nil `error` operand still
produces a nonnil wrapper, with Go's `%!w(<nil>)` message and a nil cause.

The direct standard `errors.Unwrap` and `errors.Is` adapters use these stored
causes plus the compiler's existing identities for text errors, sentinels,
and checked comparable scalar errors. Unwrap follows one link; Is checks
the error itself and then the chain. It does not equate equal text.
Both traversal and unique-chain cleanup are iterative. Shared tails remain
alive until their last reference goes away.

This is not general Go error dispatch: dynamic formats, multiple or modified
`%w` directives, arbitrary boxed error implementations, `errors.Join` /
`errors.As`, and tagged errors with applicable custom formatting or chain
methods are not handled. Graphs that use legacy adapters that discard Go
error causes, such as ParseUint or fixture ReadFile, atomically refuse the
new mode instead of giving false Is / Unwrap answers.

`./scripts/verify/verify-wrapped-errors.sh` compares independent expected output, Go, and
Go-free Rust debug and release. It covers byte-exact text (including invalid
UTF-8 and NUL), aliased and distinct identities, nils, a tagged offset, and
an original I/O sentinel. The replay walks a 50,000-link chain and releases a
shared tail with a 512 KiB native stack, checks that dropping the cause fails,
and includes refusal cases for ambiguous operand order and unmodeled causes.

This closes the first formatter refusal in the unchanged TreeDB RaBitQ and
BRQ production-package probes, but neither is a completed Rust port. Both
next refuse the byte-slice form of builtin `clear` on the verified base.
