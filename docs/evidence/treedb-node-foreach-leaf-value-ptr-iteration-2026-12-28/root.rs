pub fn s_1_g_ForEachLeafValuePtr<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_10>, mut v_3_g_fn: crate::go_callable::Func<(crate::go_memory_types::Record_3,), crate::go_interface::InterfaceValue>) -> crate::go_interface::InterfaceValue {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_fn = crate::go_memory::Place::new(v_3_g_fn);
let mut v_4_g_: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_7_g_count: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_10_g_data: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_11_g_flagsCol: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_12_g_valDirStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_13_g_headerEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_14_g_keysStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_15_g_isColumnar: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_17_g_tmp_17: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_19_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_22_g_tmp_22: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_23_g_keyDirStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_24_g_vDirStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_25_g_flagsStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_26_g_hdrEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_29_g_tmp_29: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_31_g_kStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_33_g_tmp_33: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_34_g_packed: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_36_g_valPtrSize: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_37_g_lastIdx: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_38_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_39_g_flags: crate::go_memory::Place<u8> = crate::go_memory::Place::new(0);
let mut v_40_g_valOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_41_g_valStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_42_g_valEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_43_g_tmp_43: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_44_g_tmp_44: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_45_g_tmp_45: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_46_g_tmp_46: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_47_g_ptr: crate::go_memory::Place<crate::go_memory_types::Record_3> = crate::go_memory::Place::new(<crate::go_memory_types::Record_3>::default());
let mut v_50_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_51_g_i: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_52_g_ptr: crate::go_memory::Place<crate::go_memory_types::Record_3> = crate::go_memory::Place::new(<crate::go_memory_types::Record_3>::default());
let mut v_53_g_flags: crate::go_memory::Place<u8> = crate::go_memory::Place::new(0);
let mut v_54_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_56_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_2: crate::go_callable::Func<(), u16> = crate::go_callable::Func::default();
let mut t_3: u16 = <u16>::default();
let mut t_4: u16 = <u16>::default();
let mut t_5: bool = false;
let mut t_6: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_7: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_8: crate::go_callable::Func<(), u16> = crate::go_callable::Func::default();
let mut t_9: u16 = 0;
let mut t_10: u16 = 0;
let mut t_11: u16 = 0;
let mut t_12: bool = false;
let mut t_13: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_14: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_15: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_16: bool = false;
let mut t_17: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_18: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_19: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_20: i64 = 0;
let mut t_21: i64 = 0;
let mut t_22: i64 = 0;
let mut t_23: bool = false;
let mut t_24: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_25: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_26: bool = false;
let mut t_27: bool = false;
let mut t_28: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_29: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_30: bool = false;
let mut t_31: bool = false;
let mut t_32: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_33: crate::go_callable::Func<(), crate::go_interface::InterfaceValue> = crate::go_callable::Func::default();
let mut t_34: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_35: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_36: bool = false;
let mut t_37: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_38: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_39: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_40: i64 = 0;
let mut t_41: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_42: i64 = 0;
let mut t_43: u16 = 0;
let mut t_44: i64 = 0;
let mut t_45: i64 = 0;
let mut t_46: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_47: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_48: i64 = 0;
let mut t_49: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_50: i64 = 0;
let mut t_51: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_52: i64 = 0;
let mut t_53: bool = false;
let mut t_54: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_55: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_56: bool = false;
let mut t_57: bool = false;
let mut t_58: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_59: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_60: bool = false;
let mut t_61: bool = false;
let mut t_62: bool = false;
let mut t_63: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_64: crate::go_callable::Func<(u16,), (i64, i64, i64, i64, i64)> = crate::go_callable::Func::default();
let mut t_65: u16 = 0;
let mut t_66: i64 = 0;
let mut t_67: i64 = 0;
let mut t_68: i64 = 0;
let mut t_69: i64 = 0;
let mut t_70: i64 = 0;
let mut t_71: i64 = 0;
let mut t_72: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_73: i64 = 0;
let mut t_74: bool = false;
let mut t_75: bool = false;
let mut t_76: i64 = 0;
let mut t_77: i64 = 0;
let mut t_78: i64 = 0;
let mut t_79: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_80: i64 = 0;
let mut t_81: bool = false;
let mut t_82: bool = false;
let mut t_83: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_84: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_85: i64 = 0;
let mut t_86: u16 = 0;
let mut t_87: i64 = 0;
let mut t_88: i64 = 0;
let mut t_89: i64 = 0;
let mut t_90: bool = false;
let mut t_91: bool = false;
let mut t_92: i64 = 0;
let mut t_93: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_94: i64 = 0;
let mut t_95: bool = false;
let mut t_96: bool = false;
let mut t_97: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_98: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_99: i64 = 0;
let mut t_100: i64 = 0;
let mut t_101: u16 = 0;
let mut t_102: i64 = 0;
let mut t_103: i64 = 0;
let mut t_104: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_105: i64 = 0;
let mut t_106: i64 = 0;
let mut t_107: i64 = 0;
let mut t_108: bool = false;
let mut t_109: bool = false;
let mut t_110: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_111: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_112: bool = false;
let mut t_113: i64 = 0;
let mut t_114: bool = false;
let mut t_115: i64 = 0;
let mut t_116: u16 = 0;
let mut t_117: i64 = 0;
let mut t_118: i64 = 0;
let mut t_119: i64 = 0;
let mut t_120: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_121: crate::go_memory::SliceRange<u8> = <crate::go_memory::SliceRange<u8>>::default();
let mut t_122: bool = false;
let mut t_123: i64 = 0;
let mut t_124: u8 = 0;
let mut t_125: u8 = 0;
let mut t_126: u8 = 0;
let mut t_127: u8 = 0;
let mut t_128: u8 = 0;
let mut t_129: bool = false;
let mut t_130: i64 = 0;
let mut t_131: i64 = 0;
let mut t_132: i64 = 0;
let mut t_133: i64 = 0;
let mut t_134: i64 = 0;
let mut t_135: i64 = 0;
let mut t_136: i64 = 0;
let mut t_137: i64 = 0;
let mut t_138: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_139: i64 = 0;
let mut t_140: bool = false;
let mut t_141: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_142: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_143: i64 = 0;
let mut t_144: u16 = 0;
let mut t_145: i64 = 0;
let mut t_146: i64 = 0;
let mut t_147: i64 = 0;
let mut t_148: i64 = 0;
let mut t_149: bool = false;
let mut t_150: i64 = 0;
let mut t_151: i64 = 0;
let mut t_152: i64 = 0;
let mut t_153: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_154: i64 = 0;
let mut t_155: bool = false;
let mut t_156: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_157: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_158: i64 = 0;
let mut t_159: i64 = 0;
let mut t_160: i64 = 0;
let mut t_161: u16 = 0;
let mut t_162: i64 = 0;
let mut t_163: i64 = 0;
let mut t_164: i64 = 0;
let mut t_165: bool = false;
let mut t_166: bool = false;
let mut t_167: i64 = 0;
let mut t_168: i64 = 0;
let mut t_169: bool = false;
let mut t_170: bool = false;
let mut t_171: bool = false;
let mut t_172: i64 = 0;
let mut t_173: i64 = 0;
let mut t_174: bool = false;
let mut t_175: bool = false;
let mut t_176: bool = false;
let mut t_177: i64 = 0;
let mut t_178: i64 = 0;
let mut t_179: i64 = 0;
let mut t_180: i64 = 0;
let mut t_181: bool = false;
let mut t_182: bool = false;
let mut t_183: bool = false;
let mut t_184: i64 = 0;
let mut t_185: i64 = 0;
let mut t_186: i64 = 0;
let mut t_187: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_188: i64 = 0;
let mut t_189: bool = false;
let mut t_190: bool = false;
let mut t_191: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_192: crate::go_memory_types::Record_3 = <crate::go_memory_types::Record_3>::default();
let mut t_193: bool = false;
let mut t_194: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_195: i64 = 0;
let mut t_196: i64 = 0;
let mut t_197: i64 = 0;
let mut t_198: i64 = 0;
let mut t_199: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_200: crate::go_memory_types::Record_3 = <crate::go_memory_types::Record_3>::default();
let mut t_201: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_202: i64 = 0;
let mut t_203: i64 = 0;
let mut t_204: i64 = 0;
let mut t_205: i64 = 0;
let mut t_206: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_207: crate::go_memory_types::Record_3 = <crate::go_memory_types::Record_3>::default();
let mut t_208: crate::go_callable::Func<(crate::go_memory_types::Record_3,), crate::go_interface::InterfaceValue> = crate::go_callable::Func::default();
let mut t_209: crate::go_memory_types::Record_3 = <crate::go_memory_types::Record_3>::default();
let mut t_210: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_211: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_212: bool = false;
let mut t_213: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_214: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_215: u16 = 0;
let mut t_216: u16 = 0;
let mut t_217: u16 = 0;
let mut t_218: bool = false;
let mut t_219: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_220: crate::go_callable::Func<(u16,), (crate::go_memory::Slice<u8>, crate::go_memory_types::Record_3, u8, crate::go_interface::InterfaceValue)> = crate::go_callable::Func::default();
let mut t_221: u16 = 0;
let mut t_222: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_223: crate::go_memory_types::Record_3 = <crate::go_memory_types::Record_3>::default();
let mut t_224: u8 = 0;
let mut t_225: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_226: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_227: bool = false;
let mut t_228: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_229: u8 = 0;
let mut t_230: u8 = 0;
let mut t_231: u8 = 0;
let mut t_232: u8 = 0;
let mut t_233: bool = false;
let mut t_234: crate::go_callable::Func<(crate::go_memory_types::Record_3,), crate::go_interface::InterfaceValue> = crate::go_callable::Func::default();
let mut t_235: crate::go_memory_types::Record_3 = <crate::go_memory_types::Record_3>::default();
let mut t_236: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_237: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_238: bool = false;
let mut t_239: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_240: u16 = 0;
let mut t_241: u16 = 0;
let mut t_242: u16 = 0;
let mut t_243: u16 = 0;
let mut t_244: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_n).load();

