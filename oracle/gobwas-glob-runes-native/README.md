# Unchanged Gobwas/glob util/runes

The [pinned source](https://github.com/gobwas/glob/tree/5ccd90ef52e1e632236f7326478d4faa74f99438/util/runes) is verified by Git blob SHA; repository license included. Its two unchanged Go files emit a Rust file for each source file. Native Go and Go-free Rust debug/release pass TestIndex, TestLastIndex, TestIndexAny and TestEqual, exercising 46 original fixture rows. Twelve upstream benchmark functions intentionally do not run. This is not the whole Gobwas project.

Independent verification uses renamed direct and forwarded callbacks, live malformed/Unicode data, and an intentionally failing case whose actual Go and Rust %q diagnostic marker matches byte for byte. Ten Go-buildable out-of-scope mutations then fail translation with exact locations and diagnostics. Test output hashes and all relevant generated Rust are included.

    python3 -I verify-rune-constructor-tables.py COMPILER SHA PINNED_SOURCE_DIR OUT
