//go:build ignore

// Independent syntax-only source-region census for the ordinary
// explicit manual-v3 replay. This utility parses original physical
// Go bytes; it does NOT type-check or execute any selected application
// source, import a dependency, authorize an unsafe operation, or
// decide whether an omitted declaration was reachable.
//
// It intentionally covers only qualified unsafe imports in the first
// positive replay. A dot import needs actual object resolution rather
// than this syntax census. Potential shadowed qualifiers are retained
// and will conservatively fail exact comparison with the compiler's
// actual checked-use receipt.
package main

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "io"
    "os"
    "path/filepath"
    "strconv"
    "strings"
)

type byteSpan struct {
    Start int `json:"start"`
    End int `json:"end"`
}
type declaration struct {
    Name string `json:"name"`
    ReceiverType string `json:"receiver_type"`
    Pointer bool `json:"pointer"`
    ReceiverPresent bool `json:"receiver_present"`
    ReceiverSupported bool `json:"receiver_supported"`
    Span byteSpan `json:"span"`
    Body *byteSpan `json:"body"`
}
type initializer struct {
    Name string `json:"name"`
    Span byteSpan `json:"span"`
    Body byteSpan `json:"body"`
}
type unsafeUse struct {
    Member string `json:"member"`
    Span byteSpan `json:"span"`
    Layout *byteSpan `json:"layout"`
}
type fileReceipt struct {
    File string `json:"file"`
    PackageName string `json:"package_name"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
    UnsafeImport string `json:"unsafe_import"`
    Declarations []declaration `json:"declarations"`
    Initializers []initializer `json:"initializers"`
    Uses []unsafeUse `json:"uses"`
}

func physical(root,relative string)(string,error){
    if relative==""||filepath.IsAbs(relative)||filepath.Clean(relative)!=relative||
        relative==".."||strings.HasPrefix(relative,".."+string(filepath.Separator))||
        filepath.Ext(relative)!=".go"||strings.ContainsAny(relative,"\r\n\x00\\"){
        return "",fmt.Errorf("different actual source-relative Go file")
    }
    path:=filepath.Join(root,relative)
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path{return "",fmt.Errorf("different canonical original Go file")}
    info,err:=os.Lstat(path)
    if err!=nil||!info.Mode().IsRegular(){return "",fmt.Errorf("missing actual original Go file")}
    return path,nil
}

func receipt(root,relative string)(fileReceipt,error){
    path,err:=physical(root,relative);if err!=nil{return fileReceipt{},err}
    raw,err:=os.ReadFile(path);if err!=nil{return fileReceipt{},err}
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,path,raw,parser.ParseComments|parser.SkipObjectResolution)
    if err!=nil{return fileReceipt{},err}
    tf:=fs.File(file.Pos())
    if tf==nil||file.Name==nil||tf.Size()!=len(raw){return fileReceipt{},fmt.Errorf("different independent parsed source")}
    span:=func(n ast.Node)byteSpan{
        if n==nil||!n.Pos().IsValid()||!n.End().IsValid()||
            fs.File(n.Pos())!=tf||fs.File(n.End())!=tf{panic("different parsed physical source span")}
        a,b:=tf.Offset(n.Pos()),tf.Offset(n.End())
        if a<0||b<=a||b>len(raw){panic("invalid parsed physical source byte span")}
        return byteSpan{a,b}
    }
    out:=fileReceipt{File:relative,PackageName:file.Name.Name,SHA256:fmt.Sprintf("%x",sha256.Sum256(raw)),Bytes:len(raw),
        Declarations:[]declaration{},Initializers:[]initializer{},Uses:[]unsafeUse{}}
    for _,spec:=range file.Imports{
        name,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return out,err}
        if name!="unsafe"{continue}
        if out.UnsafeImport!=""{return out,fmt.Errorf("multiple actual qualified unsafe imports in one source file")}
        if spec.Name==nil{out.UnsafeImport="unsafe"}else{out.UnsafeImport=spec.Name.Name}
        if out.UnsafeImport=="_"||out.UnsafeImport=="."||!token.IsIdentifier(out.UnsafeImport){
            return out,fmt.Errorf("ordinary v3 independent syntax census requires a qualified unsafe import")
        }
    }
    for _,node:=range file.Decls{
        switch d:=node.(type){
        case *ast.FuncDecl:
            row:=declaration{Name:d.Name.Name,Span:span(d),ReceiverSupported:d.Recv==nil,ReceiverPresent:d.Recv!=nil}
            if d.Body!=nil{x:=span(d.Body);row.Body=&x}
            if d.Recv!=nil&&len(d.Recv.List)==1{
                recv:=ast.Unparen(d.Recv.List[0].Type)
                if p,ok:=recv.(*ast.StarExpr);ok{row.Pointer=true;recv=ast.Unparen(p.X)}
                if id,ok:=recv.(*ast.Ident);ok{
                    row.ReceiverType=id.Name;row.ReceiverSupported=true
                }
            }
            out.Declarations=append(out.Declarations,row)
        case *ast.GenDecl:
            if d.Tok!=token.VAR{continue}
            for _,raw:=range d.Specs{
                vs,ok:=raw.(*ast.ValueSpec)
                if !ok||len(vs.Names)!=1||len(vs.Values)!=1{continue}
                rhs:=vs.Values[0]
                call,ok:=ast.Unparen(rhs).(*ast.CallExpr)
                if !ok||len(call.Args)!=0||call.Ellipsis.IsValid(){continue}
                lit,ok:=ast.Unparen(call.Fun).(*ast.FuncLit)
                if !ok||lit.Body==nil{continue}
                out.Initializers=append(out.Initializers,initializer{vs.Names[0].Name,span(rhs),span(lit.Body)})
            }
        }
    }
    if out.UnsafeImport==""{return out,nil}
    qualifier:=func(sel *ast.SelectorExpr)*ast.Ident{
        if sel==nil{return nil}
        id,_:=ast.Unparen(sel.X).(*ast.Ident)
        if id==nil||id.Name!=out.UnsafeImport{return nil}
        return id
    }
    // Only a syntactically complete layout-query call supplies a
    // possible layout disposition. The existing compiler's checked
    // builtin identity/value/type proof remains the authority.
    layout:=map[*ast.Ident]byteSpan{}
    ast.Inspect(file,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return true}
        sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        id:=qualifier(sel)
        if id==nil{return true}
        switch sel.Sel.Name{
        case "Sizeof","Alignof","Offsetof":
            layout[id]=span(call);layout[sel.Sel]=span(call)
        }
        return true
    })
    seen:=map[*ast.Ident]bool{}
    ast.Inspect(file,func(n ast.Node)bool{
        sel,ok:=n.(*ast.SelectorExpr)
        if !ok{return true}
        id:=qualifier(sel)
        if id==nil{return true}
        for j,x:=range []*ast.Ident{id,sel.Sel}{
            if seen[x]{panic("duplicate independent source identifier")}
            seen[x]=true
            name:=x.Name;if j==0{name="qualifier:"+name}
            use:=unsafeUse{Member:name,Span:span(x)}
            if owner,ok:=layout[x];ok{value:=owner;use.Layout=&value}
            out.Uses=append(out.Uses,use)
        }
        return true
    })
    if len(out.Uses)==0{return out,fmt.Errorf("unaccounted qualified unsafe source import")}
    return out,nil
}

func main(){
    if len(os.Args)!=2{fmt.Fprintln(os.Stderr,"expected captured source root");os.Exit(1)}
    root,err:=filepath.Abs(os.Args[1])
    if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
    actual,err:=filepath.EvalSymlinks(root)
    if err!=nil||actual!=root{fmt.Fprintln(os.Stderr,"different captured source root");os.Exit(1)}
    var files []string
    d:=json.NewDecoder(os.Stdin)
    if err=d.Decode(&files);err!=nil||len(files)==0{fmt.Fprintln(os.Stderr,"missing selected source files");os.Exit(1)}
    if _,err=d.Token();err!=io.EOF{fmt.Fprintln(os.Stderr,"trailing selected source request");os.Exit(1)}
    out:=[]fileReceipt{}
    seen:=map[string]bool{}
    for _,file:=range files{
        if seen[file]{fmt.Fprintln(os.Stderr,"duplicate selected source file");os.Exit(1)}
        seen[file]=true
        row,err:=receipt(root,file)
        if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
        out=append(out,row)
    }
    if err=json.NewEncoder(os.Stdout).Encode(out);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
