pub fn s_1_g_stripFrameSummaryTrailerBytes(mut v_2_g_afterPrefix: crate::go_memory::Slice<u8>, mut v_3_g_flags: u8, _g_focused_caller_error: crate::go_interface::InterfaceValue) -> (crate::go_memory::Slice<u8>, crate::go_memory::Slice<u8>, crate::go_interface::InterfaceValue) {
let mut v_2_g_afterPrefix = crate::go_memory::Place::new(v_2_g_afterPrefix);
let mut v_3_g_flags = crate::go_memory::Place::new(v_3_g_flags);
let mut v_4_g_framePayload: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_5_g_summaryEnvelope: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_6_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_9_g_trailerLen: crate::go_memory::Place<u32> = crate::go_memory::Place::new(0);
let mut v_12_g_payloadEnd: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_3: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_4: u8 = 0;
let mut t_5: u8 = 0;
let mut t_6: u8 = 0;
let mut t_7: u8 = 0;
let mut t_8: bool = false;
let mut t_9: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_10: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_11: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_12: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_13: i64 = 0;
let mut t_14: i64 = 0;
let mut t_15: bool = false;
let mut t_16: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_17: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_18: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_19: crate::go_memory_types::Record_11 = <crate::go_memory_types::Record_11>::default();
let mut t_20: crate::go_callable::Func<(crate::go_memory::Slice<u8>,), u32> = crate::go_callable::Func::default();
let mut t_21: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_22: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_23: i64 = 0;
let mut t_24: i64 = 0;
let mut t_25: i64 = 0;
let mut t_26: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_27: u32 = 0;
let mut t_28: u32 = 0;
let mut t_29: u32 = 0;
let mut t_30: bool = false;
let mut t_31: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_32: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_33: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_34: u32 = 0;
let mut t_35: u64 = 0;
let mut t_36: u64 = 0;
let mut t_37: u64 = 0;
let mut t_38: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_39: i64 = 0;
let mut t_40: u64 = 0;
let mut t_41: bool = false;
let mut t_42: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_43: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_44: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_45: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_46: i64 = 0;
let mut t_47: i64 = 0;
let mut t_48: i64 = 0;
let mut t_49: u32 = 0;
let mut t_50: i64 = 0;
let mut t_51: i64 = 0;
let mut t_52: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_53: i64 = 0;
let mut t_54: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_55: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_56: i64 = 0;
let mut t_57: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_58: i64 = 0;
let mut t_59: i64 = 0;
let mut t_60: i64 = 0;
let mut t_61: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_62: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
v_4_g_framePayload = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_1 = <crate::go_memory::Slice<u8>>::default();
(v_4_g_framePayload).store((t_1).clone());

v_5_g_summaryEnvelope = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_2 = <crate::go_memory::Slice<u8>>::default();
(v_5_g_summaryEnvelope).store((t_2).clone());

v_6_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

t_3 = crate::go_interface::InterfaceValue::nil();
(v_6_g_err).store((t_3).clone());

t_4 = (v_3_g_flags).load();

t_5 = (4u8);
t_6 = (t_4 & t_5);
t_7 = (0u8);
t_8 = (t_6 == t_7);
pc = if t_8 { 2 } else { 3 };
}
2 => {
t_9 = (v_2_g_afterPrefix).load();

t_10 = <crate::go_memory::Slice<u8>>::default();
t_11 = crate::go_interface::InterfaceValue::nil();
(v_4_g_framePayload).store((t_9).clone());

(v_5_g_summaryEnvelope).store((t_10).clone());

(v_6_g_err).store((t_11).clone());

return (v_4_g_framePayload.load(), v_5_g_summaryEnvelope.load(), v_6_g_err.load());
}
3 => {
pc = 4;
}
4 => {
t_12 = (v_2_g_afterPrefix).load();

t_13 = (t_12).len();

t_14 = (4i64);
t_15 = (t_13 < t_14);
pc = if t_15 { 5 } else { 6 };
}
5 => {
t_16 = <crate::go_memory::Slice<u8>>::default();
t_17 = <crate::go_memory::Slice<u8>>::default();
t_18 = _g_focused_caller_error.clone();

(v_4_g_framePayload).store((t_16).clone());

(v_5_g_summaryEnvelope).store((t_17).clone());

(v_6_g_err).store((t_18).clone());

return (v_4_g_framePayload.load(), v_5_g_summaryEnvelope.load(), v_6_g_err.load());
}
6 => {
pc = 7;
}
7 => {
t_19 = <crate::go_memory_types::Record_11>::default();

t_20 = { let receiver = (t_19).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>,),u32>::new(move |args: (crate::go_memory::Slice<u8>,)| -> u32 { let _ = &receiver; let _ = args.0.get(3); u32::from_le_bytes([args.0.get(0), args.0.get(1), args.0.get(2), args.0.get(3)]) }) };

