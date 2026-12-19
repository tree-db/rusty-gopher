# Go by Example: Base64 Encoding

Unchanged production witness: [Go by Example, Base64 Encoding](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/base64-encoding/base64-encoding.go), SHA-256 `d7829f6e593ead8c7290f4c136ba4a2a4bcd21c689c75b154fdc0f5bd9fdb9c0`.
Upstream Git blob: `d5a0b9b1f21a574f2d42f8d6642bbe96bfae5a3e`.
The replay does not redistribute the lesson.

Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1; no network or external crate
required. Only direct ordinary production calls on stock, unchanged padded
`encoding/base64.StdEncoding` and `URLEncoding` are supported:
`EncodeToString([]byte)` and `DecodeString(string)`. No variable rebinding
or escape, method value, custom alphabet, strict or raw encoding, streaming,
or newly admitted concrete error type assertions.

The decoder keeps Go's exact raw corruption offset, partially decoded
bytes, non-nil output, capacity from the original input length, and zero
unused bytes. Go's two default encodings are not strict about unused pad
bits. A comparable tagged error preserves equality for a repeated offset
and differs from a separate text error with the same message.
The Go source identity, BSD license, and patent grant accompany generated
support. The Rust core is a narrow adaptation of Go's scalar behavior.
A crate that normalizes whitespace or only exposes a whole-input result
cannot by itself replace this compatibility contract.

Run with an already built candidate compiler:

    python3 -I oracle/go-by-example-base64/verify.py /path/to/go2rust /path/to/gobyexample

By default the runner reads the exact path from the pinned Git commit, not
the checkout's working tree. For the stripped pinned source tree from the
Go by Example cohort audit, opt in explicitly:

    python3 -I oracle/go-by-example-base64/verify.py --snapshot /path/to/go2rust /path/to/audit-upstream

Snapshot mode has no Git revision traversal. It accepts only the known file
path and exact bytes, checked against both the pinned Git blob identity and
SHA-256; missing or changed sources fail before compilation. The runner
reports which source mode supplied the lesson.

The pinned original and an independent raw-input tape must agree in
Go-free native Rust debug and release. The runner joins original Go source
digests and counterparts, checks fixed capacity/offset/identity answers,
and requires atomic scoped refusals. This source-only packet does not yet
claim the replay has passed.
