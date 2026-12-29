pub fn s_1_g_searchLeafColumnarPrefixV2BlockGeneric<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_10>, mut v_3_g_data: crate::go_memory::Slice<u8>, mut v_4_g_count: u16, mut v_5_g_keysBlobBase: i64, mut v_6_g_prefixStart: i64, mut v_7_g_blockStart: u16, mut v_8_g_blockEnd: u16, mut v_9_g_restartKeyDirOff: i64, mut v_10_g_restartKey: crate::go_memory::Slice<u8>, mut v_11_g_restartEnd: i64, mut v_12_g_target: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_interface::InterfaceValue) {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_data = crate::go_memory::Place::new(v_3_g_data);
let mut v_4_g_count = crate::go_memory::Place::new(v_4_g_count);
let mut v_5_g_keysBlobBase = crate::go_memory::Place::new(v_5_g_keysBlobBase);
let mut v_6_g_prefixStart = crate::go_memory::Place::new(v_6_g_prefixStart);
let mut v_7_g_blockStart = crate::go_memory::Place::new(v_7_g_blockStart);
let mut v_8_g_blockEnd = crate::go_memory::Place::new(v_8_g_blockEnd);
let mut v_9_g_restartKeyDirOff = crate::go_memory::Place::new(v_9_g_restartKeyDirOff);
let mut v_10_g_restartKey = crate::go_memory::Place::new(v_10_g_restartKey);
let mut v_11_g_restartEnd = crate::go_memory::Place::new(v_11_g_restartEnd);
let mut v_12_g_target = crate::go_memory::Place::new(v_12_g_target);
let mut v_13_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_14_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_15_g_: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_16_g_prevKeyLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_18_g_matchedLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_20_g_curStart: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_21_g_nextKeyDirOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_22_g_prefixOff: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_23_g_idx: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut v_24_g_curEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_27_g_tmp_27: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_28_g_tmp_28: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_29_g_prefixLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_30_g_suffix: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_31_g_tTail: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_32_g_lcp: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut t_1: u16 = 0;
let mut t_2: u16 = 0;
let mut t_3: u16 = 0;
let mut t_4: u16 = 0;
let mut t_5: bool = false;
let mut t_6: u16 = 0;
let mut t_7: bool = false;
let mut t_8: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_9: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_10: i64 = 0;
let mut t_11: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: i64 = 0;
let mut t_14: i64 = 0;
let mut t_15: i64 = 0;
let mut t_16: i64 = 0;
let mut t_17: i64 = 0;
let mut t_18: i64 = 0;
let mut t_19: u16 = 0;
let mut t_20: u16 = 0;
let mut t_21: u16 = 0;
let mut t_22: i64 = 0;
let mut t_23: i64 = 0;
let mut t_24: i64 = 0;
let mut t_25: i64 = 0;
let mut t_26: u16 = 0;
let mut t_27: u16 = 0;
let mut t_28: u16 = 0;
let mut t_29: u16 = 0;
let mut t_30: u16 = 0;
let mut t_31: bool = false;
let mut t_32: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_33: i64 = 0;
let mut t_34: u16 = 0;
let mut t_35: u16 = 0;
let mut t_36: u16 = 0;
let mut t_37: u16 = 0;
let mut t_38: bool = false;
let mut t_39: i64 = 0;
let mut t_40: i64 = 0;
let mut t_41: i64 = 0;
let mut t_42: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_43: i64 = 0;
let mut t_44: bool = false;
let mut t_45: u16 = 0;
let mut t_46: bool = false;
let mut t_47: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_48: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_49: i64 = 0;
let mut t_50: u16 = 0;
let mut t_51: i64 = 0;
let mut t_52: i64 = 0;
let mut t_53: i64 = 0;
let mut t_54: i64 = 0;
let mut t_55: i64 = 0;
let mut t_56: i64 = 0;
let mut t_57: bool = false;
let mut t_58: bool = false;
let mut t_59: i64 = 0;
let mut t_60: i64 = 0;
let mut t_61: bool = false;
let mut t_62: bool = false;
let mut t_63: bool = false;
let mut t_64: i64 = 0;
let mut t_65: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_66: i64 = 0;
let mut t_67: bool = false;
let mut t_68: bool = false;
let mut t_69: u16 = 0;
let mut t_70: bool = false;
let mut t_71: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_72: i64 = 0;
let mut t_73: i64 = 0;
let mut t_74: i64 = 0;
let mut t_75: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_76: i64 = 0;
let mut t_77: bool = false;
let mut t_78: u16 = 0;
let mut t_79: bool = false;
let mut t_80: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_81: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_82: i64 = 0;
let mut t_83: u16 = 0;
let mut t_84: i64 = 0;
let mut t_85: i64 = 0;
let mut t_86: i64 = 0;
let mut t_87: i64 = 0;
let mut t_88: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_89: i64 = 0;
let mut t_90: i64 = 0;
let mut t_91: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_92: i64 = 0;
let mut t_93: i64 = 0;
let mut t_94: i64 = 0;
let mut t_95: bool = false;
let mut t_96: u16 = 0;
let mut t_97: bool = false;
let mut t_98: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_99: i64 = 0;
let mut t_100: i64 = 0;
let mut t_101: bool = false;
let mut t_102: i64 = 0;
let mut t_103: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_104: i64 = 0;
let mut t_105: i64 = 0;
let mut t_106: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_107: i64 = 0;
let mut t_108: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_109: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_110: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_111: i64 = 0;
let mut t_112: i64 = 0;
let mut t_113: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_114: i64 = 0;
let mut t_115: bool = false;
let mut t_116: i64 = 0;
let mut t_117: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_118: i64 = 0;
let mut t_119: bool = false;
let mut t_120: u16 = 0;
let mut t_121: bool = false;
let mut t_122: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_123: i64 = 0;
let mut t_124: i64 = 0;
let mut t_125: i64 = 0;
let mut t_126: i64 = 0;
let mut t_127: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_128: i64 = 0;
let mut t_129: i64 = 0;
let mut t_130: i64 = 0;
let mut t_131: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_132: i64 = 0;
let mut t_133: bool = false;
let mut t_134: u16 = 0;
let mut t_135: bool = false;
let mut t_136: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_137: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_138: i64 = 0;
let mut t_139: u8 = 0;
let mut t_140: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_141: i64 = 0;
let mut t_142: u8 = 0;
let mut t_143: bool = false;
let mut t_144: i64 = 0;
let mut t_145: i64 = 0;
let mut t_146: i64 = 0;
let mut t_147: i64 = 0;
let mut t_148: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_149: i64 = 0;
let mut t_150: i64 = 0;
let mut t_151: u16 = 0;
let mut t_152: bool = false;
let mut t_153: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_154: u16 = 0;
let mut t_155: u16 = 0;
let mut t_156: u16 = 0;
let mut t_157: u16 = 0;
let mut t_158: u16 = 0;
let mut t_159: bool = false;
let mut t_160: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_7_g_blockStart).load();

