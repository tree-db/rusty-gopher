package compiler

// A direct method on the existing exact bytes.Reader handle. The runtime
// does not expose io.Seeker, Reader.Reset, ReadRune, or the prevRune state
// those operations would need. In the admitted surface, changing position
// does not touch or copy the reader's backing.
const bytesReaderSeekRuntime = `
impl BytesReader {
    pub fn seek(&self, offset: i64, whence: i64) -> (i64, GError) {
        self.0.with_mut(|s| {
            let absolute = match whence {
                0 => offset,
                1 => s.pos.wrapping_add(offset),
                2 => s.data.len().wrapping_add(offset),
                _ => return (0, Some(Rc::new(Str::new(b"bytes.Reader.Seek: invalid whence")))),
            };
            if absolute < 0 {
                return (0, Some(Rc::new(Str::new(b"bytes.Reader.Seek: negative position"))));
            }
            s.pos = absolute;
            (absolute, None)
        })
    }
}
`
