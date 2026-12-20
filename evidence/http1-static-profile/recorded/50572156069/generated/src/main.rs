#![allow(
    dead_code,
    unused_parens,
    unused_labels,
    non_snake_case,
    non_upper_case_globals,
    unreachable_code
)]
pub mod go_string;
#[cfg(not(all(target_arch = "x86_64", target_os = "linux", target_env = "gnu")))]
compile_error!("HTTP1 static profile requires Linux x86-64 GNU");
pub mod go_http1;
#[path = "groups/p_5671d606de74fdea/mod.rs"]
pub mod p_5671d606de74fdea;
fn main() {
    crate::p_5671d606de74fdea::g_main();
}
