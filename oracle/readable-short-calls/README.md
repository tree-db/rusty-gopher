# Readable same-package calls

Readable Rust uses a private `use super::…` when an ordinary direct Go
function call targets a different file in the exact same compiled package
and the desired short name is unambiguous in the destination leaf. No
external-package, selector, method, indirect, or synthetic test entry
call is imported by this rule. A collision in any local scope, Go import
alias, or Rust module leaves the original qualified path in place. The
existing Go visibility and Rust group re-exports are unchanged. Legacy
layout byte output and the one-to-one source mapping are unchanged.

The private `isPrime` fixture is called six times from `TestBelowTwo` and
translates with one `use super::is_prime;`. The collision file has a Go
alias and a local with the same source-shaped name; the qualified call
survives there. The external package keeps real owner and dependency
qualifiers, including the augmented Go test package's public helper.
