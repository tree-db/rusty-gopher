# Linux: replace the running process

The unchanged [Exec'ing Processes example](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/execing-processes/execing-processes.go) used to refuse the first import (`os`). In the qualified Linux/AMD64 profile, it now builds a native command that **replaces its own process image**. It neither spawns a child nor invokes a shell. The executable selected by PATH is not compiled, bundled, or launched by the transpiler. It must be a trusted executable, just as for the Go command.

The frontend checks package and function objects from stock Go 1.26.3 (`os/exec.LookPath`, `os.Environ`, and `syscall.Exec`), variable identity for each operand, slice types, both error tests and the actual builtin `panic`. It accepts a single source command, one constant basename, a nonempty unkeyed slice of constant byte strings and the process's own environment. Argument and environment declarations can be reordered. Package names, variable names, filenames, program names, options and argument bytes are not baked in. It does **not** support general `os/exec`, pipelines, subprocess spawning, dynamic arguments, slash-containing names, arbitrary error handlers, initializers, or general syscall translation. The existing opt-in readable-layout surface still refuses these imports.

The runtime searches PATH using Go's lexical path cleaning and effective executable-access checks; an empty PATH is different from an empty component of a nonempty PATH. A relative lookup result is rejected. It uses direct `execve` with the original argv[0] and the Go-normalized, ordered byte environment, not `execvp` or shell fallback. The default command profile requires Linux x86-64 GNU, a working `faccessat2`, and no `execerrdot` override. Unsupported runtime profiles fail explicitly rather than guessing. A found executable can still fail during image replacement, as in Go.

## What actually ran

Exact baseline: `48c836e42bc2209f42bbf79a3c2ef818eb6b4a1e` (#331). Go 1.26.3 Linux/AMD64-v1, Rust 1.93.1 debug/release, Cargo offline, absent Go on the Rust compiler path and on each program's execution PATH. Original Go source blob `7ac83008ce612569ade2877ac2d52fed45a45fc2`. Build and run the checked-in replay with the executables and pins on your machine:

    python3 -I -B scripts/verify/verify-gbe-exec-replacement.py OLD_GO2RUST NEW_GO2RUST PINNED_GOBYEXAMPLE FRESH

* Real GNU coreutils ls on an isolated test directory: identical stdout, stderr and exit. The replay pins the tested ls hash rather than silently using a different utility.
* A trusted native argument/environment recorder verified original PID, raw argv (including a deliberately different argv[0]), environment order/invalid UTF-8/duplicates, cwd, stdin, an extra passed descriptor, binary stderr, default SIGPIPE and exit status 37. PID is checked against each actual launcher, not simply stripped from outputs.
* Missing/unset/empty PATH, an executable after unusable entries, relative/empty components, lexical cleanup, invalid ELF (ENOEXEC) and NUL in argv (EINVAL) all match Go. Negative input fixtures are never executed. Error-output qualification uses GOTRACEBACK=none and writable standard descriptors; it does not reproduce Go's goroutine stack traces or arbitrary signal/resource-limit configurations.
* 13 Go-vs-Rust runtime cases in each Rust profile, one explicit runtime profile refusal in both, 9 compile-time refusals. One upstream tutorial addition, not 13 new tutorials. See the [run log](../../evidence/gbe-exec-replacement/replay.log) and [binary/source hashes and observations](../../evidence/gbe-exec-replacement/observations.json). No timing/speedup claim.

A separate full default admission run of the checked-in 85-lesson audit moved **77/85 to 78/85**. The sole changed row was this lesson. All 77 previously admitted crate directories, including manifests, were byte-for-byte identical; none of the seven other refusals changed. This is an emission count, not a claim that all 78 have matching runtime oracles. See the [complete output digests](../../evidence/gbe-exec-replacement/full-cohort.json).

## Correctness recheck on #332

Independent composed compiler SHA-256
`c8e40e262abe8703e1447c575f07b302b828e3bf3bcca9759ed9a4fffe3aa060`:
root Go vet/tests and all 13 replay cases in both Rust profiles pass again.
The tested command's full assembled Rust is under
[evidence/gbe-exec-replacement/generated](../../evidence/gbe-exec-replacement/generated).
The full 85-row emit comparison above is pinned to #331.
