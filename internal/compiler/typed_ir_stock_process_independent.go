package compiler

// The independent direct ordinary os.Exit route has no fabricated fmt edge.
// Its supported process boundary is an ordinary command with inherited valid
// blocking descriptors 0/1/2 and no program-visible resource-limit, poller,
// descriptor mutation, environment hook or foreign-process observations.
// It does not claim to reproduce hidden Go runtime/resource-limit changes
// outside that scope. Existing fmt-owned os and Args paths stay independent.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "sort"
)

var typedIRIndependentProcessStartupPins=[]typedIRProcessExitSourcePin{
 {"os","os","file.go","85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139",false},
 {"os","os","file_unix.go","877dd004355c475e8805b5700061604558422da057037556e0cf6edeb36ab7ec",false},
 {"os","os","dir_unix.go","0de1bd5b40affb85fb104b4f04589fcaad093cd4b8165f6b2161427f7935bad0",false},
 {"os","os","pidfd_linux.go","f2a7c0e31bda943d4e2151a61f6a9eb2084815ed5c887cc8aa4fd7506805de33",false},
 {"os","os","zero_copy_linux.go","6cada0ec33a15bc5be2710cf5404977d774525dc5150071d08f1e05f104c5e61",false},
 {"syscall","syscall","rlimit.go","f0eee111b4a1fd060d21d2a18878353242c9c9440da5aec97d74667ef634eb51",false},
 {"syscall","syscall","rlimit_stub.go","0a1d3dadf3b0f1eb85765f5e7ff1c94322d75c14ffb33f43bf2e229b5c7a8f93",false},
 {"internal/poll","poll","fd_poll_runtime.go","88fda43019c5dcf42545effdebd1747aaea377560dd041a35df8499538ee07c5",false},
 {"internal/poll","poll","fd_unix.go","689fb78bb32b8e810fa1dd2ded475a79574f24a8f40260af2d4a3273392bc2cc",false},
 {"internal/godebug","godebug","godebug.go","cd492e76ae63872ac4310fc09b2e097229588dbf114d14d713be3f027b0233c8",false},
 {"runtime","runtime","netpoll.go","f7c606d3fa0a3b9499fd5f42b81918a98f0b99a6029fca2010cabc710fc9ea65",false},
 {"runtime","runtime","netpoll_epoll.go","cd94172ee133e4e522a8091818c6d82c9fdb94a9c263d5004feee114f76f9624",false},
 {"iter","iter","iter.go","ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019",false},
 {"slices","slices","iter.go","986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",false},
 {"slices","slices","slices.go","8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",false},
 {"sync","sync","oncefunc.go","0853c1ad885c593d2810e601c495f00abe197b10d12b679f94badf3efe5fa365",false},
}

type typedIRIndependentProcessSite struct{
 source *Package
 fn *IRFunction
 file *ast.File
 call *ast.CallExpr
 selector *ast.SelectorExpr
 id *ast.Ident
 qualifier *types.PkgName
 block IRBlockID
 index int
 operation IRInstr
 statusBlock IRBlockID
 statusIndex int
 statusProducer IRInstr
}

type typedIRIndependentProcessStartup struct{
 self *typedIRIndependentProcessStartup
 transaction *preparedTypedIRStock
 os *types.Package
 iter *typedIRIterStartup
 sites []typedIRIndependentProcessSite
 owners map[*types.Package]IRPackageID
 due []IRPackageID
}

func typedIRProcessExitDirectImport(source *Package,dep *types.Package)bool{
 if source==nil||source.Type==nil||dep==nil{return false}
 for _,im:=range source.Type.Imports(){if im==dep{return true}}
 return false
}

func(u *typedIRProcessExitProvider)legacySourceOwner(source *Package)bool{
 return u!=nil&&u.transaction!=nil&&u.console!=nil&&source!=nil&&source.Type!=nil&&u.transaction.owner.ownsStandardImport(source.Type,u.console)
}

