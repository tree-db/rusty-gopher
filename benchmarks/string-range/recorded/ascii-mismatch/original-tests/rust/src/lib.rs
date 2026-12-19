#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[cfg(test)] #[path="groups/p_f5aede061c201863/mod.rs"] pub mod p_f5aede061c201863;
#[path="groups/p_38992c9b0ba9da74/mod.rs"] pub mod p_38992c9b0ba9da74;
pub mod go_io;
pub mod go_ptr;
pub mod go_slice;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
