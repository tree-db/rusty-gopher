package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

// This is an independent ordinary checked source-object shape control.
// No selected stock graph, physical Go inventory, provider membership,
// source-effect or native authority is constructed by this test.
func TestTypedIRByteLexicalLinuxVolumeSourceShape(t *testing.T) {
    const original = `package neutral
const Separator = '/'
func volumeNameLen(path string) int { return 0 }
func replaceStringByte(path string, old, new byte) string {
    b := []byte(path)
    for i := range b { if b[i] == old { b[i] = new } }
    return string(b)
}
func alternate(path string) string { return path }
func FromSlash(path string) string {
    if Separator == '/' {
        return path
    }
    return replaceStringByte(path, '/', Separator)
}
func VolumeName(path string) string {
    return FromSlash(path[:volumeNameLen(path)])
}
`
    cases:=[]struct{
        name,old,replacement string
        volume,slash bool
    }{
        {"checked_identity","","",true,true},
        {"old_direct_slice","return FromSlash(path[:volumeNameLen(path)])","return path[:volumeNameLen(path)]",false,true},
        {"different_wrapper","return FromSlash(path[:volumeNameLen(path)])","return alternate(path[:volumeNameLen(path)])",false,true},
        {"different_slice","return FromSlash(path[:volumeNameLen(path)])","return FromSlash(path[1:volumeNameLen(path)])",false,true},
        {"non_linux_separator","const Separator = '/'",`const Separator = '\\'`,true,false},
        {"non_identity_guard_result","        return path\n","        return path + \"/\"\n",true,false},
        {"earlier_effect","    if Separator == '/' {","    path = path + \"/\"\n    if Separator == '/' {",true,false},
        {"changed_unentered_reference","return replaceStringByte(path, '/', Separator)","return replaceStringByte(path, 'x', Separator)",true,false},
    }
    for _,tc:=range cases{
        t.Run(tc.name,func(t *testing.T){
            text:=original
            if tc.old!=""{
                if strings.Count(text,tc.old)!=1{t.Fatalf("different neutral mutation source")}
                text=strings.Replace(text,tc.old,tc.replacement,1)
            }
            fs:=token.NewFileSet()
            file,err:=parser.ParseFile(fs,"source.go",text,0)
            if err!=nil{t.Fatal(err)}
            info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
            config:=types.Config{}
            pkg,err:=config.Check("example.invalid/neutral/lexical-source",fs,[]*ast.File{file},info)
            if err!=nil{t.Fatal(err)}
            source:=&typedIRCheckedStockStartupSource{checked:pkg,info:info}
            nodes:=map[string]*ast.FuncDecl{}
            for _,raw:=range file.Decls{
                if d,ok:=raw.(*ast.FuncDecl);ok{nodes[d.Name.Name]=d}
            }
            volume,_:=pkg.Scope().Lookup("VolumeName").(*types.Func)
            length,_:=pkg.Scope().Lookup("volumeNameLen").(*types.Func)
            from,_:=pkg.Scope().Lookup("FromSlash").(*types.Func)
            if volume==nil||length==nil||from==nil||nodes["VolumeName"]==nil||nodes["FromSlash"]==nil{t.Fatal("missing independent checked declarations")}
            if actual:=typedIRByteLexicalVolumeName(source,nodes["VolumeName"],volume,length,from);actual!=tc.volume{
                t.Fatalf("volume proof=%v want %v",actual,tc.volume)
            }
            if actual:=typedIRByteLexicalFromSlashLinux(source,nodes["FromSlash"],from);actual!=tc.slash{
                t.Fatalf("separator proof=%v want %v",actual,tc.slash)
            }
        })
    }
}
