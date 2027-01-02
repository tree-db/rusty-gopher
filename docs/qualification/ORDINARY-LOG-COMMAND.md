# Ordinary deterministic standard logger

This bounded ordinary typed-IR capability supports direct canonical package
`log` calls to `SetFlags(0)`, `SetPrefix(string)`, `Printf`, and `Fatalf`
in a single ordinary entry package with no other direct imports. The
provider uses the existing checked scalar format renderer, the actual
selected Go 1.26.3 stock import/startup ownership, and a private inherited
stderr sink. The initial standard flags are not assumed to be zero.
Every output must be preceded on each admitted control-flow path by the
checked zero-header transition. Prefix and bytes are preserved, a trailing
newline is added only when Go would add one, and Fatalf exits with status
one after the output.

The profile is Linux amd64, Go 1.26.3 GOAMD64=v1 with no experiments and
Rust 1.93.1. It assumes valid inherited blocking standard descriptors.
The supported subset does not authorize general writers, files, network
I/O, default clock headers, nonzero flags, concurrent logger effects,
external descriptor manipulation, or application-specific replacements.
Direct source ownership, exact selected package source, typed Writer
method and callback geometry, and startup provenance are checked before
provider use. A copied receipt is not evidence of actual checked ownership.

## Recorded bounded qualification

On historical compiler base `02884d0f217ae6b0d5c64504d5b63ba1f086db5c`,
private product tree `88eec8523676878111d92cca7158d00617fbb3dd` passed both
ordinary source layouts and three explicit source refusals. The two
positives each checked nine operations, five formats, actual iter then
log startup, one inherited stderr owner, one terminal Fatalf, and three
copied controls. A conventional local native program built once and
returned status one, zero stdout bytes, and 64 stderr bytes:

```text
before: count=3
after: line
after: "λ 世界"

terminal "done"
```

The same original Go module/source was translated through the ordinary
CLI in both layouts, with one source-mapped counterpart and a complete
15-Rust-file set per layout (59 archived regular files and 12 directories
across the pair and native oracle). Pair ZIP SHA-256:
`71f35ce53aba1591b6b3fed8d8982e4b4598ae69aac095ca447edc9df912b3e5`.

The retained source pair was linked offline once per default/readable
debug/release mode, with no translation or native replay, against the
actual native oracle. All four executables matched status and both streams
byte for byte. The actual 15-path dependency roster was verified for
each executable, and ELF dependencies comprised only the Linux platform
libraries (no Go runtime). This historical retained result was measured
with live main `d3d0ee12fa96d3d29408205f9ef55f3ccc78e84f`; it is not a
claim of hosted qualification for that newer main.

| Layout | Profile | Actual exit | stdout bytes | stderr bytes |
|---|---|---:|---:|---:|
| default | debug | 1 | 0 | 64 |
| default | release | 1 | 0 | 64 |
| readable | debug | 1 | 0 | 64 |
| readable | release | 1 | 0 | 64 |

Native and all four stderr SHA-256:
`23c0d8d1d195709eddcb53ed5074ae6f13565d0dddbabdd6b361b929725765e6`.
The durable linked parity test uses the existing generic ordinary argv
matrix and independently checks the actual emitted receipt. It is to be
run by fresh Core qualification of the feature's exact integrated tree.
