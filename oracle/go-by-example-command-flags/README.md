# Native command-line flags and subcommands

Two unchanged Go by Example commands at `0383d41e` matched the exact
Go 1.26.3 source oracles and Go-free Rust 1.93.1 debug and release on
Linux amd64-v1 under the default append profile. Stable full generated
Rust, per-case raw stdout/stderr/status, and source/tool provenance are
included.

| Whole command or independent control | Raw argv rows per Rust profile |
| --- | ---: |
| Command-Line Flags | 201 |
| Command-Line Subcommands | 198 |
| Independent implicit flag definitions | 201 |
| Independent local subcommand | 9 |
| Total | 609 |

Rows exercise malformed bytes and empty argv[0], help/usage, parsing
and termination. All use synthetic arguments and empty environment.
Seven valid-Go out-of-scope controls and the opt-in heap profile
refused atomically; both whole unchanged originals also served as
refusal controls on the preceding compiler. Output parity is scoped
to writable stdio descriptors, not closed-pipe or general CLI behavior.

The exact successful compiler includes the narrow explicit byte-slice
type on the value-joining expression. An earlier native build failed
with E0308 before any parity result; the qualifiers in this directory
are from the rebuilt repaired compiler, not from that failed attempt.
