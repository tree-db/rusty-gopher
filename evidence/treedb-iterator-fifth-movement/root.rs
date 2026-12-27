pub fn s_1_g_Next<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_it: crate::go_memory::Ptr<crate::go_memory_types::Record_3>) -> () {
let mut v_2_g_it = crate::go_memory::Place::new(v_2_g_it);
let mut v_5_g_top: crate::go_memory::Place<crate::go_memory::Ptr<crate::go_memory_types::Record_9>> = crate::go_memory::Place::new(<crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default());
let mut v_6_g_nextIdx: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_7_g_tmp_7: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_8_g_tmp_8: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_9_g_tmp_9: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_10_g_tmp_10: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_11_g_endIdx: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_12_g_err: crate::go_memory::Place<crate::go_root_cut_abi::RootCutError> = crate::go_memory::Place::new(crate::go_root_cut_abi::RootCutError::Nil);
let mut v_14_g_keyView: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_15_g_flags: crate::go_memory::Place<u8> = crate::go_memory::Place::new(0);
let mut v_16_g_err: crate::go_memory::Place<crate::go_root_cut_abi::RootCutError> = crate::go_memory::Place::new(crate::go_root_cut_abi::RootCutError::Nil);
let mut v_18_g_tmp_18: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_19_g_tmp_19: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_21_g_tmp_21: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_2: bool = false;
let mut t_3: bool = false;
let mut t_4: Vec<u8> = Vec::new();
let mut t_5: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_6: crate::go_memory::Slice<crate::go_memory_types::Record_9> = <crate::go_memory::Slice<crate::go_memory_types::Record_9>>::default();
let mut t_7: i64 = 0;
let mut t_8: i64 = 0;
let mut t_9: bool = false;
let mut t_10: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_11: bool = false;
let mut t_12: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_13: crate::go_memory::Slice<crate::go_memory_types::Record_9> = <crate::go_memory::Slice<crate::go_memory_types::Record_9>>::default();
let mut t_14: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_15: crate::go_memory::Slice<crate::go_memory_types::Record_9> = <crate::go_memory::Slice<crate::go_memory_types::Record_9>>::default();
let mut t_16: i64 = 0;
let mut t_17: i64 = 0;
let mut t_18: i64 = 0;
let mut t_19: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_20: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_21: bool = false;
let mut t_22: bool = false;
let mut t_23: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_24: i64 = 0;
let mut t_25: i64 = 0;
let mut t_26: i64 = 0;
let mut t_27: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_28: i64 = 0;
let mut t_29: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_30: bool = false;
let mut t_31: bool = false;
let mut t_32: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_33: bool = false;
let mut t_34: bool = false;
let mut t_35: bool = false;
let mut t_36: i64 = 0;
let mut t_37: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_38: u16 = 0;
let mut t_39: i64 = 0;
let mut t_40: bool = false;
let mut t_41: bool = false;
let mut t_42: bool = false;
let mut t_43: i64 = 0;
let mut t_44: u16 = 0;
let mut t_45: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_46: u16 = 0;
let mut t_47: u16 = 0;
let mut t_48: u16 = 0;
let mut t_49: bool = false;
let mut t_50: bool = false;
let mut t_51: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_52: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_53: bool = false;
let mut t_54: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_55: i64 = 0;
let mut t_56: i64 = 0;
let mut t_57: bool = false;
let mut t_58: i64 = 0;
let mut t_59: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_60: i64 = 0;
let mut t_61: bool = false;
let mut t_62: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_63: bool = false;
let mut t_64: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_65: i64 = 0;
let mut t_66: i64 = 0;
let mut t_67: i64 = 0;
let mut t_68: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_69: i64 = 0;
let mut t_70: i64 = 0;
let mut t_71: bool = false;
let mut t_72: bool = false;
let mut t_73: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_74: u16 = 0;
let mut t_75: i64 = 0;
let mut t_76: i64 = 0;
let mut t_77: i64 = 0;
let mut t_78: i64 = 0;
let mut t_79: bool = false;
let mut t_80: bool = false;
let mut t_81: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_82: crate::go_memory::Ptr<crate::go_memory_types::Record_19> = <crate::go_memory::Ptr<crate::go_memory_types::Record_19>>::default();
let mut t_83: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), (u16, bool, crate::go_root_cut_abi::RootCutError)> = crate::go_callable::Func::default();
let mut t_84: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_85: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_86: u16 = 0;
let mut t_87: bool = false;
let mut t_88: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_89: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_90: bool = false;
let mut t_91: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_92: u16 = 0;
let mut t_93: i64 = 0;
let mut t_94: i64 = 0;
let mut t_95: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_96: i64 = 0;
let mut t_97: bool = false;
let mut t_98: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_99: bool = false;
let mut t_100: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_101: crate::go_memory::Ptr<crate::go_memory_types::Record_201> = <crate::go_memory::Ptr<crate::go_memory_types::Record_201>>::default();
let mut t_102: crate::go_callable::Func<(u16,), (crate::go_memory::Slice<u8>, u8, crate::go_root_cut_abi::RootCutError)> = crate::go_callable::Func::default();
let mut t_103: i64 = 0;
let mut t_104: u16 = 0;
let mut t_105: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_106: u8 = 0;
let mut t_107: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_108: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_109: bool = false;
let mut t_110: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_111: crate::go_root_cut_abi::RootCutError = crate::go_root_cut_abi::RootCutError::Nil;
let mut t_112: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_113: bool = false;
let mut t_114: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_115: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_116: bool = false;
let mut t_117: bool = false;
let mut t_118: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_119: i64 = 0;
let mut t_120: i64 = 0;
let mut t_121: bool = false;
let mut t_122: bool = false;
let mut t_123: bool = false;
let mut t_124: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_125: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_126: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_127: i64 = 0;
let mut t_128: i64 = 0;
let mut t_129: bool = false;
let mut t_130: bool = false;
let mut t_131: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_132: bool = false;
let mut t_133: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_134: bool = false;
let mut t_135: bool = false;
let mut t_136: bool = false;
let mut t_137: u8 = 0;
let mut t_138: u8 = 0;
let mut t_139: u8 = 0;
let mut t_140: u8 = 0;
let mut t_141: bool = false;
let mut t_142: bool = false;
let mut t_143: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_144: i64 = 0;
let mut t_145: i64 = 0;
let mut t_146: i64 = 0;
let mut t_147: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_148: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_149: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_150: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_151: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_152: u8 = 0;
let mut t_153: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_154: crate::go_memory_types::Record_209 = <crate::go_memory_types::Record_209>::default();
let mut t_155: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_156: u8 = 0;
let mut t_157: u8 = 0;
let mut t_158: u8 = 0;
let mut t_159: u8 = 0;
let mut t_160: bool = false;
let mut t_161: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_162: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_163: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_164: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_165: u8 = <u8>::default();
let mut t_166: u8 = <u8>::default();
let mut t_167: bool = false;
let mut t_168: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_169: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_170: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_171: i64 = 0;
let mut t_172: i64 = 0;
let mut t_173: i64 = 0;
let mut t_174: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_175: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_it).load();

