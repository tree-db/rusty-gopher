# Seeded Rand native parity and TreeDB's next ordering-test blocker

The full crate in `generated/` is the deterministic replay fixture, not a
TreeDB port. Its 168-line `expected-tape.txt` matched native Go and Go-free
Rust debug and release across six seeded inputs. The tape checks buffered
Read state across interleaved methods, nil and empty calls, independent
instances, and writes through a clipped slice into an independently
observed alias. Removing the pending-byte cache changes the tape.
Existing Uint32/Intn-only output is byte-identical.

The unchanged Go ordering test in pinned TreeDB passed in Go. On the
actual selected package, translation advanced from unsupported Rand.Read
at codec_test.go:70 to the local byte-slice-field record at line 62. That
refusal is atomic; no native Rust TreeDB test result is claimed. This
scope does not include package-global randomness, caller-provided RNG
sources, or any security use.

Run `scripts/verify/verify-seeded-rand-wide.sh BASELINE CANDIDATE` to compare
fresh paired output and complete generated source against this archive.
Run `scripts/verify/verify-treedb-mvcc-ordering.sh frontier BASELINE CANDIDATE NEW_OUTPUT`
to replay the unchanged pinned test and verify the moved first blocker.
The pin and observed proof details are in `REPLAY.json`.
