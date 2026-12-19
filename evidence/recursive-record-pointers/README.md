# Verified recursive record pointers

Exact local combined compiler source aeea5b64ecd4464528df3edd010ef6e23f7e9733 and compiler SHA-256 7d43fce1840df9c51cd5727be64027e699399375da27ee831f03fb45ed07c98c. Follow the repository-root command ./verify-recursive-record.sh COMPILER NEW_DIRECTORY.

The pinned Go 1.26.3 controlled program translates deterministically and its nine observations match generated Go-free Rust 1.93.1 debug/release byte for byte. Tests cover same-type recursive links, nil, aliases, relinking, direct and explicitly dereferenced shared fields, and ordinary scalar updates. Output SHA-256 1dee7622bef3ab2243fdcf0dc4fa225f20f482056ec5304818acb0d959edc431. A separate Go-only recover fixture checks nil explicit reads and that the RHS runs before a nil explicit store traps. The generated runtime probe tests nil, cycles, identity and last-handle teardown; slots are retained while a root survives, not general Go GC. Five Go-valid unsupported inputs refuse atomically.

Unchanged container/ring's 15 original Go unit/example roots pass. Neither original Rust production nor test mode emits a crate: stock Ring carries an any payload beyond this tranche, and its tests use captured callbacks. A passing compiled scalar-backed topology is not a port of the stock package.
