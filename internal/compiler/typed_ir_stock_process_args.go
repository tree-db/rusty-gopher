package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "reflect"
 "sort"
 "strconv"
 "strings"
)

// An independent checked variable operation within the existing ordinary
// process provider. It conveys no authority over other os variables or
// operations, or over a previously unowned package initialization edge.
type typedIRProcessArgsSite struct {
 source *Package
 expr ast.Expr
 place IRPlaceID
 result IRValueID
 block IRBlockID
 index int
}
type typedIRProcessArgsFolded struct {
 source *Package
 constant ast.Expr
}
type typedIRProcessArgs struct {
 transaction *preparedTypedIRStock
 flagObserver *typedIRFlagBoolProvider // exact same prepared flag action; nil preserves old proof
 internalFlag *flagCommandSourcePlan // exact private role; zero direct source/IR Args observations
 variable *types.Var
 allowed map[*ast.Ident]bool
 source map[ast.Expr]*Package
 folded map[ast.Expr]typedIRProcessArgsFolded
 spans map[IRSpan]ast.Expr
 physical map[*IRFunction]map[IRPlaceID]typedIRProcessArgsSite
 root,classes,proof string
}

func typedIRProcessArgsVariable(stock *types.Package)*types.Var{
 if stock==nil||stock.Path()!="os"{return nil}
 v,_:=stock.Scope().Lookup("Args").(*types.Var)
 if v==nil||v.Pkg()!=stock||!types.Identical(v.Type(),types.NewSlice(types.Typ[types.String])){return nil}
 return v
}

func typedIRProcessArgsSymbol(p *IRProgram,id IRSymbolID,v *types.Var)bool{
 return v!=nil&&p!=nil&&id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==v
}

func typedIRProcessArgsDemand(p *IRProgram,stock *types.Package)bool{
 v:=typedIRProcessArgsVariable(stock)
 for _,f:=range p.Functions{
  for _,place:=range f.Places[1:]{if typedIRProcessArgsSymbol(p,place.Symbol,v){return true}}
  for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{if typedIRProcessArgsSymbol(p,i.Symbol,v){return true}}}
 }
 return false
}

