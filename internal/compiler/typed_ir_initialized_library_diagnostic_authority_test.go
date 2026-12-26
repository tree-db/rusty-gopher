package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryDiagnosticOrdinaryAuthority(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("could not establish canonical private diagnostic test root",err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"{
        t.Skip("ordinary initialized-library diagnostic authority requires pinned Go source profile")
    }
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    put:=func(path,content string,mode os.FileMode){if e:=os.WriteFile(path,[]byte(content),mode);e!=nil{t.Fatal(e)}}
    put(filepath.Join(source,"go.mod"),"module example.test/libraryordinaryauthority\n\ngo 1.23\n",0600)
    put(filepath.Join(source,"lib.go"),"package lib\nfunc Valid(value int)int{return value+5}\nfunc Bad(value float64)int{return int(value)}\n",0600)
    t.Setenv("GOFLAGS","")
    t.Setenv("GOAMD64","v1")
    t.Setenv("GOEXPERIMENT","")

    // A genuinely absent file below a canonical physical ancestor can be
    // certified as absent, without creating its parent or the file.
    missing:=filepath.Join(root,"absent","config")
    t.Setenv("GOENV",missing)
    var absent typedIRInitializedLibraryDiagnosticProfile
    p,err:=loadTypedIRForLibraryDiagnostic(source,".",&absent)
    if err!=nil||p==nil||!absent.valid(){t.Fatal("genuinely missing ordinary GOENV was not certified",err,absent.unavailableStage)}
    if _,err=os.Lstat(filepath.Dir(missing));!os.IsNotExist(err){t.Fatal("missing config parent was created",err)}
    probe:=typedIRGoCommand(source,"env","-json")
    _,release,err:=typedIRInitializedLibraryDiagnosticFreezeGOENV(probe,typedIRGoEnvironment{GOENV:missing})
    if err!=nil||release==nil{t.Fatal("genuinely absent snapshot unavailable",err)}
    if err=os.Mkdir(filepath.Dir(missing),0700);err!=nil{_ = release();t.Fatal(err)}
    if err=release();err==nil{t.Fatal("changed nearest absent GOENV ancestor accepted")}

    // An unresolved existing ancestor is different from absent config.
    dangling:=filepath.Join(root,"dangling")
    if err=os.Symlink(filepath.Join(root,"not-present"),dangling);err!=nil{t.Fatal(err)}
    config:=filepath.Join(dangling,"config")
    t.Setenv("GOENV",config)
    var unproved typedIRInitializedLibraryDiagnosticProfile
    p,err=loadTypedIRForLibraryDiagnostic(source,".",&unproved)
    if err!=nil||p==nil||unproved.valid(){t.Fatal("unresolved ancestor changed ordinary source load or was certified",err,unproved.unavailableStage)}
    if unproved.unavailableStage!="freeze_original_GOENV"{t.Fatal("unexpected unresolved config comparison class",unproved.unavailableStage)}

    // A normal compiler tool wrapper is allowed to observe the original
    // launcher environment. Comparative diagnostics cannot substitute
    // a private GOENV or a failure from a different list invocation.
    config=filepath.Join(root,"ordinary-config")
    put(config,"GOAMD64=v1\n",0600)
    wrapper:=filepath.Join(root,"ordinary-tool")
    marker:=filepath.Join(root,"tool-observed")
    put(wrapper,`#!/bin/sh
if [ "$GOENV" != "$RG_DIAGNOSTIC_EXPECTED_GOENV" ]; then
    exit 74
fi
printf 'ordinary\n' >> "$RG_DIAGNOSTIC_TOOL_MARKER"
exec "$@"
`,0700)
    if strings.ContainsAny(wrapper,"\"'\r\n"){t.Fatal("unusable private tool fixture path")}
    t.Setenv("GOENV",config)
    t.Setenv("RG_DIAGNOSTIC_EXPECTED_GOENV",config)
    t.Setenv("RG_DIAGNOSTIC_TOOL_MARKER",marker)
    t.Setenv("GOFLAGS","\"-toolexec="+wrapper+"\"")
    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    call:=func(out,name string,extra ...string)(int,[]byte,[]byte){
        args:=[]string{"-test.run=^TestTypedIRInitializedLibraryBatchDiagnosticsCLIChild$","--","translate",
            "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none",
            "--initialized-library-export",name,"--out",out}
        cmd:=exec.Command(binary,append(args,extra...)...)
        cmd.Env=append(os.Environ(),"RG_INITIALIZED_LIBRARY_BATCH_DIAGNOSTIC_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err:=cmd.Run();code:=0
        if err!=nil{status,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)};code=status.ExitCode()}
        return code,stdout.Bytes(),stderr.Bytes()
    }
    ordinary:=filepath.Join(root,"normal-refused")
    code,_,normalError:=call(ordinary,"Bad")
    var original Reject
    if code!=2||json.Unmarshal(normalError,&original)!=nil||!strings.Contains(original.Detail,"unsupported public non-scalar parameter Bad"){
        t.Fatal("ordinary tool-visible profile did not reach original selected refusal",code,string(normalError))
    }
    out,report:=filepath.Join(root,"diagnostic-refused"),filepath.Join(root,"refusals.json")
    code,_,diagnosticError:=call(out,"Bad","--diagnostics",report)
    if code!=2||!bytes.Equal(normalError,diagnosticError){t.Fatal("diagnostic invocation replaced original refusal",code,string(diagnosticError))}
    for _,path:=range []string{ordinary,out,report}{if _,e:=os.Lstat(path);!os.IsNotExist(e){t.Fatal("unexpected output from refused/unproved diagnostic profile",e)}}
    good,unused:=filepath.Join(root,"ordinary-success"),filepath.Join(root,"unused.json")
    code,_,diagnosticError=call(good,"Valid","--diagnostics",unused)
    if code!=0||len(diagnosticError)!=0{t.Fatal("diagnostic option changed original supported selection",code,string(diagnosticError))}
    if _,e:=os.Stat(filepath.Join(good,"Cargo.toml"));e!=nil{t.Fatal("missing ordinary complete crate",e)}
    if _,e:=os.Lstat(unused);!os.IsNotExist(e){t.Fatal("unexpected success report",e)}
    observed,e:=os.ReadFile(marker)
    if e!=nil||len(observed)==0||!bytes.HasSuffix(observed,[]byte("\n")){t.Fatal("ordinary actual Go tool wrapper did not observe expected launcher",e)}
    for _,row:=range strings.Split(strings.TrimSuffix(string(observed),"\n"),"\n"){
        if row!="ordinary"{t.Fatal("unexpected ordinary tool observation")}
    }
}

