package compiler

type bufferMutation uint8

const (
	bufferRune bufferMutation = 1 << iota
	bufferReset
	bufferTransfer
	bufferByte
)

func (c *Compiler) emitBufferMutation() (string, []string) {
	var rt string
	var methods []string
	readFrom := c.bufioReadFrom != nil && c.bufioReadFrom.usedAt.IsValid()
	if !c.usesByteBufferViews && (c.bufferMutation&(bufferRune|bufferTransfer|bufferByte) != 0 || readFrom) {
		rt += bufferAppendBorrowed
	}
	if c.bufferMutation&bufferByte != 0 {
		if c.usesByteBufferViews {
			rt += viewedBufferWriteByteRuntime
			methods = append(methods, "bytes.Buffer.WriteByte (pinned heap zero local)")
		} else {
			rt += bufferWriteByteRuntime
			methods = append(methods, "bytes.Buffer.WriteByte (capacity-private zero local)")
		}
	}
	if c.bufferMutation&bufferRune != 0 {
		if c.usesByteBufferViews {
			rt += viewedBufferRuneRuntime
		} else {
			rt += bufferWriteRuneRuntime
		}
		methods = append(methods, "bytes.Buffer.WriteRune")
	}
	if c.bufferMutation&bufferReset != 0 {
		if c.usesByteBufferViews {
			rt += viewedBufferResetRuntime
		} else {
			rt += bufferResetRuntime
		}
		methods = append(methods, "bytes.Buffer.Reset")
	}
	if c.bufferMutation&bufferTransfer != 0 {
		if c.usesByteBufferViews {
			rt += viewedBufferTransferRuntime
		} else {
			rt += bufferTransferRuntime
		}
		methods = append(methods, "bytes.Buffer.WriteTo (concrete buffer destination)")
	}
	return rt, methods
}

const bufferAppendBorrowed = `
fn append_buffer_bytes(b: &mut BufferState, bytes: &[u8]) {
    if b.off == b.data.len() {
        b.data.clear();
        b.off = 0;
    }
    let remaining = b.data.len() - b.off;
    if b.off > 0 && b.off >= remaining && bytes.len() > b.data.capacity() - b.data.len() {
        b.data.copy_within(b.off.., 0);
        b.data.truncate(remaining);
        b.off = 0;
    }
    b.data.extend_from_slice(bytes);
}
`

const bufferWriteByteRuntime = `
impl BytesBuffer {
    pub fn write_byte(&self, value: u8) -> GError {
        self.0.with_mut(|b| append_buffer_bytes(b, &[value]));
        None
    }
}
`

const viewedBufferWriteByteRuntime = `
impl BytesBuffer {
    pub fn write_byte(&self, value: u8) -> GError {
        self.0.with_mut(|b| {
            let start = b.reserve_write(1);
            b.data.set(start, value);
        });
        None
    }
}
`

const bufferWriteRuneRuntime = `
impl BytesBuffer {
    pub fn write_rune(&self, rune: i32) -> WriteResult {
        let scalar = char::from_u32(rune as u32).unwrap_or(char::REPLACEMENT_CHARACTER);
        let mut scratch = [0u8;4];
        let bytes = scalar.encode_utf8(&mut scratch).as_bytes();
        self.0.with_mut(|b| append_buffer_bytes(b, bytes));
        (bytes.len() as i64, None)
    }
}
`

const bufferResetRuntime = `
impl BytesBuffer {
    pub fn reset(&self) {
        self.0.with_mut(|b| { b.data.clear(); b.off = 0; });
    }
}
`

const goPtrBufferIdentity = `
impl<T> Ptr<T> {
    pub(crate) fn same_buffer_place(&self, rhs: &Self) -> bool {
        match (&self.0, &rhs.0) {
            (Some(l), Some(r)) => Rc::ptr_eq(l, r),
            _ => false,
        }
    }
}
`

const bufferTransferRuntime = `
impl BytesBuffer {
    pub fn write_to_buffer(&self, dst: BytesBuffer) -> (i64, GError) {
        // Only owned buffer storage is admitted to this adapter. There is
        // no external view of capacity or bytes after a self-transfer.
        let same = self.0.same_buffer_place(&dst.0);
        self.0.with_mut(|src| {
            let n = src.data.len() - src.off;
            if n != 0 && !same {
                // The exact destination cannot call back into src. No
                // intermediate allocation is needed to stage the bytes.
                dst.0.with_mut(|target| append_buffer_bytes(target, &src.data[src.off..]));
            }
            src.data.clear();
            src.off = 0;
            (n as i64, None)
        })
    }
}
`
