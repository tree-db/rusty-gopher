pub fn s_1_g_setKey(mut v_2_g_s: crate::go_memory::Ptr<crate::go_setkey_types::Record_8>, mut v_3_g_index: u16, mut v_4_g_key: crate::go_memory::Slice<u8>, mut v_5_g_flags: u8, mut v_6_g_keyStart: i64, mut v_7_g_keyEnd: i64, mut v_8_g_inScratch: bool) -> () {
let mut v_2_g_s = crate::go_memory::Place::new(v_2_g_s);
let mut v_3_g_index = crate::go_memory::Place::new(v_3_g_index);
let mut v_4_g_key = crate::go_memory::Place::new(v_4_g_key);
let mut v_5_g_flags = crate::go_memory::Place::new(v_5_g_flags);
let mut v_6_g_keyStart = crate::go_memory::Place::new(v_6_g_keyStart);
let mut v_7_g_keyEnd = crate::go_memory::Place::new(v_7_g_keyEnd);
let mut v_8_g_inScratch = crate::go_memory::Place::new(v_8_g_inScratch);
let mut t_1: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_2: u16 = 0;
let mut t_3: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_4: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_5: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_6: u8 = 0;
let mut t_7: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_8: bool = false;
let mut t_9: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_10: i64 = 0;
let mut t_11: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_12: i64 = 0;
let mut t_13: crate::go_memory::Ptr<crate::go_setkey_types::Record_8> = <crate::go_memory::Ptr<crate::go_setkey_types::Record_8>>::default();
let mut t_14: bool = false;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_s).load();

t_2 = (v_3_g_index).load();

(((t_1).deref_place()).field(15, |v| &v.f_15_g_index, |v| &mut v.f_15_g_index)).store((t_2).clone());

t_3 = (v_2_g_s).load();

t_4 = (v_4_g_key).load();

(((t_3).deref_place()).field(13, |v| &v.f_13_g_key, |v| &mut v.f_13_g_key)).store((t_4).clone());

t_5 = (v_2_g_s).load();

t_6 = (v_5_g_flags).load();

(((t_5).deref_place()).field(14, |v| &v.f_14_g_flags, |v| &mut v.f_14_g_flags)).store((t_6).clone());

t_7 = (v_2_g_s).load();

t_8 = true;
(((t_7).deref_place()).field(16, |v| &v.f_16_g_keyValid, |v| &mut v.f_16_g_keyValid)).store((t_8).clone());

t_9 = (v_2_g_s).load();

t_10 = (v_6_g_keyStart).load();

(((t_9).deref_place()).field(17, |v| &v.f_17_g_keyStart, |v| &mut v.f_17_g_keyStart)).store((t_10).clone());

t_11 = (v_2_g_s).load();

t_12 = (v_7_g_keyEnd).load();

(((t_11).deref_place()).field(18, |v| &v.f_18_g_keyEnd, |v| &mut v.f_18_g_keyEnd)).store((t_12).clone());

t_13 = (v_2_g_s).load();

t_14 = (v_8_g_inScratch).load();

(((t_13).deref_place()).field(10, |v| &v.f_10_g_keyInScratch, |v| &mut v.f_10_g_keyInScratch)).store((t_14).clone());

return ();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