t_21 = (v_2_g_afterPrefix).load();

t_22 = (v_2_g_afterPrefix).load();

t_23 = (t_22).len();

t_24 = (4i64);
t_25 = t_23.wrapping_sub(t_24);
t_26 = (t_21).view(Some(i64::try_from(t_25.clone()).unwrap_or(-1)), None, None);

t_27 = t_20.call_or((t_26.clone(),), crate::go_callable::nil_call);

v_9_g_trailerLen = crate::go_memory::Place::new(<u32>::default());

(v_9_g_trailerLen).store((t_27).clone());

t_28 = (v_9_g_trailerLen).load();

t_29 = (0u32);
t_30 = (t_28 == t_29);
pc = if t_30 { 8 } else { 9 };
}
8 => {
t_31 = <crate::go_memory::Slice<u8>>::default();
t_32 = <crate::go_memory::Slice<u8>>::default();
t_33 = _g_focused_caller_error.clone();

(v_4_g_framePayload).store((t_31).clone());

(v_5_g_summaryEnvelope).store((t_32).clone());

(v_6_g_err).store((t_33).clone());

return (v_4_g_framePayload.load(), v_5_g_summaryEnvelope.load(), v_6_g_err.load());
}
9 => {
pc = 10;
}
10 => {
t_34 = (v_9_g_trailerLen).load();

t_35 = (t_34 as u64);
t_36 = (4u64);
t_37 = t_35.wrapping_add(t_36);
t_38 = (v_2_g_afterPrefix).load();

t_39 = (t_38).len();

t_40 = (t_39 as u64);
t_41 = (t_37 > t_40);
pc = if t_41 { 11 } else { 12 };
}
11 => {
t_42 = <crate::go_memory::Slice<u8>>::default();
t_43 = <crate::go_memory::Slice<u8>>::default();
t_44 = _g_focused_caller_error.clone();

(v_4_g_framePayload).store((t_42).clone());

(v_5_g_summaryEnvelope).store((t_43).clone());

(v_6_g_err).store((t_44).clone());

return (v_4_g_framePayload.load(), v_5_g_summaryEnvelope.load(), v_6_g_err.load());
}
12 => {
pc = 13;
}
13 => {
t_45 = (v_2_g_afterPrefix).load();

t_46 = (t_45).len();

t_47 = (4i64);
t_48 = t_46.wrapping_sub(t_47);
t_49 = (v_9_g_trailerLen).load();

t_50 = (t_49 as i64);
t_51 = t_48.wrapping_sub(t_50);
v_12_g_payloadEnd = crate::go_memory::Place::new(<i64>::default());

(v_12_g_payloadEnd).store((t_51).clone());

t_52 = (v_2_g_afterPrefix).load();

t_53 = (v_12_g_payloadEnd).load();

t_54 = (t_52).view(None, Some(i64::try_from(t_53.clone()).unwrap_or(-1)), None);

t_55 = (v_2_g_afterPrefix).load();

t_56 = (v_12_g_payloadEnd).load();

t_57 = (v_2_g_afterPrefix).load();

t_58 = (t_57).len();

t_59 = (4i64);
t_60 = t_58.wrapping_sub(t_59);
t_61 = (t_55).view(Some(i64::try_from(t_56.clone()).unwrap_or(-1)), Some(i64::try_from(t_60.clone()).unwrap_or(-1)), None);

t_62 = crate::go_interface::InterfaceValue::nil();
(v_4_g_framePayload).store((t_54).clone());

(v_5_g_summaryEnvelope).store((t_61).clone());

(v_6_g_err).store((t_62).clone());

return (v_4_g_framePayload.load(), v_5_g_summaryEnvelope.load(), v_6_g_err.load());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
