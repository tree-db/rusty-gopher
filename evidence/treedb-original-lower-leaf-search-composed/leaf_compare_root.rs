pub fn s_1_g_compareLeafKey(mut v_2_g_a: crate::go_memory::Slice<u8>, mut v_3_g_b: crate::go_memory::Slice<u8>) -> i64 {
let mut v_2_g_a = crate::go_memory::Place::new(v_2_g_a);
let mut v_3_g_b = crate::go_memory::Place::new(v_3_g_b);
let mut v_4_g_: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_5_g_la: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_6_g_lb: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_8_g_minLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_9_g_av0: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_12_g_bv0: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_13_g_av1: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_14_g_bv1: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_15_g_av1: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_16_g_bv1: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_17_g_av2: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_18_g_bv2: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_19_g_av2: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_20_g_bv2: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_21_g_av3: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_22_g_bv3: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_24_g_av0: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_26_g_bv0: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_27_g_av1: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_28_g_bv1: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_29_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_4: i64 = 0;
let mut t_5: i64 = 0;
let mut t_6: i64 = 0;
let mut t_7: i64 = 0;
let mut t_8: bool = false;
let mut t_9: i64 = 0;
let mut t_10: i64 = 0;
let mut t_11: i64 = 0;
let mut t_12: bool = false;
let mut t_13: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_14: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_15: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_16: i64 = 0;
let mut t_17: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_18: u64 = 0;
let mut t_19: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_20: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_21: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_22: i64 = 0;
let mut t_23: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_24: u64 = 0;
let mut t_25: u64 = 0;
let mut t_26: u64 = 0;
let mut t_27: bool = false;
let mut t_28: u64 = 0;
let mut t_29: u64 = 0;
let mut t_30: bool = false;
let mut t_31: i64 = 0;
let mut t_32: i64 = 0;
let mut t_33: i64 = 0;
let mut t_34: i64 = 0;
let mut t_35: bool = false;
let mut t_36: i64 = 0;
let mut t_37: i64 = 0;
let mut t_38: bool = false;
let mut t_39: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_40: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_41: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_42: i64 = 0;
let mut t_43: i64 = 0;
let mut t_44: i64 = 0;
let mut t_45: i64 = 0;
let mut t_46: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_47: u64 = 0;
let mut t_48: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_49: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_50: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_51: i64 = 0;
let mut t_52: i64 = 0;
let mut t_53: i64 = 0;
let mut t_54: i64 = 0;
let mut t_55: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_56: u64 = 0;
let mut t_57: u64 = 0;
let mut t_58: u64 = 0;
let mut t_59: bool = false;
let mut t_60: u64 = 0;
let mut t_61: u64 = 0;
let mut t_62: bool = false;
let mut t_63: i64 = 0;
let mut t_64: i64 = 0;
let mut t_65: i64 = 0;
let mut t_66: i64 = 0;
let mut t_67: bool = false;
let mut t_68: i64 = 0;
let mut t_69: i64 = 0;
let mut t_70: i64 = 0;
let mut t_71: bool = false;
let mut t_72: i64 = 0;
let mut t_73: i64 = 0;
let mut t_74: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_75: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_76: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_77: i64 = 0;
let mut t_78: i64 = 0;
let mut t_79: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_80: u64 = 0;
let mut t_81: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_82: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_83: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_84: i64 = 0;
let mut t_85: i64 = 0;
let mut t_86: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_87: u64 = 0;
let mut t_88: u64 = 0;
let mut t_89: u64 = 0;
let mut t_90: bool = false;
let mut t_91: u64 = 0;
let mut t_92: u64 = 0;
let mut t_93: bool = false;
let mut t_94: i64 = 0;
let mut t_95: i64 = 0;
let mut t_96: i64 = 0;
let mut t_97: i64 = 0;
let mut t_98: bool = false;
let mut t_99: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_100: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_101: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_102: i64 = 0;
let mut t_103: i64 = 0;
let mut t_104: i64 = 0;
let mut t_105: i64 = 0;
let mut t_106: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_107: u64 = 0;
let mut t_108: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_109: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_110: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_111: i64 = 0;
let mut t_112: i64 = 0;
let mut t_113: i64 = 0;
let mut t_114: i64 = 0;
let mut t_115: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_116: u64 = 0;
let mut t_117: u64 = 0;
let mut t_118: u64 = 0;
let mut t_119: bool = false;
let mut t_120: u64 = 0;
let mut t_121: u64 = 0;
let mut t_122: bool = false;
let mut t_123: i64 = 0;
let mut t_124: i64 = 0;
let mut t_125: i64 = 0;
let mut t_126: i64 = 0;
let mut t_127: bool = false;
let mut t_128: i64 = 0;
let mut t_129: i64 = 0;
let mut t_130: i64 = 0;
let mut t_131: bool = false;
let mut t_132: i64 = 0;
let mut t_133: i64 = 0;
let mut t_134: i64 = 0;
let mut t_135: i64 = 0;
let mut t_136: bool = false;
let mut t_137: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_138: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_139: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_140: i64 = 0;
let mut t_141: i64 = 0;
let mut t_142: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_143: u64 = 0;
let mut t_144: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_145: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_146: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_147: i64 = 0;
let mut t_148: i64 = 0;
let mut t_149: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_150: u64 = 0;
let mut t_151: u64 = 0;
let mut t_152: u64 = 0;
let mut t_153: bool = false;
let mut t_154: u64 = 0;
let mut t_155: u64 = 0;
let mut t_156: bool = false;
let mut t_157: i64 = 0;
let mut t_158: i64 = 0;
let mut t_159: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_160: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_161: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_162: i64 = 0;
let mut t_163: i64 = 0;
let mut t_164: i64 = 0;
let mut t_165: i64 = 0;
let mut t_166: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_167: u64 = 0;
let mut t_168: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_169: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_170: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_171: i64 = 0;
let mut t_172: i64 = 0;
let mut t_173: i64 = 0;
let mut t_174: i64 = 0;
let mut t_175: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_176: u64 = 0;
let mut t_177: u64 = 0;
let mut t_178: u64 = 0;
let mut t_179: bool = false;
let mut t_180: u64 = 0;
let mut t_181: u64 = 0;
let mut t_182: bool = false;
let mut t_183: i64 = 0;
let mut t_184: i64 = 0;
let mut t_185: i64 = 0;
let mut t_186: i64 = 0;
let mut t_187: bool = false;
let mut t_188: i64 = 0;
let mut t_189: i64 = 0;
let mut t_190: i64 = 0;
let mut t_191: bool = false;
let mut t_192: i64 = 0;
let mut t_193: i64 = 0;
let mut t_194: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_195: i64 = 0;
let mut t_196: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_197: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_198: i64 = 0;
let mut t_199: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_200: i64 = 0;
let mut t_201: i64 = 0;
let mut t_202: i64 = 0;
let mut t_203: bool = false;
let mut t_204: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_205: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_206: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_207: i64 = 0;
let mut t_208: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_209: u32 = 0;
let mut t_210: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_211: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_212: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_213: i64 = 0;
let mut t_214: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_215: u32 = 0;
let mut t_216: u32 = 0;
let mut t_217: u32 = 0;
let mut t_218: bool = false;
let mut t_219: u32 = 0;
let mut t_220: u32 = 0;
let mut t_221: bool = false;
let mut t_222: i64 = 0;
let mut t_223: i64 = 0;
let mut t_224: i64 = 0;
let mut t_225: i64 = 0;
let mut t_226: bool = false;
let mut t_227: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_228: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_229: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_230: i64 = 0;
let mut t_231: i64 = 0;
let mut t_232: i64 = 0;
let mut t_233: i64 = 0;
let mut t_234: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_235: u32 = 0;
let mut t_236: crate::leaf_compare_types::Record_9 = <crate::leaf_compare_types::Record_9>::default();
let mut t_237: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_238: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_239: i64 = 0;
let mut t_240: i64 = 0;
let mut t_241: i64 = 0;
let mut t_242: i64 = 0;
let mut t_243: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_244: u32 = 0;
let mut t_245: u32 = 0;
let mut t_246: u32 = 0;
let mut t_247: bool = false;
let mut t_248: u32 = 0;
let mut t_249: u32 = 0;
let mut t_250: bool = false;
let mut t_251: i64 = 0;
let mut t_252: i64 = 0;
let mut t_253: i64 = 0;
let mut t_254: i64 = 0;
let mut t_255: bool = false;
let mut t_256: i64 = 0;
let mut t_257: i64 = 0;
let mut t_258: i64 = 0;
let mut t_259: bool = false;
let mut t_260: i64 = 0;
let mut t_261: i64 = 0;
let mut t_262: i64 = 0;
let mut t_263: i64 = 0;
let mut t_264: i64 = 0;
let mut t_265: bool = false;
let mut t_266: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_267: i64 = 0;
let mut t_268: u8 = 0;
let mut t_269: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_270: i64 = 0;
let mut t_271: u8 = 0;
let mut t_272: bool = false;
let mut t_273: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_274: i64 = 0;
let mut t_275: u8 = 0;
let mut t_276: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_277: i64 = 0;
let mut t_278: u8 = 0;
let mut t_279: bool = false;
let mut t_280: i64 = 0;
let mut t_281: i64 = 0;
let mut t_282: i64 = 0;
let mut t_283: i64 = 0;
let mut t_284: i64 = 0;
let mut t_285: i64 = 0;
let mut t_286: i64 = 0;
let mut t_287: i64 = 0;
let mut t_288: bool = false;
let mut t_289: i64 = 0;
let mut t_290: i64 = 0;
let mut t_291: i64 = 0;
let mut t_292: bool = false;
let mut t_293: i64 = 0;
let mut t_294: i64 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_a).load();

