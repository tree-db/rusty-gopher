# Staged direct slice-record field assignment

The compiler admits a single ordinary assignment from a two-index view of
a direct plain local scalar slice into a direct slice-header field of a
named value record in a plain local record slice. The row and view bounds
are builtin-int locals or nonnegative integer constants. No callbacks,
computed indices, promoted fields, pointer records, address-taken operands
or three-index views are added by this packet.

The Rust code snapshots the destination's slice header and raw index,
finishes the entire RHS view, and only then checks the destination index
and mutates exactly one field in the live backing. No record copy/replace,
extra deep clone, source borrow, or user call takes place during the
write. This follows the existing checked indexed-store two-phase rule;
Go 1.26.3 SSA's ordinary assignment evaluates RHS before computing the
final indexed field address. The verification compares which operation
fails, not a general claim of byte-identical panic payloads or exit codes.

    python3 -I scripts/verify/verify-indexed-record-slice-field.py EXISTING_COMPILER NEW_EVIDENCE

The source-only package adds four positive/fault replay cases and three
Go-valid pre-emission refusals. It targets one genuine production
obstruction at line 177 of the unchanged github.com/kylelemons/godebug/diff
source, not the next implicit pointer-receiver call or the complete
original package/test suite.
