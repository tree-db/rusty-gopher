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
