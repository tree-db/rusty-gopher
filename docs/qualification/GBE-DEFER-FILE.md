# Defer: one checked close on a privately created file

This lowers the unchanged Go by Example `Defer` command (pinned upstream
`0383d41ee84bd75e07cd5603944af1613477f421`). The proof is a whole-command
checked shape, not recognition of the lesson's function names. It accepts a
single private typed owner, three exact direct helper calls, one ignored
`fmt.Fprintln` of a builtin constant string, and one checked deferred Close.
The three messages and file contents retain raw bytes. The native write can
partially fail without preventing the deferred close, as in Go. The real
native close is checked once after the closing message. The process stdout
and stderr are writable in this profile. There is no general panic-unwind,
recover, generic defer scheduling, dynamic file ownership, or filesystem
compatibility claim.

Uses the Writing Files profile's existing exclusive, initially empty,
caller-owned mode-0700 absolute Linux TMPDIR and descriptor-anchored
`create_new` leaf. Existing regular files, hardlinks and symlinks cannot be
truncated. No other path or file effect is supported. This narrower model does
not claim ordinary Go `os.Create` semantics on general existing paths, or
Go's process startup/SIGPIPE behavior on closed standard streams.

    python3 -I scripts/verify/verify-gbe-defer-file.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE [BASELINE_COMPILER]

The verifier compiles untouched pinned Go and independently runs Go-free
native Rust debug/release. Every execution is inside a disposable private
directory. It checks actual successful and partial/zero writes (isolated
child limits with SIGXFSZ ignored), exact mode, file bytes, stdout, stderr and
exit status, plus renamed private helpers/imports and raw bytes. Native-only
sentinels verify the intentionally stricter refusal of pre-existing regular,
hardlink, and symlink leaves. All contrary Go fixtures are compile-only and
must be rejected by the transpiler before output. A real close-error injection
is not claimed; the normal exit exercises the real close on the proven valid
sole descriptor and partial/zero write tests still show the deferred message
and successful close/exit.
