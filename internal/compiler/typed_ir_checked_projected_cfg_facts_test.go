package compiler

import(
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Actual checked neutral source, not fabricated blocks. Its conditional
// receiver interface facts and nil destination mimic the reusable shape
// of an append provider selection, with independently named types.
const typedIRProjectedCFGFactsNeutralSource=`package main
type Appender interface{Append([]byte)([]byte,error)}
type Impl struct{}
func (Impl) Append(dst []byte)([]byte,error){return dst,nil}
type Owner struct{key Appender; cache Appender; app Appender}
func (r *Owner) run(dst []byte)([]byte,error){
 if r.key!=nil{return dst,nil}
 if r.cache!=nil{return dst,nil}
 if r.app!=nil{
  old:=len(dst)
  out,err:=r.app.Append(dst[old:old])
  if err!=nil{return dst,err}
  if old==0{return out,nil}
  return append(dst,out...),nil
 }
 return nil,nil
}
func (r *Owner) join(dst []byte,choose bool)bool{
 if choose{dst=[]byte{1}}
 if dst==nil{return true}
 return false
}
func touch(r *Owner){r.app=nil}
func (r *Owner) effect(dst []byte)bool{
 touch(r)
 if r.app!=nil{return true}
 return false
}
func reset(p *[]byte){*p=[]byte{1}}
func (r *Owner) address(dst []byte)bool{
 reset(&dst)
 if dst==nil{return true}
 return false
}
func (r *Owner) loop(dst []byte,n int)bool{
 for n>0{dst=[]byte{1};n--}
 if dst==nil{return true}
 return false
}
func main(){
 r:=&Owner{app:Impl{}}
 v,e:=r.run(nil)
 println(len(v),e==nil,r.join(nil,false),r.effect(nil),r.address(nil),r.loop(nil,0))
}
`

func TestTypedIRCheckedProjectedCFGFactsActualIR(t *testing.T){
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/cfgfacts\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(typedIRProjectedCFGFactsNeutralSource),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil{t.Fatal("actual checked neutral fact source",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual checked neutral graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual lowered neutral CFG",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual verified neutral CFG",e)}
    pkg:=p.Compiler.pkgs["example.test/cfgfacts"]
    if pkg==nil||pkg.Type==nil{t.Fatal("actual checked neutral source package")}
    owner:=pkg.Type.Scope().Lookup("Owner").Type().(*types.Named)
    st:=owner.Underlying().(*types.Struct)
    fields:=[]typedIRCheckedProjectedInterfaceFieldInput{{st.Field(0),true},{st.Field(1),true},{st.Field(2),false}}
    methods:=map[string]*types.Func{}
    for i:=0;i<owner.NumMethods();i++{fn:=owner.Method(i);methods[fn.Name()]=fn}
    frameFor:=func(name string)(*IRFunction,*types.Var){
        t.Helper()
        ids:=b.Graph.byOrigin[methods[name]]
        if len(ids)!=1{t.Fatal("actual unique neutral checked method",name)}
        f:=p.Function(b.functions[ids[0]])
        if f==nil||f.Decl==nil{t.Fatal("actual generated neutral method frame",name)}
        return f,methods[name].Type().(*types.Signature).Params().At(0)
    }
    branchFor:=func(f *IRFunction,n ast.Node)IRBlockID{
        t.Helper()
        span:=p.SpanNode(n)
        var id IRBlockID
        for _,block:=range f.Blocks[1:]{
            if block.Term.Kind==IRBranch&&block.Term.Span==span{
                if id!=0{t.Fatal("duplicate actual source branch")}
                id=block.ID
            }
        }
        if id==0{t.Fatal("missing actual source branch")}
        return id
    }
    factFor:=func(r *typedIRCheckedProjectedCFGFacts,id IRBlockID)(bool,bool){
        for _,row:=range r.KnownBranches{if row.Block==id{return row.True,true}}
        return false,false
    }
    assertFact:=func(r *typedIRCheckedProjectedCFGFacts,id IRBlockID,truth,known bool){
        t.Helper()
        got,ok:=factFor(r,id)
        if known!=ok||known&&got!=truth{t.Fatalf("conditional actual branch %d: fact %t/%t want %t/%t",id,got,ok,truth,known)}
    }
    run,dst:=frameFor("run")
    body:=run.Decl.Body.List
    app:=body[2].(*ast.IfStmt)
    oldZero:=app.Body.List[3]
    errorGuard:=app.Body.List[2]
    ids:=[]IRBlockID{branchFor(run,body[0]),branchFor(run,body[1]),branchFor(run,app),branchFor(run,errorGuard),branchFor(run,oldZero)}
    r,e:=typedIRCheckedProjectedCFGFactsFor(p,p,b,run,typedIRCheckedProjectedCFGFactsInput{
        NilSliceParams:[]*types.Var{dst},InterfaceFields:fields,SequentialOwnerLease:true},true)
    if e!=nil||r==nil||!r.ConditionalOnly||r.SourceAuthority||len(r.Infeasible)==0{t.Fatal("actual conditional neutral projected CFG",e)}
    assertFact(r,ids[0],false,true);assertFact(r,ids[1],false,true);assertFact(r,ids[2],true,true)
    assertFact(r,ids[3],false,false);assertFact(r,ids[4],true,true)
    calls:=0
    for _,row:=range r.Instructions{
        i:=run.Blocks[row.Block].Instrs[row.Instruction]
        if i.Op!=IRCallInterface{continue}
        if len(row.Inputs)!=2||row.Inputs[0].Kind!=typedIRProjectedNonNilInterface||row.Inputs[1].Kind!=typedIRProjectedNilSlice{
            t.Fatal("actual selected dynamic appender and nil zero-bound slice facts")
        }
        calls++
    }
    if calls!=1{t.Fatal("actual one conditional appender call input receipt")}
    noField,e:=typedIRCheckedProjectedCFGFactsFor(p,p,b,run,typedIRCheckedProjectedCFGFactsInput{NilSliceParams:[]*types.Var{dst}},true)
    if e!=nil{t.Fatal(e)}
    for _,id:=range ids[:3]{assertFact(noField,id,false,false)}
    noDst,e:=typedIRCheckedProjectedCFGFactsFor(p,p,b,run,typedIRCheckedProjectedCFGFactsInput{InterfaceFields:fields,SequentialOwnerLease:true},true)
    if e!=nil{t.Fatal(e)}
    assertFact(noDst,ids[4],false,false)
    if _,e=typedIRCheckedProjectedCFGFactsFor(p,p,b,run,typedIRCheckedProjectedCFGFactsInput{InterfaceFields:fields},true);e==nil{
        t.Fatal("projected field facts without explicit sequential owner premise admitted")
    }
    for _,name:=range []string{"join","loop"}{
        f,arg:=frameFor(name)
        proof,e:=typedIRCheckedProjectedCFGFactsFor(p,p,b,f,typedIRCheckedProjectedCFGFactsInput{NilSliceParams:[]*types.Var{arg}},true)
        if e!=nil{t.Fatal(name,e)}
        assertFact(proof,branchFor(f,f.Decl.Body.List[1]),false,false)
    }
    effect,arg:=frameFor("effect")
    proof,e:=typedIRCheckedProjectedCFGFactsFor(p,p,b,effect,typedIRCheckedProjectedCFGFactsInput{
        NilSliceParams:[]*types.Var{arg},InterfaceFields:fields,SequentialOwnerLease:true},true)
    if e!=nil{t.Fatal(e)}
    assertFact(proof,branchFor(effect,effect.Decl.Body.List[1]),false,false)
    escape,escaped:=frameFor("address")
    if _,e=typedIRCheckedProjectedCFGFactsFor(p,p,b,escape,typedIRCheckedProjectedCFGFactsInput{NilSliceParams:[]*types.Var{escaped}},true);e==nil{
        t.Fatal("actual addressed destination header incorrectly trusted")
    }
}
