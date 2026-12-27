package compiler

import (
    "encoding/json"
    "go/ast"
    "go/token"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRArchiveFocusedBasePrechargesParserInput(t *testing.T){
    root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    a,b:=[]byte("package local\nfunc A() int {return 1}\n"),[]byte("package other\n")
    for name,raw:=range map[string][]byte{"a.go":a,"b.go":b}{
        if e=os.WriteFile(filepath.Join(root,name),raw,0600);e!=nil{t.Fatal(e)}
    }
    var row typedIRSelectedListPackage
    if e=json.Unmarshal([]byte(`{"ImportPath":"example.test/local","Name":"local","GoFiles":["a.go","b.go"],"CompiledGoFiles":["a.go","b.go"],"Module":{"Main":true}}`),&row);e!=nil{t.Fatal(e)}
    row.Dir=root;row.Module.Dir=root
    pin:=typedIRArchivedGraphPin{}
    pin.LocalSourceSHA=map[string]string{"a.go":externalSHA(a),"b.go":externalSHA(b)}
    open:=func(base *typedIRArchiveFocusedBaseBudget)(*typedIRLoader,map[*ast.File]string,error){
        fs:=token.NewFileSet()
        l:=&typedIRLoader{c:&Compiler{root:root,fs:fs},captured:map[*ast.File][]byte{}}
        var cache map[*ast.File]string
        if base!=nil{cache=map[*ast.File]string{}}
        p,files,err:=typedIRArchiveDiagnosticSourceOwner(root,typedIRGoEnvironment{},row,typedIRArchivedModulePin{},nil,pin,nil,l,base,cache)
        if p!=nil||files!=nil||err==nil{t.Fatalf("later mismatched owner must refuse: %v %v %v",p,files,err)}
        return l,cache,err
    }
    parsed:=func(l *typedIRLoader)int{n:=0;l.c.fs.Iterate(func(*token.File)bool{n++;return true});return n}
    // The first file fits exactly. The second is refused before parser
    // input; its package would have failed anyway, but earlier work is
    // retained and the typed limit remains a census-wide refusal.
    near:=&typedIRArchiveFocusedBaseBudget{}
    near.work.FileBytes=typedIRArchiveFocusedBaseFileMax-len(a)
    l,cache,err:=open(near)
    if _,ok:=err.(*typedIRArchiveFocusedBaseLimit);!ok||parsed(l)!=1||len(cache)!=1||
        near.work.FileBytes!=typedIRArchiveFocusedBaseFileMax||near.work.HashBytes!=len(a){
        t.Fatalf("different pre-parse focused work refusal: %v files=%d cache=%d work=%+v",err,parsed(l),len(cache),near.work)
    }
    // If both parser inputs fit, the later legitimate package-name
    // mismatch must not refund either attempted source input.
    budget:=&typedIRArchiveFocusedBaseBudget{}
    l,cache,err=open(budget)
    if !strings.Contains(err.Error(),"package name")||parsed(l)!=2||len(cache)!=1||
        budget.work.FileBytes!=len(a)+len(b)||budget.work.HashBytes!=len(a)+len(b){
        t.Fatalf("different actual failed-owner parser accounting: %v files=%d cache=%d work=%+v",err,parsed(l),len(cache),budget.work)
    }
    l,cache,err=open(nil)
    if !strings.Contains(err.Error(),"package name")||parsed(l)!=2||cache!=nil{
        t.Fatalf("unfocused ordinary owner behavior changed: %v files=%d cache=%v",err,parsed(l),cache)
    }
}
