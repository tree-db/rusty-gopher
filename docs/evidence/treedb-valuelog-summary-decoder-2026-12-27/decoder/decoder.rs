pub fn s_1_g_decodeLeafValuePtrSummary<Cut: crate::go_root_observation_abi::RootCuts>(mut v_2_g_k: u8, mut v_3_g_plain: crate::go_memory::Slice<u8>, mut v_4_g_dst: crate::go_memory::Ptr<crate::go_memory_types::Record_5>, _g_observed_caller_error: crate::go_interface::InterfaceValue) -> crate::go_interface::InterfaceValue {
let mut v_2_g_k = crate::go_memory::Place::new(v_2_g_k);
let mut v_3_g_plain = crate::go_memory::Place::new(v_3_g_plain);
let mut v_4_g_dst = crate::go_memory::Place::new(v_4_g_dst);
let mut v_5_g_: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_9_g_bodyLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_10_g_wantCRC: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_14_g_entryCount: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_15_g_distinctCount: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_17_g_tmp_17: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_18_g_tmp_18: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_19_g_off: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_23_g_prevFileID: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_24_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_25_g_id: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_27_g_tmp_27: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_28_g_tmp_28: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_29_g_scanOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_30_g_totalPtrs: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_31_g_prevSub: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_32_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_33_g_sub: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_34_g_cnt: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_35_g_tmp_35: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_36_g_tmp_36: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_37_g_bytesNeeded: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_38_g_arenaPos: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_39_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_40_g_sub: crate::go_memory::Place<u8> = crate::go_memory::Place::new(0);
let mut v_41_g_cnt: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_42_g_ptrs: crate::go_memory::Place<crate::go_memory::Slice<crate::go_memory_types::Record_13>> = crate::go_memory::Place::new(<crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default());
let mut v_43_g_j: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_44_g_fileIdx: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_2: bool = false;
let mut t_3: Vec<u8> = Vec::new();
let mut t_4: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_5: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_6: i64 = 0;
let mut t_7: i64 = 0;
let mut t_8: bool = false;
let mut t_9: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_10: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_11: i64 = 0;
let mut t_12: i64 = 0;
let mut t_13: i64 = 0;
let mut t_14: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_15: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_16: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_17: i64 = 0;
let mut t_18: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_19: u32 = 0;
let mut t_20: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_21: i64 = 0;
let mut t_22: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_23: u32 = 0;
let mut t_24: u32 = 0;
let mut t_25: bool = false;
let mut t_26: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_27: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_28: i64 = 0;
let mut t_29: u8 = 0;
let mut t_30: u8 = 0;
let mut t_31: bool = false;
let mut t_32: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_33: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_34: i64 = 0;
let mut t_35: u8 = 0;
let mut t_36: i64 = 0;
let mut t_37: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_38: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u16> = crate::go_callable::Func::default();
let mut t_39: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_40: i64 = 0;
let mut t_41: i64 = 0;
let mut t_42: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_43: u16 = 0;
let mut t_44: i64 = 0;
let mut t_45: i64 = 0;
let mut t_46: i64 = 0;
let mut t_47: bool = false;
let mut t_48: bool = false;
let mut t_49: i64 = 0;
let mut t_50: u8 = 0;
let mut t_51: i64 = 0;
let mut t_52: bool = false;
let mut t_53: bool = false;
let mut t_54: bool = false;
let mut t_55: i64 = 0;
let mut t_56: i64 = 0;
let mut t_57: bool = false;
let mut t_58: bool = false;
let mut t_59: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_60: i64 = 0;
let mut t_61: i64 = 0;
let mut t_62: i64 = 0;
let mut t_63: i64 = 0;
let mut t_64: i64 = 0;
let mut t_65: i64 = 0;
let mut t_66: i64 = 0;
let mut t_67: bool = false;
let mut t_68: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_69: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_70: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_71: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_72: u8 = 0;
let mut t_73: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_74: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_75: i64 = 0;
let mut t_76: i64 = 0;
let mut t_77: bool = false;
let mut t_78: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_79: i64 = 0;
let mut t_80: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_81: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_82: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_83: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_84: i64 = 0;
let mut t_85: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_86: u32 = 0;
let mut t_87: i64 = 0;
let mut t_88: i64 = 0;
let mut t_89: i64 = 0;
let mut t_90: bool = false;
let mut t_91: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_92: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_93: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_94: i64 = 0;
let mut t_95: i64 = 0;
let mut t_96: i64 = 0;
let mut t_97: i64 = 0;
let mut t_98: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_99: u32 = 0;
let mut t_100: u32 = 0;
let mut t_101: bool = false;
let mut t_102: bool = false;
let mut t_103: bool = false;
let mut t_104: i64 = 0;
let mut t_105: i64 = 0;
let mut t_106: bool = false;
let mut t_107: bool = false;
let mut t_108: u32 = 0;
let mut t_109: u32 = 0;
let mut t_110: bool = false;
let mut t_111: bool = false;
let mut t_112: bool = false;
let mut t_113: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_114: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_115: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_116: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_117: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_118: i64 = 0;
let mut t_119: u32 = 0;
let mut t_120: u32 = 0;
let mut t_121: i64 = 0;
let mut t_122: i64 = 0;
let mut t_123: i64 = 0;
let mut t_124: i64 = 0;
let mut t_125: i64 = 0;
let mut t_126: i64 = 0;
let mut t_127: i64 = 0;
let mut t_128: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_129: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_130: i64 = 0;
let mut t_131: i64 = 0;
let mut t_132: bool = false;
let mut t_133: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_134: i64 = 0;
let mut t_135: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_136: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_137: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_138: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_139: i64 = 0;
let mut t_140: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_141: i64 = 0;
let mut t_142: i64 = 0;
let mut t_143: i64 = 0;
let mut t_144: i64 = 0;
let mut t_145: i64 = 0;
let mut t_146: i64 = 0;
let mut t_147: bool = false;
let mut t_148: i64 = 0;
let mut t_149: i64 = 0;
let mut t_150: i64 = 0;
let mut t_151: i64 = 0;
let mut t_152: bool = false;
let mut t_153: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_154: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_155: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_156: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_157: i64 = 0;
let mut t_158: u8 = 0;
let mut t_159: i64 = 0;
let mut t_160: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_161: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u16> = crate::go_callable::Func::default();
let mut t_162: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_163: i64 = 0;
let mut t_164: i64 = 0;
let mut t_165: i64 = 0;
let mut t_166: i64 = 0;
let mut t_167: i64 = 0;
let mut t_168: i64 = 0;
let mut t_169: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_170: u16 = 0;
let mut t_171: i64 = 0;
let mut t_172: i64 = 0;
let mut t_173: i64 = 0;
let mut t_174: bool = false;
let mut t_175: bool = false;
let mut t_176: i64 = 0;
let mut t_177: u8 = 0;
let mut t_178: i64 = 0;
let mut t_179: bool = false;
let mut t_180: bool = false;
let mut t_181: bool = false;
let mut t_182: i64 = 0;
let mut t_183: i64 = 0;
let mut t_184: bool = false;
let mut t_185: bool = false;
let mut t_186: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_187: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_188: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_189: i64 = 0;
let mut t_190: i64 = 0;
let mut t_191: i64 = 0;
let mut t_192: i64 = 0;
let mut t_193: i64 = 0;
let mut t_194: i64 = 0;
let mut t_195: i64 = 0;
let mut t_196: i64 = 0;
let mut t_197: i64 = 0;
let mut t_198: i64 = 0;
let mut t_199: i64 = 0;
let mut t_200: bool = false;
let mut t_201: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_202: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_203: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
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
let mut t_215: i64 = 0;
let mut t_216: bool = false;
let mut t_217: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_218: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_219: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_220: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_221: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_222: i64 = 0;
let mut t_223: i64 = 0;
let mut t_224: bool = false;
let mut t_225: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_226: i64 = 0;
let mut t_227: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_228: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_229: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_230: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_231: i64 = 0;
let mut t_232: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_233: i64 = 0;
let mut t_234: i64 = 0;
let mut t_235: i64 = 0;
let mut t_236: i64 = 0;
let mut t_237: bool = false;
let mut t_238: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_239: i64 = 0;
let mut t_240: u8 = 0;
let mut t_241: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_242: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u16> = crate::go_callable::Func::default();
let mut t_243: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_244: i64 = 0;
let mut t_245: i64 = 0;
let mut t_246: i64 = 0;
let mut t_247: i64 = 0;
let mut t_248: i64 = 0;
let mut t_249: i64 = 0;
let mut t_250: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_251: u16 = 0;
let mut t_252: i64 = 0;
let mut t_253: i64 = 0;
let mut t_254: i64 = 0;
let mut t_255: i64 = 0;
let mut t_256: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_257: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_258: i64 = 0;
let mut t_259: i64 = 0;
let mut t_260: i64 = 0;
let mut t_261: i64 = 0;
let mut t_262: i64 = 0;
let mut t_263: i64 = 0;
let mut t_264: i64 = 0;
let mut t_265: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_266: i64 = 0;
let mut t_267: i64 = 0;
let mut t_268: i64 = 0;
let mut t_269: bool = false;
let mut t_270: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_271: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u16> = crate::go_callable::Func::default();
let mut t_272: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_273: i64 = 0;
let mut t_274: i64 = 0;
let mut t_275: i64 = 0;
let mut t_276: i64 = 0;
let mut t_277: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_278: u16 = 0;
let mut t_279: i64 = 0;
let mut t_280: i64 = 0;
let mut t_281: i64 = 0;
let mut t_282: bool = false;
let mut t_283: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_284: crate::go_callable::Func<(), ()> = crate::go_callable::Func::default();
let mut t_285: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_286: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_287: i64 = 0;
let mut t_288: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_289: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_290: i64 = 0;
let mut t_291: u32 = 0;
let mut t_292: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_293: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_294: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_295: i64 = 0;
let mut t_296: i64 = 0;
let mut t_297: i64 = 0;
let mut t_298: i64 = 0;
let mut t_299: i64 = 0;
let mut t_300: i64 = 0;
let mut t_301: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_302: u64 = 0;
let mut t_303: crate::go_memory_types::Record_24 = <crate::go_memory_types::Record_24>::default();
let mut t_304: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_305: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_306: i64 = 0;
let mut t_307: i64 = 0;
let mut t_308: i64 = 0;
let mut t_309: i64 = 0;
let mut t_310: i64 = 0;
let mut t_311: i64 = 0;
let mut t_312: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_313: u32 = 0;
let mut t_314: crate::go_memory_types::Record_13 = <crate::go_memory_types::Record_13>::default();
let mut t_315: i64 = 0;
let mut t_316: i64 = 0;
let mut t_317: i64 = 0;
let mut t_318: i64 = 0;
let mut t_319: i64 = 0;
let mut t_320: i64 = 0;
let mut t_321: i64 = 0;
let mut t_322: crate::go_memory::Ptr<crate::go_memory_types::Record_5> = <crate::go_memory::Ptr<crate::go_memory_types::Record_5>>::default();
let mut t_323: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_324: i64 = 0;
let mut t_325: u8 = 0;
let mut t_326: crate::go_memory::Slice<crate::go_memory_types::Record_13> = <crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default();
let mut t_327: crate::go_memory_types::Record_10 = <crate::go_memory_types::Record_10>::default();
let mut t_328: i64 = 0;
let mut t_329: i64 = 0;
let mut t_330: i64 = 0;
let mut t_331: i64 = 0;
let mut t_332: i64 = 0;
let mut t_333: i64 = 0;
let mut t_334: i64 = 0;
let mut t_335: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_4_g_dst).load();

