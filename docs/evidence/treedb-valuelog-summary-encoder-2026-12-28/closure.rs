pub fn s_8_g_closure_1<Cut: crate::go_root_observation_abi::RootCuts>(v_6_g_leafPtrs: crate::go_memory::Place<crate::go_memory::Slice<crate::go_memory_types::Record_10>>, v_7_g_distinctFiles: crate::go_memory::Place<crate::go_memory::Slice<u32>>, mut v_9_g_ptr: crate::go_memory_types::Record_10) -> crate::go_interface::InterfaceValue {
let mut v_9_g_ptr = crate::go_memory::Place::new(v_9_g_ptr);
let mut v_10_g_: crate::go_memory::Place<crate::go_interface::InterfaceValue> = crate::go_memory::Place::new(crate::go_interface::InterfaceValue::nil());
let mut t_1: u32 = 0;
let mut t_2: bool = false;
let mut t_3: bool = false;
let mut t_4: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut t_5: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_6: crate::go_memory_types::Record_10 = <crate::go_memory_types::Record_10>::default();
let mut t_7: crate::go_memory::Slice<crate::go_memory_types::Record_10> = <crate::go_memory::Slice<crate::go_memory_types::Record_10>>::default();
let mut t_8: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_9: u32 = 0;
let mut t_10: crate::go_memory::Slice<u32> = <crate::go_memory::Slice<u32>>::default();
let mut t_11: crate::go_interface::InterfaceValue = crate::go_interface::InterfaceValue::nil();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = ((v_9_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();

t_2 = Cut::cut_g_IsValueLogFileID_07ed25fb6190342a(t_1.clone());

t_3 = !t_2;
pc = if t_3 { 2 } else { 3 };
}
2 => {
t_4 = crate::go_interface::InterfaceValue::nil();
return t_4.clone();
}
3 => {
pc = 4;
}
4 => {
t_5 = (v_6_g_leafPtrs).load();

t_6 = (v_9_g_ptr).load();

t_7 = (t_5).clone().append_values(vec![(t_6).clone()], |old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 16, false, &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]));

(v_6_g_leafPtrs).store((t_7).clone());

t_8 = (v_7_g_distinctFiles).load();

t_9 = ((v_9_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();

t_10 = (t_8).clone().append_values(vec![(t_9).clone()], |old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 4, false, &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]));

(v_7_g_distinctFiles).store((t_10).clone());

t_11 = crate::go_interface::InterfaceValue::nil();
return t_11.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
