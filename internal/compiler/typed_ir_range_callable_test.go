package compiler

import (
	"go/ast"
	"go/types"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

func TestTypedIRRangeFunctionCallbackOwnsActualLexicalSlots(t *testing.T) {
	p:=typedIRInstanceTestPackageVersion(t,`package main
func seq(yield func(int)bool){for i:=0;i<3;i++{if !yield(i){return}}}
func main(){
 var fs []func()int
 n:=0
 for x:=range seq{
  y:=x+1
  fs=append(fs,func()int{return x+y+n})
  n++
  if x==1 {break}
 }
 println(fs[0](),n)
}
`,"go1.23")
	main:=typedIRNamedFunction(t,p,"main")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:main}})
	if err!=nil{t.Fatal(err)}
	inst:=typedIRInstanceByArgs(t,q,main)
	var loop *ast.RangeStmt
	for n:=range ast.Preorder(inst.Decl.Body){if r,ok:=n.(*ast.RangeStmt);ok{loop=r;break}}
	if loop==nil{t.Fatal("actual function range missing")}
	c:=q.RangeClosure(inst.ID,loop)
	if c==nil||c.Literal!=nil||c.Signature.Params().Len()!=1||
		!types.Identical(c.Signature.Params().At(0).Type(),types.Typ[types.Int])||
		c.Signature.Results().Len()!=1||!types.Identical(c.Signature.Results().At(0).Type(),types.Typ[types.Bool]){
		t.Fatal("synthetic callback does not match actual yield")
	}
	capNames:=map[string]bool{}
	for _,x:=range c.Captures {capNames[x.Var.Name()]=true}
	if len(capNames)!=2||!capNames["fs"]||!capNames["n"]{
		t.Fatalf("callback captured fresh body locals or omitted outer cell: %v",capNames)
	}
	fresh:=map[string]bool{}
	for _,nested:=range q.Closures(){
		if nested.Parent!=c.ID||nested.Literal==nil{continue}
		for _,v:=range nested.Captures{
			frame:=q.captureFrame(inst.ID,v)
			switch v.Var.Name(){
			case "x","y":
				if frame!=loop{t.Fatal("fresh range local owned by outer shared frame")}
				fresh[v.Var.Name()]=true
			case "n":
				if frame!=inst.Decl{t.Fatal("outer mutable cell rebound by range callback")}
				fresh["n"]=true
			}
		}
	}
	if len(fresh)!=3{t.Fatalf("transitive capture frame incomplete: %v",fresh)}
}

func TestTypedIRRangeReturnBindsActualLexicalOwnerCells(t *testing.T) {
    const source=`package main
func seq(yield func(int)bool){if !yield(5){return}}
func first()(int,int){
    for x:=range seq {
        for y:=range seq { return x,y }
    }
    return 0,0
}
func second()int{
    fn:=func()(r int){
        for z:=range seq { r=z;return }
        return
    }
    return fn()
}
func main(){a,b:=first();println(a,b,second())}
`
    root:=t.TempDir()
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,filepath.Join(root,"source.go"),source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
        Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
    conf:=types.Config{GoVersion:"go1.23",Sizes:types.SizesFor("gc","amd64")}
    checked,err:=conf.Check("unseen.test/range_return",fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    sourcePkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name(),Dir:root},
        Type:checked,Info:info,Files:[]*ast.File{file},State:2}
    compiler:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{checked.Path():sourcePkg}}
    p,err:=newTypedIRProgram(compiler,map[*ast.File][]byte{file:[]byte(source)})
    if err!=nil{t.Fatal(err)}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    // Two different original invocation domains. A nested synthetic
    // callback shares its outer lexical result slots; an original
    // literal owns its own result and flag instead.
    plans:=map[*typedIRRangeReturnPlan]int{}
    direct,propagate:=0,0
    for _,closure:=range b.Graph.Closures(){
        if closure.Range==nil{continue}
        plan:=b.RangeReturnClosure(closure.ID)
        if plan==nil||plan.Owner==nil||b.RangeReturnOwner(plan.Owner)!=plan {
            t.Fatal("missing exact original lexical return owner")
        }
        f:=p.Function(b.closures[closure.ID])
        if f==nil||f==plan.Owner||f.Closure!=closure.ID||len(f.Results)!=1||
            !typedIRRangeReturnIDsSame(plan.Results,plan.Owner.Results){
            t.Fatal("synthetic Bool result became enclosing function result storage")
        }
        captures,err:=b.ClosureCaptures(closure.ID)
        if err!=nil||!typedIRRangeReturnIDsSame(captures,f.Captures){t.Fatal("constructor/shell capture list differs",err)}
        for _,id:=range append([]IRSymbolID{plan.Flag},plan.Results...){
            count:=0
            for _,actual:=range f.Captures{if actual==id{count++}}
            if count!=1||!typedIRRangeReturnContains(plan.Owner.CapturedCells,id) {
                t.Fatal("missing or duplicate shared lexical-return capture")
            }
        }
        local,err:=typedIRRangeLocalPlan(b.Graph.Instance(closure.Instance),closure.Range)
        if err!=nil{t.Fatal(err)}
        if len(local.returns)==0 {propagate++}
        for _,ret:=range local.returns{
            if !b.RangeReturnStatement(closure.ID,ret){t.Fatal("actual return source not owned by its current callback")}
            direct++
        }
        plans[plan]++
    }
    if len(plans)!=2||direct!=2||propagate!=1{t.Fatalf("wrong actual return domains %d/%d/%d",len(plans),direct,propagate)}
    flags:=map[IRSymbolID]bool{}
    for plan,count:=range plans{
        if flags[plan.Flag]||!typedIRRangeReturnContains(plan.Owner.Locals,plan.Flag){t.Fatal("flag not unique to actual source invocation")}
        flags[plan.Flag]=true
        if plan.Owner.Closure==0 {
            if count!=2||len(plan.Results)!=2{t.Fatal("nested return lost source tuple or propagation")}
        }else if count!=1||len(plan.Results)!=1||plan.Signature.Results().At(0).Name()!="r" {
            t.Fatal("original literal lost independent named result owner")
        }
    }
    before:=len(p.Symbols)
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
    if len(p.Symbols)!=before{t.Fatal("repeat binding duplicated actual private return storage")}
    for plan:=range plans{if b.RangeReturnOwner(plan.Owner)!=plan{t.Fatal("repeat binding replaced exact return owner")}}
}

