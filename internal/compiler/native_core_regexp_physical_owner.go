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
    "strings"
)

// Physical actual GoJQ regexp call/receiver and paired Errorf owner. This
// is a pure source offer, not authority to complete command startup.
// A real pinned offline engine, exact Go SimpleFold/byte semantics,
// actual error/render ownership and final command transaction still
// have to bind this same immutable source object.
type preparedNativeCoreRegexpSource struct {
    compiler *Compiler
    pkg *Package
    file *ast.File
    importSpec *ast.ImportSpec
    binding *types.PkgName
    stock *types.Package
    regexp *types.Named
    fmt *nativeCoreRegexpFmtProspect
    compileFunc *types.Func
    compileDecl *ast.FuncDecl
    compileCall *ast.CallExpr
    calls map[*ast.CallExpr]string
    receiver map[*types.Var]*ast.CallExpr
    errorPair *startupQuotedErrorPair
    plainFormat *ast.CallExpr
}

func(c *Compiler) prepareNativeCoreRegexpSource(p *Package,fmtPlan *nativeCoreRegexpFmtProspect)*preparedNativeCoreRegexpSource{
    if c==nil||p==nil||p.Info==nil||p.Type==nil||fmtPlan==nil||fmtPlan.compiler!=c||fmtPlan.plan==nil||
        fmtPlan.plan.pkg!=p||len(fmtPlan.plan.pairs)!=1||c.pkgs["regexp"]!=nil||c.closedPackageInit!=nil||
        !pinnedNativeCoreRegexpSource(c.heapGoRoot){
        return nil
    }
    file:=fmtPlan.plan.file
    if file==nil{return nil}
    selected:=false
    for i,f:=range p.Files{if f==file{selected=c.explicitInitSelectedFile(p,i,f)}}
    path:=c.fs.PositionFor(file.Pos(),false).Filename
    st,err:=os.Lstat(path)
    if !selected||err!=nil||!st.Mode().IsRegular()||st.Size()!=44509{return nil}
    real,err:=filepath.EvalSymlinks(path)
    if err!=nil||real!=path||filepath.Base(path)!="func.go"{return nil}
    raw,err:=os.ReadFile(path)
    if err!=nil||len(raw)!=44509||fmt.Sprintf("%x",sha256.Sum256(raw))!="1f0f1c8470c7550636322cca3bdc3694c9e04156c7abfde4d95aae3f00a1fcee"{return nil}
    q:=&preparedNativeCoreRegexpSource{compiler:c,pkg:p,file:file,fmt:fmtPlan,
        calls:make(map[*ast.CallExpr]string),receiver:make(map[*types.Var]*ast.CallExpr)}
    for _,im:=range file.Imports{
        b:=checkedInitImport(p,im)
        if b==nil||b.Imported()==nil||b.Imported().Path()!="regexp"{continue}
        if q.binding!=nil||b.Pkg()!=p.Type||b.Name()=="."||b.Name()=="_"{return nil}
        q.binding,q.stock,q.importSpec=b,b.Imported(),im
    }
    if q.binding==nil||q.stock==nil{return nil}
    named,_:=q.stock.Scope().Lookup("Regexp").(*types.TypeName)
    if named==nil||named.IsAlias(){return nil}
    q.regexp,_=types.Unalias(named.Type()).(*types.Named)
    if q.regexp==nil||q.regexp.Obj()!=named{return nil}
    ptr:=types.NewPointer(q.regexp)
    str,integer:=types.Typ[types.String],types.Typ[types.Int]
    errorType:=types.Universe.Lookup("error").Type()
    id:=func(x ast.Expr)*ast.Ident{if x==nil{return nil};i,_:=ast.Unparen(x).(*ast.Ident);return i}
    obj:=func(x ast.Expr)types.Object{return p.Info.ObjectOf(id(x))}
    variable:=func(x ast.Expr)*types.Var{v,_:=obj(x).(*types.Var);return v}
    nilExpr:=func(x ast.Expr)bool{return id(x)!=nil&&obj(x)==types.Universe.Lookup("nil")}
    call:=func(x ast.Expr)*ast.CallExpr{if x==nil{return nil};n,_:=ast.Unparen(x).(*ast.CallExpr);return n}
    minusOne:=func(x ast.Expr)bool{a:=p.Info.Types[ast.Unparen(x)].Value;if a==nil||a.Kind()!=constant.Int{return false};n,ok:=constant.Int64Val(a);return ok&&n==-1}
    parents:=parentNodes(file)
    frame:=func(n ast.Node)*ast.FuncDecl{
        for u:=n;u!=nil;u=parents[u]{if f,ok:=u.(*ast.FuncDecl);ok{return f}}
        return nil
    }
    for _,pair:=range fmtPlan.plan.pairs{q.errorPair=pair}
    q.compileCall=q.errorPair.producer
    if q.errorPair.pkg!=p||q.compileCall==nil||!c.checkedRegexpCompileProducer(p,q.compileCall){return nil}
    compileStock:=c.standardImportedFunc(p,q.compileCall)
    if compileStock==nil||compileStock.Pkg()!=q.stock||compileStock.Origin()!=compileStock{return nil}
    q.compileDecl=frame(q.compileCall)
    if q.compileDecl==nil||q.compileDecl.Body==nil||frame(q.errorPair.format)!=q.compileDecl{return nil}
    q.compileFunc,_=p.Info.Defs[q.compileDecl.Name].(*types.Func)
    if q.compileFunc==nil||q.compileFunc.Pkg()!=p.Type||q.compileFunc.Parent()!=p.Type.Scope()||q.compileFunc.Exported(){return nil}
    sig,_:=q.compileFunc.Type().(*types.Signature)
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||!exactCallSignatureTypes(sig,[]types.Type{str,str},[]types.Type{ptr,errorType}){return nil}
    assign,_:=parents[fixtureOuter(q.compileCall,parents)].(*ast.AssignStmt)
    if assign==nil||assign.Tok!=token.DEFINE||len(assign.Lhs)!=2||len(assign.Rhs)!=1{return nil}
    recv,compileErr:=variable(assign.Lhs[0]),variable(assign.Lhs[1])
    if recv==nil||compileErr==nil||!types.Identical(recv.Type(),ptr)||compileErr!=q.errorPair.value{return nil}
    list:=q.compileDecl.Body.List
    if len(list)<3||list[len(list)-3]!=assign{return nil}
    guard,_:=list[len(list)-2].(*ast.IfStmt)
    end,_:=list[len(list)-1].(*ast.ReturnStmt)
    if guard==nil||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1||
        end==nil||len(end.Results)!=2||variable(end.Results[0])!=recv||!nilExpr(end.Results[1]){return nil}
    bad,_:=guard.Body.List[0].(*ast.ReturnStmt)
    if bad==nil||len(bad.Results)!=2||!nilExpr(bad.Results[0])||call(bad.Results[1])!=q.errorPair.format{return nil}
    recvRefs:=map[*ast.Ident]bool{id(end.Results[0]):true}
    for use,bound:=range p.Info.Uses{if bound==recv&&!recvRefs[use]{return nil}}
    // The same physical fmt binding has exactly one plain quoted flag
    // error and this proved paired Compile error. No general fmt grant.
    if !fmtPlan.owns(c,p,file,fmtPlan.plan.spec){return nil}
    for _,d:=range q.compileDecl.Body.List{
        ast.Inspect(d,func(n ast.Node)bool{
            x,ok:=n.(*ast.CallExpr)
            if ok&&directStartupErrorfFunction(c,p,x,fmtPlan.plan.binding.Imported())&&x!=q.errorPair.format&&
                c.startupErrorfStringVerb(p,x,fmtPlan.plan.binding.Imported())=='q'{
                if q.plainFormat!=nil{q.plainFormat=nil;return false}
                q.plainFormat=x
            }
            return true
        })
    }
    if q.plainFormat==nil{return nil}
    // Complete physical qualifier census: exactly the selected Compile
    // expression and the canonical named Regexp result type.
    stockUses:=0
    for use,bound:=range p.Info.Uses{
        if bound!=q.binding{continue}
        sel,_:=parents[fixtureOuter(use,parents)].(*ast.SelectorExpr)
        if sel==nil||ast.Unparen(sel.X)!=use||p.Info.Selections[sel]!=nil{return nil}
        member:=p.Info.Uses[sel.Sel]
        switch member{
        case compileStock:
            n,_:=parents[fixtureOuter(sel,parents)].(*ast.CallExpr)
            if n!=q.compileCall||ast.Unparen(n.Fun)!=sel{return nil}
        case named:
            star,_:=parents[fixtureOuter(sel,parents)].(*ast.StarExpr)
            if star==nil||star.X!=sel||frame(star)!=q.compileDecl{return nil}
        default:return nil
        }
        stockUses++
    }
    if stockUses!=2{return nil}
    // Every typed use of the returned pointer function is a direct
    // call with a local receiver/error pair, adjacent checked error exit.
    // No arbitrary regexp value, method value, nil pointer observation,
    // retained receiver, or foreign call is admitted.
    receiverFrames:=map[*types.Var]*ast.FuncDecl{}
    for use,bound:=range p.Info.Uses{
        if bound!=q.compileFunc{continue}
        n,_:=parents[fixtureOuter(use,parents)].(*ast.CallExpr)
        if n==nil||ast.Unparen(n.Fun)!=use||len(n.Args)!=2||n.Ellipsis.IsValid(){return nil}
        owner:=frame(n)
        if owner==nil||owner==q.compileDecl{return nil}
        a,_:=parents[fixtureOuter(n,parents)].(*ast.AssignStmt)
        if a==nil||a.Tok!=token.DEFINE||len(a.Lhs)!=2||len(a.Rhs)!=1{return nil}
        r,e:=variable(a.Lhs[0]),variable(a.Lhs[1])
        if r==nil||e==nil||q.receiver[r]!=nil||!types.Identical(r.Type(),ptr)||!goError(e.Type()){return nil}
        block,_:=parents[a].(*ast.BlockStmt);if block==nil{return nil}
        var next *ast.IfStmt
        for i,st:=range block.List{if st==a&&i+1<len(block.List){next,_=block.List[i+1].(*ast.IfStmt)}}
        if next==nil||next.Init!=nil||next.Else!=nil||len(next.Body.List)!=1{return nil}
        cond,_:=ast.Unparen(next.Cond).(*ast.BinaryExpr)
        ret,_:=next.Body.List[0].(*ast.ReturnStmt)
        if cond==nil||cond.Op!=token.NEQ||ret==nil||len(ret.Results)!=1||variable(ret.Results[0])!=e{return nil}
        var check *ast.Ident
        if variable(cond.X)==e&&nilExpr(cond.Y){check=id(cond.X)}
        if nilExpr(cond.X)&&variable(cond.Y)==e{check=id(cond.Y)}
        if check==nil{return nil}
        for u,o:=range p.Info.Uses{if o==e&&u!=check&&u!=id(ret.Results[0]){return nil}}
        q.receiver[r],receiverFrames[r]=n,owner
    }
    if len(q.receiver)!=2{return nil}
    counts:=map[string]int{}
    for use,bound:=range p.Info.Uses{
        r,_:=bound.(*types.Var)
        if q.receiver[r]==nil{continue}
        sel,_:=parents[fixtureOuter(use,parents)].(*ast.SelectorExpr)
        if sel==nil||ast.Unparen(sel.X)!=use{return nil}
        choose:=p.Info.Selections[sel]
        if choose==nil||choose.Kind()!=types.MethodVal||len(choose.Index())!=1||!types.Identical(choose.Recv(),ptr){return nil}
        f,_:=choose.Obj().(*types.Func)
        n,_:=parents[fixtureOuter(sel,parents)].(*ast.CallExpr)
        if f==nil||f.Pkg()!=q.stock||f.Origin()!=f||n==nil||ast.Unparen(n.Fun)!=sel||n.Ellipsis.IsValid()||frame(n)!=receiverFrames[r]{return nil}
        canonical:=types.NewMethodSet(ptr).Lookup(q.stock,f.Name())
        s,_:=f.Type().(*types.Signature)
        if canonical==nil||canonical.Obj()!=f||s==nil||s.Recv()==nil||!types.Identical(s.Recv().Type(),ptr)||s.Variadic()||
            s.TypeParams().Len()!=0||len(n.Args)!=s.Params().Len(){return nil}
        op:=""
        ints:=types.NewSlice(integer)
        switch f.Name(){
        case "Split":
            if exactCallSignatureTypes(s,[]types.Type{str,integer},[]types.Type{types.NewSlice(str)})&&len(n.Args)==2&&minusOne(n.Args[1]){op="split"}
        case "FindAllStringSubmatchIndex":
            if exactCallSignatureTypes(s,[]types.Type{str,integer},[]types.Type{types.NewSlice(ints)})&&len(n.Args)==2&&minusOne(n.Args[1]){op="find_all_string_submatch_index"}
        case "FindStringSubmatchIndex":
            if exactCallSignatureTypes(s,[]types.Type{str},[]types.Type{ints})&&len(n.Args)==1{op="find_string_submatch_index"}
        case "SubexpNames":
            if exactCallSignatureTypes(s,nil,[]types.Type{types.NewSlice(str)})&&len(n.Args)==0{op="subexp_names"}
        }
        if op==""||q.calls[n]!=""{return nil}
        q.calls[n]=op;counts[op]++
    }
    for _,op:=range []string{"split","find_all_string_submatch_index","find_string_submatch_index","subexp_names"}{if counts[op]!=1{return nil}}
    // The one Split receiver is distinct from the three actual Match
    // observer calls. Source results are consumed only by the proved
    // original slice/index/Any paths, not generalized regexp methods.
    for r,caller:=range q.receiver{
        owner:=receiverFrames[r]
        if owner.Name.Name=="funcSplit"{
            uses:=0
            for n,op:=range q.calls{
                sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
                if variable(sel.X)==r{if op!="split"{return nil};uses++}
            }
            if uses!=1||frame(caller)!=owner{return nil}
        }else if owner.Name.Name=="funcMatch"{
            uses:=0
            for n,op:=range q.calls{
                sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
                if variable(sel.X)==r{if op=="split"{return nil};uses++}
            }
            if uses!=3||frame(caller)!=owner{return nil}
        }else{return nil}
    }
    if !q.proveResultReads(parents){return nil}
    return q
}

