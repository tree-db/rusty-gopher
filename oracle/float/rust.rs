use go2rust_output::PACKAGE as p;
fn row(x: f64) {
    if x.is_nan() {
        println!("nan");
    } else {
        println!("{:016x}", x.to_bits());
    }
}
fn main() {
    let (a, b, c, d, e, f) = p::g_Constants();
    for x in [a, b, c, d, e, f] {
        row(x);
    }
    for x in [1.5, -1.5, -0.0, f64::NEG_INFINITY, f64::INFINITY, f64::NAN, -f64::from_bits(1)] {
        row(p::g_Floor(x));
    }
    let u = f64::from_bits(0x3ff0000002000000);
    let v = f64::from_bits(0x3feffffffc000000);
    row(p::g_MulAdd(u, v, -1.0));
    row(p::g_Neg(0.0));
    row(p::g_Div(0.0, p::g_Neg(0.0)));
    row(p::g_Div(1.0, p::g_Neg(0.0)));
    row(p::g_Div(0.0, -1.0));
    row(p::g_Mul(f64::MIN_POSITIVE, 0.5));
    row(p::g_Mul(f64::from_bits(1), 0.5));
    println!("{} {}", p::g_Cmp(f64::NAN, 0.0), p::g_Cmp(2.0, 0.0));
}