t_2 = (((t_1).deref_place()).field(11, |v| &v.f_11_g_valid, |v| &mut v.f_11_g_valid)).load();

t_3 = !t_2;
pc = if t_3 { 2 } else { 3 };
}
2 => {
t_4 = b"iterator invalid".to_vec();
{ let _ = t_4.clone(); panic!("unsupported private checked Go panic edge"); }

pc = 4;
}
3 => {
pc = 4;
}
4 => {
t_5 = (v_2_g_it).load();

t_6 = (((t_5).deref_place()).field(5, |v| &v.f_5_g_stack, |v| &mut v.f_5_g_stack)).load();

t_7 = (t_6).len();

t_8 = (0i64);
t_9 = (t_7 == t_8);
pc = if t_9 { 5 } else { 6 };
}
5 => {
return ();
}
6 => {
pc = 7;
}
7 => {
t_10 = (v_2_g_it).load();

t_11 = true;
(((t_10).deref_place()).field(36, |v| &v.f_36_g_prefetchArmed, |v| &mut v.f_36_g_prefetchArmed)).store((t_11).clone());

t_12 = (v_2_g_it).load();

t_13 = (((t_12).deref_place()).field(5, |v| &v.f_5_g_stack, |v| &mut v.f_5_g_stack)).load();

t_14 = (v_2_g_it).load();

t_15 = (((t_14).deref_place()).field(5, |v| &v.f_5_g_stack, |v| &mut v.f_5_g_stack)).load();

t_16 = (t_15).len();

t_17 = (1i64);
t_18 = t_16.wrapping_sub(t_17);
t_19 = ((t_13).index_place(i64::try_from(t_18.clone()).unwrap_or(-1))).address();

v_5_g_top = crate::go_memory::Place::new(<crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default());

(v_5_g_top).store((t_19).clone());

t_20 = (v_2_g_it).load();

t_21 = (((t_20).deref_place()).field(43, |v| &v.f_43_g_reverse, |v| &mut v.f_43_g_reverse)).load();

t_22 = !t_21;
pc = if t_22 { 8 } else { 9 };
}
8 => {
t_23 = (v_5_g_top).load();

t_24 = (((t_23).deref_place()).field(4, |v| &v.f_4_g_Index, |v| &mut v.f_4_g_Index)).load();

t_25 = (1i64);
t_26 = t_24.wrapping_add(t_25);
v_6_g_nextIdx = crate::go_memory::Place::new(<i64>::default());

(v_6_g_nextIdx).store((t_26).clone());

t_27 = (v_5_g_top).load();

t_28 = (v_6_g_nextIdx).load();

(((t_27).deref_place()).field(4, |v| &v.f_4_g_Index, |v| &mut v.f_4_g_Index)).store((t_28).clone());

t_29 = (v_2_g_it).load();

t_30 = ((((t_29).deref_place()).field(7, |v| &v.f_7_g_leafState, |v| &mut v.f_7_g_leafState)).field(0, |v| &v.f_0_g_valid, |v| &mut v.f_0_g_valid)).load();

v_7_g_tmp_7 = crate::go_memory::Place::new(<bool>::default());

t_31 = false;
(v_7_g_tmp_7).store((t_31).clone());

pc = if t_30 { 11 } else { 12 };
}
9 => {
pc = 10;
}
10 => {
t_170 = (v_5_g_top).load();

t_171 = (((t_170).deref_place()).field(4, |v| &v.f_4_g_Index, |v| &mut v.f_4_g_Index)).load();

t_172 = (1i64);
t_173 = t_171.wrapping_sub(t_172);
(((t_170).deref_place()).field(4, |v| &v.f_4_g_Index, |v| &mut v.f_4_g_Index)).store((t_173).clone());

t_174 = (v_2_g_it).load();

t_175 = { let _g_receiver = t_174.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_22(_g_receiver.clone())) };

