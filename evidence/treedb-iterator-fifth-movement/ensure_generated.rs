pub fn s_1_g_ensureScratch(mut v_2_g_s: crate::go_memory::Ptr<crate::go_ensure_types::Record_6>, mut v_3_g_size: i64) -> crate::go_memory::Slice<u8> {
let mut v_2_g_s = crate::go_memory::Place::new(v_2_g_s);
let mut v_3_g_size = crate::go_memory::Place::new(v_3_g_size);
let mut v_4_g_: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut t_1: i64 = 0;
let mut t_2: i64 = 0;
let mut t_3: bool = false;
let mut t_4: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_5: crate::go_memory::Ptr<crate::go_ensure_types::Record_6> = <crate::go_memory::Ptr<crate::go_ensure_types::Record_6>>::default();
let mut t_6: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_7: i64 = 0;
let mut t_8: i64 = 0;
let mut t_9: bool = false;
let mut t_10: crate::go_memory::Ptr<crate::go_ensure_types::Record_6> = <crate::go_memory::Ptr<crate::go_ensure_types::Record_6>>::default();
let mut t_11: bool = false;
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: crate::go_memory::Ptr<crate::go_ensure_types::Record_6> = <crate::go_memory::Ptr<crate::go_ensure_types::Record_6>>::default();
let mut t_14: i64 = 0;
let mut t_15: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_16: crate::go_memory::Ptr<crate::go_ensure_types::Record_6> = <crate::go_memory::Ptr<crate::go_ensure_types::Record_6>>::default();
let mut t_17: crate::go_memory::Ptr<crate::go_ensure_types::Record_6> = <crate::go_memory::Ptr<crate::go_ensure_types::Record_6>>::default();
let mut t_18: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_19: i64 = 0;
let mut t_20: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_21: crate::go_memory::Ptr<crate::go_ensure_types::Record_6> = <crate::go_memory::Ptr<crate::go_ensure_types::Record_6>>::default();
let mut t_22: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_3_g_size).load();

t_2 = (0i64);
t_3 = (t_1 == t_2);
pc = if t_3 { 2 } else { 3 };
}
2 => {
t_4 = { let __rg_composite: crate::go_memory::Slice<u8> = crate::go_memory::Slice::make(0, 0); __rg_composite };

return t_4.clone();
}
3 => {
pc = 4;
}
4 => {
t_5 = (v_2_g_s).load();

t_6 = (((t_5).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).load();

t_7 = (t_6).cap();

t_8 = (v_3_g_size).load();

t_9 = (t_7 < t_8);
pc = if t_9 { 5 } else { 6 };
}
5 => {
t_10 = (v_2_g_s).load();

t_11 = (((t_10).deref_place()).field(12, |v| &v.f_12_g_fixedScratch, |v| &mut v.f_12_g_fixedScratch)).load();

pc = if t_11 { 8 } else { 9 };
}
6 => {
pc = 7;
}
7 => {
t_16 = (v_2_g_s).load();

t_17 = (v_2_g_s).load();

t_18 = (((t_17).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).load();

t_19 = (v_3_g_size).load();

t_20 = (t_18).view(None, Some(i64::try_from(t_19.clone()).unwrap_or(-1)), None);

(((t_16).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).store((t_20).clone());

t_21 = (v_2_g_s).load();

t_22 = (((t_21).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).load();

return t_22.clone();
}
8 => {
t_12 = <crate::go_memory::Slice<u8>>::default();
return t_12.clone();
}
9 => {
pc = 10;
}
10 => {
t_13 = (v_2_g_s).load();

t_14 = (v_3_g_size).load();

t_15 = crate::go_memory::Slice::make(i64::try_from(t_14.clone()).unwrap_or(-1), i64::try_from(t_14.clone()).unwrap_or(-1));

(((t_13).deref_place()).field(11, |v| &v.f_11_g_keyScratch, |v| &mut v.f_11_g_keyScratch)).store((t_15).clone());

pc = 7;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
