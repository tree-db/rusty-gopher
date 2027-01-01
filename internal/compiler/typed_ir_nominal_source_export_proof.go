package compiler

import (
 "bytes"
 "fmt"
 "go/ast"
 "go/format"
 "go/parser"
 "go/token"
 "go/types"
 "reflect"
)

// Bounded nominal source/export correspondence for an explicit selected source;
// never use an export object as the actual checked source owner.
type typedIRNominalSourceObservation struct {
 Roots,Fields,Methods,Functions int
 Rows []string
}
type typedIRNominalSourcePair struct{
 left,right *types.Package
 roots map[*types.Named]*types.Named
 reverse map[*types.Named]*types.Named
 visits int
}
func (c *typedIRNominalSourcePair) typ(a,b types.Type)bool{
 c.visits++;if a==nil||b==nil||c.visits>512{return false}
 // Predeclared aliases only; the lexical side independently checks uses.
 for _,t:=range []types.Type{a,b}{if alias,ok:=t.(*types.Alias);ok&&(alias.Obj().Parent()!=types.Universe||types.Universe.Lookup(alias.Obj().Name())!=alias.Obj()){return false}}
 a,b=types.Unalias(a),types.Unalias(b)
 switch x:=a.(type){
 case *types.Basic:
  y,ok:=b.(*types.Basic);return ok&&types.Identical(x,y)&&(x.Kind()==types.Int||x.Kind()==types.Bool||x.Kind()==types.String)
 case *types.Interface:
  y,ok:=b.(*types.Interface);return ok&&x.Empty()&&y.Empty()&&x.NumMethods()==0&&y.NumMethods()==0&&x.NumEmbeddeds()==0&&y.NumEmbeddeds()==0&&types.Identical(x,y)
 case *types.Named:
  y,ok:=b.(*types.Named);return ok&&c.roots[x]==y&&c.reverse[y]==x
 case *types.Pointer:
  y,ok:=b.(*types.Pointer);if !ok{return false}
  u,ok:=x.Elem().(*types.Named);v,other:=y.Elem().(*types.Named)
  return ok&&other&&c.roots[u]==v&&c.reverse[v]==u
 }
 return false
}
func typedIRNominalSourceDirectReceiver(f *types.Func,owner *types.Package,root *types.Named)bool{
 if f==nil||f.Pkg()!=owner||f.Origin()!=f{return false}
 sig,ok:=f.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||sig.TypeParams().Len()!=0||sig.RecvTypeParams().Len()!=0||sig.Variadic(){return false}
 p,ok:=sig.Recv().Type().(*types.Pointer)
 return ok&&p.Elem()==root
}
func (c *typedIRNominalSourcePair) sig(a,b *types.Func,left,right *types.Named)bool{
 if a==nil||b==nil||a==b||a.Name()!=b.Name()||a.Exported()!=b.Exported()||
  a.Pkg()!=c.left||b.Pkg()!=c.right||a.Origin()!=a||b.Origin()!=b{return false}
 x,ok:=a.Type().(*types.Signature);y,other:=b.Type().(*types.Signature)
 if !ok||!other||x.TypeParams().Len()!=0||y.TypeParams().Len()!=0||x.RecvTypeParams().Len()!=0||y.RecvTypeParams().Len()!=0||x.Variadic()||y.Variadic(){return false}
 if left==nil||right==nil{if left!=nil||right!=nil||x.Recv()!=nil||y.Recv()!=nil{return false}}else if !typedIRNominalSourceDirectReceiver(a,c.left,left)||!typedIRNominalSourceDirectReceiver(b,c.right,right){return false}
 for _,pair:=range [][2]*types.Tuple{{x.Params(),y.Params()},{x.Results(),y.Results()}}{
  if pair[0].Len()!=pair[1].Len()||pair[0].Len()>16{return false}
  for i:=0;i<pair[0].Len();i++{if !c.typ(pair[0].At(i).Type(),pair[1].At(i).Type()){return false}}
 }
 return true
}
func typedIRNominalSourceValueAcyclic(roots map[*types.Named]*types.Named)bool{
 state:=map[*types.Named]uint8{}
 var visit func(*types.Named)bool
 visit=func(n *types.Named)bool{
  if roots[n]==nil||state[n]==1{return false}
  if state[n]==2{return true};state[n]=1
  s,ok:=n.Underlying().(*types.Struct);if !ok{return false}
  for i:=0;i<s.NumFields();i++{if value,ok:=types.Unalias(s.Field(i).Type()).(*types.Named);ok&&!visit(value){return false}}
  state[n]=2;return true
 }
 for n:=range roots{if !visit(n){return false}}
 return true
}
func typedIRNominalSourceMethodSet(root *types.Named,methods map[string]*types.Func)bool{
 if root==nil||types.NewMethodSet(root).Len()!=0{return false}
 set:=types.NewMethodSet(types.NewPointer(root));if set.Len()!=len(methods){return false}
 seen:=map[*types.Func]bool{}
 for i:=0;i<set.Len();i++{
  sel:=set.At(i);f,ok:=sel.Obj().(*types.Func)
  ptr,pok:=sel.Recv().(*types.Pointer);index:=sel.Index()
  if !ok||!pok||ptr.Elem()!=root||f==nil||methods[f.Name()]!=f||seen[f]||
   len(index)!=1||index[0]<0||index[0]>=root.NumMethods()||root.Method(index[0])!=f||sel.Kind()!=types.MethodVal{return false}
  seen[f]=true
 }
 return len(seen)==len(methods)
}
func typedIRNominalSourceCorrespondence(src,export *types.Package)(*typedIRNominalSourceObservation,error){
 fail:=func(s string)(*typedIRNominalSourceObservation,error){return nil,fmt.Errorf("nominal correspondence: %s",s)}
 if src==nil||export==nil||src==export||!src.Complete()||!export.Complete()||src.Path()!=export.Path()||src.Name()!=export.Name()||
  len(src.Imports())!=0||len(export.Imports())!=0{return fail("distinct complete zero-import source/export owners")}
 names,other:=src.Scope().Names(),export.Scope().Names()
 if len(names)==0||len(names)>64||!reflect.DeepEqual(names,other){return fail("whole package scope roster")}
 c:=&typedIRNominalSourcePair{left:src,right:export,roots:map[*types.Named]*types.Named{},reverse:map[*types.Named]*types.Named{}}
 out:=&typedIRNominalSourceObservation{}
 for _,name:=range names{
  a,b:=src.Scope().Lookup(name),export.Scope().Lookup(name)
  if a==nil||b==nil||a==b||a.Pkg()!=src||b.Pkg()!=export||a.Parent()!=src.Scope()||b.Parent()!=export.Scope()||a.Name()!=name||b.Name()!=name||a.Exported()!=b.Exported(){return fail("scope object correspondence")}
  switch x:=a.(type){
  case *types.TypeName:
   y,ok:=b.(*types.TypeName);if !ok||x.IsAlias()||y.IsAlias()||!x.Exported(){return fail("concrete nominal root")}
   l,ok:=x.Type().(*types.Named);r,other:=y.Type().(*types.Named)
   if !ok||!other||l==r||l.Obj()!=x||r.Obj()!=y||l.TypeParams().Len()!=0||r.TypeParams().Len()!=0||l.TypeArgs().Len()!=0||r.TypeArgs().Len()!=0||
    c.roots[l]!=nil||c.reverse[r]!=nil{return fail("nominal root bijection")}
   if _,ok:=l.Underlying().(*types.Struct);!ok{return fail("source concrete struct")}
   if _,ok:=r.Underlying().(*types.Struct);!ok{return fail("export concrete struct")}
   c.roots[l],c.reverse[r]=r,l
  case *types.Func:if _,ok:=b.(*types.Func);!ok||!x.Exported(){return fail("package function class")}
  default:return fail("unsupported package declaration")
  }
 }
 if len(c.roots)==0||len(c.roots)>8||!typedIRNominalSourceValueAcyclic(c.roots)||!typedIRNominalSourceValueAcyclic(c.reverse){return fail("bounded by-value acyclic graph")}
 out.Roots=len(c.roots)
 for _,name:=range names{
  a,b:=src.Scope().Lookup(name),export.Scope().Lookup(name)
  if f,ok:=a.(*types.Func);ok{if !c.sig(f,b.(*types.Func),nil,nil){return fail("package function signature")};out.Functions++;continue}
  l:=a.Type().(*types.Named);r:=c.roots[l];x,y:=l.Underlying().(*types.Struct),r.Underlying().(*types.Struct)
  if x.NumFields()==0||x.NumFields()>16||x.NumFields()!=y.NumFields(){return fail("field count")}
  for i:=0;i<x.NumFields();i++{
   u,v:=x.Field(i),y.Field(i)
   if u==nil||v==nil||u==v||u.Name()!=v.Name()||u.Name()=="_"||u.Pkg()!=src||v.Pkg()!=export||u.Exported()!=v.Exported()||
    u.Embedded()||v.Embedded()||x.Tag(i)!=""||y.Tag(i)!=""||!c.typ(u.Type(),v.Type()){return fail("field ordinal/owner/type")}
   out.Fields++
  }
  if l.NumMethods()!=r.NumMethods()||l.NumMethods()>64{return fail("declared method count")}
  left,right:=map[string]*types.Func{},map[string]*types.Func{}
  for i:=0;i<l.NumMethods();i++{u,v:=l.Method(i),r.Method(i);if u==nil||v==nil||left[u.Name()]!=nil||right[v.Name()]!=nil{return fail("duplicate method")};left[u.Name()]=u;right[v.Name()]=v}
  for _,f:=range left{if !c.sig(f,right[f.Name()],l,r){return fail("direct concrete method signature")};out.Methods++}
  if !typedIRNominalSourceMethodSet(l,left)||!typedIRNominalSourceMethodSet(r,right){return fail("direct method set correspondence")}
 }
 return out,nil
}

