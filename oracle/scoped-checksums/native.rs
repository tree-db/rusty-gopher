use go2rust_output::{go_slice::Slice, SCOPE::*};
use std::{io::{self, BufRead}, panic::{catch_unwind, AssertUnwindSafe}};

fn main() {
    std::panic::set_hook(Box::new(|_| {}));
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let all: Vec<u8> = (0..line.len())
            .step_by(2)
            .map(|i| u8::from_str_radix(&line[i..i + 2], 16).unwrap())
            .collect();
        let first = all[0] as usize;
        let split = (all[1] as usize).min(all.len() - 2 - first);
        let view = Slice::literal(all).view(Some(2+first), None, None);
        let (a, b, c, d, e, f, g, h, i, j, k) = g_Probe(view, split as i64);
        println!("ROW {a:08x} {b:08x} {c:08x} {d:08x} {e:08x} {f:08x} {g:08x} {h} {i} {j} {k}");
    }
    let checks: &[(&str, fn(Slice<u8>) -> u32)] = &[("nil", g_CRCLiteralNil), ("typed", g_CRCTypedNil)];
    for (label, f) in checks {
        for p in [Slice::default(), Slice::literal(vec![]), Slice::literal(vec![0])] {
            let n = p.len();
            match catch_unwind(AssertUnwindSafe(|| f(p))) {
                Ok(v) => println!("CRC {label} {n} {v}"),
                Err(_) => println!("CRC {label} {n} trap"),
            }
        }
    }
    let order: &[(&str, fn(i64, Slice<u8>) -> i64)] = &[("crc", g_CRCStaged), ("fnv", g_FNVStaged)];
    for (label, f) in order {
        let trace = Slice::literal(vec![0]);
        assert!(catch_unwind(AssertUnwindSafe(|| f(0, trace.clone()))).is_err());
        println!("ORDER {label} {}", trace.get(0));
    }
}