// The existing process-exit receipt pins the selected os/proc.go,
// runtime/runtime.go and runtime/proc.go, including the actual Args
// initializer and escaped append. This separately proves the raw argv
// conversion and actual selected allocation policy used by that append.
// No compiler-wide heap profile is installed.
func authenticateTypedIRProcessArgs(s *preparedTypedIRStock)(string,string,string,error){
 bad:=func(err error)(string,string,string,error){return "","","",err}
 p,profile:=s.program,s.profile
 if !typedIRMathPureOrdinaryCommand(p,profile)||typedIRHasGoSource(p)||
  profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||
  profile.GoVersion!="go1.26.3"||profile.GoFlags!=""||profile.GoExperiment!=""{
  return bad(fmt.Errorf("ordinary os.Args requires the actual pinned non-spawning ordinary command"))
 }
 layout,ok:=concreteGoMemoryLayout(types.Typ[types.String],p.GoSizes)
 if !ok||layout.Width!=16||!layout.Scan{return bad(fmt.Errorf("different actual os.Args string memory layout"))}
 pins:=[]typedIRProcessExitSourcePin{
  {"runtime","runtime","runtime1.go","e9aea0b82b76931e2181563cc967112de12416a90c5467da8f2e178bbb04b8b2",false},
  {"runtime","runtime","string.go","ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75",false},
  {"runtime","runtime","slice.go",heapSources["runtime/slice.go"],false},
  {"runtime","runtime","msize.go",heapSources["runtime/msize.go"],false},
  {"runtime","runtime","malloc.go",heapSources["runtime/malloc.go"],false},
  {"internal/runtime/gc","gc","malloc.go",heapSources["internal/runtime/gc/malloc.go"],false},
  {"internal/runtime/gc","gc","sizeclasses.go",heapSources["internal/runtime/gc/sizeclasses.go"],false},
 }
 hash:=sha256.New()
 for _,pin:=range pins{
  raw,err:=typedIRProcessExitPinned(profile,pin);if err!=nil{return bad(err)}
  fmt.Fprintf(hash,"%s/%s\x00%x\n",pin.pkg,pin.file,sha256.Sum256(raw))
 }
 root,classes,err:=typedIRCollectLocalHeapPolicy(profile);if err!=nil{return bad(err)}
 // Ascertain no other selected stock observer of the process argument
 // header or backing. Existing Exit authentication independently seals
 // the complete selected source and linkage inventory. Only pinned
 // os/proc.go has the canonical variable and initial assignment.
 paths:=make([]string,0,len(profile.packages))
 for path,meta:=range profile.packages{if meta.Standard&&meta.Goroot&&path!="unsafe"{paths=append(paths,path)}}
 sort.Strings(paths)
 seenFlagObserver:=false
 for _,path:=range paths{
  meta:=profile.packages[path]
  actual,err:=typedIRPrivateInitActualStockMetadata(profile,path,meta.Name);if err!=nil{return bad(err)}
  for _,name:=range append(append([]string{},actual.GoFiles...),actual.SFiles...){
   raw,err:=typedIRProcessExitReadFile(actual.Dir,name);if err!=nil{return bad(err)}
   if strings.HasSuffix(name,".go"){
    observer,admitFlag,err:=s.flagBool.observer(s,path,name,raw);if err!=nil{return bad(err)}
    if admitFlag{if seenFlagObserver{return bad(fmt.Errorf("duplicate actual flag.Args source observer member"))};seenFlagObserver=true}
    fs:=token.NewFileSet()
    f,err:=parser.ParseFile(fs,name,raw,parser.ParseComments|parser.SkipObjectResolution);if err!=nil{return bad(err)}
    seen:=map[[2]int]bool{}
    aliases:=map[string]bool{}
    for _,spec:=range f.Imports{
     dep,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return bad(err)}
     if dep!="os"{continue}
     alias:="os";if spec.Name!=nil{alias=spec.Name.Name}
     if alias=="."||alias=="_"{return bad(fmt.Errorf("unproved actual selected os.Args stock importer %s",path))}
     aliases[alias]=true
    }
    invalid:=false
    ast.Inspect(f,func(n ast.Node)bool{
     if path=="os"&&name!="proc.go"{if id,ok:=n.(*ast.Ident);ok&&id.Name=="Args"{invalid=true}}
     if sel,ok:=n.(*ast.SelectorExpr);ok&&sel.Sel.Name=="Args"{if id,ok:=sel.X.(*ast.Ident);ok&&aliases[id.Name]{
      span:=[2]int{fs.Position(sel.Pos()).Offset,fs.Position(sel.End()).Offset}
      allowed:=false
      if admitFlag&&!seen[span]{for _,expected:=range observer{if span==expected{allowed=true;seen[span]=true;break}}}
      if !allowed{invalid=true}
     }}
     return !invalid
    })
    for _,group:=range f.Comments{for _,comment:=range group.List{
     if strings.HasPrefix(comment.Text,"//go:linkname")&&strings.Contains(comment.Text,"os.Args"){invalid=true}
    }}
    if invalid||admitFlag&&len(seen)!=len(observer){return bad(fmt.Errorf("unproved actual selected os.Args stock observation %s/%s",path,name))}
    if admitFlag{fmt.Fprintf(hash,"flag-args-observer\x00%v\n",observer)}
   }else if bytes.Contains(raw,[]byte("os·Args"))||bytes.Contains(raw,[]byte("os.Args")){
    return bad(fmt.Errorf("unproved actual selected os.Args foreign observation %s/%s",path,name))
   }
   fmt.Fprintf(hash,"%s/%s\x00%x\n",path,name,sha256.Sum256(raw))
  }
 }
 if s.flagBool!=nil&&!seenFlagObserver{return bad(fmt.Errorf("missing actual prepared flag.Args source observations"))}
 return root,classes,fmt.Sprintf("%x",hash.Sum(nil)),nil
}

