package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

type nativeCoreTypeOfInput struct {
	call *ast.CallExpr
	dynamic []types.Type
	mayNil bool
}

// The actual two original callers may have different proven input
// families. Form their exact closed union only after both physical
// providers are attested. The shared D pure format row parser is
// reused, but the TypeOf ordinary panic site has its own terminal
// receipt, distinct from Preview's recover frame.
type nativeCoreTypeOfDomain struct {
	source *nativeCoreTypeErrorTextSource
	inputs []nativeCoreTypeOfInput
	dynamic []types.Type
	mayNil bool
	residual []encoderFallbackRow
}

func (q *nativeCoreTypeErrorTextSource) prepareTypeOfDomain(inputs []nativeCoreTypeOfInput,
	covers func(*Package,*ast.CallExpr,*types.Func,[]types.Type,bool)bool) *nativeCoreTypeOfDomain {
	if q==nil || q.domain==nil || covers==nil || len(inputs)!=len(q.typeSites) {
		return nil
	}
	p:=q.domain.p
	out:=&nativeCoreTypeOfDomain{source:q}
	seen:=map[*ast.CallExpr]bool{}
	for _,call:=range q.typeSites {
		seen[call]=true
	}
	for _,input:=range inputs {
		if input.call==nil || !seen[input.call] {
			return nil
		}
		delete(seen,input.call)
		var local []types.Type
		for _,t:=range input.dynamic {
			if t==nil {
				return nil // actual nil interface has its separate bit
			}
			if _,unknown:=types.Unalias(t).Underlying().(*types.Interface);unknown {
				return nil
			}
			t=types.Unalias(t)
			for _,prior:=range local {
				if types.Identical(prior,t) {
					return nil
				}
			}
			local=append(local,t)
			add:=true
			for _,prior:=range out.dynamic {
				add=add && !types.Identical(prior,t)
			}
			if add {
				out.dynamic=append(out.dynamic,t)
				valid:=false
				for _,allowed:=range q.valid {
					valid=valid || types.Identical(t,allowed)
				}
				if !valid {
					out.residual=append(out.residual,encoderFallbackValueRow(t))
				}
			}
		}
		if !covers(p,input.call,q.typeOf,append([]types.Type(nil),local...),input.mayNil) {
			return nil
		}
		out.mayNil=out.mayNil || input.mayNil
		out.inputs=append(out.inputs,nativeCoreTypeOfInput{input.call,local,input.mayNil})
	}
	if len(seen)!=0 {
		return nil
	}
	return out
}

type nativeCoreTypeErrorTextReady struct {
	source *nativeCoreTypeErrorTextSource
	typeDomain *nativeCoreTypeOfDomain
	c *Compiler
	init *closedPackageInitPlan
	writer *closedEncoderWriterEmission
	payloads *ordinaryAnyPayloadInstall
	pull *ordinaryOwnedPullProtocol
}

// No isolated writer, enum or method-set promise is sufficient. Before
// commit, require actual provider receipts for all lazy record input
// sites and a separate TypeOf formatter/terminal panic, using the same
// typed original writer and prepared data payload. Still no install.
func (q *nativeCoreTypeErrorTextSource) prepareText(c *Compiler,init *closedPackageInitPlan,
	writer *closedEncoderWriterEmission,payload *ordinaryAnyPayloadInstall,pull *ordinaryOwnedPullProtocol,
	typesOf *nativeCoreTypeOfDomain,
	ownsObserver func(*Package,*ast.CallExpr,*types.Func,*types.Named,*types.Var)bool,
	acceptsResidual func(*Package,*ast.CallExpr,encoderFallbackRow)bool,
	ownsTypePanic func(*Package,*ast.CallExpr,*ast.CallExpr,*types.Var)bool,
) *nativeCoreTypeErrorTextReady {
	if q==nil || q.domain==nil || c==nil || init==nil || writer==nil || writer.preview==nil ||
		writer.preview.declaration==nil || writer.init!=init || writer.p!=q.domain.p ||
		writer.panics==nil || !writer.panics.complete() ||
		payload==nil || payload.pkg!=q.domain.p || payload.roles.bigInt==nil || !types.Identical(payload.roles.bigInt,q.bigPtr) ||
		pull==nil || pull.iface!=q.domain.iter || !pull.pkgs[q.domain.p] || !pull.cases[q.iterCase] ||
		typesOf==nil || typesOf.source!=q || ownsObserver==nil || acceptsResidual==nil || ownsTypePanic==nil {
		return nil
	}
	p:=q.domain.p
	if p.Info.Defs[writer.preview.declaration.Name]!=q.domain.preview ||
		!ownsTypePanic(p,q.panicCall,q.formatCall,q.typeVar) {
		return nil
	}
	for _,row:=range q.observerSites {
		var named *types.Named
		if row.record!=nil && row.index==nil {
			named=row.record.named
		} else if row.index!=nil && row.record==nil {
			named=row.index.named
		}
		if named==nil || row.call==nil || row.field==nil || row.method==nil ||
			!ownsObserver(p,row.call,row.method,named,row.field) {
			return nil
		}
	}
	for _,row:=range typesOf.residual {
		if row.value==encoderFallbackUnproved || row.goName=="" ||
			!acceptsResidual(p,q.formatCall,row) {
			return nil
		}
	}
	return &nativeCoreTypeErrorTextReady{q,typesOf,c,init,writer,payload,pull}
}

