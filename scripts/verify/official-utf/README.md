# Original Go UTF-8 decoding replay

This is an independent original-program qualification, not a change in the
#391 or #393 cohorts. Go 1.26.3 commit
`2dc996f71b0ebafb77e64433e58333e049488a3c`, unchanged `test/utf.go`,
compares string and byte-slice decoding against an array of six expected
runes. At compiler `9f23037c` it passes native Go and refuses translation at
line 57, column 10: `utf8.DecodeRune(a[i:L])`. This adapter consumes the
visible bytes of that slice; it does not translate the full UTF-8 package.

On Linux/amd64 with Go 1.26.3 and Rust 1.93.1:

```sh
scratch=$(mktemp -d)
CGO_ENABLED=0 GOAMD64=v1 go build -p 2 -trimpath -buildvcs=false -o "$scratch/go2rust" .
python3 -IB scripts/verify/official-utf/verify.py "$scratch/go2rust" "$(git rev-parse HEAD)" "$scratch/proof"
```

The original must pass the stock testdir harness, direct Go, and
source-linked Go-free Rust in both profiles. The separate renamed 14-row
trace distinguishes malformed/truncated width 1, empty width 0, and a valid
U+FFFD width 3. An offset slice cannot read visible capacity past its length
and a later read sees an intervening write through the original backing
array. The entire 5-byte sentinel array is printed after both reads. A
Go-valid defined byte-slice type must be rejected before any Rust output;
that control is not an upstream coverage pass.
