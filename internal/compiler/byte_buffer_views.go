package compiler

import (
	"go/ast"
	"go/types"
)

// A runtime variant must be selected before any bytes.Buffer constructor
// is emitted. Use only actual typed method calls in the selected package
// graph. Existing crates not using Bytes retain their exact output and
// shared-seed write guard.
func (c *Compiler) collectByteBufferViews() {
	if c.pkgs["bytes"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		// Inspect only files retained for this translation. Selections in
		// its type information can also come from excluded test files.
		for _, f := range p.Files {
			for node := range ast.Preorder(f) {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					continue
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					continue
				}
				// A package can obtain an inferred *bytes.Buffer
				// from another package without naming or importing bytes.
				m := p.Info.Selections[sel]
				if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || e.readerKind(m.Recv()) != byteBuffer {
					continue
				}
				fn, _ := m.Obj().(*types.Func)
				if fn != nil && fn.Name() == "Bytes" && fn.Pkg() != nil && fn.Pkg().Path() == "bytes" {
					c.usesByteBufferViews = true
					return
				}
			}
		}
	}
}

const bufferViewSliceRuntime = `
// The Go Buffer grows via append(nil, make([]byte, n)...). This is the
// heap-rounded capacity, not Vec's own growth policy.
impl Slice<u8> {
    pub(crate) fn buffer_heap_storage(n: usize) -> Self {
        Self::make(n, Some(go_heap_cap(n, 0, 1, false)))
    }
}
`

const bufferWithAliasedBytesRuntime = `
#[derive(Default)]
struct BufferState {
    data: Slice<u8>,
    off: usize,
}

impl BufferState {
    fn reset(&mut self) {
        self.data = self.data.view(None, Some(0), None);
        self.off = 0;
    }

    fn reserve_write(&mut self, want: usize) -> usize {
        let len = self.data.len() as usize;
        let cap = self.data.cap() as usize;
        if want <= cap - len {
            self.data = self.data.view(None, Some(len + want), None);
            return len;
        }
        let unread = len - self.off;
        if unread == 0 && self.off != 0 {
            self.reset();
            if want <= cap {
                self.data = self.data.view(None, Some(want), None);
                return 0;
            }
        }
        if self.data.is_nil() && want <= 64 {
            self.data = Slice::make(want, Some(64));
            return 0;
        }
        if unread <= cap / 2 && want <= cap / 2 - unread {
            let remaining = self.data.view(Some(self.off), None, None);
            self.data.copy_from(remaining);
        } else {
            let max = i64::MAX as usize;
            assert!(cap <= max - cap && want <= max - 2 * cap, "bytes.Buffer: too large");
            let needed = (self.data.len() as usize).checked_add(want).expect("bytes.Buffer: too large");
            let preferred = 2 * (cap - self.off);
            let new = Slice::buffer_heap_storage(needed.max(preferred));
            new.copy_from(self.data.view(Some(self.off), None, None));
            self.data = new;
        }
        self.off = 0;
        self.data = self.data.view(None, Some(unread + want), None);
        unread
    }
}

#[derive(Clone, Default)]
pub struct BytesBuffer(Ptr<BufferState>);

pub fn new_bytes_buffer(data: Slice<u8>) -> BytesBuffer {
    BytesBuffer(Ptr::new(BufferState { data, off: 0 }))
}

impl BytesBuffer {
    pub fn new() -> Self {
        Self(Ptr::new(BufferState::default()))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_writer(&self) -> Writer {
        let p = self.clone();
        Writer::from_fn(move |buf| p.write(buf))
    }

    pub fn read(&self, dst: Slice<u8>) -> ReadResult {
        self.0.with_mut(|b| {
            if b.off == b.data.len() as usize {
                b.reset();
                return (0, if dst.len() == 0 { None } else { eof() });
            }
            let n = dst.copy_from(b.data.view(Some(b.off), None, None));
            b.off += n as usize;
            (n, None)
        })
    }

    pub fn write(&self, src: Slice<u8>) -> WriteResult {
        self.0.with_mut(|b| {
            let n = src.len() as usize;
            let start = b.reserve_write(n);
            let copied = b.data.view(Some(start), None, None).copy_from(src);
            (copied, None)
        })
    }

    pub fn bytes(&self) -> Slice<u8> {
        self.0.with(|b| b.data.view(Some(b.off), None, None))
    }

    pub fn string(&self) -> Str {
        if self.is_nil() {
            Str::new(b"<nil>")
        } else {
            self.bytes().with_values(Str::new)
        }
    }
}
`

const byteReadFromViewedBuffer = `
impl BytesBuffer {
    pub fn as_byte_reader(&self) -> ByteReader {
        ByteReader::Buffer(self.clone())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|b| {
            if b.off == b.data.len() as usize {
                b.reset();
                return (0, eof());
            }
            let value = b.data.get(b.off);
            b.off += 1;
            (value, None)
        })
    }
}
`

// A fresh make([]byte, 0, capacity) keeps a nonnil, explicitly sized
// backing. It is not rounded as if Buffer had grown to that capacity.
const freshViewedBufferRuntime = `
pub fn new_owned_empty_buffer(capacity: i64) -> BytesBuffer {
    let n = usize::try_from(capacity).expect("Go byte-slice capacity is negative");
    BytesBuffer(Ptr::new(BufferState { data: Slice::make(0, Some(n)), off: 0 }))
}
`

const viewedBufferRuneRuntime = `
impl BytesBuffer {
    pub fn write_rune(&self, rune: i32) -> WriteResult {
        let scalar = char::from_u32(rune as u32).unwrap_or(char::REPLACEMENT_CHARACTER);
        let mut scratch = [0u8; 4];
        let bytes = scalar.encode_utf8(&mut scratch).as_bytes();
        self.0.with_mut(|b| {
            // Go reserves utf8.UTFMax for every non-ASCII rune, then
            // shortens to the actual width. Spare capacity is now visible.
            let reserved = if (rune as u32) < 0x80 { 1 } else { 4 };
            let start = b.reserve_write(reserved);
            b.data = b.data.view(None, Some(start + bytes.len()), None);
            let n = b.data.view(Some(start), None, None).write_prefix(bytes);
            (n, None)
        })
    }
}
`

const viewedBufferResetRuntime = `
impl BytesBuffer {
    pub fn reset(&self) { self.0.with_mut(|b| b.reset()); }
}
`

const viewedBufferTransferRuntime = `
impl BytesBuffer {
    pub fn write_to_buffer(&self, dst: BytesBuffer) -> (i64, GError) {
        // Capture the unread header before calling the concrete writer
        // and release the state borrow. The destination may be the same
        // live buffer, so writing can change its visible capacity even
        // though source and destination are empty after the reset.
        let view = self.bytes();
        let n = view.len();
        if n != 0 {
            let _ = dst.write(view);
        }
        self.0.with_mut(|b| b.reset());
        (n, None)
    }
}
`
