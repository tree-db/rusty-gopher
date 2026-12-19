# Immediate hexadecimal parse of a byte window

The same TreeDB metadata validator calls `strconv.ParseUint(string(raw[1:5]),16,16)` for each Unicode escape and does it again for the low half of a surrogate pair. Although the conversion already borrowed the byte window while copying into a Go string, that string still allocated both a Rust Vec and an Rc. Escaped JSON is a real supported feature; its prevalence in production is not measured here.

For a direct, built-in conversion from a plain byte slice to a string immediately consumed by the exact 16/16 parse adapter in ordinary production code, the compiler now evaluates the slice expression once, then borrows it only until the parse finishes. One to four ASCII hexadecimal digits fit in u16 and return without creating a Go string. All other cases, including invalid bytes, plus signs, empty input and long/overflowing values, use the original parser and own their rendered errors. The base and bit width are constant. Other bases, separately stored strings, distinct named types, test and generic specializations stay on their previous path. Nothing returns a borrowed string.

| Same seven real-API cases | Before ns | After ns | Paired after/before | Faster pairs | Rust allocs before→after |
|---|---:|---:|---:|---:|---:|
| Small valid object |119|128|1.110|5/12|2→2|
| Plain quoted 8 KiB |18,250|18,247|1.087|4/12|1→1|
| 128 ordinary escapes |2,803|2,613|0.946|7/12|1→1|
| **64 escaped UTF-16 surrogate pairs** |**11,610**|**4,287**|**0.343**|**12/12**|**257→1**|
| Early invalid JSON syntax |432|422|1.018|5/12|1→1|
| Early invalid UTF-8 |15|11|1.006|6/12|0→0|
| Late invalid UTF-8 |398|391|0.993|6/12|0→0|

Branch-containing workload only: 128 calls × 2 removed allocation events. The other cases never reach the optimized calls. Do not call this a general JSON speedup or multiply it by the earlier validator results. Some controls are noisy, not equivalent by proof of equal wall time. Separate process medians and paired ratios need not agree. Each Go original and both compilers used the same frozen source, pinned CPU and 12 balanced rounds; three allocation rounds ran separately. Go timings are in `observed-hex/summary.csv`.

A rejected implementation used `from_utf8` followed by Rust’s `from_str_radix` for short inputs plus a compatibility fallback. Surrogate pairs improved, but in independently linked binaries two unchanged controls slowed materially: early JSON syntax ×1.75 and late UTF-8 ×1.90. A shared-binary control with matched offsets mostly eliminated this difference (×0.92/0.93, ten paired rounds). This suggests code or data layout influenced those measurements; it does not pinpoint the CPU mechanism. The final variant validates ASCII and computes the value in one short loop; no padding or layout targets are embedded in the compiler.

Reproduction, in addition to the earlier suite under README.md:
```sh
python3 benchmarks/strictjson-borrow/run.py --before /absolute/parent/go2rust --after /absolute/candidate/go2rust --out /new/run --rounds 12
python3 benchmarks/tools/check_paired.py --paired-effects --app-plan benchmarks/strictjson-borrow/verification-plan.json benchmarks/strictjson-borrow/observed-hex
bash benchmarks/strictjson-borrow/verify-hex.sh /absolute/candidate/go2rust
bash verify-real.sh
```
The original differential oracle checks the borrowed and owned parse results (including error bytes) on 9,050 inputs against native Go. The additional translated fixture compares all 65,536 valid four-digit values, an offset view, an effectful input producer, a retained error after mutating its input, a separately stored Go string, decimal fallback and invalid-bound panics in both Rust profiles.