// Rejoin the actual checked argument to its unique dominating physical SSA
// producer. The new independent route accepts only integer literal constants
// and a direct lexical int variable load; the existing legacy route is unchanged.
func typedIRIndependentProcessStatus(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,source *Package,c *ast.CallExpr,block IRBlockID,index int,i IRInstr)(IRBlockID,int,IRInstr,bool){
 var no IRInstr
 if p==nil||b==nil||source==nil||source.Info==nil||source.typedIRProcessOriginal==nil||len(c.Args)!=1||len(i.Inputs)!=1{return 0,0,no,false}
 old,ok:=source.typedIRProcessOriginal.exitArguments[c]
 expr:=ast.Unparen(c.Args[0]);tv,checked:=source.Info.Types[expr]
 if !ok||old.call!=c||old.raw!=c.Args[0]||old.expr!=expr||!checked||!typedIRProcessTypePresent(tv.Type)||!typedIRProcessIdentical(types.Default(tv.Type),types.Typ[types.Int]){return 0,0,no,false}
 id:=i.Inputs[0]
 if id==0||int(id)>=len(f.Values){return 0,0,no,false}
 v:=f.Values[id]
 if v.ID!=id||v.Type==0||int(v.Type)>=len(p.Types)||!typedIRProcessIdentical(p.Types[v.Type].Go,types.Typ[types.Int])||v.Span!=p.SpanNode(expr){return 0,0,no,false}
 var found IRInstr;var pos typedIRStaticCallablePosition;count:=0
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{for _,rid:=range op.Results{if rid==id{found=op;pos=typedIRStaticCallablePosition{bb.ID,j};count++}}}}
 if count!=1||!typedIRStaticCallableDominates(f,pos,typedIRStaticCallablePosition{block,index})||found.Type!=v.Type||found.Span!=v.Span||len(found.Results)!=1||found.Results[0]!=id||len(found.Inputs)!=0{return 0,0,no,false}
 switch e:=expr.(type){
 case *ast.BasicLit:
  parsed:=constant.MakeFromLiteral(e.Value,token.INT,0)
  if e.Kind!=token.INT||old.spelling!=e.Value||parsed.Kind()!=constant.Int||tv.Value==nil||tv.Value.Kind()!=constant.Int||old.value!=tv.Value.ExactString()||!constant.Compare(parsed,token.EQL,tv.Value)||
    found.Op!=IRConst||len(found.Places)!=0||found.Constant==nil||found.Constant.Kind()!=constant.Int||!constant.Compare(found.Constant,token.EQL,tv.Value){return 0,0,no,false}
 case *ast.Ident:
  obj,_:=source.Info.Uses[e].(*types.Var)
  if obj==nil||old.object!=obj||old.lexicalObject!=obj||old.lexicalScope==nil||old.spelling!=e.Name||tv.Value!=nil||!typedIRProcessIdentical(obj.Type(),types.Typ[types.Int])||
     found.Op!=IRLoad||!typedIRProcessStreamPlainTransfer(found)||len(found.Places)!=1{return 0,0,no,false}
  pid:=found.Places[0]
  if pid==0||int(pid)>=len(f.Places){return 0,0,no,false}
  place:=f.Places[pid];sid:=b.locals[f.Instance][obj]
  if sid==0||int(sid)>=len(p.Symbols)||place.ID!=pid||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Symbol!=sid||place.Type!=v.Type||place.Span!=v.Span{return 0,0,no,false}
  symbol:=p.Symbols[sid]
  if symbol.Object!=obj||symbol.Kind!=IRSymbolVar||symbol.Type!=v.Type||symbol.External||symbol.Global{return 0,0,no,false}
 default:return 0,0,no,false
 }
 // Return the independently located definition, not a copied receipt payload.
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{if reflect.DeepEqual(op,found)&&pos==(typedIRStaticCallablePosition{bb.ID,j}){return bb.ID,j,typedIRInterfaceInventoryCloneInstruction(found),true}}}
 return 0,0,no,false
}

