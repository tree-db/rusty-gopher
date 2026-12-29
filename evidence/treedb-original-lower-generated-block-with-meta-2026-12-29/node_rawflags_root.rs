pub fn s_1_g_rawFlags<Cut: crate::rawflags_cut_abi::RootCuts>(mut v_2_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> u16 {
let mut v_2_g_n = crate::go_memory::Place::new(v_2_g_n);
let mut v_3_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);
let mut t_1: crate::go_memory::Ptr<crate::go_memory_types::Record_9> = <crate::go_memory::Ptr<crate::go_memory_types::Record_9>>::default();
let mut t_2: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_3: i64 = 0;
let mut t_4: u16 = 0;
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_2_g_n).load();

t_2 = (((t_1).deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();

t_3 = (12i64);
t_4 = Cut::cut_4(t_2.clone(), t_3.clone());

return t_4.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
