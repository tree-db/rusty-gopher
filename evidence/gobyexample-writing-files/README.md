# Unchanged Writing Files native replay

- Default Linux/x86-64, Go 1.26.3 and Rust 1.93.1, Go absent from both generated Rust build profiles.
- Native procfs is required. All file operations were on new owned, mode-0700 synthetic test directories.
- Go, Rust debug, and Rust release match for normal execution and three real partial-write/failure paths. Rust additionally refuses links in the output root without changing them or their targets.
- Six changed Go witnesses are rejected before publication. The unchanged Reading Files verifier passes against the same compiler.
- Compiler source commit: `1b31b82f29b16b7918bbf34e3a5e4dfdff9d6824` (tree `a44db94f9ddb237be0da49693408bff073a5aee6`). See the receipts for identities and outcomes.
- Replay with `python3 -I verify-gbe-writing-files.py COMPILER PINNED_GOBYEXAMPLE OUTPUT`.
