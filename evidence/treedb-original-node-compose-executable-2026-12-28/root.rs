pub fn s_1_g_composePrefixVirtualKeyU64At<Cut: crate::go_root_observation_abi::RootCuts>(mut v_2_g_prev: u64, mut v_3_g_data: crate::go_memory::Slice<u8>, mut v_4_g_off: i64, mut v_5_g_suffixLen: i64) -> u64 {
let mut v_2_g_prev = crate::go_memory::Place::new(v_2_g_prev);
let mut v_3_g_data = crate::go_memory::Place::new(v_3_g_data);
let mut v_4_g_off = crate::go_memory::Place::new(v_4_g_off);
let mut v_5_g_suffixLen = crate::go_memory::Place::new(v_5_g_suffixLen);
let mut v_6_g_: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut t_1: i64 = 0;
let mut t_2: i64 = 0;
let mut t_3: bool = false;
let mut t_4: i64 = 0;
let mut t_5: bool = false;
let mut t_6: i64 = 0;
let mut t_7: bool = false;
let mut t_8: i64 = 0;
let mut t_9: bool = false;
let mut t_10: i64 = 0;
let mut t_11: bool = false;
let mut t_12: i64 = 0;
let mut t_13: bool = false;
let mut t_14: i64 = 0;
let mut t_15: bool = false;
let mut t_16: i64 = 0;
let mut t_17: bool = false;
let mut t_18: u64 = 0;
let mut t_19: u64 = 0;
let mut t_20: u64 = 0;
let mut t_21: u64 = 0;
let mut t_22: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_23: i64 = 0;
let mut t_24: u8 = 0;
let mut t_25: u64 = 0;
let mut t_26: u64 = 0;
let mut t_27: u64 = 0;
let mut t_28: u64 = 0;
let mut t_29: u64 = 0;
let mut t_30: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_31: i64 = 0;
let mut t_32: u16 = 0;
let mut t_33: u64 = 0;
let mut t_34: u64 = 0;
let mut t_35: u64 = 0;
let mut t_36: u64 = 0;
let mut t_37: u64 = 0;
let mut t_38: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_39: i64 = 0;
let mut t_40: u8 = 0;
let mut t_41: u64 = 0;
let mut t_42: i64 = 0;
let mut t_43: u64 = 0;
let mut t_44: u64 = 0;
let mut t_45: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_46: i64 = 0;
let mut t_47: i64 = 0;
let mut t_48: i64 = 0;
let mut t_49: u16 = 0;
let mut t_50: u64 = 0;
let mut t_51: u64 = 0;
let mut t_52: u64 = 0;
let mut t_53: u64 = 0;
let mut t_54: u64 = 0;
let mut t_55: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_56: i64 = 0;
let mut t_57: u32 = 0;
let mut t_58: u64 = 0;
let mut t_59: u64 = 0;
let mut t_60: u64 = 0;
let mut t_61: u64 = 0;
let mut t_62: u64 = 0;
let mut t_63: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_64: i64 = 0;
let mut t_65: u8 = 0;
let mut t_66: u64 = 0;
let mut t_67: i64 = 0;
let mut t_68: u64 = 0;
let mut t_69: u64 = 0;
let mut t_70: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_71: i64 = 0;
let mut t_72: i64 = 0;
let mut t_73: i64 = 0;
let mut t_74: u32 = 0;
let mut t_75: u64 = 0;
let mut t_76: u64 = 0;
let mut t_77: u64 = 0;
let mut t_78: u64 = 0;
let mut t_79: u64 = 0;
let mut t_80: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_81: i64 = 0;
let mut t_82: u16 = 0;
let mut t_83: u64 = 0;
let mut t_84: i64 = 0;
let mut t_85: u64 = 0;
let mut t_86: u64 = 0;
let mut t_87: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_88: i64 = 0;
let mut t_89: i64 = 0;
let mut t_90: i64 = 0;
let mut t_91: u32 = 0;
let mut t_92: u64 = 0;
let mut t_93: u64 = 0;
let mut t_94: u64 = 0;
let mut t_95: u64 = 0;
let mut t_96: u64 = 0;
let mut t_97: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_98: i64 = 0;
let mut t_99: u8 = 0;
let mut t_100: u64 = 0;
let mut t_101: i64 = 0;
let mut t_102: u64 = 0;
let mut t_103: u64 = 0;
let mut t_104: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_105: i64 = 0;
let mut t_106: i64 = 0;
let mut t_107: i64 = 0;
let mut t_108: u16 = 0;
let mut t_109: u64 = 0;
let mut t_110: i64 = 0;
let mut t_111: u64 = 0;
let mut t_112: u64 = 0;
let mut t_113: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_114: i64 = 0;
let mut t_115: i64 = 0;
let mut t_116: i64 = 0;
let mut t_117: u32 = 0;
let mut t_118: u64 = 0;
let mut t_119: u64 = 0;
let mut t_120: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_121: i64 = 0;
let mut t_122: u64 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_5_g_suffixLen).load();