t_2 = (1u16);
t_3 = t_1.wrapping_add(t_2);
t_4 = (v_8_g_blockEnd).load();

t_5 = (t_3 >= t_4);
pc = if t_5 { 2 } else { 3 };
}
2 => {
t_6 = (v_8_g_blockEnd).load();

t_7 = false;
t_8 = crate::go_interface::InterfaceValue::nil();
return (t_6.clone(), t_7.clone(), t_8.clone());
}
3 => {
pc = 4;
}
4 => {
t_9 = (v_10_g_restartKey).load();

t_10 = (t_9).len();

v_16_g_prevKeyLen = crate::go_memory::Place::new(<i64>::default());

(v_16_g_prevKeyLen).store((t_10).clone());

t_11 = (v_10_g_restartKey).load();

t_12 = (v_12_g_target).load();

t_13 = Cut::cut_19(t_11.clone(), t_12.clone());

v_18_g_matchedLen = crate::go_memory::Place::new(<i64>::default());

(v_18_g_matchedLen).store((t_13).clone());

t_14 = (v_11_g_restartEnd).load();

v_20_g_curStart = crate::go_memory::Place::new(<i64>::default());

(v_20_g_curStart).store((t_14).clone());

t_15 = (v_9_g_restartKeyDirOff).load();

t_16 = (4i64);
t_17 = t_15.wrapping_add(t_16);
v_21_g_nextKeyDirOff = crate::go_memory::Place::new(<i64>::default());

(v_21_g_nextKeyDirOff).store((t_17).clone());

t_18 = (v_6_g_prefixStart).load();

t_19 = (v_7_g_blockStart).load();

t_20 = (1u16);
t_21 = t_19.wrapping_add(t_20);
t_22 = (t_21 as i64);
t_23 = (2i64);
t_24 = t_22.wrapping_mul(t_23);
t_25 = t_18.wrapping_add(t_24);
v_22_g_prefixOff = crate::go_memory::Place::new(<i64>::default());

(v_22_g_prefixOff).store((t_25).clone());

t_26 = (v_7_g_blockStart).load();

t_27 = (1u16);
t_28 = t_26.wrapping_add(t_27);
v_23_g_idx = crate::go_memory::Place::new(<u16>::default());

(v_23_g_idx).store((t_28).clone());

pc = 5;
}
5 => {
t_29 = (v_23_g_idx).load();

t_30 = (v_8_g_blockEnd).load();

t_31 = (t_29 < t_30);
pc = if t_31 { 6 } else { 8 };
}
6 => {
t_32 = (v_3_g_data).load();

t_33 = (t_32).len();

v_24_g_curEnd = crate::go_memory::Place::new(<i64>::default());

(v_24_g_curEnd).store((t_33).clone());

t_34 = (v_23_g_idx).load();

t_35 = (1u16);
t_36 = t_34.wrapping_add(t_35);
t_37 = (v_4_g_count).load();

t_38 = (t_36 < t_37);
pc = if t_38 { 9 } else { 10 };
}
7 => {
t_154 = (v_23_g_idx).load();

v_23_g_idx = crate::go_memory::Place::new(<u16>::default());

(v_23_g_idx).store((t_154).clone());

t_155 = (v_23_g_idx).load();

t_156 = (1u16);
t_157 = t_155.wrapping_add(t_156);
(v_23_g_idx).store((t_157).clone());

pc = 5;
}
8 => {
t_158 = (v_8_g_blockEnd).load();

t_159 = false;
t_160 = crate::go_interface::InterfaceValue::nil();
return (t_158.clone(), t_159.clone(), t_160.clone());
}
9 => {
t_39 = (v_21_g_nextKeyDirOff).load();

t_40 = (2i64);
t_41 = t_39.wrapping_add(t_40);
t_42 = (v_3_g_data).load();

t_43 = (t_42).len();

t_44 = (t_41 > t_43);
pc = if t_44 { 12 } else { 13 };
}
10 => {
pc = 11;
}
11 => {
t_55 = (v_20_g_curStart).load();

t_56 = (v_5_g_keysBlobBase).load();

t_57 = (t_55 < t_56);
v_27_g_tmp_27 = crate::go_memory::Place::new(<bool>::default());

t_58 = false;
(v_27_g_tmp_27).store((t_58).clone());

pc = if t_57 { 16 } else { 15 };
}
12 => {
t_45 = (0u16);
t_46 = false;
t_47 = Cut::read_error_25();

return (t_45.clone(), t_46.clone(), t_47.clone());
}
13 => {
pc = 14;
}
14 => {
t_48 = (v_3_g_data).load();

t_49 = (v_21_g_nextKeyDirOff).load();

t_50 = Cut::cut_26(t_48.clone(), t_49.clone());

t_51 = (t_50 as i64);
(v_24_g_curEnd).store((t_51).clone());

t_52 = (2i64);
t_53 = (v_21_g_nextKeyDirOff).load();

t_54 = t_53.wrapping_add(t_52);
(v_21_g_nextKeyDirOff).store((t_54).clone());

pc = 11;
}
15 => {
t_59 = (v_24_g_curEnd).load();

t_60 = (v_20_g_curStart).load();

t_61 = (t_59 < t_60);
(v_27_g_tmp_27).store((t_61).clone());

pc = 17;
}
16 => {
(v_27_g_tmp_27).store((t_57).clone());

pc = 17;
}
17 => {
t_62 = (v_27_g_tmp_27).load();

v_28_g_tmp_28 = crate::go_memory::Place::new(<bool>::default());

t_63 = false;
(v_28_g_tmp_28).store((t_63).clone());

pc = if t_62 { 19 } else { 18 };
}
18 => {
t_64 = (v_24_g_curEnd).load();

t_65 = (v_3_g_data).load();

t_66 = (t_65).len();

t_67 = (t_64 > t_66);
(v_28_g_tmp_28).store((t_67).clone());

pc = 20;
}
19 => {
(v_28_g_tmp_28).store((t_62).clone());

pc = 20;
}
20 => {
t_68 = (v_28_g_tmp_28).load();

pc = if t_68 { 21 } else { 22 };
}
21 => {
t_69 = (0u16);
t_70 = false;
t_71 = Cut::read_error_25();

return (t_69.clone(), t_70.clone(), t_71.clone());
}
22 => {
pc = 23;
}
23 => {
t_72 = (v_22_g_prefixOff).load();

t_73 = (2i64);
t_74 = t_72.wrapping_add(t_73);
t_75 = (v_3_g_data).load();

t_76 = (t_75).len();

t_77 = (t_74 > t_76);
pc = if t_77 { 24 } else { 25 };
}
24 => {
t_78 = (0u16);
t_79 = false;
t_80 = Cut::read_error_25();

return (t_78.clone(), t_79.clone(), t_80.clone());
}
25 => {
pc = 26;
}
26 => {
t_81 = (v_3_g_data).load();

t_82 = (v_22_g_prefixOff).load();

t_83 = Cut::cut_26(t_81.clone(), t_82.clone());

t_84 = (t_83 as i64);
v_29_g_prefixLen = crate::go_memory::Place::new(<i64>::default());

(v_29_g_prefixLen).store((t_84).clone());

t_85 = (2i64);
t_86 = (v_22_g_prefixOff).load();

t_87 = t_86.wrapping_add(t_85);
(v_22_g_prefixOff).store((t_87).clone());

t_88 = (v_3_g_data).load();

t_89 = (v_20_g_curStart).load();

t_90 = (v_24_g_curEnd).load();

t_91 = (t_88).view(Some(i64::try_from(t_89.clone()).unwrap_or(-1)), Some(i64::try_from(t_90.clone()).unwrap_or(-1)), None);

v_30_g_suffix = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_30_g_suffix).store((t_91).clone());