// Rejoin one original checked lexical call occurrence to the actual bound
// direct physical instruction in the common ordinary reachable graph.
func(u *typedIRProcessExitProvider)independentSite(f *IRFunction,block IRBlockID,index int,i IRInstr)(typedIRIndependentProcessSite,error){
 bad:=func()(typedIRIndependentProcessSite,error){return typedIRIndependentProcessSite{},fmt.Errorf("different original checked direct independent os.Exit source/physical owner")}
 s:=u.transaction;p,b:=s.program,s.bindings
 if f==nil||p.Function(f.Symbol)!=f||b==nil||b.Program!=p||b.Graph==nil||b.functions[f.Instance]!=f.Symbol||
    f.Body==nil||f.File==0||int(f.File)>=len(p.Files)||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs)||
    !reflect.DeepEqual(f.Blocks[block].Instrs[index],i)||u.checkCallShape(f,i)!=nil||s.checkExternalInstance(i)!=nil{return bad()}
 source:=p.SourcePackage(f.Package);row:=p.Files[f.File];file:=row.AST
 if source==nil||source.Type==nil||source.Info==nil||p.packageIDs[source.Type]!=f.Package||row.Package!=f.Package||
    file==nil||p.fileIDs[file]!=f.File||!typedIRProcessExitDirectImport(source,u.os){return bad()}
 owned:=false;for _,actual:=range source.Files{if actual==file{owned=true}}
 if !owned||source.typedIRProcessOriginal==nil||source.typedIRProcessOriginal.validate(source)!=nil{return bad()}
 fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
 if fn==nil||fn.Pkg()!=u.os||fn.Origin()!=fn||u.os.Scope().Lookup("Exit")!=fn{return bad()}
 var result typedIRIndependentProcessSite;matches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  c,ok:=n.(*ast.CallExpr);if !ok||p.SpanNode(c)!=i.Span||c.Ellipsis.IsValid()||len(c.Args)!=1{return true}
  var id *ast.Ident
  var selector *ast.SelectorExpr
  var qualifier *types.PkgName
  switch x:=ast.Unparen(c.Fun).(type){
  case *ast.SelectorExpr:
   selector=x;id=x.Sel;base,ok:=ast.Unparen(x.X).(*ast.Ident);if !ok||source.Info.Selections[x]!=nil{return true}
   qualifier,_=source.Info.Uses[base].(*types.PkgName)
   if qualifier==nil||qualifier.Pkg()!=source.Type||qualifier.Imported()!=u.os||qualifier.Name()!=base.Name{return true}
  case *ast.Ident:id=x
  default:return true
  }
  if id==nil||source.Info.Uses[id]!=fn||!source.typedIRProcessOriginal.owns(file,id,fn,selector,qualifier){return true}
  imports:=0
  for _,im:=range file.Imports{
   pn:=source.Info.PkgNameOf(im)
   if pn==nil||pn.Pkg()!=source.Type||pn.Imported()!=u.os{continue}
   if selector!=nil&&pn==qualifier||selector==nil&&pn.Name()=="."{imports++}
  }
  if imports!=1{return true}
  ref,ok:=b.Graph.Resolve(f.Instance,c.Fun)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=i.Instance||ref.Origin!=fn||ref.Signature==nil||!typedIRProcessIdentical(ref.Signature,fn.Type()){return true}
  structural,e:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,index,fn)
  if e!=nil||structural==nil||structural.expression!=c||structural.source!=source{return true}
  sb,si,producer,yes:=typedIRIndependentProcessStatus(p,b,f,source,c,block,index,i);if !yes{return true}
  result=typedIRIndependentProcessSite{source:source,fn:f,file:file,call:c,selector:selector,id:id,qualifier:qualifier,block:block,index:index,operation:typedIRInterfaceInventoryCloneInstruction(i),statusBlock:sb,statusIndex:si,statusProducer:producer}
  matches++;return true
 })
 if matches!=1{return bad()}
 return result,nil
}

