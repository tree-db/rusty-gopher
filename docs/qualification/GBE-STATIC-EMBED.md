# Closed static embedded assets

Targets the untouched Go by Example Embed Directive command and assets
at 0383d41e, on the default pinned Go1.26.3 Linux amd64-v1 profile.
Source-only stage; no native build or test yet. One closed command may
declare embedded strings, readonly byte values, and static embed.FS.
It may consume them via stock builtin print with one string argument,
and read an existing FS member with a literal path and discarded error.
Other statements, escaping handles, mutation, observing the error or
runtime filesystem functions stay outside the accepted surface.

The registered Go EmbedFiles and EmbedPatterns inventory is reconciled
with bounded rooted reads of canonical exact or leaf-glob paths. No
symlinks, folders selected as assets, external paths, loose globs,
hidden paths, oversized payloads, or uncertain per-variable match are
accepted. A Linux amd64 compiler pins the root and each directory with
descriptor-relative no-follow lookup. Assets are first opened for metadata
only; only a bounded regular inode can then be reopened through the
kernel-controlled procfs descriptor directory. Device/inode, mode, size,
link count, mtime and ctime are checked against the original descriptor
before and after the read, and root, names and glob matches are
revalidated before emitting. Go's separate source and metadata loader
still expects a stable source tree; this is not a whole-input filesystem
transaction. Linux procfs access is required, and non-Linux/amd64
compiler hosts refuse this narrow adapter.
The generated Rust assets are native raw byte constants, and the
separate emitted operations write bytes to stderr exactly as Go's
builtin print in this profile. No Go, source files, dynamic file
lookup, or runtime asset filesystem access is needed in Rust.

Replay validates exact original file and asset identities, determinism,
the per-file asset manifest and raw stderr parity for both Rust native
profiles, removing the Go source and assets before compiling Rust.
An additional immutable raw NUL/malformed-byte fixture and four
Go-build-only atomic refusals are independent of the original.

The Linux/amd64 helper unit uses a private directory and checks raw regular
bytes, symbolic parent and leaf refusal, FIFO refusal, the byte limit, and
ordinary content change between metadata selection and the read. Run it
with `go test -run '^TestStaticEmbedPinnedAssets$' -timeout 30s .`; this
is separate from the native Go/Rust program replay.
