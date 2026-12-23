package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

// Word/payload records contain control words, callback packets and ordinary
// Data in the SAME field. This exact original-source projection is needed
// before that field can participate in the recursive Data equations. It does
// not retype the field, or grant any of its other observations.
type nativeVMCodeDataOrigins struct {
	data *nativeDataResultGraph
	words *ordinaryWordRecordPlan
	next,push *types.Func
	seed []nativeDataTerm
	project map[*ast.SelectorExpr]ast.Node
	index *nativeVMIndexResult
	indexSeeds []nativeDataTerm
	tagWrites,payloadWrites []*ast.AssignStmt
}

func nativeVMCodeFiles(c *Compiler,p *Package) (map[string]*ast.File,bool) {
	want:=map[string]string{
		"code.go":"634e80c09e1c8fde5adc8b61ab91be23a9fecd3aaa7065f81b3b2203e86cb1c6",
		"compiler.go":"ab086d111d316af2cf3594cd74babb1e90c4c076995336b59bffc16291dca203",
		"execute.go":"902ec8b009f5a8dfdd01b6c058898b25e69f4bebe27c050d74149c03f2c6ed31",
	}
	found:=map[string]*ast.File{}
	for _,f:=range p.Files {
		tf:=c.fs.File(f.Pos())
		if tf==nil {return nil,false}
		name:=filepath.Base(tf.Name())
		digest,yes:=want[name]
		if !yes {continue}
		if found[name]!=nil || !filepath.IsAbs(tf.Name()) {return nil,false}
		b,err:=os.ReadFile(tf.Name())
		if err!=nil || fmt.Sprintf("%x",sha256.Sum256(b))!=digest || len(b)!=tf.Size() {return nil,false}
		found[name]=f
	}
	return found,len(found)==len(want)
}