t_2 = (t_1).len();

t_3 = (v_3_g_b).load();

t_4 = (t_3).len();

v_5_g_la = crate::go_memory::Place::new(<i64>::default());

v_6_g_lb = crate::go_memory::Place::new(<i64>::default());

(v_5_g_la).store((t_2).clone());

(v_6_g_lb).store((t_4).clone());

t_5 = (v_5_g_la).load();

v_8_g_minLen = crate::go_memory::Place::new(<i64>::default());

(v_8_g_minLen).store((t_5).clone());

t_6 = (v_6_g_lb).load();

t_7 = (v_8_g_minLen).load();

t_8 = (t_6 < t_7);
pc = if t_8 { 2 } else { 3 };
}
2 => {
t_9 = (v_6_g_lb).load();

(v_8_g_minLen).store((t_9).clone());

pc = 4;
}
3 => {
pc = 4;
}
4 => {
t_10 = (v_8_g_minLen).load();

t_11 = (8i64);
t_12 = (t_10 >= t_11);
pc = if t_12 { 5 } else { 6 };
}
5 => {
t_13 = <crate::leaf_compare_types::Record_9>::default();

t_14 = { let receiver = (t_13).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_15 = (v_2_g_a).load();

t_16 = (8i64);
t_17 = (t_15).view(None, Some(i64::try_from(t_16.clone()).unwrap_or(-1)), None);

t_18 = t_14.call_or((t_17.clone(),), crate::go_callable::nil_call);

v_9_g_av0 = crate::go_memory::Place::new(<u64>::default());

(v_9_g_av0).store((t_18).clone());

t_19 = <crate::leaf_compare_types::Record_9>::default();

t_20 = { let receiver = (t_19).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_21 = (v_3_g_b).load();

t_22 = (8i64);
t_23 = (t_21).view(None, Some(i64::try_from(t_22.clone()).unwrap_or(-1)), None);

t_24 = t_20.call_or((t_23.clone(),), crate::go_callable::nil_call);

v_12_g_bv0 = crate::go_memory::Place::new(<u64>::default());

(v_12_g_bv0).store((t_24).clone());

t_25 = (v_9_g_av0).load();

t_26 = (v_12_g_bv0).load();

t_27 = (t_25 != t_26);
pc = if t_27 { 8 } else { 9 };
}
6 => {
pc = 7;
}
7 => {
t_201 = (v_8_g_minLen).load();

t_202 = (4i64);
t_203 = (t_201 >= t_202);
pc = if t_203 { 74 } else { 75 };
}
8 => {
t_28 = (v_9_g_av0).load();

t_29 = (v_12_g_bv0).load();

t_30 = (t_28 < t_29);
pc = if t_30 { 11 } else { 12 };
}
9 => {
pc = 10;
}
10 => {
t_33 = (v_8_g_minLen).load();

t_34 = (16i64);
t_35 = (t_33 <= t_34);
pc = if t_35 { 14 } else { 15 };
}
11 => {
t_31 = (-1i64);
return t_31.clone();
}
12 => {
pc = 13;
}
13 => {
t_32 = (1i64);
return t_32.clone();
}
14 => {
t_36 = (v_8_g_minLen).load();

t_37 = (8i64);
t_38 = (t_36 > t_37);
pc = if t_38 { 17 } else { 18 };
}
15 => {
pc = 16;
}
16 => {
t_74 = <crate::leaf_compare_types::Record_9>::default();

t_75 = { let receiver = (t_74).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_76 = (v_2_g_a).load();

t_77 = (8i64);
t_78 = (16i64);
t_79 = (t_76).view(Some(i64::try_from(t_77.clone()).unwrap_or(-1)), Some(i64::try_from(t_78.clone()).unwrap_or(-1)), None);

t_80 = t_75.call_or((t_79.clone(),), crate::go_callable::nil_call);

v_15_g_av1 = crate::go_memory::Place::new(<u64>::default());

(v_15_g_av1).store((t_80).clone());

t_81 = <crate::leaf_compare_types::Record_9>::default();

t_82 = { let receiver = (t_81).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_83 = (v_3_g_b).load();

t_84 = (8i64);
t_85 = (16i64);
t_86 = (t_83).view(Some(i64::try_from(t_84.clone()).unwrap_or(-1)), Some(i64::try_from(t_85.clone()).unwrap_or(-1)), None);

t_87 = t_82.call_or((t_86.clone(),), crate::go_callable::nil_call);

v_16_g_bv1 = crate::go_memory::Place::new(<u64>::default());

(v_16_g_bv1).store((t_87).clone());

t_88 = (v_15_g_av1).load();

t_89 = (v_16_g_bv1).load();

t_90 = (t_88 != t_89);
pc = if t_90 { 32 } else { 33 };
}
17 => {
t_39 = <crate::leaf_compare_types::Record_9>::default();

t_40 = { let receiver = (t_39).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_41 = (v_2_g_a).load();

t_42 = (v_8_g_minLen).load();

t_43 = (8i64);
t_44 = t_42.wrapping_sub(t_43);
t_45 = (v_8_g_minLen).load();

t_46 = (t_41).view(Some(i64::try_from(t_44.clone()).unwrap_or(-1)), Some(i64::try_from(t_45.clone()).unwrap_or(-1)), None);

t_47 = t_40.call_or((t_46.clone(),), crate::go_callable::nil_call);

v_13_g_av1 = crate::go_memory::Place::new(<u64>::default());

(v_13_g_av1).store((t_47).clone());

t_48 = <crate::leaf_compare_types::Record_9>::default();

t_49 = { let receiver = (t_48).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_50 = (v_3_g_b).load();

t_51 = (v_8_g_minLen).load();

t_52 = (8i64);
t_53 = t_51.wrapping_sub(t_52);
t_54 = (v_8_g_minLen).load();

t_55 = (t_50).view(Some(i64::try_from(t_53.clone()).unwrap_or(-1)), Some(i64::try_from(t_54.clone()).unwrap_or(-1)), None);

t_56 = t_49.call_or((t_55.clone(),), crate::go_callable::nil_call);

v_14_g_bv1 = crate::go_memory::Place::new(<u64>::default());

(v_14_g_bv1).store((t_56).clone());

t_57 = (v_13_g_av1).load();

t_58 = (v_14_g_bv1).load();

t_59 = (t_57 != t_58);
pc = if t_59 { 20 } else { 21 };
}
18 => {
pc = 19;
}
19 => {
t_65 = (v_5_g_la).load();

t_66 = (v_6_g_lb).load();

t_67 = (t_65 < t_66);
pc = if t_67 { 26 } else { 27 };
}
20 => {
t_60 = (v_13_g_av1).load();

t_61 = (v_14_g_bv1).load();

t_62 = (t_60 < t_61);
pc = if t_62 { 23 } else { 24 };
}
21 => {
pc = 22;
}
22 => {
pc = 19;
}
23 => {
t_63 = (-1i64);
return t_63.clone();
}
24 => {
pc = 25;
}
25 => {
t_64 = (1i64);
return t_64.clone();
}
26 => {
t_68 = (-1i64);
return t_68.clone();
}
27 => {
pc = 28;
}
28 => {
t_69 = (v_5_g_la).load();

t_70 = (v_6_g_lb).load();

t_71 = (t_69 > t_70);
pc = if t_71 { 29 } else { 30 };
}
29 => {
t_72 = (1i64);
return t_72.clone();
}
30 => {
pc = 31;
}
31 => {
t_73 = (0i64);
return t_73.clone();
}
32 => {
t_91 = (v_15_g_av1).load();

t_92 = (v_16_g_bv1).load();

t_93 = (t_91 < t_92);
pc = if t_93 { 35 } else { 36 };
}
33 => {
pc = 34;
}
34 => {
t_96 = (v_8_g_minLen).load();

t_97 = (24i64);
t_98 = (t_96 <= t_97);
pc = if t_98 { 38 } else { 39 };
}
35 => {
t_94 = (-1i64);
return t_94.clone();
}
36 => {
pc = 37;
}
37 => {
t_95 = (1i64);
return t_95.clone();
}
38 => {
t_99 = <crate::leaf_compare_types::Record_9>::default();

t_100 = { let receiver = (t_99).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_101 = (v_2_g_a).load();

t_102 = (v_8_g_minLen).load();

t_103 = (8i64);
t_104 = t_102.wrapping_sub(t_103);
t_105 = (v_8_g_minLen).load();

t_106 = (t_101).view(Some(i64::try_from(t_104.clone()).unwrap_or(-1)), Some(i64::try_from(t_105.clone()).unwrap_or(-1)), None);

t_107 = t_100.call_or((t_106.clone(),), crate::go_callable::nil_call);

v_17_g_av2 = crate::go_memory::Place::new(<u64>::default());

(v_17_g_av2).store((t_107).clone());

t_108 = <crate::leaf_compare_types::Record_9>::default();

t_109 = { let receiver = (t_108).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_110 = (v_3_g_b).load();

t_111 = (v_8_g_minLen).load();

t_112 = (8i64);
t_113 = t_111.wrapping_sub(t_112);
t_114 = (v_8_g_minLen).load();

t_115 = (t_110).view(Some(i64::try_from(t_113.clone()).unwrap_or(-1)), Some(i64::try_from(t_114.clone()).unwrap_or(-1)), None);

t_116 = t_109.call_or((t_115.clone(),), crate::go_callable::nil_call);

v_18_g_bv2 = crate::go_memory::Place::new(<u64>::default());

(v_18_g_bv2).store((t_116).clone());

t_117 = (v_17_g_av2).load();

t_118 = (v_18_g_bv2).load();

t_119 = (t_117 != t_118);
pc = if t_119 { 41 } else { 42 };
}
39 => {
pc = 40;
}
40 => {
t_134 = (v_8_g_minLen).load();

t_135 = (32i64);
t_136 = (t_134 <= t_135);
pc = if t_136 { 53 } else { 54 };
}
41 => {
t_120 = (v_17_g_av2).load();

t_121 = (v_18_g_bv2).load();

t_122 = (t_120 < t_121);
pc = if t_122 { 44 } else { 45 };
}
42 => {
pc = 43;
}
43 => {
t_125 = (v_5_g_la).load();

t_126 = (v_6_g_lb).load();

t_127 = (t_125 < t_126);
pc = if t_127 { 47 } else { 48 };
}
44 => {
t_123 = (-1i64);
return t_123.clone();
}
45 => {
pc = 46;
}
46 => {
t_124 = (1i64);
return t_124.clone();
}
47 => {
t_128 = (-1i64);
return t_128.clone();
}
48 => {
pc = 49;
}
49 => {
t_129 = (v_5_g_la).load();

t_130 = (v_6_g_lb).load();

t_131 = (t_129 > t_130);
pc = if t_131 { 50 } else { 51 };
}
50 => {
t_132 = (1i64);
return t_132.clone();
}
51 => {
pc = 52;
}
52 => {
t_133 = (0i64);
return t_133.clone();
}
53 => {
t_137 = <crate::leaf_compare_types::Record_9>::default();

t_138 = { let receiver = (t_137).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_139 = (v_2_g_a).load();

t_140 = (16i64);
t_141 = (24i64);
t_142 = (t_139).view(Some(i64::try_from(t_140.clone()).unwrap_or(-1)), Some(i64::try_from(t_141.clone()).unwrap_or(-1)), None);

t_143 = t_138.call_or((t_142.clone(),), crate::go_callable::nil_call);

v_19_g_av2 = crate::go_memory::Place::new(<u64>::default());

(v_19_g_av2).store((t_143).clone());

t_144 = <crate::leaf_compare_types::Record_9>::default();

t_145 = { let receiver = (t_144).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_146 = (v_3_g_b).load();

t_147 = (16i64);
t_148 = (24i64);
t_149 = (t_146).view(Some(i64::try_from(t_147.clone()).unwrap_or(-1)), Some(i64::try_from(t_148.clone()).unwrap_or(-1)), None);

t_150 = t_145.call_or((t_149.clone(),), crate::go_callable::nil_call);

v_20_g_bv2 = crate::go_memory::Place::new(<u64>::default());

(v_20_g_bv2).store((t_150).clone());

t_151 = (v_19_g_av2).load();

t_152 = (v_20_g_bv2).load();

t_153 = (t_151 != t_152);
pc = if t_153 { 56 } else { 57 };
}
54 => {
pc = 55;
}
55 => {
t_194 = (v_2_g_a).load();

t_195 = (16i64);
t_196 = (t_194).view(Some(i64::try_from(t_195.clone()).unwrap_or(-1)), None, None);

t_197 = (v_3_g_b).load();

t_198 = (16i64);
t_199 = (t_197).view(Some(i64::try_from(t_198.clone()).unwrap_or(-1)), None, None);

t_200 = { let __rg_a = (t_196).clone(); let __rg_b = (t_199).clone(); let __rg_na = __rg_a.len(); let __rg_nb = __rg_b.len(); let mut __rg_ord: i64 = 0; for __rg_i in 0..__rg_na.min(__rg_nb) { let __rg_x = __rg_a.get(__rg_i); let __rg_y = __rg_b.get(__rg_i); if __rg_x < __rg_y { __rg_ord = -1; break; } if __rg_x > __rg_y { __rg_ord = 1; break; } } if __rg_ord != 0 { __rg_ord } else if __rg_na < __rg_nb { -1i64 } else if __rg_na > __rg_nb { 1i64 } else { 0i64 } };

return t_200.clone();
}
56 => {
t_154 = (v_19_g_av2).load();

t_155 = (v_20_g_bv2).load();

t_156 = (t_154 < t_155);
pc = if t_156 { 59 } else { 60 };
}
57 => {
pc = 58;
}
58 => {
t_159 = <crate::leaf_compare_types::Record_9>::default();

t_160 = { let receiver = (t_159).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_161 = (v_2_g_a).load();

t_162 = (v_8_g_minLen).load();

t_163 = (8i64);
t_164 = t_162.wrapping_sub(t_163);
t_165 = (v_8_g_minLen).load();

t_166 = (t_161).view(Some(i64::try_from(t_164.clone()).unwrap_or(-1)), Some(i64::try_from(t_165.clone()).unwrap_or(-1)), None);

t_167 = t_160.call_or((t_166.clone(),), crate::go_callable::nil_call);

v_21_g_av3 = crate::go_memory::Place::new(<u64>::default());

(v_21_g_av3).store((t_167).clone());

t_168 = <crate::leaf_compare_types::Record_9>::default();

t_169 = { let receiver = (t_168).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_170 = (v_3_g_b).load();

t_171 = (v_8_g_minLen).load();

t_172 = (8i64);
t_173 = t_171.wrapping_sub(t_172);
t_174 = (v_8_g_minLen).load();

t_175 = (t_170).view(Some(i64::try_from(t_173.clone()).unwrap_or(-1)), Some(i64::try_from(t_174.clone()).unwrap_or(-1)), None);

t_176 = t_169.call_or((t_175.clone(),), crate::go_callable::nil_call);

v_22_g_bv3 = crate::go_memory::Place::new(<u64>::default());

(v_22_g_bv3).store((t_176).clone());

t_177 = (v_21_g_av3).load();

t_178 = (v_22_g_bv3).load();

t_179 = (t_177 != t_178);
pc = if t_179 { 62 } else { 63 };
}
59 => {
t_157 = (-1i64);
return t_157.clone();
}
60 => {
pc = 61;
}
61 => {
t_158 = (1i64);
return t_158.clone();
}
62 => {
t_180 = (v_21_g_av3).load();

t_181 = (v_22_g_bv3).load();

t_182 = (t_180 < t_181);
pc = if t_182 { 65 } else { 66 };
}
63 => {
pc = 64;
}
64 => {
t_185 = (v_5_g_la).load();

t_186 = (v_6_g_lb).load();

t_187 = (t_185 < t_186);
pc = if t_187 { 68 } else { 69 };
}
65 => {
t_183 = (-1i64);
return t_183.clone();
}
66 => {
pc = 67;
}
67 => {
t_184 = (1i64);
return t_184.clone();
}
68 => {
t_188 = (-1i64);
return t_188.clone();
}
69 => {
pc = 70;
}
70 => {
t_189 = (v_5_g_la).load();

t_190 = (v_6_g_lb).load();

t_191 = (t_189 > t_190);
pc = if t_191 { 71 } else { 72 };
}
71 => {
t_192 = (1i64);
return t_192.clone();
}
72 => {
pc = 73;
}
73 => {
t_193 = (0i64);
return t_193.clone();
}
74 => {
t_204 = <crate::leaf_compare_types::Record_9>::default();

t_205 = { let receiver = (t_204).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_206 = (v_2_g_a).load();

t_207 = (4i64);
t_208 = (t_206).view(None, Some(i64::try_from(t_207.clone()).unwrap_or(-1)), None);

t_209 = t_205.call_or((t_208.clone(),), crate::go_callable::nil_call);

v_24_g_av0 = crate::go_memory::Place::new(<u32>::default());

(v_24_g_av0).store((t_209).clone());

t_210 = <crate::leaf_compare_types::Record_9>::default();

t_211 = { let receiver = (t_210).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_212 = (v_3_g_b).load();

t_213 = (4i64);
t_214 = (t_212).view(None, Some(i64::try_from(t_213.clone()).unwrap_or(-1)), None);

t_215 = t_211.call_or((t_214.clone(),), crate::go_callable::nil_call);

v_26_g_bv0 = crate::go_memory::Place::new(<u32>::default());

(v_26_g_bv0).store((t_215).clone());

t_216 = (v_24_g_av0).load();

t_217 = (v_26_g_bv0).load();

t_218 = (t_216 != t_217);
pc = if t_218 { 77 } else { 78 };
}
75 => {
pc = 76;
}
76 => {
t_262 = (0i64);
v_29_g_i = crate::go_memory::Place::new(<i64>::default());

(v_29_g_i).store((t_262).clone());

pc = 98;
}
77 => {
t_219 = (v_24_g_av0).load();

t_220 = (v_26_g_bv0).load();

t_221 = (t_219 < t_220);
pc = if t_221 { 80 } else { 81 };
}
78 => {
pc = 79;
}
79 => {
t_224 = (v_8_g_minLen).load();

t_225 = (4i64);
t_226 = (t_224 > t_225);
pc = if t_226 { 83 } else { 84 };
}
80 => {
t_222 = (-1i64);
return t_222.clone();
}
81 => {
pc = 82;
}
82 => {
t_223 = (1i64);
return t_223.clone();
}
83 => {
t_227 = <crate::leaf_compare_types::Record_9>::default();

t_228 = { let receiver = (t_227).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_229 = (v_2_g_a).load();

t_230 = (v_8_g_minLen).load();

t_231 = (4i64);
t_232 = t_230.wrapping_sub(t_231);
t_233 = (v_8_g_minLen).load();

t_234 = (t_229).view(Some(i64::try_from(t_232.clone()).unwrap_or(-1)), Some(i64::try_from(t_233.clone()).unwrap_or(-1)), None);

t_235 = t_228.call_or((t_234.clone(),), crate::go_callable::nil_call);

v_27_g_av1 = crate::go_memory::Place::new(<u32>::default());

(v_27_g_av1).store((t_235).clone());

t_236 = <crate::leaf_compare_types::Record_9>::default();

t_237 = { let receiver = (t_236).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_238 = (v_3_g_b).load();

t_239 = (v_8_g_minLen).load();

t_240 = (4i64);
t_241 = t_239.wrapping_sub(t_240);
t_242 = (v_8_g_minLen).load();

t_243 = (t_238).view(Some(i64::try_from(t_241.clone()).unwrap_or(-1)), Some(i64::try_from(t_242.clone()).unwrap_or(-1)), None);

t_244 = t_237.call_or((t_243.clone(),), crate::go_callable::nil_call);

v_28_g_bv1 = crate::go_memory::Place::new(<u32>::default());

(v_28_g_bv1).store((t_244).clone());

t_245 = (v_27_g_av1).load();

t_246 = (v_28_g_bv1).load();

t_247 = (t_245 != t_246);
pc = if t_247 { 86 } else { 87 };
}
84 => {
pc = 85;
}
85 => {
t_253 = (v_5_g_la).load();

t_254 = (v_6_g_lb).load();

t_255 = (t_253 < t_254);
pc = if t_255 { 92 } else { 93 };
}
86 => {
t_248 = (v_27_g_av1).load();

t_249 = (v_28_g_bv1).load();

t_250 = (t_248 < t_249);
pc = if t_250 { 89 } else { 90 };
}
87 => {
pc = 88;
}
88 => {
pc = 85;
}
89 => {
t_251 = (-1i64);
return t_251.clone();
}
90 => {
pc = 91;
}
91 => {
t_252 = (1i64);
return t_252.clone();
}
92 => {
t_256 = (-1i64);
return t_256.clone();
}
93 => {
pc = 94;
}
94 => {
t_257 = (v_5_g_la).load();

t_258 = (v_6_g_lb).load();

t_259 = (t_257 > t_258);
pc = if t_259 { 95 } else { 96 };
}
95 => {
t_260 = (1i64);
return t_260.clone();
}
96 => {
pc = 97;
}
97 => {
t_261 = (0i64);
return t_261.clone();
}
98 => {
t_263 = (v_29_g_i).load();

t_264 = (v_8_g_minLen).load();

t_265 = (t_263 < t_264);
pc = if t_265 { 99 } else { 101 };
}
99 => {
t_266 = (v_2_g_a).load();

t_267 = (v_29_g_i).load();

t_268 = ((t_266).index_place(i64::try_from(t_267.clone()).unwrap_or(-1))).load();

t_269 = (v_3_g_b).load();

t_270 = (v_29_g_i).load();

t_271 = ((t_269).index_place(i64::try_from(t_270.clone()).unwrap_or(-1))).load();

t_272 = (t_268 != t_271);
pc = if t_272 { 102 } else { 103 };
}
100 => {
t_282 = (v_29_g_i).load();

v_29_g_i = crate::go_memory::Place::new(<i64>::default());

(v_29_g_i).store((t_282).clone());

t_283 = (v_29_g_i).load();

t_284 = (1i64);
t_285 = t_283.wrapping_add(t_284);
(v_29_g_i).store((t_285).clone());

pc = 98;
}
101 => {
t_286 = (v_5_g_la).load();

t_287 = (v_6_g_lb).load();

t_288 = (t_286 < t_287);
pc = if t_288 { 108 } else { 109 };
}
102 => {
t_273 = (v_2_g_a).load();

t_274 = (v_29_g_i).load();

t_275 = ((t_273).index_place(i64::try_from(t_274.clone()).unwrap_or(-1))).load();

t_276 = (v_3_g_b).load();

t_277 = (v_29_g_i).load();

t_278 = ((t_276).index_place(i64::try_from(t_277.clone()).unwrap_or(-1))).load();

t_279 = (t_275 < t_278);
pc = if t_279 { 105 } else { 106 };
}
103 => {
pc = 104;
}
104 => {
pc = 100;
}
105 => {
t_280 = (-1i64);
return t_280.clone();
}
106 => {
pc = 107;
}
107 => {
t_281 = (1i64);
return t_281.clone();
}
108 => {
t_289 = (-1i64);
return t_289.clone();
}
109 => {
pc = 110;
}
110 => {
t_290 = (v_5_g_la).load();

t_291 = (v_6_g_lb).load();

t_292 = (t_290 > t_291);
pc = if t_292 { 111 } else { 112 };
}
111 => {
t_293 = (1i64);
return t_293.clone();
}
112 => {
pc = 113;
}
113 => {
t_294 = (0i64);
return t_294.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
