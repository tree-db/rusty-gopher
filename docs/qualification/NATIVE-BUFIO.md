# Native buffered byte I/O (subset)

Stock typed Bufio constructors and supported direct calls lower through actual Reader/Writer interfaces, not a lesson-specific implementation. Reader owns one retained buffer, compacts unread bytes before refilling, preserves an underlying (n, error) as a pending error until buffered bytes are consumed, returns a shared Go slice for ReadSlice, and recognizes buffer-full and no-progress semantics. Writer buffers pending writes, flushes explicitly, keeps unwritten bytes after a short underlying flush and retains the same error identity. Re-wrapping an already-buffered exact interface reuses its handle if large enough, comparing against the requested size before default/minimum normalization.

Scope: NewReader/Size, Read/ReadByte/ReadSlice, Buffered, Size, and NewWriter/Size, Write/WriteByte/Flush, Buffered/Available/Size. No Scanner, Reset or io.Copy fast path. The underlying interface is invoked outside the state borrow; leaf-owned custom I/O adapters may observe valid callback counts, slice lengths and capacities. Buffered handles stored on shared fields after construction and non-leaf boxed receivers are refused to prevent shared-ownership cycles. Arbitrary re-entrant mutation is not a qualified behavior. Bad counts produce deterministic Rust panics, not a claim of matching malformed streams' full incidental panic text. Named buffered fields use typed shared handles. No wholesale bufio source rewrite.

The verifier attempts unchanged mime/quotedprintable production and original-suite translation and writes actual outcomes. Import or field progress is not native parity. A standalone emitted command tests actual Reader/Writer state, prior buffer identity and updates. Separate transport probes compare scripted short reads with EOF, buffer-full, no-progress, retained short writes and sticky flush behavior.

Run `./scripts/verify/verify-native-bufio.sh COMPILER NEW_EVIDENCE` from the repository
root with the pinned toolchains. The current Bufio implementation uses the
builtin identity-bearing text-error ABI. When the selected package graph
also activates the alternate tagged I/O error ABI (including scoped
`errors.Is` / `fmt.Errorf("%w", ...)`), the compiler refuses before emitting
a crate rather than producing incompatible Rust sentinel types.
