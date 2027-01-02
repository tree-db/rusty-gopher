package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Private prospective source custody for the canonical mutable flag.Usage
// variable. This never admits a provider or renderer. Separate from Func
// call provenance: a variable use is not a function declaration.
type typedIRStockOriginalUsageOccurrence struct {
 file *ast.File
 owner ast.Decl
 ownerIndex int
 identifier *ast.Ident
 selector *ast.SelectorExpr
 qualifier *ast.Ident
 qualifierObject *types.PkgName
 parent ast.Node
 assignment *ast.AssignStmt
 call *ast.CallExpr
 rhs *ast.Ident
 target *types.Func
 named typedIRStockOriginalNamedArgument
 lexical []typedIRStockOriginalLexical
 nodes []typedIRStockOriginalCheckedNode
}
type typedIRStockOriginalUsageReceipt struct {
 self *typedIRStockOriginalUsageReceipt
 source *Package
 checked *types.Package
 info *types.Info
 canonical *types.Package
 variable *types.Var
 files []*ast.File
 owners map[ast.Decl][]typedIRStockOriginalCheckedNode
 occurrences []typedIRStockOriginalUsageOccurrence
 initOrder []typedIRStockOriginalInitRow
}

func typedIRStockOriginalZeroSignature(t types.Type)bool{
 sig,ok:=t.(*types.Signature)
 return ok&&sig!=nil&&sig.Recv()==nil&&sig.TypeParams().Len()==0&&sig.RecvTypeParams().Len()==0&&!sig.Variadic()&&sig.Params().Len()==0&&sig.Results().Len()==0
}

func typedIRCaptureStockOriginalUsage(source *Package,checked *types.Package)(result *typedIRStockOriginalUsageReceipt,validResult bool){
 defer func(){if recover()!=nil{result=nil;validResult=false}}()
 if source==nil||source.Info==nil||checked==nil{return nil,false}
 var canonical *types.Package
 for _,dep:=range checked.Imports(){if dep!=nil&&dep.Path()=="flag"{if canonical!=nil{return nil,false};canonical=dep}}
 if canonical==nil||!canonical.Complete(){return nil,false}
 variable,_:=canonical.Scope().Lookup("Usage").(*types.Var)
 if variable==nil||variable.Pkg()!=canonical||variable.Name()!="Usage"||variable.Parent()!=canonical.Scope()||!typedIRStockOriginalZeroSignature(variable.Type()){return nil,false}
 result=&typedIRStockOriginalUsageReceipt{source:source,checked:checked,info:source.Info,canonical:canonical,variable:variable,files:append([]*ast.File(nil),source.Files...),owners:map[ast.Decl][]typedIRStockOriginalCheckedNode{}}
 result.self=result
 var valid bool
 result.initOrder,valid=typedIRStockOriginalInitOrder(source,checked);if !valid{return nil,false}
 seen:=map[*ast.Ident]bool{}
 for _,file:=range source.Files{
  if file==nil{return nil,false}
  for ownerIndex,owner:=range file.Decls{
   if !typedIRStockOriginalPresent(owner){return nil,false}
   var stack []ast.Node
   ast.Inspect(owner,func(n ast.Node)bool{
    if n==nil{if len(stack)==0{valid=false;return false};stack=stack[:len(stack)-1];return true}
    if !valid{return false}
    var parent,grandparent ast.Node
    if len(stack)>0{parent=stack[len(stack)-1]}
    if len(stack)>1{grandparent=stack[len(stack)-2]}
    stack=append(stack,n)
    id,ok:=n.(*ast.Ident)
    if !ok||source.Info.Uses[id]!=variable{return true}
    if id==nil||seen[id]{valid=false;return false};seen[id]=true
    r:=typedIRStockOriginalUsageOccurrence{file:file,owner:owner,ownerIndex:ownerIndex,identifier:id,parent:parent}
    var okNodes bool
    if _,has:=result.owners[owner];!has{result.owners[owner],okNodes=typedIRStockOriginalCheckedSubtree(source.Info,owner);if !okNodes{valid=false;return false}}
    sel,isSelect:=parent.(*ast.SelectorExpr)
    if isSelect&&sel!=nil&&sel.Sel==id{
     r.selector=sel;r.parent=grandparent
     q,_:=sel.X.(*ast.Ident);if q==nil{valid=false;return false}
     imported,_:=source.Info.Uses[q].(*types.PkgName);if imported==nil||imported.Imported()!=canonical||imported.Pkg()!=checked||imported.Name()!=q.Name||source.Info.Selections[sel]!=nil{valid=false;return false}
     imports:=0;for _,im:=range file.Imports{if im!=nil&&source.Info.PkgNameOf(im)==imported{imports++}}
     if imports!=1{valid=false;return false}
     lexical,ok:=typedIRStockOriginalLexicalAt(source.Info,file,q);if !ok||lexical.object!=imported{valid=false;return false}
     r.qualifier=q;r.qualifierObject=imported;r.lexical=append(r.lexical,lexical)
     r.nodes,okNodes=typedIRStockOriginalCheckedSubtree(source.Info,sel);if !okNodes{valid=false;return false}
     // Record every canonical occurrence. Only direct simple assignment
     // and direct invocation get additional source geometry.
     switch p:=grandparent.(type){
     case *ast.AssignStmt:
      if p!=nil&&p.Tok==token.ASSIGN&&len(p.Lhs)==1&&len(p.Rhs)==1&&p.Lhs[0]==sel {
       rhs,_:=p.Rhs[0].(*ast.Ident)
       if rhs!=nil{
        target,_:=source.Info.Uses[rhs].(*types.Func)
        if target!=nil&&target.Pkg()==checked&&target.Parent()==checked.Scope()&&checked.Scope().Lookup(rhs.Name)==target&&target.Origin()==target&&typedIRStockOriginalZeroSignature(target.Type()){
         rhsLex,yes:=typedIRStockOriginalLexicalAt(source.Info,file,rhs);if !yes||rhsLex.object!=target{valid=false;return false}
         var decl *ast.FuncDecl;var declaringFile *ast.File;declIndex:=-1
         for _,f:=range source.Files{for i,d:=range f.Decls{
          fd,ok:=d.(*ast.FuncDecl);if !ok||fd==nil||fd.Recv!=nil||fd.Name==nil||source.Info.Defs[fd.Name]!=target{continue}
          if decl!=nil{valid=false;return false};decl=fd;declaringFile=f;declIndex=i
         }}
         if decl==nil||decl.Body==nil{valid=false;return false}
         nodes,yes:=typedIRStockOriginalCheckedSubtree(source.Info,decl);if !yes{valid=false;return false}
         r.assignment=p;r.rhs=rhs;r.target=target;r.lexical=append(r.lexical,rhsLex);r.named=typedIRStockOriginalNamedArgument{argument:rhs,origin:target,declaration:decl,file:declaringFile,index:declIndex,nodes:nodes}
        }
       }
      }
     case *ast.CallExpr:
      if p!=nil&&p.Fun==sel&&len(p.Args)==0&&!p.Ellipsis.IsValid(){
       nodes,yes:=typedIRStockOriginalCheckedSubtree(source.Info,p);if !yes{valid=false;return false}
       r.call=p;r.nodes=nodes
      }
     }
    }else{
     // Dot-import and any other canonical use remain visible but receive
     // no direct-assignment or invocation provenance in this first family.
     lexical,yes:=typedIRStockOriginalLexicalAt(source.Info,file,id);if !yes||lexical.object!=variable{valid=false;return false}
     r.lexical=append(r.lexical,lexical);r.nodes,okNodes=typedIRStockOriginalCheckedSubtree(source.Info,id);if !okNodes{valid=false;return false}
    }
    result.occurrences=append(result.occurrences,r)
    return true
   })
   if !valid||len(stack)!=0{return nil,false}
  }
 }
 // A later coordinated source/Info change may not hide canonical uses.
 for id,obj:=range source.Info.Uses{if obj==variable&&!seen[id]{return nil,false}}
 return result,true
}

