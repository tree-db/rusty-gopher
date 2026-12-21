# Positive literal-worker rendezvous

The complete runnable middle code block of
[Nan Xiao's Send and receive operations on channel](https://github.com/NanXiao/golang-101-hacks/blob/fbd88aeef1a6d9031fe9b7691966b2d155984981/posts/send-and-receive-operations-on-channel.md)
is preserved in `original.go.in`, removing only its Markdown indentation.
The pinned upstream Markdown Git blob is `4449155ed48db0c5193ae24b616a10464bf9353a`;
the extracted file is 143 bytes, SHA-256
`e1a70acfb528c02002b108a2aedeae5bffccc268d8dba8a249f6a2565204efc2`.
The original MIT license is included unchanged.

One goroutine receives the channel as a function literal parameter and
sends two values on it in sequence. Main discards the first and prints
the second; all sends are received, with no leftover worker work. The
separate synthetic control exercises sender argument placement and
immutable local callable identity. The Core verifier runs only these
ordinary positive cases and archives the exact Go source, source map,
generated Rust, and raw Go/Rust receipts. No change to the fixed Go by
Example or official testdir corpus counts.
