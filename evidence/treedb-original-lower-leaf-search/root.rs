pub fn s_1_g_searchLeafColumnarPrefixV2<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_9>, mut v_3_g_key: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_root_cut_abi::RootCutError) {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_key = crate::go_memory::Place::new(v_3_g_key);
let mut v_4_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_5_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_6_g_: crate::go_memory::Place<crate::go_root_cut_abi::RootCutError> = crate::go_memory::Place::new(crate::go_root_cut_abi::RootCutError::Nil);
let mut v_7_g_err: crate::go_memory::Place<crate::go_root_cut_abi::RootCutError> = crate::go_memory::Place::new(crate::go_root_cut_abi::RootCutError::Nil);
let mut v_9_g_data: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_10_g_count: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_12_g_keysBlobBase: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_13_g_prefixStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_14_g_keyDirEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_17_g_prefixDirEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_18_g_tmp_18: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_20_g_interval: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_21_g_restarts: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_22_g_lo: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_23_g_hi: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_24_g_mid: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_25_g_idx: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_26_g_keyOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_27_g_keyStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_29_g_keyEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_30_g_tmp_30: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_31_g_tmp_31: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_32_g_restartPrefixLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_33_g_k: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_35_g_pos: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_36_g_blockStart: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_37_g_blockEnd: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_2: crate::go_callable::Func<(), crate::go_root_cut_abi::RootCutError> = crate::go_callable::Func::default();
let mut t_3: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_4: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_5: bool = false;
let mut t_6: u16 = 0;
let mut t_7: bool = false;
let mut t_8: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_9: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_10: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_11: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_12: crate::go_callable::Func<(), u16> = crate::go_callable::Func::default();
let mut t_13: u16 = 0;
let mut t_14: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_15: i64 = 0;
let mut t_16: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_17: i64 = 0;
let mut t_18: u16 = 0;
let mut t_19: u16 = 0;
let mut t_20: bool = false;
let mut t_21: u16 = 0;
let mut t_22: bool = false;
let mut t_23: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_24: i64 = 0;
let mut t_25: u16 = 0;
let mut t_26: i64 = 0;
let mut t_27: i64 = 0;
let mut t_28: i64 = 0;
let mut t_29: i64 = 0;
let mut t_30: i64 = 0;
let mut t_31: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_32: i64 = 0;
let mut t_33: bool = false;
let mut t_34: u16 = 0;
let mut t_35: bool = false;
let mut t_36: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_37: i64 = 0;
let mut t_38: u16 = 0;
let mut t_39: i64 = 0;
let mut t_40: i64 = 0;
let mut t_41: i64 = 0;
let mut t_42: i64 = 0;
let mut t_43: i64 = 0;
let mut t_44: i64 = 0;
let mut t_45: bool = false;
let mut t_46: bool = false;
let mut t_47: i64 = 0;
let mut t_48: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_49: i64 = 0;
let mut t_50: bool = false;
let mut t_51: bool = false;
let mut t_52: u16 = 0;
let mut t_53: bool = false;
let mut t_54: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_55: u16 = 0;
let mut t_56: u16 = 0;
let mut t_57: bool = false;
let mut t_58: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_59: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u16, i64, i64, u16, u16, crate::go_memory::Slice<u8>), (u16, bool, crate::go_root_cut_abi::RootCutError)> = crate::go_callable::Func::default();
let mut t_60: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_61: u16 = 0;
let mut t_62: i64 = 0;
let mut t_63: i64 = 0;
let mut t_64: u16 = 0;
let mut t_65: u16 = 0;
let mut t_66: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_67: u16 = 0;
let mut t_68: bool = false;
let mut t_69: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_70: i64 = 0;
let mut t_71: u16 = 0;
let mut t_72: i64 = 0;
let mut t_73: i64 = 0;
let mut t_74: i64 = 0;
let mut t_75: i64 = 0;
let mut t_76: i64 = 0;
let mut t_77: i64 = 0;
let mut t_78: i64 = 0;
let mut t_79: i64 = 0;
let mut t_80: i64 = 0;
let mut t_81: bool = false;
let mut t_82: i64 = 0;
let mut t_83: i64 = 0;
let mut t_84: i64 = 0;
let mut t_85: i64 = 0;
let mut t_86: i64 = 0;
let mut t_87: bool = false;
let mut t_88: i64 = 0;
let mut t_89: i64 = 0;
let mut t_90: i64 = 0;
let mut t_91: u64 = 0;
let mut t_92: i64 = 0;
let mut t_93: u64 = 0;
let mut t_94: i64 = 0;
let mut t_95: i64 = 0;
let mut t_96: i64 = 0;
let mut t_97: i64 = 0;
let mut t_98: u16 = 0;
let mut t_99: u16 = 0;
let mut t_100: u16 = 0;
let mut t_101: bool = false;
let mut t_102: i64 = 0;
let mut t_103: i64 = 0;
let mut t_104: u16 = 0;
let mut t_105: i64 = 0;
let mut t_106: i64 = 0;
let mut t_107: i64 = 0;
let mut t_108: i64 = 0;
let mut t_109: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_110: i64 = 0;
let mut t_111: u16 = 0;
let mut t_112: i64 = 0;
let mut t_113: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_114: i64 = 0;
let mut t_115: u16 = 0;
let mut t_116: u16 = 0;
let mut t_117: u16 = 0;
let mut t_118: u16 = 0;
let mut t_119: bool = false;
let mut t_120: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_121: i64 = 0;
let mut t_122: i64 = 0;
let mut t_123: i64 = 0;
let mut t_124: u16 = 0;
let mut t_125: i64 = 0;
let mut t_126: i64 = 0;
let mut t_127: i64 = 0;
let mut t_128: bool = false;
let mut t_129: bool = false;
let mut t_130: i64 = 0;
let mut t_131: i64 = 0;
let mut t_132: bool = false;
let mut t_133: bool = false;
let mut t_134: bool = false;
let mut t_135: i64 = 0;
let mut t_136: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_137: i64 = 0;
let mut t_138: bool = false;
let mut t_139: bool = false;
let mut t_140: u16 = 0;
let mut t_141: bool = false;
let mut t_142: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_143: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_144: i64 = 0;
let mut t_145: u16 = 0;
let mut t_146: i64 = 0;
let mut t_147: i64 = 0;
let mut t_148: i64 = 0;
let mut t_149: i64 = 0;
let mut t_150: u16 = 0;
let mut t_151: i64 = 0;
let mut t_152: i64 = 0;
let mut t_153: i64 = 0;
let mut t_154: bool = false;
let mut t_155: u16 = 0;
let mut t_156: bool = false;
let mut t_157: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_158: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_159: i64 = 0;
let mut t_160: i64 = 0;
let mut t_161: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_162: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_163: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_164: i64 = 0;
let mut t_165: i64 = 0;
let mut t_166: bool = false;
let mut t_167: i64 = 0;
let mut t_168: i64 = 0;
let mut t_169: i64 = 0;
let mut t_170: i64 = 0;
let mut t_171: i64 = 0;
let mut t_172: u16 = 0;
let mut t_173: i64 = 0;
let mut t_174: i64 = 0;
let mut t_175: bool = false;
let mut t_176: i64 = 0;
let mut t_177: i64 = 0;
let mut t_178: i64 = 0;
let mut t_179: i64 = 0;
let mut t_180: i64 = 0;
let mut t_181: u16 = 0;
let mut t_182: u16 = 0;
let mut t_183: i64 = 0;
let mut t_184: u16 = 0;
let mut t_185: u16 = 0;
let mut t_186: u16 = 0;
let mut t_187: u16 = 0;
let mut t_188: bool = false;
let mut t_189: u16 = 0;
let mut t_190: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_191: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u16, i64, i64, u16, u16, crate::go_memory::Slice<u8>), (u16, bool, crate::go_root_cut_abi::RootCutError)> = crate::go_callable::Func::default();
let mut t_192: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_193: u16 = 0;
let mut t_194: i64 = 0;
let mut t_195: i64 = 0;
let mut t_196: u16 = 0;
let mut t_197: u16 = 0;
let mut t_198: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_199: u16 = 0;
let mut t_200: bool = false;
let mut t_201: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_n).load();

