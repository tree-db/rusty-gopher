# Bounded byte windows in endian read expressions

The translator previously refused sibling endian reads even when an
already executed Go bounds check established a sufficient byte prefix.
This change proves exact local header lengths from a dominating
`_ = src[k]` or direct constant comparison of `len(src)`. It uses the
minimum guaranteed on both continuing branches. The proof does not
survive rebinding, capture, taking the address of a slice header, or an
unproved entry to a loop. Proof of length never asserts immutable
contents. Rust still checks each individual access.

An operation is treated as a total read only when the actual imported
standard `binary.LittleEndian` or `binary.BigEndian` method and its unsigned
result type match, and the specific input window is proved wide enough.
Methods from user packages, dynamic bounds, unrelated headers and
unproved traps retain the existing ordering rules. A proved load still
reads backing bytes and remains incompatible with an unrelated sibling
call that could mutate them.

## Replay

`bash scripts/verify/verify-bounded-endian.sh` compares Go and isolated Go-free Rust in
debug and release: 6,176 fixed inputs per profile, including 576 cases
shorter than 18 bytes. The checked-in generated Rust passes the standalone
semantic unit and regenerates byte-for-byte. Ten legal Go counterexamples
fail before publication if nothing establishes sufficient bounds. An unrelated
slice of a possibly nil array pointer keeps its usual trap, including
`p[:0]`, `p[0:]`, and `p[:]`. The
fixtures mirror TreeDB's 18-byte decoder layout but are deliberately small
qualification fixtures, not a claim that the entire page package ports.

In the unchanged TreeDB `22da88099fea4148bbf2580222b52508132bce8b`,
`engine/page/child_ref.go` is the real retained use. Combined with the
separate transparent record-alias patch, translation of both
`./engine/page` and its `./internal/mvccadmission` caller moves past that
decoder and stops at the distinct unsupported `crypto/sha256` import.
There is no claim that either larger package builds in native Rust.
