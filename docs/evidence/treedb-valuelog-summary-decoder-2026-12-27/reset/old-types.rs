#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_3 {
    pub f_0_g_K: u8,
    pub f_1_g_DistinctFileIDs: crate::go_memory::Slice<u32>,
    pub f_2_g_Entries: crate::go_memory::Slice<crate::go_memory_types::Record_9>,
    pub f_3_g_ptrArena: crate::go_memory::Slice<crate::go_memory_types::Record_12>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_4 {
    pub f_0_g_K: u8,
    pub f_1_g_DistinctFileIDs: crate::go_memory::Slice<u32>,
    pub f_2_g_Entries: crate::go_memory::Slice<crate::go_memory_types::Record_9>,
    pub f_3_g_ptrArena: crate::go_memory::Slice<crate::go_memory_types::Record_12>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_9 {
    pub f_0_g_SubIndex: u8,
    pub f_1_g_Ptrs: crate::go_memory::Slice<crate::go_memory_types::Record_12>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_10 {
    pub f_0_g_SubIndex: u8,
    pub f_1_g_Ptrs: crate::go_memory::Slice<crate::go_memory_types::Record_12>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_12 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_13 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

