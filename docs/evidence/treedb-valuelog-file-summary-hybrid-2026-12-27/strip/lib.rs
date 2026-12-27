// Authored linkage only. Exact generated strip method.rs and
// go_memory_types.rs are copied at their separately authenticated hashes;
// every runtime module below is byte-equal between strip and decoder source
// receipts and is linked from the common decoder crate rather than forked.
#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
extern crate decoder_types_runtime;
pub use decoder_types_runtime::{go_memory,go_callable,go_interface,go_interface_std,go_fmt_scalar};
pub mod go_memory_types;
pub mod method;
