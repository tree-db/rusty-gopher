# Closed terminal exit

Targets the unchanged [Go by Example Exit lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/exit/exit.go)
in the existing default Go1.26.3 Linux amd64-v1 profile. One isolated
ordinary main with only authenticated stock os/fmt may end in an
unconditional stock `os.Exit` with a constant status between 0 and 255.
Earlier ordinary `fmt.Println` may print constant strings. Earlier
deferred calls must be stock `fmt.Println` with only Go constant operands:
the call is skipped by terminal exit, while eager argument evaluation must
have no observable effect. Other statements and dynamic status values
remain outside this adapter. It never schedules a defer or installs custom
runtime exit handling.

The emitted command calls actual Rust process exit after flushing prior
ordinary stdout. Output parity is scoped to writable standard streams;
broken pipes and general Go exit hooks or defer semantics are not asserted.
This is one closed command lowering, not process launching, environment
access or arbitrary os support.

Source-only until qualified. With pinned Go1.26.3 / Rust1.93.1 and existing
before/after compiler binaries, replay:

    python3 -I scripts/verify/verify-gbe-terminal-exit.py OLD NEW GOBYEXAMPLE /fresh/receipt

Receipts include full emitted Rust. The verifier checks original source
identity and status 3 with no stream output. A separate alias/raw-byte
positive must retain its ordinary output and exit 73, while the real Go
oracles for eager defer evaluation, conditional termination and a dynamic
status must run with their distinct outcomes and Rust translation must
refuse atomically. Programs spawn no child processes and run with empty
environment and no access to application data; no Go remains on PATH for
Rust builds. This does not claim the separate Go by Example Defer lesson.
