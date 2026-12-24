// Bounded read-only ABI for explicitly supplied, manually owned
// source functions. This is a sibling module, not a child of the user
// Rust module: the actual Go Slice header is private. The borrowed
// lifetime belongs to the generated wrapper invocation. There is no
// backing handle accessor, mutable byte reference, raw pointer, cap,
// reslice, or alias-retention operation.
//
// This is an API restriction, not a general sandbox or a proof that
// arbitrary manually supplied Rust implements its original Go body.
use crate::go_memory::Slice;

pub(crate) struct ReadOnlyBytes<'a> {
    source: &'a Slice<u8>,
}

impl<'a> ReadOnlyBytes<'a> {
    pub(crate) fn from_slice(source: &'a Slice<u8>) -> Self {
        Self { source }
    }

    pub(crate) fn len(&self) -> i64 {
        self.source.len()
    }

    pub(crate) fn is_nil(&self) -> bool {
        self.source.is_nil()
    }

    pub(crate) fn get(&self, index: i64) -> u8 {
        self.source.get(index)
    }

    // An explicit independent visible-byte copy, never an exposed
    // backing Vec or Go slice alias. Only the sampled visible len.
    pub(crate) fn copy_visible(&self) -> Vec<u8> {
        self.source.to_vec()
    }
}
