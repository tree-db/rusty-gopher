package compiler

import (
    "bytes"
    "crypto/sha1"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "io"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

// Explicit selected original library source-only diagnostic. No
// ordinary command admission, lowering or original app execution.
func TestTypedIRActualOriginalVptrSummarySource(t *testing.T){
	input:=os.Getenv("RUSTY_GOPHER_ORIGINAL_VPTR_SUMMARY_SOURCE")
	if input==""{return}
	root,err:=filepath.Abs(input);if err!=nil{t.Fatal(err)}
	if actual,err:=filepath.EvalSymlinks(root);err!=nil||actual!=root{t.Fatalf("noncanonical selected module %s: %v",root,err)}
	command:=func(args ...string)string{
		t.Helper()
		cmd:=exec.Command("git",append([]string{"--no-replace-objects"},args...)...);cmd.Dir=root
		out,err:=cmd.CombinedOutput();if err!=nil{t.Fatalf("selected source git %v: %s %v",args,out,err)}
		return strings.TrimSpace(string(out))
	}
	const commit="2981ed978647a4c197912596e2581eec663cd9fd"
	const tree="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
	const path="treedb.dev/internal/valuelog"
	const sourcePath="internal/valuelog/vptr_summary.go"
	const sourceBlob="0b2720966b72bc39300b9f573d246348a455c1a4"
	checkPin:=func(){
		t.Helper()
		if command("rev-parse","HEAD")!=commit||command("rev-parse","HEAD^{tree}")!=tree||command("status","--porcelain","--untracked-files=normal")!=""||
			command("hash-object",sourcePath)!=sourceBlob||command("hash-object","go.mod")!="01d10380cb96f256d108836a4a5dce102752068d"||command("hash-object","go.sum")!="fe7fef4db2959524b6e3cd89c721a31c540924ea"{t.Fatal("different original source checkout or module receipt")}
	}
	checkPin()
	envRaw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOFLAGS","GOEXPERIMENT","GOMOD","GOWORK","GOENV","GOPROXY","GONOPROXY","GOSUMDB","GOVCS","GOCACHE")
	if err!=nil{t.Fatal(err)}
	var env map[string]string
	if err=json.Unmarshal(envRaw,&env);err!=nil{t.Fatal(err)}
	want:=map[string]string{"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GOMOD":filepath.Join(root,"go.mod"),"GOWORK":"off","GOENV":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off"}
	for k,v:=range want{if env[k]!=v{t.Fatalf("different actual Go selection %s=%q expected %q",k,env[k],v)}}
	cache:=env["GOCACHE"]
	if actual,err:=filepath.EvalSymlinks(cache);err!=nil||actual!=cache||!filepath.IsAbs(cache){t.Fatalf("noncanonical actual Go export cache %s: %v",cache,err)}
	raw,err:=typedIRGoOutput(root,"list","-mod=readonly","-deps","-export","-compiled","-json","./internal/valuelog")
	if err!=nil{t.Fatalf("actual original source selection: %v",err)}
	exports:=map[string]string{};seen:=map[string]bool{}
	var selected typedIRSelectedListPackage
	dec:=json.NewDecoder(bytes.NewReader(raw))
	for {
		var row typedIRSelectedListPackage
		if err=dec.Decode(&row);err==io.EOF{break}else if err!=nil{t.Fatal(err)}
		q:=row.GoPackage
		if q.ImportPath==""||seen[q.ImportPath]{t.Fatalf("duplicate/invalid actual selected package %q",q.ImportPath)}
		seen[q.ImportPath]=true
		if q.Export!=""{exports[q.ImportPath]=q.Export}
		if q.ImportPath==path{selected=row}
	}
	q:=selected.GoPackage
	if q.ImportPath!=path||q.Name!="valuelog"||q.DepOnly||q.Dir!=filepath.Join(root,"internal/valuelog")||q.Module==nil||!q.Module.Main||q.Module.Path!="treedb.dev"||q.Module.GoVersion!="1.26.0"{t.Fatalf("different actual selected package metadata: %+v",q)}
	c:=&Compiler{root:root,workspaceOff:true,fs:token.NewFileSet(),pkgs:map[string]*Package{},files:map[string][]byte{}}
	l:=&typedIRLoader{c:c,sizes:types.SizesFor("gc","amd64"),captured:map[*ast.File][]byte{}}
	l.external=importer.ForCompiler(c.fs,"gc",func(importPath string)(io.ReadCloser,error){
		file:=exports[importPath]
		if !filepath.IsAbs(file){return nil,os.ErrNotExist}
		rel,err:=filepath.Rel(cache,file);if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(filepath.Separator)){return nil,os.ErrInvalid}
		actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{return nil,os.ErrInvalid}
		info,err:=os.Lstat(file);if err!=nil{return nil,err}
		if !info.Mode().IsRegular(){return nil,os.ErrInvalid}
		return os.Open(file)
	})
	c.ext=l.external
	p:=&Package{GoPackage:q}
	sourceFiles:=map[string]bool{}
	for _,name:=range q.GoFiles{
		if filepath.IsAbs(name)||filepath.Base(name)!=name{t.Fatalf("invalid selected source filename %q",name)}
		physical:=filepath.Join(q.Dir,name)
		rel,err:=filepath.Rel(root,physical);if err!=nil||command("ls-files","--error-unmatch","--",rel)!=rel{t.Fatalf("untracked actual selected Go source %s: %v",physical,err)}
		actual,err:=filepath.EvalSymlinks(physical);if err!=nil||actual!=physical||sourceFiles[physical]{t.Fatalf("different selected source %s: %v",physical,err)}
		info,err:=os.Lstat(physical);if err!=nil||!info.Mode().IsRegular(){t.Fatalf("nonregular actual source %s: %v",physical,err)}
		content,err:=os.ReadFile(physical);if err!=nil{t.Fatal(err)}
        hash:=sha1.New();fmt.Fprintf(hash,"blob %d%c",len(content),byte(0));hash.Write(content)
        if fmt.Sprintf("%x",hash.Sum(nil))!=command("rev-parse","HEAD:"+rel){t.Fatalf("different actual selected raw Git blob %s",rel)}
		f,err:=parser.ParseFile(c.fs,physical,content,parser.ParseComments|parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
		p.Files=append(p.Files,f);l.captured[f]=content;sourceFiles[physical]=true
	}
	compiled:=map[string]bool{}
	for _,name:=range selected.CompiledGoFiles{
		physical:=name;if !filepath.IsAbs(physical){physical=filepath.Join(q.Dir,name)}
		if !sourceFiles[physical]||compiled[physical]{t.Fatalf("unproved actual compiled file %s",physical)}
		compiled[physical]=true
	}
	if len(compiled)!=len(sourceFiles)||!compiled[filepath.Join(root,sourcePath)]{t.Fatal("different selected GoFiles/CompiledGoFiles roster")}
	c.pkgs[path]=p
	checked,err:=l.check(path);if err!=nil{t.Fatalf("actual original checked source: %v",err)}
    if p.Info==nil||p.Type!=checked{t.Fatal("missing actual original checked source info")}
    info:=p.Info
    ownerObject:=checked.Scope().Lookup("LeafFrameValuePtrSummary")
    if ownerObject==nil{t.Fatal("missing checked summary owner")}
    owner,ok:=ownerObject.Type().(*types.Named)
    if !ok||owner.Obj()!=ownerObject{t.Fatal("different checked nominal summary owner")}
    shape,ok:=owner.Underlying().(*types.Struct)
    if !ok{t.Fatal("different actual summary struct")}
    field:=func(s *types.Struct,name string)*types.Var{
        t.Helper()
        for i:=0;i<s.NumFields();i++{if s.Field(i).Name()==name{return s.Field(i)}}
        t.Fatal("missing actual field",name);return nil
    }
    files:=field(shape,"DistinctFileIDs")
    entries:=field(shape,"Entries")
    if !types.Identical(files.Type(),types.NewSlice(types.Typ[types.Uint32])){t.Fatal("different actual FileID slice")}
    es,ok:=entries.Type().Underlying().(*types.Slice)
    if !ok{t.Fatal("different actual summary entry slice")}
    entry,ok:=types.Unalias(es.Elem()).(*types.Named)
    if !ok||entry.Obj().Pkg()!=checked||entry.Obj().Name()!="LeafFrameValuePtrEntry"{t.Fatal("different actual summary entry identity")}
    entryShape,ok:=entry.Underlying().(*types.Struct)
    if !ok{t.Fatal("different actual entry struct")}
    subIndex:=field(entryShape,"SubIndex")
    ptrs:=field(entryShape,"Ptrs")
    ps,ok:=ptrs.Type().Underlying().(*types.Slice)
    if !ok||!types.Identical(subIndex.Type(),types.Typ[types.Uint8]){t.Fatal("different actual entry types")}
    ptr,ok:=types.Unalias(ps.Elem()).(*types.Named)
    if !ok||ptr.Obj().Pkg()==nil||ptr.Obj().Pkg().Path()!="treedb.dev/engine/page"||ptr.Obj().Name()!="ValuePtr"{t.Fatal("different actual page.ValuePtr")}
    errorType:=types.Universe.Lookup("error").Type()
    names:=[]string{"MayReferenceAny","SubIndexPtrs","ForEachSubIndexPtr"}
    methods:=map[string]*types.Func{}
    declarations:=map[string]*ast.FuncDecl{}
    type receiptRow struct{
        Name string
        Declaration string
        BodySHA256 string
        SourceLine int
        Fields map[string]int
        Calls map[string]int
    }
    receipts:=map[string]*receiptRow{}
    for _,name:=range names{
        selection:=types.NewMethodSet(types.NewPointer(owner)).Lookup(checked,name)
        if selection==nil{t.Fatal("missing actual selected summary method",name)}
        fn,ok:=selection.Obj().(*types.Func)
        if !ok||fn.Pkg()!=checked||fn.Origin()!=fn||c.fs.PositionFor(fn.Pos(),false).Filename!=filepath.Join(root,sourcePath){t.Fatal("different actual selected method source",name)}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(owner))||sig.Variadic(){t.Fatal("different actual pointer receiver",name)}
        methods[name]=fn
        for f,raw:=range l.captured{
            for _,d:=range f.Decls{
                decl,ok:=d.(*ast.FuncDecl)
                if !ok||info.Defs[decl.Name]!=fn{continue}
                if declarations[name]!=nil||decl.Body==nil{t.Fatal("different actual selected method declaration",name)}
                tf:=c.fs.File(decl.Body.Pos())
                if tf==nil||tf!=c.fs.File(decl.Body.End())||tf.Name()!=filepath.Join(root,sourcePath){t.Fatal("different actual selected body span",name)}
                begin,end:=tf.Offset(decl.Body.Pos()),tf.Offset(decl.Body.End())
                if begin<0||end>len(raw)||end<=begin{t.Fatal("different actual method body bytes",name)}
                declarations[name]=decl
                receipts[name]=&receiptRow{Name:name,Declaration:"go.method/v1:"+path+"#LeafFrameValuePtrSummary."+name,BodySHA256:fmt.Sprintf("%x",sha256.Sum256(raw[begin:end])),SourceLine:c.fs.PositionFor(decl.Pos(),false).Line,Fields:map[string]int{},Calls:map[string]int{}}
            }
        }
        if declarations[name]==nil{t.Fatal("missing original checked source declaration",name)}
    }
    maySig:=methods["MayReferenceAny"].Type().(*types.Signature)
    subSig:=methods["SubIndexPtrs"].Type().(*types.Signature)
    eachSig:=methods["ForEachSubIndexPtr"].Type().(*types.Signature)
    if maySig.Params().Len()!=2||maySig.Results().Len()!=1||!types.Identical(maySig.Params().At(0).Type(),types.Typ[types.Uint32])||
        !types.Identical(maySig.Results().At(0).Type(),types.Typ[types.Bool]){t.Fatal("different actual MayReferenceAny signature")}
    membership,ok:=maySig.Params().At(1).Type().Underlying().(*types.Map)
    if !ok||!types.Identical(membership.Key(),types.Typ[types.Uint32]){t.Fatal("different checked membership key")}
    unit,ok:=membership.Elem().Underlying().(*types.Struct)
    if !ok||unit.NumFields()!=0{t.Fatal("different checked membership value")}
    if subSig.Params().Len()!=1||subSig.Results().Len()!=1||!types.Identical(subSig.Params().At(0).Type(),types.Typ[types.Uint8])||
        !types.Identical(subSig.Results().At(0).Type(),ptrs.Type()){t.Fatal("different actual SubIndexPtrs signature")}
    if eachSig.Params().Len()!=2||eachSig.Results().Len()!=1||!types.Identical(eachSig.Params().At(0).Type(),types.Typ[types.Uint8])||
        !types.Identical(eachSig.Results().At(0).Type(),errorType){t.Fatal("different actual ForEachSubIndexPtr signature")}
    callback,ok:=eachSig.Params().At(1).Type().Underlying().(*types.Signature)
    if !ok||callback.Recv()!=nil||callback.Variadic()||callback.Params().Len()!=1||callback.Results().Len()!=1||
        !types.Identical(callback.Params().At(0).Type(),ptr)||!types.Identical(callback.Results().At(0).Type(),errorType){t.Fatal("different actual callback signature")}

    // Same-pass checked declaration identities and exact source
    // dependencies. Treat conversions/builtins separately from calls.
    uses:=func(e ast.Expr,o types.Object)bool{
        id,ok:=ast.Unparen(e).(*ast.Ident)
        return ok&&o!=nil&&info.Uses[id]==o
    }
    fieldsByName:=map[string]*types.Var{"DistinctFileIDs":files,"Entries":entries,"SubIndex":subIndex,"Ptrs":ptrs}
    may:=declarations["MayReferenceAny"]
    foundSearch,foundMembership:=0,0
    for _,name:=range names{
        decl:=declarations[name]
        receipt:=receipts[name]
        ast.Inspect(decl.Body,func(n ast.Node)bool{
            if sel,ok:=n.(*ast.SelectorExpr);ok{
                if selection:=info.Selections[sel];selection!=nil&&selection.Kind()==types.FieldVal{
                    actual:=fieldsByName[sel.Sel.Name]
                    if actual==nil||selection.Obj()!=actual{t.Fatal("different actual checked selected field",name,sel.Sel.Name)}
                    receipt.Fields[actual.Name()]++
                }
            }
            if idx,ok:=n.(*ast.IndexExpr);ok&&uses(idx.X,maySig.Params().At(1)){
                if name!="MayReferenceAny"||!info.Types[idx].HasOk()||!types.Identical(info.TypeOf(idx.Index),types.Typ[types.Uint32]){t.Fatal("different checked map membership")}
                foundMembership++
            }
            call,ok:=n.(*ast.CallExpr)
            if !ok{return true}
            switch callee:=ast.Unparen(call.Fun).(type){
            case *ast.Ident:
                obj:=info.Uses[callee]
                if obj==nil{t.Fatal("missing actual checked call object",name,callee.Name)}
                if name=="ForEachSubIndexPtr"&&obj==eachSig.Params().At(1){
                    if len(call.Args)!=1||!types.Identical(info.TypeOf(call.Args[0]),ptr)||!types.Identical(info.TypeOf(call),errorType){t.Fatal("different actual checked callback invocation")}
                    receipt.Calls["callback:func(page.ValuePtr)error"]++
                }else if obj==types.Universe.Lookup("len"){
                    if len(call.Args)!=1{t.Fatal("different actual len use")}
                    receipt.Calls["builtin:len"]++
                }else if obj==types.Universe.Lookup("int")||obj==types.Universe.Lookup("uint"){
                    if name!="SubIndexPtrs"||len(call.Args)!=1{t.Fatal("different actual midpoint conversion")}
                    receipt.Calls["conversion:"+obj.Name()]++
                }else{t.Fatal("unexpected checked original direct call",name,obj)}
            case *ast.SelectorExpr:
                if selection:=info.Selections[callee];selection!=nil{
                    if name!="ForEachSubIndexPtr"||selection.Obj()!=methods["SubIndexPtrs"]||len(call.Args)!=1||
                        !uses(callee.X,eachSig.Recv())||!uses(call.Args[0],eachSig.Params().At(0))||!types.Identical(info.TypeOf(call),ptrs.Type()){t.Fatal("different checked direct SubIndexPtrs call")}
                    receipt.Calls["method:SubIndexPtrs"]++
                }else{
                    fn,ok:=info.Uses[callee.Sel].(*types.Func)
                    if name!="MayReferenceAny"||!ok||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||fn.Name()!="BinarySearch"||fn.Pkg().Scope().Lookup("BinarySearch")!=fn||fn.Origin()!=fn||
                        len(call.Args)!=2||!types.Identical(info.TypeOf(call.Args[0]),files.Type())||!uses(call.Args[1],maySig.Params().At(0)){t.Fatal("different checked actual BinarySearch identity")}
                    first,ok:=call.Args[0].(*ast.SelectorExpr)
                    if !ok||info.Selections[first]==nil||info.Selections[first].Obj()!=files||!uses(first.X,maySig.Recv()){t.Fatal("different actual BinarySearch FileIDs input")}
                    instance,ok:=info.Instances[callee.Sel]
                    callable,sigOK:=info.TypeOf(call.Fun).(*types.Signature)
                    if !ok||!sigOK||instance.TypeArgs.Len()!=2||!types.Identical(instance.Type,callable)||
                        !types.Identical(instance.TypeArgs.At(0),files.Type())||!types.Identical(instance.TypeArgs.At(1),types.Typ[types.Uint32])||
                        callable.Params().Len()!=2||callable.Results().Len()!=2||
                        !types.Identical(callable.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(callable.Results().At(1).Type(),types.Typ[types.Bool]){
                        t.Fatal("different actual BinarySearch instance")
                    }
                    instantiated,err:=types.Instantiate(types.NewContext(),fn.Type(),[]types.Type{files.Type(),types.Typ[types.Uint32]},true)
                    if err!=nil||!types.Identical(instantiated,callable){t.Fatal("different checked BinarySearch actual instantiation",err)}
                    foundSearch++;receipt.Calls["stock:slices.BinarySearch[[]uint32,uint32]"]++
                }
            default:t.Fatal("unexpected actual original source call syntax",name)
            }
            return true
        })
    }
    if foundSearch!=1||foundMembership!=1||receipts["MayReferenceAny"].Fields["DistinctFileIDs"]!=3||
        receipts["SubIndexPtrs"].Fields["Entries"]!=6||receipts["SubIndexPtrs"].Fields["SubIndex"]!=2||
        receipts["SubIndexPtrs"].Fields["Ptrs"]!=1||receipts["SubIndexPtrs"].Calls["conversion:int"]!=1||
        receipts["SubIndexPtrs"].Calls["conversion:uint"]!=1||receipts["ForEachSubIndexPtr"].Calls["method:SubIndexPtrs"]!=1||
        receipts["ForEachSubIndexPtr"].Calls["callback:func(page.ValuePtr)error"]!=1{encoded,marshalErr:=json.Marshal(receipts);if marshalErr!=nil{t.Fatal(marshalErr)};t.Fatalf("different actual original dependency census: search=%d membership=%d receipts=%s",foundSearch,foundMembership,encoded)}
    // Bind the actual found flag and callback range value to the checked
    // source identities, not just matching aggregate call counts.
    var found types.Object
    foundReturns:=0
    ast.Inspect(may.Body,func(n ast.Node)bool{
        if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE&&len(a.Lhs)==2&&len(a.Rhs)==1{
            if call,ok:=a.Rhs[0].(*ast.CallExpr);ok{
                if sel,ok:=call.Fun.(*ast.SelectorExpr);ok&&sel.Sel.Name=="BinarySearch"{
                    blank,ok:=a.Lhs[0].(*ast.Ident);id,okID:=a.Lhs[1].(*ast.Ident)
                    if !ok||blank.Name!="_"||!okID||found!=nil||info.Defs[id]==nil{t.Fatal("different actual BinarySearch result binding")}
                    found=info.Defs[id]
                }
            }
        }
        if r,ok:=n.(*ast.ReturnStmt);ok&&len(r.Results)==1&&uses(r.Results[0],found){foundReturns++}
        return true
    })
    if found==nil||foundReturns!=1{t.Fatal("different actual returned BinarySearch found flag")}
    each:=declarations["ForEachSubIndexPtr"]
    if len(each.Body.List)!=2{t.Fatal("different actual callback traversal body")}
    loop,ok:=each.Body.List[0].(*ast.RangeStmt)
    if !ok||loop.Tok!=token.DEFINE||loop.Body==nil||len(loop.Body.List)!=1{t.Fatal("different actual callback traversal range")}
    value,ok:=loop.Value.(*ast.Ident)
    if !ok||info.Defs[value]==nil||!types.Identical(info.Defs[value].Type(),ptr){t.Fatal("different actual callback range value")}
    test,ok:=loop.Body.List[0].(*ast.IfStmt)
    if !ok||test.Else!=nil||test.Body==nil||len(test.Body.List)!=1{t.Fatal("different actual callback error branch")}
    bind,ok:=test.Init.(*ast.AssignStmt)
    if !ok||bind.Tok!=token.DEFINE||len(bind.Lhs)!=1||len(bind.Rhs)!=1{t.Fatal("different actual callback result binding")}
    callbackCall,ok:=bind.Rhs[0].(*ast.CallExpr)
    if !ok||!uses(callbackCall.Fun,eachSig.Params().At(1))||len(callbackCall.Args)!=1||!uses(callbackCall.Args[0],info.Defs[value]){t.Fatal("different actual callback range argument")}
    errID,ok:=bind.Lhs[0].(*ast.Ident)
    if !ok||info.Defs[errID]==nil||!types.Identical(info.Defs[errID].Type(),errorType){t.Fatal("different actual callback error binding")}
    errCond,ok:=test.Cond.(*ast.BinaryExpr)
    if !ok||errCond.Op!=token.NEQ||!uses(errCond.X,info.Defs[errID])||!uses(errCond.Y,types.Universe.Lookup("nil")){t.Fatal("different actual callback error comparison")}
    ret,ok:=test.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1||!uses(ret.Results[0],info.Defs[errID]){t.Fatal("different actual returned callback error")}
    final,ok:=each.Body.List[1].(*ast.ReturnStmt)
    if !ok||len(final.Results)!=1||!uses(final.Results[0],types.Universe.Lookup("nil")){t.Fatal("different actual successful callback traversal return")}
    for f,content:=range l.captured{
        current,err:=os.ReadFile(c.fs.PositionFor(f.Pos(),false).Filename);if err!=nil||!bytes.Equal(current,content){t.Fatal("actual source changed during checked selection")}
    }
    checkPin()
    for _,name:=range names{
        encoded,err:=json.Marshal(receipts[name]);if err!=nil{t.Fatal(err)}
        t.Logf("checked original source-only package=%s selected_files=%d commit=%s tree=%s source_blob=%s receipt=%s",path,len(compiled),commit,tree,sourceBlob,encoded)
    }
    t.Log("source-only actual checked library evidence; no ordinary IR admission, function lowering, native application or Rust execution measured")
}
