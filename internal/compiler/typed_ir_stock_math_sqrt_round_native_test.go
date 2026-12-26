package compiler

import (
    "bytes"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

// Native characterization only; no compiler provider is admitted here.
// AMD64 Go compiles math.sqrt to SQRTSD, so the observed raw bits for
// negative operands and signaling NaNs need not equal its Go fallback.
func TestTypedIRMathSqrtRoundPinnedNativeCharacterization(t *testing.T) {
    typedIRMathPureTestProfile(t)
    for key,value:=range map[string]string{"CGO_ENABLED":"0","GODEBUG":"","GOCACHEPROG":"","GOFIPS140":"off","GOMAXPROCS":"2","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off"}{t.Setenv(key,value)}
    type observation struct{
        input,round,sqrt uint64
        checkSqrt bool
    }
    // The sqrt predicate only asserts exact known special cases and
    // known positive roots; finite adjacent half cases independently
    // characterize Round. All actual raw results are recorded on failure.
    rows:=[]observation{
        {0,0,0,true},
        {0x8000000000000000,0x8000000000000000,0x8000000000000000,true},
        {1,0,0x1e60000000000000,true},
        {0x8000000000000021,0x8000000000000000,0xfff8000000000000,true},
        {0x3fdfffffffffffff,0,0,false},
        {0x3fe0000000000000,0x3ff0000000000000,0,false},
        {0x3fe0000000000001,0x3ff0000000000000,0,false},
        {0xbfdfffffffffffff,0x8000000000000000,0xfff8000000000000,true},
        {0xbfe0000000000000,0xbff0000000000000,0xfff8000000000000,true},
        {0xbfe0000000000001,0xbff0000000000000,0xfff8000000000000,true},
        {0x3ff8000000000000,0x4000000000000000,0,false},
        {0xbff8000000000000,0xc000000000000000,0xfff8000000000000,true},
        {0x4000000000000000,0x4000000000000000,0x3ff6a09e667f3bcd,true},
        {0x4010000000000000,0x4010000000000000,0x4000000000000000,true},
        {0x432fffffffffffff,0x4330000000000000,0,false},
        {0xc32fffffffffffff,0xc330000000000000,0xfff8000000000000,true},
        {0x4330000000000000,0x4330000000000000,0x4190000000000000,true},
        {0x7fefffffffffffff,0x7fefffffffffffff,0,false},
        {0xffefffffffffffff,0xffefffffffffffff,0xfff8000000000000,true},
        {0x7ff0000000000000,0x7ff0000000000000,0x7ff0000000000000,true},
        {0xfff0000000000000,0xfff0000000000000,0xfff8000000000000,true},
        {0x7ff0000000005c71,0x7ff0000000005c71,0x7ff8000000005c71,true},
        {0xfff00000000032a9,0xfff00000000032a9,0xfff80000000032a9,true},
        {0x7ff8000000000607,0x7ff8000000000607,0x7ff8000000000607,true},
        {0xfff8000000000b31,0xfff8000000000b31,0xfff8000000000b31,true},
    }
    root:=t.TempDir()
    fixture:=filepath.Join(root,"fresh")
    empty:=filepath.Join(root,"empty-runtime-path")
    for _,dir:=range []string{fixture,empty}{if err:=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
    var source strings.Builder
    source.WriteString("package main\nimport \"math\"\nfunc observe(n uint64){x:=math.Float64frombits(n);println(n,math.Float64bits(math.Sqrt(x)),math.Float64bits(math.Round(x)))}\nfunc main(){cases:=[...]uint64{\n")
    for _,row:=range rows{fmt.Fprintf(&source,"0x%016x,\n",row.input)}
    source.WriteString("};for _,n:=range cases{observe(n)}}\n")
    module:=[]byte("module example.invalid/math-sqrt-round-native-characterization\n\ngo 1.23\n")
    input:=[]byte(source.String())
    for name,data:=range map[string][]byte{"go.mod":module,"main.go":input}{
        if err:=os.WriteFile(filepath.Join(fixture,name),data,0600);err!=nil{t.Fatal(err)}
    }
    goTool:=filepath.Join(runtime.GOROOT(),"bin","go")
    probe:=exec.Command(goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64","GOFLAGS","GOEXPERIMENT")
    probe.Dir=fixture
    actual,err:=probe.CombinedOutput()
    if err!=nil||string(actual)!="go1.26.3\nlinux\namd64\nv1\n\n\n"{t.Fatalf("different actual native profile: %q: %v",actual,err)}
    native:=filepath.Join(root,"native")
    build:=exec.Command(goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".")
    build.Dir=fixture
    if out,err:=build.CombinedOutput();err!=nil{t.Fatal("fresh pinned native characterization build",err,string(out))}
    cmd:=exec.Command(native)
    cmd.Env=[]string{"PATH="+empty,"HOME="+root,"TMPDIR="+root,"LC_ALL=C","LANG=C"}
    var stdout,stderr bytes.Buffer
    cmd.Stdout=&stdout;cmd.Stderr=&stderr
    if err:=cmd.Run();err!=nil{t.Fatal("fresh native characterization exit",err,stderr.String())}
    if stdout.Len()!=0{t.Fatal("unexpected actual native stdout",stdout.String())}
    lines:=strings.Split(strings.TrimSuffix(stderr.String(),"\n"),"\n")
    if len(lines)!=len(rows){t.Fatal("different actual native row count",stderr.String())}
    mismatch:=false
    for i,line:=range lines{
        fields:=strings.Fields(line)
        if len(fields)!=3{t.Fatal("different actual native raw-bit row",line)}
        values:=[3]uint64{}
        for j,value:=range fields{
            n,err:=strconv.ParseUint(value,10,64);if err!=nil{t.Fatal("different actual raw-bit value",value,err)}
            values[j]=n
        }
        row:=rows[i]
        t.Logf("native input=%016x sqrt=%016x round=%016x",values[0],values[1],values[2])
        if values[0]!=row.input||values[2]!=row.round||row.checkSqrt&&values[1]!=row.sqrt{
            t.Errorf("raw-bit mismatch for input %016x: input/sqrt/round=%016x/%016x/%016x, expected round=%016x sqrt=%016x (assert sqrt=%v)",row.input,values[0],values[1],values[2],row.round,row.sqrt,row.checkSqrt)
            mismatch=true
        }
    }
    if mismatch{t.Fatal("pinned native characterization differs; retain actual bits before any provider mapping")}
    for name,want:=range map[string][]byte{"go.mod":module,"main.go":input}{
        got,err:=os.ReadFile(filepath.Join(fixture,name));if err!=nil||!bytes.Equal(got,want){t.Fatal("fresh native fixture changed",name,err)}
    }
}
