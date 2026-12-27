pub fn s_1_g_advanceOne<Cut: crate::go_advance_cut_abi::RootCuts>(mut v_2_g_s: crate::go_memory::Ptr<crate::go_advance_types::Record_8>, mut v_3_g_index: u16) -> (crate::go_memory::Slice<u8>, u8, crate::go_advance_cut_abi::RootCutError) {
let mut v_2_g_s = crate::go_memory::Place::new(v_2_g_s);
let mut v_3_g_index = crate::go_memory::Place::new(v_3_g_index);
let mut v_4_g_key: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_5_g_flags: crate::go_memory::Place<u8> = crate::go_memory::Place::new(0);
let mut v_6_g_err: crate::go_memory::Place<crate::go_advance_cut_abi::RootCutError> = crate::go_memory::Place::new(crate::go_advance_cut_abi::RootCutError::Nil);
let mut v_7_g_data: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_8_g_prefixLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_12_g_keyStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_13_g_keyEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_14_g_tmp_14: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_15_g_tmp_15: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_16_g_suffix: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_18_g_totalLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_19_g_tmp_19: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_21_g_cur: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_23_g_prevKey: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_24_g_cur: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: u8 = 0;
let mut t_3: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_4: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_5: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_6: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_7: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_8: i64 = 0;
let mut t_9: u16 = 0;
let mut t_10: i64 = 0;
let mut t_11: i64 = 0;
let mut t_12: u8 = 0;
let mut t_13: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_14: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_15: i64 = 0;
let mut t_16: u16 = 0;
let mut t_17: i64 = 0;
let mut t_18: i64 = 0;
let mut t_19: i64 = 0;
let mut t_20: i64 = 0;
let mut t_21: u16 = 0;
let mut t_22: i64 = 0;
let mut t_23: i64 = 0;
let mut t_24: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_25: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_26: i64 = 0;
let mut t_27: bool = false;
let mut t_28: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_29: u8 = 0;
let mut t_30: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_31: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_32: i64 = 0;
let mut t_33: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_34: i64 = 0;
let mut t_35: u16 = 0;
let mut t_36: u16 = 0;
let mut t_37: u16 = 0;
let mut t_38: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_39: u16 = 0;
let mut t_40: bool = false;
let mut t_41: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_42: i64 = 0;
let mut t_43: u16 = 0;
let mut t_44: u16 = 0;
let mut t_45: u16 = 0;
let mut t_46: i64 = 0;
let mut t_47: i64 = 0;
let mut t_48: i64 = 0;
let mut t_49: i64 = 0;
let mut t_50: u16 = 0;
let mut t_51: i64 = 0;
let mut t_52: i64 = 0;
let mut t_53: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_54: i64 = 0;
let mut t_55: bool = false;
let mut t_56: bool = false;
let mut t_57: i64 = 0;
let mut t_58: i64 = 0;
let mut t_59: bool = false;
let mut t_60: bool = false;
let mut t_61: bool = false;
let mut t_62: i64 = 0;
let mut t_63: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_64: i64 = 0;
let mut t_65: bool = false;
let mut t_66: bool = false;
let mut t_67: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_68: u8 = 0;
let mut t_69: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_70: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_71: i64 = 0;
let mut t_72: i64 = 0;
let mut t_73: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_74: u16 = 0;
let mut t_75: u16 = 0;
let mut t_76: u16 = 0;
let mut t_77: u16 = 0;
let mut t_78: bool = false;
let mut t_79: i64 = 0;
let mut t_80: i64 = 0;
let mut t_81: bool = false;
let mut t_82: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_83: u8 = 0;
let mut t_84: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_85: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_86: crate::go_callable::Func<(u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool), ()> = crate::go_callable::Func::default();
let mut t_87: u16 = 0;
let mut t_88: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_89: u8 = 0;
let mut t_90: i64 = 0;
let mut t_91: i64 = 0;
let mut t_92: bool = false;
let mut t_93: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_94: u8 = 0;
let mut t_95: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_96: i64 = 0;
let mut t_97: i64 = 0;
let mut t_98: bool = false;
let mut t_99: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_100: crate::go_callable::Func<(u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool), ()> = crate::go_callable::Func::default();
let mut t_101: u16 = 0;
let mut t_102: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_103: u8 = 0;
let mut t_104: i64 = 0;
let mut t_105: i64 = 0;
let mut t_106: bool = false;
let mut t_107: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_108: u8 = 0;
let mut t_109: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_110: i64 = 0;
let mut t_111: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_112: i64 = 0;
let mut t_113: i64 = 0;
let mut t_114: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_115: bool = false;
let mut t_116: bool = false;
let mut t_117: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_118: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_119: i64 = 0;
let mut t_120: i64 = 0;
let mut t_121: bool = false;
let mut t_122: bool = false;
let mut t_123: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_124: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_125: i64 = 0;
let mut t_126: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_127: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_128: i64 = 0;
let mut t_129: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_130: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_131: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_132: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_133: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_134: crate::go_callable::Func<(u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool), ()> = crate::go_callable::Func::default();
let mut t_135: u16 = 0;
let mut t_136: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_137: u8 = 0;
let mut t_138: i64 = 0;
let mut t_139: i64 = 0;
let mut t_140: bool = false;
let mut t_141: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_142: u8 = 0;
let mut t_143: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_144: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_145: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_146: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_147: crate::go_callable::Func<(i64,), crate::go_memory::Slice<u8>> = crate::go_callable::Func::default();
let mut t_148: i64 = 0;
let mut t_149: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_150: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_151: i64 = 0;
let mut t_152: i64 = 0;
let mut t_153: bool = false;
let mut t_154: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_155: u8 = 0;
let mut t_156: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut t_157: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_158: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_159: i64 = 0;
let mut t_160: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_161: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_162: i64 = 0;
let mut t_163: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_164: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_165: crate::go_memory::Ptr<crate::go_advance_types::Record_8> = <crate::go_memory::Ptr<crate::go_advance_types::Record_8>>::default();
let mut t_166: crate::go_callable::Func<(u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool), ()> = crate::go_callable::Func::default();
let mut t_167: u16 = 0;
let mut t_168: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_169: u8 = 0;
let mut t_170: i64 = 0;
let mut t_171: i64 = 0;
let mut t_172: bool = false;
let mut t_173: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_174: u8 = 0;
let mut t_175: crate::go_advance_cut_abi::RootCutError = crate::go_advance_cut_abi::RootCutError::Nil;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
v_4_g_key = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_1 = <crate::go_memory::Slice<u8>>::default();
(v_4_g_key).store((t_1).clone());

v_5_g_flags = crate::go_memory::Place::new(<u8>::default());

t_2 = 0;
(v_5_g_flags).store((t_2).clone());

v_6_g_err = crate::go_memory::Place::new(<crate::go_advance_cut_abi::RootCutError>::default());

t_3 = crate::go_advance_cut_abi::RootCutError::Nil;
(v_6_g_err).store((t_3).clone());

t_4 = (v_2_g_s).load();

t_5 = (((t_4).deref_place()).field(2, |v| &v.f_2_g_data, |v| &mut v.f_2_g_data)).load();

v_7_g_data = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_7_g_data).store((t_5).clone());

