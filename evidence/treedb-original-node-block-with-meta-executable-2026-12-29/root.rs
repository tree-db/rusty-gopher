pub fn s_1_g_searchLeafColumnarPrefixV2BlockWithMeta<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_10>, mut v_3_g_data: crate::go_memory::Slice<u8>, mut v_4_g_count: u16, mut v_5_g_keysBlobBase: i64, mut v_6_g_prefixStart: i64, mut v_7_g_blockStart: u16, mut v_8_g_blockEnd: u16, mut v_9_g_target: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_interface::InterfaceValue) {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_data = crate::go_memory::Place::new(v_3_g_data);
let mut v_4_g_count = crate::go_memory::Place::new(v_4_g_count);
let mut v_5_g_keysBlobBase = crate::go_memory::Place::new(v_5_g_keysBlobBase);
let mut v_6_g_prefixStart = crate::go_memory::Place::new(v_6_g_prefixStart);
let mut v_7_g_blockStart = crate::go_memory::Place::new(v_7_g_blockStart);
let mut v_8_g_blockEnd = crate::go_memory::Place::new(v_8_g_blockEnd);
let mut v_9_g_target = crate::go_memory::Place::new(v_9_g_target);
let mut v_10_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_11_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_12_g_: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_13_g_restartKeyDirOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_14_g_keyDirNeeded: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_15_g_tmp_15: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_18_g_prefixDirNeeded: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_19_g_tmp_19: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_20_g_restartStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_22_g_restartEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_23_g_tmp_23: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_24_g_tmp_24: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_25_g_restartPrefixOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_26_g_restartLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_27_g_restartKey: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_28_g_cmp: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_30_g_commonLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_31_g_tmp_31: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_32_g_tmp_32: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_34_g_targetU: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_36_g_prevU: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_37_g_fastOK: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_38_g_curStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_39_g_nextKeyDirOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_40_g_prefixOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_41_g_dataLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_42_g_idx: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_43_g_curEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_44_g_tmp_44: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_45_g_tmp_45: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_46_g_prefixLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_47_g_relPrefix: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_48_g_suffixLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_49_g_tmp_49: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_50_g_tmp_50: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: u16 = 0;
let mut t_2: u16 = 0;
let mut t_3: bool = false;
let mut t_4: u16 = 0;
let mut t_5: bool = false;
let mut t_6: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_7: i64 = 0;
let mut t_8: u16 = 0;
let mut t_9: i64 = 0;
let mut t_10: i64 = 0;
let mut t_11: i64 = 0;
let mut t_12: i64 = 0;
let mut t_13: i64 = 0;
let mut t_14: u16 = 0;
let mut t_15: i64 = 0;
let mut t_16: i64 = 0;
let mut t_17: i64 = 0;
let mut t_18: i64 = 0;
let mut t_19: u16 = 0;
let mut t_20: u16 = 0;
let mut t_21: bool = false;
let mut t_22: i64 = 0;
let mut t_23: i64 = 0;
let mut t_24: i64 = 0;
let mut t_25: i64 = 0;
let mut t_26: i64 = 0;
let mut t_27: bool = false;
let mut t_28: bool = false;
let mut t_29: i64 = 0;
let mut t_30: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_31: i64 = 0;
let mut t_32: bool = false;
let mut t_33: bool = false;
let mut t_34: u16 = 0;
let mut t_35: bool = false;
let mut t_36: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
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
let mut t_54: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_55: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_56: i64 = 0;
let mut t_57: u16 = 0;
let mut t_58: i64 = 0;
let mut t_59: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_60: i64 = 0;
let mut t_61: u16 = 0;
let mut t_62: u16 = 0;
let mut t_63: u16 = 0;
let mut t_64: u16 = 0;
let mut t_65: bool = false;
let mut t_66: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_67: i64 = 0;
let mut t_68: i64 = 0;
let mut t_69: i64 = 0;
let mut t_70: u16 = 0;
let mut t_71: i64 = 0;
let mut t_72: i64 = 0;
let mut t_73: i64 = 0;
let mut t_74: bool = false;
let mut t_75: bool = false;
let mut t_76: i64 = 0;
let mut t_77: i64 = 0;
let mut t_78: bool = false;
let mut t_79: bool = false;
let mut t_80: bool = false;
let mut t_81: i64 = 0;
let mut t_82: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_83: i64 = 0;
let mut t_84: bool = false;
let mut t_85: bool = false;
let mut t_86: u16 = 0;
let mut t_87: bool = false;
let mut t_88: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_89: i64 = 0;
let mut t_90: u16 = 0;
let mut t_91: i64 = 0;
let mut t_92: i64 = 0;
let mut t_93: i64 = 0;
let mut t_94: i64 = 0;
let mut t_95: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_96: i64 = 0;
let mut t_97: u16 = 0;
let mut t_98: u16 = 0;
let mut t_99: bool = false;
let mut t_100: u16 = 0;
let mut t_101: bool = false;
let mut t_102: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_103: i64 = 0;
let mut t_104: i64 = 0;
let mut t_105: i64 = 0;
let mut t_106: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_107: i64 = 0;
let mut t_108: i64 = 0;
let mut t_109: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_110: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_111: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_112: i64 = 0;
let mut t_113: i64 = 0;
let mut t_114: i64 = 0;
let mut t_115: bool = false;
let mut t_116: u16 = 0;
let mut t_117: i64 = 0;
let mut t_118: i64 = 0;
let mut t_119: bool = false;
let mut t_120: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_121: i64 = 0;
let mut t_122: i64 = 0;
let mut t_123: i64 = 0;
let mut t_124: i64 = 0;
let mut t_125: i64 = 0;
let mut t_126: bool = false;
let mut t_127: bool = false;
let mut t_128: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_129: i64 = 0;
let mut t_130: i64 = 0;
let mut t_131: bool = false;
let mut t_132: bool = false;
let mut t_133: bool = false;
let mut t_134: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_135: i64 = 0;
let mut t_136: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_137: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_138: i64 = 0;
let mut t_139: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_140: bool = false;
let mut t_141: bool = false;
let mut t_142: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_143: i64 = 0;
let mut t_144: u64 = 0;
let mut t_145: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_146: i64 = 0;
let mut t_147: i64 = 0;
let mut t_148: i64 = 0;
let mut t_149: u64 = 0;
let mut t_150: bool = false;
let mut t_151: i64 = 0;
let mut t_152: i64 = 0;
let mut t_153: i64 = 0;
let mut t_154: i64 = 0;
let mut t_155: i64 = 0;
let mut t_156: u16 = 0;
let mut t_157: u16 = 0;
let mut t_158: u16 = 0;
let mut t_159: i64 = 0;
let mut t_160: i64 = 0;
let mut t_161: i64 = 0;
let mut t_162: i64 = 0;
let mut t_163: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_164: i64 = 0;
let mut t_165: u16 = 0;
let mut t_166: u16 = 0;
let mut t_167: u16 = 0;
let mut t_168: u16 = 0;
let mut t_169: u16 = 0;
let mut t_170: bool = false;
let mut t_171: i64 = 0;
let mut t_172: u16 = 0;
let mut t_173: u16 = 0;
let mut t_174: u16 = 0;
let mut t_175: u16 = 0;
let mut t_176: bool = false;
let mut t_177: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_178: i64 = 0;
let mut t_179: u16 = 0;
let mut t_180: i64 = 0;
let mut t_181: i64 = 0;
let mut t_182: i64 = 0;
let mut t_183: i64 = 0;
let mut t_184: i64 = 0;
let mut t_185: i64 = 0;
let mut t_186: bool = false;
let mut t_187: bool = false;
let mut t_188: i64 = 0;
let mut t_189: i64 = 0;
let mut t_190: bool = false;
let mut t_191: bool = false;
let mut t_192: bool = false;
let mut t_193: i64 = 0;
let mut t_194: i64 = 0;
let mut t_195: bool = false;
let mut t_196: bool = false;
let mut t_197: u16 = 0;
let mut t_198: bool = false;
let mut t_199: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_200: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_201: i64 = 0;
let mut t_202: u16 = 0;
let mut t_203: i64 = 0;
let mut t_204: i64 = 0;
let mut t_205: i64 = 0;
let mut t_206: i64 = 0;
let mut t_207: i64 = 0;
let mut t_208: i64 = 0;
let mut t_209: i64 = 0;
let mut t_210: i64 = 0;
let mut t_211: i64 = 0;
let mut t_212: i64 = 0;
let mut t_213: i64 = 0;
let mut t_214: i64 = 0;
let mut t_215: bool = false;
let mut t_216: bool = false;
let mut t_217: i64 = 0;
let mut t_218: i64 = 0;
let mut t_219: bool = false;
let mut t_220: bool = false;
let mut t_221: bool = false;
let mut t_222: i64 = 0;
let mut t_223: i64 = 0;
let mut t_224: i64 = 0;
let mut t_225: i64 = 0;
let mut t_226: bool = false;
let mut t_227: bool = false;
let mut t_228: bool = false;
let mut t_229: u64 = 0;
let mut t_230: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_231: i64 = 0;
let mut t_232: i64 = 0;
let mut t_233: u64 = 0;
let mut t_234: i64 = 0;
let mut t_235: u64 = 0;
let mut t_236: u64 = 0;
let mut t_237: bool = false;
let mut t_238: u16 = 0;
let mut t_239: u64 = 0;
let mut t_240: u64 = 0;
let mut t_241: bool = false;
let mut t_242: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_243: u16 = 0;
let mut t_244: u16 = 0;
let mut t_245: u16 = 0;
let mut t_246: u16 = 0;
let mut t_247: bool = false;
let mut t_248: u16 = 0;
let mut t_249: bool = false;
let mut t_250: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_251: crate::go_memory::Ptr<crate::go_memory_types::Record_10> = <crate::go_memory::Ptr<crate::go_memory_types::Record_10>>::default();
let mut t_252: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u16, i64, i64, u16, u16, i64, crate::go_memory::Slice<u8>, i64, crate::go_memory::Slice<u8>), (u16, bool, crate::go_interface::InterfaceValue)> = crate::go_callable::Func::default();
let mut t_253: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_254: u16 = 0;
let mut t_255: i64 = 0;
let mut t_256: i64 = 0;
let mut t_257: u16 = 0;
let mut t_258: u16 = 0;
let mut t_259: i64 = 0;
let mut t_260: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_261: i64 = 0;
let mut t_262: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_263: u16 = 0;
let mut t_264: bool = false;
let mut t_265: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_7_g_blockStart).load();

