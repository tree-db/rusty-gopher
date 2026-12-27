package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func typedIROwnedByteCopyNeutral(t *testing.T, copyBody, viewBody string)(*typedIROwnedByteCopyCandidate,error){
    t.Helper()
    content:=[]byte("package neutral\ntype Cursor struct { other []byte; key []byte }\nfunc(c *Cursor) KeyCopy(dst []byte) []byte { "+copyBody+" }\nfunc(c *Cursor) UnsafeKey() []byte { "+viewBody+" }\n")
    fs:=token.NewFileSet()
    f,err:=parser.ParseFile(fs,"neutral.go",content,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
    p:=&Package{}
    p.Files=[]*ast.File{f}
    p.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},FileVersions:map[*ast.File]string{}}
    cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
    p.Type,err=cfg.Check("example.test/neutral",fs,p.Files,p.Info);if err!=nil{t.Fatal(err)}
    p.State=2
    owner:=p.Type.Scope().Lookup("Cursor").Type().(*types.Named)
    fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(p.Type,"KeyCopy").Obj().(*types.Func)
    return typedIROwnedByteCopyCandidateFor(p,fs,map[*ast.File][]byte{f:content},fn,"generated_copy","Child","crate::hand_operations::snapshot")
}
func TestTypedIROwnedByteCopyCandidateSource(t *testing.T){
    const body="k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:0],k...)"
    const view="if c.key==nil {return nil}; return c.key"
    p,err:=typedIROwnedByteCopyNeutral(t,body,view)
    if err!=nil{t.Fatal(err)}
    if p.Declaration!="go.method/v1:example.test/neutral#Cursor.KeyCopy"||p.ViewDeclaration!="go.method/v1:example.test/neutral#Cursor.UnsafeKey"||p.ViewOrdinal!=1||p.ViewField!="key"||p.GeneratedABI==p.SnapshotABI||!p.NeedsIndependentLiveOwnerSnapshot||!p.NeedsQualifiedByteGrowth||p.ByteGrowthProfile!="independent-go1.26.3-linux-amd64-v1-stock-byte-heap-classes"||
       !strings.Contains(p.Rust,"crate::hand_operations::snapshot(parent, state)")||
       !strings.Contains(p.Rust,"let sampled: Outcome<Option<Vec<u8>>, RootRole> = checked_derived_read(")||
       !strings.Contains(p.Rust,"Outcome::Success(None) => Outcome::Success(Slice::default())")||
       !strings.Contains(p.Rust,"dst.view(None, Some(0), None).append_values(values")||
       !strings.Contains(p.Rust,"qualified_heap_capacity(old, new_len, 1, false, classes)"){t.Fatalf("different byte-copy source receipt: %+v",p)}
    alt,err:=typedIROwnedByteCopyNeutral(t,body,"if c.other==nil {return nil}; return c.other")
    if err!=nil||alt.ViewOrdinal!=0||alt.SnapshotABI==p.SnapshotABI||alt.GeneratedABI!=p.GeneratedABI{t.Fatalf("different checked snapshot field and ABI receipt: %+v %v",alt,err)}
    for _,b:=range []string{
        "k:=c.UnsafeKey(); if k==nil {return dst}; return append(dst[:0],k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:1],k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst,k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:0:0],k...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return append(dst[:0],dst...)",
        "k:=c.UnsafeKey(); if k==nil {return nil}; return k",
        "k:=c.UnsafeKey(); if k==nil {return nil}; k=dst; return append(dst[:0],k...)",
    }{
        if got,err:=typedIROwnedByteCopyNeutral(t,b,view);err==nil||got!=nil{t.Fatalf("unproved copy source admitted %q",b)}
    }
    for _,b:=range []string{"if c.other==nil {return nil}; return c.key","if c.key==nil {return c.other}; return c.key","return c.key"}{
        if got,err:=typedIROwnedByteCopyNeutral(t,body,b);err==nil||got!=nil{t.Fatalf("unproved snapshot source admitted %q",b)}
    }
}

