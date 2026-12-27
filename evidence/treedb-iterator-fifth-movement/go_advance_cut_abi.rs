pub use crate::go_root_cut_abi::RootCutError;
pub trait RootCuts: 'static {
    fn cut_9(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;
    fn cut_17(receiver: crate::go_memory::Ptr<crate::go_advance_types::Record_8>, arg_0: u16, arg_1: crate::go_memory::Slice<u8>, arg_2: u8, arg_3: i64, arg_4: i64, arg_5: bool) -> ();
    fn cut_25(receiver: crate::go_memory::Ptr<crate::go_advance_types::Record_8>, arg_0: i64) -> crate::go_memory::Slice<u8>;
    fn read_error_11() -> crate::go_advance_cut_abi::RootCutError;
}
