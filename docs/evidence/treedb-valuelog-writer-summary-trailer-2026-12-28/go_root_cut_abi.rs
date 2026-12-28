pub trait RootCuts: 'static {
    fn cut_9(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_14>) -> bool;
    fn cut_12(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<crate::go_memory_types::Record_3>) -> (crate::go_memory::Slice<u8>, bool);
    fn cut_13(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_14>, arg_0: crate::go_memory::Slice<u8>, arg_1: u64) -> (crate::go_memory::Slice<u8>, crate::go_interface::InterfaceValue);
    fn cut_21(arg_0: u32) -> bool;
    fn read_scalar_19() -> i64;
}