let _ = t_175.call_or((), crate::go_callable::nil_call);

return ();
}
11 => {
t_32 = (v_2_g_it).load();

t_33 = ((((t_32).deref_place()).field(7, |v| &v.f_7_g_leafState, |v| &mut v.f_7_g_leafState)).field(16, |v| &v.f_16_g_keyValid, |v| &mut v.f_16_g_keyValid)).load();

(v_7_g_tmp_7).store((t_33).clone());

pc = 13;
}
12 => {
(v_7_g_tmp_7).store((t_30).clone());

pc = 13;
}
13 => {
t_34 = (v_7_g_tmp_7).load();

v_8_g_tmp_8 = crate::go_memory::Place::new(<bool>::default());

t_35 = false;
(v_8_g_tmp_8).store((t_35).clone());

pc = if t_34 { 14 } else { 15 };
}
14 => {
t_36 = (v_6_g_nextIdx).load();

t_37 = (v_2_g_it).load();

t_38 = ((((t_37).deref_place()).field(7, |v| &v.f_7_g_leafState, |v| &mut v.f_7_g_leafState)).field(3, |v| &v.f_3_g_count, |v| &mut v.f_3_g_count)).load();

t_39 = (t_38 as i64);
t_40 = (t_36 < t_39);
(v_8_g_tmp_8).store((t_40).clone());

pc = 16;
}
15 => {
(v_8_g_tmp_8).store((t_34).clone());

pc = 16;
}
16 => {
t_41 = (v_8_g_tmp_8).load();

v_9_g_tmp_9 = crate::go_memory::Place::new(<bool>::default());

t_42 = false;
(v_9_g_tmp_9).store((t_42).clone());

pc = if t_41 { 17 } else { 18 };
}
17 => {
t_43 = (v_6_g_nextIdx).load();

t_44 = (t_43 as u16);
t_45 = (v_2_g_it).load();

t_46 = ((((t_45).deref_place()).field(7, |v| &v.f_7_g_leafState, |v| &mut v.f_7_g_leafState)).field(15, |v| &v.f_15_g_index, |v| &mut v.f_15_g_index)).load();

t_47 = (1u16);
t_48 = t_46.wrapping_add(t_47);
t_49 = (t_44 == t_48);
(v_9_g_tmp_9).store((t_49).clone());

pc = 19;
}
18 => {
(v_9_g_tmp_9).store((t_41).clone());

pc = 19;
}
19 => {
t_50 = (v_9_g_tmp_9).load();

pc = if t_50 { 20 } else { 21 };
}
20 => {
t_51 = (v_2_g_it).load();

t_52 = (((t_51).deref_place()).field(10, |v| &v.f_10_g_end, |v| &mut v.f_10_g_end)).load();

t_53 = !((t_52).is_nil());

pc = if t_53 { 23 } else { 24 };
}
21 => {
pc = 22;
}
22 => {
t_168 = (v_2_g_it).load();

t_169 = { let _g_receiver = t_168.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_22(_g_receiver.clone())) };

