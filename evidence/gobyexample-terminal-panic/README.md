# Unchanged terminal Panic replay

Unchanged Go by Example Panic and two raw/display controls matched stock Go 1.26.3 with GOTRACEBACK=none and Go-free Rust 1.93.1 debug/release. They terminate with status 2 and never reach the enclosed file operations. The adapter proves exact typed terminal builtin string panic in a closed main, not general panic unwinding, recovery, output stack traces, or file APIs. Eight adversarial Go cases were compile-only; the wrong-status mutant was caught. This is a separate controlled-failure qualification, not an ordinary successful-command audit result.

Compiler source 73e47ab28e70ed68fee4cc98c77beae3c45b3a81, tree ab4699b80616507ae34641afc4b8450d20eace8c. The source and generated runtime are in this archive. See the replay verifier for pinned binary inputs and all raw controls.
