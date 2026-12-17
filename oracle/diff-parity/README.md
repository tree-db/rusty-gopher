# Independent Diff and Txtar parity

`verify-diff-parity.sh` reconstructs a compact, independently authored
differential corpus instead of checking in megabytes of test vectors.
Its **2,618 byte-exact records** comprise 2,097 Diff cases and 521
Txtar Parse/Format cases. This is additional to the 12 subtests in the
unchanged Go Diff test. It is not a claim about nonexistent or
untranslated Txtar tests.

The drivers test nil versus empty, NUL and invalid UTF-8, repeated
lines, different final-newline states, archive comments and marker
handling. They mutate each input archive after Parse and compare
whether those specific changes appear in the parsed comment and file
contents and subsequent Format. Paths in archive entries are opaque
bytes; the probes do not open them. There is no native filesystem
contract for the generated ParseFile API in this packet.

Both the corpus input and the observed Go output are pinned by SHA-256.
The Rust driver compiles from the checked-in Rust crate with Go absent
and runs in an empty directory. The native drivers are test harnesses,
not generated counterparts.
