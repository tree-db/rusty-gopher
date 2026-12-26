package compiler

import (
    "errors"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Compile the exact separate ordinary matcher and unchanged memory runtime plus a fresh private
// counting test. The comparator injected by the test is the same call
// site as production byte equality; no timing metric is used.
func TestTypedIRBytesKMPComparisonBudget(t *testing.T){
    if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("pinned ordinary Rust comparison profile requires Linux/amd64")}
    rustup,err:=exec.LookPath("rustup")
    if err!=nil{
        if errors.Is(err,exec.ErrNotFound){t.Skip("optional local pinned Rust toolchain unavailable")}
        t.Fatal("invalid rustup lookup",err)
    }
    rustup,err=filepath.Abs(rustup);if err!=nil{t.Fatal(err)}
    const toolchain="1.93.1-x86_64-unknown-linux-gnu"
    listed,err:=exec.Command(rustup,"toolchain","list").CombinedOutput()
    if err!=nil{t.Fatal("actual rustup toolchain list",err,string(listed))}
    pinned:=false
    for _,line:=range strings.Split(string(listed),"\n"){
        fields:=strings.Fields(line);if len(fields)>0&&fields[0]==toolchain{pinned=true}
    }
    if !pinned{t.Skip("optional local pinned Rust 1.93.1 toolchain is absent")}
    selected,err:=exec.Command(rustup,"which","--toolchain",toolchain,"rustc").CombinedOutput()
    if err!=nil{t.Fatal("actual pinned rustc lookup",err,string(selected))}
    rustc:=strings.TrimSpace(string(selected));if !filepath.IsAbs(rustc){t.Fatal("different pinned rustc path",rustc)}
    version,err:=exec.Command(rustc,"-vV").CombinedOutput()
    if err!=nil||!strings.Contains(string(version),"release: 1.93.1\n")||!strings.Contains(string(version),"host: x86_64-unknown-linux-gnu\n"){
        t.Fatal("different actual Rust profile",err,string(version))
    }
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    linkers:=filepath.Join(root,"linkers")
    runtimePath:=filepath.Join(root,"runtime-path")
    home:=filepath.Join(root,"home")
    tmp:=filepath.Join(root,"tmp")
    for _,dir:=range []string{linkers,runtimePath,home,tmp}{if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
    for _,name:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
        path,err:=exec.LookPath(name)
        if err!=nil{
            if errors.Is(err,exec.ErrNotFound){t.Skipf("optional local linker tool %s unavailable",name)}
            t.Fatal("invalid linker lookup",name,err)
        }
        path,err=filepath.Abs(path);if err!=nil{t.Fatal(err)}
        if err=os.Symlink(path,filepath.Join(linkers,name));err!=nil{t.Fatal(err)}
    }
    buildPath:=filepath.Dir(rustc)+string(os.PathListSeparator)+linkers
    for _,path:=range []string{buildPath,runtimePath}{for _,dir:=range filepath.SplitList(path){
        if dir==""||!filepath.IsAbs(dir){t.Fatal("unexpected comparison build/runtime path",dir)}
        if _,err=os.Stat(filepath.Join(dir,"go"));!os.IsNotExist(err){t.Fatal("Go present in comparison build/runtime PATH",dir,err)}
    }}
    sources:=map[string]string{
        "go_memory.rs":genericMemoryRuntime,
        "go_byte_search.rs":ordinaryByteSearchRuntime+typedIRBytesKMPCountingRustTest,
        "actual_kmp.rs":"mod go_memory;\nmod go_byte_search;\n",
    }
    input:=filepath.Join(root,"actual_kmp.rs")
    for name,source:=range sources{if err=os.WriteFile(filepath.Join(root,name),[]byte(source),0600);err!=nil{t.Fatal(err)}}
    for _,profile:=range []struct{name,opt,checks string}{{"debug","0","yes"},{"release","3","no"}}{
        output:=filepath.Join(root,"comparison-"+profile.name)
        cmd:=exec.Command(rustc,"--test","--edition=2021","--target=x86_64-unknown-linux-gnu","-C","target-cpu=x86-64",
            "-C","opt-level="+profile.opt,"-C","debug-assertions="+profile.checks,"-C","overflow-checks="+profile.checks,
            "-o",output,input)
        cmd.Dir=root
        cmd.Env=[]string{"PATH="+buildPath,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
        if raw,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("actual KMP %s test compilation: %v\n%s",profile.name,err,raw)}
        info,err:=os.Lstat(output);if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual KMP test executable",output,err)}
        run:=exec.Command(output,"--nocapture","--test-threads=1")
        run.Dir=root
        run.Env=[]string{"PATH="+runtimePath,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
        raw,err:=run.CombinedOutput()
        if err!=nil||!strings.Contains(string(raw),"test result: ok. 1 passed")||strings.Count(string(raw),"comparison case ")!=24{
            t.Fatalf("actual KMP %s comparison test failed: %v\n%s",profile.name,err,raw)
        }
        t.Logf("actual KMP %s comparison cases:\n%s",profile.name,raw)
    }
    for name,source:=range sources{
        got,err:=os.ReadFile(filepath.Join(root,name));if err!=nil||string(got)!=source{t.Fatal("actual embedded runtime comparison test source changed",name,err)}
    }
}

const typedIRBytesKMPCountingRustTest = `
#[cfg(test)]
mod byte_kmp_comparison_budget {
    use super::*;
    fn measure(label: &str, hay: &[u8], pat: &[u8], reverse: bool, expected: i64) -> usize {
        let mut comparisons = 0usize;
        let mut hay_reads = 0usize;
        let mut pattern_reads = 0usize;
        let actual = byte_subslice_index_by(
            hay.len() as i64, pat.len() as i64, reverse,
            |i| { hay_reads += 1; hay[i as usize] },
            |i| { pattern_reads += 1; pat[i as usize] },
            |a,b| { comparisons += 1; a == b },
        );
        assert_eq!(actual, expected);
        if pat.is_empty() || pat.len() > hay.len() {
            assert_eq!((comparisons,hay_reads,pattern_reads),(0,0,0));
        } else {
            let starts = hay.len() - pat.len() + 1;
            let bound = 2 * (hay.len() + pat.len()) + pat.len() + starts + 8;
            assert!(comparisons <= bound, "comparison growth: {comparisons} > {bound}");
            if hay.len()-pat.len()+1 <= 2 {
                assert!(hay_reads <= 2*pat.len());
            } else {
                assert!(hay_reads <= hay.len() + pat.len() + starts + 8);
            }
        }
        println!("comparison case {label}: n={} m={} reverse={reverse} result={actual} comparisons={comparisons} hay_reads={hay_reads} pattern_reads={pattern_reads}",hay.len(),pat.len());
        comparisons
    }
    #[test]
    fn actual_helper_comparison_bound() {
        for (n,m) in [(1024usize,513usize),(8192,4096)] {
            let hay=vec![0x5a;n];
            let mut forward=vec![0x5a;m];forward[m-1]=0x7b;
            let mut reverse=vec![0x5a;m];reverse[0]=0x7b;
            assert!(measure("forward-near-miss",&hay,&forward,false,-1)>8);
            assert!(measure("reverse-near-miss",&hay,&reverse,true,-1)>8);
        }
        let hay=[0xd0,0x00,0xd0,0x00,0xd0];
        let needle=[0xd0,0x00,0xd0];
        assert_eq!(measure("overlap-first",&hay,&needle,false,0),3);
        assert_eq!(measure("overlap-last",&hay,&needle,true,2),3);
        measure("empty-forward",&hay,&[],false,0);
        measure("empty-reverse",&hay,&[],true,5);
        measure("too-long-forward",&hay,&[0xd0;6],false,-1);
        measure("too-long-reverse",&hay,&[0xd0;6],true,-1);
        let one_start=vec![0x37;513];
        let two_starts=vec![0x37;514];
        let mut tiny_pattern=vec![0x37;513];tiny_pattern[0]=0x84;
        assert_eq!(measure("one-start-forward",&one_start,&tiny_pattern,false,-1),1);
        assert_eq!(measure("one-start-reverse",&one_start,&tiny_pattern,true,-1),1);
        assert_eq!(measure("two-start-forward",&two_starts,&tiny_pattern,false,-1),2);
        assert_eq!(measure("two-start-reverse",&two_starts,&tiny_pattern,true,-1),2);
        let three_starts=vec![0x37;515];
        assert_eq!(measure("three-start-forward-cheap-miss",&three_starts,&tiny_pattern,false,-1),3);
        assert_eq!(measure("three-start-reverse-cheap-miss",&three_starts,&tiny_pattern,true,-1),3);
        let nine_starts=vec![0x25;4104];
        let mut long_pattern=vec![0x25;4096];long_pattern[0]=0xc7;
        assert_eq!(measure("nine-start-forward-cheap-miss",&nine_starts,&long_pattern,false,-1),9);
        assert_eq!(measure("nine-start-reverse-cheap-miss",&nine_starts,&long_pattern,true,-1),9);
        let mut immediate_pattern=vec![0x6c;4096];immediate_pattern[4095]=0xa7;
        let mut immediate_first=vec![0x13;4098];immediate_first[..4096].copy_from_slice(&immediate_pattern);
        let mut immediate_last=vec![0x13;4098];immediate_last[2..].copy_from_slice(&immediate_pattern);
        assert_eq!(measure("long-immediate-first",&immediate_first,&immediate_pattern,false,0),4096);
        assert_eq!(measure("long-immediate-last",&immediate_last,&immediate_pattern,true,2),4096);
        let mut later=vec![0x22;64];later[62]=0x79;
        let mut later_pattern=vec![0x22;10];later_pattern[9]=0x79;
        assert!(measure("budget-fallback-forward-hit",&later,&later_pattern,false,53)>9);
        assert!(measure("budget-fallback-reverse-hit",&later,&later_pattern,true,53)>9);
        let small=[0x91,0x91,0x91];
        let both=[0x91,0x91];
        assert_eq!(measure("two-start-first-match",&small,&both,false,0),2);
        assert_eq!(measure("two-start-last-match",&small,&both,true,1),2);
    }
}
`
