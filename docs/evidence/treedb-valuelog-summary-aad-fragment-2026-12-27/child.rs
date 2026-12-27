pub fn s_6_g_AppendValueLogAAD(mut v_7_g_dst: crate::go_memory::Slice<u8>, mut v_8_g_fileID: u32, mut v_9_g_frameOffset: u64) -> crate::go_memory::Slice<u8> {
let mut v_7_g_dst = crate::go_memory::Place::new(v_7_g_dst);
let mut v_8_g_fileID = crate::go_memory::Place::new(v_8_g_fileID);
let mut v_9_g_frameOffset = crate::go_memory::Place::new(v_9_g_frameOffset);
let mut v_10_g_: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut v_12_g_base: crate::go_memory::Place<i64> = crate::go_memory::Place::new(0);
let mut v_15_g_grown: crate::go_memory::Place<crate::go_memory::Slice<u8>> = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());
let mut t_1: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_2: i64 = 0;
let mut t_3: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_4: i64 = 0;
let mut t_5: i64 = 0;
let mut t_6: i64 = 0;
let mut t_7: i64 = 0;
let mut t_8: bool = false;
let mut t_9: i64 = 0;
let mut t_10: i64 = 0;
let mut t_11: i64 = 0;
let mut t_12: i64 = 0;
let mut t_13: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_14: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_15: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_16: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_17: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_18: i64 = 0;
let mut t_19: i64 = 0;
let mut t_20: i64 = 0;
let mut t_21: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_22: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_23: i64 = 0;
let mut t_24: i64 = 0;
let mut t_25: i64 = 0;
let mut t_26: u8 = 0;
let mut t_27: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_28: i64 = 0;
let mut t_29: i64 = 0;
let mut t_30: i64 = 0;
let mut t_31: u8 = 0;
let mut t_32: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_33: i64 = 0;
let mut t_34: i64 = 0;
let mut t_35: i64 = 0;
let mut t_36: u8 = 0;
let mut t_37: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_38: i64 = 0;
let mut t_39: i64 = 0;
let mut t_40: i64 = 0;
let mut t_41: u8 = 0;
let mut t_42: crate::go_memory_types::Record_11 = <crate::go_memory_types::Record_11>::default();
let mut t_43: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u32), ()> = crate::go_callable::Func::default();
let mut t_44: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_45: i64 = 0;
let mut t_46: i64 = 0;
let mut t_47: i64 = 0;
let mut t_48: i64 = 0;
let mut t_49: i64 = 0;
let mut t_50: i64 = 0;
let mut t_51: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_52: u32 = 0;
let mut t_53: crate::go_memory_types::Record_11 = <crate::go_memory_types::Record_11>::default();
let mut t_54: crate::go_callable::Func<(crate::go_memory::Slice<u8>, u64), ()> = crate::go_callable::Func::default();
let mut t_55: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_56: i64 = 0;
let mut t_57: i64 = 0;
let mut t_58: i64 = 0;
let mut t_59: i64 = 0;
let mut t_60: i64 = 0;
let mut t_61: i64 = 0;
let mut t_62: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut t_63: u64 = 0;
let mut t_64: crate::go_memory::Slice<u8> = <crate::go_memory::Slice<u8>>::default();
let mut pc: u32 = 1;
loop {
match pc {
1 => {
t_1 = (v_7_g_dst).load();

t_2 = (t_1).len();

v_12_g_base = crate::go_memory::Place::new(<i64>::default());

(v_12_g_base).store((t_2).clone());

t_3 = (v_7_g_dst).load();

t_4 = (t_3).cap();

t_5 = (v_12_g_base).load();

t_6 = (16i64);
t_7 = t_5.wrapping_add(t_6);
t_8 = (t_4 < t_7);
pc = if t_8 { 2 } else { 3 };
}
2 => {
t_9 = (v_12_g_base).load();

t_10 = (v_12_g_base).load();

t_11 = (16i64);
t_12 = t_10.wrapping_add(t_11);
t_13 = crate::go_memory::Slice::make(i64::try_from(t_9.clone()).unwrap_or(-1), i64::try_from(t_12.clone()).unwrap_or(-1));

v_15_g_grown = crate::go_memory::Place::new(<crate::go_memory::Slice<u8>>::default());

(v_15_g_grown).store((t_13).clone());

t_14 = (v_15_g_grown).load();

t_15 = (v_7_g_dst).load();

let _ = (t_14).copy_from(&(t_15));

t_16 = (v_15_g_grown).load();

(v_7_g_dst).store((t_16).clone());

pc = 4;
}
3 => {
pc = 4;
}
4 => {
t_17 = (v_7_g_dst).load();

t_18 = (v_12_g_base).load();

t_19 = (16i64);
t_20 = t_18.wrapping_add(t_19);
t_21 = (t_17).view(None, Some(i64::try_from(t_20.clone()).unwrap_or(-1)), None);

(v_7_g_dst).store((t_21).clone());

t_22 = (v_7_g_dst).load();

t_23 = (v_12_g_base).load();

t_24 = (0i64);
t_25 = t_23.wrapping_add(t_24);
t_26 = (118u8);
((t_22).index_place(i64::try_from(t_25.clone()).unwrap_or(-1))).store((t_26).clone());

t_27 = (v_7_g_dst).load();

t_28 = (v_12_g_base).load();

t_29 = (1i64);
t_30 = t_28.wrapping_add(t_29);
t_31 = (108u8);
((t_27).index_place(i64::try_from(t_30.clone()).unwrap_or(-1))).store((t_31).clone());

t_32 = (v_7_g_dst).load();

t_33 = (v_12_g_base).load();

t_34 = (2i64);
t_35 = t_33.wrapping_add(t_34);
t_36 = (111u8);
((t_32).index_place(i64::try_from(t_35.clone()).unwrap_or(-1))).store((t_36).clone());

t_37 = (v_7_g_dst).load();

t_38 = (v_12_g_base).load();

t_39 = (3i64);
t_40 = t_38.wrapping_add(t_39);
t_41 = (103u8);
((t_37).index_place(i64::try_from(t_40.clone()).unwrap_or(-1))).store((t_41).clone());

t_42 = <crate::go_memory_types::Record_11>::default();

t_43 = { let receiver = (t_42).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u32,),()>::new(move |args: (crate::go_memory::Slice<u8>, u32,)| -> () { let _ = &receiver; let _ = args.0.get(3); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_44 = (v_7_g_dst).load();

t_45 = (v_12_g_base).load();

t_46 = (4i64);
t_47 = t_45.wrapping_add(t_46);
t_48 = (v_12_g_base).load();

t_49 = (8i64);
t_50 = t_48.wrapping_add(t_49);
t_51 = (t_44).view(Some(i64::try_from(t_47.clone()).unwrap_or(-1)), Some(i64::try_from(t_50.clone()).unwrap_or(-1)), None);

t_52 = (v_8_g_fileID).load();

let _ = t_43.call_or((t_51.clone(), t_52.clone()), crate::go_callable::nil_call);

t_53 = <crate::go_memory_types::Record_11>::default();

t_54 = { let receiver = (t_53).clone(); crate::go_callable::Func::<(crate::go_memory::Slice<u8>, u64,),()>::new(move |args: (crate::go_memory::Slice<u8>, u64,)| -> () { let _ = &receiver; let _ = args.0.get(7); let bytes = args.1.to_le_bytes(); for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); } }) };

t_55 = (v_7_g_dst).load();

t_56 = (v_12_g_base).load();

t_57 = (8i64);
t_58 = t_56.wrapping_add(t_57);
t_59 = (v_12_g_base).load();

t_60 = (16i64);
t_61 = t_59.wrapping_add(t_60);
t_62 = (t_55).view(Some(i64::try_from(t_58.clone()).unwrap_or(-1)), Some(i64::try_from(t_61.clone()).unwrap_or(-1)), None);

t_63 = (v_9_g_frameOffset).load();

let _ = t_54.call_or((t_62.clone(), t_63.clone()), crate::go_callable::nil_call);

t_64 = (v_7_g_dst).load();

return t_64.clone();
}
_ => unreachable!("invalid Go IR program counter"),
}
}
}
