use go2rust_output::PACKAGE::*;
use std::io::{self, BufRead};

fn bits(x: f64) -> u64 {
    if x.is_nan() { 0x7ff8000000000000 } else { x.to_bits() }
}

fn main() {
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let mut vals = line.split_ascii_whitespace().map(|s| f64::from_bits(u64::from_str_radix(s, 16).unwrap()));
        let a = g_Interval { g_Lo: vals.next().unwrap(), g_Hi: vals.next().unwrap() };
        let b = g_Interval { g_Lo: vals.next().unwrap(), g_Hi: vals.next().unwrap() };
        let hit = vals.next().unwrap();
        let margin = vals.next().unwrap();
        let bools = [
            g_Interval::g_IsEmpty(a.clone()),
            g_Interval::g_Equal(a.clone(),b.clone()),
            g_Interval::g_Contains(a.clone(),hit),
            g_Interval::g_InteriorContains(a.clone(),hit),
            g_Interval::g_ContainsInterval(a.clone(),b.clone()),
            g_Interval::g_InteriorContainsInterval(a.clone(),b.clone()),
            g_Interval::g_Intersects(a.clone(),b.clone()),
            g_Interval::g_InteriorIntersects(a.clone(),b.clone()),
            g_Interval::g_ApproxEqual(a.clone(),b.clone())
        ];
        for v in bools { print!("{} ",v); }
        for v in [g_Interval::g_Center(a.clone()), g_Interval::g_Length(a.clone()),
                  g_Interval::g_ClampPoint(a.clone(),hit), g_Interval::g_DirectedHausdorffDistance(a.clone(),b.clone())] {
            print!("{:016x} ",bits(v));
        }
        for v in [g_Interval::g_Intersection(a.clone(),b.clone()), g_Interval::g_Union(a.clone(),b.clone()),
                  g_Interval::g_AddPoint(a.clone(),hit),g_Interval::g_Expanded(a.clone(),margin),g_EmptyInterval(),g_IntervalFromPoint(hit)] {
            print!("{:016x} {:016x} ",bits(v.g_Lo),bits(v.g_Hi));
        }
        for byte in g_Interval::g_String(a).bytes() { print!("{:02x}", byte); }
        println!();
    }
}
