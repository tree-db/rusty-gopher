#![allow(dead_code, unused_parens, unused_labels, non_snake_case, non_upper_case_globals, unreachable_code)]
pub mod go_string;
#[path="command_line_arguments/mod.rs"] pub mod command_line_arguments;
fn main() { crate::command_line_arguments::main(); }
