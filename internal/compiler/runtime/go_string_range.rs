// Generic typed IR range over Go byte strings. The exact raw_rune decoder
// is shared with the existing Go string runtime, including malformed width
// one and valid encoded RuneError width three. A Go string value is immutable.
#[derive(Default)]
pub struct StringRange {
    bytes: Vec<u8>,
    next: usize,
}

impl StringRange {
    pub fn new(bytes: Vec<u8>) -> Self {
        Self { bytes, next: 0 }
    }

    fn next_rune(&mut self) -> Option<(i64, i32)> {
        if self.next == self.bytes.len() {
            return None;
        }
        let start = self.next;
        let (rune, width) = raw_rune(&self.bytes[start..]);
        self.next += width;
        Some((i64::try_from(start).expect("Go string index overflow"), rune))
    }

    pub fn advance(&mut self) -> bool {
        self.next_rune().is_some()
    }

    pub fn next_key(&mut self) -> Option<i64> {
        self.next_rune().map(|(index, _)| index)
    }
}

impl Iterator for StringRange {
    type Item = (i64, i32);

    fn next(&mut self) -> Option<Self::Item> {
        self.next_rune()
    }
}

// Stock push string iterators split on the same actual raw Go rune
// width as ordinary string range (including invalid encoding width one).
// Callers check nonempty input before advancing.
pub(crate) fn raw_rune_width(bytes: &[u8]) -> usize {
    raw_rune(bytes).1
}
