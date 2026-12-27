#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_3 {
    pub f_5_g_stack: crate::go_memory::Slice<crate::go_memory_types::Record_9>,
    pub f_7_g_leafState: crate::go_memory_types::Record_201,
    pub f_10_g_end: crate::go_memory::Slice<u8>,
    pub f_11_g_valid: bool,
    pub f_12_g_err: crate::go_root_cut_abi::RootCutError,
    pub f_13_g_currKey: crate::go_memory::Slice<u8>,
    pub f_14_g_currVal: crate::go_memory::Slice<u8>,
    pub f_15_g_currPtr: crate::go_memory_types::Record_209,
    pub f_16_g_flags: u8,
    pub f_17_g_valOK: bool,
    pub f_18_g_ptrOK: bool,
    pub f_36_g_prefetchArmed: bool,
    pub f_37_g_leafEndBound: i64,
    pub f_38_g_leafSamePageSteps: i64,
    pub f_39_g_mode: u8,
    pub f_40_g_includeTombstones: bool,
    pub f_43_g_reverse: bool,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_9 {
    pub f_2_g_Node: crate::go_memory_types::Record_19,
    pub f_4_g_Index: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_12 {
    pub f_0_g_Kind: u8,
    pub f_1_g_Page: u64,
    pub f_2_g_Log: crate::go_memory_types::Record_15,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_15 {
    pub f_0_g_FileID: u32,
    pub f_1_g_Offset: u64,
    pub f_2_g_RecordLengthHint: u32,
    pub f_3_g_SubIndex: u16,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_19 {
    pub f_0_g_data: crate::go_memory::Slice<u8>,
    pub f_1_g_count: u16,
    pub f_2_g_ptype: u16,
    pub f_3_g_keyScratch: crate::go_memory::Slice<u8>,
    pub f_4_g_fixedKeyScratch: bool,
    pub f_5_g_leafKey: crate::go_memory::Slice<u8>,
    pub f_6_g_leafLayout: crate::go_memory_types::Record_22,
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
    pub f_22_g_internalMeta: crate::go_memory_types::Record_26,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_22 {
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
pub struct Record_26 {
    pub f_0_g_low: crate::go_memory::Slice<u8>,
    pub f_1_g_high: crate::go_memory::Slice<u8>,
    pub f_2_g_prefix: crate::go_memory::Slice<u8>,
    pub f_3_g_baseChildID: u64,
    pub f_4_g_footerStart: i64,
    pub f_5_g_tailStart: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_201 {
    pub f_0_g_valid: bool,
    pub f_1_g_ref: crate::go_memory_types::Record_12,
    pub f_2_g_data: crate::go_memory::Slice<u8>,
    pub f_3_g_count: u16,
    pub f_4_g_valDirStart: i64,
    pub f_5_g_flagsStart: i64,
    pub f_6_g_prefixStart: i64,
    pub f_7_g_headerEnd: i64,
    pub f_8_g_keysBlobBase: i64,
    pub f_9_g_packedPtr: bool,
    pub f_10_g_keyInScratch: bool,
    pub f_11_g_keyScratch: crate::go_memory::Slice<u8>,
    pub f_12_g_fixedScratch: bool,
    pub f_13_g_key: crate::go_memory::Slice<u8>,
    pub f_14_g_flags: u8,
    pub f_15_g_index: u16,
    pub f_16_g_keyValid: bool,
    pub f_17_g_keyStart: i64,
    pub f_18_g_keyEnd: i64,
}

#[allow(non_camel_case_types)]
#[derive(Clone, Default)]
pub struct Record_209 {
    pub f_0_g_Offset: u64,
    pub f_1_g_Length: u32,
    pub f_2_g_FileID: u32,
}

