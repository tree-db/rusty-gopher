package compiler

// Selected literal source identity and checked lexical capture observation.
// These rows are not an IR closure frame, storage/escape classification,
// a scheduler/provider grant, or an independently callable function.
import (
    "fmt"
    "go/ast"
    "go/types"
    "sort"
    "strconv"
)

type typedIRArchiveLexicalSpan struct {
    Start int `json:"go_start"`
    End int `json:"go_end"`
    SHA string `json:"sha256"`
}
type typedIRArchiveLiteralSource struct {
    ID int `json:"id"`
    Parent int `json:"parent"`
    Depth int `json:"depth"`
    Source typedIRArchiveLexicalSpan `json:"source"`
    Body typedIRArchiveLexicalSpan `json:"body"`
    Signature string `json:"signature"`
}
type typedIRArchiveLexicalVariable struct {
    ID int `json:"id"`
    Owner int `json:"owner_literal"`
    Name string `json:"name"`
    Type string `json:"go_type"`
    DefinitionKind string `json:"definition_kind"`
    Definition typedIRArchiveLexicalSpan `json:"definition"`
    ObjectStart int `json:"object_go_start"`
}
type typedIRArchiveLexicalUse struct {
    Literal int `json:"literal"`
    Variable int `json:"variable"`
    Source typedIRArchiveLexicalSpan `json:"source"`
}
type typedIRArchiveLexicalDemand struct {
    Literal int `json:"literal"`
    Variable int `json:"variable"`
    Direct bool `json:"direct"`
    Transitive bool `json:"transitive"`
}
type typedIRArchiveLiteralCaptureReport struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    RootDeclarationSHA string `json:"root_declaration_sha256"`
    GoFile string `json:"go_file"`
    GoSHA string `json:"go_sha256"`
    Selected int `json:"selected_literal"`
    SelectedPath []int `json:"selected_path"`
    Literals []typedIRArchiveLiteralSource `json:"literals"`
    Captures []typedIRArchiveLexicalVariable `json:"captured_variables"`
    Uses []typedIRArchiveLexicalUse `json:"captured_uses"`
    Demands []typedIRArchiveLexicalDemand `json:"capture_demands"`
    Complete bool `json:"complete_checked_capture_identities"`
    StorageAuthority bool `json:"storage_authority"`
    EmissionAuthority bool `json:"emission_authority"`
}
func typedIRArchiveLiteralOffset(s string)(int,bool){
    if len(s)==0||len(s)>10{return 0,false}
    n,err:=strconv.Atoi(s)
    return n,err==nil&&n>=0&&strconv.Itoa(n)==s
}

