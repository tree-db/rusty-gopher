# Unchanged Go by Example Mutexes

The unchanged [Mutexes lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/mutexes/mutexes.go)
and mechanical Rust adaptation are attributed to Mark McGranaghan
under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/),
as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The original and a fresh renamed control with overlapping workers, an absent
zero-iteration key, raw invalid UTF-8 and signed overflow matched stock
Go 1.26.3 Linux/amd64-v1 in Go-free Rust 1.93.1 debug and optimized opt-level 2.
There are ten executions per program per mode. The emitted Rust runs actual
scoped threads, locks the shared counter map for each increment, and joins
before reading it. This is not general support for sync.Mutex or WaitGroup.

Six Go-build-only mutations fail translation without publishing output:
captured alias, foreign unlock, early unlock, output in a worker,
waiting on the wrong group and reading the map before waiting.
The predecessor and explicit non-default append profile also refuse.
Original and mutated Go, full generated Rust crates, raw stdout and exact
diagnostics are included. With the recorded compiler/tool identities:

    python3 -I verify-native-mutex-counters.py UPSTREAM OLD NEW NEW_SHA RECEIPT_OUT
