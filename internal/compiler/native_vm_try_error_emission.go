package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// Actual tagged runtime rows reaching the original try switch. A
// private stock concrete type may not be present in imported export
// data; its row therefore needs a real physical source and its actual
// native owner to prove non-ValueError membership, not a guessed
// nominal label. Only the exact two core ValueError members are valid.
type nativeVMTryRuntimeRow struct {
	p *Package
	site ast.Node
	nominal types.Type // nil only for an exact opaque native provider
	variant string
}

type nativeVMTryRuntimeDomain struct {
	source *nativeVMTryErrorSource
	boundary *nativeCoreErrorBoundarySource
	methods *nativeCoreErrorMethodSets
	rows []nativeVMTryRuntimeRow
}

func prepareNativeVMTryRuntimeDomain(source *nativeVMTryErrorSource,
	boundary *nativeCoreErrorBoundarySource,methods *nativeCoreErrorMethodSets,
	rows []nativeVMTryRuntimeRow,
	covers func(*Package,*ast.TypeSwitchStmt,*types.Var,[]nativeVMTryRuntimeRow)bool,
	ownsRuntime func(nativeVMTryRuntimeRow,bool)bool,
) *nativeVMTryRuntimeDomain {
	if source==nil || source.p==nil || source.breakRole==nil || source.b.value==nil ||
		boundary==nil || boundary.core==nil || boundary.core.mixed!=source ||
		methods==nil || methods.domain!=boundary.core || len(rows)==0 ||
		covers==nil || ownsRuntime==nil {
		return nil
	}
	iface,_:=source.b.value.Underlying().(*types.Interface)
	if iface==nil || !source.matchesOrder(boundary.order) {
		return nil
	}
	expected:=map[string]*types.Named{"VMExit":source.b.exit,"VMHalt":source.b.halt,
		"VMTryEnd":source.b.end,"VMBreak":source.breakRole.nominal}
	seen:=map[string]bool{}
	unique:=map[struct{p *Package; site ast.Node; variant string}]bool{}
	physical:=map[*Package]bool{}
	for _,p:=range boundary.order {
		physical[p]=true
	}
	for _,row:=range rows {
		if row.p==nil || row.site==nil || row.variant=="" || !physical[row.p] ||
			!nativeCoreErrorActualNode(row.p,row.site) {
			return nil
		}
		key:=struct{p *Package; site ast.Node; variant string}{row.p,row.site,row.variant}
		if unique[key] {
			return nil
		}
		unique[key]=true
		member:=false
		if row.nominal!=nil {
			if _,unknown:=types.Unalias(row.nominal).Underlying().(*types.Interface);unknown {
				return nil
			}
			if !types.Implements(row.nominal,types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
				return nil
			}
			member=types.Implements(row.nominal,iface)
			want:=expected[row.variant]
			if want!=nil {
				if !types.Identical(row.nominal,types.NewPointer(want)) {
					return nil
				}
				seen[row.variant]=true
			} else {
				for _,n:=range expected {
					if types.Identical(row.nominal,types.NewPointer(n)) {
						return nil // the actual nominal pointer may not be retagged
					}
				}
			}
			if m,known:=methods.localMethod(source.p,nativeCoreErrorValueView,source.valueArm,row.nominal);known &&
				(member!=(m!=nil)) {
				return nil
			}
		} else if expected[row.variant]!=nil {
			return nil // the four concrete core variants aren't opaque stock errors
		}
		if member!=(row.variant=="VMExit" || row.variant=="VMHalt") ||
			!ownsRuntime(row,member) {
			return nil
		}
	}
	for variant:=range expected {
		if !seen[variant] {
			return nil
		}
	}
	candidate:=append([]nativeVMTryRuntimeRow(nil),rows...)
	if !covers(source.p,source.switchAt,source.breakRole.err,candidate) {
		return nil
	}
	return &nativeVMTryRuntimeDomain{source,boundary,methods,candidate}
}

