# Native UTF-8 suffix decoding and rune encoding

The ordinary typed calls to `unicode/utf8.DecodeLastRuneInString`,
`DecodeLastRune` and `EncodeRune` lower to small Rust-backed adapters.
They are selected by the checked opaque standard package, signature, and
exact operand types, not the spelling used for an import. Real translated
functions with the same name remain real translated functions. No Go
standard-library source or runtime is bundled for these calls.

Suffix decoding examines at most four trailing bytes, checks the
candidate with the existing Rust raw decoder, and returns its width only
if that decoder consumes the whole suffix. An empty string/slice returns
`(RuneError, 0)` and a malformed suffix consumes exactly one byte. An
encoded U+FFFD has width 3. The byte-slice version borrows its logical
slice without copying or inspecting spare capacity.

Encoding delegates scalar conversion and byte generation to Rust
`char::encode_utf8`. Invalid signed rune values, non-Unicode codepoints,
and surrogates write U+FFFD. As in Go, the destination is checked before
any mutation, against its length rather than capacity. A successful call
writes only the encoded bytes to the original backing store, including
when passed a supported slice view. The verifier compares the bounds
failure and no-write effect, not Rust and Go panic-report text.

The admitted byte-slice operands are plain `[]byte` or literal nil.
Defined slice wrappers, general function values, unproved exposures of
conversion capacity, and ambiguous call/trap ordering are outside this
feature. Type or width information does not extend the underlying
compiler's admitted ownership or pointer forms.

[Replay](../../scripts/verify/verify-utf8-rune-codec.sh) runs the complete fixture in
Go and Go-free Rust debug/release, compares 72,257 independent observations
(including exhaustive 2-byte suffixes), and proves nil, alias/view,
bounds, encoded replacement and fail-closed behavior. A caller may also
supply the pinned untouched `github.com/tidwall/match@v1.1.1` module
checkout: the verifier runs its originals in Go and reports the actual
production/test support gates separately in default and pinned modes.
