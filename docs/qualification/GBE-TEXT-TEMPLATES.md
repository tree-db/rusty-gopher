# Closed stock text templates

Targets unchanged Go by Example **Text Templates** at
`0383d41ee84bd75e07cd5603944af1613477f421`. See the [native qualification](../../oracle/go-by-example-timeouts-and-text-templates/README.md). The ordinary Go 1.26.3 Linux/amd64-v1 default compiler invokes
the installed stock `text/template/parse` parser on bounded literal
templates. It authenticates the selected Go package, then emits Rust
instructions for the proven parsed text, dot, single field/map key,
dot-if and string-slice range operators. This is a real native render
over independently evaluated data, not precomputed output.

Template objects and Parse/Must/factory updates are closed and checked.
The parser need never run in Rust: supported parses are known to succeed,
and checked source errors cannot be observed on that path. The original
helper is recognized by typed forwarded parameters, not by function
or lesson name. The Rust renderer handles plain raw strings, signed
integers, booleans, string slices, flat anonymous exported string-field
records, and string maps for field selection. It preserves Go zero/truth
behavior, map's default missing value, dot rebinding in a range, and
stock whitespace trimming from the parsed tree. It uses native locals
for replacement and raw string concatenation. Only actual stock stdout
is supported, on writable streams.

No custom funcs/builtins, arbitrary pipelines, definitions, escaping
template/data objects, dynamic parse text, unproved fields, filesystem,
environment, other writers, or custom rendering are enabled. Empty or
whitespace-only reparse is explicitly out of scope rather than silently
overwriting Go's old body. The sole added compiler dependency is the
stock Go parser package `text/template/parse`; there is no added Rust
dependency or tool download.

With pinned Go1.26.3 and Rust1.93.1, existing before/after compilers and
the pinned upstream tree, the qualified native replay is:

    python3 -I scripts/verify/verify-gbe-text-templates.py OLD NEW GOBYEXAMPLE /fresh/receipt

The original and independent dynamic fixture compare complete output in
both Rust profiles, after removing the Go source and Go reference binary.
The held-out fixture changes real runtime string operands and checks raw
invalid bytes, map lookup, slices, and reparse. Authenticated Go and
atomic refusals cover stock-but-unsupported builtins, dynamic text,
writer substitution, object escape, whitespace reparse, and field
lookup errors. The receipt keeps full emitted Rust.
