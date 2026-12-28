#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_5 {
    pub f_0_g_RID: u64,
    pub f_1_g_Value: crate::go_memory::Slice<u8>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_6 {
    pub f_0_g_RID: u64,
    pub f_1_g_Value: crate::go_memory::Slice<u8>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_10 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_11 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_20 {
    pub f_0_g_subIndex: u8,
    pub f_1_g_ptrs: crate::go_memory::Slice<crate::go_memory_types::Record_10>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_21 {
    pub f_0_g_subIndex: u8,
    pub f_1_g_ptrs: crate::go_memory::Slice<crate::go_memory_types::Record_10>,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_26 {
    pub f_0_g_data: crate::go_memory::Slice<u8>,
    pub f_1_g_count: u16,
    pub f_2_g_ptype: u16,
    pub f_3_g_keyScratch: crate::go_memory::Slice<u8>,
    pub f_4_g_fixedKeyScratch: bool,
    pub f_5_g_leafKey: crate::go_memory::Slice<u8>,
    pub f_6_g_leafLayout: crate::go_memory_types::Record_30,
    pub f_7_g_leafEntry: i64,
    pub f_8_g_leafIndex: u16,
    pub f_9_g_leafFlags: u8,
    pub f_10_g_leafValid: bool,
    pub f_11_g_leafColPrefixMetaValid: bool,
    pub f_12_g_leafColPrefixMetaCount: u16,
    pub f_13_g_leafColPrefixValDirStart: i64,
    pub f_14_g_leafColPrefixFlagsStart: i64,
    pub f_15_g_leafColPrefixPrefixStart: i64,
    pub f_16_g_leafColPrefixRevisionStart: i64,
    pub f_17_g_leafColPrefixHeaderEnd: i64,
    pub f_18_g_leafColPrefixKeysBlobBase: i64,
    pub f_19_g_internalMetaValid: bool,
    pub f_20_g_internalMetaCount: u16,
    pub f_21_g_internalMetaFlags: u16,
    pub f_22_g_internalMeta: crate::go_memory_types::Record_33,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_27 {
    pub f_0_g_data: crate::go_memory::Slice<u8>,
    pub f_1_g_count: u16,
    pub f_2_g_ptype: u16,
    pub f_3_g_keyScratch: crate::go_memory::Slice<u8>,
    pub f_4_g_fixedKeyScratch: bool,
    pub f_5_g_leafKey: crate::go_memory::Slice<u8>,
    pub f_6_g_leafLayout: crate::go_memory_types::Record_30,
    pub f_7_g_leafEntry: i64,
    pub f_8_g_leafIndex: u16,
    pub f_9_g_leafFlags: u8,
    pub f_10_g_leafValid: bool,
    pub f_11_g_leafColPrefixMetaValid: bool,
    pub f_12_g_leafColPrefixMetaCount: u16,
    pub f_13_g_leafColPrefixValDirStart: i64,
    pub f_14_g_leafColPrefixFlagsStart: i64,
    pub f_15_g_leafColPrefixPrefixStart: i64,
    pub f_16_g_leafColPrefixRevisionStart: i64,
    pub f_17_g_leafColPrefixHeaderEnd: i64,
    pub f_18_g_leafColPrefixKeysBlobBase: i64,
    pub f_19_g_internalMetaValid: bool,
    pub f_20_g_internalMetaCount: u16,
    pub f_21_g_internalMetaFlags: u16,
    pub f_22_g_internalMeta: crate::go_memory_types::Record_33,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_30 {
    pub f_0_g_headerSize: i64,
    pub f_1_g_prefixLen: i64,
    pub f_2_g_suffixLen: i64,
    pub f_3_g_keyLen: i64,
    pub f_4_g_valLen: i64,
    pub f_5_g_flags: u8,
    pub f_6_g_revision: u64,
    pub f_7_g_keyOff: i64,
    pub f_8_g_valOff: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_31 {
    pub f_0_g_headerSize: i64,
    pub f_1_g_prefixLen: i64,
    pub f_2_g_suffixLen: i64,
    pub f_3_g_keyLen: i64,
    pub f_4_g_valLen: i64,
    pub f_5_g_flags: u8,
    pub f_6_g_revision: u64,
    pub f_7_g_keyOff: i64,
    pub f_8_g_valOff: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_33 {
    pub f_0_g_low: crate::go_memory::Slice<u8>,
    pub f_1_g_high: crate::go_memory::Slice<u8>,
    pub f_2_g_prefix: crate::go_memory::Slice<u8>,
    pub f_3_g_baseChildID: u64,
    pub f_4_g_footerStart: i64,
    pub f_5_g_tailStart: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_34 {
    pub f_0_g_low: crate::go_memory::Slice<u8>,
    pub f_1_g_high: crate::go_memory::Slice<u8>,
    pub f_2_g_prefix: crate::go_memory::Slice<u8>,
    pub f_3_g_baseChildID: u64,
    pub f_4_g_footerStart: i64,
    pub f_5_g_tailStart: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_42 {
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_43 {
}

