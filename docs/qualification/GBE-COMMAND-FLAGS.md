# Closed stock flag commands

Admits the unchanged Go by Example Command-Line Flags and Command-Line
Subcommands programs at upstream `0383d41ee84bd75e07cd5603944af1613477f421`
through one bounded typed path. It is not a general flag module, CLI framework
or general os adapter. The accepted graph is one ordinary entry point under
Go1.26.3 Linux amd64-v1 and the default append profile, with the normal
process-entry argv vector containing argv[0]. The prepared replay includes
empty and invalid UTF-8 argv[0] strings. No actual tool or user environment
is read by the generated runtime.

Recognized Go calls are stock `flag.String/Int/Bool`, literal definitions of
the corresponding local `*flag.FlagSet` methods, one scalar string local used
as the sole `StringVar` target, `Parse`, and printing scalar values or Args with
stock `fmt.Println`. Flag sets use the stock implicit global and explicit
literal-name ExitOnError policies. A branch with `len(os.Args) < 2` and a
terminal literal `os.Exit` proves the ordinary index-1 string dispatch and
tail at index 2 safe; grouped selectors are typed. All statements are proved
before installation. No flags or addresses escape, no reassignment, init,
custom Usage, parse error observation, Go user callback, other process
operation, or attempts to combine with another runtime mode.

Native raw argv parsing matches both dashes, `--`, first positional argument,
exact bool spellings, Go base-0 int/underscore/range precedence, last duplicate
provided value, and missing/undefined/invalid flag diagnostics. It keeps
stderr/error and usage formatting, default/short help indentation and bytes,
and exit statuses 0, 1 (or the checked source `os.Exit` literal) and 2. The
only generated effects are stdout, stderr and that terminal process exit.
Parity is scoped to writable standard output and error descriptors. The
current Rust adapter ignores write failures; behavior on a closed output
pipe, including Go's SIGPIPE behavior, is tracked separately in #252 and
is not a parity claim here. The native parser and primitive int adapter
implement the pinned Go 1.26.3 rules; their attribution is in
THIRD_PARTY_NOTICES.md.

Qualification (source-only until run): on pinned Go1.26.3/Rust1.93.1, pass
before/after compiler binaries, the pinned upstream checkout (or byte-pinned
extracted tree) and a fresh receipt path to `python3 -I scripts/verify/verify-gbe-command-flags.py`.
It verifies source hashes at the original example paths. Each example is
built in a separate synthetic module containing only its original Go file.
The verifier checks old refusals and compares complete raw stdout, stderr
and exit status against both Go-free Rust profiles, with identical synthetic
argv and empty env. Additional commands exercise bool help, defined -h, raw
labels and defaults, multi-arm byte dispatch, quoted usages and range
overflow versus malformed-digit precedence. The receipt stores
machine-readable rows and the full emitted Rust.
