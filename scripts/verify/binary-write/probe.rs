use go2rust_output::GROUP::g_Encode;
fn main() {
    for (i, (x, y)) in [
        (0u64, 0u32), (1 << 63, 1 << 31), (1, 1),
        (0x7ff0000000000000, 0x7f800000), (0xfff0000000000000, 0xff800000),
        (0x7ff8000000000042, 0x7fc00042), (0xfff0123456789abc, 0xff812345)
    ].into_iter().enumerate() {
        for little in [true, false] {
            let bytes = g_Encode(little, f64::from_bits(x), f32::from_bits(y)).to_vec();
            let hex = bytes.iter().map(|b| format!("{b:02x}")).collect::<String>();
            println!("{i} {little} {hex}");
        }
    }
}
