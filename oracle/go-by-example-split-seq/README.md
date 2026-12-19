# Direct stock SplitSeq range: qualification plan

Standalone adapter, not first-class Go iterators. Positive covers source/sep
evaluation order, early break and continue, adjacent and trailing empty
fields, arbitrary bytes, multibyte text, malformed/truncated UTF-8, and empty
input with an empty or nonempty separator. Compare raw input/output from
stock Go and generated Rust debug/release with timeouts. Assert the result
uses the real lazy Rust producer. First-class iterator assignment should fail
without a published crate. The full Go by Example iterator lesson is not
executed or claimed.

The grouped-len and open-byte-capacity inputs must first compile in Go.
Assert exit 2, a structured unsupported reason naming the relevant grouped
builtin or unmodeled dynamic string-to-byte capacity, and no output directory.
These controls intentionally put the unsupported operation before the
retained direct range, so graph preflight cannot depend on emission order.
