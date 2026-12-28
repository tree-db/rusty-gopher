package compiler

import (
    "bytes"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

// Compile only the actual emitted neutral root-cut fragment in routine
// pinned-toolchain CI. Inert cuts have no implementation authority and
// are never executed. The library wrapper actually monomorphizes the
// generic root, rather than merely parsing a receipt.
func compileNeutralArchiveRootCutFragment(t *testing.T,work string,frag *typedIRFocusedRootCutFragmentReceipt){
    t.Helper()
    if frag==nil||frag.Status!="fragment_rendered"||!frag.FullRootControl||frag.ApplicationAuthority||frag.CutImplementationAuthority{
        t.Fatal("unexpected private root-cut fragment scope")
    }
    // Match the shared neutral fragment qualification policy. The
    // explicit required flag is the maintained normal/race contract;
    // the exact toolchain action also exports this pin in this frozen
    // candidate, before that common check.py hook arrives.
    unavailable:=func(reason string){
        if os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"||os.Getenv("RUSTUP_TOOLCHAIN")=="1.93.1"{t.Fatal(reason)}
        t.Log("neutral generated root compile qualification unavailable: "+reason)
    }
    env:=[]string{"PATH=","HOME="+work,"TMPDIR="+work,"LC_ALL=C","TZ=UTC"}
    pathRustc,_:=exec.LookPath("rustc")
    rustup,_:=exec.LookPath("rustup")
    var rustupInfo os.FileInfo
    if rustup!=""{rustupInfo,_=os.Stat(rustup)}
    pinned:=func(candidate string)(string,bool){
        if candidate==""{return "",false}
        actual,e:=filepath.EvalSymlinks(candidate)
        if e!=nil||!filepath.IsAbs(actual){return "",false}
        info,e:=os.Stat(actual)
        if e!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0111==0||
            rustupInfo!=nil&&os.SameFile(info,rustupInfo){return "",false}
        c:=exec.Command(actual,"--version","--verbose");c.Dir=work;c.Env=env
        var stderr bytes.Buffer;c.Stderr=&stderr
        version,e:=c.Output()
        if e!=nil||stderr.Len()!=0||!strings.Contains(string(version),"release: 1.93.1\n")||!strings.Contains(string(version),"host: x86_64-unknown-linux-gnu\n"){
            return "",false
        }
        return actual,true
    }
    // Prefer a physical standalone pinned rustc, rejecting the rustup
    // symlink/hardlink proxy; select through rustup only if necessary.
    rustc,ok:=pinned(pathRustc)
    if !ok&&rustup!=""{
        c:=exec.Command(rustup,"which","--toolchain","1.93.1","rustc")
        var stderr bytes.Buffer;c.Stderr=&stderr
        selected,e:=c.Output()
        if e==nil&&stderr.Len()==0{rustc,ok=pinned(strings.TrimSpace(string(selected)))}
    }
    if !ok{unavailable("requires actual pinned Rust 1.93.1");return}
    src,build:=filepath.Join(work,"neutral-root-cut-src"),filepath.Join(work,"neutral-root-cut-build")
    for _,d:=range []string{src,build}{if e:=os.Mkdir(d,0700);e!=nil{t.Fatal(e)}}
    command:=func(args ...string)[]byte{
        c:=exec.Command(rustc,args...);c.Dir=work;c.Env=env
        raw,e:=c.CombinedOutput();if e!=nil{t.Fatalf("neutral private Rust compile command failed: %v\n%s",e,raw)}
        return raw
    }
    files:=map[string][]byte{"root.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust),"go_root_cut_abi.rs":[]byte(frag.CutTraitRust)}
    if externalSHA(files["root.rs"])!=frag.RustSHA256||externalSHA(files["go_memory_types.rs"])!=frag.TypesRustSHA256||
       externalSHA(files["go_root_cut_abi.rs"])!=frag.CutTraitSHA256{t.Fatal("different actual neutral emitted source bytes")}
    for _,row:=range frag.RuntimeAssets{
        if _,exists:=files[row.Path];exists{t.Fatal("duplicate actual neutral runtime asset")}
        var raw []byte
        switch row.Path{
        case "go_memory.rs":raw=[]byte(genericMemoryRuntime)
        case "go_callable.rs":raw=typedIRCallableRuntime()
        case "typed_ir_runtime.rs":raw=[]byte(typedIRRustRuntime)
        default:t.Fatal("unexpected actual neutral runtime asset",row.Path)
        }
        if externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral runtime asset",row.Path)}
        files[row.Path]=raw
    }
    ret:=func(rows []typedIRFocusedMethodFragmentABI)string{
        if len(rows)==0{return "()"}
        if len(rows)==1{return rows[0].RustType}
        parts:=[]string{}
        for _,r:=range rows{parts=append(parts,r.RustType)}
        return "("+strings.Join(parts,", ")+")"
    }
    var inert strings.Builder
    inert.WriteString("pub struct RefuseCuts;\nimpl crate::go_root_cut_abi::RootCuts for RefuseCuts {\n")
    for _,cut:=range frag.Cuts{
        if !cut.NeedsIndependentImplementation||cut.RustName==""{t.Fatal("unexpected actual private cut")}
        args:=[]string{}
        if cut.Receiver!=nil{args=append(args,"receiver: "+cut.Receiver.RustType)}
        for j,a:=range cut.Params{args=append(args,fmt.Sprintf("arg_%d: %s",j,a.RustType))}
        fmt.Fprintf(&inert,"    fn %s(%s) -> %s { panic!(\"unimplemented neutral compile-only cut\") }\n",cut.RustName,strings.Join(args,", "),ret(cut.Results))
    }
    inert.WriteString("}\n")
    formals,values:=[]string{"receiver: "+frag.Receiver.RustType},[]string{"receiver"}
    for j,a:=range frag.Params{formals=append(formals,fmt.Sprintf("arg_%d: %s",j,a.RustType));values=append(values,fmt.Sprintf("arg_%d",j))}
    fmt.Fprintf(&inert,"pub fn compile_only_instantiate(%s) -> %s { crate::root::%s::<RefuseCuts>(%s) }\n",strings.Join(formals,", "),ret(frag.Results),frag.RustSymbol,strings.Join(values,", "))
    files["compile_refusal.rs"]=[]byte(inert.String())
    var names []string
    for name:=range files{names=append(names,name)}
    sort.Strings(names)
    var lib strings.Builder
    lib.WriteString("#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\n")
    for _,name:=range names{fmt.Fprintf(&lib,"pub mod %s;\n",strings.TrimSuffix(name,".rs"))}
    files["lib.rs"]=[]byte(lib.String())
    pins:=map[string]string{}
    for name,data:=range files{
        path:=filepath.Join(src,name)
        f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{t.Fatal(e)}
        n,e:=f.Write(data);closeErr:=f.Close()
        if e!=nil||closeErr!=nil||n!=len(data){t.Fatal("different complete neutral generated source write",e,closeErr)}
        pins[path]=externalSHA(data)
    }
    physical:=func(path string)[]byte{
        real,e:=filepath.EvalSymlinks(path);if e!=nil||real!=path{t.Fatal("different physical neutral Rust path",path,e)}
        st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular(){t.Fatal("different regular neutral Rust file",path,e)}
        raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
        return raw
    }
    srcArg,buildArg:=filepath.Base(src),filepath.Base(build)
    for _,mode:=range []struct{name,opt,debug string}{{"debug","0","yes"},{"release","3","no"}}{
        crate:="neutral_root_cut_"+mode.name
        command("--edition=2021","--crate-type=rlib","--crate-name="+crate,
            "-C","opt-level="+mode.opt,"-C","debug-assertions="+mode.debug,
            "--out-dir",buildArg,"--emit=link,dep-info",filepath.Join(srcArg,"lib.rs"))
        library,dep:=filepath.Join(build,"lib"+crate+".rlib"),filepath.Join(build,crate+".d")
        if len(physical(library))==0{t.Fatal("empty actual compiled neutral Rust library")}
        libraryRule,depRule:=filepath.Join(buildArg,filepath.Base(library)),filepath.Join(buildArg,filepath.Base(dep))
        raw:=string(physical(dep))
        rules:=map[string][]string{}
        for _,line:=range strings.Split(raw,"\n"){
            lhs,rhs,ok:=strings.Cut(line,": ")
            if !ok||(lhs!=libraryRule&&lhs!=depRule){continue}
            if _,exists:=rules[lhs];exists{t.Fatal("duplicate actual neutral rustc output rule")}
            rules[lhs]=strings.Split(rhs," ")
        }
        if len(rules)!=2||strings.Join(rules[libraryRule]," ")!=strings.Join(rules[depRule]," "){t.Fatal("missing or disagreeing exact neutral rustc dep-info rules")}
        seen:=map[string]bool{}
        for _,name:=range rules[libraryRule]{
            if filepath.IsAbs(name)||filepath.Clean(name)!=name||strings.ContainsAny(name," \r\n\t\x00"){t.Fatal("different lexical linked neutral generated source",name)}
            p:=filepath.Join(work,name)
            if filepath.Dir(p)!=src||seen[p]||pins[p]==""||externalSHA(physical(p))!=pins[p]{
                t.Fatal("different actual linked neutral generated source",p)
            }
            seen[p]=true
        }
        if len(seen)!=len(pins){t.Fatal("incomplete actual linked neutral generated source roster")}
    }
}
