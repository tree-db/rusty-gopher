pub fn s_1_g_allowsCompactLeafLogPayload<Cut: crate::go_root_observation_abi::RootCuts>(mut v_2_g_fileID: u32, mut v_3_g_path: Vec<u8>) -> bool {
let mut v_2_g_fileID = crate::go_memory::Place::new(v_2_g_fileID);
let mut v_3_g_path = crate::go_memory::Place::new(v_3_g_path);
let mut v_4_g_: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_6_g_tmp_6: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_7_g_tmp_7: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_8_g_i: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_10_g_tmp_10: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_11_g_tmp_11: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_12_g_tmp_12: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_13_g_tmp_13: crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);
let mut v_15_g_volume: crate::go_memory::Place<Vec<u8>> = crate::go_memory::Place::new(Vec::new());
let mut v_17_g_tail: crate::go_memory::Place<Vec<u8>> = crate::go_memory::Place::new(Vec::new());
let mut t_1: u32 = 0;
let mut t_2: bool = false;
let mut t_3: bool = false;
let mut t_4: bool = false;
let mut t_5: Vec<u8> = Vec::new();
let mut t_6: Vec<u8> = Vec::new();
let mut t_7: bool = false;
let mut t_8: bool = false;
let mut t_9: bool = false;
let mut t_10: bool = false;
let mut t_11: bool = false;
let mut t_12: Vec<u8> = Vec::new();
let mut t_13: i64 = 0;
let mut t_14: u8 = 0;
let mut t_15: u8 = 0;
let mut t_16: bool = false;
let mut t_17: bool = false;
let mut t_18: Vec<u8> = Vec::new();
let mut t_19: u8 = 0;
let mut t_20: i64 = 0;
let mut t_21: i64 = 0;
let mut t_22: i64 = 0;
let mut t_23: bool = false;
let mut t_24: bool = false;
let mut t_25: Vec<u8> = Vec::new();
let mut t_26: i64 = 0;
let mut t_27: i64 = 0;
let mut t_28: i64 = 0;
let mut t_29: Vec<u8> = Vec::new();
let mut t_30: Vec<u8> = Vec::new();
let mut t_31: bool = false;
let mut t_32: bool = false;
let mut t_33: bool = false;
let mut t_34: Vec<u8> = Vec::new();
let mut t_35: i64 = 0;
let mut t_36: i64 = 0;
let mut t_37: i64 = 0;
let mut t_38: Vec<u8> = Vec::new();
let mut t_39: Vec<u8> = Vec::new();
let mut t_40: bool = false;
let mut t_41: bool = false;
let mut t_42: bool = false;
let mut t_43: Vec<u8> = Vec::new();
let mut t_44: i64 = 0;
let mut t_45: i64 = 0;
let mut t_46: i64 = 0;
let mut t_47: Vec<u8> = Vec::new();
let mut t_48: Vec<u8> = Vec::new();
let mut t_49: bool = false;
let mut t_50: bool = false;
let mut t_51: bool = false;
let mut t_52: Vec<u8> = Vec::new();
let mut t_53: i64 = 0;
let mut t_54: Vec<u8> = Vec::new();
let mut t_55: Vec<u8> = Vec::new();
let mut t_56: bool = false;
let mut t_57: bool = false;
let mut t_58: bool = false;
let mut t_59: Vec<u8> = Vec::new();
let mut t_60: Vec<u8> = Vec::new();
let mut t_61: Vec<u8> = Vec::new();
let mut t_62: Vec<u8> = Vec::new();
let mut t_63: bool = false;
let mut t_64: Vec<u8> = Vec::new();
let mut t_65: Vec<u8> = Vec::new();
let mut t_66: i64 = 0;
let mut t_67: Vec<u8> = Vec::new();
let mut t_68: Vec<u8> = Vec::new();
let mut t_69: Vec<u8> = Vec::new();
let mut t_70: Vec<u8> = Vec::new();
let mut t_71: bool = false;
let mut t_72: Vec<u8> = Vec::new();
let mut t_73: Vec<u8> = Vec::new();
let mut t_74: Vec<u8> = Vec::new();
let mut t_75: Vec<u8> = Vec::new();
let mut t_76: Vec<u8> = Vec::new();
let mut t_77: bool = false;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_fileID).load();

