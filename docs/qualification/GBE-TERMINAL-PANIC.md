# Closed terminal string panic

Targets the unchanged
[Go by Example Panic lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/panic/panic.go).
The compiler checks the entire Go source first. In a single ordinary
`main`, only constant-string stock `fmt.Println` and empty statements
may precede the first unconditional, type-checked builtin `panic` of a
constant builtin string. Function or value aliases, imports beyond
authenticated stock fmt/os/path/filepath, source initialization, source
go directives, defers, recover and goroutines do not use this lowering.

The Panic example's file creation follows the unconditional panic, so
it is compile-checked but not emitted or executed. No file operation is
implemented by this lowering. The generated command flushes the
ordinary stdout, writes the raw Go panic bytes to stderr and exits
with status 2. Go's `printindented` rule adds a tab after each embedded
line feed, even a trailing one. This models writable stdout/stderr at
the Linux GNU x86_64 pinned default profile's executable boundary.
It does not model stack traces, signal delivery, arbitrary values
or Go recover. The actual Go comparison uses `GOTRACEBACK=none`.

Source-only until qualified. With pinned Go 1.26.3 and Rust 1.93.1:

    python3 -I -B scripts/verify/verify-gbe-terminal-panic.py OLD NEW PINNED_GOBYEXAMPLE FRESH

Only the original and two sealed positive cases execute with empty
environment except the trace option and a private synthetic temporary
directory. No execution may create a file. A separate status mutant
must fail parity. Conditional, shadowed and initialization file examples
are compile-only; their binaries are not executed. This nonzero-status
lesson is a separate native oracle, not an exit-0 audit count.
