// Typed Go source counterpart: main.go
pub fn s_1_g_main() -> () {
let mut t_1: u8 = 0;
let mut t_2: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_3: u8 = 0;
let mut t_4: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_5: i64 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (1u8);
t_2 = { let __rg_composite: crate::go_memory::Slice<u8> = crate::go_memory::Slice::make(1, 1); __rg_composite.set(0, (t_1).clone()); __rg_composite };

t_3 = (2u8);
t_4 = { let __rg_composite: crate::go_memory::Slice<u8> = crate::go_memory::Slice::make(1, 1); __rg_composite.set(0, (t_3).clone()); __rg_composite };

t_5 = crate::ir_pkg_1_g_main::s_2_g_sharedPrefixLen(t_2.clone(), t_4.clone());
{ let mut output = Vec::<u8>::new();
output.extend_from_slice(t_5.to_string().as_bytes());
output.push(b'\n');
crate::typed_ir_runtime::write_bytes(&output);
}
return ();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
pub fn s_2_g_sharedPrefixLen(mut v_3_g_a: crate::go_memory::Slice<u8>, mut v_4_g_b: crate::go_memory::Slice<u8>) -> i64 {
let mut v_3_g_a = crate::go_memory::Place::new(v_3_g_a);
let mut v_4_g_b = crate::go_memory::Place::new(v_4_g_b);
let mut v_5_g_: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_7_g_n: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_9_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_10_g_diff: crate::go_memory::Place<u64> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_4: i64 = 0;
let mut t_5: i64 = 0;
let mut t_6: bool = false;
let mut t_7: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_8: i64 = 0;
let mut t_9: i64 = 0;
let mut t_10: i64 = 0;
let mut t_11: i64 = 0;
let mut t_12: i64 = 0;
let mut t_13: i64 = 0;
let mut t_14: bool = false;
let mut t_15: crate::go_memory_types::Record_11 = <crate::go_memory_types::Record_11>::default();
let mut t_16: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_17: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_18: i64 = 0;
let mut t_19: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_20: u64 = 0;
let mut t_21: crate::go_memory_types::Record_11 = <crate::go_memory_types::Record_11>::default();
let mut t_22: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u64> = crate::go_callable::Func::default();
let mut t_23: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_24: i64 = 0;
let mut t_25: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_26: u64 = 0;
let mut t_27: u64 = 0;
let mut t_28: u64 = 0;
let mut t_29: u64 = 0;
let mut t_30: bool = false;
let mut t_31: i64 = 0;
let mut t_32: u64 = 0;
let mut t_33: i64 = 0;
let mut t_34: i64 = 0;
let mut t_35: i64 = 0;
let mut t_36: i64 = 0;
let mut t_37: i64 = 0;
let mut t_38: i64 = 0;
let mut t_39: i64 = 0;
let mut t_40: i64 = 0;
let mut t_41: i64 = 0;
let mut t_42: bool = false;
let mut t_43: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_44: i64 = 0;
let mut t_45: u8 = 0;
let mut t_46: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_47: i64 = 0;
let mut t_48: u8 = 0;
let mut t_49: bool = false;
let mut t_50: i64 = 0;
let mut t_51: i64 = 0;
let mut t_52: i64 = 0;
let mut t_53: i64 = 0;
let mut t_54: i64 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_3_g_a).load();

t_2 = (t_1).len();

v_7_g_n = crate::go_memory::Place::new(<i64>::default());

(v_7_g_n).store((t_2).clone());

t_3 = (v_4_g_b).load();

t_4 = (t_3).len();

t_5 = (v_7_g_n).load();

t_6 = (t_4 < t_5);
pc = if t_6 { 2 } else { 3 };
}
2 => {
t_7 = (v_4_g_b).load();

t_8 = (t_7).len();

(v_7_g_n).store((t_8).clone());

pc = 4;
}
3 => {
pc = 4;
}
4 => {
t_9 = (0i64);
v_9_g_i = crate::go_memory::Place::new(<i64>::default());

(v_9_g_i).store((t_9).clone());

pc = 5;
}
5 => {
t_10 = (v_9_g_i).load();

t_11 = (8i64);
t_12 = t_10.wrapping_add(t_11);
t_13 = (v_7_g_n).load();

t_14 = (t_12 <= t_13);
pc = if t_14 { 6 } else { 8 };
}
6 => {
t_15 = <crate::go_memory_types::Record_11>::default();

t_16 = { let receiver = (t_15).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_17 = (v_3_g_a).load();

t_18 = (v_9_g_i).load();

t_19 = (t_17).view(Some(i64::try_from(t_18.clone()).unwrap_or(-1)), None, None);

t_20 = t_16.call_or((t_19.clone(),), crate::go_callable::nil_call);

t_21 = <crate::go_memory_types::Record_11>::default();

t_22 = { let receiver = (t_21).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u64>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u64 { let _ = &receiver; let _ = args.0.get(7); u64::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3), args.0.get(4), args.0.get(5), args.0.get(6), args.0.get(7)]) }) };

t_23 = (v_4_g_b).load();

t_24 = (v_9_g_i).load();

t_25 = (t_23).view(Some(i64::try_from(t_24.clone()).unwrap_or(-1)), None, None);

t_26 = t_22.call_or((t_25.clone(),), crate::go_callable::nil_call);

t_27 = (t_20 ^ t_26);
v_10_g_diff = crate::go_memory::Place::new(<u64>::default());

(v_10_g_diff).store((t_27).clone());

t_28 = (v_10_g_diff).load();

t_29 = (0u64);
t_30 = (t_28 != t_29);
pc = if t_30 { 9 } else { 10 };
}
7 => {
pc = 5;
}
8 => {
pc = 12;
}
9 => {
t_31 = (v_9_g_i).load();

t_32 = (v_10_g_diff).load();

t_33 = (t_32.trailing_zeros() as i64);

t_34 = (3i64);
t_35 = { if t_34 < 0 { panic!("negative Go shift count"); } if (t_34 as u128) >= (i64::BITS as u128) { if t_33 < 0 { -1 } else { 0 } } else { t_33 >> (t_34 as u32) } };
t_36 = t_31.wrapping_add(t_35);
return t_36.clone();
}
10 => {
pc = 11;
}
11 => {
t_37 = (8i64);
t_38 = (v_9_g_i).load();

t_39 = t_38.wrapping_add(t_37);
(v_9_g_i).store((t_39).clone());

pc = 7;
}
12 => {
t_40 = (v_9_g_i).load();

t_41 = (v_7_g_n).load();

t_42 = (t_40 < t_41);
pc = if t_42 { 13 } else { 15 };
}
13 => {
t_43 = (v_3_g_a).load();

t_44 = (v_9_g_i).load();

t_45 = ((t_43).index_place(i64::try_from(t_44.clone()).unwrap_or(-1))).load();

t_46 = (v_4_g_b).load();

t_47 = (v_9_g_i).load();

t_48 = ((t_46).index_place(i64::try_from(t_47.clone()).unwrap_or(-1))).load();

t_49 = (t_45 != t_48);
pc = if t_49 { 16 } else { 17 };
}
14 => {
t_51 = (v_9_g_i).load();

t_52 = (1i64);
t_53 = t_51.wrapping_add(t_52);
(v_9_g_i).store((t_53).clone());

pc = 12;
}
15 => {
t_54 = (v_7_g_n).load();

return t_54.clone();
}
16 => {
t_50 = (v_9_g_i).load();

return t_50.clone();
}
17 => {
pc = 18;
}
18 => {
pc = 14;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
