#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_2 {
    pub f_0_g_pageID: u64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_7 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_9 {
    pub f_7_g_ptrs: crate::go_memory::Slice<crate::go_memory_types::Record_20>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_20 {
    pub f_0_g_pageID: u64,
    pub f_1_g_ptr: crate::go_memory_types::Record_7,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_22 {
    pub f_0_g_start: i64,
    pub f_1_g_end: i64,
}

