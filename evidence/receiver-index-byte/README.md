# Borrow the typed receiver's byte suffix for `bytes.IndexByte`

Base compiler: Rusty Gopher `8a3f4e930169a10dacf7ad3aad5cd7d1e88b16eb` (#309). For a stock call with a constant byte needle, the same typed receiver-window proof used by endian reads now reads the buffer and offset together, checks the signed offset against visible length, and uses the existing word scanner on the borrowed suffix. The borrow ends before cursor mutation or constructing the returned slice. The Go error and alias paths are unchanged. A dynamic needle, another offset variable, or any explicit upper bound retains existing lowering. No change to the scanner, Go package or Rust allocation model.

Replay with pinned Go 1.26.3 and Rust 1.93.1 (Linux amd64-v1):

```sh
bash verify-receiver-index-byte.sh /absolute/after /new/qualification
python3 -IB benchmarks/pgio-cstrings/run.py --before /absolute/before --after /absolute/after --out /new/run --cpu 7 --rounds 18 --scale 0.8
python3 -IB benchmarks/tools/check_paired.py /new/run --app-plan benchmarks/pgio-cstrings/verification-plan.json
```

Go-free Rust debug/release and stock Go each produce 663,553 identical witness records (`sha256:1cf8eb296ff37ccce0a3e231ffeeb028cb67d4480e8147237ab0e971fdf45902`); includes shifted, spare-capacity, clipped, nil, valid empty suffix, first and last matches, missing needles and signed/length failures. All 23 unchanged pinned pgx tests independently pass in the three modes. The checked-in translated pgx snapshot changes only the `CString` call site and the reuse of the existing word scan.

Pinned virtual CPU 7 (AMD EPYC 9V74), warmup plus rotating lane order. Host exclusivity isn't guaranteed. Times below are per whole reader batch in nanoseconds (within-run medians); paired wins compare new and old Rust within each round. Allocator events were measured separately, and are unchanged at Go/old/new **0/1/1 per reader** for these two cases.

| Run | Batch | Go | Old Rust | New Rust | Rust paired wins | Paired median improvement |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 11 rounds | 64 | 546 | 1,901 | 1,675 | 9/11 | 12.9% |
| 11 rounds | 512 | 4,425 | 14,668 | 12,472 | 10/11 | 14.7% |
| 18 rounds | 64 | 578 | 2,244 | 1,910 | 15/18 | 14.5% |
| 18 rounds | 512 | 4,909 | 15,515 | 13,383 | 16/18 | 14.4% |

Single-read and error paths have no repeatable material gain; the missing-NUL workload went in opposite directions across the two captures. Full raw observations include these controls and workload checksums. No timing gate, claim of bare-metal isolation, or equivalence to native Go performance.