func (q *preparedNativeCoreRegexpSource) proveResultReads(parents map[ast.Node]ast.Node) bool {
    if q==nil||q.pkg==nil||len(q.calls)!=4{return false}
    p:=q.pkg
    id:=func(x ast.Expr)*ast.Ident{if x==nil{return nil};i,_:=ast.Unparen(x).(*ast.Ident);return i}
    object:=func(x ast.Expr)types.Object{return p.Info.ObjectOf(id(x))}
    variable:=func(x ast.Expr)*types.Var{v,_:=object(x).(*types.Var);return v}
    results:=map[string]*types.Var{}
    owners:=map[*types.Var]*ast.CallExpr{}
    for n,op:=range q.calls{
        a,_:=parents[fixtureOuter(n,parents)].(*ast.AssignStmt)
        if a==nil||len(a.Lhs)!=len(a.Rhs)||a.Tok!=token.ASSIGN&&a.Tok!=token.DEFINE{return false}
        var v *types.Var
        for i,x:=range a.Rhs{if ast.Unparen(x)==n{v=variable(a.Lhs[i])}}
        if v==nil||v.Pkg()!=p.Type||v.Parent()==p.Type.Scope()||owners[v]!=nil||results[op]!=nil{return false}
        results[op],owners[v]=v,n
    }
    ss,xs,got,names:=results["split"],results["find_all_string_submatch_index"],results["find_string_submatch_index"],results["subexp_names"]
    if ss==nil||xs==nil||got==nil||names==nil{return false}
    var intRow *types.Var
    for use,bound:=range p.Info.Uses{
        if bound!=xs{continue}
        if r,ok:=parents[fixtureOuter(use,parents)].(*ast.RangeStmt);ok&&ast.Unparen(r.X)==use{
            if intRow!=nil{return false}
            intRow=variable(r.Value)
        }
    }
    if intRow==nil||!types.Identical(intRow.Type(),types.NewSlice(types.Typ[types.Int])){return false}
    readIndex:=func(index *ast.IndexExpr)bool{
        if index==nil{return false}
        outer:=fixtureOuter(index,parents)
        switch a:=parents[outer].(type){
        case *ast.AssignStmt:
            for _,left:=range a.Lhs{if ast.Unparen(left)==outer{return false}}
        case *ast.UnaryExpr:
            if a.Op==token.AND{return false}
        case *ast.IncDecStmt:
            return false
        }
        return true
    }
    nilCompare:=func(u *ast.Ident)*ast.BinaryExpr{
        b,_:=parents[fixtureOuter(u,parents)].(*ast.BinaryExpr)
        if b==nil||b.Op!=token.EQL&&b.Op!=token.NEQ{return nil}
        if ast.Unparen(b.X)==u&&object(b.Y)==types.Universe.Lookup("nil")||ast.Unparen(b.Y)==u&&object(b.X)==types.Universe.Lookup("nil"){return b}
        return nil
    }
    ranges:=map[*types.Var]int{}
    for use,bound:=range p.Info.Uses{
        v,_:=bound.(*types.Var)
        if v==nil||v!=ss&&v!=xs&&v!=got&&v!=names&&v!=intRow{continue}
        outer:=fixtureOuter(use,parents)
        switch n:=parents[outer].(type){
        case *ast.CallExpr:
            // Length only: the real source never observes these native
            // slice capacities or appends through a returned header.
            if (v==ss||v==xs||v==intRow)&&object(n.Fun)==types.Universe.Lookup("len")&&len(n.Args)==1&&ast.Unparen(n.Args[0])==use{continue}
        case *ast.RangeStmt:
            if (v==ss||v==xs)&&ast.Unparen(n.X)==use{ranges[v]++;continue}
        case *ast.IndexExpr:
            if (v==names||v==intRow)&&ast.Unparen(n.X)==use&&readIndex(n){continue}
        case *ast.BinaryExpr:
            if v==got&&nilCompare(use)!=nil{continue}
        case *ast.CompositeLit:
            // The actual one-row [][]int literal aliases got only into
            // the same private read-only result xs. No exported escape.
            if v==got&&len(n.Elts)==1&&ast.Unparen(n.Elts[0])==use&&
                types.Identical(p.Info.TypeOf(n),types.NewSlice(types.NewSlice(types.Typ[types.Int]))){
                a,_:=parents[fixtureOuter(n,parents)].(*ast.AssignStmt)
                if a!=nil&&len(a.Lhs)==1&&len(a.Rhs)==1&&variable(a.Lhs[0])==xs{continue}
            }
        case *ast.AssignStmt:
            if v!=ss&&v!=xs||len(n.Lhs)!=1||len(n.Rhs)!=1||ast.Unparen(n.Lhs[0])!=use{break}
            if call,_:=ast.Unparen(n.Rhs[0]).(*ast.CallExpr);call!=nil{
                if call==owners[v]{continue}
                if v==ss{
                    f:=q.compiler.standardImportedFunc(p,call)
                    if f!=nil&&f.Pkg().Path()=="strings"&&f.Pkg().Scope().Lookup("Split")==f&&f.Origin()==f{continue}
                }
            }
            if v==xs{
                lit,_:=ast.Unparen(n.Rhs[0]).(*ast.CompositeLit)
                if lit!=nil&&len(lit.Elts)==1&&variable(lit.Elts[0])==got{continue}
            }
        }
        return false
    }
    return ranges[ss]==1&&ranges[xs]==1
}

