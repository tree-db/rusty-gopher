#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="groups/p_97c80cc2a700fdc1/mod.rs"] pub mod p_97c80cc2a700fdc1;
#[path="groups/p_c82a8e5b3b93b3d1/mod.rs"] pub mod p_c82a8e5b3b93b3d1;
pub mod go_slice;
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
pub mod go_records;
