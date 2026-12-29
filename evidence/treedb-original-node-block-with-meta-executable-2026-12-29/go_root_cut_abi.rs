pub trait RootCuts: 'static {
    fn cut_21(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;
    fn cut_29(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<u8>) -> i64;
    fn cut_35(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u64;
    fn cut_51(arg_0: u64, arg_1: crate::go_memory::Slice<u8>, arg_2: i64, arg_3: i64) -> u64;
    fn cut_52(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>, arg_0: crate::go_memory::Slice<u8>, arg_1: u16, arg_2: i64, arg_3: i64, arg_4: u16, arg_5: u16, arg_6: i64, arg_7: crate::go_memory::Slice<u8>, arg_8: i64, arg_9: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_interface::InterfaceValue);
    fn read_error_17() -> crate::go_interface::InterfaceValue;
}
