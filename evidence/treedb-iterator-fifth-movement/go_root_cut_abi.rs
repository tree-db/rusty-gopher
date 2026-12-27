#[derive(Clone, Copy, Default)]
pub enum RootCutError { #[default] Nil, NonNil }
impl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }
pub trait RootCuts: 'static {
    fn cut_13(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_19>, arg_0: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_root_cut_abi::RootCutError);
    fn cut_17(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_201>, arg_0: u16) -> (crate::go_memory::Slice<u8>, u8, crate::go_root_cut_abi::RootCutError);
    fn cut_20(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<u8>) -> i64;
    fn cut_22(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_3>) -> ();
}
