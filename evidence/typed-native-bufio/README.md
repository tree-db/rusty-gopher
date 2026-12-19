# Typed native buffered I/O

Exact composed compiler source 845ef0bee1403cc200643713b758aa267444f237 and compiler SHA-256 ae89175c2895b18587d92a60a4f69928159824e1d0c61891f3499f5c6929bc01. Publication changes only the verifier fixtures and evidence, not compiler implementation.

Run `verify-native-bufio.sh COMPILER NEW_DIRECTORY` using Go 1.26.3 and Rust 1.93.1. A source-driven Go command exercises live buffered Reader and Writer values, ReadSlice, shared handles returned from constructors, buffering and flush behavior. The command emitted byte-identical Rust twice. Go and native Rust debug/release produced identical 8ef063f455baeaa7e6f41aaffe3fc31e951ea8dbda56fbab908171eb2779cdce byte output. The earlier draft positive used seeded bytes.NewBuffer and combined a slice read with sibling calls; existing fences correctly prevented those shapes. The checked-in Go fixture uses the already-supported zero-value bytes.Buffer writer and explicitly ordered metadata reads without changing expected Go behavior.

Cycle and direct-bypass capacity Go controls executed successfully and then both refused atomically in the compiler. In the independently executed detached transport comparison, 14 native Rust debug/release rows matched stock Go, including short reads/writes, delayed EOF, accessible still-valid ReadSlice alias, callback observation and caller capacity during bypass. This separate runtime test is not the definition of emitter acceptance.

Unchanged stock mime/quotedprintable passed its seven Go unit/example roots. Production and test modes both made it beyond the unsupported bufio import and now stop at reader.go line 40: zero-padded hex in fmt.Errorf is still unsupported. No claim of an unchanged native Rust quoted-printable package or complete bufio API.