t_2 = { let _g_receiver = t_1.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_5(_g_receiver.clone())) };

t_3 = t_2.call_or((), crate::go_callable::nil_call);

t_4 = (4u16);
t_5 = (t_3 != t_4);
pc = if t_5 { 2 } else { 3 };
}
2 => {
t_6 = Cut::read_error_6();

return t_6.clone();
}
3 => {
pc = 4;
}
4 => {
t_7 = (v_2_g_n).load();

t_8 = { let _g_receiver = t_7.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_8(_g_receiver.clone())) };

t_9 = t_8.call_or((), crate::go_callable::nil_call);

v_7_g_count = crate::go_memory::Place::new(<u16>::default());

(v_7_g_count).store((t_9).clone());

t_10 = (v_7_g_count).load();

t_11 = (0u16);
t_12 = (t_10 == t_11);
pc = if t_12 { 5 } else { 6 };
}
5 => {
t_13 = crate::go_interface::InterfaceValue::nil();
return t_13.clone();
}
6 => {
pc = 7;
}
7 => {
t_14 = (v_2_g_n).load();

t_15 = { let _g_receiver = t_14.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_9(_g_receiver.clone())) };

t_16 = t_15.call_or((), crate::go_callable::nil_call);

pc = if t_16 { 8 } else { 9 };
}
8 => {
t_17 = (v_2_g_n).load();

t_18 = (((t_17).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

v_10_g_data = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_10_g_data).store((t_18).clone());

v_11_g_flagsCol = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_19 = <crate::go_memory::Slice<u8>>::default();
(v_11_g_flagsCol).store((t_19).clone());

v_12_g_valDirStart = crate::go_memory::Place::new(<i64>::default());

t_20 = 0;
(v_12_g_valDirStart).store((t_20).clone());

v_13_g_headerEnd = crate::go_memory::Place::new(<i64>::default());

t_21 = 0;
(v_13_g_headerEnd).store((t_21).clone());

v_14_g_keysStart = crate::go_memory::Place::new(<i64>::default());

t_22 = 0;
(v_14_g_keysStart).store((t_22).clone());

v_15_g_isColumnar = crate::go_memory::Place::new(<bool>::default());

t_23 = false;
(v_15_g_isColumnar).store((t_23).clone());

t_24 = (v_2_g_n).load();

t_25 = { let _g_receiver = t_24.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_16(_g_receiver.clone())) };

t_26 = t_25.call_or((), crate::go_callable::nil_call);

v_17_g_tmp_17 = crate::go_memory::Place::new(<bool>::default());

t_27 = false;
(v_17_g_tmp_17).store((t_27).clone());

pc = if t_26 { 11 } else { 12 };
}
9 => {
pc = 10;
}
10 => {
t_215 = (0u16);
v_51_g_i = crate::go_memory::Place::new(<u16>::default());

(v_51_g_i).store((t_215).clone());

pc = 80;
}
11 => {
t_28 = (v_2_g_n).load();

t_29 = { let _g_receiver = t_28.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_18(_g_receiver.clone())) };

