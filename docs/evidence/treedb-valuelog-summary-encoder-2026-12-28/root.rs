pub fn s_1_g_encodeLeafValuePtrSummaryTo<Cut: crate::go_root_observation_abi::RootCuts>(mut v_2_g_dst: crate::go_memory::Slice<u8>, mut v_3_g_records: crate::go_memory::Slice<crate::go_memory_types::Record_5>) -> (crate::go_memory::Slice<u8>, bool) {
let mut v_2_g_dst = crate::go_memory::Place::new(v_2_g_dst);
let mut v_3_g_records = crate::go_memory::Place::new(v_3_g_records);
let mut v_4_g_: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_5_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_12_g_tmp_12: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_13_g_entries: crate::go_memory::Place<crate::go_memory::Slice<crate::go_memory_types::Record_20>> = crate::go_memory::Place::new(<crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default());
let mut v_7_g_distinctFiles: crate::go_memory::Place<crate::go_memory::Slice<u32>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u32>>::default());
let mut v_14_g_totalPtrs: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_15_g_expanded: crate::go_memory::Place<crate::go_memory::Array<u8, 4096>> = crate::go_memory::Place::new(<crate::go_memory::Array<u8, 4096>>::default());
let mut v_16_g_tmp_16: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_17_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_18_g_val: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_20_g_leafBytes: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_22_g_dec: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_23_g_decoded: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_24_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_26_g_tmp_26: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_27_g_tmp_27: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_28_g_n: crate::go_memory::Place<crate::go_memory_types::Record_26> = crate::go_memory::Place::new(<crate::go_memory_types::Record_26>::default());
let mut v_6_g_leafPtrs: crate::go_memory::Place<crate::go_memory::Slice<crate::go_memory_types::Record_10>> = crate::go_memory::Place::new(<crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default());
let mut v_31_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_34_g_tmp_34: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_37_g_tmp_37: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_38_g_need: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_43_g_off: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_44_g_id: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_46_g_e: crate::go_memory::Place<crate::go_memory_types::Record_20> = crate::go_memory::Place::new(<crate::go_memory_types::Record_20>::default());
let mut v_47_g_ptr: crate::go_memory::Place<crate::go_memory_types::Record_10> = crate::go_memory::Place::new(<crate::go_memory_types::Record_10>::default());
let mut v_48_g_fileIdx: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_49_g_ok: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_51_g_tmp_51: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_53_g_sum: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<crate::go_memory_types::Record_5> = <crate::go_memory::Slice<crate::go_memory_types::Record_5>>::default();
let mut t_2: i64 = 0;
let mut t_3: i64 = 0;
let mut t_4: bool = false;
let mut t_5: bool = false;
let mut t_6: crate::go_memory::Slice<crate::go_memory_types::Record_5> = <crate::go_memory::Slice<crate::go_memory_types::Record_5>>::default();
let mut t_7: i64 = 0;
let mut t_8: i64 = 0;
let mut t_9: bool = false;
let mut t_10: bool = false;
let mut t_11: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_12: bool = false;
let mut t_13: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_14: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_15: i64 = 0;
let mut t_16: crate::go_memory::Array<u8, 4096> = <crate::go_memory::Array<u8, 4096>>::default();
let mut t_17: crate::go_memory::Slice<crate::go_memory_types::Record_5> = <crate::go_memory::Slice<crate::go_memory_types::Record_5>>::default();
let mut t_18: i64 = 0;
let mut t_19: i64 = 0;
let mut t_20: i64 = 0;
let mut t_21: i64 = 0;
let mut t_22: bool = false;
let mut t_23: crate::go_memory::Slice<crate::go_memory_types::Record_5> = <crate::go_memory::Slice<crate::go_memory_types::Record_5>>::default();
let mut t_24: i64 = 0;
let mut t_25: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_26: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_27: bool = false;
let mut t_28: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_29: bool = false;
let mut t_30: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_31: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_32: bool = false;
let mut t_33: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_34: i64 = 0;
let mut t_35: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_36: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_37: bool = false;
let mut t_38: bool = false;
let mut t_39: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_40: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_41: bool = false;
let mut t_42: bool = false;
let mut t_43: bool = false;
let mut t_44: bool = false;
let mut t_45: bool = false;
let mut t_46: bool = false;
let mut t_47: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_48: i64 = 0;
let mut t_49: i64 = 0;
let mut t_50: bool = false;
let mut t_51: bool = false;
let mut t_52: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_53: bool = false;
let mut t_54: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_55: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_56: i64 = 0;
let mut t_57: i64 = 0;
let mut t_58: bool = false;
let mut t_59: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_60: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_61: bool = false;
let mut t_62: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_63: crate::go_memory_types::Record_26 = <crate::go_memory_types::Record_26>::default();
let mut t_64: crate::go_memory::Ptr<crate::go_memory_types::Record_26> = <crate::go_memory::Ptr<crate::go_memory_types::Record_26>>::default();
let mut t_65: crate::go_callable::Func<(), u16> = crate::go_callable::Func::default();
let mut t_66: u16 = <u16>::default();
let mut t_67: u16 = <u16>::default();
let mut t_68: bool = false;
let mut t_69: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_70: bool = false;
let mut t_71: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_72: crate::go_memory::Ptr<crate::go_memory_types::Record_26> = <crate::go_memory::Ptr<crate::go_memory_types::Record_26>>::default();
let mut t_73: crate::go_callable::Func<(crate::go_callable::Func<(crate::go_memory_types::Record_10,), crate::go_interface::InterfaceValue>,), crate::go_interface::InterfaceValue> = crate::go_callable::Func::default();
let mut t_74: crate::go_callable::Func<(crate::go_memory_types::Record_10,), crate::go_interface::InterfaceValue> = crate::go_callable::Func::default();
let mut t_75: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_76: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_77: bool = false;
let mut t_78: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_79: bool = false;
let mut t_80: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_81: i64 = 0;
let mut t_82: i64 = 0;
let mut t_83: bool = false;
let mut t_84: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_85: i64 = 0;
let mut t_86: i64 = 0;
let mut t_87: bool = false;
let mut t_88: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_89: bool = false;
let mut t_90: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_91: i64 = 0;
let mut t_92: u8 = 0;
let mut t_93: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_94: crate::go_memory_types::Record_20 = <crate::go_memory_types::Record_20>::default();
let mut t_95: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_96: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_97: i64 = 0;
let mut t_98: i64 = 0;
let mut t_99: i64 = 0;
let mut t_100: i64 = 0;
let mut t_101: i64 = 0;
let mut t_102: i64 = 0;
let mut t_103: i64 = 0;
let mut t_104: i64 = 0;
let mut t_105: bool = false;
let mut t_106: bool = false;
let mut t_107: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_108: i64 = 0;
let mut t_109: i64 = 0;
let mut t_110: bool = false;
let mut t_111: bool = false;
let mut t_112: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_113: bool = false;
let mut t_114: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_115: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_116: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_117: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_118: i64 = 0;
let mut t_119: i64 = 0;
let mut t_120: bool = false;
let mut t_121: bool = false;
let mut t_122: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_123: i64 = 0;
let mut t_124: i64 = 0;
let mut t_125: bool = false;
let mut t_126: bool = false;
let mut t_127: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_128: bool = false;
let mut t_129: i64 = 0;
let mut t_130: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_131: i64 = 0;
let mut t_132: i64 = 0;
let mut t_133: i64 = 0;
let mut t_134: i64 = 0;
let mut t_135: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_136: i64 = 0;
let mut t_137: i64 = 0;
let mut t_138: i64 = 0;
let mut t_139: i64 = 0;
let mut t_140: i64 = 0;
let mut t_141: i64 = 0;
let mut t_142: i64 = 0;
let mut t_143: i64 = 0;
let mut t_144: i64 = 0;
let mut t_145: i64 = 0;
let mut t_146: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_147: i64 = 0;
let mut t_148: i64 = 0;
let mut t_149: bool = false;
let mut t_150: i64 = 0;
let mut t_151: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_152: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_153: i64 = 0;
let mut t_154: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_155: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_156: i64 = 0;
let mut t_157: u8 = 0;
let mut t_158: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_159: i64 = 0;
let mut t_160: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_161: i64 = 0;
let mut t_162: u8 = 0;
let mut t_163: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_164: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u16), ()> = crate::go_callable::Func::default();
let mut t_165: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_166: i64 = 0;
let mut t_167: i64 = 0;
let mut t_168: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_169: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_170: i64 = 0;
let mut t_171: u16 = 0;
let mut t_172: i64 = 0;
let mut t_173: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_174: crate::go_memory::SliceRange<u32> = <crate::go_memory::SliceRange<u32>>::default();
let mut t_175: bool = false;
let mut t_176: i64 = 0;
let mut t_177: u32 = 0;
let mut t_178: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_179: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u32), ()> = crate::go_callable::Func::default();
let mut t_180: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_181: i64 = 0;
let mut t_182: i64 = 0;
let mut t_183: i64 = 0;
let mut t_184: i64 = 0;
let mut t_185: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_186: u32 = 0;
let mut t_187: i64 = 0;
let mut t_188: i64 = 0;
let mut t_189: i64 = 0;
let mut t_190: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_191: crate::go_memory::SliceRange<crate::go_memory_types::Record_20> = <crate::go_memory::SliceRange<crate::go_memory_types::Record_20>>::default();
let mut t_192: bool = false;
let mut t_193: i64 = 0;
let mut t_194: crate::go_memory_types::Record_20 = <crate::go_memory_types::Record_20>::default();
let mut t_195: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_196: i64 = 0;
let mut t_197: u8 = 0;
let mut t_198: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_199: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u16), ()> = crate::go_callable::Func::default();
let mut t_200: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_201: i64 = 0;
let mut t_202: i64 = 0;
let mut t_203: i64 = 0;
let mut t_204: i64 = 0;
let mut t_205: i64 = 0;
let mut t_206: i64 = 0;
let mut t_207: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_208: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_209: i64 = 0;
let mut t_210: u16 = 0;
let mut t_211: i64 = 0;
let mut t_212: i64 = 0;
let mut t_213: i64 = 0;
let mut t_214: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_215: crate::go_memory::SliceRange<crate::go_memory_types::Record_10> = <crate::go_memory::SliceRange<crate::go_memory_types::Record_10>>::default();
let mut t_216: bool = false;
let mut t_217: i64 = 0;
let mut t_218: crate::go_memory_types::Record_10 = <crate::go_memory_types::Record_10>::default();
let mut t_219: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_220: u32 = 0;
let mut t_221: i64 = 0;
let mut t_222: bool = false;
let mut t_223: bool = false;
let mut t_224: bool = false;
let mut t_225: bool = false;
let mut t_226: i64 = 0;
let mut t_227: i64 = 0;
let mut t_228: bool = false;
let mut t_229: bool = false;
let mut t_230: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_231: bool = false;
let mut t_232: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_233: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u16), ()> = crate::go_callable::Func::default();
let mut t_234: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_235: i64 = 0;
let mut t_236: i64 = 0;
let mut t_237: i64 = 0;
let mut t_238: i64 = 0;
let mut t_239: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_240: i64 = 0;
let mut t_241: u16 = 0;
let mut t_242: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_243: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u64), ()> = crate::go_callable::Func::default();
let mut t_244: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_245: i64 = 0;
let mut t_246: i64 = 0;
let mut t_247: i64 = 0;
let mut t_248: i64 = 0;
let mut t_249: i64 = 0;
let mut t_250: i64 = 0;
let mut t_251: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_252: u64 = 0;
let mut t_253: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_254: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u32), ()> = crate::go_callable::Func::default();
let mut t_255: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_256: i64 = 0;
let mut t_257: i64 = 0;
let mut t_258: i64 = 0;
let mut t_259: i64 = 0;
let mut t_260: i64 = 0;
let mut t_261: i64 = 0;
let mut t_262: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_263: u32 = 0;
let mut t_264: i64 = 0;
let mut t_265: i64 = 0;
let mut t_266: i64 = 0;
let mut t_267: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_268: i64 = 0;
let mut t_269: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_270: u32 = 0;
let mut t_271: crate::go_memory_types::Record_42 = <crate::go_memory_types::Record_42>::default();
let mut t_272: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u32), ()> = crate::go_callable::Func::default();
let mut t_273: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_274: i64 = 0;
let mut t_275: i64 = 0;
let mut t_276: i64 = 0;
let mut t_277: i64 = 0;
let mut t_278: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_279: u32 = 0;
let mut t_280: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_281: bool = false;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_3_g_records).load();

