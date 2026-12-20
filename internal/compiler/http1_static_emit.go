package compiler

import (
	"bytes"
	"fmt"
	"go/types"
	"strings"
)

// quoteExpr is the real compiler rustLiteralByteString for payload bytes;
// quoteText is the real quote for Rust &str (MIME types, validated routes).
func (h http1Handler) render(rustName string, quoteExpr func(string) string) string {
	var w strings.Builder
	if p:=h.context;p!=nil {
		mime:="None"
		if p.successMIME!="" {mime="Some("+quote(p.successMIME)+")"}
		fmt.Fprintf(&w,"pub fn %s() -> &'static crate::go_http1::ContextPlan {\n",rustName)
		fmt.Fprintf(&w,"static PLAN: crate::go_http1::ContextPlan = crate::go_http1::ContextPlan { start: %s, end: %s, cancel_prefix: %s, success: %s, success_mime: %s, delay_ns: %du64, cancel_status: %du16 };\n&PLAN\n}\n",quoteExpr(p.start),quoteExpr(p.end),quoteExpr(p.cancelPrefix),quoteExpr(p.successBody),mime,p.delayNS,p.cancelStatus)
		return w.String()
	}
	fmt.Fprintf(&w,"pub fn %s(_rg_w: &mut crate::go_http1::TextResponseWriter, _rg_req: &crate::go_http1::Request) {\n",rustName)
	var emit func([]http1Operation)
	emit=func(ops []http1Operation) {
		for _,op:=range ops {
			switch op.kind {
			case 0:
				if len(op.bytes)!=0 {fmt.Fprintf(&w,"_rg_w.write_text(%s);\n",quoteExpr(op.bytes))}
			case 1:
				w.WriteString("for (_rg_hdr_name, _rg_hdr_values) in _rg_req.headers() {\n")
				emit(op.children)
				w.WriteString("}\n")
			case 2:
				w.WriteString("for _rg_hdr_val in _rg_hdr_values {\n")
				emit(op.children)
				w.WriteString("}\n")
			case 3:
				// rust &raw bytes, never Display/UTF-8; producer guarantees
				// these are read-only Go values and finite unflagged format.
				for _,p:=range op.fragments {
					switch p.variable {
					case 0:
						if p.text!="" {fmt.Fprintf(&w,"_rg_w.write_text(%s);\n",quoteExpr(p.text))}
					case 1:
						w.WriteString("_rg_w.write_text(_rg_hdr_name.bytes());\n")
					case 2:
						w.WriteString("_rg_w.write_text(_rg_hdr_val.bytes());\n")
					}
				}
			default:
				panic("invalid closed HTTP operation")
			}
		}
	}
	emit(h.body)
	w.WriteString("}\n")
	return w.String()
}

func (p *http1StaticPlan) renderEntry(rustName string, quoteText func(string) string, lower func(*types.Func) string) string {
	var w bytes.Buffer
	// Expose only within the emitted leaf. A separate test copy may append a
	// proof helper here that uses this exact compiled registration table.
	w.WriteString("fn __rg_http_static_routes() -> &'static [crate::go_http1::Route] {\n    static ROUTES: &[crate::go_http1::Route] = &[\n")
	for _,r:=range p.routes {
		h:=p.handlers[p.declByFn[r.fn]]
		mime:="crate::go_http1::ResponseMime::Static(None)"
		if h.headerEcho {mime="crate::go_http1::ResponseMime::HeaderEcho"} else if h.bodyType!="" {mime="crate::go_http1::ResponseMime::Static(Some("+quoteText(h.bodyType)+"))"}
		kind:="Text"
		if h.context!=nil {kind="Context"}
		fmt.Fprintf(&w,"        crate::go_http1::Route { path: %s, handler: crate::go_http1::Handler::%s(%s), mime: %s },\n",quoteText(r.path),kind,lower(r.fn),mime)
	}
	w.WriteString("    ];\n    ROUTES\n}\n")
	fmt.Fprintf(&w,"pub fn %s() {\n    let _ = crate::go_http1::listen_and_serve(%s, %du16, __rg_http_static_routes());\n}\n",rustName,quoteText(p.host),p.port)
	return w.String()
}