// One inactive emitter plan for the complete original mixed switch,
// concrete Halt assertion and three nominal error records. It uses the
// same physical stack/Pull/Writer owners and actual D jsonMarshal
// receipt. It never installs the graph or an isolated error runtime.
type nativeVMTryErrorEmission struct {
	source *nativeVMTryErrorSource
	family *nativeVMTryRuntimeDomain
	cells *nativeVMCellEmitBundle
	text *nativeCoreTypeErrorTextReady
	marshal *preparedNativeCoreJSONMarshal
	typePanic func(Emitter,*nativeCoreTypeOfDomain,*ast.CallExpr,*ast.CallExpr,string)string
	c *Compiler
	init *closedPackageInitPlan
}

// Before the final command commit, join all physical source roles,
// without demanding that the shared Writer or stack is already active.
// The final renderer is handed the actually installed JSON marshal
// receipt and rechecks the same immutable source identities.
type nativeVMTryErrorEmitSource struct {
	family *nativeVMTryRuntimeDomain
	cells *nativeVMCellEmitBundle
	text *nativeCoreTypeErrorTextReady
	marshal *nativeCoreJSONMarshalSource
	typePanic func(Emitter,*nativeCoreTypeOfDomain,*ast.CallExpr,*ast.CallExpr,string)string
	c *Compiler
	init *closedPackageInitPlan
}

func prepareNativeVMTryErrorEmitSource(c *Compiler,init *closedPackageInitPlan,
	family *nativeVMTryRuntimeDomain,cells *nativeVMCellEmitBundle,
	text *nativeCoreTypeErrorTextReady,marshal *nativeCoreJSONMarshalSource,
	ownsToInt func(*Package,*ast.CallExpr,*types.Func)bool,
	ownsBirth func(*Package,*ast.ReturnStmt,*ast.UnaryExpr,ast.Expr,ast.Expr)bool,
	renderTypePanic func(Emitter,*nativeCoreTypeOfDomain,*ast.CallExpr,*ast.CallExpr,string)string,
) *nativeVMTryErrorEmitSource {
	if c==nil || init==nil || family==nil || family.source==nil || family.boundary==nil ||
		cells==nil || cells.stack==nil || cells.br==nil || cells.br.source!=family.source.breakRole ||
		cells.stack.entry==nil || cells.stack.entry.c!=c || cells.stack.entry.init!=init ||
		cells.stack.entry.io==nil || cells.stack.entry.io.retained==nil || cells.stack.entry.io.retained.arity==nil ||
		cells.stack.entry.io.retained.arity.statics[family.source.b.haltFn]!=1 ||
		cells.stack.forks==nil || cells.stack.forks.values==nil || cells.stack.forks.values.storage==nil ||
		text==nil || text.source==nil || text.source.domain!=family.boundary.core ||
		text.c!=c || text.init!=init || text.writer==nil || marshal==nil ||
		marshal.owner!=text.writer.owners || marshal.preview!=text.writer.preview ||
		ownsToInt==nil || ownsBirth==nil || renderTypePanic==nil {
		return nil
	}
	s:=family.source
	if marshal.pkg!=s.p || marshal.fn!=s.b.marshal ||
		!s.ownsMarshal(s.p,s.marshalCall,marshal.fn) ||
		!ownsToInt(s.p,s.toIntCall,s.b.toInt) {
		return nil
	}
	for _,birth:=range s.births {
		if !ownsBirth(s.p,birth.ret,birth.address,birth.payload,birth.code) {
			return nil
		}
	}
	return &nativeVMTryErrorEmitSource{family,cells,text,marshal,renderTypePanic,c,init}
}

func (q *nativeVMTryErrorEmitSource) afterStartup(marshal *preparedNativeCoreJSONMarshal) *nativeVMTryErrorEmission {
	if q==nil || q.family==nil || q.family.source==nil || q.c==nil || q.init==nil ||
		q.cells==nil || q.cells.stack==nil || q.cells.stack.entry==nil || q.cells.stack.entry.io==nil ||
		q.cells.stack.entry.io.retained==nil || q.text==nil || q.typePanic==nil || marshal==nil ||
		marshal.source!=q.marshal || marshal.compiler!=q.c || marshal.init!=q.init ||
		marshal.writer!=q.text.writer || q.c.closedPackageInit!=q.init {
		return nil
	}
	s:=q.family.source
	e:=Emitter{c:q.c,p:s.p}
	arity:=e.retainedArity()
	if arity==nil || arity!=q.cells.stack.entry.io.retained.arity || arity.statics[s.b.haltFn]!=1 ||
		!q.cells.stack.active(q.c) || !q.text.active(e) ||
		!marshal.ownsCall(s.p,s.marshalCall,s.b.marshal) {
		return nil
	}
	return &nativeVMTryErrorEmission{s,q.family,q.cells,q.text,marshal,q.typePanic,q.c,q.init}
}

