pub use crate::go_root_cut_abi::RootCutError;
pub trait RootCuts: 'static {
    fn cut_5(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> u16;
    fn cut_13(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> bool;
    fn cut_16(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;
    fn read_error_14() -> crate::metadata_cut_abi::RootCutError;
}