t_6 = (v_7_g_data).load();

t_7 = (v_2_g_s).load();

t_8 = (((t_7).deref_place()).field(5, |v| &v.f_5_g_flagsStart, |v| &mut v.f_5_g_flagsStart)).load();

t_9 = (v_3_g_index).load();

t_10 = (t_9 as i64);
t_11 = t_8.wrapping_add(t_10);
t_12 = ((t_6).index_place(i64::try_from(t_11.clone()).unwrap_or(-1))).load();

(v_5_g_flags).store((t_12).clone());

t_13 = (v_7_g_data).load();

t_14 = (v_2_g_s).load();

t_15 = (((t_14).deref_place()).field(6, |v| &v.f_6_g_prefixStart, |v| &mut v.f_6_g_prefixStart)).load();

t_16 = (v_3_g_index).load();

t_17 = (t_16 as i64);
t_18 = (2i64);
t_19 = t_17.wrapping_mul(t_18);
t_20 = t_15.wrapping_add(t_19);
t_21 = Cut::cut_9(t_13.clone(), t_20.clone());

t_22 = (t_21 as i64);
v_8_g_prefixLen = crate::go_memory::Place::new(<i64>::default());

(v_8_g_prefixLen).store((t_22).clone());

t_23 = (v_8_g_prefixLen).load();

t_24 = (v_2_g_s).load();

t_25 = (((t_24).deref_place()).field(13, |v| &v.f_13_g_key, |v| &mut v.f_13_g_key)).load();

