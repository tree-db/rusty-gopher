Complete unchanged root package from
[eaxis/levenshtein 6175ac1b8db0a670f6cb1efb666abd73503b1017](https://github.com/eaxis/levenshtein/tree/6175ac1b8db0a670f6cb1efb666abd73503b1017),
[canonical tree 76db9ca](https://api.github.com/repos/eaxis/levenshtein/git/trees/76db9caed0589d0b59f69bc8c6145e5959137aa2).
The original selected Go source, original test, original module and small
repository metadata are unmodified. See its original MIT `LICENSE`.
Only the manifest and this note are local additions.

Its three comparator dependencies are used by omitted benchmarks.
Two dependencies have the same selected source blobs as the canonical
Arbo and Trifles files archived with agnivade v1.2.0:

- [arbovm/levenshtein 48b4e1c0](https://github.com/arbovm/levenshtein/tree/48b4e1c0c4d0b8b1864f1bd2cd31bb20147e4636),
  source blob `7cccfe43201ff0d241670131bacfe3b7102e727c`.
- [dgryski/trifles/leven 5ecb8eef](https://github.com/dgryski/trifles/tree/5ecb8eeff266132d2144a508556306292639f99e/leven),
  source blob `08ae6d4a48277c4b35d9c2657a69c99815d8d70b`.

The third dependency, [agnivade/levenshtein v1.2.1](https://github.com/agnivade/levenshtein/tree/813c5d3147488182a4d0d6aea81fc9f28d330cc1),
has the same production source blob `861f409dd2b7aab0a75eba029de391c877cc244a`
and module blob `f71f642b7f47cb1df49b1287dc56fc014c4eb1e6`
as v1.2.0. Its only production import, `unicode/utf8`, is an import-free
stock leaf already in Go's `testing` graph. Both compiled archives are
checked for initialization tasks before omission. The verifier replays
both unchanged unit roots in Go and Go-free Rust, with the two fuzz
seed roots qualified in Go only. No original source or test is edited.
