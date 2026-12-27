// Authored common-runtime linkage only. Exact generated split.rs and trait
// are retained unmodified. No nominal type module exists in this receipt.
#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
extern crate decoder_types_runtime;
pub use decoder_types_runtime::{go_memory,go_callable,go_interface,go_interface_std,go_fmt_scalar};
pub mod go_root_observation_abi;
pub mod split;