let _ = t_169.call_or((), crate::go_callable::nil_call);

return ();
}
23 => {
t_54 = (v_2_g_it).load();

t_55 = (((t_54).deref_place()).field(37, |v| &v.f_37_g_leafEndBound, |v| &mut v.f_37_g_leafEndBound)).load();

t_56 = (0i64);
t_57 = (t_55 >= t_56);
pc = if t_57 { 26 } else { 27 };
}
24 => {
pc = 25;
}
25 => {
t_100 = (v_2_g_it).load();

t_101 = (((t_100).deref_place()).field(7, |v| &v.f_7_g_leafState, |v| &mut v.f_7_g_leafState)).address();

t_102 = { let _g_receiver = t_101.clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (u16,)| Cut::cut_17(_g_receiver.clone(), _g_arg_0)) };

t_103 = (v_6_g_nextIdx).load();

t_104 = (t_103 as u16);
{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = t_102.call_or((t_104.clone(),), crate::go_callable::nil_call);
t_105 = _g_call_result_0;
t_106 = _g_call_result_1;
t_107 = _g_call_result_2;
}

v_14_g_keyView = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

v_15_g_flags = crate::go_memory::Place::new(<u8>::default());

v_16_g_err = crate::go_memory::Place::new(<crate::go_root_cut_abi::RootCutError>::default());

(v_14_g_keyView).store((t_105).clone());

(v_15_g_flags).store((t_106).clone());

(v_16_g_err).store((t_107).clone());

t_108 = (v_16_g_err).load();

t_109 = !t_108.is_nil();

pc = if t_109 { 44 } else { 45 };
}
26 => {
t_58 = (v_6_g_nextIdx).load();

t_59 = (v_2_g_it).load();

t_60 = (((t_59).deref_place()).field(37, |v| &v.f_37_g_leafEndBound, |v| &mut v.f_37_g_leafEndBound)).load();

t_61 = (t_58 >= t_60);
pc = if t_61 { 29 } else { 30 };
}
27 => {
t_64 = (v_2_g_it).load();

t_65 = (((t_64).deref_place()).field(38, |v| &v.f_38_g_leafSamePageSteps, |v| &mut v.f_38_g_leafSamePageSteps)).load();

t_66 = (1i64);
t_67 = t_65.wrapping_add(t_66);
(((t_64).deref_place()).field(38, |v| &v.f_38_g_leafSamePageSteps, |v| &mut v.f_38_g_leafSamePageSteps)).store((t_67).clone());

t_68 = (v_2_g_it).load();

t_69 = (((t_68).deref_place()).field(38, |v| &v.f_38_g_leafSamePageSteps, |v| &mut v.f_38_g_leafSamePageSteps)).load();

t_70 = (4i64);
t_71 = (t_69 == t_70);
v_10_g_tmp_10 = crate::go_memory::Place::new(<bool>::default());

t_72 = false;
(v_10_g_tmp_10).store((t_72).clone());

pc = if t_71 { 32 } else { 33 };
}
28 => {
pc = 25;
}
29 => {
t_62 = (v_2_g_it).load();

t_63 = false;
(((t_62).deref_place()).field(11, |v| &v.f_11_g_valid, |v| &mut v.f_11_g_valid)).store((t_63).clone());

return ();
}
30 => {
pc = 31;
}
31 => {
pc = 28;
}
32 => {
t_73 = (v_2_g_it).load();

t_74 = ((((t_73).deref_place()).field(7, |v| &v.f_7_g_leafState, |v| &mut v.f_7_g_leafState)).field(3, |v| &v.f_3_g_count, |v| &mut v.f_3_g_count)).load();

t_75 = (t_74 as i64);
t_76 = (v_6_g_nextIdx).load();

t_77 = t_75.wrapping_sub(t_76);
t_78 = (8i64);
t_79 = (t_77 >= t_78);
(v_10_g_tmp_10).store((t_79).clone());

pc = 34;
}
33 => {
(v_10_g_tmp_10).store((t_71).clone());

pc = 34;
}
34 => {
t_80 = (v_10_g_tmp_10).load();

pc = if t_80 { 35 } else { 36 };
}
35 => {
t_81 = (v_5_g_top).load();

t_82 = (((t_81).deref_place()).field(2, |v| &v.f_2_g_Node, |v| &mut v.f_2_g_Node)).address();

t_83 = { let _g_receiver = t_82.clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (crate::go_memory::Slice<u8>,)| Cut::cut_13(_g_receiver.clone(), _g_arg_0)) };

