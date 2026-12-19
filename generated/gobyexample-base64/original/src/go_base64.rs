// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in LICENSE-Go. Narrow adaptation of pinned encoding/base64.

use crate::go_slice::Slice;
use crate::go_string::Str;

fn alphabet(url: bool) -> &'static [u8; 64] {
    if url {
        b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
    } else {
        b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
    }
}

pub(crate) fn encode(src: Slice<u8>, url: bool) -> Str {
    let map = alphabet(url);
    src.with_values(|raw| {
        let mut out = Vec::with_capacity(raw.len().div_ceil(3) * 4);
        let mut chunks = raw.chunks_exact(3);
        for chunk in &mut chunks {
            let (a, b, c) = (chunk[0], chunk[1], chunk[2]);
            out.extend_from_slice(&[
                map[(a >> 2) as usize],
                map[(((a & 3) << 4) | b >> 4) as usize],
                map[(((b & 15) << 2) | c >> 6) as usize],
                map[(c & 63) as usize],
            ]);
        }
        match chunks.remainder() {
            &[a] => out.extend_from_slice(&[map[(a >> 2) as usize], map[((a & 3) << 4) as usize], b'=', b'=']),
            &[a, b] => out.extend_from_slice(&[
                map[(a >> 2) as usize], map[(((a & 3) << 4) | b >> 4) as usize],
                map[((b & 15) << 2) as usize], b'=',
            ]),
            _ => (),
        }
        Str::new(&out)
    })
}

fn sextet(byte: u8, url: bool) -> Option<u8> {
    Some(match byte {
        b'A'..=b'Z' => byte - b'A',
        b'a'..=b'z' => byte - b'a' + 26,
        b'0'..=b'9' => byte - b'0' + 52,
        b'+' if !url => 62,
        b'/' if !url => 63,
        b'-' if url => 62,
        b'_' if url => 63,
        _ => return None,
    })
}

fn newline(b: u8) -> bool {
    b == b'\r' || b == b'\n'
}

pub(crate) fn render_error(at: i64) -> Str {
    Str::new(format!("illegal base64 data at input byte {}", at).as_bytes())
}

pub(crate) fn decode(input: Str, url: bool) -> (Slice<u8>, crate::go_error::GoError) {
    // Go allocates from the original, unfiltered input length, then
    // shortens only len. Keep nilness, capacity, and zero spare bytes.
    let raw = input.bytes();
    let mut out = vec![0u8; raw.len() / 4 * 3];
    let (n, error) = decode_into(raw, url, &mut out);
    let header = Slice::literal(out).view(None, Some(n), None);
    let err = error.and_then(|at| crate::go_error::new_int(0, at as i64));
    (header, err)
}

fn decode_into(raw: &[u8], url: bool, out: &mut [u8]) -> (usize, Option<usize>) {
    let (mut si, mut ni) = (0usize, 0usize);
    while si < raw.len() {
        let mut d = [0u8; 4];
        let mut j = 0usize;
        let mut final_error = None;
        let mut padded = false;
        while j < 4 {
            if si == raw.len() {
                // A partial quantum reports raw EOF less the number
                // of sextets, not a position in a filtered input.
                return (ni, if j == 0 { None } else { Some(si - j) });
            }
            let byte = raw[si];
            si += 1;
            if let Some(x) = sextet(byte, url) {
                d[j] = x;
                j += 1;
                continue;
            }
            if newline(byte) {
                continue;
            }
            if byte != b'=' || j < 2 {
                return (ni, Some(si - 1));
            }
            if j == 2 {
                while si < raw.len() && newline(raw[si]) {
                    si += 1;
                }
                if si == raw.len() {
                    return (ni, Some(raw.len()));
                }
                // Go reports the preceding raw offset upon an
                // incorrect second pad, even if that byte is CR/LF.
                if raw[si] != b'=' {
                    return (ni, Some(si - 1));
                }
                si += 1;
            }
            while si < raw.len() && newline(raw[si]) {
                si += 1;
            }
            if si < raw.len() {
                final_error = Some(si);
            }
            padded = true;
            break;
        }
        // The two stock encodings are not Strict: discard any unused
        // low bits. A padded quantum survives trailing-garbage errors.
        out[ni] = d[0] << 2 | d[1] >> 4;
        if j > 2 {
            out[ni + 1] = d[1] << 4 | d[2] >> 2;
        }
        if j > 3 {
            out[ni + 2] = d[2] << 6 | d[3];
        }
        ni += j - 1;
        if padded {
            return (ni, final_error);
        }
    }
    (ni, None)
}
