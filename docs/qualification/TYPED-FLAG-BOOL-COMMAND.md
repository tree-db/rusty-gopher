# Bounded ordinary typed command-line Bool flags

This ordinary default-layout typed-IR command profile owns one actual
direct `flag.Bool(name, defaultValue, usage)` and a subsequent direct
`flag.Parse()` in the original entry block. The flag name and usage are
checked constant printable ASCII strings, with a valid nonempty flag
name and one-line usage without backquoted parameter names. The Bool
result is the address of a fresh Go boolean slot, retained by the
checked command-line state, not a copied boolean value. Other selected
local packages are supported only through independently owned stock
and local initialization edges. Archive, test, library, readable and
manual profiles, indirect/deferred calls, custom FlagSet/Value/Usage,
multiple registrations/Parse, and unowned flag observers still refuse.

The candidate is anchored to complete selected Go 1.26.3 linux/amd64/v1
flag source, the same configured importer and canonical checked package
objects, exact original stock Args observations and user source/IR
calls and pointer result storage. The existing authenticated iter stock
action precedes the selected flag action; the latter runs before the
actual entry source initializer. It constructs the sealed command-line
state from the same existing raw process Args descriptor used by later
ordinary caller loads. Parse samples the current shared Args suffix
and advances its private header; it does not rewrite raw os.Args or
resample host arguments. Default Usage reads the current argv0, not
the startup-captured FlagSet name. Only the exact four stock flag Args
observations can enter the existing process-Args receipt.

The restricted process owns independent existing canonical fmt/os.Args
and direct os.Exit operations. The new flag effect receipt checks the
canonical stock Stderr/Output/default Usage and formatter/error/exit
source closure and excludes additional selected stream observers. The
runtime retains distinct private error sentinel identities and the
actual Bool slot, formats malformed bytes through the existing scalar
Go quote implementation, and performs each actual logical stderr write
separately. It then executes the independently owned process exit
boundary for help (status 0) and flag syntax/value errors (status 2).
No Go-visible error interface, general File/Writer, custom formatting
callback, arbitrary global flag object, or allocator/GC identity is
granted by the private representation.

The parity scope is **writable stdout and stderr**, as for the
existing bounded fixed-format command path. Write/flush errors are
discarded; closed-pipe EPIPE/SIGPIPE behavior, arbitrary inherited
descriptor startup, panic stack identity and Go allocation counts are
not claimed. The original upstream d2h command is not embedded in this
test or claimed translated by these authored controls.

The normal compiler roots verify the actual generated source/stock
receipt, exact linked Rust source roster, actual native Go outputs and
Go-free Rust 1.93.1 debug/release outputs for two authored real
two-package commands. Controls include shared argument backing and
boolean aliasing, first positional and '--', repeated booleans,
help/error statuses and raw malformed UTF-8, and independently checked
invalid adjacent source/physical IR. Mandatory hosted qualification
must actually execute all new roots with no skips.