func(q *typedIRProcessArgs) addSource(source *Package,parents map[ast.Node]ast.Node,expr ast.Expr,id *ast.Ident)error{
 p:=q.transaction.program
 bad:=func()error{return fmt.Errorf("ordinary os.Args permits only the actual checked read of its process descriptor")}
 if source==nil||source.Info==nil||source.Type==nil||id==nil||source.Info.Uses[id]!=q.variable||
  !types.Identical(source.Info.TypeOf(expr),q.variable.Type()){return bad()}
 // This is an independently prepared existing startup owner. The
 // Args role itself does not own fmt, nor make a dormant os edge live.
 found:=false
 for _,dep:=range source.Type.Imports(){if dep==q.variable.Pkg(){found=true}}
 if !found{return bad()}
 // Do not admit header writes or an address of the header. Element
 // writes and derived ordinary slices still use normal Go memory.
 n:=ast.Node(expr)
 for{paren,ok:=parents[n].(*ast.ParenExpr);if !ok{break};if paren.X!=n{return bad()};n=paren}
 switch x:=parents[n].(type){
 case *ast.UnaryExpr:if x.Op==token.AND&&x.X==n{return bad()}
 case *ast.AssignStmt:for _,lhs:=range x.Lhs{if lhs==n{return bad()}}
 case *ast.RangeStmt:if x.Key==n||x.Value==n{return bad()}
 }
 span:=p.SpanNode(expr)
 if span.File==0||q.allowed[id]||q.source[expr]!=nil||q.folded[expr].constant!=nil||q.spans[span]!=nil{return bad()}
 if constant:=typedIRStockFoldedOperandOrClosure(p,q.transaction.bindings,source,parents,expr);constant!=nil{
  if p.SpanNode(constant).File==0{return bad()}
  q.allowed[id]=true;q.folded[expr]=typedIRProcessArgsFolded{source:source,constant:constant}
  return nil
 }
 if !typedIRStockOrdinaryRuntimeOwner(source,parents,expr){return fmt.Errorf("ordinary os.Args does not own an initializer or package initialization")}
 q.allowed[id]=true;q.source[expr]=source;q.spans[span]=expr
 return nil
}

func(q *typedIRProcessArgs) checkedSource()error{
 p:=q.transaction.program
 for _,row:=range p.Packages[1:]{
  source:=row.Source
  if source==nil||source.Info==nil||source.Type==nil||p.SourcePackage(row.ID)!=source||len(row.Files)!=len(source.Files){return fmt.Errorf("missing actual os.Args source owner")}
  remaining:=map[*ast.File]bool{}
  for _,file:=range source.Files{if file==nil||remaining[file]{return fmt.Errorf("different actual os.Args source files")};remaining[file]=true}
  for _,fid:=range row.Files{
   if fid==0||int(fid)>=len(p.Files){return fmt.Errorf("different actual os.Args source file")}
   file:=p.Files[fid]
   if file.AST==nil||file.Package!=row.ID||file.ID!=fid||p.fileIDs[file.AST]!=fid||!remaining[file.AST]{return fmt.Errorf("different actual os.Args source file")}
   delete(remaining,file.AST)
   parents:=parentNodes(file.AST)
   var failure error
   ast.Inspect(file.AST,func(n ast.Node)bool{
    if failure!=nil{return false}
    switch x:=n.(type){
    case *ast.SelectorExpr:
     if source.Info.Uses[x.Sel]!=q.variable{return true}
     id,_:=ast.Unparen(x.X).(*ast.Ident);if id==nil{failure=fmt.Errorf("missing actual os.Args selector qualifier");return false}
     pn,_:=source.Info.Uses[id].(*types.PkgName)
     if pn==nil||pn.Imported()!=q.variable.Pkg()||pn.Pkg()!=source.Type||source.Info.Selections[x]!=nil{failure=fmt.Errorf("different actual os.Args qualifier");return false}
     failure=q.addSource(source,parents,x,x.Sel)
    case *ast.Ident:
     if source.Info.Uses[x]!=q.variable||q.allowed[x]{return true}
     dot:=false
     for _,im:=range file.AST.Imports{pn:=source.Info.PkgNameOf(im);if pn!=nil&&pn.Pkg()==source.Type&&pn.Imported()==q.variable.Pkg()&&pn.Name()=="."{dot=true}}
     if !dot{failure=fmt.Errorf("missing actual os.Args dot import");return false}
     failure=q.addSource(source,parents,x,x)
    }
    return failure==nil
   })
   if failure!=nil{return failure}
  }
  for id,obj:=range source.Info.Uses{
   if obj==q.variable&&!q.allowed[id]{return fmt.Errorf("missing actual checked os.Args source identifier in complete file census")}
  }
 }
 return nil
}