t_2 = (t_1).len();

t_3 = (0i64);
t_4 = (t_2 == t_3);
v_12_g_tmp_12 = crate::go_memory::Place::new(<bool>::default());

t_5 = false;
(v_12_g_tmp_12).store((t_5).clone());

pc = if t_4 { 3 } else { 2 };
}
2 => {
t_6 = (v_3_g_records).load();

t_7 = (t_6).len();

t_8 = (255i64);
t_9 = (t_7 > t_8);
(v_12_g_tmp_12).store((t_9).clone());

pc = 4;
}
3 => {
(v_12_g_tmp_12).store((t_4).clone());

pc = 4;
}
4 => {
t_10 = (v_12_g_tmp_12).load();

pc = if t_10 { 5 } else { 6 };
}
5 => {
t_11 = <crate::go_memory::Slice<u8>>::default();
t_12 = false;
return (t_11.clone(), t_12.clone());
}
6 => {
pc = 7;
}
7 => {
v_13_g_entries = crate::go_memory::Place::new(<crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default());

t_13 = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
(v_13_g_entries).store((t_13).clone());

v_7_g_distinctFiles = crate::go_memory::Place::new(<crate::go_memory::Slice<u32>>::default());

t_14 = <crate::go_memory::Slice<u32>>::default();
(v_7_g_distinctFiles).store((t_14).clone());

v_14_g_totalPtrs = crate::go_memory::Place::new(<i64>::default());

t_15 = 0;
(v_14_g_totalPtrs).store((t_15).clone());

v_15_g_expanded = crate::go_memory::Place::new(<crate::go_memory::Array<u8, 4096>>::default());

t_16 = <crate::go_memory::Array<u8, 4096>>::default();
(v_15_g_expanded).store((t_16).clone());

t_17 = (v_3_g_records).load();

t_18 = (t_17).len();

v_16_g_tmp_16 = crate::go_memory::Place::new(<i64>::default());

t_19 = 0;
(v_16_g_tmp_16).store((t_19).clone());

t_20 = (0i64);
(v_16_g_tmp_16).store((t_20).clone());

pc = 8;
}
8 => {
t_21 = (v_16_g_tmp_16).load();

t_22 = (t_21 < t_18);
pc = if t_22 { 9 } else { 11 };
}
9 => {
v_17_g_i = crate::go_memory::Place::new(<i64>::default());

(v_17_g_i).store((t_21).clone());

t_23 = (v_3_g_records).load();

t_24 = (v_17_g_i).load();

t_25 = (((t_23).index_place(i64::try_from(t_24.clone()).unwrap_or(-1))).field(1, |v| &v.f_1_g_Value, |v| &mut v.f_1_g_Value)).load();

v_18_g_val = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_18_g_val).store((t_25).clone());