func (q *nativeVMTryErrorEmission) active(e Emitter) bool {
	if q==nil || q.source==nil || q.family==nil || q.family.source!=q.source ||
		q.cells==nil || q.cells.stack==nil || q.text==nil || q.marshal==nil || q.typePanic==nil ||
		q.c!=e.c || e.c==nil || e.c.closedPackageInit!=q.init ||
		!e.production() || e.test || e.genericName!="" ||
		(e.p!=q.source.p && e.p!=q.source.cli) || !q.cells.stack.active(e.c) ||
		!q.marshal.matches(e.c,q.init,q.source.p) ||
		!e.c.hasOrdinaryAnyDataRole(e.p) || !e.c.usesErrorValues() {
		return false
	}
	return q.text.active(Emitter{c:e.c,p:q.source.p})
}

func (q *nativeVMTryErrorEmission) mark(e Emitter) {
	// The exact mixed nonzero nominal record pointers use the canonical
	// Ptr identity runtime. No special pointer-equality representation
	// for zero-size errors is inferred here.
	e.c.usesPtr=true
	e.c.usesScalarPointerIdentity=true
	e.c.usesOrdinaryIteratorErrors=true
}

// Preserve distinct actual original nominal value layouts, including
// HaltError's defined struct type (not a Rust alias). For the checked
// ValueError interface the private raw tagged handle is the closed
// representation; the actual switch uses exact membership and never
// manufactures an arbitrary value of this interface.
func (q *nativeVMTryErrorEmission) typeDecl(e Emitter,site *ast.TypeSpec) string {
	if !q.active(e) || e.p!=q.source.p || site==nil || site.Assign.IsValid() || site.TypeParams!=nil {
		return ""
	}
	obj,_:=e.p.Info.Defs[site.Name].(*types.TypeName)
	if obj==nil {
		return ""
	}
	n,_:=obj.Type().(*types.Named)
	s:=q.source
	if n==s.b.value {
		if _,ok:=site.Type.(*ast.InterfaceType);!ok {
			return ""
		}
		q.mark(e)
		t:=name(site.Name.Name)
		return "#[derive(Clone, Debug, Default)]\npub struct "+t+" { _g_value: crate::go_error::GoError }\n"+
			"impl "+t+" {\n"+
			"pub(crate) fn "+e.c.readableName(s.errorMethod,s.errorMethod.Name())+"(&self) -> crate::go_string::Str { self._g_value.as_ref().expect(\"nil Go error interface\").text() }\n"+
			"pub(crate) fn "+e.c.readableName(s.valueMethod,s.valueMethod.Name())+"(&self) -> "+ordinaryAnyRustType+
			" { crate::go_error::vm_error_value(&self._g_value).expect(\"nil ValueError interface\") }\n}\n"
	}
	if n!=s.b.exit && n!=s.b.halt && n!=s.b.end {
		return ""
	}
	if n==s.b.halt {
		if !types.Identical(e.p.Info.TypeOf(site.Type),s.b.exit) {
			return ""
		}
	} else if _,ok:=site.Type.(*ast.StructType);!ok {
		return ""
	}
	st,_:=n.Underlying().(*types.Struct)
	if st==nil {
		return ""
	}
	vis:="pub(crate)"
	if n.Obj().Exported() {
		vis="pub"
	}
	var body strings.Builder
	fmt.Fprintf(&body,"#[derive(Clone, Debug, Default)]\n%s struct %s {\n",vis,name(site.Name.Name))
	for i:=0;i<st.NumFields();i++ {
		field:=st.Field(i)
		if field.Embedded() || st.Tag(i)!="" {
			return ""
		}
		fmt.Fprintf(&body,"pub %s: %s,\n",name(field.Name()),e.valueType(field.Type(),site))
	}
	body.WriteString("}\n")
	q.mark(e)
	return body.String()
}