func(q *typedIRProcessArgs) checkLoad(f *IRFunction,i IRInstr,place IRPlace)(typedIRProcessArgsSite,error){
 p:=q.transaction.program
 bad:=func()(typedIRProcessArgsSite,error){return typedIRProcessArgsSite{},irUnsupported(i.Span,"ordinary os.Args requires an exact actual canonical descriptor load")}
 if f==nil||p.Function(f.Symbol)!=f||place.ID==0||int(place.ID)>=len(f.Places)||
  !reflect.DeepEqual(f.Places[place.ID],place)||place.Kind!=IRPlaceSymbol||!typedIRProcessArgsSymbol(p,place.Symbol,q.variable)||
  place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=i.Span||
  i.Op!=IRLoad||i.Symbol!=0||i.Instance!=0||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
  i.Spread||i.Ellipsis||len(i.FieldPath)!=0||len(i.Inputs)!=0||len(i.Places)!=1||i.Places[0]!=place.ID||len(i.Results)!=1{return bad()}
 sym:=p.Symbols[place.Symbol]
 if !sym.External||!sym.Global||sym.Kind!=IRSymbolVar||sym.Type!=place.Type||i.Type!=place.Type||place.Type==0||int(place.Type)>=len(p.Types)||
  p.Types[place.Type].Go==nil||!types.Identical(p.Types[place.Type].Go,q.variable.Type()){return bad()}
 v:=i.Results[0]
 if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type!=place.Type||f.Values[v].Span!=i.Span{return bad()}
 if !reflect.DeepEqual(i,IRInstr{Op:IRLoad,Type:place.Type,Span:place.Span,Results:[]IRValueID{v},Places:[]IRPlaceID{place.ID}}){return bad()}
 expr:=q.spans[i.Span]
 source,_:=typedIRMethodSiteSourceOwner(q.transaction.bindings,f,expr)
 if expr==nil||source==nil||q.source[expr]!=source||p.SpanNode(expr)!=i.Span{return bad()}
 return typedIRProcessArgsSite{source:source,expr:expr,place:place.ID,result:v},nil
}

func(q *typedIRProcessArgs) checkedPhysical(console *types.Package)error{
 p:=q.transaction.program
 for _,f:=range p.Functions{
  roots:=map[IRPlaceID]IRPlace{}
  for index,place:=range f.Places[1:]{
   if typedIRProcessArgsSymbol(p,place.Symbol,q.variable){
    if place.ID!=IRPlaceID(index+1){return irUnsupported(place.Span,"different canonical os.Args physical place index")}
    roots[place.ID]=place
   }
  }
  for _,place:=range f.Places[1:]{if _,ok:=roots[place.Parent];ok{return irUnsupported(place.Span,"ordinary os.Args descriptor cannot acquire another place")}}
  rows:=map[IRPlaceID]typedIRProcessArgsSite{}
  seen:=map[ast.Expr]bool{}
  for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
   if typedIRProcessArgsSymbol(p,i.Symbol,q.variable){return irUnsupported(i.Span,"ordinary os.Args descriptor does not own a symbol operation")}
   for _,pid:=range i.Places{
    place,ok:=roots[pid];if !ok{continue}
    site,err:=q.checkLoad(f,i,place);if err!=nil{return err}
    if seen[site.expr]||rows[pid].expr!=nil{return irUnsupported(i.Span,"duplicate actual os.Args descriptor load")}
    if !q.transaction.owner.ownsStandardImport(site.source.Type,console){return irUnsupported(i.Span,"ordinary os.Args requires an independently admitted actual fmt-to-os startup edge")}
    site.block,site.index=b.ID,j;rows[pid]=site;seen[site.expr]=true
   }
  }}
  if len(rows)!=len(roots){return fmt.Errorf("missing actual os.Args descriptor load for physical place")}
  for expr,owner:=range q.source{
   source,_:=typedIRMethodSiteSourceOwner(q.transaction.bindings,f,expr)
   if source==owner&&!seen[expr]{return irUnsupported(p.SpanNode(expr),"missing actual os.Args descriptor load for checked source")}
  }
  if len(rows)!=0{q.physical[f]=rows}
 }
 if len(q.physical)==0{return fmt.Errorf("missing actual physical os.Args observation")}
 return nil
}

