#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
pub mod go_recursive_record;
pub mod go_recursive_any;
#[path="groups/p_cc13aa133b8a839a/mod.rs"] pub mod p_cc13aa133b8a839a;
fn main() { crate::p_cc13aa133b8a839a::g_main(); }
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
