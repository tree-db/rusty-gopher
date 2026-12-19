# Go by Example: Recover

Supports one leading direct deferred handler in an ordinary executable, with
a proved closed acyclic graph of void functions. The handler compares the
builtin `recover()` result against nil and prints the original builtin string
payload plus optional constant strings. Ordinary calls, conditional blocks,
empty returns and normal stdout effects are kept; the post-panic body is not
executed. Raw string bytes survive the actual unwind, including empty strings,
NUL, invalid UTF-8 and newlines. The proof does not claim general `defer`
semantics, arbitrary panic values, Go stack traces, recovery through a helper,
or exported library recovery. An unknown Rust unwinder payload is rethrown,
not treated as a Go string.

With a prebuilt candidate, run:

```sh
python3 -I scripts/verify/verify-gbe-recover.py GOBYEXAMPLE_SNAPSHOT /path/to/go2rust COMPILER_SHA256 NEW_OUTPUT
```

The harness verifies the pinned original source hash, runs the unchanged
lesson and separate bounded controls under stock Go 1.26.3, and compares the
exact byte streams and exit code against debug and release Rust 1.93.1 after
deleting the staged Go source. It uses a Go-free native PATH. Negative controls
prove their Go behavior before requiring localized diagnosed atomic refusal.