func prepareNativeVMCodeDataOrigins(data *nativeDataResultGraph,words *ordinaryWordRecordPlan,next,push *types.Func,indexes ...*nativeVMIndexResult)*nativeVMCodeDataOrigins {
	if data==nil || data.collections==nil || words==nil || words.pkg==nil || words.owner==nil || next==nil || push==nil ||
		words.payload==nil || words.discriminant==nil || next.Pkg()!=words.pkg.Type || push.Pkg()!=words.pkg.Type || len(indexes)>1 {return nil}
	p:=words.pkg
	c:=data.collections.c
	if c==nil || c.pkgs[p.ImportPath]!=p || data.fn[next]==nil || data.fn[push]==nil {return nil}
	files,ok:=nativeVMCodeFiles(c,p)
	if !ok {return nil}
	// Authenticated constants, not text comparisons at use sites.
	stock:=func(name string)*types.Const{
		x,_:=p.Type.Scope().Lookup(name).(*types.Const)
		if x==nil || !types.Identical(x.Type(),words.discriminant.Type()) {return nil}
		return x
	}
	pushTag,constTag,nopTag,jumpTag,recTag:=stock("oppush"),stock("opconst"),stock("opnop"),stock("opjump"),stock("opcallrec")
	if pushTag==nil || constTag==nil || nopTag==nil || jumpTag==nil || recTag==nil {return nil}
	iConst,yes:=constant.Int64Val(constTag.Val())
	if !yes {return nil}
	iPush,yes:=constant.Int64Val(pushTag.Val())
	if !yes || iPush==iConst {return nil}
	q:=&nativeVMCodeDataOrigins{data:data,words:words,next:next,push:push,project:map[*ast.SelectorExpr]ast.Node{}}
	indexTag,arrayIndexTag:=stock("opindex"),stock("opindexarray")
	if indexTag==nil || arrayIndexTag==nil {return nil}
	if len(indexes)==1 {
		index:=indexes[0]
		if index==nil || index.words!=words || index.calls==nil || index.calls.stack==nil ||
			index.calls.stack.forks==nil || index.calls.stack.forks.values==nil ||
			index.calls.stack.forks.values.storage==nil || index.calls.stack.forks.values.storage.wire==nil ||
			index.calls.stack.forks.values.storage.wire.push!=push ||
			index.arm==nil || index.payload==nil || index.index==nil || index.pop==nil {
			return nil
		}
		parent:=parentNodes(files["execute.go"])
		if !nativeCodeFunctionAt(p,parent,index.payload,next) {return nil}
		q.index=index
	}
	// The existing private word plan proves exact typed field ownership,
	// absence of address escapes/observable whole-record comparisons, and
	// the untouched protected tag/word operations.
	scan:=&ordinaryWordRecordScan{info:p.Info,record:words.owner,tag:words.discriminant,value:words.payload}
	tags:=map[*types.Const]int{}
	var forward int
	var children int
	var pushes int
	var ordinaryIndex,arrayIndex int
	for _,file:=range p.Files {
		parents:=parentNodes(file)
		scan.parents=parents
		for node:=range ast.Preorder(file) {
			switch n:=node.(type) {
			case *ast.CompositeLit:
				if !types.Identical(p.Info.TypeOf(n),words.owner) {continue}
				if file!=files["compiler.go"] {return nil}
				var op ast.Expr
				var payload ast.Expr
				for _,element:=range n.Elts {
					pair,ok:=element.(*ast.KeyValueExpr)
					if !ok {return nil}
					id,ok:=pair.Key.(*ast.Ident)
					if !ok {return nil}
					switch p.Info.ObjectOf(id) {
					case words.discriminant:
						if op!=nil {return nil};op=pair.Value
					case words.payload:
						if payload!=nil {return nil};payload=pair.Value
					default:return nil
					}
				}
				if op==nil {return nil}
				id,ok:=ast.Unparen(op).(*ast.Ident)
				if !ok {return nil}
				tag,_:=p.Info.Uses[id].(*types.Const)
				if tag==nil || !types.Identical(tag.Type(),words.discriminant.Type()) {return nil}
				if tag==indexTag || tag==arrayIndexTag {
					if payload==nil {return nil}
					if tag==indexTag {ordinaryIndex++} else {arrayIndex++}
					term:=data.term(p,n,payload,p.Info.TypeOf(payload),-1)
					// Real compileIndex nonnil guard: toIndexKey may return
					// nil without constructing an index instruction.
					if nativeDataInterface(p.Info.TypeOf(payload)) {
						id,_:=ast.Unparen(payload).(*ast.Ident)
						if tag!=indexTag || id==nil || !nativeCodeGuardNonNil(p,parents,n,id) {return nil}
						term=nativeDataTerm{p:p,at:n,expr:payload,component:-1,kind:nativeDataNarrow,narrowAll:true}
					}
					q.indexSeeds=append(q.indexSeeds,term)
					continue
				}
				if tag!=pushTag && tag!=constTag {continue}
				if payload==nil {return nil}
				if s:=scan.field(payload,words.payload);s!=nil {
					// The one real forwarding literal is inside the authenticated
					// compileCallInternal branch testing that same record's opconst.
					if tag!=pushTag || !nativeCodeForwardedConstant(p,parents,scan,s,constTag,n) {return nil}
					q.project[s]=n
					forward++
				} else {
					q.seed=append(q.seed,data.term(p,n,payload,p.Info.TypeOf(payload),-1))
				}
			case *ast.AssignStmt:
				for _,lhs:=range n.Lhs {
					if types.Identical(p.Info.TypeOf(lhs),words.owner) { return nil } // no whole-record overwrite
					if scan.field(lhs,words.discriminant)!=nil {
						if file!=files["compiler.go"] || n.Tok!=token.ASSIGN || len(n.Lhs)!=1 || len(n.Rhs)!=1 {return nil}
						id,ok:=ast.Unparen(n.Rhs[0]).(*ast.Ident)
						if !ok {return nil}
						tag,_:=p.Info.Uses[id].(*types.Const)
						if tag!=nopTag && tag!=pushTag && tag!=jumpTag && tag!=recTag {return nil}
						tags[tag]++
						q.tagWrites=append(q.tagWrites,n)
					}
					if scan.field(lhs,words.payload)!=nil {
						if file!=files["compiler.go"] || n.Tok!=token.ASSIGN || len(n.Lhs)!=1 || len(n.Rhs)!=1 {return nil}
						q.payloadWrites=append(q.payloadWrites,n)
					}
				}
				// Original compileObject and compileArray perform a complete
				// prior scan of their exact opconst positions, then copy
				// the same original payloads into fresh recursive collections.
				// This is the sole pair of guarded compiler child projections;
				// the pinned compiler contains both preceding guard loops.
				if file==files["compiler.go"] && n.Tok==token.ASSIGN && len(n.Lhs)==1 && len(n.Rhs)==1 {
					if s:=scan.field(n.Rhs[0],words.payload);s!=nil {
						dst,_:=ast.Unparen(n.Lhs[0]).(*ast.IndexExpr)
						if dst!=nil && exactRecursiveEmptyInterface(p.Info.TypeOf(dst)) {
							t:=types.Unalias(p.Info.TypeOf(dst.X))
							switch a:=t.(type) {
							case *types.Map:
								if exactRecursiveEmptyInterface(a.Elem()) && types.Identical(a.Key(),types.Typ[types.String]) {
									if !nativeCodeMethodAt(p,parents,n,"compileObject") {return nil}
									q.project[s]=n;children++
								}
							case *types.Slice:
								if exactRecursiveEmptyInterface(a.Elem()) {
									if !nativeCodeMethodAt(p,parents,n,"compileArray") {return nil}
									q.project[s]=n;children++
								}
							}
						}
					}
				}
			case *ast.CallExpr:
				if file!=files["execute.go"] || len(n.Args)!=1 || n.Ellipsis.IsValid() {continue}
				sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
				if sel==nil {continue}
				method:=p.Info.Selections[sel]
				if method==nil || method.Kind()!=types.MethodVal || method.Obj()!=push {continue}
				s:=scan.field(n.Args[0],words.payload)
				if s==nil {continue}
				if !nativeCodeFunctionAt(p,parents,n,next) {return nil}
				guard:=scan.guardedCase(n,s.X)
				if guard==nil || len(guard.tags)!=1 || guard.tags[0]!=iConst && guard.tags[0]!=iPush {return nil}
				q.project[s]=n
				pushes++
			}
		}
	}
	// Complete reviewed original census. Retags to push are only the three
	// opconst -> oppush copies in the two exact optimizer bodies; all other
	// tag changes remove Data eligibility. The two v writes target control
	// jump records only. The one literal forwarding opconst preserves v.
	// Checking the pinned complete compiler body is intentional: the two
	// collection guards occur in earlier sibling loops, not a simple
	// same-statement switch.
	if len(q.seed)!=29 || forward!=1 || children!=2 || pushes!=2 || len(q.project)!=5 ||
		len(q.tagWrites)!=11 || len(q.payloadWrites)!=2 || tags[pushTag]!=3 ||
		tags[nopTag]!=6 || tags[jumpTag]!=1 || tags[recTag]!=1 || ordinaryIndex!=4 || arrayIndex!=1 || len(q.indexSeeds)!=5 {return nil}
	return q
}

