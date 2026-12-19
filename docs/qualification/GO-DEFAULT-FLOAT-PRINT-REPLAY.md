# Default floating-point `fmt.Println` replay

On Go 1.26.3 linux/amd64 v1 and Rust 1.93.1, the unchanged Go by Example [Values source](../../upstream/gobyexample-values-0383d41/SOURCE.md) runs through ordinary default translation. Go and Go-free Cargo debug/release produced the same 61 bytes of stdout (SHA-256 `90dac0fd80d35c93328962afc4b7d67bb95c507fd7f575253a5f4b5dd49111c4`). The [whole emitted Rust crate](../../generated/go-example-values) is checked in, with the expected stdout recorded separately from the emitted files. It is a mechanical adaptation of the attributed original lesson. The shortest-decimal routine adapts Go 1.26.3 Dragonbox; its BSD license and patent grant accompany the crate.

This change is restricted to ordinary direct `fmt.Println` statements with discarded results and builtin scalar operands, including at least one builtin float. It does not admit `fmt.Print`, arbitrary format strings, `fmt.Stringer` dispatch, generic specializations, or float printing from selected test files. The no-output refusals guard nonconstant parenthesized builtins, an early trap/call-order counterexample, and a selected physical test-file leak. The mixed edge fixture also compares raw non-UTF-8 bytes, argument evaluation order, both widths, and `NaN`, infinities, signed zero, subnormals, and exponent thresholds.

```sh
go build -trimpath -buildvcs=false -o /tmp/go2rust .
DUPE=$(mktemp -d)
cp oracle/go-default-float-print/go-bit-format-oracle.go.in "$DUPE/oracle.go"
go build -trimpath -buildvcs=false -o "$DUPE/oracle" "$DUPE/oracle.go"
GO_SHORTEST_FLOAT_ORACLE="$DUPE/oracle" bash scripts/verify/verify-go-default-float-print.sh /tmp/go2rust /path/to/pinned-gobyexample
```

The Go by Example root must contain the original `examples/{values,constants}` source pinned at `0383d41ee84bd75e07cd5603944af1613477f421`. The verifier checks both file hashes, compares raw stdout, and puts only Rust/compiler-linker tools on native Cargo's `PATH`. The independent Go oracle uses `strconv.AppendFloat` with Go's default shortest decimal format, and feeds raw IEEE bits into the **emitted** `fmt.Println` paths. Across 518,204 binary32 and 645,790 binary64 rows per mode, debug and release both matched the Go stdout SHA-256 `9032462384e1128e49844c96410aadd064ea0632ba715ad91b38b5ca08903468`. The corpus includes built-in edge neighborhoods and deterministic bit samples; it is not exhaustive.

The unchanged **Constants** lesson still refuses at `math.Sin` under defaults. The separate sample replay `VERIFY_CONSTANTS_HOST_TRIG=1 ...` opted into Rust host trigonometry; Go/stdout and both emitted Rust profiles matched for the single lesson (SHA-256 `2b7c39482a16f5096df84a4e91a1697e8d3ea473e4e50e8313bc9687eb02b536`). This is not general host-sine parity or a second default-covered lesson.

`scripts/verify/verify-go-example-arrays-values.sh` runs both unchanged lesson verifiers, checks emitted Arrays and Values against their complete archived crates, and compares a same-package command with separate array and float `Println` statements. A single `Println` mixing an array with a float is not yet covered and must refuse atomically. Pass the same pinned compiler, corpus root and optional `GO_SHORTEST_FLOAT_ORACLE` environment setting as above. On the Methods-qualified base, the same script also verifies the pinned Methods crate byte-for-byte, compares its original stdout in both native profiles, and retains its grouped-builtin refusal.
