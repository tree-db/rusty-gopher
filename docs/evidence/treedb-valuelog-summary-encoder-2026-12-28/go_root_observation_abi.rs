pub trait RootCuts: 'static {
    fn cut_g_IsValueLogFileID_07ed25fb6190342a(arg0: u32) -> bool;
    fn cut_g_Checksum_cc3471f5aee664c0(arg0: crate::go_memory::Slice<u8>) -> u32;
    fn cut_g_NewNodeView_4d4cb74db4a0379e(arg0: crate::go_memory::Slice<u8>) -> crate::go_memory_types::Record_26;
    fn cut_g_IsEncodedPayload_7dcff9bb18a4425d(arg0: crate::go_memory::Slice<u8>) -> bool;
    fn cut_g_HasCompactLeafLogPayload_af2b0eb2cabcf8d0(arg0: crate::go_memory::Slice<u8>) -> bool;
    fn cut_g_decodeCompactLeafLogPayloadTo_e3812f8ae2319575(arg0: crate::go_memory::Slice<u8>, arg1: crate::go_memory::Slice<u8>) -> (crate::go_memory::Slice<u8>, bool, bool, crate::go_interface::InterfaceValue);
    fn cut_g_ForEachLeafValuePtr_3b7016c9cf000472(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_26>, arg0: crate::go_callable::Func<(crate::go_memory_types::Record_10,), crate::go_interface::InterfaceValue>) -> crate::go_interface::InterfaceValue;
    fn cut_g_Type_218d296b886d1090(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_26>) -> u16;
}