t_2 = (v_8_g_blockEnd).load();

t_3 = (t_1 >= t_2);
pc = if t_3 { 2 } else { 3 };
}
2 => {
t_4 = (v_8_g_blockEnd).load();

t_5 = false;
t_6 = crate::go_interface::InterfaceValue::nil();
return (t_4.clone(), t_5.clone(), t_6.clone());
}
3 => {
pc = 4;
}
4 => {
t_7 = (16i64);
t_8 = (v_7_g_blockStart).load();

t_9 = (t_8 as i64);
t_10 = (2i64);
t_11 = t_9.wrapping_mul(t_10);
t_12 = t_7.wrapping_add(t_11);
v_13_g_restartKeyDirOff = crate::go_memory::Place::new(<i64>::default());

(v_13_g_restartKeyDirOff).store((t_12).clone());

t_13 = (16i64);
t_14 = (v_8_g_blockEnd).load();

t_15 = (t_14 as i64);
t_16 = (2i64);
t_17 = t_15.wrapping_mul(t_16);
t_18 = t_13.wrapping_add(t_17);
v_14_g_keyDirNeeded = crate::go_memory::Place::new(<i64>::default());

(v_14_g_keyDirNeeded).store((t_18).clone());

t_19 = (v_8_g_blockEnd).load();

t_20 = (v_4_g_count).load();

t_21 = (t_19 < t_20);
pc = if t_21 { 5 } else { 6 };
}
5 => {
t_22 = (2i64);
t_23 = (v_14_g_keyDirNeeded).load();

t_24 = t_23.wrapping_add(t_22);
(v_14_g_keyDirNeeded).store((t_24).clone());

pc = 7;
}
6 => {
pc = 7;
}
7 => {
t_25 = (v_13_g_restartKeyDirOff).load();

t_26 = (16i64);
t_27 = (t_25 < t_26);
v_15_g_tmp_15 = crate::go_memory::Place::new(<bool>::default());

t_28 = false;
(v_15_g_tmp_15).store((t_28).clone());

pc = if t_27 { 9 } else { 8 };
}
8 => {
t_29 = (v_14_g_keyDirNeeded).load();

t_30 = (v_3_g_data).load();

t_31 = (t_30).len();

t_32 = (t_29 > t_31);
(v_15_g_tmp_15).store((t_32).clone());

pc = 10;
}
9 => {
(v_15_g_tmp_15).store((t_27).clone());

pc = 10;
}
10 => {
t_33 = (v_15_g_tmp_15).load();

pc = if t_33 { 11 } else { 12 };
}
11 => {
t_34 = (0u16);
t_35 = false;
t_36 = Cut::read_error_17();

return (t_34.clone(), t_35.clone(), t_36.clone());
}
12 => {
pc = 13;
}
13 => {
t_37 = (v_6_g_prefixStart).load();

t_38 = (v_8_g_blockEnd).load();

t_39 = (t_38 as i64);
t_40 = (2i64);
t_41 = t_39.wrapping_mul(t_40);
t_42 = t_37.wrapping_add(t_41);
v_18_g_prefixDirNeeded = crate::go_memory::Place::new(<i64>::default());

(v_18_g_prefixDirNeeded).store((t_42).clone());

t_43 = (v_6_g_prefixStart).load();

t_44 = (16i64);
t_45 = (t_43 < t_44);
v_19_g_tmp_19 = crate::go_memory::Place::new(<bool>::default());

t_46 = false;
(v_19_g_tmp_19).store((t_46).clone());

pc = if t_45 { 15 } else { 14 };
}
14 => {
t_47 = (v_18_g_prefixDirNeeded).load();

t_48 = (v_3_g_data).load();

t_49 = (t_48).len();

t_50 = (t_47 > t_49);
(v_19_g_tmp_19).store((t_50).clone());

pc = 16;
}
15 => {
(v_19_g_tmp_19).store((t_45).clone());

pc = 16;
}
16 => {
t_51 = (v_19_g_tmp_19).load();

pc = if t_51 { 17 } else { 18 };
}
17 => {
t_52 = (0u16);
t_53 = false;
t_54 = Cut::read_error_17();

return (t_52.clone(), t_53.clone(), t_54.clone());
}
18 => {
pc = 19;
}
19 => {
t_55 = (v_3_g_data).load();

t_56 = (v_13_g_restartKeyDirOff).load();

t_57 = Cut::cut_21(t_55.clone(), t_56.clone());

t_58 = (t_57 as i64);
v_20_g_restartStart = crate::go_memory::Place::new(<i64>::default());

(v_20_g_restartStart).store((t_58).clone());

t_59 = (v_3_g_data).load();

t_60 = (t_59).len();

v_22_g_restartEnd = crate::go_memory::Place::new(<i64>::default());

(v_22_g_restartEnd).store((t_60).clone());

t_61 = (v_7_g_blockStart).load();

t_62 = (1u16);
t_63 = t_61.wrapping_add(t_62);
t_64 = (v_4_g_count).load();

t_65 = (t_63 < t_64);
pc = if t_65 { 20 } else { 21 };
}
20 => {
t_66 = (v_3_g_data).load();

t_67 = (v_13_g_restartKeyDirOff).load();

t_68 = (2i64);
t_69 = t_67.wrapping_add(t_68);
t_70 = Cut::cut_21(t_66.clone(), t_69.clone());

t_71 = (t_70 as i64);
(v_22_g_restartEnd).store((t_71).clone());

pc = 22;
}
21 => {
pc = 22;
}
22 => {
t_72 = (v_20_g_restartStart).load();

t_73 = (v_5_g_keysBlobBase).load();

t_74 = (t_72 < t_73);
v_23_g_tmp_23 = crate::go_memory::Place::new(<bool>::default());

t_75 = false;
(v_23_g_tmp_23).store((t_75).clone());

pc = if t_74 { 24 } else { 23 };
}
23 => {
t_76 = (v_22_g_restartEnd).load();

t_77 = (v_20_g_restartStart).load();

t_78 = (t_76 < t_77);
(v_23_g_tmp_23).store((t_78).clone());

pc = 25;
}
24 => {
(v_23_g_tmp_23).store((t_74).clone());

pc = 25;
}
25 => {
t_79 = (v_23_g_tmp_23).load();

v_24_g_tmp_24 = crate::go_memory::Place::new(<bool>::default());

t_80 = false;
(v_24_g_tmp_24).store((t_80).clone());

pc = if t_79 { 27 } else { 26 };
}
26 => {
t_81 = (v_22_g_restartEnd).load();

t_82 = (v_3_g_data).load();

t_83 = (t_82).len();

t_84 = (t_81 > t_83);
(v_24_g_tmp_24).store((t_84).clone());

pc = 28;
}
27 => {
(v_24_g_tmp_24).store((t_79).clone());

pc = 28;
}
28 => {
t_85 = (v_24_g_tmp_24).load();

pc = if t_85 { 29 } else { 30 };
}
29 => {
t_86 = (0u16);
t_87 = false;
t_88 = Cut::read_error_17();

return (t_86.clone(), t_87.clone(), t_88.clone());
}
30 => {
pc = 31;
}
31 => {
t_89 = (v_6_g_prefixStart).load();

t_90 = (v_7_g_blockStart).load();

t_91 = (t_90 as i64);
t_92 = (2i64);
t_93 = t_91.wrapping_mul(t_92);
t_94 = t_89.wrapping_add(t_93);
v_25_g_restartPrefixOff = crate::go_memory::Place::new(<i64>::default());

(v_25_g_restartPrefixOff).store((t_94).clone());

t_95 = (v_3_g_data).load();

t_96 = (v_25_g_restartPrefixOff).load();

t_97 = Cut::cut_21(t_95.clone(), t_96.clone());

t_98 = (0u16);
t_99 = (t_97 != t_98);
pc = if t_99 { 32 } else { 33 };
}
32 => {
t_100 = (0u16);
t_101 = false;
t_102 = Cut::read_error_17();

return (t_100.clone(), t_101.clone(), t_102.clone());
}
33 => {
pc = 34;
}
34 => {
t_103 = (v_22_g_restartEnd).load();

t_104 = (v_20_g_restartStart).load();

t_105 = t_103.wrapping_sub(t_104);
v_26_g_restartLen = crate::go_memory::Place::new(<i64>::default());

(v_26_g_restartLen).store((t_105).clone());

t_106 = (v_3_g_data).load();

t_107 = (v_20_g_restartStart).load();

t_108 = (v_22_g_restartEnd).load();

t_109 = (t_106).view(Some(i64::try_from(t_107.clone()).unwrap_or(-1)), Some(i64::try_from(t_108.clone()).unwrap_or(-1)), None);

v_27_g_restartKey = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_27_g_restartKey).store((t_109).clone());

