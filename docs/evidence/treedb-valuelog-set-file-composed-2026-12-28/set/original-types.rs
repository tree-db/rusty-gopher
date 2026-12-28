#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_2 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_8 {
    pub f_0_g_K: u8,
    pub f_1_g_DistinctFileIDs: crate::go_memory::Slice<u32>,
    pub f_2_g_Entries: crate::go_memory::Slice<crate::go_memory_types::Record_13>,
    pub f_3_g_ptrArena: crate::go_memory::Slice<crate::go_memory_types::Record_2>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_13 {
    pub f_0_g_SubIndex: u8,
    pub f_1_g_Ptrs: crate::go_memory::Slice<crate::go_memory_types::Record_2>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_19 {
    pub f_3_g_Files: crate::go_map::Map<u32, crate::go_memory::Ptr<crate::go_memory_types::Record_33>>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_33 {
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_556 {
    pub f_0_g_id: u32,
    pub f_1_g_inSnapshot: bool,
}

