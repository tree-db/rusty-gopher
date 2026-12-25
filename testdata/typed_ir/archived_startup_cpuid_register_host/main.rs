mod cpuid_kernel;
use cpuid_kernel::{asm_cpuid,asm_cpuidex};

fn emit_cpuid(op: u32) -> u32 {
    let (a,b,c,d)=asm_cpuid(op);
    eprintln!("cpuid {} 0 {} {} {} {}",op,a,b,c,d);
    a
}
fn emit_cpuidex(op: u32,sub: u32) -> u32 {
    let (a,b,c,d)=asm_cpuidex(op,sub);
    eprintln!("cpuidex {} {} {} {} {} {}",op,sub,a,b,c,d);
    a
}
fn main() {
    let basic=emit_cpuid(0);
    emit_cpuidex(0,0);
    if basic>=7 {
        emit_cpuid(7);
        let max=emit_cpuidex(7,0);
        if max>=1 { emit_cpuidex(7,1); }
    }
    let extended=emit_cpuid(0x80000000);
    if extended>=0x80000004 {
        emit_cpuid(0x80000002);
        emit_cpuid(0x80000003);
        emit_cpuid(0x80000004);
    }
}