t_84 = (v_2_g_it).load();

t_85 = (((t_84).deref_place()).field(10, |v| &v.f_10_g_end, |v| &mut v.f_10_g_end)).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = t_83.call_or((t_85.clone(),), crate::go_callable::nil_call);
t_86 = _g_call_result_0;
t_87 = _g_call_result_1;
t_88 = _g_call_result_2;
}

v_11_g_endIdx = crate::go_memory::Place::new(<u16>::default());

v_12_g_err = crate::go_memory::Place::new(<crate::go_root_cut_abi::RootCutError>::default());

(v_11_g_endIdx).store((t_86).clone());

(v_12_g_err).store((t_88).clone());

t_89 = (v_12_g_err).load();

t_90 = t_89.is_nil();

pc = if t_90 { 38 } else { 39 };
}
36 => {
pc = 37;
}
37 => {
pc = 28;
}
38 => {
t_91 = (v_2_g_it).load();

t_92 = (v_11_g_endIdx).load();

t_93 = (t_92 as i64);
(((t_91).deref_place()).field(37, |v| &v.f_37_g_leafEndBound, |v| &mut v.f_37_g_leafEndBound)).store((t_93).clone());

t_94 = (v_6_g_nextIdx).load();

t_95 = (v_2_g_it).load();

t_96 = (((t_95).deref_place()).field(37, |v| &v.f_37_g_leafEndBound, |v| &mut v.f_37_g_leafEndBound)).load();

t_97 = (t_94 >= t_96);
pc = if t_97 { 41 } else { 42 };
}
39 => {
pc = 40;
}
40 => {
pc = 37;
}
41 => {
t_98 = (v_2_g_it).load();

t_99 = false;
(((t_98).deref_place()).field(11, |v| &v.f_11_g_valid, |v| &mut v.f_11_g_valid)).store((t_99).clone());

return ();
}
42 => {
pc = 43;
}
43 => {
pc = 40;
}
44 => {
t_110 = (v_2_g_it).load();

t_111 = (v_16_g_err).load();

(((t_110).deref_place()).field(12, |v| &v.f_12_g_err, |v| &mut v.f_12_g_err)).store((t_111).clone());

t_112 = (v_2_g_it).load();

t_113 = false;
(((t_112).deref_place()).field(11, |v| &v.f_11_g_valid, |v| &mut v.f_11_g_valid)).store((t_113).clone());

return ();
}
45 => {
pc = 46;
}
46 => {
t_114 = (v_2_g_it).load();

t_115 = (((t_114).deref_place()).field(10, |v| &v.f_10_g_end, |v| &mut v.f_10_g_end)).load();

t_116 = !((t_115).is_nil());

v_18_g_tmp_18 = crate::go_memory::Place::new(<bool>::default());

t_117 = false;
(v_18_g_tmp_18).store((t_117).clone());

pc = if t_116 { 47 } else { 48 };
}
47 => {
t_118 = (v_2_g_it).load();

t_119 = (((t_118).deref_place()).field(37, |v| &v.f_37_g_leafEndBound, |v| &mut v.f_37_g_leafEndBound)).load();

t_120 = (0i64);
t_121 = (t_119 < t_120);
(v_18_g_tmp_18).store((t_121).clone());

pc = 49;
}
48 => {
(v_18_g_tmp_18).store((t_116).clone());

pc = 49;
}
49 => {
t_122 = (v_18_g_tmp_18).load();

v_19_g_tmp_19 = crate::go_memory::Place::new(<bool>::default());

t_123 = false;
(v_19_g_tmp_19).store((t_123).clone());

pc = if t_122 { 50 } else { 51 };
}
50 => {
t_124 = (v_14_g_keyView).load();

t_125 = (v_2_g_it).load();

t_126 = (((t_125).deref_place()).field(10, |v| &v.f_10_g_end, |v| &mut v.f_10_g_end)).load();

t_127 = Cut::cut_20(t_124.clone(), t_126.clone());

t_128 = (0i64);
t_129 = (t_127 >= t_128);
(v_19_g_tmp_19).store((t_129).clone());

pc = 52;
}
51 => {
(v_19_g_tmp_19).store((t_122).clone());

pc = 52;
}
52 => {
t_130 = (v_19_g_tmp_19).load();

pc = if t_130 { 53 } else { 54 };
}
53 => {
t_131 = (v_2_g_it).load();

t_132 = false;
(((t_131).deref_place()).field(11, |v| &v.f_11_g_valid, |v| &mut v.f_11_g_valid)).store((t_132).clone());

return ();
}
54 => {
pc = 55;
}
55 => {
t_133 = (v_2_g_it).load();

t_134 = (((t_133).deref_place()).field(40, |v| &v.f_40_g_includeTombstones, |v| &mut v.f_40_g_includeTombstones)).load();

t_135 = !t_134;
v_21_g_tmp_21 = crate::go_memory::Place::new(<bool>::default());

t_136 = false;
(v_21_g_tmp_21).store((t_136).clone());

pc = if t_135 { 56 } else { 57 };
}
56 => {
t_137 = (v_15_g_flags).load();

t_138 = (2u8);
t_139 = (t_137 & t_138);
t_140 = (0u8);
t_141 = (t_139 != t_140);
(v_21_g_tmp_21).store((t_141).clone());

pc = 58;
}
57 => {
(v_21_g_tmp_21).store((t_135).clone());

pc = 58;
}
58 => {
t_142 = (v_21_g_tmp_21).load();

pc = if t_142 { 59 } else { 60 };
}
59 => {
t_143 = (v_5_g_top).load();

t_144 = (((t_143).deref_place()).field(4, |v| &v.f_4_g_Index, |v| &mut v.f_4_g_Index)).load();

t_145 = (1i64);
t_146 = t_144.wrapping_add(t_145);
(((t_143).deref_place()).field(4, |v| &v.f_4_g_Index, |v| &mut v.f_4_g_Index)).store((t_146).clone());

t_147 = (v_2_g_it).load();

t_148 = { let _g_receiver = t_147.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_22(_g_receiver.clone())) };

