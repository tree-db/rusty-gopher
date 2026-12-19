# Unchanged Go by Example URL Parsing

Exact original [URL Parsing](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/url-parsing/url-parsing.go)
and its mechanical Rust adaptation are attributed to Mark McGranaghan
under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/)
as documented by the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).
Go 1.26.3 Linux/amd64-v1 and Rust 1.93.1 were pinned. The full original,
generated Rust, Go/native raw stdout, and checksummed source/profile
controls are retained. Some outputs contain invalid UTF-8 by design.

The original and three additional pure lexical controls each match
actual Go byte-for-byte in Rust debug and optimized (opt-level 2),
including aliases, decoded names/raw query bytes, IPv6 zones, default
map ordering, absent user/port and explicit empty port. No network
operations or requests were performed. This is a bounded literal/typed
adapter, not a general net, URL, DNS or dynamic-query translation.

Seven unchanged valid-to-compile Go controls refuse atomically in the
transpiler. The predecessor and explicit heap-profile refusals are
separate (nine total). The native runtime independently rejects two
synthetic nonempty query-limit override settings in each Rust profile
and accepts the documented last-empty override in each profile. Two
runtime unit tests passed. Only the test harness's trailing blank
line is omitted in the archive, if present; program stdout is raw.

Reproduction using the exact compiler paths/hashes in provenance.json,
a fresh output directory and unchanged upstream snapshot:

    python3 -I verify-pure-url.py UPSTREAM OLD NEW NEW_SHA RECEIPT_OUT