func nativeCodeFunctionAt(p *Package,parents map[ast.Node]ast.Node,n ast.Node,owner *types.Func)bool {
	for x:=parents[n];x!=nil;x=parents[x] {
		if _,ok:=x.(*ast.FuncLit);ok {return false}
		if d,ok:=x.(*ast.FuncDecl);ok {return p.Info.Defs[d.Name]==owner}
	}
	return false
}

func nativeCodeMethodAt(p *Package,parents map[ast.Node]ast.Node,n ast.Node,name string)bool {
	for x:=parents[n];x!=nil;x=parents[x] {
		if _,ok:=x.(*ast.FuncLit);ok {return false}
		if d,ok:=x.(*ast.FuncDecl);ok {
			f,_:=p.Info.Defs[d.Name].(*types.Func)
			if f==nil || f.Pkg()!=p.Type || f.Name()!=name {return false}
			sig,_:=f.Type().(*types.Signature)
			return sig!=nil && sig.Recv()!=nil
		}
	}
	return false
}

// Compare the typed place, including the actual stable integer index
// expression in the pinned forwarding branch. No spelling-based match.
func nativeCodeSameIndexPlace(p *Package,a,b ast.Expr)bool {
	switch x:=ast.Unparen(a).(type) {
	case *ast.Ident:
		y,_:=ast.Unparen(b).(*ast.Ident)
		return y!=nil && p.Info.ObjectOf(x)!=nil && p.Info.ObjectOf(x)==p.Info.ObjectOf(y)
	case *ast.SelectorExpr:
		y,_:=ast.Unparen(b).(*ast.SelectorExpr)
		if y==nil {return false}
		l,r:=p.Info.Selections[x],p.Info.Selections[y]
		return l!=nil && r!=nil && l.Kind()==types.FieldVal && r.Kind()==types.FieldVal &&
			l.Obj()==r.Obj() && nativeCodeSameIndexPlace(p,x.X,y.X)
	case *ast.IndexExpr:
		y,_:=ast.Unparen(b).(*ast.IndexExpr)
		return y!=nil && nativeCodeSameIndexPlace(p,x.X,y.X) && nativeCodeSameIndexPlace(p,x.Index,y.Index)
	case *ast.BinaryExpr:
		y,_:=ast.Unparen(b).(*ast.BinaryExpr)
		return y!=nil && x.Op==token.ADD && x.Op==y.Op && nativeCodeSameIndexPlace(p,x.X,y.X) && nativeCodeSameIndexPlace(p,x.Y,y.Y)
	case *ast.BasicLit:
		l,r:=p.Info.Types[a].Value,p.Info.Types[b].Value
		return l!=nil && r!=nil && l.Kind()==constant.Int && r.Kind()==constant.Int && constant.Compare(l,token.EQL,r)
	}
	return false
}

