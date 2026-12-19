#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[cfg(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu"))]
mod go_regular_read;
#[cfg(not(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")))]
compile_error!("native owned directories require Linux x86_64 GNU LP64");
#[path="groups/p_e5815d871f1162ef/mod.rs"] pub mod p_e5815d871f1162ef;
fn main() { crate::p_e5815d871f1162ef::g_main(); }
