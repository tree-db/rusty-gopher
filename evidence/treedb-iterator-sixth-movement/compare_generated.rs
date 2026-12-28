pub fn s_1_g_compareTreeKey(mut v_2_g_a: crate::go_memory::Slice<u8>, mut v_3_g_b: crate::go_memory::Slice<u8>) -> i64 {
let mut v_2_g_a = crate::go_memory::Place::new(v_2_g_a);
let mut v_3_g_b = crate::go_memory::Place::new(v_3_g_b);
let mut v_4_g_: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_6_g_tmp_6: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_7_g_av: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut v_10_g_bv: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: i64 = 0;
let mut t_4: bool = false;
let mut t_5: bool = false;
let mut t_6: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_7: i64 = 0;
let mut t_8: i64 = 0;
let mut t_9: bool = false;
let mut t_10: bool = false;
let mut t_11: crate::go_compare_types::Record_9 = <crate::go_compare_types::Record_9>::default();
let mut t_12: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_13: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_14: u64 = 0;
let mut t_15: crate::go_compare_types::Record_9 = <crate::go_compare_types::Record_9>::default();
let mut t_16: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_17: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_18: u64 = 0;
let mut t_19: u64 = 0;
let mut t_20: u64 = 0;
let mut t_21: bool = false;
let mut t_22: i64 = 0;
let mut t_23: u64 = 0;
let mut t_24: u64 = 0;
let mut t_25: bool = false;
let mut t_26: i64 = 0;
let mut t_27: i64 = 0;
let mut t_28: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_29: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_30: i64 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_a).load();

t_2 = (t_1).len();

t_3 = (8i64);
t_4 = (t_2 == t_3);
v_6_g_tmp_6 = crate::go_memory::Place::new(<bool>::default());

t_5 = false;
(v_6_g_tmp_6).store((t_5).clone());

pc = if t_4 { 2 } else { 3 };
}
2 => {
t_6 = (v_3_g_b).load();

t_7 = (t_6).len();

t_8 = (8i64);
t_9 = (t_7 == t_8);
(v_6_g_tmp_6).store((t_9).clone());

pc = 4;
}
3 => {
(v_6_g_tmp_6).store((t_4).clone());

pc = 4;
}
4 => {
t_10 = (v_6_g_tmp_6).load();

pc = if t_10 { 5 } else { 6 };
}
5 => {
t_11 = <crate::go_compare_types::Record_9>::default();

t_12 = { let receiver = (t_11).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_13 = (v_2_g_a).load();

t_14 = t_12.call_or((t_13.clone(),), crate::go_callable::nil_call);

v_7_g_av = crate::go_memory::Place::new(<u64>::default());

(v_7_g_av).store((t_14).clone());

t_15 = <crate::go_compare_types::Record_9>::default();

t_16 = { let receiver = (t_15).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_be_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_17 = (v_3_g_b).load();

t_18 = t_16.call_or((t_17.clone(),), crate::go_callable::nil_call);

v_10_g_bv = crate::go_memory::Place::new(<u64>::default());

(v_10_g_bv).store((t_18).clone());

t_19 = (v_7_g_av).load();

t_20 = (v_10_g_bv).load();

t_21 = (t_19 < t_20);
pc = if t_21 { 8 } else { 9 };
}
6 => {
pc = 7;
}
7 => {
t_28 = (v_2_g_a).load();

t_29 = (v_3_g_b).load();

t_30 = { let __rg_a = (t_28).clone(); let __rg_b = (t_29).clone(); let __rg_na = __rg_a.len(); let __rg_nb = __rg_b.len(); let mut __rg_ord: i64 = 0; for __rg_i in 0..__rg_na.min(__rg_nb) { let __rg_x = __rg_a.get(__rg_i); let __rg_y = __rg_b.get(__rg_i); if __rg_x < __rg_y { __rg_ord = -1; break; } if __rg_x > __rg_y { __rg_ord = 1; break; } } if __rg_ord != 0 { __rg_ord } else if __rg_na < __rg_nb { -1i64 } else if __rg_na > __rg_nb { 1i64 } else { 0i64 } };

return t_30.clone();
}
8 => {
t_22 = (-1i64);
return t_22.clone();
}
9 => {
pc = 10;
}
10 => {
t_23 = (v_7_g_av).load();

t_24 = (v_10_g_bv).load();

t_25 = (t_23 > t_24);
pc = if t_25 { 11 } else { 12 };
}
11 => {
t_26 = (1i64);
return t_26.clone();
}
12 => {
pc = 13;
}
13 => {
t_27 = (0i64);
return t_27.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