t_2 = { let _g_receiver = t_1.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_8(_g_receiver.clone())) };

t_3 = t_2.call_or((), crate::go_callable::nil_call);

v_7_g_err = crate::go_memory::Place::new(<crate::go_root_cut_abi::RootCutError>::default());

(v_7_g_err).store((t_3).clone());

t_4 = (v_7_g_err).load();

t_5 = !t_4.is_nil();

pc = if t_5 { 2 } else { 3 };
}
2 => {
t_6 = (0u16);
t_7 = false;
t_8 = (v_7_g_err).load();

return (t_6.clone(), t_7.clone(), t_8.clone());
}
3 => {
pc = 4;
}
4 => {
t_9 = (v_2_g_n).load();

t_10 = (((t_9).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

v_9_g_data = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_9_g_data).store((t_10).clone());

t_11 = (v_2_g_n).load();

t_12 = { let _g_receiver = t_11.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_11(_g_receiver.clone())) };

t_13 = t_12.call_or((), crate::go_callable::nil_call);

v_10_g_count = crate::go_memory::Place::new(<u16>::default());

(v_10_g_count).store((t_13).clone());

t_14 = (v_2_g_n).load();

t_15 = (((t_14).deref_place()).field(18, |v| &v.f_18_g_leafColPrefixKeysBlobBase, |v| &mut v.f_18_g_leafColPrefixKeysBlobBase)).load();

v_12_g_keysBlobBase = crate::go_memory::Place::new(<i64>::default());

(v_12_g_keysBlobBase).store((t_15).clone());

t_16 = (v_2_g_n).load();

t_17 = (((t_16).deref_place()).field(15, |v| &v.f_15_g_leafColPrefixPrefixStart, |v| &mut v.f_15_g_leafColPrefixPrefixStart)).load();

v_13_g_prefixStart = crate::go_memory::Place::new(<i64>::default());

(v_13_g_prefixStart).store((t_17).clone());

t_18 = (v_10_g_count).load();

t_19 = (0u16);
t_20 = (t_18 == t_19);
pc = if t_20 { 5 } else { 6 };
}
5 => {
t_21 = (0u16);
t_22 = false;
t_23 = crate::go_root_cut_abi::RootCutError::Nil;
return (t_21.clone(), t_22.clone(), t_23.clone());
}
6 => {
pc = 7;
}
7 => {
t_24 = (16i64);
t_25 = (v_10_g_count).load();

t_26 = (t_25 as i64);
t_27 = (2i64);
t_28 = t_26.wrapping_mul(t_27);
t_29 = t_24.wrapping_add(t_28);
v_14_g_keyDirEnd = crate::go_memory::Place::new(<i64>::default());

(v_14_g_keyDirEnd).store((t_29).clone());

t_30 = (v_14_g_keyDirEnd).load();

t_31 = (v_9_g_data).load();

t_32 = (t_31).len();

t_33 = (t_30 > t_32);
pc = if t_33 { 8 } else { 9 };
}
8 => {
t_34 = (0u16);
t_35 = false;
t_36 = Cut::read_error_16();

return (t_34.clone(), t_35.clone(), t_36.clone());
}
9 => {
pc = 10;
}
10 => {
t_37 = (v_13_g_prefixStart).load();

t_38 = (v_10_g_count).load();

t_39 = (t_38 as i64);
t_40 = (2i64);
t_41 = t_39.wrapping_mul(t_40);
t_42 = t_37.wrapping_add(t_41);
v_17_g_prefixDirEnd = crate::go_memory::Place::new(<i64>::default());

(v_17_g_prefixDirEnd).store((t_42).clone());

t_43 = (v_13_g_prefixStart).load();

t_44 = (16i64);
t_45 = (t_43 < t_44);
v_18_g_tmp_18 = crate::go_memory::Place::new(<bool>::default());

t_46 = false;
(v_18_g_tmp_18).store((t_46).clone());

pc = if t_45 { 12 } else { 11 };
}
11 => {
t_47 = (v_17_g_prefixDirEnd).load();

t_48 = (v_9_g_data).load();

t_49 = (t_48).len();

t_50 = (t_47 > t_49);
(v_18_g_tmp_18).store((t_50).clone());

pc = 13;
}
12 => {
(v_18_g_tmp_18).store((t_45).clone());

pc = 13;
}
13 => {
t_51 = (v_18_g_tmp_18).load();

pc = if t_51 { 14 } else { 15 };
}
14 => {
t_52 = (0u16);
t_53 = false;
t_54 = Cut::read_error_16();

return (t_52.clone(), t_53.clone(), t_54.clone());
}
15 => {
pc = 16;
}
16 => {
t_55 = (v_10_g_count).load();

t_56 = (16u16);
t_57 = (t_55 <= t_56);
pc = if t_57 { 17 } else { 18 };
}
17 => {
t_58 = (v_2_g_n).load();

t_59 = { let _g_receiver = t_58.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5, _g_arg_6): (crate::go_memory::Slice<u8>, u16, i64, i64, u16, u16, crate::go_memory::Slice<u8>)| Cut::cut_19(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5, _g_arg_6)) };

