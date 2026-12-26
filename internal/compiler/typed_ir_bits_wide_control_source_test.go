package compiler

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "sort"
    "strings"
    "testing"
)

// Inspect the complete standalone emitted wrapper assembly. We reject
// every conditional jump/loop and every unresolved or input-dependent
// call/jump target, rather than assuming overflowing_* was inlined.
// This establishes a control-flow fact for these actual pinned artifacts,
// not a universal constant-time guarantee for Rust or the whole program.
func typedIRBitsWideAssemblyControl(raw string,expected []string) error {
    labels:=map[string]bool{}
    aliases:=map[string]string{}
    targets:=[]string{}
    instructions:=0
    symbol:=func(name string)bool{
        if name==""{return false}
        for _,c:=range name{
            if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='_'||c=='.'||c==0x24){return false}
        }
        return true
    }
    addAlias:=func(name,target string)error{
        if !symbol(name)||!symbol(target)||aliases[name]!=""{return fmt.Errorf("malformed or duplicate assembly alias: %s = %s",name,target)}
        aliases[name]=target
        return nil
    }
    for _,line:=range strings.Split(raw,"\n"){
        line=strings.TrimSpace(strings.SplitN(line,"#",2)[0])
        if line==""{continue}
        if strings.HasSuffix(line,":"){
            labels[strings.TrimSpace(strings.TrimSuffix(line,":"))]=true
            continue
        }
        fields:=strings.Fields(line)
        mnemonic:=fields[0]
        // LLVM also emits symbol aliases as direct GNU assembler
        // assignments, especially when two optimized wrappers coincide.
        if len(fields)==3&&fields[1]=="="{
            if err:=addAlias(fields[0],fields[2]);err!=nil{return err}
            continue
        }
        if mnemonic==".set"||mnemonic==".equ"{
            parts:=strings.Split(strings.TrimSpace(strings.TrimPrefix(line,mnemonic)),",")
            if len(parts)!=2{return fmt.Errorf("malformed assembly alias: %s",line)}
            if err:=addAlias(strings.TrimSpace(parts[0]),strings.TrimSpace(parts[1]));err!=nil{return err}
            continue
        }
        if strings.HasPrefix(mnemonic,"."){continue}
        instructions++
        // x86 conditional branches use j* or loop*. Unconditional
        // jmp and a normal fixed direct call are separately resolved.
        if (strings.HasPrefix(mnemonic,"j")&&mnemonic!="jmp"&&mnemonic!="jmpq"&&mnemonic!="jmpl")||strings.HasPrefix(mnemonic,"loop"){
            return fmt.Errorf("conditional branch in emitted wrapper: %s",line)
        }
        if strings.HasPrefix(mnemonic,"call")||mnemonic=="jmp"||mnemonic=="jmpq"||mnemonic=="jmpl"{
            if len(fields)!=2{return fmt.Errorf("unexpected assembly transfer: %s",line)}
            target:=fields[1]
            if strings.HasPrefix(target,"*")&&strings.HasSuffix(target,"@GOTPCREL(%rip)"){
                // Fixed link-time symbol, not a value-derived target.
                target=strings.TrimSuffix(strings.TrimPrefix(target,"*"),"@GOTPCREL(%rip)")
            }
            target=strings.TrimSuffix(target,"@PLT")
            targets=append(targets,target)
        }
    }
    resolve:=func(name string)bool{
        seen:=map[string]bool{}
        for !labels[name]{
            if seen[name]||aliases[name]==""{return false}
            seen[name]=true
            name=aliases[name]
        }
        return true
    }
    if instructions==0{return fmt.Errorf("empty emitted control evidence")}
    for alias:=range aliases{
        if labels[alias]||!resolve(alias){return fmt.Errorf("unresolved or conflicting assembly alias: %s",alias)}
    }
    for _,name:=range append(append([]string(nil),expected...),targets...){
        if !resolve(name){return fmt.Errorf("unresolved actual wrapper or transfer target: %s",name)}
    }
    return nil
}

func TestTypedIRBitsWideAssemblyControlRefusals(t *testing.T){
    const valid="\t.set rg_alias, rg_wrapper\nrg_wrapper:\n\tcallq *inner@GOTPCREL(%rip)\n\tretq\ninner:\n\taddq %rsi, %rdi\n\tretq\n"
    names:=[]string{"rg_alias","rg_wrapper"}
    direct:=strings.Replace(valid,"\t.set rg_alias, rg_wrapper","rg_alias = rg_wrapper",1)
    if err:=typedIRBitsWideAssemblyControl(direct,names);err!=nil{t.Fatal(err)}
    if err:=typedIRBitsWideAssemblyControl(valid,names);err!=nil{t.Fatal(err)}
    for _,bad:=range []string{
        strings.Replace(valid,"addq %rsi, %rdi","jne rg_wrapper",1),
        strings.Replace(valid,"addq %rsi, %rdi","loop rg_wrapper",1),
        strings.Replace(valid,"*inner@GOTPCREL(%rip)","*%rax",1),
        strings.Replace(valid,"*inner@GOTPCREL(%rip)","outside@PLT",1),
        strings.Replace(valid,"rg_alias, rg_wrapper","rg_alias, missing",1),
        strings.Replace(direct,"rg_alias = rg_wrapper","rg_alias = missing",1),
        strings.Replace(direct,"rg_alias = rg_wrapper","rg_alias = rg_wrapper+1",1),
        direct+"\nrg_alias = rg_wrapper\n",
        strings.Replace(direct,"rg_alias = rg_wrapper","rg_alias = alias_cycle\nalias_cycle = rg_alias",1),
    }{
        if err:=typedIRBitsWideAssemblyControl(bad,names);err==nil{t.Fatal("unproved assembly control admitted",bad)}
    }
}

