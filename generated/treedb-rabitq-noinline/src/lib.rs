#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="groups/p_60e02512510b3672/mod.rs"] pub mod p_60e02512510b3672;
pub mod go_std;
pub mod go_error;
pub mod go_ptr;
pub mod go_slice;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go floating-point profile requires x86_64 Linux");