t_60 = (v_9_g_data).load();

t_61 = (v_10_g_count).load();

t_62 = (v_12_g_keysBlobBase).load();

t_63 = (v_13_g_prefixStart).load();

t_64 = (0u16);
t_65 = (v_10_g_count).load();

t_66 = (v_3_g_key).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = t_59.call_or((t_60.clone(), t_61.clone(), t_62.clone(), t_63.clone(), t_64.clone(), t_65.clone(), t_66.clone()), crate::go_callable::nil_call);
t_67 = _g_call_result_0;
t_68 = _g_call_result_1;
t_69 = _g_call_result_2;
}

return (t_67.clone(), t_68.clone(), t_69.clone());
}
18 => {
pc = 19;
}
19 => {
t_70 = (16i64);
v_20_g_interval = crate::go_memory::Place::new(<i64>::default());

(v_20_g_interval).store((t_70).clone());

t_71 = (v_10_g_count).load();

t_72 = (t_71 as i64);
t_73 = (v_20_g_interval).load();

t_74 = t_72.wrapping_add(t_73);
t_75 = (1i64);
t_76 = t_74.wrapping_sub(t_75);
t_77 = (v_20_g_interval).load();

t_78 = t_76.wrapping_div(t_77);
v_21_g_restarts = crate::go_memory::Place::new(<i64>::default());

(v_21_g_restarts).store((t_78).clone());

t_79 = (v_21_g_restarts).load();

t_80 = (0i64);
t_81 = (t_79 <= t_80);
pc = if t_81 { 20 } else { 21 };
}
20 => {
t_82 = (1i64);
(v_21_g_restarts).store((t_82).clone());

pc = 22;
}
21 => {
pc = 22;
}
22 => {
t_83 = (0i64);
v_22_g_lo = crate::go_memory::Place::new(<i64>::default());

(v_22_g_lo).store((t_83).clone());

t_84 = (v_21_g_restarts).load();

v_23_g_hi = crate::go_memory::Place::new(<i64>::default());

(v_23_g_hi).store((t_84).clone());

pc = 23;
}
23 => {
t_85 = (v_22_g_lo).load();

t_86 = (v_23_g_hi).load();

t_87 = (t_85 < t_86);
pc = if t_87 { 24 } else { 26 };
}
24 => {
t_88 = (v_22_g_lo).load();

t_89 = (v_23_g_hi).load();

t_90 = t_88.wrapping_add(t_89);
t_91 = (t_90 as u64);
t_92 = (1i64);
t_93 = { if t_92 < 0 { panic!("negative Go shift count"); } if (t_92 as u128) >= (u64::BITS as u128) { 0 } else { t_91 >> (t_92 as u32) } };
t_94 = (t_93 as i64);
v_24_g_mid = crate::go_memory::Place::new(<i64>::default());

(v_24_g_mid).store((t_94).clone());

t_95 = (v_24_g_mid).load();

t_96 = (v_20_g_interval).load();

t_97 = t_95.wrapping_mul(t_96);
t_98 = (t_97 as u16);
v_25_g_idx = crate::go_memory::Place::new(<u16>::default());

(v_25_g_idx).store((t_98).clone());

t_99 = (v_25_g_idx).load();

t_100 = (v_10_g_count).load();

t_101 = (t_99 >= t_100);
pc = if t_101 { 27 } else { 28 };
}
25 => {
pc = 23;
}
26 => {
t_171 = (v_22_g_lo).load();

v_35_g_pos = crate::go_memory::Place::new(<i64>::default());

(v_35_g_pos).store((t_171).clone());

t_172 = (0u16);
v_36_g_blockStart = crate::go_memory::Place::new(<u16>::default());

(v_36_g_blockStart).store((t_172).clone());

t_173 = (v_35_g_pos).load();

t_174 = (0i64);
t_175 = (t_173 > t_174);
pc = if t_175 { 48 } else { 49 };
}
27 => {
t_102 = (v_24_g_mid).load();

(v_23_g_hi).store((t_102).clone());

pc = 25;
}
28 => {
pc = 29;
}
29 => {
t_103 = (16i64);
t_104 = (v_25_g_idx).load();

t_105 = (t_104 as i64);
t_106 = (2i64);
t_107 = t_105.wrapping_mul(t_106);
t_108 = t_103.wrapping_add(t_107);
v_26_g_keyOff = crate::go_memory::Place::new(<i64>::default());

(v_26_g_keyOff).store((t_108).clone());

t_109 = (v_9_g_data).load();

t_110 = (v_26_g_keyOff).load();

t_111 = Cut::cut_28(t_109.clone(), t_110.clone());

t_112 = (t_111 as i64);
v_27_g_keyStart = crate::go_memory::Place::new(<i64>::default());

(v_27_g_keyStart).store((t_112).clone());

t_113 = (v_9_g_data).load();

t_114 = (t_113).len();

v_29_g_keyEnd = crate::go_memory::Place::new(<i64>::default());

(v_29_g_keyEnd).store((t_114).clone());

t_115 = (v_25_g_idx).load();

t_116 = (1u16);
t_117 = t_115.wrapping_add(t_116);
t_118 = (v_10_g_count).load();

t_119 = (t_117 < t_118);
pc = if t_119 { 30 } else { 31 };
}
30 => {
t_120 = (v_9_g_data).load();

t_121 = (v_26_g_keyOff).load();

t_122 = (2i64);
t_123 = t_121.wrapping_add(t_122);
t_124 = Cut::cut_28(t_120.clone(), t_123.clone());

t_125 = (t_124 as i64);
(v_29_g_keyEnd).store((t_125).clone());

pc = 32;
}
31 => {
pc = 32;
}
32 => {
t_126 = (v_27_g_keyStart).load();

t_127 = (v_12_g_keysBlobBase).load();

t_128 = (t_126 < t_127);
v_30_g_tmp_30 = crate::go_memory::Place::new(<bool>::default());

t_129 = false;
(v_30_g_tmp_30).store((t_129).clone());

pc = if t_128 { 34 } else { 33 };
}
33 => {
t_130 = (v_29_g_keyEnd).load();

t_131 = (v_27_g_keyStart).load();

t_132 = (t_130 < t_131);
(v_30_g_tmp_30).store((t_132).clone());

pc = 35;
}
34 => {
(v_30_g_tmp_30).store((t_128).clone());

pc = 35;
}
35 => {
t_133 = (v_30_g_tmp_30).load();

v_31_g_tmp_31 = crate::go_memory::Place::new(<bool>::default());

t_134 = false;
(v_31_g_tmp_31).store((t_134).clone());

pc = if t_133 { 37 } else { 36 };
}
36 => {
t_135 = (v_29_g_keyEnd).load();

t_136 = (v_9_g_data).load();

t_137 = (t_136).len();

t_138 = (t_135 > t_137);
(v_31_g_tmp_31).store((t_138).clone());

pc = 38;
}
37 => {
(v_31_g_tmp_31).store((t_133).clone());

pc = 38;
}
38 => {
t_139 = (v_31_g_tmp_31).load();

pc = if t_139 { 39 } else { 40 };
}
39 => {
t_140 = (0u16);
t_141 = false;
t_142 = Cut::read_error_16();

return (t_140.clone(), t_141.clone(), t_142.clone());
}
40 => {
pc = 41;
}
41 => {
t_143 = (v_9_g_data).load();

t_144 = (v_13_g_prefixStart).load();

t_145 = (v_25_g_idx).load();

t_146 = (t_145 as i64);
t_147 = (2i64);
t_148 = t_146.wrapping_mul(t_147);
t_149 = t_144.wrapping_add(t_148);
t_150 = Cut::cut_28(t_143.clone(), t_149.clone());

t_151 = (t_150 as i64);
v_32_g_restartPrefixLen = crate::go_memory::Place::new(<i64>::default());

(v_32_g_restartPrefixLen).store((t_151).clone());

t_152 = (v_32_g_restartPrefixLen).load();

t_153 = (0i64);
t_154 = (t_152 != t_153);
pc = if t_154 { 42 } else { 43 };
}
42 => {
t_155 = (0u16);
t_156 = false;
t_157 = Cut::read_error_16();

return (t_155.clone(), t_156.clone(), t_157.clone());
}
43 => {
pc = 44;
}
44 => {
t_158 = (v_9_g_data).load();

t_159 = (v_27_g_keyStart).load();

t_160 = (v_29_g_keyEnd).load();

t_161 = (t_158).view(Some(i64::try_from(t_159.clone()).unwrap_or(-1)), Some(i64::try_from(t_160.clone()).unwrap_or(-1)), None);

v_33_g_k = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_33_g_k).store((t_161).clone());

