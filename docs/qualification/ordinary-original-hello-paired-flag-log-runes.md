# Ordinary multi-package Go team hello: historical qualification

This is the unchanged Go team `golang/example/hello` module at commit
`7f05d217867b2af52b0a28c6d1c91df97e1b5b39`. The exact five archived
inputs are `go.mod`, `hello.go`, `reverse/reverse.go`,
`reverse/reverse_test.go`, and `reverse/example_test.go`. The ordinary
typed-IR CLI uses `--tests omit`; both production Go files have their own
Rust counterpart, not substitute implementations of the command. The
three non-production/module inputs remain unchanged.

The measured private product tree was
`722b24ab70197acbb1c692cc8484a751282ae952`, built from historical
`08a2f035d658f1436282dce4ba8e497a1f625c52` with live protected-main
guard `3cf76229c848f30c9b40f2e50ef3547ae08d6626`. It passed all 33
focused source-only checks, including paired original default/readable
emission, a separate ordinary mutable rune-slice control in both
layouts, six adjacent source-only refusals, and unchanged direct-SSA
rune-slice synthetic tests.

The two actual ordinary CLI source exports each had 30 regular
generated files and 20 Rust sources, with `hello.go` mapped to
`src/go/hello.rs` and `reverse/reverse.go` mapped to
`src/go/reverse/reverse.rs`. Both independently measured manifests
recorded actual selected archive startup order `iter,log,flag`, the
paired ordinary flag and logger owners, the direct process-exit and
inherited-stream receipt, and the ordinary rune conversion. The retained
pair is 184339 bytes, SHA-256
`d0d06fa02cc2125fea86b777b8cf03773c1d28cda7078d58569494cc6ac4962c`,
containing 79 regular files and 16 directories.

| Valid command arguments | Native status | Native stdout | Native stderr |
| --- | ---: | --- | --- |
| none | 0 | `Hello, world!\n` (14 bytes) | empty |
| `-r 世界` | 0 | `olleH, 界世!\n` (15 bytes) | empty |

All four retained Go-free offline Cargo combinations (default/readable,
debug/release) linked and matched both frozen native rows exactly,
including status and raw stdout/stderr bytes. Each actual executable
dep-info roster covered all 20 generated Rust paths in its layout and
both original counterparts; ELF needed only platform libraries
(`libc.so.6`, `libgcc_s.so.1`, and the platform loader). The original
native executions and source exports were not replayed during the
retained qualification. Native argv0 parity was not claimed.

The durable source-first test rechecks these two ordinary argv rows
against native Go and fresh Go-free Rust in both layouts. It checks all
five exact input hashes, exact two production source counterparts,
paired startup and process receipts, and linked counterpart inclusion.
Other argument combinations, including custom greeting, help, invalid
flags and other error paths, are **unqualified by this original
whole-program parity matrix**; no claim of equivalence for them follows
from this result. No external I/O beyond the already-authorized ordinary
inherited streams is added.

Historical evidence only, not a current hosted or merged-main claim.