func TestTypedIRInitializedLibraryDiagnosticCertifiableOrdinaryList(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("could not establish private physical source root",err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"{
        t.Skip("ordinary certifiable list authority requires pinned Go source profile")
    }
    realGo,err:=exec.LookPath("go")
    if err!=nil{t.Fatal(err)}
    realGo,err=filepath.EvalSymlinks(realGo)
    if err!=nil||!filepath.IsAbs(realGo){t.Fatal("missing actual ordinary Go launcher",err)}
    if info,e:=os.Stat(realGo);e!=nil||!info.Mode().IsRegular(){t.Fatal("unproved actual ordinary Go launcher",e)}
    source,bin:=filepath.Join(root,"source"),filepath.Join(root,"bin")
    for _,dir:=range []string{source,bin}{if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
    put:=func(path,body string,mode os.FileMode){if e:=os.WriteFile(path,[]byte(body),mode);e!=nil{t.Fatal(e)}}
    put(filepath.Join(source,"go.mod"),"module example.test/certifiableordinarylist\n\ngo 1.23\n",0600)
    put(filepath.Join(source,"lib.go"),"package lib\nfunc Value(v int)int{return v+1}\n",0600)
    config,marker:=filepath.Join(root,"goenv"),filepath.Join(root,"list-observed")
    put(config,"GOAMD64=v1\n",0600)
    // Record only the ordinary list invocation, never environment values.
    // The real Go launcher supplies all other source/profile evidence.
    put(filepath.Join(bin,"go"),`#!/bin/sh
if [ "$1" = "list" ]; then
    if [ "$GOENV" != "$RG_CERTIFY_EXPECTED_GOENV" ]; then
        printf 'different ordinary list environment\n' >&2
        exit 61
    fi
    printf 'list\n' >> "$RG_CERTIFY_LIST_MARKER"
    if [ "$RG_CERTIFY_LIST_REFUSAL" = "yes" ]; then
        printf 'controlled ordinary list refusal\n' >&2
        exit 62
    fi
fi
exec "$RG_CERTIFY_REAL_GO" "$@"
`,0700)
    t.Setenv("RG_CERTIFY_REAL_GO",realGo)
    t.Setenv("RG_CERTIFY_EXPECTED_GOENV",config)
    t.Setenv("RG_CERTIFY_LIST_MARKER",marker)
    t.Setenv("RG_CERTIFY_LIST_REFUSAL","")
    t.Setenv("PATH",bin+string(os.PathListSeparator)+os.Getenv("PATH"))
    t.Setenv("GOENV",config)
    t.Setenv("GOAMD64","")
    t.Setenv("GOFLAGS","")
    t.Setenv("GOEXPERIMENT","")
    oneList:=func(){
        raw,e:=os.ReadFile(marker)
        if e!=nil||string(raw)!="list\n"{t.Fatal("ordinary list was not invoked exactly once",e)}
        if e=os.Remove(marker);e!=nil{t.Fatal(e)}
    }
    ordinary,err:=loadTypedIR(source,".","omit")
    if err!=nil||ordinary==nil{t.Fatal("ordinary source list",err)}
    oneList()
    var checked typedIRInitializedLibraryDiagnosticProfile
    diagnostic,err:=loadTypedIRForLibraryDiagnostic(source,".",&checked)
    if err!=nil||diagnostic==nil||!checked.valid(){t.Fatal("certifiable ordinary list was not authoritative",err,checked.unavailableStage)}
    oneList()
    originalRows,e:=typedIRDiagnosticDeclarations(ordinary)
    diagnosticRows,otherErr:=typedIRDiagnosticDeclarations(diagnostic)
    if e!=nil||otherErr!=nil{t.Fatal("different ordinary checked declarations",e,otherErr)}
    first,e:=json.Marshal(originalRows)
    second,otherErr:=json.Marshal(diagnosticRows)
    if e!=nil||otherErr!=nil||!bytes.Equal(first,second){t.Fatal("certifiable diagnostics substituted the ordinary source selection")}
    t.Setenv("RG_CERTIFY_LIST_REFUSAL","yes")
    ordinary,err=loadTypedIR(source,".","omit")
    if ordinary!=nil||err==nil||!strings.Contains(err.Error(),"controlled ordinary list refusal"){t.Fatal("ordinary controlled list refusal missing",err)}
    oneList()
    originalError:=err.Error()
    var refused typedIRInitializedLibraryDiagnosticProfile
    diagnostic,err=loadTypedIRForLibraryDiagnostic(source,".",&refused)
    if diagnostic!=nil||err==nil||err.Error()!=originalError||refused.valid()||refused.unavailableStage!="actual_ordinary_list"{
        t.Fatal("certifiable path replaced original controlled list refusal",err,refused.unavailableStage)
    }
    oneList()
}
