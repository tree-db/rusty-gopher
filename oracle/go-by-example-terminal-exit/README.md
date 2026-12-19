# Native Exit lesson

The unchanged Go by Example Exit command at `0383d41e` has identical
status 3 and empty stdout/stderr under pinned Go 1.26.3 and Go-free
native Rust 1.93.1 debug/release. It maps file-for-file from `exit.go`
to `src/ported/exit.rs`. An independent alias/raw-byte witness preserves
`before raw\xff second\n` on stdout and exits 73 without invoking
either deferred call.

Each original path and content hash was verified. Both admitted
programs emit deterministically twice; the complete generated Rust and
raw-byte/status receipts are included. Three valid-Go controls prove
actual eager defer argument evaluation, a conditional exit, and a dynamic
status remain outside the supported graph. The old compiler refuses the
original; the new compiler refuses the opt-in heap variant atomically.

This supports only a closed terminal exit with a constant status and
side-effect-free defer registration. Writable output streams only; no
claim for broken pipes, general defer semantics or the separate Defer
lesson. All commands used empty process environment; no Go or original
source tree was available during the native Rust build/run.
