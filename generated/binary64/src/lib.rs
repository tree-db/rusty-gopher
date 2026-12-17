#![allow(
    dead_code,
    unused_parens,
    unused_labels,
    non_snake_case,
    non_upper_case_globals,
    unreachable_code
)]
pub mod go_string;
#[path = "groups/p_85e9d635ea1695d1/mod.rs"]
pub mod p_85e9d635ea1695d1;
#[cfg(not(all(target_arch = "x86_64", target_os = "linux")))]
compile_error!("Go binary64 profile requires x86_64 Linux");
