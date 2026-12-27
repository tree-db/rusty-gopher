pub fn s_1_g_Reset(mut v_2_g_s: crate::go_memory::Ptr<crate::go_memory_types::Record_3>) -> () {
let mut v_2_g_s = crate::go_memory::Place::new(v_2_g_s);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_2: bool = false;
let mut t_3: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_4: u8 = 0;
let mut t_5: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_6: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_7: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_8: i64 = 0;
let mut t_9: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_10: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_11: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_12: crate::go_memory::Slice<crate::go_memory_types::Record_9> = <crate::go_memory::Slice<crate::go_memory_types::Record_9>>::default();
let mut t_13: i64 = 0;
let mut t_14: crate::go_memory::Slice<crate::go_memory_types::Record_9> = <crate::go_memory::Slice<crate::go_memory_types::Record_9>>::default();
let mut t_15: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_16: crate::go_memory::Ptr<crate::go_memory_types::Record_3> = <crate::go_memory::Ptr<crate::go_memory_types::Record_3>>::default();
let mut t_17: crate::go_memory::Slice<crate::go_memory_types::Record_12> = <crate::go_memory::Slice<crate::go_memory_types::Record_12>>::default();
let mut t_18: i64 = 0;
let mut t_19: crate::go_memory::Slice<crate::go_memory_types::Record_12> = <crate::go_memory::Slice<crate::go_memory_types::Record_12>>::default();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_s).load();

t_2 = (t_1).is_nil();

pc = if t_2 { 2 } else { 3 };
}
2 => {
return ();
}
3 => {
pc = 4;
}
4 => {
t_3 = (v_2_g_s).load();

t_4 = (0u8);
(((t_3).deref_place()).field(0, |v| &v.f_0_g_K, |v| &mut v.f_0_g_K)).store((t_4).clone());

t_5 = (v_2_g_s).load();

t_6 = (v_2_g_s).load();

t_7 = (((t_6).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).load();

t_8 = (0i64);
t_9 = (t_7).view(None, Some(i64::try_from(t_8.clone()).unwrap_or(-1)), None);

(((t_5).deref_place()).field(1, |v| &v.f_1_g_DistinctFileIDs, |v| &mut v.f_1_g_DistinctFileIDs)).store((t_9).clone());

t_10 = (v_2_g_s).load();

t_11 = (v_2_g_s).load();

t_12 = (((t_11).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).load();

t_13 = (0i64);
t_14 = (t_12).view(None, Some(i64::try_from(t_13.clone()).unwrap_or(-1)), None);

(((t_10).deref_place()).field(2, |v| &v.f_2_g_Entries, |v| &mut v.f_2_g_Entries)).store((t_14).clone());

t_15 = (v_2_g_s).load();

t_16 = (v_2_g_s).load();

t_17 = (((t_16).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).load();

t_18 = (0i64);
t_19 = (t_17).view(None, Some(i64::try_from(t_18.clone()).unwrap_or(-1)), None);

(((t_15).deref_place()).field(3, |v| &v.f_3_g_ptrArena, |v| &mut v.f_3_g_ptrArena)).store((t_19).clone());

return ();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
