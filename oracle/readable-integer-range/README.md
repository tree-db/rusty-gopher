# Readable builtin-integer ranges

This change opens the readable layout gate for typed builtin integer ranges
over the existing compiler lowering. The loop binding already passes
through the same object-keyed naming as other lexical Go bindings, so no
new loop implementation, generated-source rewriting or adapter table is
needed. All other range kinds remain refused in this profile.

The unchanged Go by Example For lesson (upstream
`0383d41ee84bd75e07cd5603944af1613477f421`, exact bytes pinned by the
verifier) now runs in readable Rust. A separate command tests one-time
side-effectful bounds, typed signed and unsigned ranges, lexical
shadowing, assignment to an existing key, blank/no key, zero iterations
for a negative bound, break/continue and post-loop state. Its stdout
matches original Go in both Rust profiles and both layouts.

```sh
./verify-readable-integer-range.sh /path/to/go2rust /path/to/gobyexample /new/evidence
```