t_30 = t_29.call_or((), crate::go_callable::nil_call);

(v_17_g_tmp_17).store((t_30).clone());

pc = 13;
}
12 => {
(v_17_g_tmp_17).store((t_26).clone());

pc = 13;
}
13 => {
t_31 = (v_17_g_tmp_17).load();

pc = if t_31 { 14 } else { 15 };
}
14 => {
t_32 = (v_2_g_n).load();

t_33 = { let _g_receiver = t_32.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_20(_g_receiver.clone())) };

t_34 = t_33.call_or((), crate::go_callable::nil_call);

v_19_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

(v_19_g_err).store((t_34).clone());

t_35 = (v_19_g_err).load();

t_36 = !t_35.is_nil();

pc = if t_36 { 17 } else { 18 };
}
15 => {
t_54 = (v_2_g_n).load();

t_55 = { let _g_receiver = t_54.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_21(_g_receiver.clone())) };

t_56 = t_55.call_or((), crate::go_callable::nil_call);

v_22_g_tmp_22 = crate::go_memory::Place::new(<bool>::default());

t_57 = false;
(v_22_g_tmp_22).store((t_57).clone());

pc = if t_56 { 20 } else { 21 };
}
16 => {
t_109 = (v_15_g_isColumnar).load();

pc = if t_109 { 38 } else { 39 };
}
17 => {
t_37 = (v_19_g_err).load();

return t_37.clone();
}
18 => {
pc = 19;
}
19 => {
t_38 = (v_10_g_data).load();

t_39 = (v_2_g_n).load();

t_40 = (((t_39).deref_place()).field(14, |v| &v.f_14_g_leafColPrefixFlagsStart, |v| &mut v.f_14_g_leafColPrefixFlagsStart)).load();

t_41 = (v_2_g_n).load();

t_42 = (((t_41).deref_place()).field(14, |v| &v.f_14_g_leafColPrefixFlagsStart, |v| &mut v.f_14_g_leafColPrefixFlagsStart)).load();

t_43 = (v_7_g_count).load();

t_44 = (t_43 as i64);
t_45 = t_42.wrapping_add(t_44);
t_46 = (t_38).view(Some(i64::try_from(t_40.clone()).unwrap_or(-1)), Some(i64::try_from(t_45.clone()).unwrap_or(-1)), None);

(v_11_g_flagsCol).store((t_46).clone());

t_47 = (v_2_g_n).load();

t_48 = (((t_47).deref_place()).field(13, |v| &v.f_13_g_leafColPrefixValDirStart, |v| &mut v.f_13_g_leafColPrefixValDirStart)).load();

(v_12_g_valDirStart).store((t_48).clone());

t_49 = (v_2_g_n).load();

t_50 = (((t_49).deref_place()).field(17, |v| &v.f_17_g_leafColPrefixHeaderEnd, |v| &mut v.f_17_g_leafColPrefixHeaderEnd)).load();

(v_13_g_headerEnd).store((t_50).clone());

t_51 = (v_2_g_n).load();

t_52 = (((t_51).deref_place()).field(18, |v| &v.f_18_g_leafColPrefixKeysBlobBase, |v| &mut v.f_18_g_leafColPrefixKeysBlobBase)).load();

(v_14_g_keysStart).store((t_52).clone());

t_53 = true;
(v_15_g_isColumnar).store((t_53).clone());

pc = 16;
}
20 => {
t_58 = (v_2_g_n).load();

t_59 = { let _g_receiver = t_58.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_16(_g_receiver.clone())) };

