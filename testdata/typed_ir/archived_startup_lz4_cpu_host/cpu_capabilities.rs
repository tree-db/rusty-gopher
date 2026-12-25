// Explicit handwritten bounded host CPU capability adapter.
// Exact selected source cpu_amd64.s uses CPUID and guarded XGETBV
// only. These functions query the current Linux x86_64 host; they do
// not execute AVX operations, prefetch memory, or link a native object.
#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("the pinned startup capability adapter requires linux x86_64");

fn decode_avx2(
    mut cpuid: impl FnMut(u32, u32) -> (u32, u32, u32),
    mut xgetbv: impl FnMut(u32) -> u64,
) -> bool {
    if cpuid(0, 0).0 < 7 {
        return false;
    }
    let (_, _, ecx) = cpuid(1, 0);
    if ecx & 0x1800_0000 != 0x1800_0000 {
        return false;
    }
    // Never execute XGETBV without the exact selected source guard.
    if xgetbv(0) & 6 != 6 {
        return false;
    }
    let (_, ebx, _) = cpuid(7, 0);
    ebx & 0x20 != 0
}

fn decode_prefetchw(mut cpuid: impl FnMut(u32, u32) -> (u32, u32, u32)) -> bool {
    if cpuid(0x8000_0000, 0).0 < 0x8000_0001 {
        return false;
    }
    let (_, _, ecx) = cpuid(0x8000_0001, 0);
    ecx & 0x100 != 0
}

fn cpuid(leaf: u32, subleaf: u32) -> (u32, u32, u32) {
    let regs = unsafe { std::arch::x86_64::__cpuid_count(leaf, subleaf) };
    (regs.eax, regs.ebx, regs.ecx)
}

pub fn avx2_available() -> bool {
    decode_avx2(cpuid, |index| unsafe {
        // The exact OSXSAVE + AVX source condition dominates this call.
        std::arch::x86_64::_xgetbv(index)
    })
}

pub fn prefetchw_available() -> bool {
    decode_prefetchw(cpuid)
}

#[cfg(test)]
mod tests {
    use super::{decode_avx2, decode_prefetchw};
    use std::cell::RefCell;

    #[test]
    fn exact_avx2_guard_order_and_bits() {
        for max in [0, 6, 7, 8] {
            for ecx in [0, 1 << 27, 1 << 28, (1 << 27) | (1 << 28)] {
                for xcr0 in [0, 2, 4, 6, 7] {
                    for ebx in [0, 1 << 5, u32::MAX] {
                        let calls = RefCell::new(Vec::new());
                        let actual = decode_avx2(|leaf, subleaf| {
                            assert_eq!(subleaf, 0);
                            calls.borrow_mut().push((leaf, false));
                            match leaf {
                                0 => (max, 0, 0),
                                1 => (0, 0, ecx),
                                7 => (0, ebx, 0),
                                _ => panic!("unexpected CPUID leaf"),
                            }
                        }, |index| {
                            assert_eq!(index, 0);
                            calls.borrow_mut().push((index, true));
                            xcr0
                        });
                        let guard = max >= 7 && ecx & 0x1800_0000 == 0x1800_0000;
                        let os_state = guard && xcr0 & 6 == 6;
                        assert_eq!(actual, os_state && ebx & 0x20 != 0);
                        let mut expected = vec![(0, false)];
                        if max >= 7 { expected.push((1, false)); }
                        if guard { expected.push((0, true)); }
                        if os_state { expected.push((7, false)); }
                        assert_eq!(*calls.borrow(), expected);
                    }
                }
            }
        }
    }

    #[test]
    fn exact_prefetchw_extended_leaf_guard_and_bit() {
        for max in [0, 0x8000_0000, 0x8000_0001, 0x8000_0010] {
            for ecx in [0, 1 << 8, u32::MAX] {
                let mut calls = Vec::new();
                let actual = decode_prefetchw(|leaf, subleaf| {
                    calls.push((leaf, subleaf));
                    match leaf {
                        0x8000_0000 => (max, 0, 0),
                        0x8000_0001 => (0, 0, ecx),
                        _ => panic!("unexpected extended CPUID leaf"),
                    }
                });
                assert_eq!(actual, max >= 0x8000_0001 && ecx & 0x100 != 0);
                let mut expected = vec![(0x8000_0000, 0)];
                if max >= 0x8000_0001 { expected.push((0x8000_0001, 0)); }
                assert_eq!(calls, expected);
            }
        }
    }
}