func nativeCodeForwardedConstant(p *Package,parents map[ast.Node]ast.Node,scan *ordinaryWordRecordScan,s *ast.SelectorExpr,tag *types.Const,n *ast.CompositeLit)bool {
	if !nativeCodeMethodAt(p,parents,n,"compileCallInternal") {return false}
	for x:=parents[n];x!=nil;x=parents[x] {
		if i,ok:=x.(*ast.IfStmt);ok {
			b,ok:=ast.Unparen(i.Cond).(*ast.BinaryExpr)
			if !ok || b.Op!=token.EQL || !(i.Body.Pos()<n.Pos() && n.End()<i.Body.End()) {continue}
			t:=scan.field(b.X,scan.tag)
			id,_:=ast.Unparen(b.Y).(*ast.Ident)
			if t!=nil && id!=nil && p.Info.Uses[id]==tag && nativeCodeSameIndexPlace(p,t.X,s.X) {return true}
		}
	}
	return false
}

// A dynamic key is boxed by the original compileIndex only inside its
// actual nonnil conditional. The typed selector/record owner is already
// fixed by the containing original compiler body proof.
func nativeCodeGuardNonNil(p *Package,parents map[ast.Node]ast.Node,at ast.Node,id *ast.Ident)bool {
	v,_:=p.Info.ObjectOf(id).(*types.Var)
	if v==nil {return false}
	for x:=parents[at];x!=nil;x=parents[x] {
		i,_:=x.(*ast.IfStmt)
		if i==nil || !(i.Body.Pos()<at.Pos() && at.End()<i.Body.End()) {continue}
		a,_:=i.Init.(*ast.AssignStmt)
		b,_:=ast.Unparen(i.Cond).(*ast.BinaryExpr)
		if a==nil || a.Tok!=token.DEFINE || len(a.Lhs)!=1 || len(a.Rhs)!=1 || b==nil || b.Op!=token.NEQ {continue}
		l,_:=ast.Unparen(a.Lhs[0]).(*ast.Ident)
		guard,_:=ast.Unparen(b.X).(*ast.Ident)
		nilID,_:=ast.Unparen(b.Y).(*ast.Ident)
		if l!=nil && guard!=nil && nilID!=nil && p.Info.Defs[l]==v && p.Info.Uses[guard]==v &&
			p.Info.Uses[nilID]==types.Universe.Lookup("nil") {return true}
	}
	return false
}

// The future least-family solver may substitute these terms only for one
// of the physically certified field reads. Other code.v reads remain
// Word/Packet/control or explicitly unresolved, never ordinary Data.
// This evidence owns only the real code index key payload, not the
// paired user stack pop. The same actual index result renderer must
// still prove the pop lineage and path/error continuation.
func (q *nativeVMCodeDataOrigins) ownsIndexPayload(p *Package,arm *ast.CaseClause,
	payload *ast.SelectorExpr,pop *ast.CallExpr)bool {
	return q!=nil && q.words!=nil && q.index!=nil && q.words.pkg==p && q.index.words==q.words &&
		q.index.arm==arm && q.index.payload==payload && q.index.pop==pop && len(q.indexSeeds)==5
}

func(q *nativeVMCodeDataOrigins) projectTerm(t nativeDataTerm)([]nativeDataTerm,bool) {
	if q==nil || t.p!=q.words.pkg || t.kind!=nativeDataSlot || t.slot!=q.words.payload || t.expr==nil {return nil,false}
	s,_:=ast.Unparen(t.expr).(*ast.SelectorExpr)
	if s==nil {return nil,false}
	if q.index!=nil && s==q.index.payload {
		return append([]nativeDataTerm(nil),q.indexSeeds...),true
	}
	if q.project[s]==nil {return nil,false}
	return append([]nativeDataTerm(nil),q.seed...),true
}