// The caller already re-authenticated this exact ordinary checked root
// declaration. Walk the original AST with checked object pointer identity,
// never synthesize a named body. Calls in other literal regions are not
// indexed by this opt-in source route.
func typedIRArchiveSelectedLiteralCapture(l *typedIRLoader,root *typedIRArchiveFocusDecl,want int,budget *typedIRArchiveFocusBudget,visited *int)(*ast.FuncLit,*typedIRArchiveLiteralCaptureReport,error){
    refuse:=func(s string)(*ast.FuncLit,*typedIRArchiveLiteralCaptureReport,error){return nil,nil,fmt.Errorf("selected lexical closure source: %s",s)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.decl==nil||root.decl.Body==nil||root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||budget==nil||visited==nil{return refuse("different actual checked root")}
    tf:=l.c.fs.File(root.decl.Pos());raw:=root.raw.raw;info:=root.owner.Info
    if tf==nil||tf.Size()!=len(raw)||want<0||want>=len(raw)||root.fileSHA!=root.row.GoSHA256{return refuse("different exact selected source")}
    sourceSpan:=func(n ast.Node)(typedIRArchiveLexicalSpan,error){
        if n==nil||!n.Pos().IsValid()||n.End()<=n.Pos()||l.c.fs.File(n.Pos())!=tf||l.c.fs.File(n.End())!=tf{return typedIRArchiveLexicalSpan{},fmt.Errorf("different physical lexical source extent")}
        a,b:=int(n.Pos())-tf.Base(),int(n.End())-tf.Base()
        if a<root.row.Start||b>root.row.End||a>=b||b>len(raw){return typedIRArchiveLexicalSpan{},fmt.Errorf("different physical lexical root extent")}
        if err:=budget.spendHash(b-a);err!=nil{return typedIRArchiveLexicalSpan{},err}
        return typedIRArchiveLexicalSpan{a,b,externalSHA(raw[a:b])},nil
    }
    report:=&typedIRArchiveLiteralCaptureReport{
        Schema:"go2rust-archive-selected-literal-capture-source/v1",Root:root.row.ID,RootDeclarationSHA:root.row.DeclarationSHA256,GoFile:root.raw.logical,GoSHA:root.fileSHA,
        SelectedPath:[]int{},Literals:[]typedIRArchiveLiteralSource{},Captures:[]typedIRArchiveLexicalVariable{},Uses:[]typedIRArchiveLexicalUse{},Demands:[]typedIRArchiveLexicalDemand{},
    }
    // Source identity for ordinary definitions and implicit type-switch
    // variables is held by the actual go/types object, not its spelling.
    type definition struct { id,owner int; node ast.Node; kind string }
    type use struct { object *types.Var; literal int; ident *ast.Ident }
    defs:=map[*types.Var]definition{}
    uses:=[]use{}
    path:=[]int{}
    stack:=[]ast.Node{}
    selectedPath:=[]int(nil)
    var selected *ast.FuncLit
    failure:=""
    local:=func(v *types.Var)bool{return v!=nil&&!v.IsField()&&v.Pkg()==root.owner.Type&&v.Parent()!=root.owner.Type.Scope()&&v.Name()!="_"}
    current:=func()int{if len(path)==0{return 0};return path[len(path)-1]}
    addDef:=func(v *types.Var,node ast.Node,kind string){
        if !local(v){return}
        if len(defs)>=8192||defs[v].id!=0||v.Parent()==nil||!v.Pos().IsValid()||l.c.fs.File(v.Pos())!=tf{failure="different bounded actual lexical variable definition";return}
        defs[v]=definition{len(defs)+1,current(),node,kind}
    }
    ast.Inspect(root.decl,func(node ast.Node)bool{
        if node==nil{
            if len(stack)==0{failure="different lexical AST ancestry";return false}
            if _,ok:=stack[len(stack)-1].(*ast.FuncLit);ok{path=path[:len(path)-1]}
            stack=stack[:len(stack)-1];return true
        }
        if failure!=""{return false}
        if *visited>=typedIRArchiveFocusMaxNodes{failure="focused checked source node budget exceeded";return false}
        (*visited)++
        stack=append(stack,node)
        if lit,ok:=node.(*ast.FuncLit);ok{
            if len(report.Literals)>=128||lit.Body==nil{failure="different bounded actual literal roster";return false}
            a,e:=sourceSpan(lit);if e!=nil{failure=e.Error();return false}
            b,e:=sourceSpan(lit.Body);if e!=nil{failure=e.Error();return false}
            sig,ok:=info.TypeOf(lit).(*types.Signature);if !ok||sig==nil{failure="missing actual checked literal signature";return false}
            text,e:=budget.typeText(sig);if e!=nil{failure=e.Error();return false}
            if e=budget.spendReceipt(0,a.SHA,b.SHA,text);e!=nil{failure=e.Error();return false}
            id:=len(report.Literals)+1
            report.Literals=append(report.Literals,typedIRArchiveLiteralSource{id,current(),len(path)+1,a,b,text})
            path=append(path,id)
            if a.Start==want{
                if selected!=nil{failure="ambiguous exact selected literal";return false}
                selected=lit;selectedPath=append([]int(nil),path...)
            }
        }
        if id,ok:=node.(*ast.Ident);ok{
            if v,ok:=info.Defs[id].(*types.Var);ok&&local(v){
                if v.Name()!=id.Name||v.Pos()!=id.Pos(){failure="different exact lexical identifier definition";return false}
                addDef(v,id,"identifier")
            }
            if v,ok:=info.Uses[id].(*types.Var);ok&&local(v)&&current()!=0{
                if v.Name()!=id.Name||len(uses)>=8192{failure="different bounded actual lexical variable use";return false}
                uses=append(uses,use{v,current(),id})
            }
        }
        if c,ok:=node.(*ast.CaseClause);ok{
            if v,ok:=info.Implicits[c].(*types.Var);ok&&local(v){
                if info.Scopes[c]!=v.Parent(){failure="different actual implicit type-switch scope";return false}
                addDef(v,c,"type_switch_case")
            }
        }
        if failure!=""{return false}
        return true
    })
    if failure!=""{return refuse(failure)}
    if len(path)!=0||len(stack)!=0||selected==nil||len(selectedPath)==0{return refuse("missing exact selected lexical literal")}
    report.SelectedPath=selectedPath;report.Selected=selectedPath[len(selectedPath)-1]
    ancestor:=func(a,b int)bool{
        for b!=0{if a==b{return true};b=report.Literals[b-1].Parent}
        return a==0
    }
    type pair struct{literal,variable int}
    need:=map[pair]typedIRArchiveLexicalDemand{}
    captured:=map[int]typedIRArchiveLexicalVariable{}
    for _,u:=range uses{
        if !ancestor(report.Selected,u.literal){continue}
        d,ok:=defs[u.object]
        if !ok||d.id==0||!ancestor(d.owner,u.literal){return refuse("different checked variable definition ancestry")}
        if d.owner==u.literal{continue}
        if _,ok:=captured[d.id];!ok{
            a,e:=sourceSpan(d.node);if e!=nil{return refuse(e.Error())}
            p:=int(u.object.Pos())-tf.Base()
            if p<root.row.Start||p>=root.row.End{return refuse("different checked variable object position")}
            if d.kind=="identifier"&&(p!=a.Start||string(raw[a.Start:a.End])!=u.object.Name()){return refuse("different actual variable source identity")}
            text,e:=budget.typeText(u.object.Type());if e!=nil{return refuse(e.Error())}
            if e=budget.spendReceipt(0,a.SHA,text,u.object.Name(),d.kind);e!=nil{return refuse(e.Error())}
            captured[d.id]=typedIRArchiveLexicalVariable{d.id,d.owner,u.object.Name(),text,d.kind,a,p}
        }
        a,e:=sourceSpan(u.ident);if e!=nil{return refuse(e.Error())}
        if string(raw[a.Start:a.End])!=u.object.Name(){return refuse("different checked capture use bytes")}
        if e=budget.spendReceipt(0,a.SHA);e!=nil{return refuse(e.Error())}
        report.Uses=append(report.Uses,typedIRArchiveLexicalUse{u.literal,d.id,a})
        for x:=u.literal;x!=d.owner&&x!=0&&ancestor(report.Selected,x);x=report.Literals[x-1].Parent{
            key:=pair{x,d.id};row,seen:=need[key]
            if !seen{
                if len(need)>=8192{return refuse("different bounded capture demand roster")}
                if e=budget.spendReceipt(0);e!=nil{return refuse(e.Error())}
                row=typedIRArchiveLexicalDemand{Literal:x,Variable:d.id}
            }
            if x==u.literal{row.Direct=true}else{row.Transitive=true}
            need[key]=row
        }
    }
    for _,v:=range captured{report.Captures=append(report.Captures,v)}
    sort.Slice(report.Captures,func(i,j int)bool{return report.Captures[i].ID<report.Captures[j].ID})
    for _,v:=range need{report.Demands=append(report.Demands,v)}
    sort.Slice(report.Demands,func(i,j int)bool{a,b:=report.Demands[i],report.Demands[j];if a.Literal!=b.Literal{return a.Literal<b.Literal};return a.Variable<b.Variable})
    report.Complete=true
    return selected,report,nil
}