t_26 = (v_18_g_val).load();

t_27 = Cut::cut_g_IsEncodedPayload_7dcff9bb18a4425d(t_26.clone());

pc = if t_27 { 12 } else { 13 };
}
10 => {
t_100 = (v_16_g_tmp_16).load();

t_101 = (1i64);
t_102 = t_100.wrapping_add(t_101);
(v_16_g_tmp_16).store((t_102).clone());

pc = 8;
}
11 => {
t_103 = (v_14_g_totalPtrs).load();

t_104 = (0i64);
t_105 = (t_103 == t_104);
v_34_g_tmp_34 = crate::go_memory::Place::new(<bool>::default());

t_106 = false;
(v_34_g_tmp_34).store((t_106).clone());

pc = if t_105 { 43 } else { 42 };
}
12 => {
t_28 = <crate::go_memory::Slice<u8>>::default();
t_29 = false;
return (t_28.clone(), t_29.clone());
}
13 => {
pc = 14;
}
14 => {
v_20_g_leafBytes = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_30 = <crate::go_memory::Slice<u8>>::default();
(v_20_g_leafBytes).store((t_30).clone());

t_31 = (v_18_g_val).load();

t_32 = Cut::cut_g_HasCompactLeafLogPayload_af2b0eb2cabcf8d0(t_31.clone());

pc = if t_32 { 15 } else { 16 };
}
15 => {
t_33 = (v_18_g_val).load();

t_34 = (0i64);
t_35 = crate::go_memory::Slice::from_array(&(v_15_g_expanded), None, Some(i64::try_from(t_34.clone()).unwrap_or(-1)), None);

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2, _g_call_result_3) = Cut::cut_g_decodeCompactLeafLogPayloadTo_e3812f8ae2319575(t_33.clone(), t_35.clone());
t_36 = _g_call_result_0;
t_37 = _g_call_result_1;
t_38 = _g_call_result_2;
t_39 = _g_call_result_3;
}

