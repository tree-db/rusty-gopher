# Unchanged Go by Example Timeouts and Text Templates

Both lessons are pinned to Go by Example commit
0383d41ee84bd75e07cd5603944af1613477f421, actual stock Go 1.26.3
Linux/amd64-v1 and Go-free native Rust 1.93.1. The exact compiler,
source and verifier identities are in provenance.json. Both compile
under the stock default profile. This is not general concurrency
or text/template porting.

- **Timeouts:** Unchanged Go and both native Rust profiles printed
  "timeout 1" followed by "result 2", with actual waits of approximately
  3.005–3.007 s. Alternate output preserves raw NUL/invalid bytes in the
  renamed, reversed-arm control. Actual causal alternatives and measured
  lower bounds are in timeouts/summary.json, not inferred from exact
  ordering. All seven Go-valid out-of-scope fixtures refused atomically.
  Six linked timer runtime tests passed; both positive native programs in
  each Rust profile also refused explicit legacy runtime mode. The unit
  test harness log omits exactly one trailing blank line; program streams
  and the measured timings are kept intact. The optimized Rust
  run uses the verifier's opt-level=2, not Cargo's default opt-level=3.
- **Text Templates:** Original and held-out, independently selected dynamic
  cases match actual Go stdout byte-for-byte in debug and release, with status
  0 and empty stderr. Covers raw bytes, source replacement and concat,
  whitespace trimming, struct/map/missing key, dot-in-range, dynamic data,
  and reparse. Go authenticated seven unsupported inputs; the previous
  compiler and explicit non-stock profile refusals are separately recorded.
  Held-out stdout has NUL and invalid UTF-8 deliberately, so the raw
  artifacts are marked binary.
- **Adjacent emission only:** Both full Timers and Line Filters generated
  crate trees match the prior native-certified artifacts byte-for-byte.
  They were not rerun natively here.

Run the pinned exact verifiers with both existing compiler binaries and an
unchanged upstream checkout, using fresh output directories:

    python3 -I verify-modern-timeouts.py UPSTREAM NEW NEW_SHA TIMEOUTS_OUT
    python3 -I verify-gbe-text-templates.py OLD NEW UPSTREAM TEMPLATES_OUT

Original sources and mechanical Rust adaptations of [Timeouts](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/timeouts/timeouts.go)
and [Text Templates](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/text-templates/text-templates.go)
are attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/)
as stated in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).
