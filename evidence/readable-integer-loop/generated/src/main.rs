#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="upstream/mod.rs"] pub mod upstream;
fn main() { crate::upstream::main(); }
