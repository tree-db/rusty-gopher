// Semantics from the pinned Go 1.26.3 os.Expand and shell-name parser.
// No environment, filesystem, shell, escaping or external process is read.
use crate::go_string::Str;

fn shell_name(after: &[u8]) -> (Option<&[u8]>, usize) {
    match after[0] {
        b'{' => match after[1..].iter().position(|&b| b == b'}') {
            None => (None, 1),
            Some(0) => (None, 2),
            Some(pos) => (Some(&after[1..pos + 1]), pos + 2),
        },
        b'*' | b'#' | b'$' | b'@' | b'!' | b'?' | b'-' | b'0'..=b'9' => {
            (Some(&after[..1]), 1)
        }
        _ => {
            let end = after
                .iter()
                .take_while(|&&b| b.is_ascii_alphanumeric() || b == b'_')
                .count();
            if end == 0 {
                (None, 0)
            } else {
                (Some(&after[..end]), end)
            }
        }
    }
}

pub(crate) fn expand(input: Str, mut mapper: impl FnMut(Str) -> Str) -> Str {
    let source = input.bytes();
    let mut result: Option<Vec<u8>> = None;
    let mut kept = 0;
    let mut i = 0;
    while i < source.len() {
        if source[i] != b'$' || i + 1 == source.len() {
            i += 1;
            continue;
        }
        let out = result.get_or_insert_with(Vec::new);
        out.extend_from_slice(&source[kept..i]);
        let (name, consumed) = shell_name(&source[i + 1..]);
        if let Some(name) = name {
            out.extend_from_slice(mapper(Str::new(name)).bytes());
        } else if consumed == 0 {
            out.push(b'$');
        }
        i += 1 + consumed;
        kept = i;
    }
    match result {
        Some(mut out) => {
            out.extend_from_slice(&source[kept..]);
            Str::new(&out)
        }
        None => input,
    }
}
