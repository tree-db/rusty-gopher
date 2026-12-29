pub fn s_1_g_leafEntryRevisions<Cut: crate::leaf_revisions_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> bool {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_2: u16 = <u16>::default();
let mut t_3: u16 = <u16>::default();
let mut t_4: bool = false;
let mut t_5: bool = false;
let mut t_6: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_7: crate::go_callable::Func<(), u16> = crate::go_callable::Func::default();
let mut t_8: u16 = 0;
let mut t_9: u16 = 0;
let mut t_10: u16 = 0;
let mut t_11: u16 = 0;
let mut t_12: bool = false;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_n).load();

t_2 = (((t_1).deref_place()).field(2, |v| &v.f_2_g_ptype, |v| &mut v.f_2_g_ptype)).load();

t_3 = (4u16);
t_4 = (t_2 != t_3);
pc = if t_4 { 2 } else { 3 };
}
2 => {
t_5 = false;
return t_5.clone();
}
3 => {
pc = 4;
}
4 => {
t_6 = (v_2_g_n).load();

t_7 = { let _g_receiver = t_6.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_4(_g_receiver.clone())) };

t_8 = t_7.call_or((), crate::go_callable::nil_call);

t_9 = (64u16);
t_10 = (t_8 & t_9);
t_11 = (0u16);
t_12 = (t_10 != t_11);
return t_12.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
