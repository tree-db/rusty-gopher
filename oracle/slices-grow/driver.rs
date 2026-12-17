use go2rust_output::{go_slice::Slice, go_string::Str, PACKAGE as ported};
use std::io::BufRead;

#[derive(Clone, Copy)]
struct Shape {
    total: i64,
    off: usize,
    length: usize,
    capacity: usize,
    extra: i64,
}

fn hash<T: Clone + Default>(s: &Slice<T>, tag: &impl Fn(T) -> u64) -> u64 {
    s.to_vec().into_iter().fold(14695981039346656037, |h, v| {
        (h ^ tag(v)).wrapping_mul(1099511628211)
    })
}

fn observe<T: Default + Clone>(
    c: Shape,
    f: impl Fn(Slice<T>, i64) -> Slice<T>,
    make_val: impl Fn(i64) -> T,
    tag: impl Fn(T) -> u64,
) {
    let s = if c.total < 0 {
        Slice::default()
    } else {
        let root = Slice::literal((1..=c.total).map(&make_val).collect());
        root.view(
            Some(c.off),
            Some(c.off + c.length),
            Some(c.off + c.capacity),
        )
    };
    let out = f(s.clone(), c.extra);
    let wide = out.view(None, Some(out.cap() as usize), None);
    let old = s.view(None, Some(s.cap() as usize), None);
    let before = hash(&wide, &tag);
    if wide.len() > 0 {
        wide.set(0, make_val(117));
        wide.set(wide.len() as usize - 1, make_val(123));
    }
    let old_after_new = hash(&old, &tag);
    if old.len() > 0 {
        old.set(0, make_val(149));
        old.set(old.len() as usize - 1, make_val(151));
    }
    println!(
        "{} {} {} {} {} {} {}",
        out.len(),
        out.cap(),
        out.is_nil(),
        before,
        old_after_new,
        hash(&wide, &tag),
        hash(&old, &tag)
    );
}

fn main() {
    if let Some(mode) = std::env::args().nth(1) {
        let seed = Slice::<u8>::make(1, Some(64));
        let (n, count) = match mode.as_str() {
            "--bench-reuse" => (10, 3_000_000),
            "--bench-grow" => (80, 200_000),
            _ => panic!("bad benchmark mode"),
        };
        let mut sum = 0u64;
        for _ in 0..count {
            seed.set(0, seed.get(0).wrapping_add(1));
            let x = ported::g_Byte(seed.clone(), n);
            sum += (x.cap() + x.len() + i64::from(x.get(0))) as u64;
        }
        println!("{sum}");
        return;
    }
    for line in std::io::stdin().lock().lines() {
        let n: Vec<i64> = line
            .unwrap()
            .split_whitespace()
            .map(|x| x.parse().unwrap())
            .collect();
        assert_eq!(n.len(), 6);
        let c = Shape {
            total: n[1],
            off: n[2] as usize,
            length: n[3] as usize,
            capacity: n[4] as usize,
            extra: n[5],
        };
        match n[0] {
            0 => observe(c, ported::g_Byte, |i| (37 * i + 9) as u8, u64::from),
            1 => observe(c, ported::g_Named, |i| (37 * i + 9) as u8, u64::from),
            2 => observe(
                c,
                ported::g_Int16,
                |i| (317 * i - 1287) as i16,
                |v| v as u64,
            ),
            3 => observe(c, ported::g_Rune, |i| (597 * i - 8619) as i32, |v| v as u64),
            4 => observe(c, ported::g_Int, |i| 11903 * i - 84329, |v| v as u64),
            5 => observe(
                c,
                ported::g_Text,
                |i| Str::new(format!("v{i}é").as_bytes()),
                |s| {
                    s.bytes()
                        .iter()
                        .fold(0u64, |h, &b| h.wrapping_mul(131).wrapping_add(u64::from(b)))
                },
            ),
            6 => observe(c, ported::g_Bool, |i| i % 3 != 0, u64::from),
            7 => observe(
                c,
                ported::g_Float,
                |i| i as f64 * 0.625 - 716.5,
                f64::to_bits,
            ),
            _ => panic!("unknown element kind"),
        }
    }
}
