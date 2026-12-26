package compiler

import (
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRArchivedProjectedResultFieldSource(t *testing.T){
    base:=`package candidate
import "errors"
type Entry struct { Key []byte; Flags byte; Other byte }
type Twin struct { Key []byte; Flags byte; Other byte }
type Owner struct{}
var Missing=errors.New("same")
var Other=errors.New("same")
func (o *Owner) lookup(k []byte)(Entry,error){return Entry{},nil}
func consume(entry Entry) bool{return entry.Flags==0}
func ptr(p *byte) bool{return *p==0}
func (o *Owner) observe(k []byte)(bool,error){
    entry,err:=o.lookup(k)
    if err==Missing {return false,nil}
    if err!=nil {return false,err}
    return entry.Flags&2==0,nil
}
`
    classify:=func(src string,whichField,whichRole string)(*typedIRArchivedProjectedResultFieldSource,error){
        pkg,info,file,_:=typedIRArchivedCheckedProjectionTestPackage(t,"example.test/projection",src)
        named:=pkg.Scope().Lookup("Entry").Type().(*types.Named)
        owner:=pkg.Scope().Lookup("Owner").Type().(*types.Named)
        var operation *types.Func
        for j:=0;j<owner.NumMethods();j++{if owner.Method(j).Name()=="lookup"{operation=owner.Method(j)}}
        var fn *ast.FuncDecl
        for _,d:=range file.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&f.Name.Name=="observe"{fn=f}}
        fieldRecord:=named
        if whichField=="foreign"{fieldRecord=pkg.Scope().Lookup("Twin").Type().(*types.Named)}
        field:=fieldRecord.Underlying().(*types.Struct).Field(1)
        sentinel:=pkg.Scope().Lookup(whichRole).(*types.Var)
        return typedIRArchivedProjectedResultFieldSourceFor(info,fn,operation,named,field,[]*types.Var{sentinel})
    }
    got,err:=classify(base,"","Missing")
    if err!=nil||got==nil||got.FieldIndex!=1||got.FieldName!="Flags"||got.FieldReads!=1||
        got.NonnilGuardStatement!=2||got.errorGuard==nil||len(got.singletonGuards)!=1||got.recordLocal==got.errorLocal||
        got.field!=got.record.Underlying().(*types.Struct).Field(1){t.Fatalf("actual projected source shape not proved: %v",err)}
    if _,err:=classify(base,"foreign","Missing");err==nil{t.Fatal("same name different declared field accepted")}
    if _,err:=classify(base,"","Other");err==nil{t.Fatal("same text different singleton accepted")}
    for _,bad:=range []string{
        strings.Replace(base,"entry.Flags&2==0","entry.Other&2==0",1),
        strings.Replace(base,"entry.Flags&2==0","consume(entry)",1),
        strings.Replace(base,"entry.Flags&2==0","ptr(&entry.Flags)",1),
        strings.Replace(base,"if err!=nil {return false,err}","if err!=nil {err=nil}",1),
        strings.Replace(base,"if err!=nil {return false,err}","if err==nil {return false,nil}",1),
        strings.Replace(base,"if err==Missing {return false,nil}","if err==Missing {return entry.Flags&2==0,nil}",1),
        strings.Replace(base,"return entry.Flags&2==0,nil","entry.Flags=0; return entry.Flags&2==0,nil",1),
        strings.Replace(base,"return entry.Flags&2==0,nil","f:=func()bool{return entry.Flags&2==0}; return f(),nil",1),
    }{
        if _,err:=classify(bad,"","Missing");err==nil{t.Fatal("unsupported checked projection/use or error control accepted")}
    }
}
