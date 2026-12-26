package compiler

import (
    "bytes"
    "encoding/json"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only verification of the bounded sampled-view PutUvarint
// provider. Ordinary compilation may publish its generated crate; these
// tests never execute the native source command or build/run Rust.
func TestTypedIROrdinaryPutUvarintProvedViewSource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(t *testing.T,name,body string)(string,int,[]byte,[]byte){
        work:=filepath.Join(root,name)
        source,out:=filepath.Join(work,"source"),filepath.Join(work,"output")
        if e:=os.MkdirAll(source,0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/boundedputuvarint\n\ngo 1.23\n",
            "main.go":body,
        }
        for path,content:=range files{
            if e:=os.WriteFile(filepath.Join(source,path),[]byte(content),0600);e!=nil{t.Fatal(e)}
        }
        raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
        var profile typedIRGoEnvironment
        if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
            t.Fatal("could not establish actual ordinary Go profile",err)
        }
        if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
            t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
        }
        cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
            "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
        cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err=cmd.Run()
        code:=0
        if err!=nil{
            status,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)}
            code=status.ExitCode()
        }
        for path,content:=range files{
            got,e:=os.ReadFile(filepath.Join(source,path))
            if e!=nil||string(got)!=content{t.Fatal("ordinary compiler changed original source",path,e)}
        }
        return out,code,stdout.Bytes(),stderr.Bytes()
    }
    rust:=func(out string)string{
        if info,err:=os.Lstat(filepath.Join(out,"Cargo.toml"));err!=nil||!info.Mode().IsRegular(){
            t.Fatal("missing ordinary published crate",err)
        }
        var text strings.Builder
        err:=filepath.WalkDir(out,func(path string,d fs.DirEntry,e error)error{
            if e!=nil{return e}
            if d.IsDir(){return nil}
            if !d.Type().IsRegular(){t.Fatal("unexpected output nonregular source",path)}
            if filepath.Ext(path)!=".rs"{return nil}
            raw,e:=os.ReadFile(path);if e!=nil{return e}
            text.Write(raw);text.WriteByte('\n')
            return nil
        })
        if err!=nil{t.Fatal(err)}
        return text.String()
    }
    // This positive crate has no independent binary read call: the
    // admitted canonical PutUvarint sites alone own the actual import.
    const positive=`package main
import "encoding/binary"
func wide(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:11],v)}
func small(dst []byte)int{return binary.PutUvarint(dst[2:4],300)}
func one(dst []byte)int{return binary.PutUvarint(dst[4:5],127)}
func discarded(dst []byte){binary.PutUvarint(dst[5:6],0)}
func main(){
    buf:=make([]byte,14)
    println(wide(buf,^uint64(0)),small(buf),one(buf))
    discarded(buf)
    println(buf[1],buf[2],buf[5],buf[10])
}
`
    out,code,stdout,stderr:=run(t,"put-only",positive)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary PutUvarint sufficient source refused: %d %s %s",code,stdout,stderr)}
    generated:=rust(out)
    if strings.Count(generated,"let mut __rg_put_x =")!=4||
        strings.Count(generated,"__rg_put_buf.set(__rg_put_i,")!=8||
        strings.Count(generated,"(__rg_put_x as u8) | 0x80u8")!=4||
        strings.Count(generated,"__rg_put_x >>= 7")!=4||
        strings.Count(generated,"__rg_put_i + 1")!=4{
        t.Fatal("actual emitted four ordered live-slice operations differ")
    }
    // Existing read path remains independently selected and doesn't
    // acquire the mutating rendering merely through its package import.
    const read=`package main
import "encoding/binary"
func main(){v,n:=binary.Uvarint([]byte{0xb1,0x01});println(v,n)}
`
    out,code,stdout,stderr=run(t,"read-only",read)
    if code!=0||len(stderr)!=0{t.Fatalf("existing ordinary varint read refused: %d %s %s",code,stdout,stderr)}
    generated=rust(out)
    if !strings.Contains(generated,"let mut __rg_acc = 0u64")||strings.Contains(generated,"__rg_put_buf"){
        t.Fatal("existing read acquired a new mutating operation")
    }

    const need="canonical binary PutUvarint requires a proved sufficient explicit constant-bounds byte slice view"
    cases:=[]struct{name,body,detail string}{
        {"short-dynamic",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:10],v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"short-constant",`package main
import "encoding/binary"
func write(dst []byte)int{return binary.PutUvarint(dst[2:3],300)}
func main(){println(write(make([]byte,12)))}
`,need},
        {"empty-constant",`package main
import "encoding/binary"
func write(dst []byte)int{return binary.PutUvarint(dst[2:2],0)}
func main(){println(write(make([]byte,12)))}
`,need},
        {"implicit-upper",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:],v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"dynamic-upper",`package main
import "encoding/binary"
func write(dst []byte,n int,v uint64)int{return binary.PutUvarint(dst[1:n],v)}
func main(){println(write(make([]byte,12),11,1))}
`,need},
        {"unproved-whole",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst,v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"signed-adjacent",`package main
import "encoding/binary"
func main(){
    buf:=make([]byte,12)
    n:=binary.PutVarint(buf[1:11],-3)
    value,used:=binary.Uvarint(buf[1:1+n])
    println(n,value,used)
}
`,"external call PutVarint needs a generic standard-library adapter"},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            out,code,stdout,stderr:=run(t,c.name,c.body)
            var refusal Reject
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||refusal.Detail!=c.detail||
                refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
                t.Fatalf("different actual ordinary adjacent refusal: %d %s %s",code,stdout,stderr)
            }
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial ordinary output",err)}
        })
    }
}

func TestTypedIROrdinaryPutUvarintProvedViewCLIChild(t *testing.T){
    if os.Getenv("RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD")!="1"{return}
    for i,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[i+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}