t_2 = (t_1).is_nil();

pc = if t_2 { 2 } else { 3 };
}
2 => {
t_3 = b"valuelog: nil summary dst".to_vec();
t_4 = Cut::cut_g_New_f0a5b47be176530d(t_3.clone());

return t_4.clone();
}
3 => {
pc = 4;
}
4 => {
t_5 = (v_3_g_plain).load();

t_6 = (t_5).len();

t_7 = (8i64);
t_8 = (t_6 < t_7);
pc = if t_8 { 5 } else { 6 };
}
5 => {
t_9 = _g_observed_caller_error.clone();

return t_9.clone();
}
6 => {
pc = 7;
}
7 => {
t_10 = (v_3_g_plain).load();

t_11 = (t_10).len();

t_12 = (4i64);
t_13 = t_11.wrapping_sub(t_12);
v_9_g_bodyLen = crate::go_memory::Place::new(<i64>::default());

(v_9_g_bodyLen).store((t_13).clone());

t_14 = <crate::go_memory_types::Record_24>::default();

t_15 = { let receiver = (t_14).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_16 = (v_3_g_plain).load();

t_17 = (v_9_g_bodyLen).load();

t_18 = (t_16).view(Some(i64::try_from(t_17.clone()).unwrap_or(-1)), None, None);

t_19 = t_15.call_or((t_18.clone(),), crate::go_callable::nil_call);

v_10_g_wantCRC = crate::go_memory::Place::new(<u32>::default());

(v_10_g_wantCRC).store((t_19).clone());

t_20 = (v_3_g_plain).load();

t_21 = (v_9_g_bodyLen).load();

t_22 = (t_20).view(None, Some(i64::try_from(t_21.clone()).unwrap_or(-1)), None);

t_23 = Cut::cut_g_Checksum_cc3471f5aee664c0(t_22.clone());

t_24 = (v_10_g_wantCRC).load();

t_25 = (t_23 != t_24);
pc = if t_25 { 8 } else { 9 };
}
8 => {
t_26 = _g_observed_caller_error.clone();

return t_26.clone();
}
9 => {
pc = 10;
}
10 => {
t_27 = (v_3_g_plain).load();

t_28 = (0i64);
t_29 = ((t_27).index_place(i64::try_from(t_28.clone()).unwrap_or(-1))).load();

t_30 = (1u8);
t_31 = (t_29 != t_30);
pc = if t_31 { 11 } else { 12 };
}
11 => {
t_32 = _g_observed_caller_error.clone();

return t_32.clone();
}
12 => {
pc = 13;
}
13 => {
t_33 = (v_3_g_plain).load();

t_34 = (1i64);
t_35 = ((t_33).index_place(i64::try_from(t_34.clone()).unwrap_or(-1))).load();

t_36 = (t_35 as i64);
v_14_g_entryCount = crate::go_memory::Place::new(<i64>::default());

(v_14_g_entryCount).store((t_36).clone());

t_37 = <crate::go_memory_types::Record_24>::default();

t_38 = { let receiver = (t_37).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u16>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u16 { let _ = &receiver; let _ = args.0.get(1); u16::from_le_bytes([args.0.get(0), args.0.get(1)]) }) };

t_39 = (v_3_g_plain).load();

t_40 = (2i64);
t_41 = (4i64);
t_42 = (t_39).view(Some(i64::try_from(t_40.clone()).unwrap_or(-1)), Some(i64::try_from(t_41.clone()).unwrap_or(-1)), None);

t_43 = t_38.call_or((t_42.clone(),), crate::go_callable::nil_call);

t_44 = (t_43 as i64);
v_15_g_distinctCount = crate::go_memory::Place::new(<i64>::default());

(v_15_g_distinctCount).store((t_44).clone());

t_45 = (v_14_g_entryCount).load();

t_46 = (0i64);
t_47 = (t_45 == t_46);
v_17_g_tmp_17 = crate::go_memory::Place::new(<bool>::default());

t_48 = false;
(v_17_g_tmp_17).store((t_48).clone());

pc = if t_47 { 15 } else { 14 };
}
14 => {
t_49 = (v_14_g_entryCount).load();

t_50 = (v_2_g_k).load();

t_51 = (t_50 as i64);
t_52 = (t_49 > t_51);
(v_17_g_tmp_17).store((t_52).clone());

pc = 16;
}
15 => {
(v_17_g_tmp_17).store((t_47).clone());

pc = 16;
}
16 => {
t_53 = (v_17_g_tmp_17).load();

v_18_g_tmp_18 = crate::go_memory::Place::new(<bool>::default());

t_54 = false;
(v_18_g_tmp_18).store((t_54).clone());

pc = if t_53 { 18 } else { 17 };
}
17 => {
t_55 = (v_15_g_distinctCount).load();

t_56 = (0i64);
t_57 = (t_55 == t_56);
(v_18_g_tmp_18).store((t_57).clone());

pc = 19;
}
18 => {
(v_18_g_tmp_18).store((t_53).clone());

pc = 19;
}
19 => {
t_58 = (v_18_g_tmp_18).load();

pc = if t_58 { 20 } else { 21 };
}
20 => {
t_59 = _g_observed_caller_error.clone();

return t_59.clone();
}
21 => {
pc = 22;
}
22 => {
t_60 = (4i64);
v_19_g_off = crate::go_memory::Place::new(<i64>::default());

(v_19_g_off).store((t_60).clone());

t_61 = (v_19_g_off).load();

t_62 = (v_15_g_distinctCount).load();

t_63 = (4i64);
t_64 = t_62.wrapping_mul(t_63);
t_65 = t_61.wrapping_add(t_64);
t_66 = (v_9_g_bodyLen).load();

t_67 = (t_65 > t_66);
pc = if t_67 { 23 } else { 24 };
}
23 => {
t_68 = _g_observed_caller_error.clone();

return t_68.clone();
}
24 => {
pc = 25;
}
25 => {
t_69 = (v_4_g_dst).load();

t_70 = { let _g_receiver = t_69.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_70.call_or((), crate::go_callable::nil_call);

t_71 = (v_4_g_dst).load();

t_72 = (v_2_g_k).load();

(((t_71).deref_place()).field(0, |v| &v.f_0_g_K, |v| &mut v.f_0_g_K)).store((t_72).clone());

t_73 = (v_4_g_dst).load();

t_74 = (((t_73).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).load();

t_75 = (t_74).cap();

t_76 = (v_15_g_distinctCount).load();

t_77 = (t_75 < t_76);
pc = if t_77 { 26 } else { 27 };
}
26 => {
t_78 = (v_4_g_dst).load();

t_79 = (v_15_g_distinctCount).load();

t_80 = crate::go_memory::Slice::make(i64::try_from(t_79.clone()).unwrap_or(-1), i64::try_from(t_79.clone()).unwrap_or(-1));

(((t_78).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).store((t_80).clone());

pc = 28;
}
27 => {
t_81 = (v_4_g_dst).load();

t_82 = (v_4_g_dst).load();

t_83 = (((t_82).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).load();

t_84 = (v_15_g_distinctCount).load();

t_85 = (t_83).view(None, Some(i64::try_from(t_84.clone()).unwrap_or(-1)), None);

(((t_81).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).store((t_85).clone());

pc = 28;
}
28 => {
v_23_g_prevFileID = crate::go_memory::Place::new(<u32>::default());

t_86 = 0;
(v_23_g_prevFileID).store((t_86).clone());

t_87 = (0i64);
v_24_g_i = crate::go_memory::Place::new(<i64>::default());

(v_24_g_i).store((t_87).clone());

pc = 29;
}
29 => {
t_88 = (v_24_g_i).load();

t_89 = (v_15_g_distinctCount).load();

t_90 = (t_88 < t_89);
pc = if t_90 { 30 } else { 32 };
}
30 => {
t_91 = <crate::go_memory_types::Record_24>::default();

t_92 = { let receiver = (t_91).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_93 = (v_3_g_plain).load();

t_94 = (v_19_g_off).load();

t_95 = (v_19_g_off).load();

t_96 = (4i64);
t_97 = t_95.wrapping_add(t_96);
t_98 = (t_93).view(Some(i64::try_from(t_94.clone()).unwrap_or(-1)), Some(i64::try_from(t_97.clone()).unwrap_or(-1)), None);

t_99 = t_92.call_or((t_98.clone(),), crate::go_callable::nil_call);

v_25_g_id = crate::go_memory::Place::new(<u32>::default());

(v_25_g_id).store((t_99).clone());

t_100 = (v_25_g_id).load();

t_101 = Cut::cut_g_IsValueLogFileID_07ed25fb6190342a(t_100.clone());

t_102 = !t_101;
v_27_g_tmp_27 = crate::go_memory::Place::new(<bool>::default());

t_103 = false;
(v_27_g_tmp_27).store((t_103).clone());

pc = if t_102 { 34 } else { 33 };
}
31 => {
t_124 = (v_24_g_i).load();

v_24_g_i = crate::go_memory::Place::new(<i64>::default());

(v_24_g_i).store((t_124).clone());

t_125 = (v_24_g_i).load();

t_126 = (1i64);
t_127 = t_125.wrapping_add(t_126);
(v_24_g_i).store((t_127).clone());

pc = 29;
}
32 => {
t_128 = (v_4_g_dst).load();

t_129 = (((t_128).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).load();

t_130 = (t_129).cap();

t_131 = (v_14_g_entryCount).load();

t_132 = (t_130 < t_131);
pc = if t_132 { 42 } else { 43 };
}
33 => {
t_104 = (v_24_g_i).load();

t_105 = (0i64);
t_106 = (t_104 > t_105);
v_28_g_tmp_28 = crate::go_memory::Place::new(<bool>::default());

t_107 = false;
(v_28_g_tmp_28).store((t_107).clone());

pc = if t_106 { 36 } else { 37 };
}
34 => {
(v_27_g_tmp_27).store((t_102).clone());

pc = 35;
}
35 => {
t_112 = (v_27_g_tmp_27).load();

pc = if t_112 { 39 } else { 40 };
}
36 => {
t_108 = (v_25_g_id).load();

t_109 = (v_23_g_prevFileID).load();

t_110 = (t_108 <= t_109);
(v_28_g_tmp_28).store((t_110).clone());

pc = 38;
}
37 => {
(v_28_g_tmp_28).store((t_106).clone());

pc = 38;
}
38 => {
t_111 = (v_28_g_tmp_28).load();

(v_27_g_tmp_27).store((t_111).clone());

pc = 35;
}
39 => {
t_113 = (v_4_g_dst).load();

t_114 = { let _g_receiver = t_113.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_114.call_or((), crate::go_callable::nil_call);

t_115 = _g_observed_caller_error.clone();

return t_115.clone();
}
40 => {
pc = 41;
}
41 => {
t_116 = (v_4_g_dst).load();

t_117 = (((t_116).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).load();

t_118 = (v_24_g_i).load();

t_119 = (v_25_g_id).load();

((t_117).index_place(i64::try_from(t_118.clone()).unwrap_or(-1))).store((t_119).clone());

t_120 = (v_25_g_id).load();

(v_23_g_prevFileID).store((t_120).clone());

t_121 = (4i64);
t_122 = (v_19_g_off).load();

t_123 = t_122.wrapping_add(t_121);
(v_19_g_off).store((t_123).clone());

pc = 31;
}
42 => {
t_133 = (v_4_g_dst).load();

t_134 = (v_14_g_entryCount).load();

t_135 = crate::go_memory::Slice::make(i64::try_from(t_134.clone()).unwrap_or(-1), i64::try_from(t_134.clone()).unwrap_or(-1));

(((t_133).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).store((t_135).clone());

pc = 44;
}
43 => {
t_136 = (v_4_g_dst).load();

t_137 = (v_4_g_dst).load();

t_138 = (((t_137).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).load();

t_139 = (v_14_g_entryCount).load();

t_140 = (t_138).view(None, Some(i64::try_from(t_139.clone()).unwrap_or(-1)), None);

(((t_136).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).store((t_140).clone());

pc = 44;
}
44 => {
t_141 = (v_19_g_off).load();

v_29_g_scanOff = crate::go_memory::Place::new(<i64>::default());

(v_29_g_scanOff).store((t_141).clone());

t_142 = (0i64);
v_30_g_totalPtrs = crate::go_memory::Place::new(<i64>::default());

(v_30_g_totalPtrs).store((t_142).clone());

t_143 = (-1i64);
v_31_g_prevSub = crate::go_memory::Place::new(<i64>::default());

(v_31_g_prevSub).store((t_143).clone());

t_144 = (0i64);
v_32_g_i = crate::go_memory::Place::new(<i64>::default());

(v_32_g_i).store((t_144).clone());

pc = 45;
}
45 => {
t_145 = (v_32_g_i).load();

t_146 = (v_14_g_entryCount).load();

t_147 = (t_145 < t_146);
pc = if t_147 { 46 } else { 48 };
}
46 => {
t_148 = (v_29_g_scanOff).load();

t_149 = (3i64);
t_150 = t_148.wrapping_add(t_149);
t_151 = (v_9_g_bodyLen).load();

t_152 = (t_150 > t_151);
pc = if t_152 { 49 } else { 50 };
}
47 => {
t_210 = (v_32_g_i).load();

v_32_g_i = crate::go_memory::Place::new(<i64>::default());

(v_32_g_i).store((t_210).clone());

t_211 = (v_32_g_i).load();

t_212 = (1i64);
t_213 = t_211.wrapping_add(t_212);
(v_32_g_i).store((t_213).clone());

pc = 45;
}
48 => {
t_214 = (v_29_g_scanOff).load();

t_215 = (v_9_g_bodyLen).load();

t_216 = (t_214 != t_215);
pc = if t_216 { 64 } else { 65 };
}
49 => {
t_153 = (v_4_g_dst).load();

t_154 = { let _g_receiver = t_153.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_154.call_or((), crate::go_callable::nil_call);

t_155 = _g_observed_caller_error.clone();

return t_155.clone();
}
50 => {
pc = 51;
}
51 => {
t_156 = (v_3_g_plain).load();

t_157 = (v_29_g_scanOff).load();

t_158 = ((t_156).index_place(i64::try_from(t_157.clone()).unwrap_or(-1))).load();

t_159 = (t_158 as i64);
v_33_g_sub = crate::go_memory::Place::new(<i64>::default());

(v_33_g_sub).store((t_159).clone());

t_160 = <crate::go_memory_types::Record_24>::default();

t_161 = { let receiver = (t_160).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u16>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u16 { let _ = &receiver; let _ = args.0.get(1); u16::from_le_bytes([args.0.get(0), args.0.get(1)]) }) };

t_162 = (v_3_g_plain).load();

t_163 = (v_29_g_scanOff).load();

t_164 = (1i64);
t_165 = t_163.wrapping_add(t_164);
t_166 = (v_29_g_scanOff).load();

t_167 = (3i64);
t_168 = t_166.wrapping_add(t_167);
t_169 = (t_162).view(Some(i64::try_from(t_165.clone()).unwrap_or(-1)), Some(i64::try_from(t_168.clone()).unwrap_or(-1)), None);

t_170 = t_161.call_or((t_169.clone(),), crate::go_callable::nil_call);

t_171 = (t_170 as i64);
v_34_g_cnt = crate::go_memory::Place::new(<i64>::default());

(v_34_g_cnt).store((t_171).clone());

t_172 = (v_33_g_sub).load();

t_173 = (v_31_g_prevSub).load();

t_174 = (t_172 <= t_173);
v_35_g_tmp_35 = crate::go_memory::Place::new(<bool>::default());

t_175 = false;
(v_35_g_tmp_35).store((t_175).clone());

pc = if t_174 { 53 } else { 52 };
}
52 => {
t_176 = (v_33_g_sub).load();

t_177 = (v_2_g_k).load();

t_178 = (t_177 as i64);
t_179 = (t_176 >= t_178);
(v_35_g_tmp_35).store((t_179).clone());

pc = 54;
}
53 => {
(v_35_g_tmp_35).store((t_174).clone());

pc = 54;
}
54 => {
t_180 = (v_35_g_tmp_35).load();

v_36_g_tmp_36 = crate::go_memory::Place::new(<bool>::default());

t_181 = false;
(v_36_g_tmp_36).store((t_181).clone());

pc = if t_180 { 56 } else { 55 };
}
55 => {
t_182 = (v_34_g_cnt).load();

t_183 = (0i64);
t_184 = (t_182 == t_183);
(v_36_g_tmp_36).store((t_184).clone());

pc = 57;
}
56 => {
(v_36_g_tmp_36).store((t_180).clone());

pc = 57;
}
57 => {
t_185 = (v_36_g_tmp_36).load();

pc = if t_185 { 58 } else { 59 };
}
58 => {
t_186 = (v_4_g_dst).load();

t_187 = { let _g_receiver = t_186.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_187.call_or((), crate::go_callable::nil_call);

t_188 = _g_observed_caller_error.clone();

return t_188.clone();
}
59 => {
pc = 60;
}
60 => {
t_189 = (v_33_g_sub).load();

(v_31_g_prevSub).store((t_189).clone());

t_190 = (3i64);
t_191 = (v_29_g_scanOff).load();

t_192 = t_191.wrapping_add(t_190);
(v_29_g_scanOff).store((t_192).clone());

t_193 = (v_34_g_cnt).load();

t_194 = (14i64);
t_195 = t_193.wrapping_mul(t_194);
v_37_g_bytesNeeded = crate::go_memory::Place::new(<i64>::default());

(v_37_g_bytesNeeded).store((t_195).clone());

t_196 = (v_29_g_scanOff).load();

t_197 = (v_37_g_bytesNeeded).load();

t_198 = t_196.wrapping_add(t_197);
t_199 = (v_9_g_bodyLen).load();

t_200 = (t_198 > t_199);
pc = if t_200 { 61 } else { 62 };
}
61 => {
t_201 = (v_4_g_dst).load();

t_202 = { let _g_receiver = t_201.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_202.call_or((), crate::go_callable::nil_call);

t_203 = _g_observed_caller_error.clone();

return t_203.clone();
}
62 => {
pc = 63;
}
63 => {
t_204 = (v_34_g_cnt).load();

t_205 = (v_30_g_totalPtrs).load();

t_206 = t_205.wrapping_add(t_204);
(v_30_g_totalPtrs).store((t_206).clone());

t_207 = (v_37_g_bytesNeeded).load();

t_208 = (v_29_g_scanOff).load();

t_209 = t_208.wrapping_add(t_207);
(v_29_g_scanOff).store((t_209).clone());

pc = 47;
}
64 => {
t_217 = (v_4_g_dst).load();

t_218 = { let _g_receiver = t_217.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_218.call_or((), crate::go_callable::nil_call);

t_219 = _g_observed_caller_error.clone();

return t_219.clone();
}
65 => {
pc = 66;
}
66 => {
t_220 = (v_4_g_dst).load();

t_221 = (((t_220).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).load();

t_222 = (t_221).cap();

t_223 = (v_30_g_totalPtrs).load();

t_224 = (t_222 < t_223);
pc = if t_224 { 67 } else { 68 };
}
67 => {
t_225 = (v_4_g_dst).load();

t_226 = (v_30_g_totalPtrs).load();

t_227 = crate::go_memory::Slice::make(i64::try_from(t_226.clone()).unwrap_or(-1), i64::try_from(t_226.clone()).unwrap_or(-1));

(((t_225).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).store((t_227).clone());

pc = 69;
}
68 => {
t_228 = (v_4_g_dst).load();

t_229 = (v_4_g_dst).load();

t_230 = (((t_229).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).load();

t_231 = (v_30_g_totalPtrs).load();

t_232 = (t_230).view(None, Some(i64::try_from(t_231.clone()).unwrap_or(-1)), None);

(((t_228).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).store((t_232).clone());

pc = 69;
}
69 => {
t_233 = (0i64);
v_38_g_arenaPos = crate::go_memory::Place::new(<i64>::default());

(v_38_g_arenaPos).store((t_233).clone());

t_234 = (0i64);
v_39_g_i = crate::go_memory::Place::new(<i64>::default());

(v_39_g_i).store((t_234).clone());

pc = 70;
}
70 => {
t_235 = (v_39_g_i).load();

t_236 = (v_14_g_entryCount).load();

t_237 = (t_235 < t_236);
pc = if t_237 { 71 } else { 73 };
}
71 => {
t_238 = (v_3_g_plain).load();

t_239 = (v_19_g_off).load();

t_240 = ((t_238).index_place(i64::try_from(t_239.clone()).unwrap_or(-1))).load();

v_40_g_sub = crate::go_memory::Place::new(<u8>::default());

(v_40_g_sub).store((t_240).clone());

t_241 = <crate::go_memory_types::Record_24>::default();

t_242 = { let receiver = (t_241).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u16>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u16 { let _ = &receiver; let _ = args.0.get(1); u16::from_le_bytes([args.0.get(0), args.0.get(1)]) }) };

t_243 = (v_3_g_plain).load();

t_244 = (v_19_g_off).load();

t_245 = (1i64);
t_246 = t_244.wrapping_add(t_245);
t_247 = (v_19_g_off).load();

t_248 = (3i64);
t_249 = t_247.wrapping_add(t_248);
t_250 = (t_243).view(Some(i64::try_from(t_246.clone()).unwrap_or(-1)), Some(i64::try_from(t_249.clone()).unwrap_or(-1)), None);

t_251 = t_242.call_or((t_250.clone(),), crate::go_callable::nil_call);

t_252 = (t_251 as i64);
v_41_g_cnt = crate::go_memory::Place::new(<i64>::default());

(v_41_g_cnt).store((t_252).clone());

t_253 = (3i64);
t_254 = (v_19_g_off).load();

t_255 = t_254.wrapping_add(t_253);
(v_19_g_off).store((t_255).clone());

t_256 = (v_4_g_dst).load();

t_257 = (((t_256).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).load();

t_258 = (v_38_g_arenaPos).load();

t_259 = (v_38_g_arenaPos).load();

t_260 = (v_41_g_cnt).load();

t_261 = t_259.wrapping_add(t_260);
t_262 = (v_38_g_arenaPos).load();

t_263 = (v_41_g_cnt).load();

t_264 = t_262.wrapping_add(t_263);
t_265 = (t_257).view(Some(i64::try_from(t_258.clone()).unwrap_or(-1)), Some(i64::try_from(t_261.clone()).unwrap_or(-1)), Some(i64::try_from(t_264.clone()).unwrap_or(-1)));

v_42_g_ptrs = crate::go_memory::Place::new(<crate::go_memory::Slice<crate::go_memory_types::Record_13>>::default());

(v_42_g_ptrs).store((t_265).clone());

t_266 = (0i64);
v_43_g_j = crate::go_memory::Place::new(<i64>::default());

(v_43_g_j).store((t_266).clone());

pc = 74;
}
72 => {
t_331 = (v_39_g_i).load();

v_39_g_i = crate::go_memory::Place::new(<i64>::default());

(v_39_g_i).store((t_331).clone());

t_332 = (v_39_g_i).load();

t_333 = (1i64);
t_334 = t_332.wrapping_add(t_333);
(v_39_g_i).store((t_334).clone());

pc = 70;
}
73 => {
t_335 = crate::go_interface::InterfaceValue::nil();
return t_335.clone();
}
74 => {
t_267 = (v_43_g_j).load();

t_268 = (v_41_g_cnt).load();

t_269 = (t_267 < t_268);
pc = if t_269 { 75 } else { 77 };
}
75 => {
t_270 = <crate::go_memory_types::Record_24>::default();

t_271 = { let receiver = (t_270).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u16>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u16 { let _ = &receiver; let _ = args.0.get(1); u16::from_le_bytes([args.0.get(0), args.0.get(1)]) }) };

t_272 = (v_3_g_plain).load();

t_273 = (v_19_g_off).load();

t_274 = (v_19_g_off).load();

t_275 = (2i64);
t_276 = t_274.wrapping_add(t_275);
t_277 = (t_272).view(Some(i64::try_from(t_273.clone()).unwrap_or(-1)), Some(i64::try_from(t_276.clone()).unwrap_or(-1)), None);

t_278 = t_271.call_or((t_277.clone(),), crate::go_callable::nil_call);

t_279 = (t_278 as i64);
v_44_g_fileIdx = crate::go_memory::Place::new(<i64>::default());

(v_44_g_fileIdx).store((t_279).clone());

t_280 = (v_44_g_fileIdx).load();

t_281 = (v_15_g_distinctCount).load();

t_282 = (t_280 >= t_281);
pc = if t_282 { 78 } else { 79 };
}
76 => {
t_318 = (v_43_g_j).load();

v_43_g_j = crate::go_memory::Place::new(<i64>::default());

(v_43_g_j).store((t_318).clone());

t_319 = (v_43_g_j).load();

t_320 = (1i64);
t_321 = t_319.wrapping_add(t_320);
(v_43_g_j).store((t_321).clone());

pc = 74;
}
77 => {
t_322 = (v_4_g_dst).load();

t_323 = (((t_322).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).load();

t_324 = (v_39_g_i).load();

t_325 = (v_40_g_sub).load();

t_326 = (v_42_g_ptrs).load();

t_327 = { let mut __rg_composite: crate::go_memory_types::Record_10 = Default::default(); __rg_composite.f_0_g_SubIndex = (t_325).clone(); __rg_composite.f_1_g_Ptrs = (t_326).clone(); __rg_composite };

((t_323).index_place(i64::try_from(t_324.clone()).unwrap_or(-1))).store((t_327).clone());

t_328 = (v_41_g_cnt).load();

t_329 = (v_38_g_arenaPos).load();

t_330 = t_329.wrapping_add(t_328);
(v_38_g_arenaPos).store((t_330).clone());

pc = 72;
}
78 => {
t_283 = (v_4_g_dst).load();

t_284 = { let _g_receiver = t_283.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_g_Reset_fe1c0d8322a4883e(_g_receiver.clone())) };

let _ = t_284.call_or((), crate::go_callable::nil_call);

t_285 = _g_observed_caller_error.clone();

return t_285.clone();
}
79 => {
pc = 80;
}
80 => {
t_286 = (v_42_g_ptrs).load();

t_287 = (v_43_g_j).load();

t_288 = (v_4_g_dst).load();

t_289 = (((t_288).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).load();

t_290 = (v_44_g_fileIdx).load();

t_291 = ((t_289).index_place(i64::try_from(t_290.clone()).unwrap_or(-1))).load();

t_292 = <crate::go_memory_types::Record_24>::default();

t_293 = { let receiver = (t_292).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_294 = (v_3_g_plain).load();

t_295 = (v_19_g_off).load();

t_296 = (2i64);
t_297 = t_295.wrapping_add(t_296);
t_298 = (v_19_g_off).load();

t_299 = (10i64);
t_300 = t_298.wrapping_add(t_299);
t_301 = (t_294).view(Some(i64::try_from(t_297.clone()).unwrap_or(-1)), Some(i64::try_from(t_300.clone()).unwrap_or(-1)), None);

t_302 = t_293.call_or((t_301.clone(),), crate::go_callable::nil_call);

t_303 = <crate::go_memory_types::Record_24>::default();

t_304 = { let receiver = (t_303).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_305 = (v_3_g_plain).load();

t_306 = (v_19_g_off).load();

t_307 = (10i64);
t_308 = t_306.wrapping_add(t_307);
t_309 = (v_19_g_off).load();

t_310 = (14i64);
t_311 = t_309.wrapping_add(t_310);
t_312 = (t_305).view(Some(i64::try_from(t_308.clone()).unwrap_or(-1)), Some(i64::try_from(t_311.clone()).unwrap_or(-1)), None);

t_313 = t_304.call_or((t_312.clone(),), crate::go_callable::nil_call);

t_314 = { let mut __rg_composite: crate::go_memory_types::Record_13 = Default::default(); __rg_composite.f_2_g_FileID = (t_291).clone(); __rg_composite.f_0_g_Offset = (t_302).clone(); __rg_composite.f_1_g_Length = (t_313).clone(); __rg_composite };

((t_286).index_place(i64::try_from(t_287.clone()).unwrap_or(-1))).store((t_314).clone());

t_315 = (14i64);
t_316 = (v_19_g_off).load();

t_317 = t_316.wrapping_add(t_315);
(v_19_g_off).store((t_317).clone());

pc = 76;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
