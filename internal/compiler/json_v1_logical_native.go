package compiler

import (
	"go/ast"
	"go/types"
)

const liveLogicalDecoderRustType = "crate::go_json_v1_stream::LiveLogicalDecoder"

// The same Rust decoder representation can hold either original *Decoder
// origin. The checked producer structs still restrict the direct Whole
// Decode capture and the distinct retained Token/More receiver: the
// compiler does not gain arbitrary interleaving or Reader admission.
type liveLogicalDecoderBridge struct {
	fields  *logicalDecoderFieldTicket
	inputs  *logicalDecoderReaderInputs
	fresh   map[*ast.CallExpr]*logicalDecoderProducer
	mode    map[*ast.CallExpr]*logicalDecoderProducer
	whole   map[*ast.FuncLit]*logicalDecoderProducer
	more    map[*ast.CallExpr]bool
	token   map[*ast.CallExpr]bool
}

// These callbacks come from the combined checked application phase, not
// inferred runtime flags: they cover each physical same-window Reader
// receiver/source and each established data/op interface carrier.
func prepareLiveLogicalDecoderBridge(fields *logicalDecoderFieldTicket, inputs *logicalDecoderReaderInputs,
	readerReady func(*logicalDecoderReaderInputs, *logicalDecoderProducer) bool,
	tokenPayloadReady func(*logicalDecoderTokenTicket, []*ast.CallExpr, []*ast.CallExpr) bool) *liveLogicalDecoderBridge {
	if fields == nil || inputs == nil || inputs.pull != fields || len(fields.producers) != 2 ||
		fields.stream == nil || len(fields.more) == 0 || len(fields.tokenRead) == 0 ||
		readerReady == nil || tokenPayloadReady == nil ||
		!tokenPayloadReady(fields.stream, fields.more, fields.tokenRead) {
		return nil
	}
	out := &liveLogicalDecoderBridge{fields: fields, inputs: inputs,
		fresh: make(map[*ast.CallExpr]*logicalDecoderProducer),
		mode: make(map[*ast.CallExpr]*logicalDecoderProducer),
		whole: make(map[*ast.FuncLit]*logicalDecoderProducer),
		more: make(map[*ast.CallExpr]bool), token: make(map[*ast.CallExpr]bool)}
	for _, p := range fields.producers {
		if p == nil || !readerReady(inputs, p) || p.newDecoder == nil || p.useNumber == nil ||
			out.fresh[p.newDecoder] != nil || out.mode[p.useNumber] != nil {
			return nil
		}
		out.fresh[p.newDecoder], out.mode[p.useNumber] = p, p
		switch p.kind {
		case liveDecoderOwnedClosure:
			if p.closure == nil || p.decode == nil || len(out.whole) != 0 {
				return nil
			}
			out.whole[p.closure] = p
		case liveDecoderTokenMethod:
			if p.relay == nil || p.relayMethod == nil {
				return nil
			}
		default:
			return nil
		}
	}
	if len(out.whole) != 1 {
		return nil
	}
	for _, n := range fields.more {
		if n == nil || out.more[n] {
			return nil
		}
		out.more[n] = true
	}
	for _, n := range fields.tokenRead {
		if n == nil || out.more[n] || out.token[n] {
			return nil
		}
		out.token[n] = true
	}
	return out
}

func (p *liveLogicalDecoderBridge) constructor(call *ast.CallExpr, realHolderReader string, source *types.Var) string {
	if p == nil || realHolderReader == "" || p.fresh[call] == nil || p.fresh[call].reader != source {
		return ""
	}
	// realHolderReader must be the original opaque holder-as-Reader view;
	// even a file-backed holder must not reveal a numeric fd or File tag.
	return liveLogicalDecoderRustType + "::new(" + realHolderReader + ")"
}

