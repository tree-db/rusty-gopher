pub fn s_1_g_prepareLeafSummaryTrailer<Cut: crate::go_root_cut_abi::RootCuts>(mut v_2_g_w: crate::go_memory::Ptr<crate::go_memory_types::Record_14>, mut v_3_g_records: crate::go_memory::Slice<crate::go_memory_types::Record_3>, mut v_4_g_start: i64, mut v_5_g_baseBodyLen: i64) -> (crate::go_memory::Slice<u8>, bool, crate::go_interface::InterfaceValue) {
let mut v_2_g_w = crate::go_memory::Place::new(v_2_g_w);
let mut v_3_g_records = crate::go_memory::Place::new(v_3_g_records);
let mut v_4_g_start = crate::go_memory::Place::new(v_4_g_start);
let mut v_5_g_baseBodyLen = crate::go_memory::Place::new(v_5_g_baseBodyLen);
let mut v_6_g_trailer: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_7_g_ok: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_8_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_10_g_raw: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_11_g_hasSummary: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_14_g_extra: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_16_g_tmp_16: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_17_g_tmp_17: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_18_g_bodyLen: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_20_g_tmp_20: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: bool = false;
let mut t_3: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_4: crate::go_memory::Ptr<crate::go_memory_types::Record_14> = <crate::go_memory::Ptr<crate::go_memory_types::Record_14>>::default();
let mut t_5: crate::go_callable::Func<(), bool> = crate::go_callable::Func::default();
let mut t_6: bool = false;
let mut t_7: bool = false;
let mut t_8: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_9: bool = false;
let mut t_10: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_11: crate::go_memory::Ptr<crate::go_memory_types::Record_14> = <crate::go_memory::Ptr<crate::go_memory_types::Record_14>>::default();
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: i64 = 0;
let mut t_14: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_15: crate::go_memory::Slice<crate::go_memory_types::Record_3> = <crate::go_memory::Slice<crate::go_memory_types::Record_3>>::default();
let mut t_16: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_17: bool = false;
let mut t_18: bool = false;
let mut t_19: bool = false;
let mut t_20: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_21: bool = false;
let mut t_22: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_23: crate::go_memory::Ptr<crate::go_memory_types::Record_14> = <crate::go_memory::Ptr<crate::go_memory_types::Record_14>>::default();
let mut t_24: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_25: i64 = 0;
let mut t_26: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_27: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_28: crate::go_memory::Ptr<crate::go_memory_types::Record_14> = <crate::go_memory::Ptr<crate::go_memory_types::Record_14>>::default();
let mut t_29: crate::go_memory::Ptr<crate::go_memory_types::Record_691> = <crate::go_memory::Ptr<crate::go_memory_types::Record_691>>::default();
let mut t_30: bool = false;
let mut t_31: crate::go_memory::Ptr<crate::go_memory_types::Record_14> = <crate::go_memory::Ptr<crate::go_memory_types::Record_14>>::default();
let mut t_32: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u64), (crate::go_memory::Slice<u8>, crate::go_interface::InterfaceValue)> = crate::go_callable::Func::default();
let mut t_33: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_34: i64 = 0;
let mut t_35: u64 = 0;
let mut t_36: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_37: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_38: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_39: bool = false;
let mut t_40: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_41: bool = false;
let mut t_42: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_43: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_44: i64 = 0;
let mut t_45: i64 = 0;
let mut t_46: i64 = 0;
let mut t_47: i64 = 0;
let mut t_48: i64 = 0;
let mut t_49: bool = false;
let mut t_50: bool = false;
let mut t_51: i64 = 0;
let mut t_52: i64 = 0;
let mut t_53: bool = false;
let mut t_54: bool = false;
let mut t_55: bool = false;
let mut t_56: i64 = 0;
let mut t_57: i64 = 0;
let mut t_58: i64 = 0;
let mut t_59: i64 = 0;
let mut t_60: bool = false;
let mut t_61: bool = false;
let mut t_62: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_63: bool = false;
let mut t_64: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_65: i64 = 0;
let mut t_66: i64 = 0;
let mut t_67: i64 = 0;
let mut t_68: i64 = 0;
let mut t_69: i64 = 0;
let mut t_70: bool = false;
let mut t_71: bool = false;
let mut t_72: i64 = 0;
let mut t_73: i64 = 0;
let mut t_74: i64 = 0;
let mut t_75: i64 = 0;
let mut t_76: i64 = 0;
let mut t_77: bool = false;
let mut t_78: bool = false;
let mut t_79: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_80: bool = false;
let mut t_81: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_82: i64 = 0;
let mut t_83: u32 = 0;
let mut t_84: bool = false;
let mut t_85: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_86: bool = false;
let mut t_87: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_88: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_89: bool = false;
let mut t_90: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
v_6_g_trailer = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_1 = <crate::go_memory::Slice<u8>>::default();
(v_6_g_trailer).store((t_1).clone());

