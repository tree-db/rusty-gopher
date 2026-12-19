#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="groups/p_246297e9162f3d38/mod.rs"] pub mod p_246297e9162f3d38;
fn main() { crate::p_246297e9162f3d38::g_main(); }
mod go_fixed_output;
pub mod go_ptr;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