func typedIRNominalSourceCheck(raw []byte,path,filename string,sizes types.Sizes,language string)(*token.FileSet,*ast.File,*types.Package,*types.Info,error){
 fs:=token.NewFileSet();f,err:=parser.ParseFile(fs,filename,raw,parser.ParseComments|parser.SkipObjectResolution)
 if err!=nil{return nil,nil,nil,nil,err}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Scopes:map[ast.Node]*types.Scope{},Selections:map[*ast.SelectorExpr]*types.Selection{},Instances:map[*ast.Ident]types.Instance{}}
 if len(f.Imports)!=0{return nil,nil,nil,nil,fmt.Errorf("nominal checker only zero imports")}
 cfg:=types.Config{Sizes:sizes,GoVersion:language};pkg,err:=cfg.Check(path,fs,[]*ast.File{f},info)
 return fs,f,pkg,info,err
}
func typedIRNominalSourceLexicalType(info *types.Info,pkg *types.Package,e ast.Expr,want types.Type)bool{
 if e==nil||want==nil{return false}
 tv,ok:=info.Types[e];if !ok||!tv.IsType()||tv.Type==nil||!types.Identical(tv.Type,want){return false}
 switch x:=e.(type){
 case *ast.Ident:
  obj,ok:=info.Uses[x].(*types.TypeName);if !ok||obj==nil||obj.Name()!=x.Name||!types.Identical(obj.Type(),want){return false}
  if obj.Pkg()==pkg{return pkg.Scope().Lookup(x.Name)==obj&&!obj.IsAlias()}
  return obj.Parent()==types.Universe&&types.Universe.Lookup(x.Name)==obj&&(x.Name=="int"||x.Name=="bool"||x.Name=="string"||x.Name=="any")
 case *ast.StarExpr:
  ptr,ok:=types.Unalias(want).(*types.Pointer);return ok&&typedIRNominalSourceLexicalType(info,pkg,x.X,ptr.Elem())
 }
 return false
}
func typedIRNominalSourceTuple(info *types.Info,pkg *types.Package,fields *ast.FieldList,tuple *types.Tuple,offset func(token.Pos)int)([]string,error){
 rows:=[]string{};ordinal:=0
 if fields==nil{if tuple.Len()==0{return rows,nil};return nil,fmt.Errorf("missing tuple syntax")}
 for _,field:=range fields.List{
  names:=field.Names
  if len(names)==0{names=[]*ast.Ident{nil}}
  for _,name:=range names{
   if ordinal>=tuple.Len(){return nil,fmt.Errorf("tuple roster")}
   v:=tuple.At(ordinal);if v==nil||!typedIRNominalSourceLexicalType(info,pkg,field.Type,v.Type()){return nil,fmt.Errorf("tuple checked type")}
   n:="";pos:=-1
   if name!=nil{n=name.Name;pos=offset(name.Pos());if info.Defs[name]!=v||v.Name()!=n||v.Pos()!=name.Pos()||v.Pkg()!=pkg{return nil,fmt.Errorf("tuple declaration identity")}}else if v.Name()!=""{return nil,fmt.Errorf("unnamed tuple mismatch")}
   rows=append(rows,fmt.Sprintf("%d:%s:%d:%d:%d:%s",ordinal,n,pos,offset(field.Type.Pos()),offset(field.Type.End()),types.TypeString(v.Type(),func(p *types.Package)string{return p.Path()})))
   ordinal++
  }
 }
 if ordinal!=tuple.Len(){return nil,fmt.Errorf("incomplete tuple roster")};return rows,nil
}
func typedIRNominalSourceLedger(fs *token.FileSet,file *ast.File,pkg *types.Package,info *types.Info)([]string,error){
 fail:=func(s string)([]string,error){return nil,fmt.Errorf("nominal source ledger: %s",s)}
 if fs==nil||file==nil||pkg==nil||!pkg.Complete()||info==nil||len(info.InitOrder)!=0||len(file.Imports)!=0||len(pkg.Imports())!=0||file.Name==nil||file.Name.Name!=pkg.Name(){return fail("complete source/no startup")}
 offset:=func(pos token.Pos)int{return fs.PositionFor(pos,false).Offset}
 rows:=[]string{};scopeSeen:=map[types.Object]bool{};methodSeen:=map[*types.Func]bool{}
 for _,decl:=range file.Decls{
  switch x:=decl.(type){
  case *ast.GenDecl:
   if x.Tok!=token.TYPE{return fail("non-type declaration")}
   for _,sp:=range x.Specs{
    ts,ok:=sp.(*ast.TypeSpec);if !ok||ts.Assign.IsValid()||ts.TypeParams!=nil{return fail("type syntax")}
    obj,ok:=info.Defs[ts.Name].(*types.TypeName);if !ok||obj==nil||obj.IsAlias()||obj.Pos()!=ts.Name.Pos()||obj.Name()!=ts.Name.Name||obj.Pkg()!=pkg||pkg.Scope().Lookup(ts.Name.Name)!=obj||scopeSeen[obj]{return fail("type declaration identity")}
    n,ok:=obj.Type().(*types.Named);st,sok:=ts.Type.(*ast.StructType);tv,has:=info.Types[ts.Type]
    if !ok||!sok||n.Obj()!=obj||!has||!tv.IsType()||!types.Identical(tv.Type,n.Underlying()){return fail("typed struct declaration")}
    shape,ok:=n.Underlying().(*types.Struct);if !ok{return fail("struct type")}
    scopeSeen[obj]=true;rows=append(rows,fmt.Sprintf("type:%s:%d:%d",obj.Name(),offset(ts.Pos()),offset(ts.End())))
    ordinal:=0
    for _,field:=range st.Fields.List{
     if field==nil||field.Tag!=nil||len(field.Names)==0{return fail("field declaration shape")}
     for _,name:=range field.Names{
      if ordinal>=shape.NumFields(){return fail("field declaration roster")}
      v:=shape.Field(ordinal)
      if v==nil||info.Defs[name]!=v||v.Pos()!=name.Pos()||v.Name()!=name.Name||v.Pkg()!=pkg||!typedIRNominalSourceLexicalType(info,pkg,field.Type,v.Type()){return fail("field checked identity")}
      rows=append(rows,fmt.Sprintf("field:%s:%d:%s:%d:%d:%d:%s",obj.Name(),ordinal,name.Name,offset(name.Pos()),offset(field.Type.Pos()),offset(field.Type.End()),types.TypeString(v.Type(),func(p *types.Package)string{return p.Path()})));ordinal++
     }
    }
    if ordinal!=shape.NumFields(){return fail("incomplete field roster")}
   }
  case *ast.FuncDecl:
   if x.Body==nil||x.Name==nil||x.Name.Name=="init"||x.Type==nil||x.Type.TypeParams!=nil{return fail("ordinary source body")}
   f,ok:=info.Defs[x.Name].(*types.Func);if !ok||f==nil||f.Pkg()!=pkg||f.Origin()!=f||f.Pos()!=x.Name.Pos()||f.Name()!=x.Name.Name{return fail("function declaration identity")}
   sig,ok:=f.Type().(*types.Signature);if !ok{return fail("function signature")}
   key:=f.Name()
   if x.Recv==nil{
    if sig.Recv()!=nil||pkg.Scope().Lookup(x.Name.Name)!=f||scopeSeen[f]{return fail("receiverless scope")}
    scopeSeen[f]=true
   }else{
    if len(x.Recv.List)!=1||sig.Recv()==nil||methodSeen[f]{return fail("receiver roster")}
    field:=x.Recv.List[0]
    if field==nil||len(field.Names)!=1||!typedIRNominalSourceLexicalType(info,pkg,field.Type,sig.Recv().Type()){return fail("receiver checked type")}
    recv:=field.Names[0];if info.Defs[recv]!=sig.Recv()||sig.Recv().Name()!=recv.Name||sig.Recv().Pos()!=recv.Pos(){return fail("receiver declaration identity")}
    ptr,ok:=sig.Recv().Type().(*types.Pointer);if !ok{return fail("pointer receiver")}
    n,ok:=ptr.Elem().(*types.Named);if !ok||n.Obj().Pkg()!=pkg||pkg.Scope().Lookup(n.Obj().Name())!=n.Obj(){return fail("receiver nominal root")}
    count:=0;for i:=0;i<n.NumMethods();i++{if n.Method(i)==f{count++}}
    if count!=1{return fail("direct declared method identity")}
    key=n.Obj().Name()+"."+key;methodSeen[f]=true
    rows=append(rows,fmt.Sprintf("receiver:%s:%s:%d:%d:%d",key,recv.Name,offset(recv.Pos()),offset(field.Type.Pos()),offset(field.Type.End())))
   }
   rows=append(rows,fmt.Sprintf("func:%s:%d:%d",key,offset(x.Name.Pos()),offset(x.End())))
   for _,part:=range []struct{name string;fields *ast.FieldList;tuple *types.Tuple}{{"param",x.Type.Params,sig.Params()},{"result",x.Type.Results,sig.Results()}}{
    r,err:=typedIRNominalSourceTuple(info,pkg,part.fields,part.tuple,offset);if err!=nil{return nil,err}
    for _,row:=range r{rows=append(rows,key+":"+part.name+":"+row)}
   }
  default:return fail("unexpected source declaration")
  }
 }
 for _,name:=range pkg.Scope().Names(){
  obj:=pkg.Scope().Lookup(name);if !scopeSeen[obj]{return fail("missing source scope declaration")}
  if t,ok:=obj.(*types.TypeName);ok{n,ok:=t.Type().(*types.Named);if !ok{return fail("root identity")};for i:=0;i<n.NumMethods();i++{if !methodSeen[n.Method(i)]{return fail("missing source method declaration")}}}
 }
 return rows,nil
}

