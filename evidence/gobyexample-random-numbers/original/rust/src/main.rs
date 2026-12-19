#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
mod go_random;
#[path="groups/p_8c59d4a92cb6d69a/mod.rs"] pub mod p_8c59d4a92cb6d69a;
fn main() { crate::p_8c59d4a92cb6d69a::g_main(); }
pub(crate) mod go_pcg;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
