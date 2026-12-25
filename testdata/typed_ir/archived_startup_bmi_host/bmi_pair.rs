// Explicit handwritten startup capability kernel for the Linux/amd64
// host profile. The selected original assembly uses CPUID leaf 0 and
// leaf 7/subleaf 0, EBX bits 3/8. No CPU support is assumed at compile
// time. No foreign object, pointer, callback, or application is entered.
#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("the pinned startup capability adapter requires linux x86_64");

fn decode_bmi_pair(mut read: impl FnMut(u32, u32) -> (u32, u32)) -> (bool, bool) {
    let (max_basic_leaf, _) = read(0, 0);
    if max_basic_leaf < 7 {
        return (false, false);
    }
    let (_, ebx) = read(7, 0);
    (ebx & (1 << 3) != 0, ebx & (1 << 8) != 0)
}

pub fn bmi_pair() -> (bool, bool) {
    decode_bmi_pair(|leaf, subleaf| {
        // x86_64 has CPUID. This bounded query has no memory operand;
        // unsupported leaf 7 is guarded by the actual leaf-0 result.
        let value = unsafe { std::arch::x86_64::__cpuid_count(leaf, subleaf) };
        (value.eax, value.ebx)
    })
}

#[cfg(test)]
mod tests {
    use super::decode_bmi_pair;

    #[test]
    fn exact_leaf_guard_and_independent_feature_bits() {
        for max in [0, 1, 6] {
            let mut calls = Vec::new();
            assert_eq!(decode_bmi_pair(|leaf, subleaf| {
                calls.push((leaf, subleaf));
                assert_eq!((leaf, subleaf), (0, 0));
                (max, u32::MAX)
            }), (false, false));
            assert_eq!(calls, vec![(0, 0)]);
        }
        for max in [7, 8, u32::MAX] {
            for (mask, expected) in [
                (0, (false, false)),
                (1 << 3, (true, false)),
                (1 << 8, (false, true)),
                ((1 << 3) | (1 << 8), (true, true)),
            ] {
                let mut calls = Vec::new();
                assert_eq!(decode_bmi_pair(|leaf, subleaf| {
                    calls.push((leaf, subleaf));
                    if leaf == 0 {
                        (max, u32::MAX)
                    } else {
                        assert_eq!((leaf, subleaf), (7, 0));
                        (0, mask | (1 << 31) | (1 << 5))
                    }
                }), expected);
                assert_eq!(calls, vec![(0, 0), (7, 0)]);
            }
        }
    }
}
