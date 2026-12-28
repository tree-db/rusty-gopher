pub fn s_1_g_ReadLeafFrameValuePtrSummary<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_s: crate::go_memory::Ptr<crate::go_memory_types::Record_19>, mut v_3_g_ptr: crate::go_memory_types::Record_2, mut v_4_g_verifyCRC: bool, mut v_5_g_dst: crate::go_memory::Ptr<crate::go_memory_types::Record_8>) -> (bool, crate::go_interface::InterfaceValue) {
let mut v_2_g_s = crate::go_memory::Place::new(v_2_g_s);
let mut v_3_g_ptr = crate::go_memory::Place::new(v_3_g_ptr);
let mut v_4_g_verifyCRC = crate::go_memory::Place::new(v_4_g_verifyCRC);
let mut v_5_g_dst = crate::go_memory::Place::new(v_5_g_dst);
let mut v_6_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_7_g_: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_9_g_f: crate::go_memory::Place<crate::go_memory::Ptr<crate::go_memory_types::Record_33>> = crate::go_memory::Place::new(<crate::go_memory::Ptr<crate::go_memory_types::Record_33>>::default());
let mut v_10_g_ok: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_19> = <crate::go_memory::Ptr<crate::go_memory_types::Record_19>>::default();
let mut t_2: bool = false;
let mut t_3: bool = false;
let mut t_4: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_5: crate::go_memory::Ptr<crate::go_memory_types::Record_19> = <crate::go_memory::Ptr<crate::go_memory_types::Record_19>>::default();
let mut t_6: crate::go_map::Map<u32, crate::go_memory::Ptr<crate::go_memory_types::Record_33>> = <crate::go_map::Map<u32, crate::go_memory::Ptr<crate::go_memory_types::Record_33>>>::default();
let mut t_7: u32 = 0;
let mut t_8: crate::go_memory::Ptr<crate::go_memory_types::Record_33> = <crate::go_memory::Ptr<crate::go_memory_types::Record_33>>::default();
let mut t_9: bool = false;
let mut t_10: bool = false;
let mut t_11: bool = false;
let mut t_12: bool = false;
let mut t_13: u32 = 0;
let mut t_14: bool = false;
let mut t_15: crate::go_memory::Ptr<crate::go_memory_types::Record_556> = <crate::go_memory::Ptr<crate::go_memory_types::Record_556>>::default();
let mut t_16: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_17: crate::go_memory::Ptr<crate::go_memory_types::Record_33> = <crate::go_memory::Ptr<crate::go_memory_types::Record_33>>::default();
let mut t_18: crate::go_callable::Func<(crate::go_memory_types::Record_2, bool, crate::go_memory::Ptr<crate::go_memory_types::Record_8>), (bool, crate::go_interface::InterfaceValue)> = crate::go_callable::Func::default();
let mut t_19: crate::go_memory_types::Record_2 = <crate::go_memory_types::Record_2>::default();
let mut t_20: bool = false;
let mut t_21: crate::go_memory::Ptr<crate::go_memory_types::Record_8> = <crate::go_memory::Ptr<crate::go_memory_types::Record_8>>::default();
let mut t_22: bool = false;
let mut t_23: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_s).load();

t_2 = (t_1).is_nil();

pc = if t_2 { 2 } else { 3 };
}
2 => {
t_3 = false;
t_4 = Cut::read_caller_error();

return (t_3.clone(), t_4.clone());
}
3 => {
pc = 4;
}
4 => {
t_5 = (v_2_g_s).load();

t_6 = (((t_5).deref_place()).field(3, |v| &v.f_3_g_Files, |v| &mut v.f_3_g_Files)).load();

t_7 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();

{ let (__rg_value, __rg_ok) = (t_6).lookup(&(t_7), &(crate::go_map::KeyOps::new(|_: &u32| {}, |a: &u32, b: &u32| (a == b)))); t_8 = __rg_value; t_9 = __rg_ok; }

v_9_g_f = crate::go_memory::Place::new(<crate::go_memory::Ptr<crate::go_memory_types::Record_33>>::default());

v_10_g_ok = crate::go_memory::Place::new(<bool>::default());

(v_9_g_f).store((t_8).clone());

(v_10_g_ok).store((t_9).clone());

t_10 = (v_10_g_ok).load();

t_11 = !t_10;
pc = if t_11 { 5 } else { 6 };
}
5 => {
t_12 = false;
t_13 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();

t_14 = true;
t_15 = { let mut __rg_composite: crate::go_memory_types::Record_556 = Default::default(); __rg_composite.f_0_g_id = (t_13).clone(); __rg_composite.f_1_g_inSnapshot = (t_14).clone(); crate::go_memory::Ptr::new(__rg_composite) };

t_16 = Cut::box_checked_error_record(t_15.clone());

return (t_12.clone(), t_16.clone());
}
6 => {
pc = 7;
}
7 => {
t_17 = (v_9_g_f).load();

t_18 = { let _g_receiver = t_17.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2): (crate::go_memory_types::Record_2, bool, crate::go_memory::Ptr<crate::go_memory_types::Record_8>)| Cut::cut_selected_213e9cfaf4fb02d5(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2)) };

t_19 = (v_3_g_ptr).load();

t_20 = (v_4_g_verifyCRC).load();

t_21 = (v_5_g_dst).load();

{ let (_g_call_result_0, _g_call_result_1) = t_18.call_or((t_19.clone(), t_20.clone(), t_21.clone()), crate::go_callable::nil_call);
t_22 = _g_call_result_0;
t_23 = _g_call_result_1;
}

return (t_22.clone(), t_23.clone());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
