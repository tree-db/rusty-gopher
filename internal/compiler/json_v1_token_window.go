package compiler

import (
	_ "embed"
	"strings"
)

//go:embed runtime/json_v1_token_stream.rs
var jsonV1TokenMethods []byte

// Use the exact retained read window even in an in-memory-only Token
// qualifier. The optional staged FrameReader extraction changes only
// Token-enabled emission, never previous JSON record or descriptor output.
func makeJSONV1TokenWindow(merged []byte, includeFD bool) []byte {
	window := string(merged)
	if !includeFD {
		var found bool
		window, _, found = strings.Cut(window, "\nenum NumberedWindow {")
		if !found {
			fail("stdlib-profile", "wrong exact native JSON Token window tail")
		}
		// The existing FD-only metadata root is not an original Token example.
		begin := strings.Index(window, "\n#[cfg(test)]\nmod typed_status_tests {")
		end := strings.Index(window, "\n}\n\npub(crate) use live_window::SyntaxError;")
		if begin < 0 || end <= begin {
			fail("stdlib-profile", "wrong exact FD-only test boundary")
		}
		window = window[:begin] + window[end:]
	}
	const nativeRefillAndCursor = `
            if self.consumed > 0 {
                let start = self.consumed;
                self.buffer.drain(..start);
                self.discarded += start as i64;
                self.consumed = 0;
                i -= start;
            }
            const MIN_READ: usize = 512;
            if self.go_capacity - self.buffer.len() < MIN_READ {
                self.go_capacity = 2 * self.go_capacity + MIN_READ;
            }
            let spare = self.go_capacity - self.buffer.len();
            let dst = Slice::<u8>::make(spare, None);
            let (n, err) = self.reader.read(dst.clone());
            assert!(n >= 0 && (n as usize) <= spare, "proved ordinary Reader count");
            dst.with_values(|read| self.buffer.extend_from_slice(&read[..n as usize]));
            read_error = err;`
	const sharedRefillUse = `
            let (dropped, err) = self.refill_bytes();
            i -= dropped;
            read_error = err;`
	const sharedRefill = `
    fn refill_bytes(&mut self) -> (usize, GError) {
        let removed = self.consumed;
        if removed > 0 {
            self.buffer.drain(..removed);
            self.discarded += removed as i64;
            self.consumed = 0;
        }
        const MIN_READ: usize = 512;
        if self.go_capacity - self.buffer.len() < MIN_READ {
            self.go_capacity = 2 * self.go_capacity + MIN_READ;
        }
        let spare = self.go_capacity - self.buffer.len();
        let dst = Slice::<u8>::make(spare, None);
        let (n, err) = self.reader.read(dst.clone());
        assert!(n >= 0 && (n as usize) <= spare, "proved ordinary Reader count");
        dst.with_values(|read| self.buffer.extend_from_slice(&read[..n as usize]));
        (removed, err)
    }
`
	window = replaceJSONV1Live(window, nativeRefillAndCursor, sharedRefillUse)
	window = accountJSONV1TokenScanBytes(window)
	const tail = "\n}\n\npub(crate) use live_window::SyntaxError;"
	window = replaceJSONV1Live(window, tail,
		sharedRefillInside(sharedRefill, string(jsonV1TokenMethods))+tail+"\npub(crate) use live_window::TokenDecoder;")
	return []byte(window)
}

func sharedRefillInside(refill, token string) string {
	return "\nimpl FrameReader {"+refill+"}\n\n"+token
}


// The Go Scanner count is independent of the Decoder input offset after
// Token/More. Keep the old plain-only snapshots unchanged; in the shared
// Token window, a sticky scanner error retains its scanner-relative count
// while Token grammar errors still report the physical InputOffset.
func accountJSONV1TokenScanBytes(window string) string {
	window = replaceJSONV1Live(window, `    discarded: i64,
    go_capacity: usize,`, `    discarded: i64,
    scanner_bytes: i64,
    go_capacity: usize,`)
	window = replaceJSONV1Live(window, `            go_capacity: 0, sticky: None,`, `            scanner_bytes: 0, go_capacity: 0, sticky: None,`)
	window = replaceJSONV1Live(window, `                // The looks-ahead byte on EndBeforeByte is not consumed.
                // Any real syntax fault reports the currently examined
                // byte's one-based absolute offset, not the read-ahead end.
                match scan.feed(byte) {`, `                // Go scanner.bytes survives reset. The input cursor also
                // counts Token's separators and peeked whitespace, but
                // those bytes are not candidates for scanner SyntaxError.Offset.
                let step = scan.feed(byte);
                if !matches!(&step, Step::EndBeforeByte) {
                    self.scanner_bytes = self.scanner_bytes.wrapping_add(1);
                }
                match step {`)
	window = replaceJSONV1Live(window, `                        let offset = self.discarded + (i as i64) + 1;`, `                        let offset = self.scanner_bytes;`)
	return window
}