t_110 = (v_27_g_restartKey).load();

t_111 = (v_9_g_target).load();

t_112 = Cut::cut_29(t_110.clone(), t_111.clone());

v_28_g_cmp = crate::go_memory::Place::new(<i64>::default());

(v_28_g_cmp).store((t_112).clone());

t_113 = (v_28_g_cmp).load();

t_114 = (0i64);
t_115 = (t_113 >= t_114);
pc = if t_115 { 35 } else { 36 };
}
35 => {
t_116 = (v_7_g_blockStart).load();

t_117 = (v_28_g_cmp).load();

t_118 = (0i64);
t_119 = (t_117 == t_118);
t_120 = crate::go_interface::InterfaceValue::nil();
return (t_116.clone(), t_119.clone(), t_120.clone());
}
36 => {
pc = 37;
}
37 => {
t_121 = (v_26_g_restartLen).load();

t_122 = (8i64);
t_123 = t_121.wrapping_sub(t_122);
v_30_g_commonLen = crate::go_memory::Place::new(<i64>::default());

(v_30_g_commonLen).store((t_123).clone());

t_124 = (v_30_g_commonLen).load();

t_125 = (0i64);
t_126 = (t_124 >= t_125);
v_31_g_tmp_31 = crate::go_memory::Place::new(<bool>::default());

t_127 = false;
(v_31_g_tmp_31).store((t_127).clone());

pc = if t_126 { 38 } else { 39 };
}
38 => {
t_128 = (v_9_g_target).load();

t_129 = (t_128).len();

t_130 = (v_26_g_restartLen).load();

t_131 = (t_129 == t_130);
(v_31_g_tmp_31).store((t_131).clone());

pc = 40;
}
39 => {
(v_31_g_tmp_31).store((t_126).clone());

pc = 40;
}
40 => {
t_132 = (v_31_g_tmp_31).load();

v_32_g_tmp_32 = crate::go_memory::Place::new(<bool>::default());

t_133 = false;
(v_32_g_tmp_32).store((t_133).clone());

pc = if t_132 { 41 } else { 42 };
}
41 => {
t_134 = (v_27_g_restartKey).load();

t_135 = (v_30_g_commonLen).load();

t_136 = (t_134).view(None, Some(i64::try_from(t_135.clone()).unwrap_or(-1)), None);

t_137 = (v_9_g_target).load();

t_138 = (v_30_g_commonLen).load();

t_139 = (t_137).view(None, Some(i64::try_from(t_138.clone()).unwrap_or(-1)), None);

t_140 = { let __rg_a = (t_136).clone(); let __rg_b = (t_139).clone(); let __rg_na = __rg_a.len(); let __rg_nb = __rg_b.len(); if __rg_na != __rg_nb { false } else { let mut __rg_eq = true; for __rg_i in 0..__rg_na { if __rg_a.get(__rg_i) != __rg_b.get(__rg_i) { __rg_eq = false; break; } } __rg_eq } };

(v_32_g_tmp_32).store((t_140).clone());

pc = 43;
}
42 => {
(v_32_g_tmp_32).store((t_132).clone());

pc = 43;
}
43 => {
t_141 = (v_32_g_tmp_32).load();

pc = if t_141 { 44 } else { 45 };
}
44 => {
t_142 = (v_9_g_target).load();

t_143 = (v_30_g_commonLen).load();

t_144 = Cut::cut_35(t_142.clone(), t_143.clone());

v_34_g_targetU = crate::go_memory::Place::new(<u64>::default());

(v_34_g_targetU).store((t_144).clone());

t_145 = (v_3_g_data).load();

t_146 = (v_20_g_restartStart).load();

t_147 = (v_30_g_commonLen).load();

t_148 = t_146.wrapping_add(t_147);
t_149 = Cut::cut_35(t_145.clone(), t_148.clone());

v_36_g_prevU = crate::go_memory::Place::new(<u64>::default());

(v_36_g_prevU).store((t_149).clone());

t_150 = true;
v_37_g_fastOK = crate::go_memory::Place::new(<bool>::default());

(v_37_g_fastOK).store((t_150).clone());

t_151 = (v_22_g_restartEnd).load();

v_38_g_curStart = crate::go_memory::Place::new(<i64>::default());

(v_38_g_curStart).store((t_151).clone());

t_152 = (v_13_g_restartKeyDirOff).load();

t_153 = (4i64);
t_154 = t_152.wrapping_add(t_153);
v_39_g_nextKeyDirOff = crate::go_memory::Place::new(<i64>::default());

(v_39_g_nextKeyDirOff).store((t_154).clone());

t_155 = (v_6_g_prefixStart).load();

t_156 = (v_7_g_blockStart).load();

t_157 = (1u16);
t_158 = t_156.wrapping_add(t_157);
t_159 = (t_158 as i64);
t_160 = (2i64);
t_161 = t_159.wrapping_mul(t_160);
t_162 = t_155.wrapping_add(t_161);
v_40_g_prefixOff = crate::go_memory::Place::new(<i64>::default());

(v_40_g_prefixOff).store((t_162).clone());

t_163 = (v_3_g_data).load();

t_164 = (t_163).len();

v_41_g_dataLen = crate::go_memory::Place::new(<i64>::default());

(v_41_g_dataLen).store((t_164).clone());

t_165 = (v_7_g_blockStart).load();

t_166 = (1u16);
t_167 = t_165.wrapping_add(t_166);
v_42_g_idx = crate::go_memory::Place::new(<u16>::default());

(v_42_g_idx).store((t_167).clone());

pc = 47;
}
45 => {
pc = 46;
}
46 => {
t_251 = (v_2_g_n).load();

t_252 = { let _g_receiver = t_251.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5, _g_arg_6, _g_arg_7, _g_arg_8, _g_arg_9): (crate::go_memory::Slice<u8>, u16, i64, i64, u16, u16, i64, crate::go_memory::Slice<u8>, i64, crate::go_memory::Slice<u8>)| Cut::cut_52(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2, _g_arg_3, _g_arg_4, _g_arg_5, _g_arg_6, _g_arg_7, _g_arg_8, _g_arg_9)) };

