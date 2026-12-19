# Reading Files on an isolated regular-file input

This default-admission candidate targets the unchanged [Go by Example Reading Files lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/reading-files/reading-files.go)
under stock Go 1.26.3 Linux/amd64-v1. It does not translate every file
API, Defer, other stream types, or any writing.

The compiler proves a closed straight-line ordinary command. A checked
stock call must bind its error and immediately invoke the exact typed
local helper whose whole body is panic-on-non-nil. A single real Rust
File owns the descriptor and cursor; a checked Read or ReadAtLeast
borrows only a private fresh bounded byte buffer, and its returned count
proves the corresponding displayed prefix. Seek uses the native cursor,
including current- and end-relative movement. The private fresh bufio
view can do one terminal Peek before Close. Read-ahead acts on the real
cursor, but neither the peeked storage alias/capacity nor the cursor after
Peek can be observed. Escape, owner aliasing, live reading after creation
of the buffered view, reassignment, and unproved error consumers are
outside the gate.

The host contract is a stable private absolute TMPDIR with no `..`
components and no concurrent replacement, a bounded ordinary regular
file at a literal single child component, and writable stdout. This runs
without a special translation flag; the caller provides the ordinary
input at runtime. No-follow metadata rejects a stable non-regular or
symlink leaf before opening it; a missing file retains the Go opening
error. The native open also uses no-follow/nonblocking flags and checks
the resulting descriptor again. ReadFile is bounded to 1 MiB. The scope includes ordinary
short reads, missing file, EOF, unexpected EOF, Peek EOF, and the pinned
ordinary read/seek error mapping. The fatal check writes the exact
supported first-line panic payload to stderr, preserves prior stdout
and exits 2; Go's runtime-dependent stack frames are not reproduced.
A public/nonprivate TMPDIR, symlinks, device or other special files,
concurrent filesystem modifications, Linux file leases (including an
`EAGAIN` on nonblocking open), and unknown OS errors are outside the proof.
The native implementation deliberately does not retry with a blocking open. This profile is not a generic filesystem sandbox.

    python3 -I scripts/verify/verify-gbe-reading-files.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

The verifier copies the unchanged source into a private disposable
module. Every native and Go observation gets its own mode-0700 TMPDIR
and entirely synthetic input; the upstream checkout and real user files
are never used as data. It checks seven original cases, a separate
two-case fixture with read-ahead and ReadAtLeast returning more than the
minimum, one native-only rejection of a synthetic private FIFO, and six
valid-Go atomic translation refusals. It saves complete
Go-free generated crates, raw stdout, and normalized first-line error
receipts rather than private temp paths or native stack data.