t_26 = (t_25).len();

t_27 = (t_23 > t_26);
pc = if t_27 { 2 } else { 3 };
}
2 => {
t_28 = <crate::go_memory::Slice<u8>>::default();
t_29 = (0u8);
t_30 = Cut::read_error_11();

(v_4_g_key).store((t_28).clone());

(v_5_g_flags).store((t_29).clone());

(v_6_g_err).store((t_30).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
3 => {
pc = 4;
}
4 => {
t_31 = (v_2_g_s).load();

t_32 = (((t_31).deref_place()).field(18, |v| &v.f_18_g_keyEnd, |v| &mut v.f_18_g_keyEnd)).load();

v_12_g_keyStart = crate::go_memory::Place::new(<i64>::default());

(v_12_g_keyStart).store((t_32).clone());

t_33 = (v_7_g_data).load();

t_34 = (t_33).len();

v_13_g_keyEnd = crate::go_memory::Place::new(<i64>::default());

(v_13_g_keyEnd).store((t_34).clone());

t_35 = (v_3_g_index).load();

t_36 = (1u16);
t_37 = t_35.wrapping_add(t_36);
t_38 = (v_2_g_s).load();

t_39 = (((t_38).deref_place()).field(3, |v| &v.f_3_g_count, |v| &mut v.f_3_g_count)).load();

t_40 = (t_37 < t_39);
pc = if t_40 { 5 } else { 6 };
}
5 => {
t_41 = (v_7_g_data).load();

t_42 = (16i64);
t_43 = (v_3_g_index).load();

t_44 = (1u16);
t_45 = t_43.wrapping_add(t_44);
t_46 = (t_45 as i64);
t_47 = (2i64);
t_48 = t_46.wrapping_mul(t_47);
t_49 = t_42.wrapping_add(t_48);
t_50 = Cut::cut_9(t_41.clone(), t_49.clone());

t_51 = (t_50 as i64);
(v_13_g_keyEnd).store((t_51).clone());

pc = 7;
}
6 => {
pc = 7;
}
7 => {
t_52 = (v_12_g_keyStart).load();

t_53 = (v_2_g_s).load();

t_54 = (((t_53).deref_place()).field(8, |v| &v.f_8_g_keysBlobBase, |v| &mut v.f_8_g_keysBlobBase)).load();

t_55 = (t_52 < t_54);
v_14_g_tmp_14 = crate::go_memory::Place::new(<bool>::default());

t_56 = false;
(v_14_g_tmp_14).store((t_56).clone());

pc = if t_55 { 9 } else { 8 };
}
8 => {
t_57 = (v_13_g_keyEnd).load();

t_58 = (v_12_g_keyStart).load();

t_59 = (t_57 < t_58);
(v_14_g_tmp_14).store((t_59).clone());

pc = 10;
}
9 => {
(v_14_g_tmp_14).store((t_55).clone());

pc = 10;
}
10 => {
t_60 = (v_14_g_tmp_14).load();

v_15_g_tmp_15 = crate::go_memory::Place::new(<bool>::default());

t_61 = false;
(v_15_g_tmp_15).store((t_61).clone());

pc = if t_60 { 12 } else { 11 };
}
11 => {
t_62 = (v_13_g_keyEnd).load();

t_63 = (v_7_g_data).load();

t_64 = (t_63).len();

t_65 = (t_62 > t_64);
(v_15_g_tmp_15).store((t_65).clone());

pc = 13;
}
12 => {
(v_15_g_tmp_15).store((t_60).clone());

pc = 13;
}
13 => {
t_66 = (v_15_g_tmp_15).load();

pc = if t_66 { 14 } else { 15 };
}
14 => {
t_67 = <crate::go_memory::Slice<u8>>::default();
t_68 = (0u8);
t_69 = Cut::read_error_11();

(v_4_g_key).store((t_67).clone());

(v_5_g_flags).store((t_68).clone());

(v_6_g_err).store((t_69).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
15 => {
pc = 16;
}
16 => {
t_70 = (v_7_g_data).load();

t_71 = (v_12_g_keyStart).load();

t_72 = (v_13_g_keyEnd).load();

t_73 = (t_70).view(Some(i64::try_from(t_71.clone()).unwrap_or(-1)), Some(i64::try_from(t_72.clone()).unwrap_or(-1)), None);

v_16_g_suffix = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_16_g_suffix).store((t_73).clone());

t_74 = (v_3_g_index).load();

t_75 = (15u16);
t_76 = (t_74 & t_75);
t_77 = (0u16);
t_78 = (t_76 == t_77);
pc = if t_78 { 17 } else { 18 };
}
17 => {
t_79 = (v_8_g_prefixLen).load();

t_80 = (0i64);
t_81 = (t_79 != t_80);
pc = if t_81 { 20 } else { 21 };
}
18 => {
pc = 19;
}
19 => {
t_96 = (v_8_g_prefixLen).load();

t_97 = (0i64);
t_98 = (t_96 == t_97);
pc = if t_98 { 23 } else { 24 };
}
20 => {
t_82 = <crate::go_memory::Slice<u8>>::default();
t_83 = (0u8);
t_84 = Cut::read_error_11();

(v_4_g_key).store((t_82).clone());

(v_5_g_flags).store((t_83).clone());

(v_6_g_err).store((t_84).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
21 => {
pc = 22;
}
22 => {
t_85 = (v_2_g_s).load();

t_86 = { let _g_receiver = t_85.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5): (u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool)| Cut::cut_17(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5)) };

t_87 = (v_3_g_index).load();

t_88 = (v_16_g_suffix).load();

t_89 = (v_5_g_flags).load();

t_90 = (v_12_g_keyStart).load();

t_91 = (v_13_g_keyEnd).load();

t_92 = false;
let _ = t_86.call_or((t_87.clone(), t_88.clone(), t_89.clone(), t_90.clone(), t_91.clone(), t_92.clone()), crate::go_callable::nil_call);

t_93 = (v_16_g_suffix).load();

t_94 = (v_5_g_flags).load();

t_95 = crate::go_advance_cut_abi::RootCutError::Nil;
(v_4_g_key).store((t_93).clone());

(v_5_g_flags).store((t_94).clone());

(v_6_g_err).store((t_95).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
23 => {
t_99 = (v_2_g_s).load();

t_100 = { let _g_receiver = t_99.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5): (u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool)| Cut::cut_17(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5)) };

t_101 = (v_3_g_index).load();

t_102 = (v_16_g_suffix).load();

t_103 = (v_5_g_flags).load();

t_104 = (v_12_g_keyStart).load();

t_105 = (v_13_g_keyEnd).load();

t_106 = false;
let _ = t_100.call_or((t_101.clone(), t_102.clone(), t_103.clone(), t_104.clone(), t_105.clone(), t_106.clone()), crate::go_callable::nil_call);

t_107 = (v_16_g_suffix).load();

t_108 = (v_5_g_flags).load();

t_109 = crate::go_advance_cut_abi::RootCutError::Nil;
(v_4_g_key).store((t_107).clone());

(v_5_g_flags).store((t_108).clone());

(v_6_g_err).store((t_109).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
24 => {
pc = 25;
}
25 => {
t_110 = (v_8_g_prefixLen).load();

t_111 = (v_16_g_suffix).load();

t_112 = (t_111).len();

t_113 = t_110.wrapping_add(t_112);
v_18_g_totalLen = crate::go_memory::Place::new(<i64>::default());

(v_18_g_totalLen).store((t_113).clone());

t_114 = (v_2_g_s).load();

t_115 = (((t_114).deref_place()).field(10, |v| &v.f_10_g_keyInScratch, |v| &mut v.f_10_g_keyInScratch)).load();

v_19_g_tmp_19 = crate::go_memory::Place::new(<bool>::default());

t_116 = false;
(v_19_g_tmp_19).store((t_116).clone());

pc = if t_115 { 26 } else { 27 };
}
26 => {
t_117 = (v_2_g_s).load();

t_118 = (((t_117).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).load();

t_119 = (t_118).cap();

t_120 = (v_18_g_totalLen).load();

t_121 = (t_119 >= t_120);
(v_19_g_tmp_19).store((t_121).clone());

pc = 28;
}
27 => {
(v_19_g_tmp_19).store((t_115).clone());

pc = 28;
}
28 => {
t_122 = (v_19_g_tmp_19).load();

pc = if t_122 { 29 } else { 30 };
}
29 => {
t_123 = (v_2_g_s).load();

t_124 = (((t_123).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).load();

t_125 = (v_18_g_totalLen).load();

t_126 = (t_124).view(None, Some(i64::try_from(t_125.clone()).unwrap_or(-1)), None);

v_21_g_cur = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_21_g_cur).store((t_126).clone());

t_127 = (v_21_g_cur).load();

t_128 = (v_8_g_prefixLen).load();

t_129 = (t_127).view(Some(i64::try_from(t_128.clone()).unwrap_or(-1)), None, None);

t_130 = (v_16_g_suffix).load();

let _ = (t_129).copy_from(&(t_130));

t_131 = (v_2_g_s).load();

t_132 = (v_21_g_cur).load();

(((t_131).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).store((t_132).clone());

t_133 = (v_2_g_s).load();

t_134 = { let _g_receiver = t_133.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5): (u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool)| Cut::cut_17(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5)) };

t_135 = (v_3_g_index).load();

t_136 = (v_21_g_cur).load();

t_137 = (v_5_g_flags).load();

t_138 = (v_12_g_keyStart).load();

t_139 = (v_13_g_keyEnd).load();

t_140 = true;
let _ = t_134.call_or((t_135.clone(), t_136.clone(), t_137.clone(), t_138.clone(), t_139.clone(), t_140.clone()), crate::go_callable::nil_call);

t_141 = (v_21_g_cur).load();

t_142 = (v_5_g_flags).load();

t_143 = crate::go_advance_cut_abi::RootCutError::Nil;
(v_4_g_key).store((t_141).clone());

(v_5_g_flags).store((t_142).clone());

(v_6_g_err).store((t_143).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
30 => {
pc = 31;
}
31 => {
t_144 = (v_2_g_s).load();

t_145 = (((t_144).deref_place()).field(13, |v| &v.f_13_g_key, |v| &mut v.f_13_g_key)).load();

v_23_g_prevKey = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_23_g_prevKey).store((t_145).clone());

t_146 = (v_2_g_s).load();

t_147 = { let _g_receiver = t_146.clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (i64,)| Cut::cut_25(_g_receiver.clone(), _g_arg_0)) };

t_148 = (v_18_g_totalLen).load();

t_149 = t_147.call_or((t_148.clone(),), crate::go_callable::nil_call);

v_24_g_cur = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_24_g_cur).store((t_149).clone());

t_150 = (v_24_g_cur).load();

t_151 = (t_150).len();

t_152 = (v_18_g_totalLen).load();

t_153 = (t_151 != t_152);
pc = if t_153 { 32 } else { 33 };
}
32 => {
t_154 = <crate::go_memory::Slice<u8>>::default();
t_155 = (0u8);
t_156 = Cut::read_error_11();

(v_4_g_key).store((t_154).clone());

(v_5_g_flags).store((t_155).clone());

(v_6_g_err).store((t_156).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
33 => {
pc = 34;
}
34 => {
t_157 = (v_24_g_cur).load();

t_158 = (v_23_g_prevKey).load();

t_159 = (v_8_g_prefixLen).load();

t_160 = (t_158).view(None, Some(i64::try_from(t_159.clone()).unwrap_or(-1)), None);

let _ = (t_157).copy_from(&(t_160));

t_161 = (v_24_g_cur).load();

t_162 = (v_8_g_prefixLen).load();

t_163 = (t_161).view(Some(i64::try_from(t_162.clone()).unwrap_or(-1)), None, None);

t_164 = (v_16_g_suffix).load();

let _ = (t_163).copy_from(&(t_164));

t_165 = (v_2_g_s).load();

t_166 = { let _g_receiver = t_165.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5): (u16, crate::go_memory::Slice<u8>, u8, i64, i64, bool)| Cut::cut_17(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5)) };

t_167 = (v_3_g_index).load();

t_168 = (v_24_g_cur).load();

t_169 = (v_5_g_flags).load();

t_170 = (v_12_g_keyStart).load();

t_171 = (v_13_g_keyEnd).load();

t_172 = true;
let _ = t_166.call_or((t_167.clone(), t_168.clone(), t_169.clone(), t_170.clone(), t_171.clone(), t_172.clone()), crate::go_callable::nil_call);

t_173 = (v_24_g_cur).load();

t_174 = (v_5_g_flags).load();

t_175 = crate::go_advance_cut_abi::RootCutError::Nil;
(v_4_g_key).store((t_173).clone());

(v_5_g_flags).store((t_174).clone());

(v_6_g_err).store((t_175).clone());

return (v_4_g_key.load(), v_5_g_flags.load(), v_6_g_err.load());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
