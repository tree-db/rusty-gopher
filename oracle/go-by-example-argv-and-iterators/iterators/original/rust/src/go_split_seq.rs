
use crate::go_string::Str;

pub(crate) struct SplitSeq {
    source: Str,
    separator: Str,
    next: Option<usize>,
}

impl SplitSeq {
    pub(crate) fn new(source: Str, separator: Str) -> Self {
        Self {source, separator, next: Some(0)}
    }
}

impl Iterator for SplitSeq {
    type Item = Str;
    fn next(&mut self) -> Option<Str> {
        let start = self.next?;
        let input = &self.source.bytes()[start..];
        let sep = self.separator.bytes();
        if sep.is_empty() {
            if input.is_empty() { self.next = None; return None; }
            // Match Go's UTF-8 width, preserving malformed input as one raw
            // byte per yielded field instead of replacing any input bytes.
            let prefix = &input[..input.len().min(4)];
            let width = match std::str::from_utf8(prefix) {
                Ok(text) => text.chars().next().unwrap().len_utf8(),
                Err(err) if err.valid_up_to() > 0 =>
                    std::str::from_utf8(&prefix[..err.valid_up_to()]).unwrap()
                        .chars().next().unwrap().len_utf8(),
                Err(_) => 1,
            };
            let end = start + width;
            self.next = Some(end);
            return Some(self.source.view(Some(start), Some(end)));
        }
        if let Some(i) = input.windows(sep.len()).position(|w| w == sep) {
            let end = start + i;
            self.next = Some(end + sep.len());
            Some(self.source.view(Some(start),Some(end)))
        } else {
            self.next = None;
            Some(self.source.view(Some(start),None))
        }
    }
}
