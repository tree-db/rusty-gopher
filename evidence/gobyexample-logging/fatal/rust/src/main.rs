#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[cfg(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu"))]
mod go_logging;
#[cfg(not(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")))]
compile_error!("native logging requires Linux x86_64 GNU LP64 (glibc)");
#[path="groups/p_5d9fd20106ed5e16/mod.rs"] pub mod p_5d9fd20106ed5e16;
fn main() { crate::p_5d9fd20106ed5e16::g_main(); }
