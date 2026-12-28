pub fn s_1_g_closure_3<Cut: crate::go_root_cut_abi::RootCuts>(v_4_g_wr: crate::go_memory::Place<crate::go_memory_types::Record_9>, v_5_g_r: crate::go_memory::Place<crate::go_memory_types::Record_22>, mut v_2_g_item: crate::go_memory_types::Record_2, mut v_3_g_ptr: crate::go_memory_types::Record_7) -> () {
let mut v_2_g_item = crate::go_memory::Place::new(v_2_g_item);
let mut v_3_g_ptr = crate::go_memory::Place::new(v_3_g_ptr);
let mut v_7_g_initCap: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut t_1: u32 = 0;
let mut t_2: bool = false;
let mut t_3: bool = false;
let mut t_4: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_5: bool = false;
let mut t_6: i64 = 0;
let mut t_7: i64 = 0;
let mut t_8: i64 = 0;
let mut t_9: i64 = 0;
let mut t_10: i64 = 0;
let mut t_11: bool = false;
let mut t_12: i64 = 0;
let mut t_13: i64 = 0;
let mut t_14: i64 = 0;
let mut t_15: bool = false;
let mut t_16: i64 = 0;
let mut t_17: i64 = 0;
let mut t_18: i64 = 0;
let mut t_19: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_20: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut t_21: u64 = 0;
let mut t_22: crate::go_memory_types::Record_7 = <crate::go_memory_types::Record_7>::default();
let mut t_23: crate::go_memory_types::Record_20 = <crate::go_memory_types::Record_20>::default();
let mut t_24: crate::go_memory::Slice<crate::go_memory_types::Record_20> = <crate::go_memory::Slice<crate::go_memory_types::Record_20>>::default();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();

t_2 = Cut::cut_6(t_1.clone());

t_3 = !t_2;
pc = if t_3 { 2 } else { 3 };
}
2 => {
return ();
}
3 => {
pc = 4;
}
4 => {
t_4 = ((v_4_g_wr).field(7, |v| &v.f_7_g_ptrs, |v| &mut v.f_7_g_ptrs)).load();

t_5 = (t_4).is_nil();

pc = if t_5 { 5 } else { 6 };
}
5 => {
t_6 = ((v_5_g_r).field(1, |v| &v.f_1_g_end, |v| &mut v.f_1_g_end)).load();

t_7 = ((v_5_g_r).field(0, |v| &v.f_0_g_start, |v| &mut v.f_0_g_start)).load();

t_8 = t_6.wrapping_sub(t_7);
v_7_g_initCap = crate::go_memory::Place::new(<i64>::default());

(v_7_g_initCap).store((t_8).clone());

t_9 = (v_7_g_initCap).load();

t_10 = (64i64);
t_11 = (t_9 < t_10);
pc = if t_11 { 8 } else { 9 };
}
6 => {
pc = 7;
}
7 => {
t_20 = ((v_4_g_wr).field(7, |v| &v.f_7_g_ptrs, |v| &mut v.f_7_g_ptrs)).load();

t_21 = ((v_2_g_item).field(0, |v| &v.f_0_g_pageID, |v| &mut v.f_0_g_pageID)).load();

t_22 = (v_3_g_ptr).load();

t_23 = { let mut __rg_composite: crate::go_memory_types::Record_20 = Default::default(); __rg_composite.f_0_g_pageID = (t_21).clone(); __rg_composite.f_1_g_ptr = (t_22).clone(); __rg_composite };

t_24 = (t_20).clone().append_values(vec![(t_23).clone()], |old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 24, false, &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]));

((v_4_g_wr).field(7, |v| &v.f_7_g_ptrs, |v| &mut v.f_7_g_ptrs)).store((t_24).clone());

return ();
}
8 => {
t_12 = (64i64);
(v_7_g_initCap).store((t_12).clone());

pc = 10;
}
9 => {
t_13 = (v_7_g_initCap).load();

t_14 = (4096i64);
t_15 = (t_13 > t_14);
pc = if t_15 { 11 } else { 12 };
}
10 => {
t_17 = (0i64);
t_18 = (v_7_g_initCap).load();

t_19 = crate::go_memory::Slice::make(i64::try_from(t_17.clone()).unwrap_or(-1), i64::try_from(t_18.clone()).unwrap_or(-1));

((v_4_g_wr).field(7, |v| &v.f_7_g_ptrs, |v| &mut v.f_7_g_ptrs)).store((t_19).clone());

pc = 7;
}
11 => {
t_16 = (4096i64);
(v_7_g_initCap).store((t_16).clone());

pc = 13;
}
12 => {
pc = 13;
}
13 => {
pc = 10;
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