func (r *typedIRStockOriginalUsageReceipt) matches(source *Package,checked *types.Package)bool{
 if r==nil||r.self!=r||r.source!=source||r.checked!=checked||source==nil||r.info!=source.Info||len(r.files)!=len(source.Files){return false}
 for i,f:=range source.Files{if r.files[i]!=f{return false}}
 now,ok:=typedIRCaptureStockOriginalUsage(source,checked)
 if !ok||now.canonical!=r.canonical||now.variable!=r.variable||len(now.owners)!=len(r.owners)||len(now.occurrences)!=len(r.occurrences)||!typedIRStockOriginalSameInitOrder(r.initOrder,now.initOrder){return false}
 for owner,rows:=range r.owners{if !typedIRStockOriginalSameNodes(rows,now.owners[owner]){return false}}
 for i,a:=range r.occurrences{
  b:=now.occurrences[i]
  if a.file!=b.file||a.owner!=b.owner||a.ownerIndex!=b.ownerIndex||a.identifier!=b.identifier||a.selector!=b.selector||a.qualifier!=b.qualifier||a.qualifierObject!=b.qualifierObject||a.parent!=b.parent||a.assignment!=b.assignment||a.call!=b.call||a.rhs!=b.rhs||a.target!=b.target||!typedIRStockOriginalSameNodes(a.nodes,b.nodes)||len(a.lexical)!=len(b.lexical){return false}
  for j,x:=range a.lexical{if x!=b.lexical[j]{return false}}
  x,y:=a.named,b.named
  if x.argument!=y.argument||x.origin!=y.origin||x.declaration!=y.declaration||x.file!=y.file||x.index!=y.index||!typedIRStockOriginalSameNodes(x.nodes,y.nodes){return false}
 }
 return true
}