func TestTypedIRRangeDeferBindsActualLexicalScope(t *testing.T) {
    const source=`package main
func seq(yield func(int)bool){yield(5)}
func outer(){
    for x:=range seq {
        for y:=range seq { defer println(x,y) }
        local:=func(){ for z:=range seq { defer println(z) } }
        local()
        plain:=func(){ defer println(x) }
        plain()
    }
}
func main(){outer()}
`
    root:=t.TempDir()
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,filepath.Join(root,"source.go"),source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
        Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
    conf:=types.Config{GoVersion:"go1.23",Sizes:types.SizesFor("gc","amd64")}
    checked,err:=conf.Check("unseen.test/range_defer",fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    sourcePkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name(),Dir:root},
        Type:checked,Info:info,Files:[]*ast.File{file},State:2}
    compiler:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{checked.Path():sourcePkg}}
    p,err:=newTypedIRProgram(compiler,map[*ast.File][]byte{file:[]byte(source)})
    if err!=nil{t.Fatal(err)}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    owners:=map[*IRFunction]int{}
    statements:=map[*ast.DeferStmt]IRClosureID{}
    frames:=map[IRClosureID]*IRFunction{}
    direct,relay,ordinary:=0,0,0
    for _,closure:=range b.Graph.Closures(){
        f:=p.Function(b.closures[closure.ID])
        if f==nil{t.Fatal("missing actual closure shell")}
        owner:=b.RangeDeferOwner(f)
        if closure.Range==nil {
            if owner!=nil&&owner!=f{t.Fatal("original literal borrowed outer range defer scope")}
            if owner==nil {
                if f.RangeDeferOwner!=0{t.Fatal("ordinary literal has a private range defer marker")}
                ordinary++
            }
            continue
        }
        if owner==nil||owner==f||b.RangeDeferOwner(owner)!=owner||f.RangeDeferOwner!=owner.Symbol {
            t.Fatal("synthetic callback lost exact original lexical defer owner")
        }
        // A private control handle must not be represented by a fake
        // Go capture slot; all original captured cells remain exact.
        captures,err:=b.ClosureCaptures(closure.ID)
        if err!=nil||len(captures)!=len(closure.Captures)||!typedIRRangeReturnIDsSame(captures,f.Captures){
            t.Fatal("range defer scope altered real Go captures",err)
        }
        frames[closure.ID]=f
        owners[owner]++
        local,err:=typedIRRangeLocalPlan(b.Graph.Instance(closure.Instance),closure.Range)
        if err!=nil{t.Fatal(err)}
        if len(local.defers)==0{relay++}
        for _,stmt:=range local.defers{
            if !b.RangeDeferStatement(closure.ID,stmt)||statements[stmt]!=0 {
                t.Fatal("different exact range defer statement ownership")
            }
            statements[stmt]=closure.ID
            direct++
        }
    }
    if len(owners)!=2||len(frames)!=3||direct!=2||relay!=1||ordinary!=1{
        t.Fatalf("wrong actual defer domains %d/%d/%d/%d/%d",len(owners),len(frames),direct,relay,ordinary)
    }
    for owner,count:=range owners{
        if owner.Closure==0&&count!=2||owner.Closure!=0&&count!=1{
            t.Fatal("nested synthetic relay or independent literal defer owner differs")
        }
    }
    for stmt,id:=range statements{
        for other:=range frames{
            if b.RangeDeferStatement(other,stmt)!=(other==id){t.Fatal("defer source leaked to another callback")}
        }
    }
    before:=len(p.Symbols)
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
    if len(p.Symbols)!=before{t.Fatal("repeat binding created fake Go defer scope storage")}
    for owner:=range owners{if b.RangeDeferOwner(owner)!=owner{t.Fatal("repeat binding replaced lexical defer owner")}}
    for id,f:=range frames{
        if b.RangeDeferOwner(f)==nil{t.Fatal("repeat binding lost synthetic defer scope")}
        for stmt,owner:=range statements{
            if b.RangeDeferStatement(id,stmt)!=(id==owner){t.Fatal("repeat binding changed exact defer source")}
        }
    }
}