func typedIRBitsCheckWideControlAssembly(t *testing.T,wrappers map[string]string){
    t.Helper()
    if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("emitted wrapper control evidence is pinned to Linux/amd64")
    }
    names:=[]string{"rg_bits_add","rg_bits_add32","rg_bits_add64","rg_bits_mul","rg_bits_mul32","rg_bits_mul64","rg_bits_sub","rg_bits_sub32","rg_bits_sub64"}
    if len(wrappers)!=len(names){t.Fatal("different actual checked wide wrapper census",len(wrappers))}
    sort.Strings(names)
    var source strings.Builder
    for _,name:=range names{
        item:=wrappers[name]
        if item==""{t.Fatal("missing actual emitted wrapper",name)}
        source.WriteString(item)
    }
    rustup,err:=exec.LookPath("rustup")
    if err!=nil{
        if !errors.Is(err,exec.ErrNotFound){t.Fatal("invalid rustup lookup",err)}
        // The mandatory Core Go driver rejects skipped tests. The optional
        // Go-only fast lane intentionally lacks Rust, so absence here is
        // an explicit skip rather than an artificial CI failure.
        t.Skip("optional Rust control compiler unavailable")
    }
    rustup,err=filepath.Abs(rustup);if err!=nil{t.Fatal(err)}
    const toolchain="1.93.1-x86_64-unknown-linux-gnu"
    listed,err:=exec.Command(rustup,"toolchain","list").CombinedOutput()
    if err!=nil{t.Fatal("actual installed Rust toolchains",err,string(listed))}
    installed:=false
    for _,line:=range strings.Split(string(listed),"\n"){
        fields:=strings.Fields(line)
        if len(fields)!=0&&fields[0]==toolchain{installed=true}
    }
    if !installed{
        t.Skip("optional pinned Rust control toolchain absent")
    }
    selected,err:=exec.Command(rustup,"which","--toolchain",toolchain,"rustc").CombinedOutput()
    if err!=nil{t.Fatal("actual pinned rustc lookup",err,string(selected))}
    rustc:=strings.TrimSpace(string(selected));if !filepath.IsAbs(rustc){t.Fatal("different pinned rustc path",rustc)}
    version,err:=exec.Command(rustc,"-vV").CombinedOutput()
    if err!=nil||!strings.Contains(string(version),"release: 1.93.1\n")||!strings.Contains(string(version),"host: x86_64-unknown-linux-gnu\n"){t.Fatal("different actual Rust compiler",err,string(version))}
    root:=t.TempDir()
    input:=filepath.Join(root,"wide_control.rs")
    if err:=os.WriteFile(input,[]byte(source.String()),0600);err!=nil{t.Fatal(err)}
    home:=filepath.Join(root,"home")
    tmp:=filepath.Join(root,"tmp")
    for _,dir:=range []string{home,tmp}{if err:=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
    for _,profile:=range []struct{name,opt,checks,debug string}{{"debug","0","yes","2"},{"release","3","no","0"}}{
        output:=filepath.Join(root,profile.name+".s")
        cmd:=exec.Command(rustc,"--crate-name","rg_wide_control","--crate-type","lib","--edition=2021","--target=x86_64-unknown-linux-gnu","--emit=asm","-C","target-cpu=x86-64","-C","opt-level="+profile.opt,"-C","debug-assertions="+profile.checks,"-C","overflow-checks="+profile.checks,"-C","debuginfo="+profile.debug,"-o",output,input)
        cmd.Dir=root
        cmd.Env=[]string{"PATH="+filepath.Dir(rustc),"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
        if out,err:=cmd.CombinedOutput();err!=nil{t.Fatal("actual emitted wrapper assembly",profile.name,err,string(out))}
        bytes,err:=os.ReadFile(output);if err!=nil{t.Fatal(err)}
        if err:=typedIRBitsWideAssemblyControl(string(bytes),names);err!=nil{
            // Preserve the actual relevant symbol/alias lines on a
            // fail-closed parser or compiler result, not a guessed cause.
            for _,line:=range strings.Split(string(bytes),"\n"){
                if strings.Contains(line,"rg_bits_"){t.Log(line)}
            }
            t.Fatal(profile.name,err)
        }
        t.Logf("actual emitted wide wrapper assembly %s: nine exact checked API wrappers; no conditional control transfer or unresolved call/jump target",profile.name)
    }
}
