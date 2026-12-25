// Handwritten source, not generated Go source. Exact Linux amd64 host
// CPUID instruction semantics only. The original Go package registration
// and caller/startup graph remain a separate source/IR obligation.
#[cfg(not(all(target_arch = "x86_64", target_os = "linux")))]
compile_error!("the selected CPUID instruction source is linux/amd64 only");

#[inline]
pub fn asm_cpuid(op: u32) -> (u32,u32,u32,u32) {
    asm_cpuidex(op, 0)
}
#[inline]
pub fn asm_cpuidex(op: u32, sub: u32) -> (u32,u32,u32,u32) {
    // CPUID is required by x86_64. The selected original amd64 assembly
    // loads EAX/ECX, executes CPUID, and returns EAX/EBX/ECX/EDX unchanged.
    let r = unsafe { std::arch::x86_64::__cpuid_count(op,sub) };
    (r.eax,r.ebx,r.ecx,r.edx)
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn original_zero_subleaf_matches_explicit_zero() {
        assert_eq!(asm_cpuid(0), asm_cpuidex(0,0));
        if asm_cpuid(0).0 >= 7 {
            assert_eq!(asm_cpuid(7), asm_cpuidex(7,0));
        }
    }
}