t_92 = (v_24_g_curEnd).load();

(v_20_g_curStart).store((t_92).clone());

t_93 = (v_29_g_prefixLen).load();

t_94 = (v_16_g_prevKeyLen).load();

t_95 = (t_93 > t_94);
pc = if t_95 { 27 } else { 28 };
}
27 => {
t_96 = (0u16);
t_97 = false;
t_98 = Cut::read_error_25();

return (t_96.clone(), t_97.clone(), t_98.clone());
}
28 => {
pc = 29;
}
29 => {
t_99 = (v_29_g_prefixLen).load();

t_100 = (v_18_g_matchedLen).load();

t_101 = (t_99 > t_100);
pc = if t_101 { 30 } else { 31 };
}
30 => {
t_102 = (v_29_g_prefixLen).load();

t_103 = (v_30_g_suffix).load();

t_104 = (t_103).len();

t_105 = t_102.wrapping_add(t_104);
(v_16_g_prevKeyLen).store((t_105).clone());

pc = 7;
}
31 => {
pc = 32;
}
32 => {
t_106 = (v_12_g_target).load();

t_107 = (v_29_g_prefixLen).load();

t_108 = (t_106).view(Some(i64::try_from(t_107.clone()).unwrap_or(-1)), None, None);

v_31_g_tTail = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_31_g_tTail).store((t_108).clone());

