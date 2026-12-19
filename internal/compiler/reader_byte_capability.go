package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// Collect before emitting interface conversions in any selected file. The
// existing native-bufio graph provides operand-order, capacity, and local
// callback ownership gates for this exact assertion/lowering.
func (c *Compiler) collectByteReaderCapability() {
	if !c.nativeBufioGraph || c.pkgs["io"] != nil {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				a, ok := node.(*ast.TypeAssertExpr)
				if ok && e.readerByteAssertionShape(a) {
					c.byteReaderCapability = true
					// Even a retained but unused assertion needs the same
					// identity runtime as conversions emitted earlier.
					e.markStreamIO(bufferedReader)
					e.markStreamIO(streamByteReader)
				}
				return !c.byteReaderCapability
			})
			if c.byteReaderCapability {
				return
			}
		}
	}
}

func (e Emitter) readerByteAssertionShape(a *ast.TypeAssertExpr) bool {
	if a.Type == nil || !e.p.Info.Types[a].HasOk() ||
		e.readerKind(e.p.Info.TypeOf(a.X)) != streamReader ||
		e.readerKind(e.p.Info.TypeOf(a.Type)) != streamByteReader {
		return false
	}
	t, ok := e.p.Info.TypeOf(a).(*types.Tuple)
	return ok && t.Len() == 2
}

func (e Emitter) readerByteAssertion(a *ast.TypeAssertExpr) string {
	if !e.c.byteReaderCapability || !e.readerByteAssertionShape(a) {
		return ""
	}
	e.checkSiblingTrapOrder([]ast.Expr{a.X}, "byte reader assertion mixes calls with potentially trapping operands")
	e.markStreamIO(bufferedReader) // Supplies the private native identity channel.
	e.markStreamIO(streamByteReader)
	return "(" + e.eval(a.X, nil) + ").byte_reader()"
}

func directStockReaderByteMethod(t types.Type) bool {
	sel := types.NewMethodSet(t).Lookup(nil, "ReadByte")
	if sel == nil {
		return false
	}
	m, ok := sel.Obj().Type().(*types.Signature)
	return ok && !m.Variadic() && m.Params().Len() == 0 && m.Results().Len() == 2 &&
		types.Identical(m.Results().At(0).Type(), types.Typ[types.Uint8]) && goError(m.Results().At(1).Type())
}

func (c *Compiler) byteReaderCapabilityStockRuntime() string {
	out := byteReaderCapabilityRuntime
	if c.usesByteBuffer {
		out += capableMemoryReader("BytesBuffer")
	}
	if c.usesStringReader {
		out += capableMemoryReader("StringReader") + stringReaderByteRuntime
	}
	return out + capableMemoryReader("BytesReader")
}

func capableMemoryReader(name string) string {
	return "\nimpl " + name + ` {
    pub(crate) fn as_capable_reader(&self) -> Reader {
        self.as_reader().with_identity(self.as_byte_reader())
    }
}
`
}

func (c *Compiler) bufferedByteReaderAdapter() []byte {
	if !c.byteReaderCapability {
		return nativeBufioRuntime
	}
	return append(append([]byte(nil), nativeBufioRuntime...), []byte(`
impl BufferedReader {
    pub fn as_byte_reader(&self) -> crate::go_io::ByteReader {
        crate::go_io::ByteReader::Buffered(self.clone())
    }
}
`)...)
}

// Neither assertion nor conversion calls the underlying Read/ReadByte.
// Cloning a capability only retains its original pointer/closure identity.
const byteReaderCapabilityRuntime = `
impl Reader {
    pub(crate) fn byte_reader(&self) -> (ByteReader, bool) {
        if let Some(c) = self.identity::<ByteReader>() {
            return (c.clone(), true);
        }
        if let Some(b) = self.identity::<BufferedReader>() {
            return (b.as_byte_reader(), true);
        }
        (ByteReader::Nil, false)
    }
}
impl ByteReader {
    pub(crate) fn from_read_byte(f: impl Fn() -> (u8, GError) + 'static) -> Self {
        Self::Callback(Rc::new(f))
    }
}
`

const stringReaderByteRuntime = `
impl StringReader {
    pub(crate) fn as_byte_reader(&self) -> ByteReader {
        let same = self.clone();
        ByteReader::from_read_byte(move || same.read_byte())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|s| {
            if s.pos >= s.data.len() { return (0, eof()); }
            let b = s.data.bytes()[s.pos];
            s.pos += 1;
            (b, None)
        })
    }
}
`

func (c *Compiler) enableByteReaderCapabilities(core string) string {
	if !c.byteReaderCapability {
		return core
	}
	const fields = "    Bytes(BytesReader),\n"
	const arm = "            Self::Bytes(b) => b.read_byte(),\n"
	if strings.Count(core, fields) != 1 || strings.Count(core, arm) != 1 {
		fail("stdlib-profile", "cannot identify exact ByteReader capability fields")
	}
	return strings.Replace(strings.Replace(core, fields, fields+
		"    Buffered(BufferedReader),\n    Callback(Rc<dyn Fn() -> (u8, GError)>),\n", 1),
		arm, arm+"            Self::Buffered(b) => b.read_byte(),\n            Self::Callback(f) => f(),\n", 1)
}
