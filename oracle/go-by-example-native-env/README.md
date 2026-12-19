# Unchanged Go by Example Environment Variables

The [unchanged original](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/environment-variables/environment-variables.go)
and mechanical translation are attributed to Mark McGranaghan
under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).

Qualified for pinned Go 1.26.3 Linux/amd64-v1 and Go-free Rust 1.93.1 Linux x86-64 GNU. The native command copies its own startup environment exactly, then models only the allowed command-local effects. It does not mutate process-wide libc environment, spawn subprocesses, depend on named files, or emulate Go runtime diagnostics. Writes to GODEBUG refuse; unrestricted os or concurrent/external behavior is not claimed.

Both the unchanged Go lesson and an independent aliased, repeated-write/read program match native Rust debug and opt-level 2 on four synthetic execve vectors: ordinary ordered entries, duplicate/invalid-UTF8/empty-key/bare entries, a bare key with a later assignment, and an empty vector. There are 16 Go/Rust stdout comparisons plus nine exact atomic refusals. Raw bytes, full translated Rust and original source are included. The verifier never passes the caller's real environment to a benchmarked lesson.

    python3 -I verify-native-env-command.py UPSTREAM OLD NEW NEW_SHA OUT
