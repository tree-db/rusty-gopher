pub(crate) const ROOT: &[u8] = &[116,101,115,116,100,97,116,97];
static FILES: &[(&[u8], &[u8])] = &[
(&[116,101,115,116,100,97,116,97,47,97,108,108,110,101,119,46,116,120,116], include_bytes!("../go2rust-fixture-data/bdb430a0aa88d7bb8cfb5397beeffff0efc727cb076faab147c721be04e7cc13.bin")),
(&[116,101,115,116,100,97,116,97,47,97,108,108,111,108,100,46,116,120,116], include_bytes!("../go2rust-fixture-data/1b485364256f8715e1e0f2dab9833b6f8119a7c1776e258ea0374dbb3acbb867.bin")),
(&[116,101,115,116,100,97,116,97,47,98,97,115,105,99,46,116,120,116], include_bytes!("../go2rust-fixture-data/1324e0ec19ab2363d01fc8362c2a4f60f0c7695a827a7c198b4c8cc509ab8f9f.bin")),
(&[116,101,115,116,100,97,116,97,47,100,117,112,115,46,116,120,116], include_bytes!("../go2rust-fixture-data/4dd9ea7ca8ce6eb32f85319cc15912673933bb933b57b7423448118614ff65cd.bin")),
(&[116,101,115,116,100,97,116,97,47,101,110,100,46,116,120,116], include_bytes!("../go2rust-fixture-data/338e6d44c6c96ebf04fa1f37895691b6600402f15575aef13be9e3a366233ae9.bin")),
(&[116,101,115,116,100,97,116,97,47,101,111,102,46,116,120,116], include_bytes!("../go2rust-fixture-data/d9a57320dc7a893fc0cf1178fbc7108c1abf8a0126d26ff065bbe5a7f441d3f0.bin")),
(&[116,101,115,116,100,97,116,97,47,101,111,102,49,46,116,120,116], include_bytes!("../go2rust-fixture-data/ecb88e2b77e38620696ad3a2d92ca1a469eb8d1c65e4e6a74d3faa0889bbd77b.bin")),
(&[116,101,115,116,100,97,116,97,47,101,111,102,50,46,116,120,116], include_bytes!("../go2rust-fixture-data/f7d08a26cb57aead04edb306c00a19cbae7aa8144f4224ada01d1772681f70b7.bin")),
(&[116,101,115,116,100,97,116,97,47,108,111,110,103,46,116,120,116], include_bytes!("../go2rust-fixture-data/87d5ca35d3413a0aead2e465bbb5b9c8c0ca4dea8e516aeb2bc436692056e5e7.bin")),
(&[116,101,115,116,100,97,116,97,47,115,97,109,101,46,116,120,116], include_bytes!("../go2rust-fixture-data/6556dce837f60c0017833d57cb977b4cbb40952a086d941477c388d896590efb.bin")),
(&[116,101,115,116,100,97,116,97,47,115,116,97,114,116,46,116,120,116], include_bytes!("../go2rust-fixture-data/f1b899d439f52082c3749f8a5197a8d5aeb9617e735c4b38847152dc3036cb29.bin")),
(&[116,101,115,116,100,97,116,97,47,116,114,105,118,46,116,120,116], include_bytes!("../go2rust-fixture-data/5df24c97264f5be03187f8cf293b80fabf990daa793d732f11c0ec5a1202ea3c.bin")),
];

pub(crate) fn fixture(path: &[u8]) -> Option<&'static [u8]> {
    FILES.binary_search_by(|(name, _)| name.cmp(&path)).ok().map(|i| FILES[i].1)
}

pub(crate) fn base(path: crate::go_string::Str) -> crate::go_string::Str {
    use crate::go_string::Str;
    let b = path.bytes();
    if b.is_empty() {
        return Str::new(b".");
    }
    let Some(last) = b.iter().rposition(|&c| c != b'/') else {
        return Str::new(b"/");
    };
    let b = &b[..=last];
    Str::new(&b[b.iter().rposition(|&c| c == b'/').map_or(0, |i| i+1)..])
}

pub(crate) fn glob(paths: &[&[u8]], magic: bool) -> (crate::go_slice::Slice<crate::go_string::Str>, Option<std::rc::Rc<crate::go_string::Str>>) {
    use crate::go_slice::Slice;
    use crate::go_string::Str;
    if paths.is_empty() {
        return (Slice::default(), None);
    }
    if !magic {
        return (Slice::literal(vec![Str::new(paths[0])]), None);
    }
    // filepath.Glob with wildcards appends results one at a time. Keep the
    // corresponding capacity sequence, not a single make or bulk append.
    let mut out = Slice::default();
    for p in paths {
        out = out.append_values(vec![Str::new(p)], 16, true);
    }
    (out, None)
}