// This source-only census can recognize canonical Args occurrences
// inside checker-folded expressions even when no runtime Args role is
// active. It does not authenticate process storage or emit an asset.
func typedIRProcessArgsSourceFor(s *preparedTypedIRStock,stock *types.Package)(*typedIRProcessArgs,error){
 v:=typedIRProcessArgsVariable(stock)
 if v==nil{return nil,fmt.Errorf("missing actual canonical os.Args variable")}
 q:=&typedIRProcessArgs{transaction:s,variable:v,allowed:map[*ast.Ident]bool{},source:map[ast.Expr]*Package{},folded:map[ast.Expr]typedIRProcessArgsFolded{},spans:map[IRSpan]ast.Expr{},physical:map[*IRFunction]map[IRPlaceID]typedIRProcessArgsSite{}}
 if err:=q.checkedSource();err!=nil{return nil,err}
 if len(q.source)==0&&len(q.folded)==0{return nil,nil}
 return q,nil
}

func prepareTypedIRProcessArgs(s *preparedTypedIRStock,stock,console *types.Package)(*typedIRProcessArgs,error){
 q,err:=typedIRProcessArgsSourceFor(s,stock)
 if err!=nil{return nil,err}
 if q==nil||len(q.source)==0{return nil,fmt.Errorf("missing actual evaluated checked os.Args observation")}
 q.flagObserver=s.flagBool
 if q.root,q.classes,q.proof,err=authenticateTypedIRProcessArgs(s);err!=nil{return nil,err}
 if err=q.checkedPhysical(console);err!=nil{return nil,err}
 return q,nil
}

func(q *typedIRProcessArgs) same(other *typedIRProcessArgs)bool{
 if q==nil||other==nil{return q==other}
 if q.transaction!=other.transaction||q.flagObserver!=other.flagObserver||q.internalFlag!=other.internalFlag||q.variable!=other.variable||q.root!=other.root||q.classes!=other.classes||q.proof!=other.proof||
  len(q.allowed)!=len(other.allowed)||len(q.source)!=len(other.source)||len(q.folded)!=len(other.folded)||len(q.spans)!=len(other.spans)||len(q.physical)!=len(other.physical){return false}
 for id,ok:=range q.allowed{if other.allowed[id]!=ok{return false}}
 for expr,source:=range q.source{if other.source[expr]!=source{return false}}
 for expr,folded:=range q.folded{if other.folded[expr]!=folded{return false}}
 for span,expr:=range q.spans{if other.spans[span]!=expr{return false}}
 for f,rows:=range q.physical{if len(other.physical[f])!=len(rows){return false};for place,site:=range rows{if other.physical[f][place]!=site{return false}}}
 return true
}

func(q *typedIRProcessArgs) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if q==nil{return "",false,nil}
 if e.p!=q.transaction.program||e.fn==nil||e.interfaces!=q.transaction.owner||e.interfaces.stock!=q.transaction{return "",true,fmt.Errorf("different prepared os.Args transaction")}
 for _,pid:=range i.Places{
  if pid==0||int(pid)>=len(e.fn.Places){continue}
  place:=e.fn.Places[pid]
  if !typedIRProcessArgsSymbol(e.p,place.Symbol,q.variable){continue}
  site,err:=q.checkLoad(e.fn,i,place);if err!=nil{return "",true,err}
  if old:=q.physical[e.fn][pid];e.p!=q.transaction.program||old.expr!=site.expr||old.result!=site.result||
      old.block!=e.block||old.index!=e.instructionIndex{return "",true,fmt.Errorf("different actual prepared os.Args physical load")}
  return fmt.Sprintf("%s = crate::go_process_args::process_args(&[%s]);\n",e.value(site.result),q.classes),true,nil
 }
 return "",false,nil
}