v_22_g_dec = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

v_23_g_decoded = crate::go_memory::Place::new(<bool>::default());

v_24_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

(v_22_g_dec).store((t_36).clone());

(v_23_g_decoded).store((t_38).clone());

(v_24_g_err).store((t_39).clone());

t_40 = (v_24_g_err).load();

t_41 = !((t_40).is_nil());
v_26_g_tmp_26 = crate::go_memory::Place::new(<bool>::default());

t_42 = false;
(v_26_g_tmp_26).store((t_42).clone());

pc = if t_41 { 19 } else { 18 };
}
16 => {
t_55 = (v_18_g_val).load();

t_56 = (t_55).len();

t_57 = (4096i64);
t_58 = (t_56 == t_57);
pc = if t_58 { 27 } else { 28 };
}
17 => {
t_62 = (v_20_g_leafBytes).load();

t_63 = Cut::cut_g_NewNodeView_4d4cb74db4a0379e(t_62.clone());

v_28_g_n = crate::go_memory::Place::new(<crate::go_memory_types::Record_26>::default());

(v_28_g_n).store((t_63).clone());

t_64 = (v_28_g_n).address();

t_65 = { let _g_receiver = t_64.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Type_218d296b886d1090(_g_receiver.clone())) };

t_66 = t_65.call_or((), crate::go_callable::nil_call);

t_67 = (4u16);
t_68 = (t_66 != t_67);
pc = if t_68 { 30 } else { 31 };
}
18 => {
t_43 = (v_23_g_decoded).load();

t_44 = !t_43;
(v_26_g_tmp_26).store((t_44).clone());

pc = 20;
}
19 => {
(v_26_g_tmp_26).store((t_41).clone());

pc = 20;
}
20 => {
t_45 = (v_26_g_tmp_26).load();

v_27_g_tmp_27 = crate::go_memory::Place::new(<bool>::default());

t_46 = false;
(v_27_g_tmp_27).store((t_46).clone());

pc = if t_45 { 22 } else { 21 };
}
21 => {
t_47 = (v_22_g_dec).load();

t_48 = (t_47).len();

t_49 = (4096i64);
t_50 = (t_48 != t_49);
(v_27_g_tmp_27).store((t_50).clone());

pc = 23;
}
22 => {
(v_27_g_tmp_27).store((t_45).clone());

pc = 23;
}
23 => {
t_51 = (v_27_g_tmp_27).load();

pc = if t_51 { 24 } else { 25 };
}
24 => {
t_52 = <crate::go_memory::Slice<u8>>::default();
t_53 = false;
return (t_52.clone(), t_53.clone());
}
25 => {
pc = 26;
}
26 => {
t_54 = (v_22_g_dec).load();

(v_20_g_leafBytes).store((t_54).clone());

pc = 17;
}
27 => {
t_59 = (v_18_g_val).load();

(v_20_g_leafBytes).store((t_59).clone());

pc = 29;
}
28 => {
t_60 = <crate::go_memory::Slice<u8>>::default();
t_61 = false;
return (t_60.clone(), t_61.clone());
}
29 => {
pc = 17;
}
30 => {
t_69 = <crate::go_memory::Slice<u8>>::default();
t_70 = false;
return (t_69.clone(), t_70.clone());
}
31 => {
pc = 32;
}
32 => {
v_6_g_leafPtrs = crate::go_memory::Place::new(<crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default());

t_71 = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
(v_6_g_leafPtrs).store((t_71).clone());

t_72 = (v_28_g_n).address();

t_73 = { let _g_receiver = t_72.clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (crate::go_callable::Func<(crate::go_memory_types::Record_10,), crate::go_interface::InterfaceValue>,)| Cut::cut_g_ForEachLeafValuePtr_3b7016c9cf000472(_g_receiver.clone(), _g_arg_0)) };

