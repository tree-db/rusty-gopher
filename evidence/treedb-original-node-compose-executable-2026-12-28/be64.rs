pub fn s_1_g_getUint64BEAt(mut v_2_g_b: crate::go_memory::Slice<u8>, mut v_3_g_off: i64) -> u64 {
let mut v_2_g_b = crate::go_memory::Place::new(v_2_g_b);
let mut v_3_g_off = crate::go_memory::Place::new(v_3_g_off);
let mut v_4_g_: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: i64 = 0;
let mut t_4: i64 = 0;
let mut t_5: u8 = 0;
let mut t_6: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_7: i64 = 0;
let mut t_8: u8 = 0;
let mut t_9: u64 = 0;
let mut t_10: i64 = 0;
let mut t_11: u64 = 0;
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: i64 = 0;
let mut t_14: i64 = 0;
let mut t_15: i64 = 0;
let mut t_16: u8 = 0;
let mut t_17: u64 = 0;
let mut t_18: i64 = 0;
let mut t_19: u64 = 0;
let mut t_20: u64 = 0;
let mut t_21: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_22: i64 = 0;
let mut t_23: i64 = 0;
let mut t_24: i64 = 0;
let mut t_25: u8 = 0;
let mut t_26: u64 = 0;
let mut t_27: i64 = 0;
let mut t_28: u64 = 0;
let mut t_29: u64 = 0;
let mut t_30: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_31: i64 = 0;
let mut t_32: i64 = 0;
let mut t_33: i64 = 0;
let mut t_34: u8 = 0;
let mut t_35: u64 = 0;
let mut t_36: i64 = 0;
let mut t_37: u64 = 0;
let mut t_38: u64 = 0;
let mut t_39: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_40: i64 = 0;
let mut t_41: i64 = 0;
let mut t_42: i64 = 0;
let mut t_43: u8 = 0;
let mut t_44: u64 = 0;
let mut t_45: i64 = 0;
let mut t_46: u64 = 0;
let mut t_47: u64 = 0;
let mut t_48: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_49: i64 = 0;
let mut t_50: i64 = 0;
let mut t_51: i64 = 0;
let mut t_52: u8 = 0;
let mut t_53: u64 = 0;
let mut t_54: i64 = 0;
let mut t_55: u64 = 0;
let mut t_56: u64 = 0;
let mut t_57: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_58: i64 = 0;
let mut t_59: i64 = 0;
let mut t_60: i64 = 0;
let mut t_61: u8 = 0;
let mut t_62: u64 = 0;
let mut t_63: i64 = 0;
let mut t_64: u64 = 0;
let mut t_65: u64 = 0;
let mut t_66: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_67: i64 = 0;
let mut t_68: i64 = 0;
let mut t_69: i64 = 0;
let mut t_70: u8 = 0;
let mut t_71: u64 = 0;
let mut t_72: u64 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_b).load();

t_2 = (v_3_g_off).load();

t_3 = (7i64);
t_4 = t_2.wrapping_add(t_3);
t_5 = ((t_1).index_place(i64::try_from(t_4.clone()).unwrap_or(-1))).load();

t_6 = (v_2_g_b).load();

t_7 = (v_3_g_off).load();

t_8 = ((t_6).index_place(i64::try_from(t_7.clone()).unwrap_or(-1))).load();

t_9 = (t_8 as u64);
t_10 = (56i64);
t_11 = { if t_10 < 0 { panic!("negative Go shift count"); } if (t_10 as u128) >= (u64::BITS as u128) { 0 } else { t_9 << (t_10 as u32) } };
t_12 = (v_2_g_b).load();

t_13 = (v_3_g_off).load();

t_14 = (1i64);
t_15 = t_13.wrapping_add(t_14);
t_16 = ((t_12).index_place(i64::try_from(t_15.clone()).unwrap_or(-1))).load();

t_17 = (t_16 as u64);
t_18 = (48i64);
t_19 = { if t_18 < 0 { panic!("negative Go shift count"); } if (t_18 as u128) >= (u64::BITS as u128) { 0 } else { t_17 << (t_18 as u32) } };
t_20 = (t_11 | t_19);
t_21 = (v_2_g_b).load();

t_22 = (v_3_g_off).load();

t_23 = (2i64);
t_24 = t_22.wrapping_add(t_23);
t_25 = ((t_21).index_place(i64::try_from(t_24.clone()).unwrap_or(-1))).load();

t_26 = (t_25 as u64);
t_27 = (40i64);
t_28 = { if t_27 < 0 { panic!("negative Go shift count"); } if (t_27 as u128) >= (u64::BITS as u128) { 0 } else { t_26 << (t_27 as u32) } };
t_29 = (t_20 | t_28);
t_30 = (v_2_g_b).load();

t_31 = (v_3_g_off).load();

t_32 = (3i64);
t_33 = t_31.wrapping_add(t_32);
t_34 = ((t_30).index_place(i64::try_from(t_33.clone()).unwrap_or(-1))).load();

t_35 = (t_34 as u64);
t_36 = (32i64);
t_37 = { if t_36 < 0 { panic!("negative Go shift count"); } if (t_36 as u128) >= (u64::BITS as u128) { 0 } else { t_35 << (t_36 as u32) } };
t_38 = (t_29 | t_37);
t_39 = (v_2_g_b).load();

t_40 = (v_3_g_off).load();

t_41 = (4i64);
t_42 = t_40.wrapping_add(t_41);
t_43 = ((t_39).index_place(i64::try_from(t_42.clone()).unwrap_or(-1))).load();

t_44 = (t_43 as u64);
t_45 = (24i64);
t_46 = { if t_45 < 0 { panic!("negative Go shift count"); } if (t_45 as u128) >= (u64::BITS as u128) { 0 } else { t_44 << (t_45 as u32) } };
t_47 = (t_38 | t_46);
t_48 = (v_2_g_b).load();

t_49 = (v_3_g_off).load();

t_50 = (5i64);
t_51 = t_49.wrapping_add(t_50);
t_52 = ((t_48).index_place(i64::try_from(t_51.clone()).unwrap_or(-1))).load();

t_53 = (t_52 as u64);
t_54 = (16i64);
t_55 = { if t_54 < 0 { panic!("negative Go shift count"); } if (t_54 as u128) >= (u64::BITS as u128) { 0 } else { t_53 << (t_54 as u32) } };
t_56 = (t_47 | t_55);
t_57 = (v_2_g_b).load();

t_58 = (v_3_g_off).load();

t_59 = (6i64);
t_60 = t_58.wrapping_add(t_59);
t_61 = ((t_57).index_place(i64::try_from(t_60.clone()).unwrap_or(-1))).load();

t_62 = (t_61 as u64);
t_63 = (8i64);
t_64 = { if t_63 < 0 { panic!("negative Go shift count"); } if (t_63 as u128) >= (u64::BITS as u128) { 0 } else { t_62 << (t_63 as u32) } };
t_65 = (t_56 | t_64);
t_66 = (v_2_g_b).load();

t_67 = (v_3_g_off).load();

t_68 = (7i64);
t_69 = t_67.wrapping_add(t_68);
t_70 = ((t_66).index_place(i64::try_from(t_69.clone()).unwrap_or(-1))).load();

t_71 = (t_70 as u64);
t_72 = (t_65 | t_71);
return t_72.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