func(u *typedIRProcessExitProvider)prepareIndependentStartup()(*typedIRIndependentProcessStartup,error){
 s:=u.transaction;p:=s.program
 result:=&typedIRIndependentProcessStartup{transaction:s,os:u.os,iter:s.iterStartup,owners:map[*types.Package]IRPackageID{}}
 result.self=result
 for _,f:=range p.Functions{
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if !u.matches(i.Symbol){continue}
   fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
   if fn==nil||fn.Origin()!=u.os.Scope().Lookup("Exit"){continue}
   source:=p.SourcePackage(f.Package)
   if u.legacySourceOwner(source){continue}
   // A dormant/blank direct fmt import has no admitted startup authority;
   // this is not the new independent no-fmt source case.
   if typedIRProcessExitDirectImport(source,u.console){return nil,irUnsupported(i.Span,"ordinary os.Exit requires an actual admitted direct fmt dependency with the existing os startup edge")}
   site,e:=u.independentSite(f,block.ID,j,i);if e!=nil{return nil,e}
   result.sites=append(result.sites,site)
   result.owners[site.source.Type]=f.Package
  }}
 }
 if len(result.sites)==0{return nil,nil}
 if !u.exit||u.args!=nil||u.foldedArgs!=nil||p.pureSDKDiagnostic!=nil||p.archiveSource!=nil||p.ownedV7!=nil||p.exampleSourceProofMode||!typedIRProcessExitOrdinary(p)||
    p.StockProfile==nil||p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoExperiment!=""||
    result.iter==nil||result.iter.stock!=s||result.iter.facts==nil{return nil,fmt.Errorf("unsupported independent ordinary os.Exit process/startup scope")}
 if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
 osMeta,e:=typedIRPrivateInitActualStockMetadata(s.profile,"os","os")
 if e!=nil||len(osMeta.ImportMap)!=0||!typedIRProcessExitContainsOnce(osMeta.Imports,"slices"){return nil,fmt.Errorf("missing actual independent os to slices startup edge")}
 slicesMeta,e:=typedIRPrivateInitActualStockMetadata(s.profile,"slices","slices")
 if e!=nil||len(slicesMeta.ImportMap)!=0||!typedIRProcessExitContainsOnce(slicesMeta.Imports,"iter"){return nil,fmt.Errorf("missing actual independent slices to iter startup edge")}
 due,e:=typedIRIterDuePackages(p);if e!=nil||!reflect.DeepEqual(due,result.iter.due){return nil,fmt.Errorf("different actual independent process iterator startup due roster")}
 result.due=append([]IRPackageID(nil),due...)
 for source,id:=range result.owners{if p.packageIDs[source]!=id||!result.iter.dueFor(id){return nil,fmt.Errorf("missing actual direct os owner iterator startup action")}}
 for _,pin:=range typedIRIndependentProcessStartupPins{if _,e:=typedIRProcessExitPinned(s.profile,pin);e!=nil{return nil,e}}
 return result,nil
}

func(a *typedIRIndependentProcessStartup)same(b *typedIRIndependentProcessStartup)bool{
 if a==nil||b==nil{return a==b}
 if a.self!=a||b.self!=b||a.transaction!=b.transaction||a.os!=b.os||a.iter!=b.iter||len(a.sites)!=len(b.sites)||
    !reflect.DeepEqual(a.owners,b.owners)||!reflect.DeepEqual(a.due,b.due){return false}
 for j,x:=range a.sites{y:=b.sites[j]
  if x.source!=y.source||x.fn!=y.fn||x.file!=y.file||x.call!=y.call||x.selector!=y.selector||x.id!=y.id||x.qualifier!=y.qualifier||
     x.block!=y.block||x.index!=y.index||x.statusBlock!=y.statusBlock||x.statusIndex!=y.statusIndex||!reflect.DeepEqual(x.statusProducer,y.statusProducer)||!reflect.DeepEqual(x.operation,y.operation){return false}
 }
 return true
}

func(a *typedIRIndependentProcessStartup)ownsCall(f *IRFunction,i IRInstr)bool{
 if a==nil||a.self!=a||f==nil{return false}
 count:=0
 for _,site:=range a.sites{if site.fn==f&&reflect.DeepEqual(site.operation,i){count++}}
 return count==1
}
func(a *typedIRIndependentProcessStartup)ownsEmitter(e irRustEmitter,i IRInstr)bool{
 if a==nil||a.self!=a{return false}
 for _,site:=range a.sites{if site.fn==e.fn&&site.block==e.block&&site.index==e.instructionIndex&&reflect.DeepEqual(site.operation,i){return true}}
 return false
}
func(a *typedIRIndependentProcessStartup)ownerNames()[]string{
 names:=[]string{};if a!=nil{for source:=range a.owners{names=append(names,source.Path())}};sort.Strings(names);return names
}
