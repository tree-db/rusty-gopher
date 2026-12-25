package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
    "runtime"
    "testing"
)

// Pure independent checked source-object control for actual implicit
// pointer-method selection on one value local. This constructs no
// selected stock graph, provider, source-effect or runtime grant.
func TestTypedIRByteLexicalExtendedPathCheckedMethods(t *testing.T){
    const text=`package neutral
type lazybuf struct {
    path string
    buf []byte
    w int
    volAndPath string
    volLen int
}
func (b *lazybuf) index(i int) byte { return b.buf[i] }
func (b *lazybuf) append(c byte) { b.buf = append(b.buf,c) }
func (b *lazybuf) string() string { return string(b.buf) }
func postClean(out *lazybuf) {}
func clean(path string) string {
    out := lazybuf{path:path,volAndPath:path,volLen:0}
    out.append(46)
    _ = out.index(0)
    postClean(&out)
    return out.string()
}
`
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"neutral.go",text,0);if err!=nil{t.Fatal(err)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
    config:=types.Config{}
    pkg,err:=config.Check("example.invalid/neutral/pathsource",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
    source:=&typedIRCheckedStockStartupSource{checked:pkg,fs:fs,files:[]*ast.File{file},info:info}
    name,_:=pkg.Scope().Lookup("lazybuf").(*types.TypeName)
    if name==nil{t.Fatal("missing actual neutral type")}
    named,_:=name.Type().(*types.Named)
    if named==nil{t.Fatal("missing actual neutral named type")}
    fields,_:=named.Underlying().(*types.Struct)
    if fields==nil{t.Fatal("missing actual neutral fields")}
    integer,byteType,str:=types.Typ[types.Int],types.Typ[types.Uint8],types.Typ[types.String]
    _,indexFn,err:=typedIRByteLexicalLazyMethod(source,named,"index",[]types.Type{integer},[]types.Type{byteType});if err!=nil{t.Fatal(err)}
    _,appendFn,err:=typedIRByteLexicalLazyMethod(source,named,"append",[]types.Type{byteType},nil);if err!=nil{t.Fatal(err)}
    _,stringFn,err:=typedIRByteLexicalLazyMethod(source,named,"string",nil,[]types.Type{str});if err!=nil{t.Fatal(err)}
    postDecl,postFn,err:=typedIRByteLexicalFunc(source,"postClean",[]types.Type{types.NewPointer(named)},nil);if err!=nil{t.Fatal(err)}
    if len(postDecl.Body.List)!=0{t.Fatal("different neutral no-op")}
    clean,_,err:=typedIRByteLexicalFunc(source,"clean",[]types.Type{str},[]types.Type{str});if err!=nil{t.Fatal(err)}
    local,ok:=typedIRByteLexicalCleanLocal(source,clean,named,fields,postFn)
    if !ok||local==nil||!types.Identical(local.Type(),named){t.Fatal("missing actual selected same value local")}
    direct:=map[types.Object]int{postFn:1}
    exact:=map[*types.Func]int{indexFn:1,appendFn:1,stringFn:1}
    if !typedIRByteLexicalPathCallCensus(source,clean,direct,local,exact){t.Fatal("actual direct canonical pointer receiver source rejected")}
    if typedIRByteLexicalPathCallCensus(source,clean,direct,nil,exact){t.Fatal("admitted missing exact receiver")}
    if typedIRByteLexicalPathCallCensus(source,clean,direct,local,map[*types.Func]int{indexFn:1,appendFn:2,stringFn:1}){
        t.Fatal("admitted wrong actual call count")
    }
    if typedIRByteLexicalPathCallCensus(source,clean,nil,local,exact){t.Fatal("admitted unclassified direct canonical helper")}
    old:=typedIRByteLexicalOperationsForScope(false)
    expanded:=typedIRByteLexicalOperationsForScope(true)
    if len(old)!=7||len(expanded)!=9||!reflect.DeepEqual(old,typedIRByteLexicalOperations())||
        expanded[1].role!="filepath-dir"||expanded[2].role!="filepath-from-slash"||
        !reflect.DeepEqual(old,append(append([]typedIRByteLexicalOperation{},expanded[:1]...),expanded[3:]...)){
        t.Fatal("different explicit old vs extended preflight-only operation roster")
    }
}

// Neutral raw-byte reference semantics in the selected original Linux
// Go standard library only; no filesystem operation, generated Rust,
// provider activation or claim of a Rust differential result.
func TestTypedIRByteLexicalLinuxExtendedPathReferenceCases(t *testing.T){
    if runtime.GOOS!="linux"{t.Skip("selected Linux lexical reference only")}
    cases:=[]struct{raw,dir string}{
        {"","."},{"/","/"},{"///","/"},{"a","."},{"a/","a"},{"a/b/","a/b"},{"a//b","a"},
        {"a/../b","."},{"../a/b","../a"},{"../../a","../.."},{"../..",".."},
        {"/../a","/"},{"/a/../../b","/"},{"//a///./b","/a"},{".","."},{"./a","."},{"../",".."},
        {"a/./b/../c","a"},{"a/..","a"},{`a\b`,"."},{`a\b/c`,`a\b`},
        {string([]byte{0xff,'/',0x80}),string([]byte{0xff})},
        {string([]byte{'a','/',0,'/','b'}),string([]byte{'a','/',0})},
    }
    for _,row:=range cases{
        if got:=filepath.FromSlash(row.raw);got!=row.raw{t.Fatalf("Linux FromSlash raw %x: %x",row.raw,got)}
        if got:=filepath.Dir(row.raw);got!=row.dir{t.Fatalf("Linux Dir raw %x: %x want %x",row.raw,got,row.dir)}
    }
    for _,row:=range []struct{path,parent string}{
        {"/leaf_vlog/child","leaf_vlog"},{"/leaf_vlog/../child","/"},{"a/../child","."},
        {string([]byte{0xff,'/','x'}),string([]byte{0xff})},
    }{
        if got:=filepath.Base(filepath.Dir(filepath.FromSlash(row.path)));got!=row.parent{
            t.Fatalf("nested Linux lexical raw %x: parent %x want %x",row.path,got,row.parent)
        }
    }
}