v_7_g_ok = crate::go_memory::Place::new(<bool>::default());

t_2 = false;
(v_7_g_ok).store((t_2).clone());

v_8_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

t_3 = crate::go_interface::InterfaceValue::nil();
(v_8_g_err).store((t_3).clone());

t_4 = (v_2_g_w).load();

t_5 = { let _g_receiver = t_4.clone(); crate::go_callable::Func::new(move |(): ()| Cut::cut_9(_g_receiver.clone())) };

t_6 = t_5.call_or((), crate::go_callable::nil_call);

t_7 = !t_6;
pc = if t_7 { 2 } else { 3 };
}
2 => {
t_8 = <crate::go_memory::Slice<u8>>::default();
t_9 = false;
t_10 = crate::go_interface::InterfaceValue::nil();
(v_6_g_trailer).store((t_8).clone());

(v_7_g_ok).store((t_9).clone());

(v_8_g_err).store((t_10).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
3 => {
pc = 4;
}
4 => {
t_11 = (v_2_g_w).load();

t_12 = (((t_11).deref_place()).field(88, |v| &v.f_88_g_summaryScratch, |v| &mut v.f_88_g_summaryScratch)).load();

t_13 = (0i64);
t_14 = (t_12).view(None, Some(i64::try_from(t_13.clone()).unwrap_or(-1)), None);

t_15 = (v_3_g_records).load();

{ let (_g_call_result_0, _g_call_result_1) = Cut::cut_12(t_14.clone(), t_15.clone());
t_16 = _g_call_result_0;
t_17 = _g_call_result_1;
}

v_10_g_raw = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

v_11_g_hasSummary = crate::go_memory::Place::new(<bool>::default());

(v_10_g_raw).store((t_16).clone());

(v_11_g_hasSummary).store((t_17).clone());

t_18 = (v_11_g_hasSummary).load();

t_19 = !t_18;
pc = if t_19 { 5 } else { 6 };
}
5 => {
t_20 = <crate::go_memory::Slice<u8>>::default();
t_21 = false;
t_22 = crate::go_interface::InterfaceValue::nil();
(v_6_g_trailer).store((t_20).clone());

(v_7_g_ok).store((t_21).clone());

(v_8_g_err).store((t_22).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
6 => {
pc = 7;
}
7 => {
t_23 = (v_2_g_w).load();

t_24 = (v_10_g_raw).load();

t_25 = (0i64);
t_26 = (t_24).view(None, Some(i64::try_from(t_25.clone()).unwrap_or(-1)), None);

(((t_23).deref_place()).field(88, |v| &v.f_88_g_summaryScratch, |v| &mut v.f_88_g_summaryScratch)).store((t_26).clone());

t_27 = (v_10_g_raw).load();

(v_6_g_trailer).store((t_27).clone());

t_28 = (v_2_g_w).load();

t_29 = (((t_28).deref_place()).field(86, |v| &v.f_86_g_cipher, |v| &mut v.f_86_g_cipher)).load();

t_30 = !((t_29).is_nil());

pc = if t_30 { 8 } else { 9 };
}
8 => {
t_31 = (v_2_g_w).load();

t_32 = { let _g_receiver = t_31.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1): (crate::go_memory::Slice<u8>, u64)| Cut::cut_13(_g_receiver.clone(), _g_arg_0, _g_arg_1)) };

t_33 = (v_10_g_raw).load();

t_34 = (v_4_g_start).load();

t_35 = (t_34 as u64);
{ let (_g_call_result_0, _g_call_result_1) = t_32.call_or((t_33.clone(), t_35.clone()), crate::go_callable::nil_call);
t_36 = _g_call_result_0;
t_37 = _g_call_result_1;
}

(v_6_g_trailer).store((t_36).clone());

(v_8_g_err).store((t_37).clone());

t_38 = (v_8_g_err).load();

t_39 = !t_38.is_nil();

pc = if t_39 { 11 } else { 12 };
}
9 => {
pc = 10;
}
10 => {
t_43 = (v_6_g_trailer).load();

t_44 = (t_43).len();

t_45 = (4i64);
t_46 = t_44.wrapping_add(t_45);
v_14_g_extra = crate::go_memory::Place::new(<i64>::default());

(v_14_g_extra).store((t_46).clone());

t_47 = (v_5_g_baseBodyLen).load();

t_48 = (0i64);
t_49 = (t_47 < t_48);
v_16_g_tmp_16 = crate::go_memory::Place::new(<bool>::default());

t_50 = false;
(v_16_g_tmp_16).store((t_50).clone());

pc = if t_49 { 15 } else { 14 };
}
11 => {
t_40 = <crate::go_memory::Slice<u8>>::default();
t_41 = false;
t_42 = (v_8_g_err).load();

(v_6_g_trailer).store((t_40).clone());

(v_7_g_ok).store((t_41).clone());

(v_8_g_err).store((t_42).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
12 => {
pc = 13;
}
13 => {
pc = 10;
}
14 => {
t_51 = (v_14_g_extra).load();

t_52 = (0i64);
t_53 = (t_51 < t_52);
(v_16_g_tmp_16).store((t_53).clone());

pc = 16;
}
15 => {
(v_16_g_tmp_16).store((t_49).clone());

pc = 16;
}
16 => {
t_54 = (v_16_g_tmp_16).load();

v_17_g_tmp_17 = crate::go_memory::Place::new(<bool>::default());

t_55 = false;
(v_17_g_tmp_17).store((t_55).clone());

pc = if t_54 { 18 } else { 17 };
}
17 => {
t_56 = (v_5_g_baseBodyLen).load();

t_57 = (4294967295i64);
t_58 = (v_14_g_extra).load();

t_59 = t_57.wrapping_sub(t_58);
t_60 = (t_56 > t_59);
(v_17_g_tmp_17).store((t_60).clone());

pc = 19;
}
18 => {
(v_17_g_tmp_17).store((t_54).clone());

pc = 19;
}
19 => {
t_61 = (v_17_g_tmp_17).load();

pc = if t_61 { 20 } else { 21 };
}
20 => {
t_62 = <crate::go_memory::Slice<u8>>::default();
t_63 = false;
t_64 = crate::go_interface::InterfaceValue::nil();
(v_6_g_trailer).store((t_62).clone());

(v_7_g_ok).store((t_63).clone());

(v_8_g_err).store((t_64).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
21 => {
pc = 22;
}
22 => {
t_65 = (v_5_g_baseBodyLen).load();

t_66 = (v_14_g_extra).load();

t_67 = t_65.wrapping_add(t_66);
v_18_g_bodyLen = crate::go_memory::Place::new(<i64>::default());

(v_18_g_bodyLen).store((t_67).clone());

t_68 = Cut::read_scalar_19();

t_69 = (0i64);
t_70 = (t_68 > t_69);
v_20_g_tmp_20 = crate::go_memory::Place::new(<bool>::default());

t_71 = false;
(v_20_g_tmp_20).store((t_71).clone());

pc = if t_70 { 23 } else { 24 };
}
23 => {
t_72 = (20i64);
t_73 = (v_18_g_bodyLen).load();

t_74 = t_72.wrapping_add(t_73);
t_75 = t_74.clone();
t_76 = Cut::read_scalar_19();

t_77 = (t_75 > t_76);
(v_20_g_tmp_20).store((t_77).clone());

pc = 25;
}
24 => {
(v_20_g_tmp_20).store((t_70).clone());

pc = 25;
}
25 => {
t_78 = (v_20_g_tmp_20).load();

pc = if t_78 { 26 } else { 27 };
}
26 => {
t_79 = <crate::go_memory::Slice<u8>>::default();
t_80 = false;
t_81 = crate::go_interface::InterfaceValue::nil();
(v_6_g_trailer).store((t_79).clone());

(v_7_g_ok).store((t_80).clone());

(v_8_g_err).store((t_81).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
27 => {
pc = 28;
}
28 => {
t_82 = (v_18_g_bodyLen).load();

t_83 = (t_82 as u32);
t_84 = Cut::cut_21(t_83.clone());

pc = if t_84 { 29 } else { 30 };
}
29 => {
t_85 = <crate::go_memory::Slice<u8>>::default();
t_86 = false;
t_87 = crate::go_interface::InterfaceValue::nil();
(v_6_g_trailer).store((t_85).clone());

(v_7_g_ok).store((t_86).clone());

(v_8_g_err).store((t_87).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
30 => {
pc = 31;
}
31 => {
t_88 = (v_6_g_trailer).load();

t_89 = true;
t_90 = crate::go_interface::InterfaceValue::nil();
(v_6_g_trailer).store((t_88).clone());

(v_7_g_ok).store((t_89).clone());

(v_8_g_err).store((t_90).clone());

return (v_6_g_trailer.load(), v_7_g_ok.load(), v_8_g_err.load());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
