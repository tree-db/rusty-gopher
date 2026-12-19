# Scoped callback and unchanged Ring native verification

After an executor recycle, the compiler was rebuilt directly from hosted
main `460e7d3b8735496367211d5933d6ebcbc498dd9e` plus the accepted source
delta. Local source commit `5d38b48cd7930a1389b5be0712fa0d531889ba50`,
tree `c36e8885688b444a06fac8066124c685c5dab014`. The rebuild reproduces
the original qualified compiler SHA-256
`2d080e5a14c936498aabda7df39ced3d127148b95134ee9901ba52946f84be69`.

`./verify-recursive-any-callback.sh COMPILER NEW_DIRECTORY` qualifies two
separate paths. The unmodified, source-hash-pinned Go 1.26.3
`container/ring` production file emits one Rust source counterpart
deterministically and compiles. The independent consumer source in
`oracle/recursive-any-callback/ring-api.rs.in` links the generated
library without Go and exercises every exported Ring operation, including
splitting/relinking rings, preserved node identity, tagged payloads, and
quiet vs panicking nil callbacks. All seven stdout observations from the
pinned native Go reference exactly match Rust 1.93.1 debug and release;
SHA-256 `0e2b87c5e72b0b295a1bde74dd4059664761d5950ff9bb6967755b2da58c08ad`.

A translated Go command independently exercises static callback dispatch
and inline mutable scalar captures; its four raw output rows agree in
all three runtimes (SHA-256
`bfb8d3041db4b4471b0ef5d8ac6024ea7fd9113a84d20a5698e32c194db8ad73`).
The live nil callback prints its payload preparation and panics in both
Go and Rust after that marker, while an empty traversal with nil is quiet.
Three Go-valid misuse cases fail closed before creating an output crate:
escaping a callback formal, deferring a callback, and capturing an
addressed scalar.

All 15 original stock Go unit/example roots pass in Go, and zero yet
run in Rust. Both original-suite mode and a Len-only example selection
still refuse at the captured scalar callback in the original test helper
on `ring_test.go:36` during helper collection. No source changes to
`container/ring` are made and no original-suite claim follows from the
external API driver.