t_74 = { let _g_capture_0: crate::go_memory::Place<crate::go_memory::Slice<crate::go_memory_types::Record_10>> = (v_6_g_leafPtrs).clone(); let _g_capture_1: crate::go_memory::Place<crate::go_memory::Slice<u32>> = (v_7_g_distinctFiles).clone(); crate::go_callable::Func::new(move |(_g_arg_0,): (crate::go_memory_types::Record_10,)| crate::ir_pkg_1_g_valuelog::s_8_g_closure_1::<Cut>(_g_capture_0.clone(), _g_capture_1.clone(), _g_arg_0)) };

t_75 = t_73.call_or((t_74.clone(),), crate::go_callable::nil_call);

v_31_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

(v_31_g_err).store((t_75).clone());

t_76 = (v_31_g_err).load();

t_77 = !((t_76).is_nil());
pc = if t_77 { 33 } else { 34 };
}
33 => {
t_78 = <crate::go_memory::Slice<u8>>::default();
t_79 = false;
return (t_78.clone(), t_79.clone());
}
34 => {
pc = 35;
}
35 => {
t_80 = (v_6_g_leafPtrs).load();

t_81 = (t_80).len();

t_82 = (0i64);
t_83 = (t_81 == t_82);
pc = if t_83 { 36 } else { 37 };
}
36 => {
pc = 10;
}
37 => {
pc = 38;
}
38 => {
t_84 = (v_6_g_leafPtrs).load();

t_85 = (t_84).len();

t_86 = (65535i64);
t_87 = (t_85 > t_86);
pc = if t_87 { 39 } else { 40 };
}
39 => {
t_88 = <crate::go_memory::Slice<u8>>::default();
t_89 = false;
return (t_88.clone(), t_89.clone());
}
40 => {
pc = 41;
}
41 => {
t_90 = (v_13_g_entries).load();

t_91 = (v_17_g_i).load();

t_92 = (t_91 as u8);
t_93 = (v_6_g_leafPtrs).load();

t_94 = { let mut __rg_composite: crate::go_memory_types::Record_20 = Default::default(); __rg_composite.f_0_g_subIndex = (t_92).clone(); __rg_composite.f_1_g_ptrs = (t_93).clone(); __rg_composite };

t_95 = (t_90).clone().append_values(vec![(t_94).clone()], |old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 32, true, &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]));

(v_13_g_entries).store((t_95).clone());

t_96 = (v_6_g_leafPtrs).load();

t_97 = (t_96).len();

t_98 = (v_14_g_totalPtrs).load();

t_99 = t_98.wrapping_add(t_97);
(v_14_g_totalPtrs).store((t_99).clone());