t_2 = (0i64);
t_3 = (t_1 == t_2);
pc = if t_3 { 3 } else { 12 };
}
2 => {
unreachable!("unreachable Go IR block");
}
3 => {
t_18 = (v_2_g_prev).load();

return t_18.clone();
}
4 => {
t_19 = (v_2_g_prev).load();

t_20 = (18446744073709551360u64);
t_21 = (t_19 & t_20);
t_22 = (v_3_g_data).load();

t_23 = (v_4_g_off).load();

t_24 = ((t_22).index_place(i64::try_from(t_23.clone()).unwrap_or(-1))).load();

t_25 = (t_24 as u64);
t_26 = (t_21 | t_25);
return t_26.clone();
}
5 => {
t_27 = (v_2_g_prev).load();

t_28 = (18446744073709486080u64);
t_29 = (t_27 & t_28);
t_30 = (v_3_g_data).load();

t_31 = (v_4_g_off).load();

t_32 = Cut::cut_g_getUint16BEAt_47eb89f7e92d9960(t_30.clone(), t_31.clone());

t_33 = (t_32 as u64);
t_34 = (t_29 | t_33);
return t_34.clone();
}
6 => {
t_35 = (v_2_g_prev).load();

t_36 = (18446744073692774400u64);
t_37 = (t_35 & t_36);
t_38 = (v_3_g_data).load();

t_39 = (v_4_g_off).load();

t_40 = ((t_38).index_place(i64::try_from(t_39.clone()).unwrap_or(-1))).load();

t_41 = (t_40 as u64);
t_42 = (16i64);
t_43 = { if t_42 < 0 { panic!("negative Go shift count"); } if (t_42 as u128) >= (u64::BITS as u128) { 0 } else { t_41 << (t_42 as u32) } };
t_44 = (t_37 | t_43);
t_45 = (v_3_g_data).load();

t_46 = (v_4_g_off).load();

t_47 = (1i64);
t_48 = t_46.wrapping_add(t_47);
t_49 = Cut::cut_g_getUint16BEAt_47eb89f7e92d9960(t_45.clone(), t_48.clone());

t_50 = (t_49 as u64);
t_51 = (t_44 | t_50);
return t_51.clone();
}
7 => {
t_52 = (v_2_g_prev).load();

t_53 = (18446744069414584320u64);
t_54 = (t_52 & t_53);
t_55 = (v_3_g_data).load();

t_56 = (v_4_g_off).load();

t_57 = Cut::cut_g_getUint32BEAt_27f39c5d07f6c73e(t_55.clone(), t_56.clone());

t_58 = (t_57 as u64);
t_59 = (t_54 | t_58);
return t_59.clone();
}
8 => {
t_60 = (v_2_g_prev).load();

t_61 = (18446742974197923840u64);
t_62 = (t_60 & t_61);
t_63 = (v_3_g_data).load();

t_64 = (v_4_g_off).load();

t_65 = ((t_63).index_place(i64::try_from(t_64.clone()).unwrap_or(-1))).load();

t_66 = (t_65 as u64);
t_67 = (32i64);
t_68 = { if t_67 < 0 { panic!("negative Go shift count"); } if (t_67 as u128) >= (u64::BITS as u128) { 0 } else { t_66 << (t_67 as u32) } };
t_69 = (t_62 | t_68);
t_70 = (v_3_g_data).load();

t_71 = (v_4_g_off).load();

t_72 = (1i64);
t_73 = t_71.wrapping_add(t_72);
t_74 = Cut::cut_g_getUint32BEAt_27f39c5d07f6c73e(t_70.clone(), t_73.clone());

t_75 = (t_74 as u64);
t_76 = (t_69 | t_75);
return t_76.clone();
}
9 => {
t_77 = (v_2_g_prev).load();

t_78 = (18446462598732840960u64);
t_79 = (t_77 & t_78);
t_80 = (v_3_g_data).load();

t_81 = (v_4_g_off).load();

t_82 = Cut::cut_g_getUint16BEAt_47eb89f7e92d9960(t_80.clone(), t_81.clone());

t_83 = (t_82 as u64);
t_84 = (32i64);
t_85 = { if t_84 < 0 { panic!("negative Go shift count"); } if (t_84 as u128) >= (u64::BITS as u128) { 0 } else { t_83 << (t_84 as u32) } };
t_86 = (t_79 | t_85);
t_87 = (v_3_g_data).load();

t_88 = (v_4_g_off).load();

t_89 = (2i64);
t_90 = t_88.wrapping_add(t_89);
t_91 = Cut::cut_g_getUint32BEAt_27f39c5d07f6c73e(t_87.clone(), t_90.clone());

t_92 = (t_91 as u64);
t_93 = (t_86 | t_92);
return t_93.clone();
}
10 => {
t_94 = (v_2_g_prev).load();

t_95 = (18374686479671623680u64);
t_96 = (t_94 & t_95);
t_97 = (v_3_g_data).load();

t_98 = (v_4_g_off).load();

t_99 = ((t_97).index_place(i64::try_from(t_98.clone()).unwrap_or(-1))).load();

t_100 = (t_99 as u64);
t_101 = (48i64);
t_102 = { if t_101 < 0 { panic!("negative Go shift count"); } if (t_101 as u128) >= (u64::BITS as u128) { 0 } else { t_100 << (t_101 as u32) } };
t_103 = (t_96 | t_102);
t_104 = (v_3_g_data).load();

t_105 = (v_4_g_off).load();

t_106 = (1i64);
t_107 = t_105.wrapping_add(t_106);
t_108 = Cut::cut_g_getUint16BEAt_47eb89f7e92d9960(t_104.clone(), t_107.clone());

t_109 = (t_108 as u64);
t_110 = (32i64);
t_111 = { if t_110 < 0 { panic!("negative Go shift count"); } if (t_110 as u128) >= (u64::BITS as u128) { 0 } else { t_109 << (t_110 as u32) } };
t_112 = (t_103 | t_111);
t_113 = (v_3_g_data).load();

t_114 = (v_4_g_off).load();

t_115 = (3i64);
t_116 = t_114.wrapping_add(t_115);
t_117 = Cut::cut_g_getUint32BEAt_27f39c5d07f6c73e(t_113.clone(), t_116.clone());

t_118 = (t_117 as u64);
t_119 = (t_112 | t_118);
return t_119.clone();
}
11 => {
t_120 = (v_3_g_data).load();

t_121 = (v_4_g_off).load();

t_122 = Cut::cut_g_getUint64BEAt_ae75635e0b1bcfda(t_120.clone(), t_121.clone());

return t_122.clone();
}
12 => {
t_4 = (1i64);
t_5 = (t_1 == t_4);
pc = if t_5 { 4 } else { 13 };
}
13 => {
t_6 = (2i64);
t_7 = (t_1 == t_6);
pc = if t_7 { 5 } else { 14 };
}
14 => {
t_8 = (3i64);
t_9 = (t_1 == t_8);
pc = if t_9 { 6 } else { 15 };
}
15 => {
t_10 = (4i64);
t_11 = (t_1 == t_10);
pc = if t_11 { 7 } else { 16 };
}
16 => {
t_12 = (5i64);
t_13 = (t_1 == t_12);
pc = if t_13 { 8 } else { 17 };
}
17 => {
t_14 = (6i64);
t_15 = (t_1 == t_14);
pc = if t_15 { 9 } else { 18 };
}
18 => {
t_16 = (7i64);
t_17 = (t_1 == t_16);
pc = if t_17 { 10 } else { 19 };
}
19 => {
pc = 11;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
