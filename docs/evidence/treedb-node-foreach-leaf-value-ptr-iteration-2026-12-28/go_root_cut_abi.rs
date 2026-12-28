pub trait RootCuts: 'static {
    fn cut_5(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> u16;
    fn cut_8(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> u16;
    fn cut_9(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> bool;
    fn cut_16(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> bool;
    fn cut_18(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> bool;
    fn cut_20(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> crate::go_interface::InterfaceValue;
    fn cut_21(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> bool;
    fn cut_27(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>, arg_0: u16) -> (i64, i64, i64, i64, i64);
    fn cut_32(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;
    fn cut_35(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>) -> bool;
    fn cut_48(arg_0: crate::go_memory::Slice<u8>) -> crate::go_memory_types::Record_3;
    fn cut_49(arg_0: crate::go_memory::Slice<u8>) -> crate::go_memory_types::Record_3;
    fn cut_55(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_10>, arg_0: u16) -> (crate::go_memory::Slice<u8>, crate::go_memory_types::Record_3, u8, crate::go_interface::InterfaceValue);
    fn read_error_6() -> crate::go_interface::InterfaceValue;
    fn read_error_30() -> crate::go_interface::InterfaceValue;
}
