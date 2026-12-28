pub fn s_1_g_leafColumnarPrefixV2EnsureMeta<Cut: crate::metadata_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> crate::metadata_cut_abi::RootCutError {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_: crate::go_memory::Place<crate::metadata_cut_abi::RootCutError> = crate::go_memory::Place::new(crate::metadata_cut_abi::RootCutError::Nil);
let mut v_4_g_count: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_7_g_tmp_7: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_8_g_valDirStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_9_g_flagsStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_10_g_prefixStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_11_g_revisionStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_12_g_headerEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_15_g_keysStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_17_g_tmp_17: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_2: crate::go_callable::Func<(), u16> = crate::go_callable::Func::default();
let mut t_3: u16 = 0;
let mut t_4: u16 = 0;
let mut t_5: u16 = 0;
let mut t_6: bool = false;
let mut t_7: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_8: bool = false;
let mut t_9: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_10: u16 = 0;
let mut t_11: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_12: i64 = 0;
let mut t_13: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_14: i64 = 0;
let mut t_15: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_16: i64 = 0;
let mut t_17: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_18: i64 = 0;
let mut t_19: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_20: i64 = 0;
let mut t_21: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_22: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_23: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_24: i64 = 0;
let mut t_25: crate::metadata_cut_abi::RootCutError = crate::metadata_cut_abi::RootCutError::Nil;
let mut t_26: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_27: bool = false;
let mut t_28: bool = false;
let mut t_29: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_30: u16 = 0;
let mut t_31: u16 = 0;
let mut t_32: bool = false;
let mut t_33: bool = false;
let mut t_34: crate::metadata_cut_abi::RootCutError = crate::metadata_cut_abi::RootCutError::Nil;
let mut t_35: i64 = 0;
let mut t_36: u16 = 0;
let mut t_37: i64 = 0;
let mut t_38: i64 = 0;
let mut t_39: i64 = 0;
let mut t_40: i64 = 0;
let mut t_41: i64 = 0;
let mut t_42: u16 = 0;
let mut t_43: i64 = 0;
let mut t_44: i64 = 0;
let mut t_45: i64 = 0;
let mut t_46: i64 = 0;
let mut t_47: i64 = 0;
let mut t_48: u16 = 0;
let mut t_49: i64 = 0;
let mut t_50: i64 = 0;
let mut t_51: i64 = 0;
let mut t_52: u16 = 0;
let mut t_53: i64 = 0;
let mut t_54: i64 = 0;
let mut t_55: i64 = 0;
let mut t_56: i64 = 0;
let mut t_57: i64 = 0;
let mut t_58: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_59: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_60: bool = false;
let mut t_61: u16 = 0;
let mut t_62: i64 = 0;
let mut t_63: i64 = 0;
let mut t_64: i64 = 0;
let mut t_65: i64 = 0;
let mut t_66: i64 = 0;
let mut t_67: i64 = 0;
let mut t_68: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_69: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_70: i64 = 0;
let mut t_71: bool = false;
let mut t_72: crate::metadata_cut_abi::RootCutError = crate::metadata_cut_abi::RootCutError::Nil;
let mut t_73: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_74: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_75: i64 = 0;
let mut t_76: u16 = 0;
let mut t_77: i64 = 0;
let mut t_78: i64 = 0;
let mut t_79: i64 = 0;
let mut t_80: bool = false;
let mut t_81: bool = false;
let mut t_82: i64 = 0;
let mut t_83: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_84: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_85: i64 = 0;
let mut t_86: bool = false;
let mut t_87: bool = false;
let mut t_88: crate::metadata_cut_abi::RootCutError = crate::metadata_cut_abi::RootCutError::Nil;
let mut t_89: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_90: bool = false;
let mut t_91: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_92: u16 = 0;
let mut t_93: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_94: i64 = 0;
let mut t_95: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_96: i64 = 0;
let mut t_97: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_98: i64 = 0;
let mut t_99: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_100: i64 = 0;
let mut t_101: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_102: i64 = 0;
let mut t_103: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_104: i64 = 0;
let mut t_105: crate::metadata_cut_abi::RootCutError = crate::metadata_cut_abi::RootCutError::Nil;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_n).load();

t_2 = { let _g_receiver = t_1.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_5(_g_receiver.clone())) };

t_3 = t_2.call_or((), crate::go_callable::nil_call);

v_4_g_count = crate::go_memory::Place::new(<u16>::default());

(v_4_g_count).store((t_3).clone());

t_4 = (v_4_g_count).load();

