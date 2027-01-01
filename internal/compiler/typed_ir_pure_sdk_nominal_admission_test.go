package compiler

import (
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

const typedIRPrivateSDKNominalCaller=`package main
import "container/list"
func main() {
 var a list.List
 println(a.Len(),a.Front()==nil,a.Back()==nil)
 x:=a.PushBack(3)
 y:=a.PushFront("x")
 z:=a.InsertAfter(9,x)
 println(a.Len(),a.Front()==y,a.Back()==z,x.Prev()==y,x.Next()==z)
 a.MoveToFront(z)
 println(a.Front()==z,z.Next()==y,a.Back()==x)
 b:=list.New()
 q:=b.PushBack(5)
 println(a.InsertBefore(1,q)==nil,a.Len(),b.Len())
 v,ok:=a.Remove(x).(int)
 w,ok2:=y.Value.(string)
 println(v,ok,w,ok2,x.Next()==nil,x.Prev()==nil,a.Len())
 b.PushBackList(&a)
 println(b.Len(),b.Front()==q,b.Back().Value.(string))
}
`

func TestTypedIRPrivateSDKNominalSourceAdmission(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,readable:=range []bool{false,true}{layout:="default";if readable{layout="readable"}
 t.Run(layout,func(t *testing.T){
  if len(typedIRPrivateSDKNominalCaller)!=577||typedIRManualDigest([]byte(typedIRPrivateSDKNominalCaller))!="bb534a875e622adda7a5485bc571e16f269eeeea8694fd4559665de3a50cbe40"{t.Fatal("different exact caller source")}
  dir:=t.TempDir();input:=map[string]string{"main.go":typedIRPrivateSDKNominalCaller,"go.mod":"module example.invalid/list-owner\n\ngo 1.26.3\n"}
  for name,raw:=range input{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
  defer func(){entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=len(input){t.Fatal("different source input inverse",err)};for name,want:=range input{got,err:=os.ReadFile(filepath.Join(dir,name));if err!=nil||string(got)!=want{t.Fatal("different source input inverse",name,err)}};t.Log("NOMINAL SDK exact source input inverse")}()
  p,err:=loadTypedIRWithPrivateSDKSourceSpecDiagnostic(dir,".","omit","","","",false,nil,"","",false,nil,false,nil,"container/list")
  if err!=nil{t.Fatalf("NOMINAL SDK source admission failed %s: %v",layout,err)}
  if p==nil||p.Entry==0||p.Compiler==nil||p.pureSDKDiagnostic==nil||p.archiveSource!=nil||p.checkSourceSnapshot()!=nil{t.Fatal("different actual nominal private source program")}
  s:=p.pureSDKDiagnostic;r:=s.nominalProof
  id,fid:=p.packageIDs[s.checked],p.fileIDs[s.file]
  if r==nil||id==0||fid==0||s.path!="container/list"||s.checked==s.exported||p.StockPaths[s.path]||p.packageIDs[s.exported]!=0||s.checkProgram(p)!=nil||
   r.roots!=2||r.fields!=6||r.methods!=22||r.functions!=1||r.rows!=89||len(p.Packages[id].Globals)+len(p.Packages[id].InitOrder)+len(p.Packages[id].InitFuncs)!=0{t.Fatal("different actual nominal source owner",r)}
  t.Logf("NOMINAL SDK SOURCE ADMISSION accepted %s actual owner=%d file=%d path=%s physical=%s roots=%d fields=%d methods=%d functions=%d rows=%d ledger=%x",layout,id,fid,s.logical,s.physical,r.roots,r.fields,r.methods,r.functions,r.rows,r.fingerprint)
  reject:=func(restore func()){
   t.Helper();rejected:=s.checkProgram(p)!=nil;restore()
   if !rejected||s.checkProgram(p)!=nil||p.checkSourceSnapshot()!=nil{t.Fatal("copied nominal source receipt admitted or restore failed")}
  }
  stale:=*r;stale.fingerprint=[32]byte{};s.nominalProof=&stale;reject(func(){s.nominalProof=r})
  stale=*r;stale.exported=s.checked;s.nominalProof=&stale;reject(func(){s.nominalProof=r})
  p.StockPaths[s.path]=true;reject(func(){delete(p.StockPaths,s.path)})
  p.packageIDs[s.exported]=id;reject(func(){delete(p.packageIDs,s.exported)})
  oldPhysical:=p.Files[fid].Physical;p.Files[fid].Physical=filepath.Join(dir,"main.go");reject(func(){p.Files[fid].Physical=oldPhysical})
  var rootName,recvName *ast.Ident
  for _,d:=range s.file.Decls{switch x:=d.(type){
   case *ast.GenDecl:for _,spec:=range x.Specs{if ts,ok:=spec.(*ast.TypeSpec);ok&&rootName==nil{rootName=ts.Name}}
   case *ast.FuncDecl:if recvName==nil&&x.Recv!=nil{recvName=x.Recv.List[0].Names[0]}
  }}
  if rootName==nil||recvName==nil{t.Fatal("missing actual nominal root/receiver declaration")}
  old:=s.owner.Info.Defs[rootName];other:=s.exported.Scope().Lookup(rootName.Name)
  if old==nil||other==nil||old==other{t.Fatal("missing independent actual nominal root pair")}
  s.owner.Info.Defs[rootName]=other;reject(func(){s.owner.Info.Defs[rootName]=old})
  recv:=s.owner.Info.Defs[recvName];if _,ok:=recv.(*types.Var);!ok{t.Fatal("missing actual receiver Def")}
  delete(s.owner.Info.Defs,recvName);reject(func(){s.owner.Info.Defs[recvName]=recv})
  s.owner.Info.Defs[recvName]=old;reject(func(){s.owner.Info.Defs[recvName]=recv})
  t.Log("NOMINAL SDK eight copied current source/owner/root/receiver controls refused/restored")
  if readable{p.Compiler.typedIRReadableLocals=true;p.Compiler.typedIRReadableModules=true}
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil{t.Fatalf("NOMINAL SDK ordinary preparation failed %s: %v",layout,err)}
  if q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil||s.checkProgram(p)!=nil||p.checkSourceSnapshot()!=nil||len(p.Compiler.files)!=0{t.Fatal("different actual ordinary nominal SDK source graph")}
  for _,f:=range p.Functions{
   if f==nil||len(f.Blocks)<2{t.Fatal("different actual verified frame")}
   if f.Package!=id{continue}
   t.Logf("NOMINAL SDK actual body symbol=%d instance=%d closure=%d init=%t blocks=%d",f.Symbol,f.Instance,f.Closure,f.InitOwner,len(f.Blocks))
   for _,place:=range f.Places[1:]{t.Logf("NOMINAL SDK actual place frame=%d place=%d kind=%v type=%d symbol=%d parent=%d base=%d index=%d field=%v span=%+v",f.Symbol,place.ID,place.Kind,place.Type,place.Symbol,place.Parent,place.Base,place.Index,place.Field,place.Span)}
   for _,bb:=range f.Blocks[1:]{for row,op:=range bb.Instrs{t.Logf("NOMINAL SDK actual op frame=%d block=%d row=%d op=%v symbol=%d type=%d in=%v result=%v places=%v span=%+v",f.Symbol,bb.ID,row,op.Op,op.Symbol,op.Type,op.Inputs,op.Results,op.Places,op.Span)}}
  }
  t.Logf("NOMINAL SDK ORDINARY VERIFIED source-only %s output0",layout)
 }) }
}
