pub fn s_1_g_appendValueLogSummaryAAD(mut v_2_g_dst: crate::go_memory::Slice<u8>, mut v_3_g_fileID: u32, mut v_4_g_frameOffset: u64) -> crate::go_memory::Slice<u8> {
let mut v_2_g_dst = crate::go_memory::Place::new(v_2_g_dst);
let mut v_3_g_fileID = crate::go_memory::Place::new(v_3_g_fileID);
let mut v_4_g_frameOffset = crate::go_memory::Place::new(v_4_g_frameOffset);
let mut v_5_g_: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: u32 = 0;
let mut t_3: u64 = 0;
let mut t_4: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_5: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_6: Vec<u8> = Vec::new();
let mut t_7: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_dst).load();

t_2 = (v_3_g_fileID).load();

t_3 = (v_4_g_frameOffset).load();

t_4 = crate::ir_pkg_1_g_crypto::s_6_g_AppendValueLogAAD(t_1.clone(), t_2.clone(), t_3.clone());
(v_2_g_dst).store((t_4).clone());

t_5 = (v_2_g_dst).load();

t_6 = b"vptr-summary-v1".to_vec();
t_7 = (t_5).clone().append_values((t_6).clone(), |old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 1, false, &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]));

return t_7.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
