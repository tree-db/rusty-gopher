pub trait RootCuts: 'static {
    fn read_caller_error() -> crate::go_interface::InterfaceValue;
    fn box_checked_error_record(record: crate::go_memory::Ptr<crate::go_memory_types::Record_556>) -> crate::go_interface::InterfaceValue;
    fn cut_selected_213e9cfaf4fb02d5(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_33>, arg_0: crate::go_memory_types::Record_2, arg_1: bool, arg_2: crate::go_memory::Ptr<crate::go_memory_types::Record_8>) -> (bool, crate::go_interface::InterfaceValue);
}