func (q *nativeVMTryErrorEmission) ownsMethod(e Emitter,fn *types.Func,d *ast.FuncDecl) bool {
	if !q.active(e) || e.p!=q.source.p || fn==nil || d==nil || e.p.Info.Defs[d.Name]!=fn {
		return false
	}
	b:=q.source.b
	return fn==b.exitError || fn==b.exitValue || fn==b.exitCode ||
		fn==b.haltError || fn==b.haltValue || fn==b.haltCode || fn==b.endError
}

// The original Error/Value/ExitCode methods remain physical generated
// method declarations. Halt's pointer-view conversions invoke only the
// corresponding original method; the source proof permits directly
// observing the same live underlying field without creating a second
// pointer or changing its nominal tag.
func (q *nativeVMTryErrorEmission) methodBody(e Emitter,fn *types.Func,d *ast.FuncDecl) string {
	if !q.ownsMethod(e,fn,d) {
		return ""
	}
	r:=fn.Type().(*types.Signature).Recv()
	if r==nil || r.Name()=="" || r.Name()=="_" || e.slots[r] {
		return ""
	}
	s,b:=q.source,q.source.b
	recv:=name(r.Name())
	value:=recv+".with(|r| r."+name(s.value.Name())+".clone())"
	code:=recv+".with(|r| r."+name(s.code.Name())+")"
	q.mark(e)
	switch fn {
	case b.exitValue,b.haltValue:
		return value
	case b.exitCode,b.haltCode:
		return code
	case b.endError:
		return "{ let _g_cause = "+recv+".with(|r| r."+name(s.cause.Name())+".clone()); "+
			"_g_cause.as_ref().expect(\"nil Go error interface\").text() }"
	case b.exitError,b.haltError:
		prefix:=s.prefix
		if fn==b.haltError {
			prefix=s.haltText+prefix
		}
		marshal:=e.object(b.marshal,b.marshal.Name())
		return "{ let _g_error_value = "+value+"; let _g_error_suffix = match _g_error_value { "+
			ordinaryAnyRustType+"::Str(s) => s, _g_error_raw => "+marshal+"(_g_error_raw) }; "+
			"crate::go_string::Str::new(&["+rustByteLiteral(prefix)+".as_slice(), _g_error_suffix.bytes()].concat()) }"
	}
	return ""
}

// Exact original D JSON marshal and E type-text bodies are part of
// this same emission path. The retained arity owner handles funcHalt's
// unused parameter; no generic anonymous-parameter permission.
func (q *nativeVMTryErrorEmission) ownsFunction(e Emitter,fn *types.Func,d *ast.FuncDecl) bool {
	if !q.active(e) || e.p!=q.source.p || fn==nil || d==nil || e.p.Info.Defs[d.Name]!=fn {
		return false
	}
	return q.ownsMethod(e,fn,d) ||
		fn==q.marshal.source.fn && d==q.marshal.source.decl ||
		fn==q.text.source.typeOf && d==q.text.source.typeDecl ||
		fn==q.text.source.domain.typePreview && d==q.text.source.previewDecl
}

func (q *nativeVMTryErrorEmission) functionBody(e Emitter,fn *types.Func,d *ast.FuncDecl) string {
	if !q.ownsFunction(e,fn,d) {
		return ""
	}
	switch fn {
	case q.marshal.source.fn:
		return q.marshal.renderBody(e,d)
	case q.text.source.typeOf:
		return q.text.typeBody(e,d,q.typePanic)
	case q.text.source.domain.typePreview:
		return q.text.previewBody(e,d)
	default:
		return q.methodBody(e,fn,d)
	}
}