t_60 = t_59.call_or((), crate::go_callable::nil_call);

t_61 = !t_60;
(v_22_g_tmp_22).store((t_61).clone());

pc = 22;
}
21 => {
(v_22_g_tmp_22).store((t_56).clone());

pc = 22;
}
22 => {
t_62 = (v_22_g_tmp_22).load();

pc = if t_62 { 23 } else { 24 };
}
23 => {
t_63 = (v_2_g_n).load();

t_64 = { let _g_receiver = t_63.clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (u16,)| Cut::cut_27(_g_receiver.clone(), _g_arg_0)) };

t_65 = (v_7_g_count).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2, _g_call_result_3, _g_call_result_4) = t_64.call_or((t_65.clone(),), crate::go_callable::nil_call);
t_66 = _g_call_result_0;
t_67 = _g_call_result_1;
t_68 = _g_call_result_2;
t_69 = _g_call_result_3;
t_70 = _g_call_result_4;
}

v_23_g_keyDirStart = crate::go_memory::Place::new(<i64>::default());

v_24_g_vDirStart = crate::go_memory::Place::new(<i64>::default());

v_25_g_flagsStart = crate::go_memory::Place::new(<i64>::default());

v_26_g_hdrEnd = crate::go_memory::Place::new(<i64>::default());

