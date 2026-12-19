# Closed stock Fprintf into a fresh buffer

This source packet adds a default-profile compiler seam, not general
`fmt.Fprintf` or a completed port of the original Diff package. It admits a
discarded-result statement with a provably private local pointer from
`new(bytes.Buffer)`, a string literal containing exactly one bare `%s`,
and a builtin-string constant or an already-bound builtin-string local.
The whole owner may otherwise be used only for direct stock `String()`
calls. Aliases, captures, rebinding, escaping the pointer, other formatting
verbs and observable return values do not qualify. Import aliases are
supported; real stock function/object identity is checked.

The generated statement stages the raw prefix, operand and suffix before
a single concrete existing Buffer.Write. It preserves embedded NUL and
non-UTF-8 bytes; it does not enter fd handling or perform stringifier
callback dispatch. Go1.26.3 stock fmt and bytes.Buffer input hashes are
recorded alongside the emitted Rust.

Replay with an existing compiled translator:

    python3 -I scripts/verify/verify-fresh-buffer-fprintf.py COMPILER NEW_EVIDENCE

The synthetic fixture checks an unchanged early String snapshot, all three
writes (including a loop with a local string), malformed raw bytes and
both Go-free native profiles. Seven separate Go-valid alternatives must
refuse before writing a crate. Do not count production or upstream tests
for `github.com/kylelemons/godebug/diff` until its pinned unchanged module
and actual original tests/examples pass in a separate replay.
