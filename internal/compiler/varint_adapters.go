package compiler

import (
	"go/ast"
	"go/token"
	"strings"
)

func (e Emitter) noteBufferWrite(n ast.Node) {
	if !e.c.bufferWritePos.IsValid() || n.Pos() < e.c.bufferWritePos {
		e.c.bufferWritePos = n.Pos()
	}
}

func (c *Compiler) checkSeededBufferWrites() {
	if c.usesSeededByteBuffer && c.bufferWritePos != token.NoPos {
		c.bad(c.bufferWritePos, "unsupported", "bytes.NewBuffer graphs do not yet admit bytes.Buffer writes or Writer coercions")
	}
}

func (c *Compiler) emitVarintAndBits() {
	if !c.usesBinaryVarint && !c.usesBitsLen64 {
		return
	}
	var features []string
	if c.usesBinaryVarint {
		c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(binaryVarintRuntime)...)
		features = append(features, quote("encoding/binary.PutUvarint"), quote("encoding/binary.Uvarint"))
	}
	if c.usesSignedBinaryVarint {
		c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(signedBinaryVarintRuntime)...)
		features = append(features, quote("encoding/binary.PutVarint"), quote("encoding/binary.Varint"))
	}
	if c.usesBitsLen64 {
		c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(bitsLen64Runtime)...)
		features = append(features, quote("math/bits.Len64"))
	}
	stamp := c.files["go2rust-stdlib-adapters.json"]
	c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], []byte(","+strings.Join(features, ",")+"]}\n")...)
}

const bitsLen64Runtime = `
pub fn bits_len64(x: u64) -> i64 { (64 - x.leading_zeros()) as i64 }
`

const binaryVarintRuntime = `
pub fn put_uvarint(buf: Slice<u8>, mut x: u64) -> i64 {
    let mut i = 0usize;
    while x >= 128 {
        // A short destination may panic after storing its prefix; do
        // not prevalidate capacity or build a detached temporary buffer.
        buf.set(i, (x as u8) | 128);
        x >>= 7;
        i += 1;
    }
    buf.set(i, x as u8);
    (i + 1) as i64
}

pub fn uvarint(buf: Slice<u8>) -> (u64, i64) {
    buf.with_values(|b| {
        let mut x = 0;
        for (i, &v) in b.iter().enumerate() {
            if i == 10 { return (0, -11); }
            if v < 128 {
                if i == 9 && v > 1 { return (0, -10); }
                return (x | ((v as u64) << (i * 7)), (i + 1) as i64);
            }
            x |= ((v & 127) as u64) << (i * 7);
        }
        (0, 0)
    })
}
`

// Keep the sign transform in u64. In particular, no negation of i64::MIN
// is needed, and the short-write behavior and decode count come from the
// same live-slice implementation as the unsigned Go calls.
const signedBinaryVarintRuntime = `
pub fn put_varint(buf: Slice<u8>, x: i64) -> i64 {
    let u = (x as u64) << 1;
    put_uvarint(buf, if x < 0 { !u } else { u })
}
pub fn varint(buf: Slice<u8>) -> (i64, i64) {
    let (u, n) = uvarint(buf);
    let x = (u >> 1) as i64;
    (if u & 1 != 0 { !x } else { x }, n)
}
`

func (c *Compiler) byteReaderAdapters(rt []byte, provided []string) ([]byte, []string) {
	if c.usesByteReader {
		var variants, arms string
		if c.usesByteBuffer {
			variants = "    Buffer(BytesBuffer),\n"
			arms = "            Self::Buffer(b) => b.read_byte(),\n"
			buffer := byteReadFromBuffer
			if c.usesByteBufferViews {
				buffer = byteReadFromViewedBuffer
			} else if c.usesSeededByteBuffer {
				buffer = strings.Replace(buffer, "            if b.off == b.data.len() {", seededByteReads+"            if b.off == b.data.len() {", 1)
			}
			rt = append(rt, []byte(buffer)...)
		}
		core := strings.ReplaceAll(byteReaderRuntime, "__BUFFER_VARIANT__", variants)
		core = strings.ReplaceAll(core, "__BUFFER_ARM__", arms)
		rt = append(rt, []byte(c.enableByteReaderCapabilities(core))...)
		provided = append(provided, "io.ByteReader (closed *bytes.Reader and *bytes.Buffer handles)")
		if c.byteReaderCapability {
			rt = append(rt, []byte(c.byteReaderCapabilityStockRuntime())...)
			provided = append(provided, "io.Reader to io.ByteReader (exact comma-ok capability)")
		}
	}
	if c.usesBinaryReadUvarint {
		rt = append(rt, []byte(binaryReadUvarintRuntime)...)
		provided = append(provided, "encoding/binary.ReadUvarint")
	}
	return rt, provided
}

