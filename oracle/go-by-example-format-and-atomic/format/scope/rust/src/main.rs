#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="groups/p_eb6a0a423d9b54fb/mod.rs"] pub mod p_eb6a0a423d9b54fb;
fn main() { crate::p_eb6a0a423d9b54fb::g_main(); }
mod go_fixed_output;
pub mod go_ptr;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