var nativeCoreRegexpSourcePins = map[string]nativeStockMathSourcePin{
    "regexp/backtrack.go": {8977,"ac5a1e4cf49b1c7f4372c0a7c2e8d156100c17d3a114fcf9539f55d223d06092"},
    "regexp/exec.go": {12569,"cc9fda63ad7056d4c4abaaa49c00470f726be35ccee53f1c3fe73259e9634dd5"},
    "regexp/onepass.go": {14307,"fd0e29803438c6ea3021c78227d4f69de163f693e82c155dc62d721eaacbd24b"},
    "regexp/regexp.go": {39378,"addd07fbda0b622c063e0f5516b55c684d48ab9cc5d3a4a9f90d82b19c527772"},
    "regexp/syntax/compile.go": {6991,"2e1f753be77bf1fa54aed2a7f98932394324b82c91109e19d93283f482f7ee01"},
    "regexp/syntax/doc.go": {5508,"d61fed6f5a70cb4a0883f2c70da086d52edc80faf79ecb33a95393f28f24711e"},
    "regexp/syntax/make_perl_groups.pl": {2704,"ea058e155359d5f4a3cc983d1e200a4b3a08d4cf0e2c2e3c867027ccdf83b742"},
    "regexp/syntax/op_string.go": {1274,"391e4d0f59334da7c36c0a32f0a661139f181aecb2f7c209ca63280b030dfa0a"},
    "regexp/syntax/parse.go": {55927,"d0f657113901da39d6118e4172206a0358b71c96ef43051cc0a741a0a4d04820"},
    "regexp/syntax/perl_groups.go": {2369,"d060a0645b60b210eaec7c3dba6d554dc297c14fe71cdbcc9c25b4fc7562c3a4"},
    "regexp/syntax/prog.go": {7837,"7a24ebd22eec504ceaeffbd33641ae330d3ca666d54f6a29ce6d96fc127e6c64"},
    "regexp/syntax/regexp.go": {11892,"72fad4645d96cf8b0ef0ea4a9dae21f09e7bea090d1bdd500732d811982b2192"},
    "regexp/syntax/simplify.go": {4299,"d22b48ecde668bc22cd8998492c752ec088da5d027d61b7f04f7a9298796eec0"},
}
func pinnedNativeCoreRegexpSource(root string)bool{
    if !filepath.IsAbs(root)||!pinnedNativeStockMathFiles(filepath.Join(root,"src"),nativeCoreRegexpSourcePins){return false}
    // No new, unpinned production file enters either canonical package.
    for _,dir:=range []string{"regexp","regexp/syntax"}{
        entries,err:=os.ReadDir(filepath.Join(root,"src",filepath.FromSlash(dir)))
        if err!=nil{return false}
        for _,entry:=range entries{
            if entry.IsDir()||strings.HasSuffix(entry.Name(),"_test.go"){continue}
            if _,ok:=nativeCoreRegexpSourcePins[dir+"/"+entry.Name()];!ok{return false}
        }
    }
    return true
}
