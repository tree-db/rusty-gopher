pub fn s_1_g_getUint32BEAt(mut v_2_g_b: crate::go_memory::Slice<u8>, mut v_3_g_off: i64) -> u32 {
let mut v_2_g_b = crate::go_memory::Place::new(v_2_g_b);
let mut v_3_g_off = crate::go_memory::Place::new(v_3_g_off);
let mut v_4_g_: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: i64 = 0;
let mut t_4: i64 = 0;
let mut t_5: u8 = 0;
let mut t_6: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_7: i64 = 0;
let mut t_8: u8 = 0;
let mut t_9: u32 = 0;
let mut t_10: i64 = 0;
let mut t_11: u32 = 0;
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: i64 = 0;
let mut t_14: i64 = 0;
let mut t_15: i64 = 0;
let mut t_16: u8 = 0;
let mut t_17: u32 = 0;
let mut t_18: i64 = 0;
let mut t_19: u32 = 0;
let mut t_20: u32 = 0;
let mut t_21: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_22: i64 = 0;
let mut t_23: i64 = 0;
let mut t_24: i64 = 0;
let mut t_25: u8 = 0;
let mut t_26: u32 = 0;
let mut t_27: i64 = 0;
let mut t_28: u32 = 0;
let mut t_29: u32 = 0;
let mut t_30: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_31: i64 = 0;
let mut t_32: i64 = 0;
let mut t_33: i64 = 0;
let mut t_34: u8 = 0;
let mut t_35: u32 = 0;
let mut t_36: u32 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_b).load();

t_2 = (v_3_g_off).load();

t_3 = (3i64);
t_4 = t_2.wrapping_add(t_3);
t_5 = ((t_1).index_place(i64::try_from(t_4.clone()).unwrap_or(-1))).load();

t_6 = (v_2_g_b).load();

t_7 = (v_3_g_off).load();

t_8 = ((t_6).index_place(i64::try_from(t_7.clone()).unwrap_or(-1))).load();

t_9 = (t_8 as u32);
t_10 = (24i64);
t_11 = { if t_10 < 0 { panic!("negative Go shift count"); } if (t_10 as u128) >= (u32::BITS as u128) { 0 } else { t_9 << (t_10 as u32) } };
t_12 = (v_2_g_b).load();

t_13 = (v_3_g_off).load();

t_14 = (1i64);
t_15 = t_13.wrapping_add(t_14);
t_16 = ((t_12).index_place(i64::try_from(t_15.clone()).unwrap_or(-1))).load();

t_17 = (t_16 as u32);
t_18 = (16i64);
t_19 = { if t_18 < 0 { panic!("negative Go shift count"); } if (t_18 as u128) >= (u32::BITS as u128) { 0 } else { t_17 << (t_18 as u32) } };
t_20 = (t_11 | t_19);
t_21 = (v_2_g_b).load();

t_22 = (v_3_g_off).load();

t_23 = (2i64);
t_24 = t_22.wrapping_add(t_23);
t_25 = ((t_21).index_place(i64::try_from(t_24.clone()).unwrap_or(-1))).load();

t_26 = (t_25 as u32);
t_27 = (8i64);
t_28 = { if t_27 < 0 { panic!("negative Go shift count"); } if (t_27 as u128) >= (u32::BITS as u128) { 0 } else { t_26 << (t_27 as u32) } };
t_29 = (t_20 | t_28);
t_30 = (v_2_g_b).load();

t_31 = (v_3_g_off).load();

t_32 = (3i64);
t_33 = t_31.wrapping_add(t_32);
t_34 = ((t_30).index_place(i64::try_from(t_33.clone()).unwrap_or(-1))).load();

t_35 = (t_34 as u32);
t_36 = (t_29 | t_35);
return t_36.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