const byteReaderRuntime = `
#[derive(Clone, Default)]
pub enum ByteReader {
    #[default]
    Nil,
    Bytes(BytesReader),
__BUFFER_VARIANT__}

impl ByteReader {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }

    pub fn read_byte(&self) -> (u8, GError) {
        match self {
            Self::Nil => panic!("nil Go io.ByteReader"),
            Self::Bytes(b) => b.read_byte(),
__BUFFER_ARM__        }
    }
}

impl BytesReader {
    pub fn as_byte_reader(&self) -> ByteReader {
        ByteReader::Bytes(self.clone())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|s| {
            if s.pos >= s.data.len() { return (0, eof()); }
            let byte = s.data.get(s.pos as usize);
            s.pos += 1;
            (byte, None)
        })
    }
}
`

const byteReadFromBuffer = `
impl BytesBuffer {
    pub fn as_byte_reader(&self) -> ByteReader {
        ByteReader::Buffer(self.clone())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|b| {
            if b.off == b.data.len() {
                b.data.clear();
                b.off = 0;
                return (0, eof());
            }
            let byte = b.data[b.off];
            b.off += 1;
            (byte, None)
        })
    }
}
`

const seededByteReads = `
            if let Some(s) = &b.seed {
                if b.off == s.len() as usize {
                    b.seed = Some(s.view(None, Some(0), None));
                    b.off = 0;
                    return (0, eof());
                }
                let byte = s.get(b.off);
                b.off += 1;
                return (byte, None);
            }
`

func seededBufferRuntime(base string) string {
	apply := func(old, new string) {
		if strings.Count(base, old) != 1 {
			fail("codegen", "unexpected exact bytes.Buffer runtime shape")
		}
		base = strings.Replace(base, old, new, 1)
	}
	apply("struct BufferState {\n", "struct BufferState {\n    seed: Option<Slice<u8>>,\n")
	apply("pub fn read(&self, dst: Slice<u8>) -> ReadResult {\n        self.0.with_mut(|b| {", `pub fn read(&self, dst: Slice<u8>) -> ReadResult {
        self.0.with_mut(|b| {
            if let Some(s) = &b.seed {
                if b.off == s.len() as usize {
                    b.seed = Some(s.view(None, Some(0), None));
                    b.off = 0;
                    return (0, if dst.len() == 0 { None } else { eof() });
                }
                let n = dst.copy_from(s.view(Some(b.off), None, None));
                b.off += n as usize;
                return (n, None);
            }`)
	apply("            // No byte slices into b.data can escape this supported API.", "            assert!(b.seed.is_none(), \"seeded bytes.Buffer writes are outside the generated ABI\");\n            // No byte slices into b.data can escape this supported API.")
	apply("self.0.with(|b| Str::new(&b.data[b.off..]))", `self.0.with(|b| match &b.seed {
                Some(s) => s.view(Some(b.off), None, None).with_values(Str::new),
                None => Str::new(&b.data[b.off..]),
            })`)
	return base + `
pub fn new_bytes_buffer(data: Slice<u8>) -> BytesBuffer {
    BytesBuffer(Ptr::new(BufferState { seed: Some(data), ..BufferState::default() }))
}
`
}

const binaryReadUvarintRuntime = `
std::thread_local! {
    static BINARY_VARINT_OVERFLOW: Rc<Str> =
        Rc::new(Str::new(b"binary: varint overflows a 64-bit integer"));
}

pub fn read_uvarint(r: ByteReader) -> (u64, GError) {
    let mut x = 0;
    for i in 0..10 {
        let (b, err) = r.read_byte();
        if err.is_some() {
            return (x, if i != 0 && is_eof(&err) { unexpected_eof() } else { err });
        }
        if b < 128 {
            if i == 9 && b > 1 { break; }
            return (x | ((b as u64) << (i * 7)), None);
        }
        x |= ((b & 127) as u64) << (i * 7);
    }
    (x, BINARY_VARINT_OVERFLOW.with(|e| Some(e.clone())))
}
`
