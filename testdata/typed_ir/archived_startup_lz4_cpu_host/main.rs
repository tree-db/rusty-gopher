mod cpu_capabilities;

fn main() {
    let avx2 = cpu_capabilities::avx2_available();
    let prefetchw = cpu_capabilities::prefetchw_available();
    eprintln!("avx2 {avx2} prefetchw {prefetchw}");
}
