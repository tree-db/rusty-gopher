package compiler

import(
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Independent structurally equivalent checked source. The original
// append-shape proof is applied to actual ordinary q/p, not fabricated IR.
const typedIRArchivedGetAppendNeutralSource=`package main
import "errors"
const (
 Tomb byte=2
 Pointer byte=1
 StatsEnabled=false
)
var Missing=errors.New("missing")
type Position struct{A uint64; B uint32; C uint32}
type Stamp uint64
type Reader struct{count int}
func stat(n int){
 if !StatsEnabled{return}
 println("unexpected stat",n)
}
func(o *Reader) view(key,dst []byte,mode bool)([]byte,Position,byte,Stamp,bool,error){
 o.count++
 if len(key)==0{return nil,Position{},0,0,false,Missing}
 if key[0]==1{return nil,Position{},Tomb,3,false,nil}
 if key[0]==2{return nil,Position{A:4,B:5,C:6},Pointer,7,false,nil}
 if mode{return append(dst,key...),Position{},0,8,true,nil}
 return key,Position{},0,9,false,nil
}
func(o *Reader) pointer(key []byte,ptr Position,dst []byte)([]byte,error){
 return append(dst,byte(ptr.C)),nil
}
func(o *Reader) collect(key,dst []byte)([]byte,error){
 val,ptr,flags,_,direct,err:=o.view(key,dst,true)
 if err!=nil{return dst,err}
 if direct{stat(len(val)-len(dst));return val,nil}
 if flags&Tomb!=0{return dst,Missing}
 if flags&Pointer!=0{return o.pointer(key,ptr,dst)}
 if val==nil{stat(0);return dst,nil}
 stat(len(val))
 return append(dst,val...),nil
}
func main(){
 r:=&Reader{}
 v,e:=r.collect([]byte{2},nil)
 println(len(v),e==nil,r.count)
}
`

func TestTypedIRArchivedGetAppendProjectedActualIR(t *testing.T){
    for _,tc:=range []struct{name,raw string;good bool}{
        {"exact_original_control",typedIRArchivedGetAppendNeutralSource,true},
        {"different_mask",strings.Replace(typedIRArchivedGetAppendNeutralSource,"if flags&Pointer!=0","if flags&Tomb!=0",1),false},
        {"different_direct_statistics",strings.Replace(typedIRArchivedGetAppendNeutralSource,"stat(len(val)-len(dst))","stat(len(dst)-len(val))",1),false},
        {"different_pointer_record",strings.Replace(typedIRArchivedGetAppendNeutralSource,"o.pointer(key,ptr,dst)","o.pointer(key,Position{A:ptr.A,B:ptr.B,C:ptr.C},dst)",1),false},
        {"effect_before_return",strings.Replace(typedIRArchivedGetAppendNeutralSource,"if flags&Tomb!=0{return dst,Missing}","if flags&Tomb!=0{println(1);return dst,Missing}",1),false},
        {"stats_not_disabled",strings.Replace(typedIRArchivedGetAppendNeutralSource,"StatsEnabled=false","StatsEnabled=true",1),false},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/appendshape\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(tc.raw),0600);e!=nil{t.Fatal(e)}
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil{t.Fatal("actual checked neutral append source",e)}
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual neutral append graph",e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual neutral append IR",e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal("actual neutral append verified IR",e)}
            pkg:=p.Compiler.pkgs["example.test/appendshape"]
            if pkg==nil||pkg.Type==nil{t.Fatal("actual checked source package")}
            scope:=pkg.Type.Scope()
            owner:=scope.Lookup("Reader").Type().(*types.Named)
            record:=scope.Lookup("Position").Type().(*types.Named)
            revision:=scope.Lookup("Stamp").Type()
            missing:=scope.Lookup("Missing").(*types.Var)
            stats:=scope.Lookup("stat").(*types.Func)
            guard:=scope.Lookup("StatsEnabled").(*types.Const)
            methods:=map[string]*types.Func{}
            for i:=0;i<owner.NumMethods();i++{fn:=owner.Method(i);methods[fn.Name()]=fn}
            ids:=b.Graph.byOrigin[methods["collect"]]
            if len(ids)!=1{t.Fatal("actual unique checked append method")}
            f:=p.Function(b.functions[ids[0]])
            flags:=&typedIRArchivedNilAppendCapacitySpec{TombstoneFlag:2,PointerFlag:1}
            proof,e:=typedIRArchivedGetAppendProjectedIRFor(p,p,b,f,methods["view"],methods["pointer"],stats,missing,guard,record,revision,flags,true)
            if !tc.good{
                if e==nil{t.Fatal("different checked source/effect shape admitted")}
                return
            }
            if e!=nil||proof==nil||proof.SourceAuthority||proof.LookupTuple==nil||proof.PointerTail==nil||proof.ForwardedRecord==nil||
                proof.LookupTuple.BlankIndex!=3||len(proof.LookupTuple.Method.Results)!=6||proof.FinalValue==0||proof.Stats==0{
                t.Fatal("actual original checked append complete CFG",e)
            }
            for i,block:=range proof.Guards{if block==0||proof.Returns[i]==0{t.Fatal("actual original checked source branch",i)}}
            if proof.Returns[5]==0{t.Fatal("actual final append return edge")}
            for _,site:=range proof.StatsCalls{if site.Block==0{t.Fatal("actual evaluated original statistics argument call")}}
        })
    }
}
