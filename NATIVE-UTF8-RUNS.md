# Typed native UTF-8 run repair and byte-boundary predicate

The adapter supports the exact standard functions strings.ToValidUTF8 and
unicode/utf8.RuneStart. Typed package identity and the selected stock-library
metadata are checked, including grouped selectors and aliased imports.
Ordinary evaluation of both cleanup arguments takes place once, even if the
input is already valid and the replacement will not be inserted.

The implementation preserves bytes, not just Unicode text. Rust UTF-8 chunks
recognize the same valid prefixes; adjacent invalid chunks are coalesced until
actual valid bytes intervene. Go inserts one replacement for a maximal invalid
run. A valid encoded RuneError is actual text and splits the run. Replacement
bytes are copied literally (including zero and malformed UTF-8), and the valid
input path returns the original value without allocating a replacement buffer.
RuneStart only excludes bytes of the form 10xxxxxx: 0xff or an overlong lead
byte still passes the predicate. It is not a UTF-8 validator.

Run verify-native-utf8-runs.sh with an explicit compiler path. The self-authored
oracle checks raw Go and Rust outputs in debug and release, all boundary-byte
predicates, and the order and exact count of operand side effects. It includes
empty and invalid replacements, valid RuneError, adjacent differing malformed
units, truncated tails, and deterministic arbitrary bytes. Guards exercise
typed identity, cross-file grouped-builtin refusal, and enclosing trap order.
Isolated native controls exercise either adapter alone, checking that repair
can adopt its output bytes without opting into the shared string layout and
that the boundary predicate does not add any repair helper or constructor.
A separate coexistence case checks that repair reuses the one owning
constructor when DecodeRuneInString already selects shared storage.

The optional verified downstream witness is documented and hash-pinned in
oracle/native-utf8-runs/boundedtext.source. Supply the original pinned
aipermission backend module directory as the second argument to check the
complete unmodified package and its ordinary original native unit, without
vendoring that dependency. Go's fuzz seed runs and native ordinary unit
coverage are reported separately. An isolated fixture pass is not a
downstream-package pass.
