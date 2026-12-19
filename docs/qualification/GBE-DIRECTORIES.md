# Closed owned Directories

This file describes a bounded native graph for the unchanged
[Go by Example Directories](https://gobyexample.com/directories) command
by Mark McGranaghan et al. (upstream CC BY 3.0).
The origin is commit `0383d41ee84bd75e07cd5603944af1613477f421`, file
`examples/directories/directories.go`, Git blob
`23ed14898556f48c9a5396e2808d05844bea0172`, SHA-256
`3d749420f9cacda2ab10eda7d96ec6afda60be05cdec596c2ee7000fe255c7be`.

## Authority and scope

- Run on the qualified Linux x86-64 GNU LP64 profile with pinned stock Go
  1.26.3 linux/amd64-v1, sufficient descriptors, ordinary writable stdout and
  a stable caller-owned mode-0700 current directory explicitly named exactly
  by a canonical absolute `TMPDIR`. Use an ordinary case-sensitive filesystem
  where distinct raw-byte names resolve to distinct entries (no case folding
  or Unicode normalization), with no append-only or immutable attributes
  on the private root or its descendants. This is a caller contract, not a
  runtime test for filesystem flags or name policy. An unexpected alias is
  never truncated; exclusive creation may conservatively refuse it. On a
  special filesystem, an unrecognized removal error can leave the owned
  tree in place rather than broadening cleanup. The command opens only actual
  cwd for its root, does not enumerate it, and never creates another root.
  Pre-existing top names, including unrelated nearby paths, are not reused,
  truncated, or removed. The descriptor links are the process's own
  `/proc/self/fd` entries, not arbitrary proc data.
- The typed whole-command proof certifies a new literal one-component
  `os.Mkdir`, then the immediately registered `defer os.RemoveAll` of
  that exact relative leaf. The enclosed known tree has at most 64 nodes
  and depth eight. Every recorded write is exclusive to a previously
  uncreated, one-component leaf of a proved owned directory. Paths cannot
  escape, alias, include untracked intermediate names or perform arbitrary
  method calls. There are no symlinks/rename/chmod/concurrent actors in the
  admitted program; inode matching and no-follow opens are defensive, not
  a hostile-writer sandbox.
- A directory must really exist before it is read, walked or entered.
  Supported logical `Chdir` only descends through proved known directories
  or ascends through proved ancestors; actual search permissions are
  checked at each relevant descriptor. The command cannot otherwise observe
  global cwd and therefore never changes the host process cwd. Relative
  filenames use the current logical directory until changed again.
- `ReadDir` enumerates the actual tracked directory. A raw name from its
  dirents must already be in the ledger before looking up no-follow
  metadata. The runtime rejects unexpected, missing or replaced entries
  and sorts retained names by raw bytes. The exact direct stock
  `filepath.WalkDir` callback prints a literal prefix, the original relative
  pathname, and real directoryness, or returns the identical non-nil error.
  Walking is pre-order; children are visited in byte order and not before
  the parent's callback. There are no general callback/error observers,
  filesystem reads outside the graph, or SkipDir/SkipAll support.
- On normal completion and supported checked errors, only inode-identical
  tracked descendants are eligible for cleanup. The ignored Go defer
  resolves its captured **relative** name from the logical directory at
  execution. If an error occurred after descending and before moving back,
  the path resolves to no tracked entry and is not touched. If a checked
  error occurs before returning to root, the sandbox owner retains the
  actual tree the Go program leaves. There is no generic recursive delete:
  use a bounded private ledger, an authenticated read reopen for directories
  that cannot be removed empty, and individual unlink/rmdir operations.
  Unknown entries are neither opened nor removed. Panic parity means the
  first error payload, prior stdout/side effects, and status 2, not stack traces.

## Replay

```sh
python3 scripts/verify/verify-gbe-directories.py /path/to/go2rust /path/to/pinned/gobyexample /new/evidence
```

Run unchanged Go and native Rust debug/release in separate disposable private
cwd/TMPDIR locations. Every normal listing and walk byte must match; each
successful command must clean its own entries. A raw-name heldout inserts
invalid UTF-8 names in reverse order. A real POSIX file-size limit triggers a
checked partial write after descending, checking prior output, exact error,
status and left-behind hierarchy, including the partial bytes. An existing
top directory sentinel survives a real exclusive-create error, and a
mismatched TMPDIR/cwd refuses before writing. A separate native-only
synthetic insertion into a disposable copy must be rejected when enumerated
while the unknown file remains untouched and known siblings clean up.
That copy is a verifier mutation, not unchanged source coverage.
Ten valid Go source controls must refuse before publishing an output.
Full emitted crates are saved unmodified; Rust uses locked offline Cargo
after the oracle source and executable have been removed.
