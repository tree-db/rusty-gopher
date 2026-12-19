#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
pub mod go_recursive_record;
pub mod go_recursive_any;
#[path="groups/p_0ef0dd0b223c7920/mod.rs"] pub mod p_0ef0dd0b223c7920;
#[cfg(test)] #[path="groups/p_f31e49c1c9d5b94e/mod.rs"] pub mod p_f31e49c1c9d5b94e;
#[cfg(test)] mod go_example;
#[cfg(test)]
#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go binary64 profile requires x86_64 Linux");
