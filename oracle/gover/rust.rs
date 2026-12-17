use go2rust_output::{go_string::Str, PACKAGE as v};
use std::io::{self, BufRead};

fn decode(s:&str) -> Str {
    assert_eq!(s.len()%2,0);
    Str::new(&(0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect::<Vec<_>>())
}
fn encode(s:&Str) -> String {
    s.bytes().iter().map(|n|format!("{n:02x}")).collect()
}
fn main() {
    for row in io::stdin().lock().lines() {
        let row=row.unwrap();
        let (x,y)=row.split_once(';').unwrap();
        let a=decode(x);
        let b=decode(y);
        let p=v::g_Parse(a.clone());
        println!("{};{};{};{};{};{};{};{};{};{};{}",
            encode(&p.g_Major),encode(&p.g_Minor),encode(&p.g_Patch),encode(&p.g_Kind),encode(&p.g_Pre),
            v::g_IsValid(a.clone()),v::g_IsLang(a.clone()),encode(&v::g_Lang(a.clone())),
            v::g_Compare(a.clone(),b.clone()),encode(&v::g_Max(a.clone(),b)),encode(&v::g_DecInt(a)));
    }
}
