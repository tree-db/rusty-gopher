#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[cfg(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu"))]
mod go_logging;
#[cfg(not(all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")))]
compile_error!("TCP line server requires Linux x86_64 GNU LP64");
mod go_tcp_line;
#[path="groups/p_cf3baef3149829bf/mod.rs"] pub mod p_cf3baef3149829bf;
fn main() { crate::p_cf3baef3149829bf::g_main(); }
pub mod go_std;
pub mod go_slice;