t_162 = (v_33_g_k).load();

t_163 = (v_3_g_key).load();

t_164 = Cut::cut_34(t_162.clone(), t_163.clone());

t_165 = (0i64);
t_166 = (t_164 <= t_165);
pc = if t_166 { 45 } else { 46 };
}
45 => {
t_167 = (v_24_g_mid).load();

t_168 = (1i64);
t_169 = t_167.wrapping_add(t_168);
(v_22_g_lo).store((t_169).clone());

pc = 47;
}
46 => {
t_170 = (v_24_g_mid).load();

(v_23_g_hi).store((t_170).clone());

pc = 47;
}
47 => {
pc = 25;
}
48 => {
t_176 = (v_35_g_pos).load();

t_177 = (1i64);
t_178 = t_176.wrapping_sub(t_177);
t_179 = (v_20_g_interval).load();

t_180 = t_178.wrapping_mul(t_179);
t_181 = (t_180 as u16);
(v_36_g_blockStart).store((t_181).clone());

pc = 50;
}
49 => {
pc = 50;
}
50 => {
t_182 = (v_36_g_blockStart).load();

t_183 = (v_20_g_interval).load();

t_184 = (t_183 as u16);
t_185 = t_182.wrapping_add(t_184);
v_37_g_blockEnd = crate::go_memory::Place::new(<u16>::default());

(v_37_g_blockEnd).store((t_185).clone());

t_186 = (v_37_g_blockEnd).load();

t_187 = (v_10_g_count).load();

t_188 = (t_186 > t_187);
pc = if t_188 { 51 } else { 52 };
}
51 => {
t_189 = (v_10_g_count).load();

(v_37_g_blockEnd).store((t_189).clone());

pc = 53;
}
52 => {
pc = 53;
}
53 => {
t_190 = (v_2_g_n).load();

t_191 = { let _g_receiver = t_190.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5, _g_arg_6): (crate::go_memory::Slice<u8>, u16, i64, i64, u16, u16, crate::go_memory::Slice<u8>)| Cut::cut_19(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5, _g_arg_6)) };

t_192 = (v_9_g_data).load();

t_193 = (v_10_g_count).load();

t_194 = (v_12_g_keysBlobBase).load();

t_195 = (v_13_g_prefixStart).load();

t_196 = (v_36_g_blockStart).load();

t_197 = (v_37_g_blockEnd).load();

t_198 = (v_3_g_key).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = t_191.call_or((t_192.clone(), t_193.clone(), t_194.clone(), t_195.clone(), t_196.clone(), t_197.clone(), t_198.clone()), crate::go_callable::nil_call);
t_199 = _g_call_result_0;
t_200 = _g_call_result_1;
t_201 = _g_call_result_2;
}

return (t_199.clone(), t_200.clone(), t_201.clone());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
