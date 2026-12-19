# Constant numeric calls on one verified Go profile

This is an ordinary static specialization, not a Go implementation embedded
in generated Rust. The compiler may compute a direct standard-library call
whose arguments are Go constants and whose subsequent observations are
statically visible. It invokes only Go's built-in library operations, never an
application function, package initializer, or source-supplied code.

Both the compiler build and translation target must be **Go 1.26.3,
Linux/amd64, GOAMD64=v1**. The target also requires empty GOFLAGS and
GOEXPERIMENT; the compiler build must have no experimental override. The
metadata queries follow the same workspace policy as package selection.
The ordinary Go driver reads build metadata from an open handle to the
actual running compiler, not from a PATH lookup or another binary.
Otherwise existing behavior is retained. In
particular runtime-input `math.Sin` still refuses by default, and the
independent `--allow-host-trig` profile keeps its original behavior.
Finite constant inputs can use Go's exact sine and decimal/hex floats emit the
actual binary64 bit pattern, including returned signed zero, subnormals,
infinity and NaN. The argument to a parser is bounded to 16 KiB and all its
numeric mode arguments must also be constants.

Selected direct original `strconv` calls are ParseFloat (binary64), ParseInt,
ParseUint, and Atoi. The direct short assignment must discard the error, or
bind it to a local whose only uses are direct operands of already qualified
`fmt.Println` statements. The compiler can then reuse the original Go error
text in Rust without claiming a `*strconv.NumError` runtime representation.
An asserted type, identity observation, copy, rebind, method, escaping value,
or unproved formatter is outside the new path. Existing public dynamic
ParseUint modes are not changed. The patch is not dynamic numeric parser
coverage, broad trig parity, or a benchmark claim.

Run `verify-literal-numeric.py EXACT_GO2RUST PINNED_GOBYEXAMPLE [NEW_EVIDENCE]`.
The script pins original Number Parsing and Constants from Go by Example
revision `0383d41ee84bd75e07cd5603944af1613477f421`, independently checks ten
emitted binary64 values against a Go oracle, runs Go-free native debug and
release outputs, and requires exact valid-Go refusal/atomicity controls.
The integer-only workspace control sets an enclosing go.work, asserts that
the query uses GOWORK=off, and then simulates incompatible architecture, flags,
and experiments by changing only the metadata response. A separate control
changes the running compiler's reported experiment setting while leaving
the target profile valid. No extra Go
toolchain or standard-library profile is built. Raw error cases,
explicit host-trig opt-in and an independent same-spelled local binding are
included. All exact native qualification is pending on this source-only head.

The pinned inputs are [Number Parsing](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/number-parsing/number-parsing.go)
and [Constants](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/constants/constants.go),
Go by Example by Mark McGranaghan and Eli Bendersky, CC BY 3.0 Unported.
