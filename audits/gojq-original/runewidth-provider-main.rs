mod go_runewidth;

use std::io::{self, BufRead, Write};

fn digit(b: u8) -> u8 {
    match b {
        b'0'..=b'9' => b - b'0',
        b'a'..=b'f' => b - b'a' + 10,
        _ => panic!("expected ASCII hex"),
    }
}

fn main() -> io::Result<()> {
    let startup = go_runewidth::StartupWidth::capture_posix();
    let mut out = io::BufWriter::new(io::stdout().lock());
    for (row, input) in io::stdin().lock().lines().enumerate() {
        let input = input?;
        assert!(input.len() % 2 == 0);
        let raw: Vec<u8> = input.as_bytes().chunks_exact(2)
            .map(|b| digit(b[0]) * 16 + digit(b[1])).collect();
        write!(out, "{row}\t{}\t", startup.string_width(&raw))?;
        let mut offsets = Vec::new();
        go_runewidth::walk_grapheme_runes(&raw, |at, _, start| {
            if start {
                offsets.push(at);
            }
        });
        for at in offsets {
            write!(out, "{at},")?;
        }
        writeln!(out)?;
    }
    out.flush()
}