func (q *nativeCoreTypeErrorTextReady) active(e Emitter) bool {
	return q!=nil && q.source!=nil && q.c==e.c && e.c!=nil && e.p==q.source.domain.p &&
		!e.test && e.production() && e.genericName=="" && e.c.closedPackageInit==q.init &&
		e.c.closedEncoderWriterEmission==q.writer && e.c.ordinaryOwnedPull==q.pull &&
		e.c.hasOrdinaryAnyDataRole(e.p) && types.Identical(e.c.ordinaryAnyPayloadRoles(e.p.Type).bigInt,q.source.bigPtr)
}

// Candidate function body for the exact original typeErrorPreview.
// Do not pull an iterator, eagerly render the Error record, or run
// Preview before TypeOf. The tag test preserves typed nil Iter (an
// actual nonnil interface holding a nil receiver) as OwnedPull.
func (q *nativeCoreTypeErrorTextReady) previewBody(e Emitter,d *ast.FuncDecl) string {
	if !q.active(e) || d!=q.source.previewDecl ||
		e.p.Info.Defs[d.Name]!=q.source.domain.typePreview {
		return ""
	}
	s:=q.source
	v:=e.eval(s.previewRead,s.previewVar.Type())
	of:=e.object(s.typeOf,s.typeOf.Name())
	preview:=e.object(s.domain.preview,s.domain.preview.Name())
	return "{ match "+v+" { "+ordinaryAnyRustType+"::Nil => crate::go_string::Str::new(b\"null\"), "+
		ordinaryAnyRustType+"::OwnedPull(_) => crate::go_string::Str::new(b\"gojq.Iter\"), "+
		"_g_preview_value => { let _g_preview_type = "+of+"(_g_preview_value.clone()); "+
		"let _g_preview_text = "+preview+"(_g_preview_value); "+
		"crate::go_string::Str::new(&[_g_preview_type.bytes(), b\" (\", _g_preview_text.bytes(), b\")\"].concat()) } } }"
}

// Candidate rendering of the original TypeOf body. The callback is
// the independently prepared actual ordinary panic renderer, bound to
// both exact original calls and the residual domain. Never substitute
// a host debug string, recover frame or unreachable marker here even
// when the proved residual set is empty.
func (q *nativeCoreTypeErrorTextReady) typeBody(e Emitter,d *ast.FuncDecl,
	renderPanic func(Emitter,*nativeCoreTypeOfDomain,*ast.CallExpr,*ast.CallExpr,string)string,
) string {
	if !q.active(e) || d!=q.source.typeDecl || e.p.Info.Defs[d.Name]!=q.source.typeOf || renderPanic==nil {
		return ""
	}
	s:=q.source
	fallback:=renderPanic(e,q.typeDomain,s.panicCall,s.formatCall,"_g_invalid_type")
	if fallback=="" {
		return ""
	}
	v:=e.eval(s.typeRead,s.typeVar.Type())
	var arms []string
	for _,row:=range []struct{tags []string;text string}{
		{[]string{"Nil"},"null"},{[]string{"Bool"},"boolean"},
		{[]string{"Int","Float64","BigInt"},"number"},{[]string{"Str"},"string"},
		{[]string{"Array"},"array"},{[]string{"Object"},"object"},
	} {
		var tags []string
		for _,tag:=range row.tags {
			pattern:=ordinaryAnyRustType+"::"+tag
			if tag!="Nil" {
				pattern+="(_)"
			}
			tags=append(tags,pattern)
		}
		arms=append(arms,strings.Join(tags," | ")+" => crate::go_string::Str::new(b\""+row.text+"\"), ")
	}
	return "{ match "+v+" { "+strings.Join(arms,"")+"_g_invalid_type => { "+fallback+" } } }"
}