(v_23_g_keyDirStart).store((t_66).clone());

(v_24_g_vDirStart).store((t_67).clone());

(v_25_g_flagsStart).store((t_68).clone());

(v_26_g_hdrEnd).store((t_70).clone());

t_71 = (v_26_g_hdrEnd).load();

t_72 = (v_10_g_data).load();

t_73 = (t_72).len();

t_74 = (t_71 > t_73);
v_29_g_tmp_29 = crate::go_memory::Place::new(<bool>::default());

t_75 = false;
(v_29_g_tmp_29).store((t_75).clone());

pc = if t_74 { 27 } else { 26 };
}
24 => {
pc = 25;
}
25 => {
pc = 16;
}
26 => {
t_76 = (v_23_g_keyDirStart).load();

t_77 = (2i64);
t_78 = t_76.wrapping_add(t_77);
t_79 = (v_10_g_data).load();

t_80 = (t_79).len();

t_81 = (t_78 > t_80);
(v_29_g_tmp_29).store((t_81).clone());

pc = 28;
}
27 => {
(v_29_g_tmp_29).store((t_74).clone());

pc = 28;
}
28 => {
t_82 = (v_29_g_tmp_29).load();

pc = if t_82 { 29 } else { 30 };
}
29 => {
t_83 = Cut::read_error_30();

return t_83.clone();
}
30 => {
pc = 31;
}
31 => {
t_84 = (v_10_g_data).load();

t_85 = (v_23_g_keyDirStart).load();

t_86 = Cut::cut_32(t_84.clone(), t_85.clone());

t_87 = (t_86 as i64);
v_31_g_kStart = crate::go_memory::Place::new(<i64>::default());

(v_31_g_kStart).store((t_87).clone());

t_88 = (v_31_g_kStart).load();

t_89 = (v_26_g_hdrEnd).load();

t_90 = (t_88 < t_89);
v_33_g_tmp_33 = crate::go_memory::Place::new(<bool>::default());

t_91 = false;
(v_33_g_tmp_33).store((t_91).clone());

pc = if t_90 { 33 } else { 32 };
}
32 => {
t_92 = (v_31_g_kStart).load();

t_93 = (v_10_g_data).load();

t_94 = (t_93).len();

t_95 = (t_92 > t_94);
(v_33_g_tmp_33).store((t_95).clone());

pc = 34;
}
33 => {
(v_33_g_tmp_33).store((t_90).clone());

pc = 34;
}
34 => {
t_96 = (v_33_g_tmp_33).load();

pc = if t_96 { 35 } else { 36 };
}
35 => {
t_97 = Cut::read_error_30();

return t_97.clone();
}
36 => {
pc = 37;
}
37 => {
t_98 = (v_10_g_data).load();

t_99 = (v_25_g_flagsStart).load();

t_100 = (v_25_g_flagsStart).load();

t_101 = (v_7_g_count).load();

t_102 = (t_101 as i64);
t_103 = t_100.wrapping_add(t_102);
t_104 = (t_98).view(Some(i64::try_from(t_99.clone()).unwrap_or(-1)), Some(i64::try_from(t_103.clone()).unwrap_or(-1)), None);

(v_11_g_flagsCol).store((t_104).clone());

t_105 = (v_24_g_vDirStart).load();

(v_12_g_valDirStart).store((t_105).clone());

t_106 = (v_26_g_hdrEnd).load();

(v_13_g_headerEnd).store((t_106).clone());

t_107 = (v_31_g_kStart).load();

(v_14_g_keysStart).store((t_107).clone());

t_108 = true;
(v_15_g_isColumnar).store((t_108).clone());

pc = 25;
}
38 => {
t_110 = (v_2_g_n).load();

t_111 = { let _g_receiver = t_110.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_35(_g_receiver.clone())) };

