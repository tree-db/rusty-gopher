use go2rust_output::PORT_MODULE::{g_Constructed, g_Direct, g_MaskedFastPaths, g_Probe};
fn main() {
    if std::env::args().len() > 1 {
        g_Direct(true);
        return;
    }
    for r in 0..5 {
        for w in 0..6 {
            for b in 0..2 {
                let (a,c,d,e,f,g,h,i,j,k) = g_Probe(r,w,b);
                println!("{r} {w} {b} {a} {c} {d} {e} {f} {g} {h} {i} {j} {k}");
            }
        }
    }
    let (a,b,c) = g_MaskedFastPaths();
    println!("{a} {b} {c}");
    let (a,b) = g_Direct(false);
    println!("{a} {b}");
    let (a,b,c) = g_Constructed();
    println!("{a} {b} {c}");
}
