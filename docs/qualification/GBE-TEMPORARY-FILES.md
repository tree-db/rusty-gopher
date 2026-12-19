# Temporary Files and Directories in an isolated private root

The unchanged [Go by Example Temporary Files and Directories lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/temporary-files-and-directories/temporary-files-and-directories.go)
uses the same authentic checked-error, owned descriptor, and restricted
output-root model as Writing Files. This is a default translation on
Linux x86-64 GNU LP64 for the closed command, not arbitrary temporary
paths or generalized Defer.

The generated command requires an explicitly supplied, canonical,
caller-owned mode-0700 TMPDIR that is initially empty and stable. It
has no ambient public `/tmp` fallback. The directory descriptor is
verified before reading it and anchors all operations. Both generated
temporary names insert a process-randomized 32-bit number in plain
decimal at the last `*` or append it when no wildcard is supplied.
The Rust standard library supplies randomized state; there is no
promise about exact Go randomness or cryptographic strength. Real
exclusive create/mkdir and bounded collision retry ensure names do not
clobber entries. The one child, under the owned directory descriptor,
also uses exclusive creation. Mode bits match stock creation before the
process umask. No extra libc binding was introduced.

The AST proof admits exactly one new file and one new directory, an
immutable one-component child path, literal byte writes, and the two
authentic registered cleanup calls in source order. Unknown aliases,
explicit unrelated directories, mutable objects, unknown child paths and
callbacks refuse. Checked errors are held until the registered cleanup
runs last-in-first-out. The native cleanup checks recorded device/inode
and type and removes only its own tracked file, its one tracked child and
the resulting empty directory. It never recursively deletes directory
contents or deletes untracked entries. A metadata-only descriptor retains
the new directory's identity even when umask removes access bits.
Cleanup tries empty-directory removal first, then reopens the same
directory for reading before touching its one known child. Like stock
RemoveAll it leaves a nonempty unreadable directory in place. This is
not a sandbox against concurrent mutation by another same-UID process. It preserves supported
panic first-line payload/exit 2 and prior output, not Go stack frames.

    python3 -I scripts/verify/verify-gbe-temporary-files.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

The verifier gives each Go/Rust subprocess a fresh synthetic private
root and checks real pathname output (including wildcard placement,
raw label bytes, and the u32 domain), cleanup after success, and exact
checked partial-write failure and cleanup before and after the directory
defer is active. Child-only limits force real OS write errors without
needing any external device or filesystem. Two non-root umask witnesses
also verify checked permission failure and ignored, permission-limited
cleanup against the unchanged Go binary. A nonempty root is refused
without changing its synthetic sentinel. Six valid-Go negatives check
atomic translation refusal. Only normalized temporary prefixes, suffixes
and error labels are published with the complete generated Rust source.
