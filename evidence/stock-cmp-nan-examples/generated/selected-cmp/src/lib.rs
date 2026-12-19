#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
pub mod go_public_generic;
#[path="groups/p_c614281386cda888/mod.rs"] pub mod p_c614281386cda888;
#[cfg(test)] #[path="groups/p_e0a13b9cd64ba5f6/mod.rs"] pub mod p_e0a13b9cd64ba5f6;
#[cfg(test)] mod go_example;
#[cfg(test)]
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
