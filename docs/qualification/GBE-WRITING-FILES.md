# Writing Files with new-only output in a private directory

The Linux host must provide procfs at `/proc/self/fd` for descriptor-anchored output.
The unchanged [Go by Example Writing Files lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/writing-files/writing-files.go)
creates exactly two leaves. This narrow ordinary-command proof reuses
the Reading Files checked-error grammar and native OwnedFile runtime.
No extra translator flag is required. Output is **only** admitted for
an exclusive, initially empty, caller-owned mode-0700 absolute TMPDIR on
Linux. No `..` components, general path expressions, file replacement
or existing-file clobber are admitted. Every creation uses an exclusive
new leaf of one descriptor-anchored root, so it cannot overwrite a
preexisting regular file, symlink or hardlink. The verifier creates the
private roots: do not point this example at an existing working directory.

The proof admits an exact checked WriteFile, one checked Create with
an immediate exact deferred Close, and checked literal byte/string
writes. WriteFile really writes and closes; the deferred owner closes
on normal completion and before the admitted checked write panic
path. It preserves the prefix written before an OS error and the same
supported first-line panic payload, prior stdout and exit code, not
Go stack frames.

Sync runs at the source statement via the real descriptor. The private
BufWriter has 4096 bytes of capacity, and the compiler proves every
pending write remains strictly below it. Thus neither implementation
can bypass the buffer before the explicitly discarded Flush. Flush
makes one real attempt; even on error the Rust buffer is dismantled
without a Drop retry or implicit second flush. Sync and Flush error
results are discarded only where source discards them. Other defers,
arbitrary writers, general Flush error values, concurrent interference
and uncontrolled filesystems are not supported by this proof.

    python3 -I scripts/verify/verify-gbe-writing-files.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

Go and Go-free Rust in both profiles run in separate disposable private
TMPDIRs. The unchanged original is replayed normally and with child-only
file-size limits exercising partial checked WriteFile, partial checked
owner WriteString, and a partial ignored Flush. All recorded file bytes,
permissions, stdout, status and normalized error payloads are checked.
Native-only hardlink and symlink cases target only the verifier's own
sentinels outside the command output directory, and require zero writes.
Six valid-Go translation refusals cover lexical ownership, buffering and
fresh-path restrictions. This does not claim arbitrary output support,
storage durability after process or machine failure, or general Defer.
