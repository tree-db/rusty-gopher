pub trait RootCuts: 'static {
    fn cut_g_Base_3d05d6f139fd8f02(arg0: Vec<u8>) -> Vec<u8>;
    fn cut_g_Dir_78626d4972f50bb7(arg0: Vec<u8>) -> Vec<u8>;
    fn cut_g_VolumeName_c5fa39302c9412a2(arg0: Vec<u8>) -> Vec<u8>;
    fn cut_g_HasSuffix_7fb03f998f25c936(arg0: Vec<u8>, arg1: Vec<u8>) -> bool;
    fn cut_g_LastIndexByte_30bad9ba470d7245(arg0: Vec<u8>, arg1: u8) -> i64;
    fn cut_g_isLeafLogFileID_c738698e31ea4101(arg0: u32) -> bool;
}