pc = 10;
}
42 => {
t_107 = (v_13_g_entries).load();

t_108 = (t_107).len();

t_109 = (0i64);
t_110 = (t_108 == t_109);
(v_34_g_tmp_34).store((t_110).clone());

pc = 44;
}
43 => {
(v_34_g_tmp_34).store((t_105).clone());

pc = 44;
}
44 => {
t_111 = (v_34_g_tmp_34).load();

pc = if t_111 { 45 } else { 46 };
}
45 => {
t_112 = <crate::go_memory::Slice<u8>>::default();
t_113 = false;
return (t_112.clone(), t_113.clone());
}
46 => {
pc = 47;
}
47 => {
t_114 = (v_7_g_distinctFiles).load();

let _ = { let _g_scalar_sort_view = (t_114).clone(); let _g_scalar_sort_n = _g_scalar_sort_view.len(); let mut _g_scalar_sort_values = ::std::vec::Vec::new(); let mut _g_scalar_sort_i: i64 = 0; while _g_scalar_sort_i < _g_scalar_sort_n { _g_scalar_sort_values.push(_g_scalar_sort_view.get(_g_scalar_sort_i)); _g_scalar_sort_i += 1; } _g_scalar_sort_values.sort_unstable(); _g_scalar_sort_i = 0; for _g_scalar_sort_value in _g_scalar_sort_values { _g_scalar_sort_view.set(_g_scalar_sort_i, _g_scalar_sort_value); _g_scalar_sort_i += 1; } };

t_115 = (v_7_g_distinctFiles).load();

t_116 = { let _g_compact_view = (t_115).clone(); let _g_compact_n = _g_compact_view.len(); let mut _g_compact_kept: i64 = 1; if _g_compact_n < 2 { _g_compact_view } else { while _g_compact_kept < _g_compact_n { if _g_compact_view.get(_g_compact_kept) == _g_compact_view.get(_g_compact_kept - 1) { break; } _g_compact_kept += 1; } if _g_compact_kept == _g_compact_n { _g_compact_view } else { let mut _g_compact_read = _g_compact_kept + 1; while _g_compact_read < _g_compact_n { let _g_compact_value = _g_compact_view.get(_g_compact_read); if _g_compact_value != _g_compact_view.get(_g_compact_read - 1) { _g_compact_view.set(_g_compact_kept, _g_compact_value); _g_compact_kept += 1; } _g_compact_read += 1; } let mut _g_compact_clear = _g_compact_kept; while _g_compact_clear < _g_compact_n { _g_compact_view.set(_g_compact_clear, 0); _g_compact_clear += 1; } _g_compact_view.view(None, Some(_g_compact_kept), None) } } };

(v_7_g_distinctFiles).store((t_116).clone());

t_117 = (v_7_g_distinctFiles).load();

t_118 = (t_117).len();

t_119 = (0i64);
t_120 = (t_118 == t_119);
v_37_g_tmp_37 = crate::go_memory::Place::new(<bool>::default());

t_121 = false;
(v_37_g_tmp_37).store((t_121).clone());

pc = if t_120 { 49 } else { 48 };
}
48 => {
t_122 = (v_7_g_distinctFiles).load();

t_123 = (t_122).len();

t_124 = (65535i64);
t_125 = (t_123 > t_124);
(v_37_g_tmp_37).store((t_125).clone());

pc = 50;
}
49 => {
(v_37_g_tmp_37).store((t_120).clone());

pc = 50;
}
50 => {
t_126 = (v_37_g_tmp_37).load();

pc = if t_126 { 51 } else { 52 };
}
51 => {
t_127 = <crate::go_memory::Slice<u8>>::default();
t_128 = false;
return (t_127.clone(), t_128.clone());
}
52 => {
pc = 53;
}
53 => {
t_129 = (4i64);
t_130 = (v_7_g_distinctFiles).load();

t_131 = (t_130).len();

t_132 = (4i64);
t_133 = t_131.wrapping_mul(t_132);
t_134 = t_129.wrapping_add(t_133);
t_135 = (v_13_g_entries).load();

t_136 = (t_135).len();

t_137 = (3i64);
t_138 = t_136.wrapping_mul(t_137);
t_139 = t_134.wrapping_add(t_138);
t_140 = (v_14_g_totalPtrs).load();

t_141 = (14i64);
t_142 = t_140.wrapping_mul(t_141);
t_143 = t_139.wrapping_add(t_142);
t_144 = (4i64);
t_145 = t_143.wrapping_add(t_144);
v_38_g_need = crate::go_memory::Place::new(<i64>::default());

(v_38_g_need).store((t_145).clone());

t_146 = (v_2_g_dst).load();

t_147 = (t_146).cap();

t_148 = (v_38_g_need).load();

t_149 = (t_147 < t_148);
pc = if t_149 { 54 } else { 55 };
}
54 => {
t_150 = (v_38_g_need).load();

t_151 = crate::go_memory::Slice::make(i64::try_from(t_150.clone()).unwrap_or(-1), i64::try_from(t_150.clone()).unwrap_or(-1));

(v_2_g_dst).store((t_151).clone());

pc = 56;
}
55 => {
t_152 = (v_2_g_dst).load();

t_153 = (v_38_g_need).load();

t_154 = (t_152).view(None, Some(i64::try_from(t_153.clone()).unwrap_or(-1)), None);

(v_2_g_dst).store((t_154).clone());

pc = 56;
}
56 => {
t_155 = (v_2_g_dst).load();

t_156 = (0i64);
t_157 = (1u8);
((t_155).index_place(i64::try_from(t_156.clone()).unwrap_or(-1))).store((t_157).clone());

t_158 = (v_2_g_dst).load();

t_159 = (1i64);
t_160 = (v_13_g_entries).load();

t_161 = (t_160).len();

t_162 = (t_161 as u8);
((t_158).index_place(i64::try_from(t_159.clone()).unwrap_or(-1))).store((t_162).clone());

t_163 = <crate::go_memory_types::Record_42>::default();

t_164 = { let receiver = (t_163).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u16,),()>::new(move |args: (crate::go_memory::Slice<u8>, u16,)| -> () { let _ = &receiver; let _ = args.0.get(1); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_165 = (v_2_g_dst).load();

t_166 = (2i64);
t_167 = (4i64);
t_168 = (t_165).view(Some(i64::try_from(t_166.clone()).unwrap_or(-1)), Some(i64::try_from(t_167.clone()).unwrap_or(-1)), None);

t_169 = (v_7_g_distinctFiles).load();

t_170 = (t_169).len();

t_171 = (t_170 as u16);
let _ = t_164.call_or((t_168.clone(), t_171.clone()), crate::go_callable::nil_call);

t_172 = (4i64);
v_43_g_off = crate::go_memory::Place::new(<i64>::default());

(v_43_g_off).store((t_172).clone());

t_173 = (v_7_g_distinctFiles).load();

t_174 = (t_173).range();

pc = 57;
}
57 => {
match (t_174).next() { Some((key, value)) => { t_175 = true; t_176 = key; t_177 = value; }, None => { t_175 = false; } }

pc = if t_175 { 58 } else { 59 };
}
58 => {
v_44_g_id = crate::go_memory::Place::new(<u32>::default());

(v_44_g_id).store((t_177).clone());

t_178 = <crate::go_memory_types::Record_42>::default();

t_179 = { let receiver = (t_178).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u32,),()>::new(move |args: (crate::go_memory::Slice<u8>, u32,)| -> () { let _ = &receiver; let _ = args.0.get(3); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_180 = (v_2_g_dst).load();

t_181 = (v_43_g_off).load();

t_182 = (v_43_g_off).load();

t_183 = (4i64);
t_184 = t_182.wrapping_add(t_183);
t_185 = (t_180).view(Some(i64::try_from(t_181.clone()).unwrap_or(-1)), Some(i64::try_from(t_184.clone()).unwrap_or(-1)), None);

t_186 = (v_44_g_id).load();

let _ = t_179.call_or((t_185.clone(), t_186.clone()), crate::go_callable::nil_call);

t_187 = (4i64);
t_188 = (v_43_g_off).load();

t_189 = t_188.wrapping_add(t_187);
(v_43_g_off).store((t_189).clone());

pc = 57;
}
59 => {
t_190 = (v_13_g_entries).load();

t_191 = (t_190).range();

pc = 60;
}
60 => {
match (t_191).next() { Some((key, value)) => { t_192 = true; t_193 = key; t_194 = value; }, None => { t_192 = false; } }

pc = if t_192 { 61 } else { 62 };
}
61 => {
v_46_g_e = crate::go_memory::Place::new(<crate::go_memory_types::Record_20>::default());

(v_46_g_e).store((t_194).clone());

t_195 = (v_2_g_dst).load();

t_196 = (v_43_g_off).load();

t_197 = ((v_46_g_e).field(0, |v| &v.f_0_g_subIndex, |v| &mut v.f_0_g_subIndex)).load();

((t_195).index_place(i64::try_from(t_196.clone()).unwrap_or(-1))).store((t_197).clone());

t_198 = <crate::go_memory_types::Record_42>::default();

t_199 = { let receiver = (t_198).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u16,),()>::new(move |args: (crate::go_memory::Slice<u8>, u16,)| -> () { let _ = &receiver; let _ = args.0.get(1); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_200 = (v_2_g_dst).load();

t_201 = (v_43_g_off).load();

t_202 = (1i64);
t_203 = t_201.wrapping_add(t_202);
t_204 = (v_43_g_off).load();

t_205 = (3i64);
t_206 = t_204.wrapping_add(t_205);
t_207 = (t_200).view(Some(i64::try_from(t_203.clone()).unwrap_or(-1)), Some(i64::try_from(t_206.clone()).unwrap_or(-1)), None);

t_208 = ((v_46_g_e).field(1, |v| &v.f_1_g_ptrs, |v| &mut v.f_1_g_ptrs)).load();

t_209 = (t_208).len();

t_210 = (t_209 as u16);
let _ = t_199.call_or((t_207.clone(), t_210.clone()), crate::go_callable::nil_call);

t_211 = (3i64);
t_212 = (v_43_g_off).load();

t_213 = t_212.wrapping_add(t_211);
(v_43_g_off).store((t_213).clone());

t_214 = ((v_46_g_e).field(1, |v| &v.f_1_g_ptrs, |v| &mut v.f_1_g_ptrs)).load();

t_215 = (t_214).range();

pc = 63;
}
62 => {
t_267 = (v_2_g_dst).load();

t_268 = (v_43_g_off).load();

t_269 = (t_267).view(None, Some(i64::try_from(t_268.clone()).unwrap_or(-1)), None);

t_270 = Cut::cut_g_Checksum_cc3471f5aee664c0(t_269.clone());

v_53_g_sum = crate::go_memory::Place::new(<u32>::default());

(v_53_g_sum).store((t_270).clone());

t_271 = <crate::go_memory_types::Record_42>::default();

t_272 = { let receiver = (t_271).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u32,),()>::new(move |args: (crate::go_memory::Slice<u8>, u32,)| -> () { let _ = &receiver; let _ = args.0.get(3); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_273 = (v_2_g_dst).load();

t_274 = (v_43_g_off).load();

t_275 = (v_43_g_off).load();

t_276 = (4i64);
t_277 = t_275.wrapping_add(t_276);
t_278 = (t_273).view(Some(i64::try_from(t_274.clone()).unwrap_or(-1)), Some(i64::try_from(t_277.clone()).unwrap_or(-1)), None);

t_279 = (v_53_g_sum).load();

let _ = t_272.call_or((t_278.clone(), t_279.clone()), crate::go_callable::nil_call);

t_280 = (v_2_g_dst).load();

t_281 = true;
return (t_280.clone(), t_281.clone());
}
63 => {
match (t_215).next() { Some((key, value)) => { t_216 = true; t_217 = key; t_218 = value; }, None => { t_216 = false; } }

pc = if t_216 { 64 } else { 65 };
}
64 => {
v_47_g_ptr = crate::go_memory::Place::new(<crate::go_memory_types::Record_10>::default());

(v_47_g_ptr).store((t_218).clone());

t_219 = (v_7_g_distinctFiles).load();

t_220 = ((v_47_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();

{ let (_g_call_result_0, _g_call_result_1) = { let _g_search_slice = (t_219).clone(); let _g_search_target = (t_220).clone(); let _g_search_n = _g_search_slice.len(); let mut _g_search_lo: i64 = 0; let mut _g_search_hi = _g_search_n; while _g_search_lo < _g_search_hi { let _g_search_h = _g_search_lo + (_g_search_hi - _g_search_lo) / 2; if { let _g_order_left = (_g_search_slice.get(_g_search_h)); let _g_order_right = (_g_search_target.clone()); let _g_order_value: i64 = match _g_order_left.cmp(&_g_order_right) { ::std::cmp::Ordering::Less => -1, ::std::cmp::Ordering::Equal => 0, ::std::cmp::Ordering::Greater => 1 }; _g_order_value < 0 } { _g_search_lo = _g_search_h + 1; } else { _g_search_hi = _g_search_h; } } (_g_search_lo, _g_search_lo < _g_search_n && (_g_search_slice.get(_g_search_lo) == _g_search_target)) };
t_221 = _g_call_result_0;
t_222 = _g_call_result_1;
}

v_48_g_fileIdx = crate::go_memory::Place::new(<i64>::default());

v_49_g_ok = crate::go_memory::Place::new(<bool>::default());

(v_48_g_fileIdx).store((t_221).clone());

(v_49_g_ok).store((t_222).clone());

t_223 = (v_49_g_ok).load();

t_224 = !t_223;
v_51_g_tmp_51 = crate::go_memory::Place::new(<bool>::default());

t_225 = false;
(v_51_g_tmp_51).store((t_225).clone());

pc = if t_224 { 67 } else { 66 };
}
65 => {
pc = 60;
}
66 => {
t_226 = (v_48_g_fileIdx).load();

t_227 = (65535i64);
t_228 = (t_226 > t_227);
(v_51_g_tmp_51).store((t_228).clone());

pc = 68;
}
67 => {
(v_51_g_tmp_51).store((t_224).clone());

pc = 68;
}
68 => {
t_229 = (v_51_g_tmp_51).load();

pc = if t_229 { 69 } else { 70 };
}
69 => {
t_230 = <crate::go_memory::Slice<u8>>::default();
t_231 = false;
return (t_230.clone(), t_231.clone());
}
70 => {
pc = 71;
}
71 => {
t_232 = <crate::go_memory_types::Record_42>::default();

t_233 = { let receiver = (t_232).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u16,),()>::new(move |args: (crate::go_memory::Slice<u8>, u16,)| -> () { let _ = &receiver; let _ = args.0.get(1); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_234 = (v_2_g_dst).load();

t_235 = (v_43_g_off).load();

t_236 = (v_43_g_off).load();

t_237 = (2i64);
t_238 = t_236.wrapping_add(t_237);
t_239 = (t_234).view(Some(i64::try_from(t_235.clone()).unwrap_or(-1)), Some(i64::try_from(t_238.clone()).unwrap_or(-1)), None);

t_240 = (v_48_g_fileIdx).load();

t_241 = (t_240 as u16);
let _ = t_233.call_or((t_239.clone(), t_241.clone()), crate::go_callable::nil_call);

t_242 = <crate::go_memory_types::Record_42>::default();

t_243 = { let receiver = (t_242).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u64,),()>::new(move |args: (crate::go_memory::Slice<u8>, u64,)| -> () { let _ = &receiver; let _ = args.0.get(7); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_244 = (v_2_g_dst).load();

t_245 = (v_43_g_off).load();

t_246 = (2i64);
t_247 = t_245.wrapping_add(t_246);
t_248 = (v_43_g_off).load();

t_249 = (10i64);
t_250 = t_248.wrapping_add(t_249);
t_251 = (t_244).view(Some(i64::try_from(t_247.clone()).unwrap_or(-1)), Some(i64::try_from(t_250.clone()).unwrap_or(-1)), None);

t_252 = ((v_47_g_ptr).field(0, |v| &v.f_0_g_Offset, |v| &mut v.f_0_g_Offset)).load();

let _ = t_243.call_or((t_251.clone(), t_252.clone()), crate::go_callable::nil_call);

t_253 = <crate::go_memory_types::Record_42>::default();

t_254 = { let receiver = (t_253).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u32,),()>::new(move |args: (crate::go_memory::Slice<u8>, u32,)| -> () { let _ = &receiver; let _ = args.0.get(3); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_255 = (v_2_g_dst).load();

t_256 = (v_43_g_off).load();

t_257 = (10i64);
t_258 = t_256.wrapping_add(t_257);
t_259 = (v_43_g_off).load();

t_260 = (14i64);
t_261 = t_259.wrapping_add(t_260);
t_262 = (t_255).view(Some(i64::try_from(t_258.clone()).unwrap_or(-1)), Some(i64::try_from(t_261.clone()).unwrap_or(-1)), None);

t_263 = ((v_47_g_ptr).field(1, |v| &v.f_1_g_Length, |v| &mut v.f_1_g_Length)).load();

let _ = t_254.call_or((t_262.clone(), t_263.clone()), crate::go_callable::nil_call);

t_264 = (14i64);
t_265 = (v_43_g_off).load();

t_266 = t_265.wrapping_add(t_264);
(v_43_g_off).store((t_266).clone());

pc = 63;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