// Rejoin current checked lexical metadata to an independently parsed/checked
// copy of exactly the same physical source. This is not full body metadata
// or runtime admission; ordinary compiler verification still required.
func typedIRNominalSourceCertificate(raw []byte,fs *token.FileSet,file *ast.File,src,export *types.Package,info *types.Info,sizes types.Sizes,language string)(*typedIRNominalSourceObservation,error){
 if fs==nil||file==nil||src==nil||sizes==nil||len(raw)==0||len(raw)>64*1024{return nil,fmt.Errorf("missing bounded nominal source")}
 physical:=fs.File(file.Pos());count:=0;fs.Iterate(func(*token.File)bool{count++;return true})
 if physical==nil||physical.Size()!=len(raw)||count!=1{return nil,fmt.Errorf("nominal source physical extent")}
 return typedIRNominalSourceCertificateInFile(raw,fs,file,src,export,info,sizes,language,physical)
}
func typedIRNominalSourceCertificateInFile(raw []byte,fs *token.FileSet,file *ast.File,src,export *types.Package,info *types.Info,sizes types.Sizes,language string,physical *token.File)(*typedIRNominalSourceObservation,error){
 if fs==nil||file==nil||src==nil||sizes==nil||len(raw)==0||len(raw)>64*1024||physical==nil||fs.File(file.Pos())!=physical||physical.Size()!=len(raw){return nil,fmt.Errorf("nominal source designated physical extent")}
 positionsOK:=true;ast.Inspect(file,func(n ast.Node)bool{if n!=nil&&(fs.File(n.Pos())!=physical||fs.File(n.End())!=physical||n.End()<n.Pos()){positionsOK=false};return true})
 if !positionsOK{return nil,fmt.Errorf("nominal source node extent")}
 for _,group:=range file.Comments{for _,comment:=range group.List{if bytes.HasPrefix([]byte(comment.Text),[]byte("//go:"))||bytes.HasPrefix([]byte(comment.Text),[]byte("//line "))||bytes.HasPrefix([]byte(comment.Text),[]byte("/*line ")){return nil,fmt.Errorf("nominal source directive")}}}
 out,err:=typedIRNominalSourceCorrespondence(src,export);if err!=nil{return nil,err}
 freshFS,freshFile,fresh,freshInfo,err:=typedIRNominalSourceCheck(raw,src.Path(),physical.Name(),sizes,language)
 if err!=nil{return nil,fmt.Errorf("fresh nominal checker: %w",err)}
 var a,b bytes.Buffer
 if format.Node(&a,fs,file)!=nil||format.Node(&b,freshFS,freshFile)!=nil||!bytes.Equal(a.Bytes(),b.Bytes()){return nil,fmt.Errorf("nominal fresh source AST")}
 if _,err=typedIRNominalSourceCorrespondence(src,fresh);err!=nil{return nil,err}
 live,err:=typedIRNominalSourceLedger(fs,file,src,info);if err!=nil{return nil,err}
 other,err:=typedIRNominalSourceLedger(freshFS,freshFile,fresh,freshInfo);if err!=nil{return nil,err}
 if !reflect.DeepEqual(live,other){return nil,fmt.Errorf("nominal fresh lexical ledger mismatch")}
 out.Rows=live;return out,nil
}
