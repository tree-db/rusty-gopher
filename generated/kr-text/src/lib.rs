#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="groups/p_162fe48a1ae7ee36/mod.rs"] pub mod p_162fe48a1ae7ee36;
pub mod go_std;
pub mod go_io;
pub mod go_ptr;
pub mod go_slice;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
pub mod go_records;
