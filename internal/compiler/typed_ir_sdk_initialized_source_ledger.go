package compiler

// Complete independent checked source occurrence ledger for an explicitly
// selected no-import initialized source owner. No evaluator or emitter.
import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/format"
 "go/parser"
 "go/token"
 "go/types"
 "reflect"
 "sort"
 "strings"
)

// A source ledger is a parser-owned occurrence ledger, not a census of
// implementation-generated go/types AST keys. Freeze the exact parser
// traversal before checking; then project the selected package's live
// Types map onto those source pointers before its checked owner publishes.
// Retain detached records only inside this private diagnostic projection.
// No ordinary consumer can retrieve them through the package's Info.Types.
type typedIRSDKInitProjection struct {
 ordered []ast.Node
 owned map[ast.Node]bool
 info *types.Info
 detached map[ast.Expr]types.TypeAndValue
}
func typedIRSDKInitParserProjection(files []*ast.File)(*typedIRSDKInitProjection,error){
 p:=&typedIRSDKInitProjection{owned:map[ast.Node]bool{}}
 bad:=false
 for _,f:=range files{
  if f==nil{return nil,fmt.Errorf("missing parser-owned source file")}
  ast.Inspect(f,func(x ast.Node)bool{
   if x==nil{return true}
   if p.owned[x]||len(p.ordered)>=1_000_000{bad=true;return false}
   p.owned[x]=true;p.ordered=append(p.ordered,x);return true
  })
 }
 if bad||len(p.ordered)==0{return nil,fmt.Errorf("invalid parser-owned source traversal")}
 return p,nil
}
func(p *typedIRSDKInitProjection) sameParser(files []*ast.File)bool{
 if p==nil{return false}
 live,e:=typedIRSDKInitParserProjection(files)
 if e!=nil||len(live.ordered)!=len(p.ordered)||len(live.owned)!=len(p.owned){return false}
 for i,x:=range live.ordered{if p.ordered[i]!=x||!p.owned[x]{return false}}
 return true
}
func(p *typedIRSDKInitProjection) project(files []*ast.File,info *types.Info)error{
 if p==nil||p.info!=nil||p.detached!=nil||info==nil||info.Types==nil||!p.sameParser(files)||len(info.Types)>2_000_000{return fmt.Errorf("different parser/checker source projection")}
 source:=make(map[ast.Expr]types.TypeAndValue)
 detached:=make(map[ast.Expr]types.TypeAndValue)
 for x,tv:=range info.Types{
  if x==nil||reflect.ValueOf(x).Kind()!=reflect.Ptr||reflect.ValueOf(x).IsNil(){return fmt.Errorf("invalid checked Types key")}
  if p.owned[x]{source[x]=tv}else{detached[x]=tv}
 }
 // Replace only this private source owner's Types map. Other info maps,
 // checked objects, and the independently checked export are unchanged.
 p.info,p.detached=info,detached
 info.Types=source
 return nil
}
func(p *typedIRSDKInitProjection) check(files []*ast.File,info *types.Info)error{
 if p==nil||p.info!=info||info==nil||info.Types==nil||p.detached==nil||
    !p.sameParser(files)||len(info.Types)+len(p.detached)>2_000_000{return fmt.Errorf("different live parser source projection")}
 for x:=range info.Types{if !p.owned[x]{return fmt.Errorf("detached checked metadata used as owned source")}}
 // Diagnostic-only receipt: no detached TypeAndValue is dereferenced or
 // used for a source object, initializer, type ID, or emitter admission.
 for x:=range p.detached{if p.owned[x]{return fmt.Errorf("different detached checker metadata partition")}}
 return nil
}
type typedIRSDKInitCheck struct { fs *token.FileSet; files []*ast.File; pkg *types.Package; info *types.Info; projection *typedIRSDKInitProjection }
type typedIRSDKInitLedger struct { Rows []string; Actions, Globals, Nodes, Detached int }
func typedIRSDKInitChecker(path,lang string,names []string,raw map[string][]byte)(typedIRSDKInitCheck,error){
 c:=typedIRSDKInitCheck{fs:token.NewFileSet()}
 seen:=map[string]bool{}
 for _,name:=range names{
  if name==""||seen[name]||len(raw[name])==0{return c,fmt.Errorf("duplicate or missing source")}
  seen[name]=true
  f,e:=parser.ParseFile(c.fs,name,raw[name],parser.ParseComments|parser.SkipObjectResolution);if e!=nil{return c,e};c.files=append(c.files,f)
 }
 projection,e:=typedIRSDKInitParserProjection(c.files);if e!=nil{return c,e};c.projection=projection
 c.info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
 cfg:=types.Config{GoVersion:lang,Sizes:types.SizesFor("gc","amd64")}
 c.pkg,e=cfg.Check(path,c.fs,c.files,c.info);if e!=nil{return c,e}
 e=c.projection.project(c.files,c.info);return c,e
}
type typedIRSDKInitNormalizer struct {
 c typedIRSDKInitCheck
 nodes map[ast.Node]string
 objects map[string]types.Object
 scopes map[*types.Scope]string
 rows []string
 err error
 active map[types.Type]bool
}
func (n *typedIRSDKInitNormalizer) bad(s string) string {if n.err==nil{n.err=fmt.Errorf("generic checked ledger: %s",s)};return "!invalid"}
func (n *typedIRSDKInitNormalizer) pos(p token.Pos)string{
 if p==token.NoPos{return "-"}
 f:=n.c.fs.File(p);if f==nil{return n.bad("position outside current token files")}
 return fmt.Sprintf("%q:%d",f.Name(),f.Offset(p))
}
func (n *typedIRSDKInitNormalizer) node(x ast.Node)string{if x==nil{return n.bad("nil AST occurrence")};k:=n.nodes[x];if k==""{return n.bad("detached AST occurrence")};return k}
func typedIRSDKInitObjectLive(o types.Object)bool{return o!=nil&&reflect.ValueOf(o).Kind()==reflect.Ptr&&!reflect.ValueOf(o).IsNil()}
func (n *typedIRSDKInitNormalizer) obj(o types.Object)string{
 if o==nil{return "-"}
 if !typedIRSDKInitObjectLive(o){return n.bad("typed nil checked object")}
 if o.Pkg()==nil{
  if types.Universe.Lookup(o.Name())==o{return fmt.Sprintf("universe:%T:%q",o,o.Name())}
  // Some signature/field objects are unnamed and not package-owned.
  if o.Pos()==token.NoPos{return n.bad("unanchored non-universe object")}
 }else if o.Pkg()!=n.c.pkg{return n.bad("foreign or copied package object")}
 k:=fmt.Sprintf("%T:%q:%s",o,o.Name(),n.pos(o.Pos()))
 if seen:=n.objects[k];seen!=nil&&seen!=o{return n.bad("same occurrence distinct checked object")}
 n.objects[k]=o;return k
}
func (n *typedIRSDKInitNormalizer) scope(s *types.Scope) string{
 if s==nil{return "-"};if s==types.Universe{return "universe"};if k:=n.scopes[s];k!=""{return k};return n.bad("unrostered checked scope")
}
func (n *typedIRSDKInitNormalizer) tuple(t *types.Tuple)string{
 if t==nil{return "[]"}
 a:=[]string{};for i:=0;i<t.Len();i++{a=append(a,n.typ(t.At(i).Type()))};return fmt.Sprintf("%q",a)
}
func (n *typedIRSDKInitNormalizer) args(t *types.TypeList)string{
 a:=[]string{};if t!=nil{for i:=0;i<t.Len();i++{a=append(a,n.typ(t.At(i)))}};return fmt.Sprintf("%q",a)
}
func (n *typedIRSDKInitNormalizer) params(t *types.TypeParamList)string{
 a:=[]string{};if t!=nil{for i:=0;i<t.Len();i++{p:=t.At(i);a=append(a,n.obj(p.Obj())+":"+n.typ(p.Constraint()))}};return fmt.Sprintf("%q",a)
}
func (n *typedIRSDKInitNormalizer) typ(t types.Type)string{
 if t==nil{return "-"};if reflect.ValueOf(t).Kind()!=reflect.Ptr||reflect.ValueOf(t).IsNil(){return n.bad("typed nil or unknown checked type")}
 // Named/alias/parameter nodes are declaration-anchor references, not
 // recursive structural equality; definitions are recorded from live objects.
 switch x:=t.(type){
 case *types.Named:return "named("+n.obj(x.Origin().Obj())+","+n.args(x.TypeArgs())+")"
 case *types.Alias:return "alias("+n.obj(x.Origin().Obj())+","+n.args(x.TypeArgs())+")"
 case *types.TypeParam:return "parameter("+n.obj(x.Obj())+")"
 }
 if n.active[t]{return n.bad("unanchored recursive underlying type")};n.active[t]=true;defer delete(n.active,t)
 switch x:=t.(type){
 case *types.Basic:return fmt.Sprintf("basic(%d)",x.Kind())
 case *types.Pointer:return "pointer("+n.typ(x.Elem())+")"
 case *types.Slice:return "slice("+n.typ(x.Elem())+")"
 case *types.Array:return fmt.Sprintf("array(%d,%s)",x.Len(),n.typ(x.Elem()))
 case *types.Map:return "map("+n.typ(x.Key())+","+n.typ(x.Elem())+")"
 case *types.Chan:return fmt.Sprintf("chan(%d,%s)",x.Dir(),n.typ(x.Elem()))
 case *types.Tuple:return "tuple("+n.tuple(x)+")"
 case *types.Struct:
  a:=[]string{};for i:=0;i<x.NumFields();i++{f:=x.Field(i);a=append(a,fmt.Sprintf("%d:%s:%t:%q:%s",i,n.obj(f),f.Embedded(),x.Tag(i),n.typ(f.Type())))};return fmt.Sprintf("struct(%q)",a)
 case *types.Signature:
  recv:="-";if x.Recv()!=nil{recv=n.typ(x.Recv().Type())}
  return fmt.Sprintf("signature(%s,%s,%s,%t,%s,%s)",recv,n.params(x.RecvTypeParams()),n.params(x.TypeParams()),x.Variadic(),n.tuple(x.Params()),n.tuple(x.Results()))
 case *types.Interface:
  a:=[]string{};for i:=0;i<x.NumExplicitMethods();i++{f:=x.ExplicitMethod(i);a=append(a,n.obj(f)+":"+n.typ(f.Type()))};for i:=0;i<x.NumEmbeddeds();i++{a=append(a,"embedded:"+n.typ(x.EmbeddedType(i)))};return fmt.Sprintf("interface(%t,%t,%q)",x.IsComparable(),x.IsMethodSet(),a)
 case *types.Union:
  a:=[]string{};for i:=0;i<x.Len();i++{term:=x.Term(i);a=append(a,fmt.Sprintf("%t:%s",term.Tilde(),n.typ(term.Type())))};return fmt.Sprintf("union(%q)",a)
 default:return n.bad(fmt.Sprintf("unknown checked type %T",t))
 }
}
func (n *typedIRSDKInitNormalizer) row(a ...string){
 if len(n.rows)>=2_000_000{n.bad("bounded source ledger rows exceeded");return}
 n.rows=append(n.rows,fmt.Sprintf("%q",a))
}
func typedIRSDKInitNormalize(c typedIRSDKInitCheck,names []string,raw map[string][]byte)(*typedIRSDKInitLedger,error){
 if c.fs==nil||c.pkg==nil||!c.pkg.Complete()||c.info==nil||len(c.files)!=len(names)||len(raw)!=len(names)||len(c.pkg.Imports())!=0{return nil,fmt.Errorf("source-only no-import checked envelope")}
 if e:=c.projection.check(c.files,c.info);e!=nil{return nil,e}
 n:=&typedIRSDKInitNormalizer{c:c,nodes:map[ast.Node]string{},objects:map[string]types.Object{},scopes:map[*types.Scope]string{c.pkg.Scope():"package"},active:map[types.Type]bool{}}
 seen:=map[string]bool{}
 for i,f:=range c.files{
  name:=names[i];if f==nil||seen[name]||len(raw[name])==0{return nil,fmt.Errorf("source roster")};seen[name]=true
  tf:=c.fs.File(f.Pos());if tf==nil||tf.Name()!=name||tf.Size()!=len(raw[name]){return nil,fmt.Errorf("source physical token extent")}
  for _,g:=range f.Comments{for _,z:=range g.List{if strings.HasPrefix(z.Text,"//go:")||strings.HasPrefix(z.Text,"//line ")||strings.HasPrefix(z.Text,"/*line ")||strings.HasPrefix(z.Text,"// +build"){return nil,fmt.Errorf("source directive outside receipt")}}}
  ordinal:=0
  ast.Inspect(f,func(x ast.Node)bool{if x==nil{return true};if len(n.nodes)>=1_000_000{n.bad("bounded source AST nodes exceeded");return false};if c.fs.File(x.Pos())!=tf||c.fs.File(x.End())!=tf||x.End()<x.Pos(){n.bad("AST physical extent");return false};if n.nodes[x]!=""{n.bad("duplicate AST occurrence");return false};k:=fmt.Sprintf("%q:%d:%T:%s:%s",name,ordinal,x,n.pos(x.Pos()),n.pos(x.End()));ordinal++;n.nodes[x]=k;n.row("node",k);return true})
  var b bytes.Buffer;if e:=format.Node(&b,c.fs,f);e!=nil{return nil,e};n.row("file",name,fmt.Sprintf("%x",sha256.Sum256(raw[name])),b.String())
 }
 for node,scope:=range c.info.Scopes{if scope==nil{return nil,fmt.Errorf("nil lexical scope")};k:=n.node(node);if old:=n.scopes[scope];old!=""&&old!=k{return nil,fmt.Errorf("duplicate lexical scope occurrence")};n.scopes[scope]=k}
 for scope,k:=range n.scopes{
  n.row("scope",k,n.scope(scope.Parent()),n.pos(scope.Pos()),n.pos(scope.End()))
  for _,name:=range scope.Names(){o:=scope.Lookup(name);if !typedIRSDKInitObjectLive(o)||o.Parent()!=scope||o.Name()!=name{return nil,fmt.Errorf("scope object identity")};n.row("scope-member",k,name,n.obj(o))}
 }
 globals:=0;for _,name:=range c.pkg.Scope().Names(){if _,ok:=c.pkg.Scope().Lookup(name).(*types.Var);ok{globals++}}
 for id,o:=range c.info.Defs{
  if id==nil||o!=nil&&(!typedIRSDKInitObjectLive(o)||o.Name()!=id.Name||o.Pos()!=id.Pos()){return nil,fmt.Errorf("definition lexical object identity")}
  n.row("def",n.node(id),id.Name,n.obj(o))
 }
 for id,o:=range c.info.Uses{
  if id==nil||!typedIRSDKInitObjectLive(o)||o.Name()!=id.Name{return nil,fmt.Errorf("use lexical object identity")}
  n.row("use",n.node(id),id.Name,n.obj(o))
 }
 for x,o:=range c.info.Implicits{n.row("implicit",n.node(x),n.obj(o))}
 for x,tv:=range c.info.Types{
  value:="-";if tv.Value!=nil{value=fmt.Sprintf("%d:%s",tv.Value.Kind(),tv.Value.ExactString())}
  typeRow:=""
  if tup,ok:=tv.Type.(*types.Tuple);ok&&tup==nil&&tv.IsVoid(){typeRow="actual-void-empty-tuple"}else{typeRow=n.typ(tv.Type)}
  n.row("type",n.node(x),typeRow,value,fmt.Sprintf("%t:%t:%t:%t:%t:%t:%t:%t",tv.IsVoid(),tv.IsType(),tv.IsBuiltin(),tv.IsValue(),tv.IsNil(),tv.Addressable(),tv.Assignable(),tv.HasOk()))
 }
 for x,s:=range c.info.Selections{if s==nil{return nil,fmt.Errorf("nil selection")};n.row("selection",n.node(x),n.obj(s.Obj()),n.typ(s.Recv()),n.typ(s.Type()),fmt.Sprintf("%d:%v:%t",s.Kind(),s.Index(),s.Indirect()))}
 for x,s:=range c.info.Instances{n.row("instance",n.node(x),n.typ(s.Type),n.args(s.TypeArgs))}
 for f,v:=range c.info.FileVersions{n.row("file-version",n.node(f),v)}
 for i,a:=range c.info.InitOrder{
  if a==nil||a.Rhs==nil||len(a.Lhs)==0{return nil,fmt.Errorf("invalid actual InitOrder")}
  lhs:=[]string{};for _,v:=range a.Lhs{if v==nil||v.Parent()!=c.pkg.Scope()||c.pkg.Scope().Lookup(v.Name())!=v{return nil,fmt.Errorf("current InitOrder global object")};lhs=append(lhs,n.obj(v))}
  n.row("init",fmt.Sprint(i),fmt.Sprintf("%q",lhs),n.node(a.Rhs))
 }
 // Registry may grow while recording underlying/method/type edges. Work
 // to a fixed point; identities are retained, not keyed by type spelling.
 done:=map[string]bool{}
 for {
  if n.err!=nil{return nil,n.err}
  keys:=[]string{};for k:=range n.objects{if !done[k]{keys=append(keys,k)}};if len(keys)==0{break};sort.Strings(keys)
  for _,k:=range keys{
   done[k]=true;o:=n.objects[k];if o.Name()!="_"&&o.Parent()!=nil&&o.Parent().Lookup(o.Name())!=o{return nil,fmt.Errorf("object scope freshness %s",k)}
   n.row("object",k,n.scope(o.Parent()),n.typ(o.Type()),fmt.Sprint(o.Exported()))
   switch x:=o.(type){
   case *types.Const:if x.Val()==nil{return nil,fmt.Errorf("missing actual constant value")};n.row("constant",k,fmt.Sprintf("%d:%s",x.Val().Kind(),x.Val().ExactString()))
   case *types.TypeName:
    switch t:=x.Type().(type){
    case *types.Named:
     if t.Obj()!=x{return nil,fmt.Errorf("named object mismatch")}
     n.row("named-definition",k,n.typ(t.Underlying()),n.params(t.TypeParams()))
     for i:=0;i<t.NumMethods();i++{m:=t.Method(i);n.row("method",k,fmt.Sprint(i),n.obj(m),n.typ(m.Type()))}
    case *types.Alias:if t.Obj()!=x{return nil,fmt.Errorf("alias object mismatch")};n.row("alias-definition",k,n.typ(t.Rhs()),n.params(t.TypeParams()))
    case *types.TypeParam:if t.Obj()!=x{return nil,fmt.Errorf("parameter object mismatch")};n.row("parameter-definition",k,n.typ(t.Constraint()))
    }
   }
  }
 }
 if n.err!=nil{return nil,n.err};sort.Strings(n.rows)
 return &typedIRSDKInitLedger{Rows:n.rows,Actions:len(c.info.InitOrder),Globals:globals,Nodes:len(n.nodes),Detached:len(c.projection.detached)},nil
}
func typedIRSDKInitProof(path,lang string,names []string,raw map[string][]byte,c typedIRSDKInitCheck)(*typedIRSDKInitLedger,error){
 if c.pkg==nil||c.pkg.Path()!=path{return nil,fmt.Errorf("current source package")}
 fresh,e:=typedIRSDKInitChecker(path,lang,names,raw);if e!=nil{return nil,e}
 if fresh.pkg==c.pkg{return nil,fmt.Errorf("not independent checker")}
 a,e:=typedIRSDKInitNormalize(c,names,raw);if e!=nil{return nil,e}
 b,e:=typedIRSDKInitNormalize(fresh,names,raw);if e!=nil{return nil,e}
 if !reflect.DeepEqual(a,b){return nil,fmt.Errorf("independent complete checked ledger mismatch")}
 return a,nil
}
func typedIRSDKInitDigest(r *typedIRSDKInitLedger)string{b,e:=json.Marshal(r.Rows);if e!=nil{panic(e)};return fmt.Sprintf("%x",sha256.Sum256(b))}