func (q *nativeVMTryErrorEmission) expr(e Emitter,x ast.Expr,want types.Type) string {
	if !q.active(e) || x==nil {
		return ""
	}
	s:=q.source
	at:=ast.Unparen(x)
	if e.p==s.p {
		for _,birth:=range s.births {
			if birth.address!=at || !e.ordinaryAnyType(want) {
				continue
			}
			constructor:="new_vm_value_exit"
			if birth.nominal==s.b.halt {
				constructor="new_vm_halt"
			}
			payload:=e.eval(birth.payload,types.Universe.Lookup("any").Type())
			code:=e.eval(birth.code,types.Typ[types.Int])
			q.mark(e)
			return "{ let _g_halt_value = "+payload+"; let _g_halt_code = "+code+"; "+
				ordinaryAnyRustType+"::Error(crate::go_error::"+constructor+"(_g_halt_value, _g_halt_code)) }"
		}
		if s.wrapAt==at && goError(want) {
			lit,_:=ast.Unparen(s.wrapAt.X).(*ast.CompositeLit)
			if lit==nil || len(lit.Elts)!=1 {
				return ""
			}
			q.mark(e)
			return "crate::go_error::new_vm_try_end("+e.eval(lit.Elts[0],types.Universe.Lookup("error").Type())+")"
		}
		return ""
	}
	// Actual positive CLI pointer assertion preserves the same Ptr,
	// including typed nil membership. No separate Option/Rc ABI.
	if at==s.cliAssert {
		q.mark(e)
		return "crate::go_error::vm_as_halt(&("+e.eval(s.cliAssert.X,types.Universe.Lookup("error").Type())+"))"
	}
	if at==s.cliValueCall {
		sel,_:=ast.Unparen(s.cliValueCall.Fun).(*ast.SelectorExpr)
		if sel==nil {
			return ""
		}
		return "crate::go_error::vm_halt_payload("+e.eval(sel.X,s.cliBind.Type())+")"
	}
	if s.cliRebox!=nil && ast.Unparen(s.cliRebox.Rhs[0])==at && goError(want) {
		return "crate::go_error::vm_halt_as_error("+e.eval(x,s.cliBind.Type())+")"
	}
	return ""
}

// Complete actual try switch, never a partial arm pattern. Capture the
// raw interface's exact membership in original order. The two
// discarded stack pops operate on Cells (no Data assertion); only
// after the pop does the original Value or Error observer run.
func (q *nativeVMTryErrorEmission) stmt(e Emitter,site ast.Stmt,ret types.Type) string {
	if !q.active(e) || e.p!=q.source.p || site!=q.source.switchAt {
		return ""
	}
	s:=q.source
	storage:=q.cells.stack.forks.values.storage
	env,err:=storage.wire.env,s.breakRole.err
	if env==nil || err==nil || e.slots[env] || e.slots[err] || e.ptrElem(env.Type())==nil {
		return ""
	}
	q.mark(e)
	receiver,errorSlot:=e.object(env,env.Name()),e.object(err,err.Name())
	discard:="{ let _g_stack = "+receiver+".with(|e| e."+name(storage.stackField.Name())+
		".clone()); let _ = _g_stack.with_mut(|s| s.pop()); }\n"
	endBreak:=e.stmt(s.tryEndArm.Body[1],ret)
	escapeBreak:=e.stmt(s.mixedArm.Body[0],ret)
	if endBreak=="" || escapeBreak=="" {
		return ""
	}
	value:=nativeVMEmitDataPushValue(e,storage,"crate::go_error::vm_error_value(&"+errorSlot+").expect(\"checked ValueError membership\")")
	message:=nativeVMEmitDataPushValue(e,storage,ordinaryAnyRustType+"::Str("+errorSlot+
		".as_ref().expect(\"nil Go error interface\").text())")
	if value=="" || message=="" {
		return ""
	}
	return "{ if let Some(_g_try_cause) = crate::go_error::vm_try_end_cause(&"+errorSlot+") {\n"+
		errorSlot+" = _g_try_cause;\n"+endBreak+
		"} else if crate::go_error::vm_try_should_escape(&"+errorSlot+") {\n"+escapeBreak+
		"} else if crate::go_error::vm_has_error_value(&"+errorSlot+") {\n"+discard+value+
		"} else {\n"+discard+message+"}\n}\n"
}

func (q *nativeVMTryErrorEmission) runtimeText(c *Compiler,base string) (string,bool) {
	if q==nil || q.c!=c || c==nil || !q.active(Emitter{c:c,p:q.source.p}) ||
		!strings.Contains(base,"VMBreak(Rc<VMNamedBreak>),") {
		return "",false
	}
	return q.source.runtimeText(c,base,q.cells.br)
}
