#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[cfg(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu"))]
mod go_signal_context;
#[cfg(not(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")))]
compile_error!("native signal cancellation requires Linux x86_64 GNU LP64");
#[path="groups/p_c2d6092284a4e7d7/mod.rs"] pub mod p_c2d6092284a4e7d7;
fn main() { crate::p_c2d6092284a4e7d7::g_main(); }
