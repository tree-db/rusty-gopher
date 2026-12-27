pub fn s_1_g_splitFrameSummaryTrailer<Cut: crate::go_root_observation_abi::RootCuts>(mut v_2_g_body: crate::go_memory::Slice<u8>, mut v_3_g_prefixLen: i64, mut v_4_g_flags: u8, _g_observed_caller_error: crate::go_interface::InterfaceValue) -> (crate::go_memory::Slice<u8>, crate::go_memory::Slice<u8>, crate::go_interface::InterfaceValue) {
let mut v_2_g_body = crate::go_memory::Place::new(v_2_g_body);
let mut v_3_g_prefixLen = crate::go_memory::Place::new(v_3_g_prefixLen);
let mut v_4_g_flags = crate::go_memory::Place::new(v_4_g_flags);
let mut v_5_g_framePayload: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_6_g_summaryEnvelope: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_7_g_err: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut v_8_g_tmp_8: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_3: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_4: i64 = 0;
let mut t_5: i64 = 0;
let mut t_6: bool = false;
let mut t_7: bool = false;
let mut t_8: i64 = 0;
let mut t_9: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_10: i64 = 0;
let mut t_11: bool = false;
let mut t_12: bool = false;
let mut t_13: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_14: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_15: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_16: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_17: i64 = 0;
let mut t_18: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_19: u8 = 0;
let mut t_20: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_21: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_22: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
v_5_g_framePayload = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_1 = <crate::go_memory::Slice<u8>>::default();
(v_5_g_framePayload).store((t_1).clone());

v_6_g_summaryEnvelope = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

t_2 = <crate::go_memory::Slice<u8>>::default();
(v_6_g_summaryEnvelope).store((t_2).clone());

v_7_g_err = crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());

t_3 = crate::go_interface::InterfaceValue::nil();
(v_7_g_err).store((t_3).clone());

t_4 = (v_3_g_prefixLen).load();

t_5 = (0i64);
t_6 = (t_4 < t_5);
v_8_g_tmp_8 = crate::go_memory::Place::new(<bool>::default());

t_7 = false;
(v_8_g_tmp_8).store((t_7).clone());

pc = if t_6 { 3 } else { 2 };
}
2 => {
t_8 = (v_3_g_prefixLen).load();

t_9 = (v_2_g_body).load();

t_10 = (t_9).len();

t_11 = (t_8 > t_10);
(v_8_g_tmp_8).store((t_11).clone());

pc = 4;
}
3 => {
(v_8_g_tmp_8).store((t_6).clone());

pc = 4;
}
4 => {
t_12 = (v_8_g_tmp_8).load();

pc = if t_12 { 5 } else { 6 };
}
5 => {
t_13 = <crate::go_memory::Slice<u8>>::default();
t_14 = <crate::go_memory::Slice<u8>>::default();
t_15 = _g_observed_caller_error.clone();

(v_5_g_framePayload).store((t_13).clone());

(v_6_g_summaryEnvelope).store((t_14).clone());

(v_7_g_err).store((t_15).clone());

return (v_5_g_framePayload.load(), v_6_g_summaryEnvelope.load(), v_7_g_err.load());
}
6 => {
pc = 7;
}
7 => {
t_16 = (v_2_g_body).load();

t_17 = (v_3_g_prefixLen).load();

t_18 = (t_16).view(Some(i64::try_from(t_17.clone()).unwrap_or(-1)), None, None);

t_19 = (v_4_g_flags).load();

{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = Cut::cut_g_stripFrameSummaryTrailerBytes_e25a218b35a242c3(t_18.clone(), t_19.clone());
t_20 = _g_call_result_0;
t_21 = _g_call_result_1;
t_22 = _g_call_result_2;
}

(v_5_g_framePayload).store((t_20).clone());

(v_6_g_summaryEnvelope).store((t_21).clone());

(v_7_g_err).store((t_22).clone());

return (v_5_g_framePayload.load(), v_6_g_summaryEnvelope.load(), v_7_g_err.load());
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