let _ = t_148.call_or((), crate::go_callable::nil_call);

return ();
}
60 => {
pc = 61;
}
61 => {
t_149 = (v_2_g_it).load();

t_150 = (v_14_g_keyView).load();

(((t_149).deref_place()).field(13, |v| &v.f_13_g_currKey, |v| &mut v.f_13_g_currKey)).store((t_150).clone());

t_151 = (v_2_g_it).load();

t_152 = (v_15_g_flags).load();

(((t_151).deref_place()).field(16, |v| &v.f_16_g_flags, |v| &mut v.f_16_g_flags)).store((t_152).clone());

t_153 = (v_2_g_it).load();

t_154 = { let __rg_composite: crate::go_memory_types::Record_209 = Default::default(); __rg_composite };

(((t_153).deref_place()).field(15, |v| &v.f_15_g_currPtr, |v| &mut v.f_15_g_currPtr)).store((t_154).clone());

t_155 = (v_2_g_it).load();

t_156 = (v_15_g_flags).load();

t_157 = (1u8);
t_158 = (t_156 & t_157);
t_159 = (0u8);
t_160 = (t_158 == t_159);
(((t_155).deref_place()).field(18, |v| &v.f_18_g_ptrOK, |v| &mut v.f_18_g_ptrOK)).store((t_160).clone());

t_161 = (v_2_g_it).load();

t_162 = <crate::go_memory::Slice<u8>>::default();
(((t_161).deref_place()).field(14, |v| &v.f_14_g_currVal, |v| &mut v.f_14_g_currVal)).store((t_162).clone());

t_163 = (v_2_g_it).load();

t_164 = (v_2_g_it).load();

t_165 = (((t_164).deref_place()).field(39, |v| &v.f_39_g_mode, |v| &mut v.f_39_g_mode)).load();

t_166 = (1u8);
t_167 = (t_165 == t_166);
(((t_163).deref_place()).field(17, |v| &v.f_17_g_valOK, |v| &mut v.f_17_g_valOK)).store((t_167).clone());

return ();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