func (p *liveLogicalDecoderBridge) useNumber(call *ast.CallExpr, receiver string, source *types.Var) string {
	if p == nil || receiver == "" || p.mode[call] == nil || p.mode[call].decoder != source {
		return ""
	}
	return "(" + receiver + ").set_use_number()"
}

func (p *liveLogicalDecoderBridge) closure(lit *ast.FuncLit, decoder string, source *types.Var) string {
	if p == nil || decoder == "" || p.whole[lit] == nil || p.whole[lit].decoder != source {
		return ""
	}
	return "crate::go_json_v1_stream::AnyErrorPull::from_live_logical_decoder(" + decoder + ")"
}

func (p *liveLogicalDecoderBridge) streamCall(call *ast.CallExpr, receiver string, field *types.Var) string {
	if p == nil || receiver == "" || p.fields.stream.decoder != field {
		return ""
	}
	switch {
	case p.more[call]:
		return "(" + receiver + ").more()"
	case p.token[call]:
		return "(" + receiver + ").token()"
	}
	return ""
}

// Add ONLY to the already prepared live Token engine. This does not alter
// the existing stock ephemeral Token or ordinary numbered Decoder output.
func extendLiveLogicalDecoderWindow(window []byte) []byte {
	const tail = "\n}\n\npub(crate) use live_window::SyntaxError;\npub(crate) use live_window::TokenDecoder;"
	return []byte(replaceJSONV1Live(string(window), tail,
		closedLiveLogicalWholeValue+tail+"\n"+closedLiveLogicalDecoderRuntime))
}

const closedLiveLogicalWholeValue = `
impl TokenDecoder {
    pub(super) fn owned_whole_value(&self) -> (ScalarAny, GError) {
        // The exact original plain constructor set UseNumber. No Token or
        // More call can run on this physical decoder; the bound stream
        // constructor owns a different shared decoder and uses its state.
        let result = self.0.with_mut(|d| {
            debug_assert!(d.use_number && d.state == TokenState::Top && d.stack.is_empty());
            d.scalar()
        });
        match result {
            Ok(value) => (value, None),
            Err(error) => (ScalarAny::Nil, error),
        }
    }
}
`

const closedLiveLogicalDecoderRuntime = `
#[derive(Clone, Default)]
pub(crate) struct LiveLogicalDecoder(Option<TokenDecoder>);

impl LiveLogicalDecoder {
    pub(crate) fn new(reader: crate::go_io::Reader) -> Self {
        Self(Some(TokenDecoder::new(reader)))
    }
    pub(crate) fn set_use_number(&self) {
        self.0.as_ref().expect("nil proved logical Go JSON decoder").set_use_number();
    }
    // The separately prepared, direct core module Decode has a fresh
    // File-backed Reader and owns this same live whole-value scanner.
    // No Token/More site or alternate writer is authorized by this method.
    pub(crate) fn decode_owned_module_value(&self) -> (crate::go_closed_any::ScalarAny, GError) {
        self.0.as_ref().expect("nil proved logical Go JSON decoder").owned_whole_value()
    }
    pub(crate) fn token(&self) -> (crate::go_closed_any::ScalarAny, GError) {
        self.0.as_ref().expect("nil proved logical Go JSON decoder").token()
    }
    pub(crate) fn more(&self) -> bool {
        self.0.as_ref().expect("nil proved logical Go JSON decoder").more()
    }
}

impl std::fmt::Debug for LiveLogicalDecoder {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("LiveLogicalDecoder").field("present", &self.0.is_some()).finish()
    }
}

impl AnyErrorPull {
    pub(crate) fn from_live_logical_decoder(decoder: LiveLogicalDecoder) -> Self {
        Self(Some(std::rc::Rc::new(move || {
            // Exact original named return is zero at every invocation.
            // Sticky EOF, transport or syntax identity is still owned by
            // the original FrameReader retained by that single closure.
            decoder.0.as_ref().expect("nil proved logical Go JSON decoder").owned_whole_value()
        })))
    }
}
`
