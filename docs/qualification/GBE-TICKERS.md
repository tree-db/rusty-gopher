# Native modern Tickers

This is a closed, reusable native request/response graph for the unchanged
[Go by Example Tickers](https://gobyexample.com/tickers) command (Mark
McGranaghan et al., upstream CC BY 3.0). Pin:
`0383d41ee84bd75e07cd5603944af1613477f421`,
`examples/tickers/tickers.go`, blob
`d9615d3170ee88f83b2910d443e138c9247bd2eb`, SHA-256
`9dfd404595ed484a3f4e19ec9ab712d2d3451d2555f75197c94296af234d532f`.

The typed proof verifies one private stock `time.NewTicker` with a bounded
positive constant period; one nonescaping, bidirectional, zero-capacity
bool done channel; and one loop whose select has exactly the typed ticker
receive and a terminal done receive. Each tick prints a literal raw label
and its exact received stamp. The only additional receiver operation admitted
is a proved bounded sleep after the print. The main sleeps, calls that
ticker's stock Stop, optionally lingers, sends a real done handoff, then
prints a literal terminal line. No general select/default/restart, cloned
ticker/channel handles, stream escape, or Rate Limiting claim.

The worker waits on real monotonic deadlines and a synchronized done event.
It consumes an explicitly ready deadline on the ticker phase, advancing
past elapsed periods without queuing missed ticks. Stop revokes stale,
unaccepted ticks without closing a channel. A tick already received may
finish printing after Stop but before the done handoff. The bool send is
acknowledged only by the returning receiver. Main does not drain or join
background work. The program does not promise identical schedules or
counts versus Go; resource starvation can legitimately defer readiness.

Each accepted stamp uses real SystemTime and a monotonic-before/after
bracket, correcting back to the scheduled Instant as in stock `sendTime`.
A bracket must be at most 200 µs wide; its midpoint bounds clock-pairing
uncertainty to 100 µs rather than charging arbitrary preemption to the
deadline. At most eight samples within a 20 ms measured retry window are
attempted; no narrow sample means a profile refusal, never a fabricated
stamp. The monotonic suffix is the real deadline relative to this process's
native starting Instant, not an equality target between processes.
Ordinary host wall clock stability, writable stdout, the representable
stock monotonic wall window, and matching local TZif data are prerequisites.
Formatting uses the same bounded zone authority as
[the local clock seam](GBE-LOCAL-SWITCH-CLOCK.md) and additionally retains
the actual zone abbreviation (including an applicable fixed footer).
Second-level zone offsets and unnamed zones are rejected rather than
guessed. Stock Go 1.26.3 linux/amd64-v1, module Go >=1.23, and synchronous
timer mode are required; legacy runtime timer settings fail closed.

## Replay

```sh
python3 scripts/verify/verify-gbe-tickers.py /path/to/go2rust /path/to/pinned/gobyexample /new/evidence
```

The unchanged source runs with actual system local time and unset GODEBUG
in native Go and Go-free Rust debug/release. A deliberately slow receiver tests phase
coalescing, renamed typed source, three extra timezone settings and a raw
label. An early Stop fixture leaves a long real quiet window after Stop;
its external bounded interval establishes that Stop precedes the first
deadline. The validator brackets actual Unix wall samples and process
monotonic times, checks final line ordering, and independently rebuilds the
time text in stock Go at the UTC nanoseconds reconstructed from each
actual line. It does not demand exact tick counts or cross-process times.
The reference executable is separate; Cargo and Rust run without Go or the
original source. Five deterministic/causal native controls cover
coalescing/Stop, acknowledged done, timezone/clock text, a preempted clock
sample, and bounded correlation starvation. Synthetic unit samples exercise
the same correlator as the genuine clock path and are not live-clock
qualification. Targeted mutants verify the controls distinguish broken
behavior.
The verifier also captures legacy runtime refusals, eight valid-Go shape
refusals, and one valid old-module refusal. Normal generated crates and
raw transcripts are archived unmodified.
