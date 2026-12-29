pub fn s_1_g_getUint16BEAt(mut v_2_g_b: crate::go_memory::Slice<u8>, mut v_3_g_off: i64) -> u16 {
let mut v_2_g_b = crate::go_memory::Place::new(v_2_g_b);
let mut v_3_g_off = crate::go_memory::Place::new(v_3_g_off);
let mut v_4_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: i64 = 0;
let mut t_4: i64 = 0;
let mut t_5: u8 = 0;
let mut t_6: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_7: i64 = 0;
let mut t_8: u8 = 0;
let mut t_9: u16 = 0;
let mut t_10: i64 = 0;
let mut t_11: u16 = 0;
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: i64 = 0;
let mut t_14: i64 = 0;
let mut t_15: i64 = 0;
let mut t_16: u8 = 0;
let mut t_17: u16 = 0;
let mut t_18: u16 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_b).load();

t_2 = (v_3_g_off).load();

t_3 = (1i64);
t_4 = t_2.wrapping_add(t_3);
t_5 = ((t_1).index_place(i64::try_from(t_4.clone()).unwrap_or(-1))).load();

t_6 = (v_2_g_b).load();

t_7 = (v_3_g_off).load();

t_8 = ((t_6).index_place(i64::try_from(t_7.clone()).unwrap_or(-1))).load();

t_9 = (t_8 as u16);
t_10 = (8i64);
t_11 = { if t_10 < 0 { panic!("negative Go shift count"); } if (t_10 as u128) >= (u16::BITS as u128) { 0 } else { t_9 << (t_10 as u32) } };
t_12 = (v_2_g_b).load();

t_13 = (v_3_g_off).load();

t_14 = (1i64);
t_15 = t_13.wrapping_add(t_14);
t_16 = ((t_12).index_place(i64::try_from(t_15.clone()).unwrap_or(-1))).load();

t_17 = (t_16 as u16);
t_18 = (t_11 | t_17);
return t_18.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
