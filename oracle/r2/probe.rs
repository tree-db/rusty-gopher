use go2rust_output::go_slice::Slice;
use go2rust_output::PACKAGE::{
    g_EmptyRect, g_Point as Point, g_Rect as Rect, g_RectFromCenterSize, g_RectFromPoints,
};
use std::io::{self, BufRead, BufWriter, Write};

fn emit(w: &mut impl Write, x: f64) {
    if x.is_nan() {
        write!(w, " nan").unwrap();
    } else {
        write!(w, " {:016x}", x.to_bits()).unwrap();
    }
}

fn point(w: &mut impl Write, x: Point) {
    emit(w, x.g_X);
    emit(w, x.g_Y);
}

fn rect(w: &mut impl Write, x: Rect) {
    point(w, Rect::g_Lo(x.clone()));
    point(w, Rect::g_Hi(x));
}

fn bench_norm() {
    let (mut seed, mut checksum) = (0xe7d73402eae4ce6au64, 0u64);
    let mut next = || {
        seed ^= seed << 13;
        seed ^= seed >> 7;
        seed ^= seed << 17;
        f64::from_bits((((seed >> 55) & 255) + 896) << 52 | seed & 0x800fffffffffffff)
    };
    for _ in 0..5_000_000 {
        let p = Point {
            g_X: next(),
            g_Y: next(),
        };
        checksum = checksum.rotate_left(11) ^ Point::g_Norm(p).to_bits();
    }
    println!("{checksum:016x}");
}

fn main() {
    if std::env::args().nth(1).as_deref() == Some("--bench-norm") {
        bench_norm();
        return;
    }
    let mut out = BufWriter::new(io::stdout().lock());
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let mut f = line.split_whitespace();
        let command = f.next().unwrap();
        let x: Vec<f64> = f
            .map(|s| f64::from_bits(u64::from_str_radix(s, 16).unwrap()))
            .collect();
        let at = |i: usize| Point {
            g_X: x[i],
            g_Y: x[i + 1],
        };
        match command {
            "P" => {
                let (p, q) = (at(0), at(2));
                emit(&mut out, Point::g_Norm(p.clone()));
                point(&mut out, Point::g_Normalize(p.clone()));
                point(&mut out, Point::g_Add(p.clone(), q.clone()));
                point(&mut out, Point::g_Sub(p.clone(), q.clone()));
                point(&mut out, Point::g_Ortho(p.clone()));
                emit(&mut out, Point::g_Dot(p.clone(), q.clone()));
                emit(&mut out, Point::g_Cross(p.clone(), q));
                write!(
                    out,
                    " {}",
                    std::str::from_utf8(Point::g_String(p).bytes()).unwrap()
                )
                .unwrap();
            }
            "R" => {
                let (p, q, v) = (at(0), at(2), at(4));
                let a = g_RectFromPoints(Slice::literal(vec![p.clone(), q.clone(), v.clone()]));
                let b = g_RectFromPoints(Slice::literal(vec![p.clone(), q.clone()]));
                let c = g_RectFromCenterSize(
                    p,
                    Point {
                        g_X: q.g_X.abs(),
                        g_Y: q.g_Y.abs(),
                    },
                );
                rect(&mut out, a.clone());
                rect(&mut out, b.clone());
                rect(&mut out, c.clone());
                rect(&mut out, Rect::g_Union(a.clone(), c.clone()));
                rect(&mut out, Rect::g_Intersection(a.clone(), c.clone()));
                point(&mut out, Rect::g_ClampPoint(a.clone(), v.clone()));
                point(&mut out, Rect::g_Center(a.clone()));
                point(&mut out, Rect::g_VertexIJ(a.clone(), 0, 1));
                for corner in Rect::g_Vertices(a.clone()) {
                    point(&mut out, corner);
                }
                write!(
                    out,
                    " {} {} {} {} {}",
                    Rect::g_ContainsPoint(b.clone(), v.clone()),
                    Rect::g_InteriorContainsPoint(b, v),
                    Rect::g_Intersects(a.clone(), c.clone()),
                    Rect::g_InteriorIntersects(a.clone(), c),
                    std::str::from_utf8(Rect::g_String(a).bytes()).unwrap()
                )
                .unwrap();
            }
            "Z" => {
                rect(&mut out, g_RectFromPoints(Slice::default()));
                rect(&mut out, g_RectFromPoints(Slice::default()));
                rect(&mut out, g_RectFromPoints(Slice::literal(vec![])));
                rect(&mut out, g_EmptyRect());
            }
            _ => panic!("unknown probe"),
        }
        writeln!(out).unwrap();
    }
}