t_253 = (v_3_g_data).load();

t_254 = (v_4_g_count).load();

t_255 = (v_5_g_keysBlobBase).load();

t_256 = (v_6_g_prefixStart).load();

t_257 = (v_7_g_blockStart).load();

t_258 = (v_8_g_blockEnd).load();

t_259 = (v_13_g_restartKeyDirOff).load();

t_260 = (v_27_g_restartKey).load();

t_261 = (v_22_g_restartEnd).load();

t_262 = (v_9_g_target).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = t_252.call_or((t_253.clone(), t_254.clone(), t_255.clone(), t_256.clone(), t_257.clone(), t_258.clone(), t_259.clone(), t_260.clone(), t_261.clone(), t_262.clone()), crate::go_callable::nil_call);
t_263 = _g_call_result_0;
t_264 = _g_call_result_1;
t_265 = _g_call_result_2;
}

return (t_263.clone(), t_264.clone(), t_265.clone());
}
47 => {
t_168 = (v_42_g_idx).load();

t_169 = (v_8_g_blockEnd).load();

t_170 = (t_168 < t_169);
pc = if t_170 { 48 } else { 50 };
}
48 => {
t_171 = (v_41_g_dataLen).load();

v_43_g_curEnd = crate::go_memory::Place::new(<i64>::default());

(v_43_g_curEnd).store((t_171).clone());

t_172 = (v_42_g_idx).load();

t_173 = (1u16);
t_174 = t_172.wrapping_add(t_173);
t_175 = (v_4_g_count).load();

t_176 = (t_174 < t_175);
pc = if t_176 { 51 } else { 52 };
}
49 => {
t_243 = (v_42_g_idx).load();

v_42_g_idx = crate::go_memory::Place::new(<u16>::default());

(v_42_g_idx).store((t_243).clone());

t_244 = (v_42_g_idx).load();

t_245 = (1u16);
t_246 = t_244.wrapping_add(t_245);
(v_42_g_idx).store((t_246).clone());

pc = 47;
}
50 => {
t_247 = (v_37_g_fastOK).load();

pc = if t_247 { 75 } else { 76 };
}
51 => {
t_177 = (v_3_g_data).load();

t_178 = (v_39_g_nextKeyDirOff).load();

t_179 = Cut::cut_21(t_177.clone(), t_178.clone());

t_180 = (t_179 as i64);
(v_43_g_curEnd).store((t_180).clone());

t_181 = (2i64);
t_182 = (v_39_g_nextKeyDirOff).load();

t_183 = t_182.wrapping_add(t_181);
(v_39_g_nextKeyDirOff).store((t_183).clone());

pc = 53;
}
52 => {
pc = 53;
}
53 => {
t_184 = (v_38_g_curStart).load();

t_185 = (v_5_g_keysBlobBase).load();

t_186 = (t_184 < t_185);
v_44_g_tmp_44 = crate::go_memory::Place::new(<bool>::default());

t_187 = false;
(v_44_g_tmp_44).store((t_187).clone());

pc = if t_186 { 55 } else { 54 };
}
54 => {
t_188 = (v_43_g_curEnd).load();

t_189 = (v_38_g_curStart).load();

t_190 = (t_188 < t_189);
(v_44_g_tmp_44).store((t_190).clone());

pc = 56;
}
55 => {
(v_44_g_tmp_44).store((t_186).clone());

pc = 56;
}
56 => {
t_191 = (v_44_g_tmp_44).load();

v_45_g_tmp_45 = crate::go_memory::Place::new(<bool>::default());

t_192 = false;
(v_45_g_tmp_45).store((t_192).clone());

pc = if t_191 { 58 } else { 57 };
}
57 => {
t_193 = (v_43_g_curEnd).load();

t_194 = (v_41_g_dataLen).load();

t_195 = (t_193 > t_194);
(v_45_g_tmp_45).store((t_195).clone());

pc = 59;
}
58 => {
(v_45_g_tmp_45).store((t_191).clone());

pc = 59;
}
59 => {
t_196 = (v_45_g_tmp_45).load();

pc = if t_196 { 60 } else { 61 };
}
60 => {
t_197 = (0u16);
t_198 = false;
t_199 = Cut::read_error_17();

return (t_197.clone(), t_198.clone(), t_199.clone());
}
61 => {
pc = 62;
}
62 => {
t_200 = (v_3_g_data).load();

t_201 = (v_40_g_prefixOff).load();

t_202 = Cut::cut_21(t_200.clone(), t_201.clone());

t_203 = (t_202 as i64);
v_46_g_prefixLen = crate::go_memory::Place::new(<i64>::default());

(v_46_g_prefixLen).store((t_203).clone());

t_204 = (2i64);
t_205 = (v_40_g_prefixOff).load();

t_206 = t_205.wrapping_add(t_204);
(v_40_g_prefixOff).store((t_206).clone());

t_207 = (v_46_g_prefixLen).load();

t_208 = (v_30_g_commonLen).load();

t_209 = t_207.wrapping_sub(t_208);
v_47_g_relPrefix = crate::go_memory::Place::new(<i64>::default());

(v_47_g_relPrefix).store((t_209).clone());

t_210 = (v_43_g_curEnd).load();

t_211 = (v_38_g_curStart).load();

t_212 = t_210.wrapping_sub(t_211);
v_48_g_suffixLen = crate::go_memory::Place::new(<i64>::default());

(v_48_g_suffixLen).store((t_212).clone());

t_213 = (v_47_g_relPrefix).load();

t_214 = (0i64);
t_215 = (t_213 < t_214);
v_49_g_tmp_49 = crate::go_memory::Place::new(<bool>::default());

t_216 = false;
(v_49_g_tmp_49).store((t_216).clone());

pc = if t_215 { 64 } else { 63 };
}
63 => {
t_217 = (v_47_g_relPrefix).load();

t_218 = (8i64);
t_219 = (t_217 > t_218);
(v_49_g_tmp_49).store((t_219).clone());

pc = 65;
}
64 => {
(v_49_g_tmp_49).store((t_215).clone());

pc = 65;
}
65 => {
t_220 = (v_49_g_tmp_49).load();

v_50_g_tmp_50 = crate::go_memory::Place::new(<bool>::default());

t_221 = false;
(v_50_g_tmp_50).store((t_221).clone());

pc = if t_220 { 67 } else { 66 };
}
66 => {
t_222 = (v_48_g_suffixLen).load();

t_223 = (8i64);
t_224 = (v_47_g_relPrefix).load();

t_225 = t_223.wrapping_sub(t_224);
t_226 = (t_222 != t_225);
(v_50_g_tmp_50).store((t_226).clone());

pc = 68;
}
67 => {
(v_50_g_tmp_50).store((t_220).clone());

pc = 68;
}
68 => {
t_227 = (v_50_g_tmp_50).load();

pc = if t_227 { 69 } else { 70 };
}
69 => {
t_228 = false;
(v_37_g_fastOK).store((t_228).clone());

pc = 50;
}
70 => {
pc = 71;
}
71 => {
t_229 = (v_36_g_prevU).load();

t_230 = (v_3_g_data).load();

t_231 = (v_38_g_curStart).load();

t_232 = (v_48_g_suffixLen).load();

t_233 = Cut::cut_51(t_229.clone(), t_230.clone(), t_231.clone(), t_232.clone());

(v_36_g_prevU).store((t_233).clone());

t_234 = (v_43_g_curEnd).load();

(v_38_g_curStart).store((t_234).clone());

t_235 = (v_36_g_prevU).load();

t_236 = (v_34_g_targetU).load();

t_237 = (t_235 >= t_236);
pc = if t_237 { 72 } else { 73 };
}
72 => {
t_238 = (v_42_g_idx).load();

t_239 = (v_36_g_prevU).load();

t_240 = (v_34_g_targetU).load();

t_241 = (t_239 == t_240);
t_242 = crate::go_interface::InterfaceValue::nil();
return (t_238.clone(), t_241.clone(), t_242.clone());
}
73 => {
pc = 74;
}
74 => {
pc = 49;
}
75 => {
t_248 = (v_8_g_blockEnd).load();

t_249 = false;
t_250 = crate::go_interface::InterfaceValue::nil();
return (t_248.clone(), t_249.clone(), t_250.clone());
}
76 => {
pc = 77;
}
77 => {
pc = 46;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