t_2 = Cut::cut_g_isLeafLogFileID_c738698e31ea4101(t_1.clone());

t_3 = !t_2;
v_6_g_tmp_6 = crate::go_memory::Place::new(<bool>::default());

t_4 = false;
(v_6_g_tmp_6).store((t_4).clone());

pc = if t_3 { 3 } else { 2 };
}
2 => {
t_5 = (v_3_g_path).load();

t_6 = b"".to_vec();
t_7 = (t_5 == t_6);
(v_6_g_tmp_6).store((t_7).clone());

pc = 4;
}
3 => {
(v_6_g_tmp_6).store((t_3).clone());

pc = 4;
}
4 => {
t_8 = (v_6_g_tmp_6).load();

pc = if t_8 { 5 } else { 6 };
}
5 => {
t_9 = false;
return t_9.clone();
}
6 => {
pc = 7;
}
7 => {
t_10 = true;
v_7_g_tmp_7 = crate::go_memory::Place::new(<bool>::default());

t_11 = false;
(v_7_g_tmp_7).store((t_11).clone());

pc = if t_10 { 8 } else { 9 };
}
8 => {
t_12 = (v_3_g_path).load();

t_13 = (0i64);
t_14 = *(t_12).get(usize::try_from(i64::try_from(t_13.clone()).unwrap_or(-1)).expect("string index out of range")).expect("string index out of range");

t_15 = (47u8);
t_16 = (t_14 == t_15);
(v_7_g_tmp_7).store((t_16).clone());

pc = 10;
}
9 => {
(v_7_g_tmp_7).store((t_10).clone());

pc = 10;
}
10 => {
t_17 = (v_7_g_tmp_7).load();

pc = if t_17 { 11 } else { 12 };
}
11 => {
t_18 = (v_3_g_path).load();

t_19 = (47u8);
t_20 = Cut::cut_g_LastIndexByte_30bad9ba470d7245(t_18.clone(), t_19.clone());

v_8_g_i = crate::go_memory::Place::new(<i64>::default());

(v_8_g_i).store((t_20).clone());

t_21 = (v_8_g_i).load();

t_22 = (9i64);
t_23 = (t_21 > t_22);
v_10_g_tmp_10 = crate::go_memory::Place::new(<bool>::default());

t_24 = false;
(v_10_g_tmp_10).store((t_24).clone());

pc = if t_23 { 14 } else { 15 };
}
12 => {
pc = 13;
}
13 => {
t_59 = (v_3_g_path).load();

t_60 = Cut::cut_g_VolumeName_c5fa39302c9412a2(t_59.clone());

v_15_g_volume = crate::go_memory::Place::new(<Vec<u8>>::default());

(v_15_g_volume).store((t_60).clone());

t_61 = (v_15_g_volume).load();

t_62 = b"".to_vec();
t_63 = (t_61 != t_62);
pc = if t_63 { 29 } else { 30 };
}
14 => {
t_25 = (v_3_g_path).load();

t_26 = (v_8_g_i).load();

t_27 = (1i64);
t_28 = t_26.wrapping_add(t_27);
t_29 = { let __rg_bytes = &(t_25); let lo = usize::try_from(i64::try_from(t_28.clone()).unwrap_or(-1)).expect("string bounds out of range"); let hi = usize::try_from(i64::try_from(__rg_bytes.len()).expect("Go string length overflow")).expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() };

t_30 = b"".to_vec();
t_31 = (t_29 != t_30);
(v_10_g_tmp_10).store((t_31).clone());

pc = 16;
}
15 => {
(v_10_g_tmp_10).store((t_23).clone());

pc = 16;
}
16 => {
t_32 = (v_10_g_tmp_10).load();

v_11_g_tmp_11 = crate::go_memory::Place::new(<bool>::default());

t_33 = false;
(v_11_g_tmp_11).store((t_33).clone());

pc = if t_32 { 17 } else { 18 };
}
17 => {
t_34 = (v_3_g_path).load();

t_35 = (v_8_g_i).load();

t_36 = (1i64);
t_37 = t_35.wrapping_add(t_36);
t_38 = { let __rg_bytes = &(t_34); let lo = usize::try_from(i64::try_from(t_37.clone()).unwrap_or(-1)).expect("string bounds out of range"); let hi = usize::try_from(i64::try_from(__rg_bytes.len()).expect("Go string length overflow")).expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() };

t_39 = b".".to_vec();
t_40 = (t_38 != t_39);
(v_11_g_tmp_11).store((t_40).clone());

pc = 19;
}
18 => {
(v_11_g_tmp_11).store((t_32).clone());

pc = 19;
}
19 => {
t_41 = (v_11_g_tmp_11).load();

v_12_g_tmp_12 = crate::go_memory::Place::new(<bool>::default());

t_42 = false;
(v_12_g_tmp_12).store((t_42).clone());

pc = if t_41 { 20 } else { 21 };
}
20 => {
t_43 = (v_3_g_path).load();

t_44 = (v_8_g_i).load();

t_45 = (1i64);
t_46 = t_44.wrapping_add(t_45);
t_47 = { let __rg_bytes = &(t_43); let lo = usize::try_from(i64::try_from(t_46.clone()).unwrap_or(-1)).expect("string bounds out of range"); let hi = usize::try_from(i64::try_from(__rg_bytes.len()).expect("Go string length overflow")).expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() };

t_48 = b"..".to_vec();
t_49 = (t_47 != t_48);
(v_12_g_tmp_12).store((t_49).clone());

pc = 22;
}
21 => {
(v_12_g_tmp_12).store((t_41).clone());

pc = 22;
}
22 => {
t_50 = (v_12_g_tmp_12).load();

v_13_g_tmp_13 = crate::go_memory::Place::new(<bool>::default());

t_51 = false;
(v_13_g_tmp_13).store((t_51).clone());

pc = if t_50 { 23 } else { 24 };
}
23 => {
t_52 = (v_3_g_path).load();

t_53 = (v_8_g_i).load();

t_54 = { let __rg_bytes = &(t_52); let lo = usize::try_from(0i64).expect("string bounds out of range"); let hi = usize::try_from(i64::try_from(t_53.clone()).unwrap_or(-1)).expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() };

t_55 = b"/leaf_vlog".to_vec();
t_56 = Cut::cut_g_HasSuffix_7fb03f998f25c936(t_54.clone(), t_55.clone());

(v_13_g_tmp_13).store((t_56).clone());

pc = 25;
}
24 => {
(v_13_g_tmp_13).store((t_50).clone());

pc = 25;
}
25 => {
t_57 = (v_13_g_tmp_13).load();

pc = if t_57 { 26 } else { 27 };
}
26 => {
t_58 = true;
return t_58.clone();
}
27 => {
pc = 28;
}
28 => {
pc = 13;
}
29 => {
t_64 = (v_3_g_path).load();

t_65 = (v_15_g_volume).load();

t_66 = (t_65.len() as i64);
t_67 = { let __rg_bytes = &(t_64); let lo = usize::try_from(i64::try_from(t_66.clone()).unwrap_or(-1)).expect("string bounds out of range"); let hi = usize::try_from(i64::try_from(__rg_bytes.len()).expect("Go string length overflow")).expect("string bounds out of range"); __rg_bytes.get(lo..hi).expect("string bounds out of range").to_vec() };

v_17_g_tail = crate::go_memory::Place::new(<Vec<u8>>::default());

(v_17_g_tail).store((t_67).clone());

t_68 = (v_17_g_tail).load();

t_69 = Cut::cut_g_VolumeName_c5fa39302c9412a2(t_68.clone());

t_70 = b"".to_vec();
t_71 = (t_69 == t_70);
pc = if t_71 { 32 } else { 33 };
}
30 => {
pc = 31;
}
31 => {
t_73 = (v_3_g_path).load();

t_74 = Cut::cut_g_Dir_78626d4972f50bb7(t_73.clone());

t_75 = Cut::cut_g_Base_3d05d6f139fd8f02(t_74.clone());

t_76 = b"leaf_vlog".to_vec();
t_77 = (t_75 == t_76);
return t_77.clone();
}
32 => {
t_72 = (v_17_g_tail).load();

(v_3_g_path).store((t_72).clone());

pc = 34;
}
33 => {
pc = 34;
}
34 => {
pc = 31;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
