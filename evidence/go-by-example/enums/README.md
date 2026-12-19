# Pinned Go by Example: Enums

The unchanged pinned lesson translates under the stock default feature
profile (`--tests omit --postprocess none`). Stock Go and Go-free native
Rust in debug and release print the same 15 bytes: `connected\nidle\n`.
All exit successfully with empty stderr. The emitted program contains
the original default branch and uses the same typed path as the separate
reachable-panic control.

On the same exact candidate compiler:
- The reachable panic control and stock Go both return exit code 2,
  evaluate the argument effects once, and agree byte-for-byte on stdout
  and the terminal no-trace error message (including raw NUL, invalid
  UTF-8, and tab-indented embedded newlines). A Go observer of a
  recoverable panic sees `error`, not `string`, and that distinct graph
  is refused without generated output. The terminal verifier checks six
  stock-valid refusals.
- The independent private static lookup replay passes literal,
  present-empty/missing, comma-ok, raw bytes, same-leaf and cross-leaf
  shadow, exact evaluation, and seven stock-valid refusal controls.
- The independent total Stringer stdout replay passes byte rendering,
  synchronous operand staging, genuine String method identity, and
  eight stock-valid refusal controls.
- Unchanged Maps and Range emitted crates and manifests match the
  previous native-qualified Maps stack byte-for-byte. No new native
  runs of these unchanged artifacts are asserted here.

The terminal lowerer is a closed-command boundary, not general
`panic(error)` recovery or Go stack-frame emulation. The test makes no
speed claim. Reproduce with the two exact toolchains listed in
[`profile.txt`](profile.txt):

```sh
bash verify-go-by-example-enums.sh /path/to/go2rust /path/to/gobyexample/examples/enums/enums.go
bash verify-static-nominal-string-map.sh /path/to/go2rust
bash verify-nominal-stringer-stdout.sh /path/to/go2rust
```
