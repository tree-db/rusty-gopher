#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
mod go_utc_epoch;
#[path="groups/p_237ccea9ebafb888/mod.rs"] pub mod p_237ccea9ebafb888;
fn main() { crate::p_237ccea9ebafb888::g_main(); }
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
