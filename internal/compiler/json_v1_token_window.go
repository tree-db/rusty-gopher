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
	const tail = "\n}\n\npub(crate) use live_window::SyntaxError;"
	window = replaceJSONV1Live(window, tail,
		sharedRefillInside(sharedRefill, string(jsonV1TokenMethods))+tail+"\npub(crate) use live_window::TokenDecoder;")
	return []byte(window)
}

func sharedRefillInside(refill, token string) string {
	return "\nimpl FrameReader {"+refill+"}\n\n"+token
}