t_109 = (v_30_g_suffix).load();

t_110 = (v_31_g_tTail).load();

t_111 = Cut::cut_19(t_109.clone(), t_110.clone());

v_32_g_lcp = crate::go_memory::Place::new(<i64>::default());

(v_32_g_lcp).store((t_111).clone());

t_112 = (v_32_g_lcp).load();

t_113 = (v_30_g_suffix).load();

t_114 = (t_113).len();

t_115 = (t_112 == t_114);
pc = if t_115 { 33 } else { 34 };
}
33 => {
t_116 = (v_32_g_lcp).load();

t_117 = (v_31_g_tTail).load();

t_118 = (t_117).len();

t_119 = (t_116 == t_118);
pc = if t_119 { 36 } else { 37 };
}
34 => {
pc = 35;
}
35 => {
t_130 = (v_32_g_lcp).load();

t_131 = (v_31_g_tTail).load();

t_132 = (t_131).len();

t_133 = (t_130 == t_132);
pc = if t_133 { 39 } else { 40 };
}
36 => {
t_120 = (v_23_g_idx).load();

t_121 = true;
t_122 = crate::go_interface::InterfaceValue::nil();
return (t_120.clone(), t_121.clone(), t_122.clone());
}
37 => {
pc = 38;
}
38 => {
t_123 = (v_29_g_prefixLen).load();

t_124 = (v_32_g_lcp).load();

t_125 = t_123.wrapping_add(t_124);
(v_18_g_matchedLen).store((t_125).clone());

t_126 = (v_29_g_prefixLen).load();

t_127 = (v_30_g_suffix).load();

t_128 = (t_127).len();

t_129 = t_126.wrapping_add(t_128);
(v_16_g_prevKeyLen).store((t_129).clone());

pc = 7;
}
39 => {
t_134 = (v_23_g_idx).load();

t_135 = false;
t_136 = crate::go_interface::InterfaceValue::nil();
return (t_134.clone(), t_135.clone(), t_136.clone());
}
40 => {
pc = 41;
}
41 => {
t_137 = (v_30_g_suffix).load();

t_138 = (v_32_g_lcp).load();

t_139 = ((t_137).index_place(i64::try_from(t_138.clone()).unwrap_or(-1))).load();

t_140 = (v_31_g_tTail).load();

t_141 = (v_32_g_lcp).load();

t_142 = ((t_140).index_place(i64::try_from(t_141.clone()).unwrap_or(-1))).load();

t_143 = (t_139 < t_142);
pc = if t_143 { 42 } else { 43 };
}
42 => {
t_144 = (v_29_g_prefixLen).load();

t_145 = (v_32_g_lcp).load();

t_146 = t_144.wrapping_add(t_145);
(v_18_g_matchedLen).store((t_146).clone());

t_147 = (v_29_g_prefixLen).load();

t_148 = (v_30_g_suffix).load();

t_149 = (t_148).len();

t_150 = t_147.wrapping_add(t_149);
(v_16_g_prevKeyLen).store((t_150).clone());

pc = 7;
}
43 => {
pc = 44;
}
44 => {
t_151 = (v_23_g_idx).load();

t_152 = false;
t_153 = crate::go_interface::InterfaceValue::nil();
return (t_151.clone(), t_152.clone(), t_153.clone());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
