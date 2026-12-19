# Go by Example Signals: closed signal cancellation

The unchanged [Signals](https://gobyexample.com/signals) lesson (Mark
McGranaghan et al., CC BY 3.0) is pinned to upstream
`0383d41ee84bd75e07cd5603944af1613477f421`, blob
`f90682ec022bdd8a756e97a8e24b8ced1d92fdb3`, SHA-256
`ae3085f94eda7c2199a167f73628efaf8e3e0b17904abace594103a29008a50b`.

An ordinary whole command proves the exact stock
`signal.NotifyContext(context.Background(), ...)` call, a single deferred
stop, the owning `Context.Done` wait, and the exact `context.Cause` displayed
after it. At most two distinct exact stock constants `SIGINT` and `SIGTERM`
are supported, alone or together. Other calls are only exact literal or
blank `fmt.Println`. Names and import aliases are not significant.
Cause output is determined by the actual delivered signal, not mapped to
a canned transcript or sleep. There is no generic context, channel,
deadline, arbitrary signal registration, or callback ABI.

The native Linux x86-64 GNU LP64 command blocks the proved signals on its
single thread, waits with synchronous libc `sigwait`, and restores the
inherited mask at the original deferred-stop boundary. The bounded
execution profile assumes ordinary writable standard streams, default
incoming dispositions for the selected signals and at most one selected
process-directed signal after observable readiness and before return.
It does not model competing delivery order, sends before readiness,
Go runtime signal handling for other signals, inherited signal-ignoring
shell policy, or event delivery after exit. The runtime does not alter
handler dispositions, send signals or affect other processes.

    python3 -I scripts/verify/verify-gbe-signals.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

The verifier builds unchanged Go once and default-generated, Go-free
native Rust debug/release. Every actual execution is in a disposable
working directory with a pinned direct child identifier. It holds back
the signal after exact readiness, rejects a child which exits or produces
premature output, sends precisely the requested signal by Linux pidfd to
its own child, and checks the named cause, stdout ordering, empty stderr
and status. A renamed singleton variant exercises raw labels and the same
real signal mechanism. Eight contrary Go fixtures are build-only and
must refuse atomically. The verifier never signals an unrelated PID or
process group and keeps full sources, output and receipts, not binaries.