t_112 = t_111.call_or((), crate::go_callable::nil_call);

v_34_g_packed = crate::go_memory::Place::new(<bool>::default());

(v_34_g_packed).store((t_112).clone());

t_113 = (16i64);
v_36_g_valPtrSize = crate::go_memory::Place::new(<i64>::default());

(v_36_g_valPtrSize).store((t_113).clone());

t_114 = (v_34_g_packed).load();

pc = if t_114 { 41 } else { 42 };
}
39 => {
pc = 40;
}
40 => {
pc = 10;
}
41 => {
t_115 = (12i64);
(v_36_g_valPtrSize).store((t_115).clone());

pc = 43;
}
42 => {
pc = 43;
}
43 => {
t_116 = (v_7_g_count).load();

t_117 = (t_116 as i64);
t_118 = (1i64);
t_119 = t_117.wrapping_sub(t_118);
v_37_g_lastIdx = crate::go_memory::Place::new(<i64>::default());

(v_37_g_lastIdx).store((t_119).clone());

t_120 = (v_11_g_flagsCol).load();

t_121 = (t_120).range();

pc = 44;
}
44 => {
match (t_121).next() { Some((key, value)) => { t_122 = true; t_123 = key; t_124 = value; }, None => { t_122 = false; } }

pc = if t_122 { 45 } else { 46 };
}
45 => {
v_38_g_i = crate::go_memory::Place::new(<i64>::default());

v_39_g_flags = crate::go_memory::Place::new(<u8>::default());

(v_38_g_i).store((t_123).clone());

(v_39_g_flags).store((t_124).clone());

t_125 = (v_39_g_flags).load();

t_126 = (3u8);
t_127 = (t_125 & t_126);
t_128 = (1u8);
t_129 = (t_127 != t_128);
pc = if t_129 { 47 } else { 48 };
}
46 => {
t_214 = crate::go_interface::InterfaceValue::nil();
return t_214.clone();
}
47 => {
pc = 44;
}
48 => {
pc = 49;
}
49 => {
t_130 = (v_12_g_valDirStart).load();

t_131 = (v_38_g_i).load();

t_132 = (2i64);
t_133 = t_131.wrapping_mul(t_132);
t_134 = t_130.wrapping_add(t_133);
v_40_g_valOff = crate::go_memory::Place::new(<i64>::default());

(v_40_g_valOff).store((t_134).clone());

t_135 = (v_40_g_valOff).load();

t_136 = (2i64);
t_137 = t_135.wrapping_add(t_136);
t_138 = (v_10_g_data).load();

t_139 = (t_138).len();

t_140 = (t_137 > t_139);
pc = if t_140 { 50 } else { 51 };
}
50 => {
t_141 = Cut::read_error_30();

return t_141.clone();
}
51 => {
pc = 52;
}
52 => {
t_142 = (v_10_g_data).load();

t_143 = (v_40_g_valOff).load();

t_144 = Cut::cut_32(t_142.clone(), t_143.clone());

t_145 = (t_144 as i64);
v_41_g_valStart = crate::go_memory::Place::new(<i64>::default());

(v_41_g_valStart).store((t_145).clone());

t_146 = (v_14_g_keysStart).load();

v_42_g_valEnd = crate::go_memory::Place::new(<i64>::default());

(v_42_g_valEnd).store((t_146).clone());

t_147 = (v_38_g_i).load();

t_148 = (v_37_g_lastIdx).load();

t_149 = (t_147 < t_148);
pc = if t_149 { 53 } else { 54 };
}
53 => {
t_150 = (v_40_g_valOff).load();

t_151 = (4i64);
t_152 = t_150.wrapping_add(t_151);
t_153 = (v_10_g_data).load();

t_154 = (t_153).len();

t_155 = (t_152 > t_154);
pc = if t_155 { 56 } else { 57 };
}
54 => {
pc = 55;
}
55 => {
t_163 = (v_41_g_valStart).load();

t_164 = (v_13_g_headerEnd).load();

t_165 = (t_163 < t_164);
v_43_g_tmp_43 = crate::go_memory::Place::new(<bool>::default());

t_166 = false;
(v_43_g_tmp_43).store((t_166).clone());

pc = if t_165 { 60 } else { 59 };
}
56 => {
t_156 = Cut::read_error_30();

return t_156.clone();
}
57 => {
pc = 58;
}
58 => {
t_157 = (v_10_g_data).load();

t_158 = (v_40_g_valOff).load();

t_159 = (2i64);
t_160 = t_158.wrapping_add(t_159);
t_161 = Cut::cut_32(t_157.clone(), t_160.clone());

t_162 = (t_161 as i64);
(v_42_g_valEnd).store((t_162).clone());

pc = 55;
}
59 => {
t_167 = (v_42_g_valEnd).load();

t_168 = (v_41_g_valStart).load();

t_169 = (t_167 < t_168);
(v_43_g_tmp_43).store((t_169).clone());

pc = 61;
}
60 => {
(v_43_g_tmp_43).store((t_165).clone());

pc = 61;
}
61 => {
t_170 = (v_43_g_tmp_43).load();

v_44_g_tmp_44 = crate::go_memory::Place::new(<bool>::default());

t_171 = false;
(v_44_g_tmp_44).store((t_171).clone());

pc = if t_170 { 63 } else { 62 };
}
62 => {
t_172 = (v_42_g_valEnd).load();

t_173 = (v_14_g_keysStart).load();

t_174 = (t_172 > t_173);
(v_44_g_tmp_44).store((t_174).clone());

pc = 64;
}
63 => {
(v_44_g_tmp_44).store((t_170).clone());

pc = 64;
}
64 => {
t_175 = (v_44_g_tmp_44).load();

v_45_g_tmp_45 = crate::go_memory::Place::new(<bool>::default());

t_176 = false;
(v_45_g_tmp_45).store((t_176).clone());

pc = if t_175 { 66 } else { 65 };
}
65 => {
t_177 = (v_42_g_valEnd).load();

t_178 = (v_41_g_valStart).load();

t_179 = t_177.wrapping_sub(t_178);
t_180 = (v_36_g_valPtrSize).load();

t_181 = (t_179 != t_180);
(v_45_g_tmp_45).store((t_181).clone());

pc = 67;
}
66 => {
(v_45_g_tmp_45).store((t_175).clone());

pc = 67;
}
67 => {
t_182 = (v_45_g_tmp_45).load();

v_46_g_tmp_46 = crate::go_memory::Place::new(<bool>::default());

t_183 = false;
(v_46_g_tmp_46).store((t_183).clone());

pc = if t_182 { 69 } else { 68 };
}
68 => {
t_184 = (v_41_g_valStart).load();

t_185 = (v_36_g_valPtrSize).load();

t_186 = t_184.wrapping_add(t_185);
t_187 = (v_10_g_data).load();

t_188 = (t_187).len();

t_189 = (t_186 > t_188);
(v_46_g_tmp_46).store((t_189).clone());

pc = 70;
}
69 => {
(v_46_g_tmp_46).store((t_182).clone());

pc = 70;
}
70 => {
t_190 = (v_46_g_tmp_46).load();

pc = if t_190 { 71 } else { 72 };
}
71 => {
t_191 = Cut::read_error_30();

return t_191.clone();
}
72 => {
pc = 73;
}
73 => {
v_47_g_ptr = crate::go_memory::Place::new(<crate::go_memory_types::Record_3>::default());

t_192 = <crate::go_memory_types::Record_3>::default();
(v_47_g_ptr).store((t_192).clone());

t_193 = (v_34_g_packed).load();

pc = if t_193 { 74 } else { 75 };
}
74 => {
t_194 = (v_10_g_data).load();

t_195 = (v_41_g_valStart).load();

t_196 = (v_41_g_valStart).load();

t_197 = (v_36_g_valPtrSize).load();

t_198 = t_196.wrapping_add(t_197);
t_199 = (t_194).view(Some(i64::try_from(t_195.clone()).unwrap_or(-1)), Some(i64::try_from(t_198.clone()).unwrap_or(-1)), None);

t_200 = Cut::cut_48(t_199.clone());

(v_47_g_ptr).store((t_200).clone());

pc = 76;
}
75 => {
t_201 = (v_10_g_data).load();

t_202 = (v_41_g_valStart).load();

t_203 = (v_41_g_valStart).load();

t_204 = (v_36_g_valPtrSize).load();

t_205 = t_203.wrapping_add(t_204);
t_206 = (t_201).view(Some(i64::try_from(t_202.clone()).unwrap_or(-1)), Some(i64::try_from(t_205.clone()).unwrap_or(-1)), None);

t_207 = Cut::cut_49(t_206.clone());

(v_47_g_ptr).store((t_207).clone());

pc = 76;
}
76 => {
t_208 = (v_3_g_fn).load();

t_209 = (v_47_g_ptr).load();

t_210 = t_208.call_or((t_209.clone(),), crate::go_callable::nil_call);

v_50_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

(v_50_g_err).store((t_210).clone());

t_211 = (v_50_g_err).load();

t_212 = !t_211.is_nil();

pc = if t_212 { 77 } else { 78 };
}
77 => {
t_213 = (v_50_g_err).load();

return t_213.clone();
}
78 => {
pc = 79;
}
79 => {
pc = 44;
}
80 => {
t_216 = (v_51_g_i).load();

t_217 = (v_7_g_count).load();

t_218 = (t_216 < t_217);
pc = if t_218 { 81 } else { 83 };
}
81 => {
t_219 = (v_2_g_n).load();

t_220 = { let _g_receiver = t_219.clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (u16,)| Cut::cut_55(_g_receiver.clone(), _g_arg_0)) };

