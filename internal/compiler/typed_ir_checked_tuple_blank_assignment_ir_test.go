package compiler

import(
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The ordinary source/graph/IR route genuinely evaluates the six-result
// method with an explicit blank revision and an independently typed named
// record. The test does not manufacture a tuple or edit generated IR.
const typedIRCheckedTupleNeutralSource=`package main
type Locator struct{Offset uint64; Length uint32; FileID uint32}
type Revision uint64
type Reader struct{count int}
func(o *Reader) lookup(key,dst []byte,mode bool)([]byte,Locator,byte,Revision,bool,error){
 o.count++
 println("lookup",o.count,mode)
 return dst,Locator{Offset:3,Length:5,FileID:7},byte(4),Revision(42),false,nil
}
func(o *Reader) read(key []byte,pos Locator,dst []byte)([]byte,error){
 println("read",pos.Offset,pos.Length,pos.FileID,len(key))
 return append(dst,byte(pos.FileID)),nil
}
func(o *Reader) collect(key,dst []byte)([]byte,error){
 val,pos,flags,_,direct,err:=o.lookup(key,dst,true)
 if err!=nil{return dst,err}
 if direct{return val,nil}
 if flags&4!=0{return o.read(key,pos,dst)}
 return val,nil
}
func main(){
 r:=&Reader{}
 v,e:=r.collect([]byte{1},nil)
 println(len(v),e==nil,r.count)
}
`

func TestTypedIRCheckedTupleBlankAssignmentActualIR(t *testing.T){
    for _,tc:=range []struct{name,raw string;forward bool}{
        {"same_named_record",typedIRCheckedTupleNeutralSource,true},
        {"record_observed_elsewhere",strings.Replace(typedIRCheckedTupleNeutralSource,"if flags&4!=0", "if pos.Length==0{return dst,nil}; if flags&4!=0",1),false},
        {"record_mutated_before_forwarding",strings.Replace(typedIRCheckedTupleNeutralSource,"if flags&4!=0","pos.FileID=9; if flags&4!=0",1),false},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/tuplecheck\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(tc.raw),0600);e!=nil{t.Fatal(e)}
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil{t.Fatal("actual neutral checked source",e)}
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual neutral graph",e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual neutral lowered tuple",e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal("actual neutral typed IR verifier",e)}
            pkg:=p.Compiler.pkgs["example.test/tuplecheck"]
            if pkg==nil||pkg.Type==nil{t.Fatal("actual checked neutral package")}
            owner,ok:=pkg.Type.Scope().Lookup("Reader").Type().(*types.Named)
            if !ok{t.Fatal("actual nominal checked owner")}
            locator,ok:=pkg.Type.Scope().Lookup("Locator").Type().(*types.Named)
            if !ok{t.Fatal("actual nominal checked record")}
            methods:=map[string]*types.Func{}
            for i:=0;i<owner.NumMethods();i++{fn:=owner.Method(i);methods[fn.Name()]=fn}
            ids:=b.Graph.byOrigin[methods["collect"]]
            if len(ids)!=1||methods["lookup"]==nil||methods["read"]==nil{t.Fatal("actual unique checked method instances")}
            f:=p.Function(b.functions[ids[0]])
            if f==nil||f.Decl==nil||len(f.Decl.Body.List)<4{t.Fatal("actual collect source frame")}
            assign,ok:=f.Decl.Body.List[0].(*ast.AssignStmt)
            if !ok{t.Fatal("actual checked tuple entry assignment")}
            tuple,e:=typedIRCheckedTupleBlankAssignmentIRFor(p,p,b,f,assign,methods["lookup"],3,true)
            if e!=nil||tuple==nil||len(tuple.Method.Results)!=6||len(tuple.Slots)!=6||tuple.Slots[3]!=0||tuple.BlankValue==0||
                tuple.SourceAuthority||p.Types[tuple.Method.ResultTypes[1]].Go!=locator{t.Fatal("actual checked tuple blank assignment",e)}
            if _,e=typedIRCheckedTupleBlankAssignmentIRFor(p,p,b,f,assign,methods["lookup"],2,true);e==nil{t.Fatal("wrong actual source blank ordinal admitted")}
            var ret *ast.ReturnStmt
            ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
                r,ok:=n.(*ast.ReturnStmt);if !ok||len(r.Results)!=1{return true}
                c,ok:=ast.Unparen(r.Results[0]).(*ast.CallExpr);if !ok{return true}
                sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr)
                if ok&&pkg.Info.Uses[sel.Sel]==methods["read"]{ret=r}
                return true
            })
            tail,e:=typedIRCheckedTupleDirectReturnIRFor(p,p,b,f,ret,methods["read"],true)
            if e!=nil||tail==nil||tail.SourceAuthority||len(tail.Method.Results)!=2{t.Fatal("actual checked direct tuple return",e)}
            forward,e:=typedIRCheckedTupleForwardedRecordIRFor(tuple,tail,1,1,locator,[]types.BasicKind{types.Uint64,types.Uint32,types.Uint32})
            if tc.forward{
                if e!=nil||forward==nil||forward.SourceAuthority||forward.Slot!=tuple.Slots[1]{t.Fatal("actual checked unchanged nominal record forwarding",e)}
                if _,e=typedIRCheckedTupleForwardedRecordIRFor(tuple,tail,1,1,locator,[]types.BasicKind{types.Uint32,types.Uint32,types.Uint32});e==nil{t.Fatal("different actual checked record layout admitted")}
            }else if e==nil{t.Fatal("source record observed or mutated elsewhere admitted")}
        })
    }
}
