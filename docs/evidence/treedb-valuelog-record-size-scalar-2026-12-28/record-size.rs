pub fn s_1_g_recordSizeExceedsMax<Cut: crate::go_root_observation_abi::RootCuts>(mut v_2_g_valueLen: u32) -> bool {
let mut v_3_g_: bool = false;
let mut v_5_g_recordLen: i64 = 0;
let mut t_1: i64 = 0;
let mut t_2: i64 = 0;
let mut t_3: bool = false;
let mut t_4: bool = false;
let mut t_5: i64 = 0;
let mut t_6: u32 = 0;
let mut t_7: i64 = 0;
let mut t_8: i64 = 0;
let mut t_9: i64 = 0;
let mut t_10: i64 = 0;
let mut t_11: bool = false;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = Cut::read_scalar_4();

t_2 = (0i64);
t_3 = (t_1 <= t_2);
pc = if t_3 { 2 } else { 3 };
}
2 => {
t_4 = false;
return t_4.clone();
}
3 => {
pc = 4;
}
4 => {
t_5 = (20i64);
t_6 = v_2_g_valueLen.clone();
t_7 = (t_6 as i64);
t_8 = t_5.wrapping_add(t_7);
v_5_g_recordLen = 0;
v_5_g_recordLen = t_8.clone();
t_9 = v_5_g_recordLen.clone();
t_10 = Cut::read_scalar_4();

t_11 = (t_9 > t_10);
return t_11.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
