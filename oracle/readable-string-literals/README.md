# Readable ordinary Go string literals

For readable layout, a normal Go string now renders as ordinary Rust
byte-string syntax while keeping the arbitrary-byte runtime type:

```rust
crate::go_string::Str::new(b"normal text")
```

Typed exported Go string constants likewise use byte strings for their
existing `&'static [u8]` Rust ABI. The renderer escapes every byte a Rust
byte string cannot contain literally, with no UTF-8 replacement. The
existing legacy layout retains the previous numeric byte arrays.

A single compile-time string in direct `testing.T.Error` or `Fatal` can
instead use plain Rust string text when its bytes are valid UTF-8. Braces
remain literal data, not a Rust format string. Text keeps visible Unicode
and adds escapes for nonprinting source controls. Invalid UTF-8 instead
uses escaped byte-string rendering. Invalid UTF-8 `Error` keeps its raw
diagnostic path; invalid UTF-8 `Fatal` retains the existing Rust panic
display (which replaces invalid diagnostic bytes, unlike Go). The
original Go bytes are still retained in its `Str` literal. A nonliteral
argument follows existing behavior. Formatting
adapters, arbitrary native string conversion, and translated test
harnesses are not changed here.

```sh
./verify-readable-string-literals.sh /path/to/before /path/to/after /new/evidence
```

The verifier compares complete legacy crates byte-for-byte, compares
all 256 byte values against native Go (without a Go runtime in the Rust
process environment), exercises raw strings/quotes/backslashes/newlines
and short-circuiting, and checks the original Error/Fatal controls in
both Go-free Rust profiles.
