package compiler

import (
    "fmt"
    "io/fs"
    "os"
    "path"
    "path/filepath"
    "strings"
    "testing"
)

// Optional nested source package for the existing real original-unit
// parity harness. This is test-only fixture custody, not a new compiler
// route. Default root fixtures keep their original exact flat checks.
func typedIRNestedUnitRelativeName(name string)bool{
    if name==""||name=="."||path.IsAbs(name)||path.Clean(name)!=name||
        strings.ContainsAny(name,"\\:\x00")||strings.HasPrefix(name,"../"){return false}
    for _,part:=range strings.Split(name,"/"){
        if part==""||part=="."||part==".."{return false}
        for _,c:=range part{
            if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='.'||c=='_'||c=='-'){return false}
        }
    }
    return true
}
func typedIRNestedUnitPackage(arg string) (string,error){
    if !strings.HasPrefix(arg,"./")||strings.Contains(arg,"...")||!typedIRNestedUnitRelativeName(strings.TrimPrefix(arg,"./")){
        return "",fmt.Errorf("different canonical relative original unit package %q",arg)
    }
    return strings.TrimPrefix(arg,"./"),nil
}

// Complete physical file and directory inverse relative to the original
// module root. The supplied names are authoritative; never follow links
// or silently accept unlisted/empty directories or extra leaves.
func typedIRNestedUnitRead(root string,names map[string]bool)(map[string]string,error){
    bad:=func(name string)error{return fmt.Errorf("different physical nested original unit path %q",name)}
    dirs:=map[string]bool{".":true}
    for name,want:=range names{
        if !want||!typedIRNestedUnitRelativeName(name){return nil,bad(name)}
        for parent:=path.Dir(name);parent!=".";parent=path.Dir(parent){
            if names[parent]{return nil,bad(parent)}
            dirs[parent]=true
        }
    }
    seenDirs:=map[string]bool{}
    source:=map[string]string{}
    err:=filepath.WalkDir(root,func(physical string,d fs.DirEntry,err error)error{
        if err!=nil{return err}
        relative,err:=filepath.Rel(root,physical)
        if err!=nil{return err}
        name:=filepath.ToSlash(relative)
        info,err:=os.Lstat(physical)
        if err!=nil{return err}
        if info.IsDir(){
            if !dirs[name]||seenDirs[name]{return bad(name)}
            seenDirs[name]=true
            return nil
        }
        if !info.Mode().IsRegular()||!names[name]{return bad(name)}
        if _,exists:=source[name];exists{return bad(name)}
        raw,err:=os.ReadFile(physical)
        if err!=nil{return err}
        source[name]=string(raw)
        return nil
    })
    if err!=nil{return nil,err}
    if len(source)!=len(names)||len(seenDirs)!=len(dirs){return nil,fmt.Errorf("incomplete physical nested original unit roster")}
    return source,nil
}
func typedIRNestedUnitWrite(root,arg string,source map[string]string)(int,func()error,error){
    packagePath,err:=typedIRNestedUnitPackage(arg)
    if err!=nil{return 0,nil,err}
    names:=map[string]bool{}
    count:=0
    for name:=range source{
        if !typedIRNestedUnitRelativeName(name){return 0,nil,fmt.Errorf("different nested unit source name %q",name)}
        names[name]=true
        if strings.HasSuffix(name,".go"){
            // This initial nested unit fixture contains exactly one
            // local Go package. Another local package or source role
            // needs its own explicit counterpart inventory extension.
            if path.Dir(name)!=packagePath{return 0,nil,fmt.Errorf("different selected nested unit Go source %q",name)}
            count++
        }
    }
    if count==0{return 0,nil,fmt.Errorf("missing nested unit Go source")}
    for name:=range names{
        for parent:=path.Dir(name);parent!=".";parent=path.Dir(parent){
            if names[parent]{return 0,nil,fmt.Errorf("conflicting nested unit file and directory %q",parent)}
        }
    }
    entries,err:=os.ReadDir(root)
    if err!=nil||len(entries)!=0{return 0,nil,fmt.Errorf("nonempty original unit fixture root")}
    info,err:=os.Lstat(root)
    if err!=nil||!info.IsDir(){return 0,nil,fmt.Errorf("different actual original unit fixture root")}
    for name,data:=range source{
        physical:=filepath.Join(root,filepath.FromSlash(name))
        if err=os.MkdirAll(filepath.Dir(physical),0700);err!=nil{return 0,nil,err}
        if err=os.WriteFile(physical,[]byte(data),0600);err!=nil{return 0,nil,err}
    }
    requireUnchanged:=func()error{
        fresh,err:=typedIRNestedUnitRead(root,names)
        if err!=nil{return err}
        for name,want:=range source{if raw,ok:=fresh[name];!ok||raw!=want{return fmt.Errorf("changed nested original unit input %q",name)}}
        return nil
    }
    if err=requireUnchanged();err!=nil{return 0,nil,err}
    return count,requireUnchanged,nil
}

func TestTypedIROriginalNestedUnitFixtureCustody(t *testing.T){
    for _,arg:=range []string{".","./","./pkg/../rle","../pkg/rle","./pkg//rle","./pkg/...","./pkg/*","/pkg/rle"}{
        if _,err:=typedIRNestedUnitPackage(arg);err==nil{t.Fatal("invalid nested package selector",arg)}
    }
    for _,name:=range []string{"","a/../b","/a","a//b","../a","a\\b","a:b","a/","a/."}{
        if typedIRNestedUnitRelativeName(name){t.Fatal("invalid nested fixture leaf",name)}
    }
    root:=t.TempDir()
    source:=map[string]string{"go.mod":"module example.invalid/nested\n\ngo 1.23\n","pkg/sub/a.go":"package sub\n","pkg/sub/a_test.go":"package sub\n","LICENSE":"raw\x00\xff"}
    // Actual bytes, including an empty regular leaf, must be preserved.
    source["go.sum"]=""
    count,again,err:=typedIRNestedUnitWrite(root,"./pkg/sub",source)
    if err!=nil||count!=2||again==nil||again()!=nil{t.Fatal("actual nested fixture creation",err)}
    extra:=filepath.Join(root,"pkg","extra")
    if err=os.Mkdir(extra,0700);err!=nil{t.Fatal(err)}
    if again()==nil{t.Fatal("extra directory passed inverse")}
    if err=os.Remove(extra);err!=nil{t.Fatal(err)}
    leaf:=filepath.Join(root,"pkg","sub","a.go")
    if err=os.WriteFile(leaf,[]byte("changed"),0600);err!=nil{t.Fatal(err)}
    if again()==nil{t.Fatal("changed source passed inverse")}
    if err=os.Remove(leaf);err!=nil{t.Fatal(err)}
    if err=os.Symlink(filepath.Join(root,"go.mod"),leaf);err!=nil{t.Fatal(err)}
    if again()==nil{t.Fatal("linked source passed inverse")}
    if err=os.Remove(leaf);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(leaf,[]byte(source["pkg/sub/a.go"]),0600);err!=nil{t.Fatal(err)}
    if again()!=nil{t.Fatal("restored source failed inverse")}
}
