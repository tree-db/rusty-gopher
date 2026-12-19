# Native flat record stdout

The complete, unchanged [Go by Example: Structs](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/structs/structs.go) lesson now translates with default settings. Its stdout and empty stderr match Go 1.26.3 byte for byte in Rust 1.93.1 debug and release. The isolated Rust processes have neither Go nor the original Go source. The previous compiler refused the very same original at line 29 without creating an output crate.

The adapter stages arguments once, in the verified Go order. A value argument is snapshotted before the following call; a pointer argument keeps only its pointer value and sees the pointee's fields after all argument effects. A separate native control checks both behaviors in the same call, as well as nil pointers, zero values, NUL, and malformed UTF-8. The adapter emits Go's braces and spaces and copies raw string bytes.

This is not general reflection or formatting: only ignored-result, direct statement calls to the standard `fmt.Println` in an ordinary command are admitted. Records are methodless and flat (boolean, integer, and string fields). Tagged, embedded, container-valued and custom-formatted records are not admitted. Named methodless record pointers use the existing pointer representation. Nine Go-valid cases require atomic refusal, including ambiguous address-taken reads next to a mutating call, grouped builtins, sibling trap order and unknown byte capacity. The separate shared-order fence may reject a case before the record-specific fence.

[Generated Rust](../../generated/go-by-example-structs) · [Raw proof, original and control sources, and full generated control](../../oracle/go-by-example-structs/proof)

To replay from a checkout of the upstream pin, with Go 1.26.3 and Rust 1.93.1 installed:

```sh
go build -trimpath -o /tmp/go2rust-structs .
python3 -I scripts/verify/verify-record-stdout.py /tmp/go2rust-structs /path/to/gobyexample
sha256sum -c oracle/go-by-example-structs/proof/SHA256SUMS
```

The verifier accepts a third argument for a new evidence directory. The previous and new compiler also give identical Errors and Slices crates under both default mode and the explicit pinned heap profile; this is a no-drift comparison, not a separate performance claim.