t_221 = (v_51_g_i).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2, _g_call_result_3) = t_220.call_or((t_221.clone(),), crate::go_callable::nil_call);
t_222 = _g_call_result_0;
t_223 = _g_call_result_1;
t_224 = _g_call_result_2;
t_225 = _g_call_result_3;
}

v_52_g_ptr = crate::go_memory::Place::new(<crate::go_memory_types::Record_3>::default());

v_53_g_flags = crate::go_memory::Place::new(<u8>::default());

v_54_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

(v_52_g_ptr).store((t_223).clone());

(v_53_g_flags).store((t_224).clone());

(v_54_g_err).store((t_225).clone());

t_226 = (v_54_g_err).load();

t_227 = !t_226.is_nil();

pc = if t_227 { 84 } else { 85 };
}
82 => {
t_240 = (v_51_g_i).load();

v_51_g_i = crate::go_memory::Place::new(<u16>::default());

(v_51_g_i).store((t_240).clone());

t_241 = (v_51_g_i).load();

t_242 = (1u16);
t_243 = t_241.wrapping_add(t_242);
(v_51_g_i).store((t_243).clone());

pc = 80;
}
83 => {
t_244 = crate::go_interface::InterfaceValue::nil();
return t_244.clone();
}
84 => {
t_228 = (v_54_g_err).load();

return t_228.clone();
}
85 => {
pc = 86;
}
86 => {
t_229 = (v_53_g_flags).load();

t_230 = (3u8);
t_231 = (t_229 & t_230);
t_232 = (1u8);
t_233 = (t_231 != t_232);
pc = if t_233 { 87 } else { 88 };
}
87 => {
pc = 82;
}
88 => {
pc = 89;
}
89 => {
t_234 = (v_3_g_fn).load();

t_235 = (v_52_g_ptr).load();

t_236 = t_234.call_or((t_235.clone(),), crate::go_callable::nil_call);

v_56_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

(v_56_g_err).store((t_236).clone());

t_237 = (v_56_g_err).load();

t_238 = !t_237.is_nil();

pc = if t_238 { 90 } else { 91 };
}
90 => {
t_239 = (v_56_g_err).load();

return t_239.clone();
}
91 => {
pc = 92;
}
92 => {
pc = 82;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
