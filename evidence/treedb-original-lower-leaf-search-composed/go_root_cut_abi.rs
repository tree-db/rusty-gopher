#[derive(Clone, Copy, Default)]
pub enum RootCutError { #[default] Nil, NonNil }
impl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }
pub trait RootCuts: 'static {
    fn cut_8(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> crate::go_root_cut_abi::RootCutError;
    fn cut_11(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> u16;
    fn cut_19(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_9>, arg_0: crate::go_memory::Slice<u8>, arg_1: u16, arg_2: i64, arg_3: i64, arg_4: u16, arg_5: u16, arg_6: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_root_cut_abi::RootCutError);
    fn cut_28(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;
    fn cut_34(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<u8>) -> i64;
    fn read_error_16() -> crate::go_root_cut_abi::RootCutError;
}