t_5 = (0u16);
t_6 = (t_4 == t_5);
pc = if t_6 { 2 } else { 3 };
}
2 => {
t_7 = (v_2_g_n).load();

t_8 = true;
(((t_7).deref_place()).field(11, |v| &v.f_11_g_leafColPrefixMetaValid, |v| &mut v.f_11_g_leafColPrefixMetaValid)).store((t_8).clone());

t_9 = (v_2_g_n).load();

t_10 = (0u16);
(((t_9).deref_place()).field(12, |v| &v.f_12_g_leafColPrefixMetaCount, |v| &mut v.f_12_g_leafColPrefixMetaCount)).store((t_10).clone());

t_11 = (v_2_g_n).load();

t_12 = (16i64);
(((t_11).deref_place()).field(13, |v| &v.f_13_g_leafColPrefixValDirStart, |v| &mut v.f_13_g_leafColPrefixValDirStart)).store((t_12).clone());

t_13 = (v_2_g_n).load();

t_14 = (16i64);
(((t_13).deref_place()).field(14, |v| &v.f_14_g_leafColPrefixFlagsStart, |v| &mut v.f_14_g_leafColPrefixFlagsStart)).store((t_14).clone());

t_15 = (v_2_g_n).load();

t_16 = (16i64);
(((t_15).deref_place()).field(15, |v| &v.f_15_g_leafColPrefixPrefixStart, |v| &mut v.f_15_g_leafColPrefixPrefixStart)).store((t_16).clone());

t_17 = (v_2_g_n).load();

t_18 = (16i64);
(((t_17).deref_place()).field(16, |v| &v.f_16_g_leafColPrefixRevisionStart, |v| &mut v.f_16_g_leafColPrefixRevisionStart)).store((t_18).clone());

t_19 = (v_2_g_n).load();

t_20 = (16i64);
(((t_19).deref_place()).field(17, |v| &v.f_17_g_leafColPrefixHeaderEnd, |v| &mut v.f_17_g_leafColPrefixHeaderEnd)).store((t_20).clone());

t_21 = (v_2_g_n).load();

t_22 = (v_2_g_n).load();

t_23 = (((t_22).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

t_24 = (t_23).len();

(((t_21).deref_place()).field(18, |v| &v.f_18_g_leafColPrefixKeysBlobBase, |v| &mut v.f_18_g_leafColPrefixKeysBlobBase)).store((t_24).clone());

t_25 = crate::metadata_cut_abi::RootCutError::Nil;
return t_25.clone();
}
3 => {
pc = 4;
}
4 => {
t_26 = (v_2_g_n).load();

t_27 = (((t_26).deref_place()).field(11, |v| &v.f_11_g_leafColPrefixMetaValid, |v| &mut v.f_11_g_leafColPrefixMetaValid)).load();

v_7_g_tmp_7 = crate::go_memory::Place::new(<bool>::default());

t_28 = false;
(v_7_g_tmp_7).store((t_28).clone());

pc = if t_27 { 5 } else { 6 };
}
5 => {
t_29 = (v_2_g_n).load();

t_30 = (((t_29).deref_place()).field(12, |v| &v.f_12_g_leafColPrefixMetaCount, |v| &mut v.f_12_g_leafColPrefixMetaCount)).load();

t_31 = (v_4_g_count).load();

t_32 = (t_30 == t_31);
(v_7_g_tmp_7).store((t_32).clone());

pc = 7;
}
6 => {
(v_7_g_tmp_7).store((t_27).clone());

pc = 7;
}
7 => {
t_33 = (v_7_g_tmp_7).load();

pc = if t_33 { 8 } else { 9 };
}
8 => {
t_34 = crate::metadata_cut_abi::RootCutError::Nil;
return t_34.clone();
}
9 => {
pc = 10;
}
10 => {
t_35 = (16i64);
t_36 = (v_4_g_count).load();

t_37 = (t_36 as i64);
t_38 = (2i64);
t_39 = t_37.wrapping_mul(t_38);
t_40 = t_35.wrapping_add(t_39);
v_8_g_valDirStart = crate::go_memory::Place::new(<i64>::default());

(v_8_g_valDirStart).store((t_40).clone());

t_41 = (v_8_g_valDirStart).load();

t_42 = (v_4_g_count).load();

t_43 = (t_42 as i64);
t_44 = (2i64);
t_45 = t_43.wrapping_mul(t_44);
t_46 = t_41.wrapping_add(t_45);
v_9_g_flagsStart = crate::go_memory::Place::new(<i64>::default());

(v_9_g_flagsStart).store((t_46).clone());

t_47 = (v_9_g_flagsStart).load();

t_48 = (v_4_g_count).load();

t_49 = (t_48 as i64);
t_50 = t_47.wrapping_add(t_49);
v_10_g_prefixStart = crate::go_memory::Place::new(<i64>::default());

(v_10_g_prefixStart).store((t_50).clone());

t_51 = (v_10_g_prefixStart).load();

t_52 = (v_4_g_count).load();

t_53 = (t_52 as i64);
t_54 = (2i64);
t_55 = t_53.wrapping_mul(t_54);
t_56 = t_51.wrapping_add(t_55);
v_11_g_revisionStart = crate::go_memory::Place::new(<i64>::default());

(v_11_g_revisionStart).store((t_56).clone());

t_57 = (v_11_g_revisionStart).load();

v_12_g_headerEnd = crate::go_memory::Place::new(<i64>::default());

(v_12_g_headerEnd).store((t_57).clone());

t_58 = (v_2_g_n).load();

t_59 = { let _g_receiver = t_58.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_13(_g_receiver.clone())) };

t_60 = t_59.call_or((), crate::go_callable::nil_call);

pc = if t_60 { 11 } else { 12 };
}
11 => {
t_61 = (v_4_g_count).load();

t_62 = (t_61 as i64);
t_63 = (8i64);
t_64 = t_62.wrapping_mul(t_63);
t_65 = (v_12_g_headerEnd).load();

t_66 = t_65.wrapping_add(t_64);
(v_12_g_headerEnd).store((t_66).clone());

pc = 13;
}
12 => {
pc = 13;
}
13 => {
t_67 = (v_12_g_headerEnd).load();

t_68 = (v_2_g_n).load();

t_69 = (((t_68).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

t_70 = (t_69).len();

t_71 = (t_67 > t_70);
pc = if t_71 { 14 } else { 15 };
}
14 => {
t_72 = Cut::read_error_14();

return t_72.clone();
}
15 => {
pc = 16;
}
16 => {
t_73 = (v_2_g_n).load();

t_74 = (((t_73).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

t_75 = (16i64);
t_76 = Cut::cut_16(t_74.clone(), t_75.clone());

t_77 = (t_76 as i64);
v_15_g_keysStart = crate::go_memory::Place::new(<i64>::default());

(v_15_g_keysStart).store((t_77).clone());

t_78 = (v_15_g_keysStart).load();

t_79 = (v_12_g_headerEnd).load();

t_80 = (t_78 < t_79);
v_17_g_tmp_17 = crate::go_memory::Place::new(<bool>::default());

t_81 = false;
(v_17_g_tmp_17).store((t_81).clone());

pc = if t_80 { 18 } else { 17 };
}
17 => {
t_82 = (v_15_g_keysStart).load();

t_83 = (v_2_g_n).load();

t_84 = (((t_83).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

t_85 = (t_84).len();

t_86 = (t_82 > t_85);
(v_17_g_tmp_17).store((t_86).clone());

pc = 19;
}
18 => {
(v_17_g_tmp_17).store((t_80).clone());

pc = 19;
}
19 => {
t_87 = (v_17_g_tmp_17).load();

pc = if t_87 { 20 } else { 21 };
}
20 => {
t_88 = Cut::read_error_14();

return t_88.clone();
}
21 => {
pc = 22;
}
22 => {
t_89 = (v_2_g_n).load();

t_90 = true;
(((t_89).deref_place()).field(11, |v| &v.f_11_g_leafColPrefixMetaValid, |v| &mut v.f_11_g_leafColPrefixMetaValid)).store((t_90).clone());

t_91 = (v_2_g_n).load();

t_92 = (v_4_g_count).load();

(((t_91).deref_place()).field(12, |v| &v.f_12_g_leafColPrefixMetaCount, |v| &mut v.f_12_g_leafColPrefixMetaCount)).store((t_92).clone());

t_93 = (v_2_g_n).load();

t_94 = (v_8_g_valDirStart).load();

(((t_93).deref_place()).field(13, |v| &v.f_13_g_leafColPrefixValDirStart, |v| &mut v.f_13_g_leafColPrefixValDirStart)).store((t_94).clone());

t_95 = (v_2_g_n).load();

t_96 = (v_9_g_flagsStart).load();

(((t_95).deref_place()).field(14, |v| &v.f_14_g_leafColPrefixFlagsStart, |v| &mut v.f_14_g_leafColPrefixFlagsStart)).store((t_96).clone());

t_97 = (v_2_g_n).load();

t_98 = (v_10_g_prefixStart).load();

(((t_97).deref_place()).field(15, |v| &v.f_15_g_leafColPrefixPrefixStart, |v| &mut v.f_15_g_leafColPrefixPrefixStart)).store((t_98).clone());

t_99 = (v_2_g_n).load();

t_100 = (v_11_g_revisionStart).load();

(((t_99).deref_place()).field(16, |v| &v.f_16_g_leafColPrefixRevisionStart, |v| &mut v.f_16_g_leafColPrefixRevisionStart)).store((t_100).clone());

t_101 = (v_2_g_n).load();

t_102 = (v_12_g_headerEnd).load();

(((t_101).deref_place()).field(17, |v| &v.f_17_g_leafColPrefixHeaderEnd, |v| &mut v.f_17_g_leafColPrefixHeaderEnd)).store((t_102).clone());

t_103 = (v_2_g_n).load();

t_104 = (v_15_g_keysStart).load();

(((t_103).deref_place()).field(18, |v| &v.f_18_g_leafColPrefixKeysBlobBase, |v| &mut v.f_18_g_leafColPrefixKeysBlobBase)).store((t_104).clone());

t_105 = crate::metadata_cut_abi::RootCutError::Nil;
return t_105.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
