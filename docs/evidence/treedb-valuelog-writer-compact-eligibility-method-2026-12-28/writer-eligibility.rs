pub fn s_1_g_allowsCompactLeafLogPayload<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_w: crate::go_memory::Ptr<crate::go_memory_types::Record_4>) -> bool {
let mut v_2_g_w = crate::go_memory::Place::new(v_2_g_w);
let mut v_3_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_4_g_tmp_4: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_4> = <crate::go_memory::Ptr<crate::go_memory_types::Record_4>>::default();
let mut t_2: bool = false;
let mut t_3: bool = false;
let mut t_4: crate::go_memory::Ptr<crate::go_memory_types::Record_4> = <crate::go_memory::Ptr<crate::go_memory_types::Record_4>>::default();
let mut t_5: crate::go_memory::Ptr<crate::go_memory_types::Record_102> = <crate::go_memory::Ptr<crate::go_memory_types::Record_102>>::default();
let mut t_6: bool = false;
let mut t_7: bool = false;
let mut t_8: bool = false;
let mut t_9: crate::go_memory::Ptr<crate::go_memory_types::Record_4> = <crate::go_memory::Ptr<crate::go_memory_types::Record_4>>::default();
let mut t_10: u32 = 0;
let mut t_11: crate::go_memory::Ptr<crate::go_memory_types::Record_4> = <crate::go_memory::Ptr<crate::go_memory_types::Record_4>>::default();
let mut t_12: crate::go_memory::Ptr<crate::go_memory_types::Record_102> = <crate::go_memory::Ptr<crate::go_memory_types::Record_102>>::default();
let mut t_13: crate::go_callable::Func<(), Vec<u8>> = crate::go_callable::Func::default();
let mut t_14: Vec<u8> = Vec::new();
let mut t_15: bool = false;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_w).load();

t_2 = (t_1).is_nil();

v_4_g_tmp_4 = crate::go_memory::Place::new(<bool>::default());

t_3 = false;
(v_4_g_tmp_4).store((t_3).clone());

pc = if t_2 { 3 } else { 2 };
}
2 => {
t_4 = (v_2_g_w).load();

t_5 = (((t_4).deref_place()).field(13, |v| &v.f_13_g_f, |v| &mut v.f_13_g_f)).load();

t_6 = (t_5).is_nil();

(v_4_g_tmp_4).store((t_6).clone());

pc = 4;
}
3 => {
(v_4_g_tmp_4).store((t_2).clone());

pc = 4;
}
4 => {
t_7 = (v_4_g_tmp_4).load();

pc = if t_7 { 5 } else { 6 };
}
5 => {
t_8 = false;
return t_8.clone();
}
6 => {
pc = 7;
}
7 => {
t_9 = (v_2_g_w).load();

t_10 = (((t_9).deref_place()).field(33, |v| &v.f_33_g_fileID, |v| &mut v.f_33_g_fileID)).load();

t_11 = (v_2_g_w).load();

t_12 = (((t_11).deref_place()).field(13, |v| &v.f_13_g_f, |v| &mut v.f_13_g_f)).load();

t_13 = { let _g_receiver = t_12.clone(); crate::go_callable::Func::new(move |(): ()| Cut::metadata_name_6(_g_receiver.clone())) };

t_14 = t_13.call_or((), crate::go_callable::nil_call);

t_15 = Cut::cut_5(t_10.clone(), t_14.clone());

return t_15.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
